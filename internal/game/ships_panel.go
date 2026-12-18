package game

import (
	"github.com/hajimehoshi/ebiten/v2"
	"github.com/mechanical-lich/landing_party/internal/campaign"
	"github.com/mechanical-lich/landing_party/internal/config"
	"github.com/mechanical-lich/mlge/state"
	mlge_text "github.com/mechanical-lich/mlge/text"
	"github.com/mechanical-lich/mlge/ui/minui"
)

// The dashboard's Ships tab (multiple_ships_plan.md, stage 2; the owner's
// choice of 2026-12-16: a tab of its own, always shown in a run with a
// ship). Each of the player's ships is a row: its name, make, where it is,
// fuel, shield, and who is awake and asleep against its awake limit; the
// ship in view is marked. A click puts that ship in view and goes aboard.

// shipsPanel is the dashboard's Ships tab.
type shipsPanel struct {
	campaign *campaign.Campaign
	wm       *WorldManager
	list     *minui.ListBox
	ids      []string // each row's ship id
	// nameInput and renameBtn rename the ship in view (stage 3).
	nameInput *minui.TextInput
	renameBtn *minui.Button
	// xfer is the transfer section (stage 4, ships_transfer_panel.go), with
	// two or more ships.
	xfer    *transferSection
	status  string
	pending state.StateInterface
}

func newShipsPanel(c *campaign.Campaign, wm *WorldManager) *shipsPanel {
	p := &shipsPanel{campaign: c, wm: wm}
	cfg := config.Global()
	p.list = minui.NewListBox("dash_ships_list", nil)
	p.list.SetBounds(minui.Rect{X: 20, Y: dashContentTop + 40, Width: 660, Height: cfg.ScreenHeight - dashContentTop - 120})
	p.list.Layout()
	p.list.OnSelect = func(idx int, _ string) { p.open(idx) }
	p.nameInput = minui.NewTextInput("dash_ship_name", "")
	p.nameInput.SetPosition(700, dashContentTop+130)
	p.nameInput.SetSize(260, 28)
	p.nameInput.OnSubmit = func(string) { p.rename() }
	p.renameBtn = minui.NewButton("dash_ship_rename", "Rename") // DRAFT
	p.renameBtn.SetPosition(970, dashContentTop+130)
	p.renameBtn.SetSize(100, 28)
	p.renameBtn.OnClick = p.rename
	p.xfer = newTransferSection(p)
	p.refresh()
	return p
}

func (p *shipsPanel) refresh() {
	p.ids = p.ids[:0]
	var labels []string
	for _, sh := range p.wm.ships {
		p.ids = append(p.ids, sh.rec.ID)
		labels = append(labels, p.wm.shipLine(sh))
	}
	p.list.SetItems(labels)
	p.list.SelectedIndex = -1
	p.nameInput.SetText(p.wm.viewedShip().title())
	p.xfer.refresh()
}

// rename gives the ship in view the name typed.
func (p *shipsPanel) rename() {
	sh := p.wm.viewedShip()
	if sh == nil {
		return
	}
	if err := p.wm.RenameShip(sh.rec.ID, p.nameInput.Text); err != nil {
		p.status = "Rename failed: " + err.Error() // DRAFT
		return
	}
	p.status = "Renamed " + sh.title() + "." // DRAFT
	p.refresh()
}

// open puts row idx's ship in view and goes aboard.
func (p *shipsPanel) open(idx int) {
	if idx < 0 || idx >= len(p.ids) {
		return
	}
	ms, err := p.wm.enterShipByID(p.ids[idx])
	if err != nil {
		p.status = "Board failed: " + err.Error() // DRAFT
		return
	}
	p.pending = ms
}

func (p *shipsPanel) Enter() { p.status = ""; p.refresh() }
func (p *shipsPanel) Update() {
	p.list.Update()
	p.nameInput.Update()
	p.renameBtn.Update()
	p.xfer.update()
}

func (p *shipsPanel) Draw(screen *ebiten.Image) {
	mlge_text.Draw(screen, "Ships", 18, 20, dashContentTop+10, dashTitleColor) // DRAFT
	p.list.Draw(screen)
	x, w, maxY := 700, config.Global().ScreenWidth-720, config.Global().ScreenHeight-90
	drawWrappedClip(screen, "Click a ship to go aboard it. The marked ship is the one in view: the Star Map, the crew list, beaming and the hold are its. On a level, Tab cycles your ships and your colonies.", 13, x, dashContentTop+40, w, 18, maxY, dashBodyColor) // DRAFT
	mlge_text.Draw(screen, "Name of the ship in view", 13, x, dashContentTop+112, dashBodyColor)                                                                                                                                                                       // DRAFT
	p.nameInput.Draw(screen)
	p.renameBtn.Draw(screen)
	p.xfer.draw(screen)
	y := dashContentTop + 172
	if p.status != "" {
		drawWrappedClip(screen, p.status, 13, x, y, w, 18, maxY, dashLockedColor)
	}
}

func (p *shipsPanel) Transition() state.StateInterface {
	t := p.pending
	p.pending = nil
	return t
}
