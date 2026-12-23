package game

import (
	"fmt"
	"reflect"

	"github.com/mechanical-lich/landing_party/internal/gui"
	"github.com/mechanical-lich/mlge/ecs"
	"github.com/mechanical-lich/mlge/message"
)

// The guns' panel (ship_combat_plan.md, stage 1, piece 1): its first form,
// the game's plain structure panel. A click on a gun or the tactical
// console aboard opens it: the ship alongside and its hull, the ship's own
// guns, who works them and the munitions left, and Fire or Hold fire. It
// keeps itself up to date while open.

// The panel's actions.
const (
	gunFireAction = "guns_fire"
	gunHoldAction = "guns_hold"
)

// gunPanelRoom is how wide a line of the panel may be, in pixels.
const gunPanelRoom = 330

// gunConsole is the fixture that opens the guns' panel as a gun does.
const gunConsole = "tactical_console"

// opensGuns reports a click on ent opening the guns' panel: a gun or the
// tactical console aboard this ship of the player's, one its crew can work.
func (s *MainState) opensGuns(ent *ecs.Entity) bool {
	if ent == nil || !s.aboardShip() || unusableAboard(s.wm.shipOfState(s), ent) {
		return false
	}
	_, gun := gunsCfg().Kinds[ent.Blueprint]
	return gun || ent.Blueprint == gunConsole
}

// openGunPanel opens the guns' panel, from a click on ent.
func (s *MainState) openGunPanel(ent *ecs.Entity) {
	if s.guiManager == nil {
		return
	}
	s.panelStructure, s.panelWorld, s.panelGuns = ent, false, true
	s.gunPanelShown = s.gunPanelView()
	s.guiManager.OpenStructurePanel(s.gunPanelShown)
}

// refreshGunPanel redraws the open guns' panel when what it says changed.
func (s *MainState) refreshGunPanel() {
	if !s.panelGuns || s.guiManager == nil || !s.guiManager.StructurePanelVisible() || !s.aboardShip() {
		return
	}
	if v := s.gunPanelView(); !reflect.DeepEqual(v, s.gunPanelShown) {
		s.gunPanelShown = v
		s.guiManager.OpenStructurePanel(v)
	}
}

// gunPanelView is the guns' panel as it stands (every word DRAFT).
func (s *MainState) gunPanelView() gui.PanelView {
	wm := s.wm
	sh := wm.shipOfState(s)
	v := gui.PanelView{Title: "The guns"} // DRAFT
	text := func(l string) { v.Rows = append(v.Rows, gui.PanelRowView{Kind: "text", Label: l}) }
	// A line too long is wrapped: the panel widens to fit its rows, and a
	// wide one's close button goes under the minimap.
	lines := func(l []string) {
		var out []string
		for _, line := range l {
			out = append(out, wrapLines(line, 14, gunPanelRoom)...)
		}
		v.Rows = append(v.Rows, gui.PanelRowView{Kind: "readiness", Lines: out})
	}
	act := func(l, a string) {
		v.Rows = append(v.Rows, gui.PanelRowView{Kind: "action", Label: l, Action: a})
	}

	rec, loc, _ := wm.alongside(sh)
	if rec == nil {
		text("No ship alongside.")                                                    // DRAFT
		lines([]string{"Go alongside a derelict or a taken ship from the Star Map."}) // DRAFT
	} else {
		text("Alongside: the " + loc.Name) // DRAFT
		lines([]string{
			fmt.Sprintf("Its hull: %d of %d", rec.HullLeft(), gunsCfg().HullFull), // DRAFT
			fmt.Sprintf("Hits: %d. Hull tiles opened: %d.", rec.Hits, rec.Holes),  // DRAFT
		})
	}

	guns := wm.gunStates(sh)
	if len(guns) == 0 {
		text("No guns aboard. Build one from Gunnery.") // DRAFT
		return v
	}
	text("This ship's guns") // DRAFT
	var own []string
	for _, g := range guns {
		own = append(own, g.Name+": "+g.State)
	}
	lines(append(own, sh.gunnerLine(), fmt.Sprintf("Munitions aboard: %d", sh.munitions()))) // DRAFT

	if sh.firing() {
		act("Hold fire", gunHoldAction) // DRAFT
		return v
	}
	if _, _, _, why := wm.gunTarget(sh); why != "" {
		if rec != nil {
			lines([]string{"They cannot fire: " + why + "."}) // DRAFT
		}
		return v
	}
	act("Fire", gunFireAction) // DRAFT
	return v
}

// gunPanelAction runs the guns' panel's button; false for an action not of
// this panel.
func (s *MainState) gunPanelAction(action string) bool {
	if action != gunFireAction && action != gunHoldAction {
		return false
	}
	if !s.ordersHere() || !s.aboardShip() {
		return true
	}
	sh := s.wm.shipOfState(s)
	if action == gunHoldAction {
		s.wm.holdFire(sh, "Holding fire.") // DRAFT
	} else if why := s.wm.orderFire(sh); why != "" {
		message.PostMessage("Orders", "The guns cannot fire: "+why+".") // DRAFT
	}
	s.refreshGunPanel()
	return true
}

// gunsAlert is this ship's guns ordered to fire: at what, or why none does.
func gunsAlert(s *MainState) (shipAlert, bool) {
	sh := s.wm.shipOfState(s)
	guns := sh.guns()
	if !sh.firing() || len(guns) == 0 {
		return shipAlert{}, false
	}
	state := "FIRING" // DRAFT
	switch {
	case sh.rec.DriveDown():
		state = "NO POWER" // DRAFT
	case sh.munitions() < 1:
		state = "NO MUNITIONS" // DRAFT
	case len(sh.gunShares()) == 0:
		state = "NOBODY AT THEM" // DRAFT
	}
	x, y, z, _ := entityXYZ(guns[0])
	return shipAlert{Key: "guns", Text: "GUNS - " + state, Order: 5, At: &[3]int{x, y, z}}, true // DRAFT
}
