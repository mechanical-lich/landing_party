package game

import (
	"fmt"

	"github.com/mechanical-lich/landing_party/internal/campaign"
	"github.com/mechanical-lich/landing_party/internal/components"
	"github.com/mechanical-lich/landing_party/internal/history"
	"github.com/mechanical-lich/landing_party/internal/lives"
	"github.com/mechanical-lich/ml-rogue-lib/pkg/rlcomponents"
	"github.com/mechanical-lich/mlge/ecs"
)

// Life support (docs/brainstorm/ship_stations_plan.md, stage 2b, decisions
// 27 and 29; docs/developer/the_ship.md, "Life support"). A ship with a
// life support unit aboard keeps a condition for its air, as the drive has
// one (ship_posts.go): the people awake aboard wear it, docked or under
// way, and one of the Life support job at the unit holds it up; unstaffed
// it settles at a floor. Below the mark the air is stale: a small mood on
// everyone awake aboard, and a patched room refills slower. The unit runs
// on auxiliary power. A ship with no unit has no condition: its air is as
// it was before (failing is the plan's next build stage).

const (
	jobLifeSupport  = "life_support"
	lifeSupportUnit = "life_support_unit"
)

// lifeSupportCfg is life support's tuning (generation.json
// travel.stations.life_support).
func lifeSupportCfg() campaign.LifeSupportConfig { return stationsCfg().LifeSupport }

// airKept reports a ship whose air has a condition to keep: one with a life
// support unit standing aboard.
func (sh *playerShip) airKept() bool {
	if sh == nil || sh.rec == nil || !sh.rec.Deck || sh.level() == nil {
		return false
	}
	return len(sh.airUnits()) > 0
}

// airUnits is the life support units standing aboard sh.
func (sh *playerShip) airUnits() (out []*ecs.Entity) {
	lvl := sh.level()
	for _, list := range [][]*ecs.Entity{lvl.StaticEntities, lvl.Entities} {
		for _, e := range list {
			if e != nil && e.Blueprint == lifeSupportUnit && !e.HasComponent(rlcomponents.Dead) {
				out = append(out, e)
			}
		}
	}
	return out
}

// airCondition is life support's condition, 0 to 100 (100 with no unit).
func (sh *playerShip) airCondition() float64 {
	if !sh.airKept() {
		return 100
	}
	if sh.rec.AirHurt > 0 { // a fight's damage, no lower than wear goes
		return max(100-sh.rec.AirWear-sh.rec.AirHurt, min(100-sh.rec.AirWear, lifeSupportCfg().Floor))
	}
	return 100 - sh.rec.AirWear
}

// airStale reports a ship whose air is stale: life support worn below the
// mark.
func (sh *playerShip) airStale() bool { return sh.airCondition() < lifeSupportCfg().Mark }

// breathersAwake is how many people are awake aboard sh, a sleeper in a bed
// and a prisoner among them: those not in a pod. Robots and animals do not
// count.
func (sh *playerShip) breathersAwake() int {
	n := 0
	for _, e := range sh.level().Entities {
		if components.IsPerson(e) && !e.HasComponent(rlcomponents.Dead) {
			n++
		}
	}
	return n
}

// upkeepAir is n ticks of life support aboard sh: the people awake wear
// it, whoever stands at the unit holds it up, never below the floor; and
// while the air is stale, everyone awake aboard feels it.
func (wm *WorldManager) upkeepAir(sh *playerShip, n int) {
	if !sh.airKept() {
		return
	}
	cfg := lifeSupportCfg()
	per := float64(n) / float64(history.TicksPerDay)
	w := sh.rec.AirWear + cfg.WearPerAwake*float64(sh.breathersAwake())*per
	w -= cfg.PerDay * sh.staffOf(jobLifeSupport) * per
	sh.rec.AirWear = max(0, min(w, 100-cfg.Floor))
	if !sh.airStale() {
		return // the mood runs out within the hour
	}
	now := stasisNow()
	for _, e := range sh.people() {
		lives.AddMood(components.LifeOf(e), lives.MoodStaleAir, now)
	}
}

// refillSlow is how many times as long a patched room aboard sh takes to
// have air again.
func (sh *playerShip) refillSlow() float64 {
	if sh.airStale() {
		return max(lifeSupportCfg().StaleRefillMult, 1)
	}
	return 1
}

// workPoint is how worn a condition must be before an idle person goes to
// its post: a point, what the header first shows. Once there they stay
// until it is full, so nobody walks to and fro over a sliver.
const workPoint = 1.0

// worn reports a condition with work for someone at its post (at: they
// stand there already).
func worn(wear float64, at bool) bool { return at && wear > 0 || wear >= workPoint }

// postHasWork is workerai.PostHasWork: whether job's posts aboard the ship
// whose level this is have something to hold up now (the drive or the
// shield below full for the Engineer, life support for its own).
func (sh *playerShip) postHasWork(job string, at bool) bool {
	switch job {
	case jobEngineer:
		if sh.damaged() {
			if sh.damageForEngineer() {
				return true
			}
			if sh.airFirst() {
				return false // to life support first
			}
		}
		return sh.driveKept() && (worn(sh.rec.DriveWear, at) || sh.shield() != nil && sh.shieldCondition() < 100)
	case jobLifeSupport:
		return sh.airKept() && (sh.rec.AirHurt > 0 || worn(sh.rec.AirWear, at))
	case jobGunner:
		return sh.gunnersWanted() // a bridge officer stands in only while the guns fire
	}
	return true
}

// lifeSupportWanted reports a unit with work: someone takes the job up when
// the air goes stale, and keeps it while life support is below full, or
// the drive or the shield is (they tend those when their own is full:
// decision 13).
func (sh *playerShip) lifeSupportWanted(holding bool) bool {
	if !sh.airKept() {
		return false
	}
	if holding {
		return sh.damaged() || sh.rec.AirWear > 0 || sh.engineWorn()
	}
	return sh.airStale()
}

// airHeader is life support for the dashboard's header while worn, else "".
func (sh *playerShip) airHeader() string {
	if sh.airKept() && sh.airCondition() <= 99 {
		return fmt.Sprintf("Air: %d", int(sh.airCondition())) // DRAFT
	}
	return ""
}
