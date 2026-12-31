package game

import (
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/mechanical-lich/landing_party/internal/config"
	"github.com/mechanical-lich/mlge/state"
	"github.com/mechanical-lich/mlge/ui/minui"
)

// The popup for what the player has to be told of a ship of theirs wherever
// they are: she is coming apart, she is lost (ship_lost.go). It stops the
// clock until it is answered, as the incident popup does, and is hosted with
// it (updatePopup). Not saved.

// shipNotice is one such telling; ship, when set, is a ship to go to.
type shipNotice struct {
	ship, title string
	lines       []string
}

// addNotice queues n.
func (wm *WorldManager) addNotice(n shipNotice) { wm.notices = append(wm.notices, n) }

// answerNotice takes the popup down.
func (wm *WorldManager) answerNotice() {
	if len(wm.notices) > 0 {
		wm.notices = wm.notices[1:]
	}
}

const (
	noticeWidth = 560
	noticeLines = 12
	noticeLineH = 18
)

type noticePopup struct {
	wm      *WorldManager
	modal   *minui.Modal
	lines   []*minui.Label
	view    *minui.Button
	pause   *minui.Button
	carryOn *minui.Button
	shown   string // the notice laid out
	pending state.StateInterface
}

func newNoticePopup(wm *WorldManager) *noticePopup {
	p := &noticePopup{wm: wm, modal: minui.NewModal("notice_popup", "", noticeWidth, 120)}
	p.modal.Closeable = false
	for i := 0; i < noticeLines; i++ {
		l := minui.NewLabel("notice_line", "")
		p.lines = append(p.lines, l)
		p.modal.AddChild(l)
	}
	button := func(id, text string, onClick func()) *minui.Button {
		b := minui.NewButton(id, text)
		b.SetSize(120, 30)
		b.OnClick = onClick
		p.modal.AddChild(b)
		return b
	}
	p.view = button("notice_view", "Go aboard", func() { // DRAFT
		ms, err := wm.enterShipByID(wm.notices[0].ship)
		if err != nil {
			return
		}
		wm.answerNotice()
		p.pending = ms
	})
	p.pause = button("notice_pause", "Pause", func() { // DRAFT
		wm.answerNotice()
		wm.SetPaused(true)
	})
	p.carryOn = button("notice_go", "Carry on", wm.answerNotice) // DRAFT
	return p
}

// layOut fits the popup to n: its lines wrapped, the buttons under them.
func (p *noticePopup) layOut(n shipNotice) {
	cfg := config.Global()
	var text []string
	for _, l := range n.lines {
		text = append(text, wrapLines(l, 14, noticeWidth-60)...)
	}
	text = text[:min(len(text), noticeLines)]
	for i, l := range p.lines {
		l.Text = ""
		l.SetPosition(20, 14+i*noticeLineH)
		if i < len(text) {
			l.Text = text[i]
		}
	}
	y := 14 + len(text)*noticeLineH + 14
	x := 20
	live := p.wm.host
	p.view.SetVisible(n.ship != "" && p.wm.shipByID(n.ship) != nil && (live == nil || p.wm.shipByID(n.ship).ms != live))
	for _, b := range []*minui.Button{p.view, p.pause, p.carryOn} {
		if b.IsVisible() {
			b.SetPosition(x, y)
			x += 135
		}
	}
	h := y + 30 + 44 // the title bar and the foot
	p.modal.Title = n.title
	p.modal.SetSize(noticeWidth, h)
	p.modal.SetPosition((cfg.ScreenWidth-noticeWidth)/2, (cfg.ScreenHeight-h)/2)
}

func (p *noticePopup) update() state.StateInterface {
	if len(p.wm.notices) == 0 {
		p.modal.SetVisible(false)
		p.shown = ""
		return nil
	}
	n := p.wm.notices[0]
	if key := n.title + p.viewKey(); key != p.shown {
		p.shown = key
		p.layOut(n)
	}
	p.modal.SetVisible(true)
	p.modal.Update()
	t := p.pending
	p.pending = nil
	return t
}

// viewKey changes with whether a level is on screen under the popup.
func (p *noticePopup) viewKey() string {
	if p.wm.host != nil {
		return "|" + p.wm.levelKey(p.wm.host)
	}
	return "|"
}

func (p *noticePopup) draw(screen *ebiten.Image) {
	if len(p.wm.notices) > 0 {
		p.modal.Draw(screen)
	}
}
