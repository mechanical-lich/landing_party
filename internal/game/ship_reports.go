package game

import (
	"fmt"
	"strings"

	"github.com/mechanical-lich/landing_party/internal/audio"
	"github.com/mechanical-lich/landing_party/internal/components"
	"github.com/mechanical-lich/landing_party/internal/config"
	"github.com/mechanical-lich/landing_party/internal/world"
	"github.com/mechanical-lich/mlge/ecs"
	"github.com/mechanical-lich/mlge/message"
)

// A ship's reports (docs/brainstorm/multiple_ships_plan.md, stage 6,
// decisions 19, 20, 22 and 26). What happens aboard a ship of the player's
// is posted to the message log as before and kept in the ship's own log
// (campaign.Ship.Reports), saved, read on the Ships tab. Some of it stops a
// fast forward: a death aboard, someone starting to starve, prisoners
// breaking out, a route stopped short (and, as before, an arrival, an
// encounter and an attack). A stop also holds the fast forward that runs by
// itself with nobody to play (autoHeld) until the player sets it again.
// With one ship it is the same, but no line names the ship.

// report posts text from sh under sender and keeps it in sh's log; stop
// ends a fast forward and sounds the alert.
func (wm *WorldManager) report(sh *playerShip, sender, text string, stop bool) {
	message.PostMessage(sender, text)
	wm.logShip(sh, text, stop)
}

// logShip keeps text in sh's log without posting it (the line was posted
// already); stop as report.
func (wm *WorldManager) logShip(sh *playerShip, text string, stop bool) {
	if sh == nil || wm.Campaign == nil {
		return
	}
	sh.rec.AddReport(wm.Campaign.StarDate, text)
	if stop {
		wm.stopForReport()
	}
}

// stopForReport ends the player's fast forward and holds the one that runs
// by itself, with the alert's sound.
func (wm *WorldManager) stopForReport() {
	if wm.AnyInTransit() && (wm.fastForward || wm.nobodyToPlay()) {
		audio.PlayGlobal("notify")
	}
	wm.fastForward = false
	if wm.AnyInTransit() {
		wm.autoHeld = true
	}
}

// aboardWord is " aboard the <ship>" with two or more ships, "" with one.
func (wm *WorldManager) aboardWord(sh *playerShip) string {
	if !wm.manyShips() || sh == nil {
		return ""
	}
	return " aboard the " + sh.title() // DRAFT
}

// woundDeathAboard reports whether the person who died of a wound is aboard
// a ship of the player's, whose death line the ship's report gives instead
// (wounds.go). Set by NewWorldManager.
var woundDeathAboard func(e *ecs.Entity) bool

// reportDeath is a person's death aboard sh (from the level's death hook,
// lore_recorder.go): "Oren has died of infection." or "Oren has died,
// killed by a xeno.", naming the ship with two or more. It stops a fast
// forward.
func (wm *WorldManager) reportDeath(sh *playerShip, e *ecs.Entity, killer string) {
	cause := ""
	if wc := components.WoundsOf(e); wc != nil && wc.DiedOf != "" {
		cause = " of " + wc.DiedOf
	} else if killer != "" {
		cause = ", killed by " + killer
	}
	wm.report(sh, "Crew", fmt.Sprintf("%s has died%s%s.", colonistName(e), wm.aboardWord(sh), cause), true) // DRAFT
}

// starvingReportTicks is how long someone aboard must go starving before it
// is reported (config's shipStarvingReportTicks).
func starvingReportTicks() int {
	return positiveOr(config.Global().ShipStarvingReportTicks, shipWatchEvery)
}

// shipWatchEvery is how often, in ticks, the ships are looked over for
// someone starving.
const shipWatchEvery = 30

// watchShips looks over every ship of the player's for someone starving:
// starving for starvingReportTicks is reported once, and again only after
// they have eaten (no longer hungry) and starved anew. The first look after
// a load counts whoever is starving as told (resumedFromSave).
func (wm *WorldManager) watchShips() {
	if wm.Campaign == nil || wm.Campaign.StarTick%shipWatchEvery != 0 {
		return
	}
	if wm.starving == nil {
		wm.starving = map[*ecs.Entity]int{}
	}
	seen := map[*ecs.Entity]bool{}
	for _, sh := range wm.ships {
		var told []string
		for _, e := range sh.people() {
			nc, _ := e.GetComponent(components.Needs).(*components.NeedsComponent)
			if nc == nil {
				continue
			}
			seen[e] = true
			switch {
			case nc.IsStarving():
				if _, known := wm.starving[e]; !known && wm.starvingAtLoad {
					wm.starving[e] = -1 // starving before the save: told then
				}
				if t := wm.starving[e]; t >= 0 {
					t += shipWatchEvery
					if t >= starvingReportTicks() {
						told = append(told, colonistName(e))
						t = -1 // told this bout
					}
					wm.starving[e] = t
				}
			case !nc.IsHungry():
				delete(wm.starving, e) // fed: the bout is over
			}
		}
		if len(told) > 0 {
			wm.report(sh, "Alert", fmt.Sprintf("%s %s starving%s.", strings.Join(told, ", "), isAre(len(told)), wm.aboardWord(sh)), true) // DRAFT
		}
	}
	wm.starvingAtLoad = false
	for e := range wm.starving {
		if !seen[e] {
			delete(wm.starving, e) // gone from every ship
		}
	}
}

// isAre is "is" for one, "are" for more.
func isAre(n int) string {
	if n == 1 {
		return "is"
	}
	return "are"
}

// reportOn is report for the ship whose level is level; a level that is no
// ship of the player's (a boarded deck) only posts.
func (wm *WorldManager) reportOn(level *world.Level, sender, text string, stop bool) {
	if sh := wm.shipOfLevel(level); sh != nil {
		wm.report(sh, sender, text, stop)
		return
	}
	message.PostMessage(sender, text)
}

// resumedFromSave marks wm as made from a loaded save: whoever is starving
// at the first look over the ships is not reported again (the bout is not
// in the save, and was reported before it if it ran long enough).
func (wm *WorldManager) resumedFromSave() { wm.starvingAtLoad = true }
