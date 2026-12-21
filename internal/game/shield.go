package game

import (
	"fmt"
	"log"
	"math"
	"strconv"

	"github.com/mechanical-lich/landing_party/internal/campaign"
	"github.com/mechanical-lich/landing_party/internal/components"
	"github.com/mechanical-lich/landing_party/internal/crafting"
	"github.com/mechanical-lich/landing_party/internal/factory"
	"github.com/mechanical-lich/landing_party/internal/ship"
	"github.com/mechanical-lich/landing_party/internal/world"
	"github.com/mechanical-lich/ml-rogue-lib/pkg/rlcomponents"
	"github.com/mechanical-lich/mlge/ecs"
	"github.com/mechanical-lich/mlge/message"
)

// The transit shield (docs/brainstorm/ftl_travel_plan.md, stage 4): a
// structure aboard the ship whose condition (0 to 100) is its health. Each
// FTL hop wears it by its fuel, never below the stations' shield_floor;
// regular speed and gates do not. The Engineer repairs it (the
// feed-station recipe repair_shield, OnStationFed), ordering it unasked
// (ship_stations_plan.md, stage 2a; ship_posts.go). Sound,
// it leaves exposure as it is; worn, exposure rises; failing (or gone),
// exposure is at its worst and the pods start to fail: each occupied pod
// may open mid-hop, its sleeper riding the rest awake. A sound shield with
// everyone asleep is the safe case, and still goes wrong very rarely
// (decision 8): one pod opens.

const shieldBlueprint = "transit_shield"

// Shield bands.
const (
	shieldSound   = "sound"
	shieldWorn    = "worn"
	shieldFailing = "failing"
)

// Shield sprites on colony_structures (the plan's Art).
var shieldSpriteX = map[string]int{shieldSound: 160, shieldWorn: 192, shieldFailing: 224}

const shieldSpriteY = 192

// Journey moment kind: a pod opens.
const eventPodOpens = "pod_opens"

// seedShield places the starting hull's shield (a human run's ship).
func seedShield(lvl *world.Level, h *ship.Hull) {
	at := h.ShieldSpot()
	e, err := factory.Create(shieldBlueprint, at[0], at[1], at[2])
	if err != nil {
		log.Printf("[ftl] shield: %v", err)
		return
	}
	lvl.AddEntity(e)
}

// shield is the ship's shield in the best condition, nil with none.
func (sh *playerShip) shield() *ecs.Entity {
	lvl := sh.level()
	if lvl == nil {
		return nil
	}
	var best *ecs.Entity
	bestH := -1
	for _, list := range [][]*ecs.Entity{lvl.StaticEntities, lvl.Entities} {
		for _, e := range list {
			if e.Blueprint != shieldBlueprint || e.HasComponent(rlcomponents.Dead) || !e.HasComponent(rlcomponents.Health) {
				continue
			}
			if h := e.GetComponent(rlcomponents.Health).(*rlcomponents.HealthComponent).Health; h > bestH {
				best, bestH = e, h
			}
		}
	}
	return best
}

// shieldCondition is the ship's shield's condition, 0 to 100 (0 with none).
func (sh *playerShip) shieldCondition() int {
	e := sh.shield()
	if e == nil {
		return 0
	}
	hc := e.GetComponent(rlcomponents.Health).(*rlcomponents.HealthComponent)
	return shieldPercent(hc)
}

func shieldPercent(hc *rlcomponents.HealthComponent) int {
	if hc.MaxHealth <= 0 {
		return 0
	}
	return max(0, min(100, hc.Health*100/hc.MaxHealth))
}

// shieldBand is the condition's band.
func shieldBand(cond int) string {
	cfg := campaign.TravelCfg().Shield
	switch {
	case cond > cfg.SoundAbove:
		return shieldSound
	case cond < cfg.FailingBelow:
		return shieldFailing
	}
	return shieldWorn
}

// shieldBand is the ship's shield's band (failing with none).
func (sh *playerShip) shieldBand() string { return shieldBand(sh.shieldCondition()) }

// setShieldSprite draws a shield by its band.
func setShieldSprite(e *ecs.Entity) {
	if e == nil || !e.HasComponent(components.Appearance) || !e.HasComponent(rlcomponents.Health) {
		return
	}
	ac := e.GetComponent(components.Appearance).(*components.AppearanceComponent)
	ac.SpriteX, ac.SpriteY = shieldSpriteX[shieldBand(shieldPercent(e.GetComponent(rlcomponents.Health).(*rlcomponents.HealthComponent)))], shieldSpriteY
}

// hasShieldRun reports a ship that keeps a shield (a human run's: the
// sleepers and the awake are what it protects).
func (sh *playerShip) hasShieldRun() bool { return sh.hasPods() }

// shieldWear is how much an FTL hop costing fuel wears the shield.
func shieldWear(fuel int) int {
	return int(math.Round(float64(fuel) * campaign.TravelCfg().Shield.WearPerFuel))
}

// wearShield takes an FTL hop's wear off the ship's shield.
func (sh *playerShip) wearShield(fuel int) {
	e := sh.shield()
	if e == nil {
		return
	}
	hc := e.GetComponent(rlcomponents.Health).(*rlcomponents.HealthComponent)
	before := sh.shieldBand()
	floor := stationsCfg().ShieldFloor * max(hc.MaxHealth, 1) / 100 // the wear stops at the floor (ship stations, stage 2a)
	hc.Health = max(min(hc.Health, floor), hc.Health-shieldWear(fuel)*max(hc.MaxHealth, 1)/100, 0)
	setShieldSprite(e)
	if after := sh.shieldBand(); after != before {
		message.PostMessage(sh.wm.shipWord(sh), fmt.Sprintf("The transit shield is %s (%d).", after, sh.shieldCondition())) // DRAFT
	}
}

// shieldExposure scales exposure by the shield's condition: 1 sound, rising
// to worn_exposure_max as it wears to failing, failing_exposure failing or
// gone.
func (sh *playerShip) shieldExposure() float64 {
	if !sh.hasShieldRun() {
		return 1
	}
	cfg := campaign.TravelCfg().Shield
	c := sh.shieldCondition()
	switch shieldBand(c) {
	case shieldSound:
		return 1
	case shieldFailing:
		return cfg.FailingExposure
	}
	span := float64(max(cfg.SoundAbove-cfg.FailingBelow, 1))
	return 1 + (cfg.WornExposureMax-1)*float64(cfg.SoundAbove-c)/span
}

// onStationFed is workerai.OnStationFed: a repair of the shield, else the
// hive's pods (hive_pods.go).
func onStationFed(level *world.Level, station *ecs.Entity, recipe crafting.Recipe) {
	if station != nil && station.Blueprint == shieldBlueprint {
		repairShield(level, station)
		return
	}
	onPodFed(level, station, recipe)
}

// repairShield restores repair_amount of condition to the shield e on
// level (its ship's, named with more than one: shipWordOfLevel).
func repairShield(level *world.Level, e *ecs.Entity) {
	if !e.HasComponent(rlcomponents.Health) {
		return
	}
	hc := e.GetComponent(rlcomponents.Health).(*rlcomponents.HealthComponent)
	hc.Health = min(hc.MaxHealth, hc.Health+campaign.TravelCfg().Shield.RepairAmount*max(hc.MaxHealth, 1)/100)
	setShieldSprite(e)
	message.PostMessage(shipWordOfLevel(level), fmt.Sprintf("Transit shield repaired: %d.", shieldPercent(hc))) // DRAFT
}

// schedulePodOpenings adds an FTL hop's pod failures aboard sh to t, its
// journey, rolled from the journey's source as it leaves (after the wear):
// a failing shield opens each occupied pod with failing_pod_chance, at a
// moment along the hop; a sound shield with nobody awake opens one pod one
// hop in asleep_pod_one_in (decision 8). A worn shield opens none.
func (wm *WorldManager) schedulePodOpenings(sh *playerShip, t *campaign.Transit) {
	if !sh.hasShieldRun() {
		return
	}
	cfg := campaign.TravelCfg().Shield
	rng := wm.Campaign.JourneyRNG(t, 104_651)
	var occupied []int
	for i, p := range sh.pods() {
		if components.StasisPodOf(p).Sleeper != nil {
			occupied = append(occupied, i)
		}
	}
	add := func(i int) {
		t.Events = append(t.Events, campaign.TransitEvent{At: 1 + rng.Intn(max(t.Ticks-1, 1)), Kind: eventPodOpens, Arg: strconv.Itoa(i)})
	}
	switch sh.shieldBand() {
	case shieldFailing:
		for _, i := range occupied {
			if rng.Float64() < cfg.FailingPodChance {
				add(i)
			}
		}
	case shieldSound:
		if len(sh.awakeAboard()) == 0 && len(occupied) > 0 && cfg.AsleepPodOneIn > 0 && rng.Intn(cfg.AsleepPodOneIn) == 0 {
			add(occupied[rng.Intn(len(occupied))])
		}
	}
}

// podOpens is a pod failing mid-hop aboard sh: its sleeper wakes and rides
// the rest awake (the ship's cap on the awake does not hold them back).
func (wm *WorldManager) podOpens(sh *playerShip, ev campaign.TransitEvent) {
	i, err := strconv.Atoi(ev.Arg)
	pods := sh.pods()
	if err != nil || i < 0 || i >= len(pods) {
		return
	}
	sp := components.StasisPodOf(pods[i])
	if sp == nil || sp.Sleeper == nil {
		return // woken already, or never there
	}
	name := sp.Sleeper.Name
	e, werr := wm.wakeSleeperForced(pods[i])
	if werr != nil {
		log.Printf("[ftl] pod opens: %v", werr)
		return
	}
	message.PostMessage("Alert", fmt.Sprintf("%s's pod opened mid-hop. They are awake.", name)) // DRAFT
	_ = e
	wm.fastForward = false // something that needs the player
}
