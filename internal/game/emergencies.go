package game

import (
	"fmt"
	"maps"
	"slices"

	"github.com/mechanical-lich/landing_party/internal/workerai"
)

// The emergencies aboard a ship, in one place (ship_combat_plan.md, stage 1,
// piece 3b): everything urgent, each with its kind, its place and how urgent
// it is, worked out from the ship when asked and never saved. One is over
// when it is no longer in the list. The alerts read it (ship_alerts.go), and
// a fight tells the ship's log as each begins and ends (noteEmergencies).
// Nobody acts on it but the player and the jobs that do already.

// emergency is one thing wrong aboard: an alert with what the log says of it.
type emergency struct {
	shipAlert
	// Begins and Over are the log's lines (DRAFT; "" where the ship says it
	// already as it happens).
	Begins, Over string
}

// emergencySources is every kind of emergency: each reads the ship whose
// deck s is, and changes nothing.
var emergencySources = []func(s *MainState) (emergency, bool){
	func(s *MainState) (emergency, bool) {
		a, ok := breachAlert(s)
		return emergency{a, "", "The hull is closed again."}, ok // DRAFT
	},
	func(s *MainState) (emergency, bool) {
		a, ok := airAlert(s)
		return emergency{a, "", "There is air in every room again."}, ok // DRAFT
	},
	downEmergency,
	gunsEmergency,
	stationsEmergency,
	hullEmergency,
	podlessEmergency,
}

// emergencies is what is wrong aboard sh now; her deck need not be on screen.
func (wm *WorldManager) emergencies(sh *playerShip) []emergency {
	if wm.Campaign == nil || sh == nil || sh.rec == nil || sh.ms == nil || sh.level() == nil {
		return nil
	}
	var out []emergency
	for _, src := range emergencySources {
		if e, ok := src(sh.ms); ok {
			out = append(out, e)
		}
	}
	return out
}

// downEmergency is someone of the player's awake aboard and down with their
// wounds: in a fight or not (the owner, 2026-12-23), on any ship of the
// player's, on its own deck. Not a prisoner, a guest or anyone of another
// people's, nor anyone in a pod or on a site.
func downEmergency(s *MainState) (emergency, bool) {
	sh := s.wm.shipOfState(s)
	n, first := 0, ""
	var at [3]int
	for _, e := range sh.colonists() {
		if workerai.IsDown(e) {
			if n++; n == 1 {
				first, at = colonistName(e), placeOf(e)
			}
		}
	}
	if n == 0 {
		return emergency{}, false
	}
	return emergency{shipAlert{Key: "down", Text: fmt.Sprintf("DOWN: %d OF THE CREW", n), Order: 2, At: &at}, // DRAFT
		first + " is down.", "Nobody is down any more."}, true // DRAFT
}

// gunsEmergency is a fight with no gun aboard that can fire: every one
// knocked out, or no munitions for any.
func gunsEmergency(s *MainState) (emergency, bool) {
	sh := s.wm.shipOfState(s)
	if !s.wm.fighting(sh) {
		return emergency{}, false
	}
	guns := sh.guns()
	out, of := sh.gunsOut()
	if of == 0 || out < of && sh.anyFed() {
		return emergency{}, false
	}
	text := "GUNS - NO MUNITIONS" // DRAFT
	if out == of {
		text = "GUNS - KNOCKED OUT" // DRAFT
	}
	at := placeOf(guns[0])
	return emergency{shipAlert{Key: "guns", Text: text, Order: 3, At: &at}, "No gun aboard can fire.", ""}, true // DRAFT
}

// stationsEmergency is the drive or life support damaged in a fight.
func stationsEmergency(s *MainState) (emergency, bool) {
	sh := s.wm.shipOfState(s)
	r := sh.record()
	if r == nil || r.DriveHurt <= 0 && r.AirHurt <= 0 {
		return emergency{}, false
	}
	a := shipAlert{Key: "damage", Text: "DAMAGED: DRIVE", Order: 6} // DRAFT
	if d := sh.drive(); d != nil {
		at := placeOf(d)
		a.At = &at
	}
	if r.AirHurt > 0 {
		if u := sh.airUnits(); len(u) > 0 {
			at := placeOf(u[0])
			a.At = &at
		}
		if a.Text = "DAMAGED: LIFE SUPPORT"; r.DriveHurt > 0 { // DRAFT
			a.Text = "DAMAGED: DRIVE, LIFE SUPPORT" // DRAFT
		}
	}
	return emergency{a, "", ""}, true
}

// hullEmergency is a hull that is nearly gone (hull_low of it left or less),
// or gone. In a fight the fight's own line gives the number.
func hullEmergency(s *MainState) (emergency, bool) {
	sh := s.wm.shipOfState(s)
	r := sh.record()
	if r == nil || r.HullLost <= 0 || float64(r.HullLeft()) > fightCfg().HullLow*float64(r.FullHull()) {
		return emergency{}, false
	}
	if s.wm.fighting(sh) && !s.wm.beaten(sh) {
		return emergency{shipAlert{Key: "hull", Text: "HULL LOW - BREAK OFF OR FINISH IT", Order: 1}, "The hull is nearly gone.", ""}, true // DRAFT
	}
	text := fmt.Sprintf("HULL LOW: %d OF %d", r.HullLeft(), r.FullHull()) // DRAFT
	if s.wm.beaten(sh) {
		text = "NO HULL LEFT - MEND IT TO TRAVEL" // DRAFT
	}
	if r.Apart > 0 {
		text = "BREAKING UP IN " + apartTime(r.Apart) + " - HOLD HER"                                         // DRAFT (ship_lost.go)
		return emergency{shipAlert{Key: "hull", Text: text, Order: -2}, "The hull is nearly gone.", ""}, true // DRAFT
	}
	return emergency{shipAlert{Key: "hull", Text: text, Order: 1}, "The hull is nearly gone.", "The hull will hold again."}, true // DRAFT
}

// podlessEmergency is people awake aboard a ship coming apart who have no pod
// to go to: they die with her if they stay (ship_lost.go).
func podlessEmergency(s *MainState) (emergency, bool) {
	sh := s.wm.shipOfState(s)
	if r := sh.record(); r == nil || r.Apart <= 0 || len(sh.podless) == 0 {
		return emergency{}, false
	}
	return emergency{shipAlert{Key: "no_pod", Text: fmt.Sprintf("NO POD FOR %d - SEND THEM OFF", len(sh.podless)), Order: -1}, "", ""}, true // DRAFT
}

// noteEmergencies tells sh's log of each emergency that has begun or ended
// since the last look, at a fight's look and through the clearing up. The
// first look after a load is not told: it was before the save.
func (wm *WorldManager) noteEmergencies(sh *playerShip) {
	now := map[string]emergency{}
	for _, e := range wm.emergencies(sh) {
		now[e.Key] = e
		if _, was := sh.emergencies[e.Key]; !was && sh.emergencies != nil && e.Begins != "" {
			wm.report(sh, wm.shipWord(sh), e.Begins, false)
		}
	}
	for _, k := range emergencyOrder(sh.emergencies) {
		if _, still := now[k]; !still && sh.emergencies[k].Over != "" {
			wm.report(sh, wm.shipWord(sh), sh.emergencies[k].Over, false)
		}
	}
	sh.emergencies = now
}

// emergencyOrder is the kinds in m, in an order that does not change.
func emergencyOrder(m map[string]emergency) []string {
	return slices.Sorted(maps.Keys(m))
}
