package game

import (
	"fmt"
	"reflect"
	"strings"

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
	// In a fight, and after one (ship_fight.go, hull_repair.go).
	breakOffAction   = "break_off"
	repairHullAction = "repair_hull"
	repairStopAction = "repair_hull_stop"
	// aimAction and one of the aims' words: what the guns are aimed at
	// (fight_aim.go).
	aimAction = "aim_"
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

	rec, loc, ms := wm.alongside(sh)
	fight := wm.fighting(sh)
	switch {
	case rec == nil:
		text("No ship alongside.")                                                    // DRAFT
		lines([]string{"Go alongside a derelict or a taken ship from the Star Map."}) // DRAFT
	default:
		if fight {
			text("Fighting the " + loc.Name) // DRAFT
		} else {
			text("Alongside: the " + loc.Name) // DRAFT
		}
		theirs := []string{
			fmt.Sprintf("Her hull: %s%s. Hits: %d, holes: %d.", hullText(rec), armourWord(wm.herArmour(rec)), rec.Hits, rec.Holes), // DRAFT
		}
		if fight {
			theirs = append(theirs, wm.herState(rec)...)
		}
		lines(theirs)
		v.Rows = append(v.Rows, gui.PanelRowView{Kind: "deck_plan", Plan: wm.deckPlan(sh, rec, loc, ms)})
		if l := wm.finishLines(sh, rec); len(l) > 0 {
			lines(l)
		}
	}

	guns := wm.gunStates(sh)
	if len(guns) == 0 {
		text("No guns aboard. Build one from Gunnery.") // DRAFT
		s.repairRows(sh, lines, act)
		return v
	}
	text("This ship's guns")                                               // DRAFT
	own := []string{"Hull: " + hullText(sh.rec) + armourWord(sh.armour())} // DRAFT
	for _, g := range guns {
		own = append(own, g.Name+": "+g.State)
	}
	own = append(own, sh.damageLines()...)
	lines(append(own, sh.gunnerLine(), fmt.Sprintf("Munitions aboard: %d", sh.munitions()))) // DRAFT

	if fight {
		row := gui.PanelRowView{Kind: "choice", Label: "Aim at:"} // DRAFT
		for _, a := range aims {
			row.Choices = append(row.Choices, gui.PanelChoice{Action: aimAction + strings.ToLower(a.Label), Label: a.Label, On: wm.Campaign.Fight.Aim == a.Aim})
		}
		v.Rows = append(v.Rows, row)
		if l := wm.aimLine(sh, rec); l != "" {
			lines([]string{l})
		}
	}
	fire := gui.PanelChoice{Action: gunFireAction, Label: "Fire"} // DRAFT
	if sh.firing() {
		fire = gui.PanelChoice{Action: gunHoldAction, Label: "Hold fire"} // DRAFT
	} else if wm.finishable(sh, rec) {
		fire.Label = "Finish her" // DRAFT
	}
	switch _, _, _, why := wm.gunTarget(sh); {
	case fight: // beside Break off, below
	case sh.firing(), why == "":
		act(fire.Label, fire.Action)
	case rec != nil && !rec.Wreck:
		lines([]string{"They cannot fire: " + why + "."}) // DRAFT
	}
	if fight {
		row := gui.PanelRowView{Kind: "choice", Choices: []gui.PanelChoice{fire}}
		f := wm.Campaign.Fight
		if f.Breaking <= 0 {
			row.Choices = append(row.Choices, gui.PanelChoice{Action: breakOffAction, Label: fmt.Sprintf("Break off (%d fuel)", f.BreakFuel)}) // DRAFT
		}
		v.Rows = append(v.Rows, row)
		if f.Breaking > 0 {
			lines([]string{"Trying to break off."}) // DRAFT
		} else {
			if sh.staffOf(jobPilot) > 0 {
				lines([]string{"Someone is at the helm: easier to escape."}) // DRAFT
			}
		}
	}
	s.repairRows(sh, lines, act)
	return v
}

// armourWord follows a hull that has armour (DRAFT).
func armourWord(armour float64) string {
	if armour <= 0 {
		return ""
	}
	return ", armoured" // DRAFT
}

// repairRows is the Repair Hull order's part of the panel, with hull lost
// and no fight on.
func (s *MainState) repairRows(sh *playerShip, lines func([]string), act func(l, a string)) {
	switch {
	case sh.rec.HullLost <= 0 || s.wm.fighting(sh):
	case sh.repairTask() != nil:
		act("Stop repairing", repairStopAction) // DRAFT
	default:
		lines([]string{sh.repairCostLine() + " of the hull."}) // DRAFT
		act("Repair the hull", repairHullAction)               // DRAFT
	}
}

// gunPanelAction runs the guns' panel's button; false for an action not of
// this panel.
func (s *MainState) gunPanelAction(action string) bool {
	aim, aiming := strings.CutPrefix(action, aimAction)
	switch action {
	case gunFireAction, gunHoldAction, breakOffAction, repairHullAction, repairStopAction:
	default:
		if !aiming {
			return false
		}
	}
	if !s.ordersHere() || !s.aboardShip() {
		return true
	}
	sh := s.wm.shipOfState(s)
	for _, a := range aims {
		if aiming && aim == strings.ToLower(a.Label) {
			s.wm.setAim(sh, a.Aim)
		}
	}
	switch action {
	case gunHoldAction:
		s.wm.holdFire(sh, "Holding fire.") // DRAFT
	case gunFireAction:
		if why := s.wm.orderFire(sh); why != "" {
			message.PostMessage("Orders", "The guns cannot fire: "+why+".") // DRAFT
		}
	case breakOffAction:
		if why := s.wm.orderBreakOff(sh); why != "" {
			message.PostMessage("Orders", "Cannot break off: "+why+".") // DRAFT
		}
	case repairHullAction:
		if why := s.wm.orderRepairHull(sh); why != "" {
			message.PostMessage("Orders", "Cannot repair the hull: "+why+".") // DRAFT
		}
	case repairStopAction:
		sh.cancelRepairHull()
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
	if _, ok := gunsEmergency(s); ok {
		return shipAlert{}, false // that line says it
	}
	shares, works := sh.gunShares(), 0
	for _, g := range guns {
		if shares[placeOf(g)] > 0 && !sh.gunOut(g) {
			works++
		}
	}
	out, of := sh.gunsOut()
	state := "FIRING" // DRAFT
	switch {
	case sh.rec.DriveDown():
		state = "NO POWER" // DRAFT
	case !sh.anyFed():
		state = "NO MUNITIONS" // DRAFT
	case out == of || len(shares) > 0 && works == 0:
		state = "KNOCKED OUT" // DRAFT
	case len(shares) == 0:
		state = "NOBODY AT THEM" // DRAFT
	}
	x, y, z, _ := entityXYZ(guns[0])
	return shipAlert{Key: "guns", Text: "GUNS - " + state, Order: 5, At: &[3]int{x, y, z}}, true // DRAFT
}
