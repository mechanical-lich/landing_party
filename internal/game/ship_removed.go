package game

import (
	"fmt"
	"log"
	"strings"

	"github.com/mechanical-lich/landing_party/internal/campaign"
	"github.com/mechanical-lich/landing_party/internal/settlement"
	"github.com/mechanical-lich/mlge/ecs"
	"github.com/mechanical-lich/mlge/message"
)

// A ship of the player's taken out of the game (docs/brainstorm/
// ship_combat_plan.md, "The build of stage 3", piece 1). In play a ship is
// lost by coming apart (ship_lost.go); RemoveShip is only the console's
// "ship lose [id]".
//
// letGoShip is the part a lost ship and a removed one share: she stops being
// the player's and everything that waited on her is dropped, but her entry
// in the campaign's list, her level and whoever and whatever is aboard are
// left as they were. RemoveShip then drops those too.

// goneShip says who and what went with a ship removed.
type goneShip struct {
	Title                    string
	Awake, Asleep, Prisoners int
}

// letGoShip takes sh from the player: her entry has no owner and no orders,
// she is no longer one of wm.ships, and dropped with her are
//
//   - a fight she is in (ended as beaten; the other ship goes on);
//   - her orbit (a world with nobody on it is frozen, as on leaving it);
//   - her route and her guns' orders;
//   - the meetings waiting for her, up or in the queue, and the incidents
//     aboard;
//   - her settlement, so her orders to her crew;
//   - what was being counted about her people.
//
// The next ship in the list comes into view when she was, none with none
// left. If her deck is on screen its state goes to the dashboard by itself.
// Nobody is hurt, moved, grieved for or written of in Legends: whoever
// should live must be off her before, whoever should die, dead. Call it
// between ticks (as settleClaims runs), never while the ships are stepped.
func (wm *WorldManager) letGoShip(sh *playerShip) error {
	c := wm.Campaign
	id := sh.rec.ID
	first := len(wm.ships) > 0 && wm.ships[0] == sh
	if wm.fighting(sh) {
		c.EndFight(campaign.FightBeaten, 0)
	}
	if c.Fight != nil && c.Fight.ShipID == id {
		c.Fight = nil
	}
	if err := wm.leaveOrbit(sh); err != nil {
		return err
	}

	if e := c.Encounter; e.Pending() && wm.encounterShip(e) == sh {
		c.Encounter = nil
	}
	var queue []*campaign.Encounter
	for _, e := range c.EncounterQueue {
		if wm.encounterShip(e) != sh {
			queue = append(queue, e)
		}
	}
	c.EncounterQueue = queue
	var incidents []Incident
	for _, inc := range wm.incidents {
		// One raised while there was one ship names none: the first's.
		if inc.LocationID == "" && (inc.ShipID == id || inc.ShipID == "" && first) {
			continue
		}
		incidents = append(incidents, inc)
	}
	wm.incidents = incidents
	delete(wm.lastDamage, shipStop(id))
	if first {
		delete(wm.lastDamage, "")
	}
	if wm.arrivedShip == id {
		wm.arrived, wm.arrivedShip = false, ""
	}

	lvl := sh.level()
	if lvl != nil {
		aboard := map[*ecs.Entity]bool{}
		for _, e := range lvl.Entities {
			aboard[e] = true
			delete(wm.starving, e)
			delete(wm.unfed, e)
			delete(wm.cellReach, e)
		}
		var pods []podEntry
		for _, p := range wm.podQueue {
			if !aboard[p.e] {
				pods = append(pods, p)
			}
		}
		wm.podQueue = pods
		delete(wm.prisonLevels, lvl)
		delete(wm.unguarded, lvl)
	}
	delete(settlement.Settlements, sh.name())

	sh.rec.Owner = campaign.OwnerNone
	sh.rec.Route, sh.rec.RouteFrom, sh.rec.FireOn = nil, "", ""
	ships := make([]*playerShip, 0, len(wm.ships))
	for _, o := range wm.ships {
		if o != sh {
			ships = append(ships, o)
		}
	}
	wm.ships = ships
	if !wm.AnyInTransit() {
		wm.fastForward, wm.autoHeld = false, false
	}

	if wm.lastPlace == shipStop(id) {
		wm.lastPlace = ""
	}
	if wm.host == sh.ms {
		wm.host = nil
	}
	if sh.ms != nil {
		sh.ms.shipGone = true
	}
	if wm.view.ship == id {
		wm.view.ship = ""
		if len(wm.ships) > 0 {
			if err := wm.setViewShip(wm.ships[0].rec.ID); err != nil {
				log.Printf("[ship] %s into view: %v", wm.ships[0].rec.ID, err)
			}
		}
	}
	return nil
}

// leaveOrbit takes sh out of orbit where it is: the level left is frozen
// unless one of the player's is on it, it is viewed, or another ship of
// theirs is over it, as on a jump (leave).
func (wm *WorldManager) leaveOrbit(sh *playerShip) error {
	id := sh.orbitID
	if ms := wm.loaded[id]; id != "" && ms != nil && !isStaffed(ms) && id != wm.view.world && !wm.otherShipOrbiting(sh, id) {
		if err := wm.Freeze(wm.Campaign.Locations[id], ms); err != nil {
			return err
		}
	}
	sh.orbitID = ""
	wm.forgetLanding(id)
	return nil
}

// RemoveShip takes ship id of the player's out of the game with everyone
// and everything aboard: those awake, the sleepers in her pods, the
// prisoners, her hold. They are gone, not dead: no grief, no graves, no
// Legends line. Her level's file goes at the next save. Refused in the
// guided first landing, which has nothing for a run with no ship.
func (wm *WorldManager) RemoveShip(id string) (goneShip, error) {
	sh := wm.shipByID(id)
	switch {
	case sh == nil:
		return goneShip{}, errNoShip
	case wm.Campaign.TutorialActive():
		return goneShip{}, fmt.Errorf("not during the tutorial") // DRAFT
	}
	gone := goneShip{Title: sh.title(), Awake: len(sh.awakeAboard()), Asleep: sh.sleepersLeft(), Prisoners: len(prisonersOn(sh.level()))}
	if err := wm.letGoShip(sh); err != nil {
		return goneShip{}, err
	}
	wm.Campaign.DropShip(id)
	return gone, nil
}

// leaveGoneShip is this deck's ship gone while it was on screen: to the
// dashboard.
func (s *MainState) leaveGoneShip() {
	if s.rogueEntity != nil {
		s.exitRogueMode()
	}
	s.openDashboard()
}

// loseShip is the console's "ship lose [id]": the ship named, or the one in
// view, removed with all aboard; the run ends if that was everyone.
func (cm *CheatModal) loseShip(args []string) {
	wm := cm.ms.wm
	if wm == nil {
		message.PostMessage("cheat", "ship lose: needs a campaign")
		return
	}
	id := wm.view.ship
	if len(args) > 0 {
		id = strings.TrimSpace(args[0])
	}
	gone, err := wm.RemoveShip(id)
	if err != nil {
		message.PostMessage("cheat", "ship lose: "+err.Error())
		return
	}
	message.PostMessage("cheat", fmt.Sprintf("%s is gone, with %d awake, %d asleep, %d prisoners and her hold. Ships left: %d", gone.Title, gone.Awake, gone.Asleep, gone.Prisoners, len(wm.ships)))
	wm.checkRunOver()
}
