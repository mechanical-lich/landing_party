package game

import (
	"fmt"
	"log"
	"math/rand"

	"github.com/mechanical-lich/landing_party/internal/campaign"
	"github.com/mechanical-lich/landing_party/internal/components"
	"github.com/mechanical-lich/landing_party/internal/factory"
	"github.com/mechanical-lich/landing_party/internal/history"
	"github.com/mechanical-lich/landing_party/internal/lives"
	"github.com/mechanical-lich/landing_party/internal/workerai"
	"github.com/mechanical-lich/landing_party/internal/world"
	"github.com/mechanical-lich/ml-rogue-lib/pkg/rlcomponents"
	"github.com/mechanical-lich/mlge/ecs"
	"github.com/mechanical-lich/mlge/message"
	"github.com/mechanical-lich/mlge/task"
)

// The rare outcomes (docs/brainstorm/ftl_travel_plan.md, stage 5), all from
// an awake FTL hop's exposure moments (exposure.go):
//
//   - changed: a person comes back wrong (Life.Changed): they break without
//     the low mood, sour on everyone near and draw others to them
//     (workerai.changedPresence). Nothing shows it.
//   - robots (decision 6): a robot awake rolls the same chance on its own
//     table: corrupt (works at half speed, its look darkened) or turned
//     (stops answering orders, its look darkened).
//   - the ship itself: at each moment the ship rolls a little for everyone
//     awake aboard (decision 3), scaled by the shield. A haunt leaves a found
//     thing somewhere aboard: nobody works within shun_reach of it, and
//     everyone aboard takes the ship_wrong mood each day until it is
//     destroyed (a Mine order: decision 4, found and removed). An
//     incursion, only on a long hop behind a shield that is not sound, puts
//     hostiles aboard mid-hop.
//
// Every line the player reads is what the crew saw (setting decision 8).

// Outcome ids of stage 5.
const (
	outcomeChanged   = "changed"
	outcomeCorrupt   = "corrupt"
	outcomeTurned    = "turned"
	outcomeHaunt     = "haunt"
	outcomeIncursion = "incursion"
)

// foundThings are the blueprints a haunt leaves (props row y = 64);
// transitThings the hostiles of an incursion (transit_32x48).
var (
	foundThings   = []string{"found_stone", "found_growth", "found_stain", "found_door"}
	transitThings = []string{"transit_shade", "transit_crawler", "transit_tall_one", "transit_flicker"}
)

// corruptRobotTexture is the robots sheet darkened (the plan's Art).
const corruptRobotTexture = "robots_corrupt"

// laterOutcome is exposure.go's hook: a person changed (true when it was).
func (wm *WorldManager) laterOutcome(sh *playerShip, e *ecs.Entity, id string, rng *rand.Rand) bool {
	if id != outcomeChanged {
		return false
	}
	l := components.LifeOf(e)
	if l == nil || l.Changed {
		return false // changed already: shaken, as anyone
	}
	l.Changed = true
	name := colonistName(e)
	message.PostMessage(wm.shipWord(sh), fmt.Sprintf("%s came out of the hop very quiet.", name)) // DRAFT
	wm.Campaign.RecordLive("changed_by_hop", wm.Campaign.ShipLocation(sh.rec), map[string]string{"colonist": name})
	return true
}

// robotsAboard are the robots awake aboard (workers with no life), by name.
func (sh *playerShip) robotsAboard() []*ecs.Entity {
	var out []*ecs.Entity
	for _, e := range sh.colonists() {
		if components.LifeOf(e) == nil {
			out = append(out, e)
		}
	}
	return out
}

// exposeRobots rolls each robot awake aboard sh at one moment.
func (wm *WorldManager) exposeRobots(sh *playerShip, rng *rand.Rand, chance float64) {
	for _, e := range sh.robotsAboard() {
		if rng.Float64() >= chance {
			continue
		}
		wm.robotOutcome(e, rollFrom(rng, campaign.TravelCfg().RobotOutcomes, outcomeCorrupt))
	}
}

// robotCorrupt reports a robot already gone wrong.
func robotCorrupt(e *ecs.Entity) bool {
	ac, ok := e.GetComponent(components.Appearance).(*components.AppearanceComponent)
	return ok && ac.Resource == corruptRobotTexture
}

// robotOutcome corrupts or turns a robot (once: a robot already wrong is
// left as it is).
func (wm *WorldManager) robotOutcome(e *ecs.Entity, id string) {
	if robotCorrupt(e) {
		return
	}
	if ac, ok := e.GetComponent(components.Appearance).(*components.AppearanceComponent); ok {
		ac.Resource = corruptRobotTexture // the same cell, darkened
	}
	name := colonistName(e)
	wc, _ := e.GetComponent(components.Worker).(*components.WorkerComponent)
	switch id {
	case outcomeTurned:
		if wc != nil {
			wc.AllowedTasks = []task.TaskAction{} // takes no work: stops answering orders
			if wc.CurrentTask != nil && !wc.CurrentTask.Completed && wc.CurrentTask.Interruptible {
				wc.CurrentTask.ReQueue()
			}
			wc.CurrentTask = nil
		}
		message.PostMessage(wm.shipWord(wm.shipOfEntity(e)), fmt.Sprintf("%s has stopped answering orders since the hop.", name)) // DRAFT
	default:
		if wc != nil {
			if wc.WorkMult == 0 {
				wc.WorkMult = 1
			}
			wc.WorkMult *= 0.5
		}
		message.PostMessage(wm.shipWord(wm.shipOfEntity(e)), fmt.Sprintf("%s has been working wrongly since the hop.", name)) // DRAFT
	}
}

// rollFrom draws an outcome id by weight from table (def when empty).
func rollFrom(rng *rand.Rand, table []campaign.OutcomeWeight, def string) string {
	total := 0
	for _, o := range table {
		total += max(o.Weight, 0)
	}
	if total == 0 {
		return def
	}
	n := rng.Intn(total)
	for _, o := range table {
		if n -= max(o.Weight, 0); n < 0 {
			return o.ID
		}
	}
	return def
}

// shipRoll is sh's own roll at one moment: a little for everyone awake
// aboard, scaled by the shield.
func (wm *WorldManager) shipRoll(sh *playerShip, rng *rand.Rand) {
	cfg := campaign.TravelCfg()
	n := len(sh.awakeAboard())
	if n == 0 || rng.Float64() >= cfg.ShipChancePerAwake*float64(n)*sh.shieldExposure() {
		return
	}
	id := rollFrom(rng, cfg.ShipOutcomes, outcomeHaunt)
	t := sh.rec.Transit
	long := t != nil && t.Ticks >= cfg.LongHopDays*history.TicksPerDay
	if id == outcomeIncursion && (!long || sh.shieldBand() == shieldSound) {
		id = outcomeHaunt // something comes through only on a long hop behind a poor shield
	}
	switch id {
	case outcomeIncursion:
		wm.incursion(sh, rng)
	default:
		wm.haunt(sh, rng)
	}
}

// floorTiles is every open floor tile of the ship's deck a walker in the
// start room can reach, outside the start room, in a fixed order.
func (sh *playerShip) floorTiles() [][3]int {
	lvl := sh.level()
	if lvl == nil {
		return nil
	}
	hx, hy, hz := sh.hull().Center()
	reach := reachTiles(lvl, hx, hy, hz)
	var out [][3]int
	for y := 0; y < lvl.Height; y++ {
		for x := 0; x < lvl.Width; x++ {
			if _, ok := reach[[2]int{x, y}]; !ok || absI(x-hx) <= 3 && absI(y-hy) <= 3 {
				continue
			}
			if lvl.GetEntityAt(x, y, hz) == nil {
				out = append(out, [3]int{x, y, hz})
			}
		}
	}
	return out
}

// haunt leaves a found thing on a tile aboard sh.
func (wm *WorldManager) haunt(sh *playerShip, rng *rand.Rand) {
	tiles := sh.floorTiles()
	if len(tiles) == 0 {
		return
	}
	at := tiles[rng.Intn(len(tiles))]
	e, err := factory.Create(foundThings[rng.Intn(len(foundThings))], at[0], at[1], at[2])
	if err != nil {
		log.Printf("[ftl] haunt: %v", err)
		return
	}
	sh.level().AddEntity(e)
	message.PostMessage(wm.shipWord(sh), "The crew say one part of the ship feels wrong since the hop.") // DRAFT
	wm.Campaign.RecordLive("ship_unsettled", wm.Campaign.ShipLocation(sh.rec), nil)
	wm.fastForward = false
}

// incursion puts one to three hostiles aboard sh, together, on a tile away
// from the start room.
func (wm *WorldManager) incursion(sh *playerShip, rng *rand.Rand) {
	tiles := sh.floorTiles()
	if len(tiles) == 0 {
		return
	}
	at := tiles[rng.Intn(len(tiles))]
	lvl := sh.level()
	n := 1 + rng.Intn(3)
	for i := 0; i < n; i++ {
		x, y, z := freeLandingTile(lvl, at[0], at[1], at[2])
		e, err := factory.Create(transitThings[rng.Intn(len(transitThings))], x, y, z)
		if err != nil {
			log.Printf("[ftl] incursion: %v", err)
			return
		}
		lvl.AddEntity(e)
	}
	message.PostMessage("Alert", "Something is aboard "+wm.theShip(sh)+".") // DRAFT
	wm.Campaign.RecordLive("came_through_hop", wm.Campaign.ShipLocation(sh.rec), nil)
	wm.fastForward = false
}

// foundAboard is the found things aboard the ship.
func (sh *playerShip) foundAboard() []*ecs.Entity {
	lvl := sh.level()
	if lvl == nil {
		return nil
	}
	var out []*ecs.Entity
	for _, list := range [][]*ecs.Entity{lvl.StaticEntities, lvl.Entities} {
		for _, e := range list {
			if e.HasComponent(components.FoundThing) && !e.HasComponent(rlcomponents.Dead) {
				out = append(out, e)
			}
		}
	}
	return out
}

// shunned is workerai.Shunned: on a ship, a tile within shun_reach of a
// found thing aboard and not the thing's own (the order to destroy it is
// taken).
func (wm *WorldManager) shunned(level *world.Level, x, y, z int) bool {
	sh := wm.shipOfLevel(level)
	if sh == nil {
		return false
	}
	r := campaign.TravelCfg().ShunReach
	for _, e := range sh.foundAboard() {
		pc, ok := entityPos(e)
		if !ok || pc.GetZ() != z || (pc.GetX() == x && pc.GetY() == y) {
			continue
		}
		if absI(pc.GetX()-x) <= r && absI(pc.GetY()-y) <= r {
			return true
		}
	}
	return false
}

// hauntDaily is the day's weight of a found thing aboard: everyone on a
// ship with one takes the ship_wrong mood while it remains (decision 4: it
// does not fade by itself).
func (wm *WorldManager) hauntDaily() {
	now := stasisNow()
	for _, sh := range wm.ships {
		if len(sh.foundAboard()) == 0 {
			continue
		}
		for _, e := range sh.people() {
			lives.AddMood(components.LifeOf(e), lives.MoodShipWrong, now)
		}
	}
}

// installStrangeHooks points workerai at the world manager's rules.
func (wm *WorldManager) installStrangeHooks() {
	workerai.Shunned = wm.shunned
}
