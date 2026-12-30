package game

import (
	"fmt"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/mechanical-lich/landing_party/internal/campaign"
	"github.com/mechanical-lich/landing_party/internal/config"
	"github.com/mechanical-lich/landing_party/internal/history"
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
	// repairBtn orders the hull of the ship in view mended, or takes the
	// order back (hull_repair.go); there only with hull lost.
	repairBtn *minui.Button
	// xfer is the transfer section (stage 4, ships_transfer_panel.go), with
	// two or more ships.
	xfer *transferSection
	// logList is the ship in view's log (stage 6, decision 20), newest
	// first; nextBtn puts the next ship in view, so its log shows.
	logList *minui.ListBox
	logNew  int    // lines of it new when it was put up
	logSeen string // logsKey when the rows and log were put up
	nextBtn *minui.Button
	status  string
	pending state.StateInterface
}

func newShipsPanel(c *campaign.Campaign, wm *WorldManager) *shipsPanel {
	p := &shipsPanel{campaign: c, wm: wm}
	cfg := config.Global()
	p.list = minui.NewListBox("dash_ships_list", nil)
	p.list.SetBounds(minui.Rect{X: 20, Y: dashContentTop + 40, Width: 660, Height: shipsListHeight})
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
	p.repairBtn = minui.NewButton("dash_ship_repair", "Repair the hull") // DRAFT
	p.repairBtn.SetPosition(700, dashContentTop+165)
	p.repairBtn.SetSize(160, 28)
	p.repairBtn.OnClick = p.repair
	p.xfer = newTransferSection(p)
	logTop := dashContentTop + 40 + shipsListHeight + 36
	p.logList = minui.NewListBox("dash_ship_log", nil)
	p.logList.SetBounds(minui.Rect{X: 20, Y: logTop, Width: 660, Height: cfg.ScreenHeight - logTop - 80})
	p.logList.Layout()
	p.nextBtn = minui.NewButton("dash_ship_next", "Next ship") // DRAFT
	p.nextBtn.SetPosition(580, logTop-30)
	p.nextBtn.SetSize(100, 24)
	p.nextBtn.OnClick = p.nextShip
	p.refresh()
	return p
}

// shipsListHeight is the height of the ships' rows; the log is below.
const shipsListHeight = 200

// nextShip puts the ship after the one in view in view (not aboard), so
// the log shown is its.
func (p *shipsPanel) nextShip() {
	ships := p.wm.ships
	for i, sh := range ships {
		if sh == p.wm.viewedShip() {
			if err := p.wm.ViewShip(ships[(i+1)%len(ships)].rec.ID); err != nil {
				p.status = err.Error()
			}
			p.refresh()
			return
		}
	}
}

// logsKey changes whenever any ship's log or the ship in view does.
func (p *shipsPanel) logsKey() string {
	key := p.wm.view.ship
	for _, sh := range p.wm.ships {
		key += fmt.Sprintf("|%d", len(sh.rec.Reports))
		if n := len(sh.rec.Reports); n > 0 {
			r := sh.rec.Reports[n-1]
			key += fmt.Sprintf(":%d:%s", r.Day, r.Text)
		}
	}
	return key
}

// logLines is the ship in view's log for the list, newest first: "Day 12:
// Arrived at Far Ridge.", a new line marked "new".
func (p *shipsPanel) logLines() []string {
	sh := p.wm.viewedShip()
	if sh == nil {
		return nil
	}
	rs := sh.rec.Reports
	out := make([]string, 0, len(rs))
	for i := len(rs) - 1; i >= 0; i-- {
		mark := ""
		if !rs[i].Read {
			mark = "new  " // DRAFT
		}
		out = append(out, fmt.Sprintf("%s%s: %s", mark, history.FormatDate(rs[i].Day), rs[i].Text))
	}
	if len(out) == 0 {
		out = append(out, "Nothing reported yet.") // DRAFT
	}
	return out
}

func (p *shipsPanel) refresh() {
	p.refreshRows()
	p.nameInput.SetText(p.wm.viewedShip().title())
	p.xfer.refresh()
}

// refreshRows puts up the ships' rows and the ship in view's log, which
// is then read.
func (p *shipsPanel) refreshRows() {
	p.ids = p.ids[:0]
	var labels []string
	for _, sh := range p.wm.ships {
		p.ids = append(p.ids, sh.rec.ID)
		line := p.wm.shipLine(sh)
		if n := sh.rec.UnreadReports(); n > 0 && sh != p.wm.viewedShip() && len(line) > 2 {
			line = line[:2] + fmt.Sprintf("(%d new) ", n) + line[2:] // after the in-view mark, so a long row keeps it DRAFT
		}
		labels = append(labels, line)
	}
	p.list.SetItems(labels)
	p.list.SelectedIndex = -1
	p.logSeen = p.logsKey()
	p.logList.SetItems(p.logLines())
	p.logList.SelectedIndex = -1
	if sh := p.wm.viewedShip(); sh != nil {
		p.logNew = sh.rec.UnreadReports()
		sh.rec.MarkReportsRead()
	}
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

// showRepair reports the ship in view short of hull and in no fight, and
// has the button say what it does.
func (p *shipsPanel) showRepair() bool {
	sh := p.wm.viewedShip()
	if sh == nil || sh.rec.HullLost <= 0 || p.wm.fighting(sh) {
		return false
	}
	p.repairBtn.Text = "Repair the hull" // DRAFT
	if sh.repairTask() != nil {
		p.repairBtn.Text = "Stop repairing" // DRAFT
	}
	return true
}

// repair orders the hull of the ship in view mended, or takes it back.
func (p *shipsPanel) repair() {
	sh := p.wm.viewedShip()
	if sh.repairTask() != nil {
		sh.cancelRepairHull()
		p.status = "The hull is left as it is." // DRAFT
	} else if why := p.wm.orderRepairHull(sh); why != "" {
		p.status = "Cannot repair the hull: " + why + "." // DRAFT
	} else {
		p.status = "Repairing the hull of the " + sh.title() + ": " + sh.repairCostLine() + ", a Labourer's work." // DRAFT
	}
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
	if p.logsKey() != p.logSeen {
		p.refreshRows() // a ship reported something while the tab is up
	}
	p.list.Update()
	p.nameInput.Update()
	p.renameBtn.Update()
	if p.showRepair() {
		p.repairBtn.Update()
	}
	p.logList.Update()
	if p.wm.manyShips() {
		p.nextBtn.Update()
	}
	p.xfer.update()
}

func (p *shipsPanel) Draw(screen *ebiten.Image) {
	mlge_text.Draw(screen, "Ships", 18, 20, dashContentTop+10, dashTitleColor) // DRAFT
	p.list.Draw(screen)
	logTitle := "Log" // DRAFT
	if sh := p.wm.viewedShip(); sh != nil && p.wm.manyShips() {
		logTitle = "Log of the " + sh.title() // DRAFT
	}
	if p.logNew > 0 {
		logTitle += fmt.Sprintf(" (%d new)", p.logNew) // DRAFT
	}
	mlge_text.Draw(screen, logTitle, 15, 20, dashContentTop+40+shipsListHeight+10, dashTitleColor)
	p.logList.Draw(screen)
	if p.wm.manyShips() {
		p.nextBtn.Draw(screen)
	}
	x, w, maxY := 700, config.Global().ScreenWidth-720, config.Global().ScreenHeight-90
	drawWrappedClip(screen, "Click a ship to go aboard it. The marked ship is the one in view: the Star Map, the crew list, beaming and the hold are its. On a level, Tab cycles your ships and your colonies.", 13, x, dashContentTop+40, w, 18, maxY, dashBodyColor) // DRAFT
	mlge_text.Draw(screen, "Name of the ship in view", 13, x, dashContentTop+112, dashBodyColor)                                                                                                                                                                       // DRAFT
	p.nameInput.Draw(screen)
	p.renameBtn.Draw(screen)
	if p.showRepair() {
		p.repairBtn.Draw(screen)
	}
	p.xfer.draw(screen)
	y := dashContentTop + 172
	if p.status != "" {
		lineH := 18
		if p.showRepair() {
			x, y, w, lineH = x+170, y-14, w-170, 16 // beside the button, not under it
		}
		drawWrappedClip(screen, p.status, 13, x, y, w, lineH, maxY, dashLockedColor)
	}
}

func (p *shipsPanel) Transition() state.StateInterface {
	t := p.pending
	p.pending = nil
	return t
}
