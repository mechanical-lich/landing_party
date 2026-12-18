package game

import (
	"fmt"
	"math/rand"
	"sort"
	"strconv"

	"github.com/mechanical-lich/landing_party/internal/campaign"
	"github.com/mechanical-lich/landing_party/internal/components"
	"github.com/mechanical-lich/landing_party/internal/lives"
	"github.com/mechanical-lich/mlge/ecs"
	"github.com/mechanical-lich/mlge/message"
)

// Exposure (docs/brainstorm/ftl_travel_plan.md, stage 3): each person awake
// through an FTL hop is exposed. The hop has a moment every exposure_every
// ticks (scheduleExposure, as it leaves); at each, everyone awake aboard
// then rolls for themselves (decision 3) and on a hit meets an outcome
// drawn by weight: shaken (a mood for days) or marked (a lasting trait).
// The rolls come from the journey's own source (Campaign.JourneyRNG), one
// per moment, people in name order, so a save mid-hop replays them.
// Every line the player reads is what the crew would say (setting
// decision 8): none says what it was.

// Exposure moment kinds and outcome ids.
const (
	eventExposure = "exposure"
	outcomeShaken = "shaken"
	outcomeMarked = "marked"
)

// scheduleExposure adds an FTL hop's exposure moments to t: one every
// exposure_every ticks, never on its last tick.
func scheduleExposure(t *campaign.Transit) {
	every := campaign.TravelCfg().ExposureEvery
	if every <= 0 {
		return
	}
	for at, k := every, 1; at < t.Ticks; at, k = at+every, k+1 {
		t.Events = append(t.Events, campaign.TransitEvent{At: at, Kind: eventExposure, Arg: strconv.Itoa(k)})
	}
}

// exposureChance is the chance a person awake rolls an outcome at one
// moment (scaled by the shield from stage 4).
func (sh *playerShip) exposureChance() float64 {
	return campaign.TravelCfg().ExposureChance * sh.shieldExposure()
}

// exposedPeople is everyone with a life awake aboard, by name, then stable
// id (the order the moment's rolls are drawn in; a stable id is random, a
// name comes from the seed).
func (sh *playerShip) exposedPeople() []*ecs.Entity {
	people := sh.people()
	sort.SliceStable(people, func(i, j int) bool {
		ni, nj := colonistName(people[i]), colonistName(people[j])
		if ni != nj {
			return ni < nj
		}
		return components.EnsureStableID(people[i]) < components.EnsureStableID(people[j])
	})
	return people
}

// exposure plays one exposure moment of sh's journey: each person awake
// aboard rolls.
func (wm *WorldManager) exposure(sh *playerShip, ev campaign.TransitEvent) {
	k, _ := strconv.Atoi(ev.Arg)
	rng := wm.Campaign.JourneyRNG(sh.rec.Transit, int64(k)*7_919)
	chance := sh.exposureChance()
	for _, e := range sh.exposedPeople() {
		if rng.Float64() >= chance {
			continue
		}
		wm.exposeOutcome(sh, e, rollOutcome(rng), rng)
	}
	wm.exposeRobots(sh, rng, chance) // stage 5: their own table
	wm.shipRoll(sh, rng)             // stage 5: the ship's own roll
}

// rollOutcome draws an outcome id by the tuning's weights.
func rollOutcome(rng *rand.Rand) string {
	out := campaign.TravelCfg().Outcomes
	total := 0
	for _, o := range out {
		total += max(o.Weight, 0)
	}
	if total == 0 {
		return outcomeShaken
	}
	n := rng.Intn(total)
	for _, o := range out {
		if n -= max(o.Weight, 0); n < 0 {
			return o.ID
		}
	}
	return outcomeShaken
}

// exposeOutcome gives e the outcome id. A mark they all have, or none left
// to give, is shaken instead. Outcomes from later stages fall back to
// shaken until they are built.
func (wm *WorldManager) exposeOutcome(sh *playerShip, e *ecs.Entity, id string, rng *rand.Rand) {
	l := components.LifeOf(e)
	if l == nil {
		return
	}
	name := colonistName(e)
	if id == outcomeMarked {
		var free []lives.Trait
		for _, t := range lives.Get().Marks() {
			if !lives.HasTrait(l, t.ID) {
				free = append(free, t)
			}
		}
		if len(free) > 0 {
			t := free[rng.Intn(len(free))]
			if lives.Mark(e, t.ID) {
				lives.RecomputeMood(l, stasisNow())
				message.PostMessage(wm.shipWord(sh), fmt.Sprintf("%s is not the same since the hop: %s.", name, lowerFirst(t.Name))) // DRAFT
				if wm.Campaign != nil {
					wm.Campaign.RecordLive("marked_by_hop", wm.Campaign.ShipLocation(sh.rec),
						map[string]string{"colonist": name, "mark": lowerFirst(t.Name)})
				}
				return
			}
		}
	}
	if extra := wm.laterOutcome(sh, e, id, rng); extra {
		return
	}
	lives.AddMood(l, lives.MoodFTLShaken, stasisNow())
	message.PostMessage(wm.shipWord(sh), fmt.Sprintf("%s says they slept badly since the hop.", name)) // DRAFT
}
