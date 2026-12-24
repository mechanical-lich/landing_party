package game

import (
	"fmt"
	"math/rand"

	"github.com/mechanical-lich/landing_party/internal/campaign"
	"github.com/mechanical-lich/landing_party/internal/components"
	"github.com/mechanical-lich/landing_party/internal/workerai"
	"github.com/mechanical-lich/ml-rogue-lib/pkg/rlcomponents"
	"github.com/mechanical-lich/mlge/ecs"
)

// What breaks aboard the player's ship in a fight, and who mends it
// (docs/brainstorm/ship_combat_plan.md, stage 1, piece 2b). A hit damages
// one of the stations in the room it lands in: the FTL drive, life support,
// the transit shield or a gun. Damage is a number of its own beside the wear
// each has already (Ship.DriveHurt, AirHurt, ShieldHurt, GunHurt), so the
// wear and its upkeep are as they were.
//
//   - A gun below gun_works_from does not fire until it is mended to that.
//   - The drive: the more damaged, the likelier a try to break off fails; at
//     nothing there is no FTL hop, only regular speed.
//   - Life support: stale air below its mark, as when worn, never below its
//     floor (failing is ship_stations_plan.md's, not built).
//   - The shield stops nothing in a fight: the harm comes at the next hop.
//
// The Engineer mends it all from their posts, unasked and at no cost, a gun
// that is out first (the one someone is at), then the drive, then the shield and the guns that fire;
// life support is mended at its unit, by its own job or by the Engineer
// standing in, after the drive. In a fight someone is called to it if nobody is
// at it (callMender). With nothing damaged none of this does anything.

// gunKey is a gun's place, as Ship.GunHurt keeps it.
func gunKey(at [3]int) string { return fmt.Sprintf("%d,%d,%d", at[0], at[1], at[2]) }

func placeOf(e *ecs.Entity) [3]int {
	x, y, z, _ := entityXYZ(e)
	return [3]int{x, y, z}
}

// gunCondition is the condition of gun g aboard sh, 0 to 100.
func (sh *playerShip) gunCondition(g *ecs.Entity) float64 {
	return 100 - sh.rec.GunHurt[gunKey(placeOf(g))]
}

// gunOut reports gun g aboard sh knocked out: it does not fire.
func (sh *playerShip) gunOut(g *ecs.Entity) bool {
	return len(sh.rec.GunHurt) > 0 && sh.gunCondition(g) < fightCfg().GunWorksFrom
}

// gunsOut is how many of sh's guns are knocked out, and how many there are.
func (sh *playerShip) gunsOut() (out, of int) {
	guns := sh.guns()
	for _, g := range guns {
		if sh.gunOut(g) {
			out++
		}
	}
	return out, len(guns)
}

// gunsToMend is sh's damaged guns, those someone works first; urgent is how
// many at the head of it are knocked out and worked, or knocked out at all
// while nobody works any: a gun nobody can come to waits.
func (sh *playerShip) gunsToMend() (list []*ecs.Entity, urgent int) {
	if len(sh.rec.GunHurt) == 0 {
		return nil, 0
	}
	shares := sh.gunShares()
	var pressing, rest []*ecs.Entity
	for _, g := range sh.guns() {
		switch at := placeOf(g); {
		case sh.rec.GunHurt[gunKey(at)] <= 0:
		case sh.gunOut(g) && (len(shares) == 0 || shares[at] > 0):
			pressing = append(pressing, g)
		default:
			rest = append(rest, g)
		}
	}
	return append(pressing, rest...), len(pressing)
}

// breakFails is the chance a try of sh's to break off fails: the meeting's,
// more with the drive damaged, less with someone at the helm.
func (sh *playerShip) breakFails(f *campaign.Fight) float64 {
	cfg, fails := fightCfg(), f.Catch
	if sh.rec.DriveHurt > 0 {
		fails = max(f.Catch, min(f.Catch+cfg.DriveCatch*sh.rec.DriveHurt/100, cfg.CatchMost))
	}
	if b := sh.staffOf(jobPilot); b > 0 {
		fails = min(fails, max(fails-cfg.PilotBreak*b, cfg.BreakLeast))
	}
	return fails
}

// stationHit is a station a hit can damage: its kind, where it stands, and
// what one hit does to it, which says so (DRAFT).
type stationHit struct {
	kind string
	at   [3]int
	land func() string
}

// hittable is every station aboard sh with condition left to lose.
func (sh *playerShip) hittable() []stationHit {
	cfg, r := fightCfg(), sh.rec
	var out []stationHit
	for _, g := range sh.guns() {
		if sh.gunCondition(g) <= 0 {
			continue
		}
		out = append(out, stationHit{"gun", placeOf(g), func() string {
			was, k := sh.gunOut(g), gunKey(placeOf(g))
			if r.GunHurt == nil {
				r.GunHurt = map[string]float64{}
			}
			r.GunHurt[k] = min(r.GunHurt[k]+cfg.GunHurt, 100)
			if sh.gunOut(g) && !was {
				delete(sh.gunLoad, placeOf(g))
				return sh.gunName(g) + " is knocked out." // DRAFT
			}
			return sh.gunName(g) + " is damaged." // DRAFT
		}})
	}
	if d := sh.drive(); d != nil && sh.driveKept() && sh.driveCondition() > 0 {
		out = append(out, stationHit{"drive", placeOf(d), func() string {
			r.DriveHurt = min(r.DriveHurt+cfg.DriveHurt, 100-r.DriveWear)
			return fmt.Sprintf("The drive is damaged: %d.", int(sh.driveCondition())) // DRAFT
		}})
	}
	if floor := lifeSupportCfg().Floor; sh.airCondition() > floor {
		for _, u := range sh.airUnits() {
			out = append(out, stationHit{"air", placeOf(u), func() string {
				r.AirHurt = min(r.AirHurt+cfg.AirHurt, 100-floor-r.AirWear)
				return fmt.Sprintf("Life support is damaged: %d.", int(sh.airCondition())) // DRAFT
			}})
		}
	}
	if s := sh.shield(); s != nil && sh.shieldCondition() > 0 {
		out = append(out, stationHit{"shield", placeOf(s), func() string {
			hc := s.GetComponent(rlcomponents.Health).(*rlcomponents.HealthComponent)
			was := sh.shieldCondition()
			hc.Health = max(hc.Health-int(cfg.ShieldHurt)*max(hc.MaxHealth, 1)/100, 0)
			r.ShieldHurt += float64(was - sh.shieldCondition())
			setShieldSprite(s)
			return fmt.Sprintf("The transit shield is damaged: %d.", sh.shieldCondition()) // DRAFT
		}})
	}
	return out
}

// damageStation has a hit at at damage one of the stations in its room, and
// says which (DRAFT; "" when there is none there).
func (sh *playerShip) damageStation(at [3]int, rng *rand.Rand) string {
	comps := findCompartments(sh.level(), sh.mapHull(sh.level()))
	room := comps.at(at[0], at[1], at[2])
	if room < 0 {
		return ""
	}
	var here []stationHit
	for _, st := range sh.hittable() {
		if comps.at(st.at[0], st.at[1], st.at[2]) == room {
			here = append(here, st)
		}
	}
	if len(here) == 0 {
		return ""
	}
	return here[rng.Intn(len(here))].land()
}

// hitStation damages the first station of kind aboard sh, for a script.
func (sh *playerShip) hitStation(kind string) (string, error) {
	for _, st := range sh.hittable() {
		if st.kind == kind {
			return st.land(), nil
		}
	}
	return "", fmt.Errorf("no %q to hit: gun|drive|air|shield", kind)
}

// damaged reports anything aboard sh damaged in a fight and not yet mended.
func (sh *playerShip) damaged() bool {
	r := sh.record()
	return r != nil && (len(r.GunHurt) > 0 || r.DriveHurt > 0 || r.AirHurt > 0 || r.ShieldHurt > 0)
}

// damageForEngineer reports fight damage to mend from the engine room now:
// a gun wanted that is out, the drive, and the rest once life support is whole or
// has someone of its own at it.
func (sh *playerShip) damageForEngineer() bool {
	r := sh.rec
	_, urgent := sh.gunsToMend()
	return urgent > 0 || r.DriveHurt > 0 || (len(r.GunHurt) > 0 || r.ShieldHurt > 0) && !sh.airFirst()
}

// airFirst reports damaged life support with nobody of its job at it, which
// the Engineer goes to before the shield and guns that fire.
func (sh *playerShip) airFirst() bool {
	return sh.rec.AirHurt > 0 && sh.staffOf(jobLifeSupport) < 1
}

// mendDust is damage too small to count: what sums of fractions leave.
const mendDust = 1e-6

// mendDamage is n ticks of mending aboard sh by whoever stands at the
// Engineer's posts and at life support, at the last look.
func (wm *WorldManager) mendDamage(sh *playerShip, n int) {
	if !sh.damaged() {
		return
	}
	r, cfg := sh.rec, fightCfg()
	whole := func(what string) { wm.logShip(sh, what+" is mended.", false) } // DRAFT
	if !sh.airKept() {
		r.AirHurt = 0 // the unit is gone
	} else if b := sh.staffOf(jobLifeSupport); b > 0 && r.AirHurt > 0 {
		if r.AirHurt -= cfg.MendPerTick * float64(n) * b; r.AirHurt <= 0 {
			r.AirHurt = 0
			whole("Life support") // DRAFT
		}
	}
	guns := map[string]*ecs.Entity{}
	for _, g := range sh.guns() {
		guns[gunKey(placeOf(g))] = g
	}
	for k := range r.GunHurt {
		if guns[k] == nil {
			delete(r.GunHurt, k) // taken down
		}
	}
	r.ShieldHurt = min(r.ShieldHurt, float64(100-sh.shieldCondition())) // repaired by order
	if sh.shield() == nil {
		r.ShieldHurt = 0
	}
	pts := cfg.MendPerTick * float64(n) * sh.staffOf(jobEngineer)
	mendGuns := func(list []*ecs.Entity, to float64) {
		for _, g := range list {
			k := gunKey(placeOf(g))
			h, ok := r.GunHurt[k]
			if !ok || pts <= 0 || h <= 100-to {
				continue
			}
			was := sh.gunOut(g)
			m := min(pts, h-(100-to))
			pts -= m
			if r.GunHurt[k] = h - m; r.GunHurt[k] < mendDust {
				delete(r.GunHurt, k)
			}
			if was && !sh.gunOut(g) {
				wm.report(sh, wm.shipWord(sh), sh.gunName(g)+" works again.", false) // DRAFT
			}
		}
	}
	list, urgent := sh.gunsToMend()
	mendGuns(list[:urgent], cfg.GunWorksFrom)
	if pts > 0 && r.DriveHurt > 0 {
		m := min(pts, r.DriveHurt)
		pts -= m
		if r.DriveHurt -= m; r.DriveHurt < mendDust {
			r.DriveHurt = 0
			whole("The drive") // DRAFT
		}
	}
	if pts > 0 && r.ShieldHurt > 0 && !sh.airFirst() {
		m := min(pts, r.ShieldHurt)
		pts -= m
		sh.mendShield(m)
		if r.ShieldHurt -= m; r.ShieldHurt < mendDust {
			r.ShieldHurt = 0
			whole("The transit shield") // DRAFT
		}
	}
	mendGuns(list, cfg.GunWorksFrom) // a gun that fires before one that is whole
	mendGuns(list, 100)
	if len(r.GunHurt) == 0 {
		r.GunHurt = nil
	}
}

// callMender sees to it that someone aboard sh mends what a fight damaged:
// whoever has the Engineer's or Life support's job and can come, else
// someone called to it as to the guns; with nobody else free, the one
// standing by to patch, while there is no hole they could reach.
func (wm *WorldManager) callMender(sh *playerShip) {
	if !sh.damaged() {
		sh.endMendCall()
		return
	}
	if p := sh.mendCalled; p != nil {
		if sh.answers(p, jobEngineer) {
			return
		}
		sh.endMendCall()
	}
	if sh.mendCallWait > 0 {
		sh.mendCallWait--
		return
	}
	sh.mendCallWait = gunCallLooks - 1
	lvl := sh.level()
	if workerai.AtWorkAs(lvl, sh.name(), jobEngineer) || workerai.AtWorkAs(lvl, sh.name(), jobLifeSupport) {
		return
	}
	sh.mendCalled = workerai.CallToPost(lvl, sh.name(), jobEngineer, wm.bridgeLast(sh))
	if sh.mendCalled == nil && sh.spareGunner() {
		sh.mendCalled = workerai.CallToPost(lvl, sh.name(), jobEngineer, wm.bridgeLast(sh))
	}
	if p := sh.patchCalled; sh.mendCalled == nil && p != nil && !sh.holeInReach(p) && workerai.CanAnswer(lvl, p, jobEngineer) {
		sh.endPatchCall()
		sh.mendCalled = workerai.CallToPost(lvl, sh.name(), jobEngineer)
	}
	if sh.mendCalled != nil {
		wm.report(sh, wm.shipWord(sh), fmt.Sprintf("%s is called to mend the damage.", colonistName(sh.mendCalled)), false) // DRAFT
	}
}

// endMendCall sends whoever was called to mend back to their own job.
func (sh *playerShip) endMendCall() {
	if sh.mendCalled != nil {
		workerai.EndCall(sh.mendCalled)
		sh.mendCalled = nil
	}
	sh.mendCallWait = 0
}

// answers reports p aboard sh, on their feet and still called to job.
func (sh *playerShip) answers(p *ecs.Entity, job string) bool {
	l := components.LifeOf(p)
	return l != nil && l.Called == job && sh.has(p) && !p.HasComponent(rlcomponents.Dead) && !workerai.IsDown(p)
}

// holeInReach reports an open Patch order p could walk to.
func (sh *playerShip) holeInReach(p *ecs.Entity) bool {
	if !sh.patchesOpen() {
		return false
	}
	at := placeOf(p)
	can := workerai.Walkable(sh.level(), at[0], at[1], at[2], nil)
	for _, t := range sh.ms.MainSettlement.Tasks.GetTasks() {
		if t.Completed || !isPatchTask(t) {
			continue
		}
		for _, d := range fourSides {
			if can[[3]int{t.X + d[0], t.Y + d[1], t.Z}] {
				return true
			}
		}
	}
	return false
}

// damageLines is what is damaged aboard sh, for the guns' panel (DRAFT).
func (sh *playerShip) damageLines() []string {
	if !sh.damaged() {
		return nil
	}
	r := sh.rec
	var out []string
	if r.DriveHurt > 0 {
		l := fmt.Sprintf("Drive: %d. Harder to break off.", int(sh.driveCondition())) // DRAFT
		if sh.driveCondition() <= 0 {
			l = "Drive: 0. No FTL until it is mended." // DRAFT
		}
		out = append(out, l)
	}
	if r.AirHurt > 0 {
		out = append(out, fmt.Sprintf("Life support: %d.", int(sh.airCondition()))) // DRAFT
	}
	if r.ShieldHurt > 0 {
		out = append(out, fmt.Sprintf("Transit shield: %d.", sh.shieldCondition())) // DRAFT
	}
	switch {
	case sh.staffOf(jobEngineer) > 0 || sh.staffOf(jobLifeSupport) > 0 && r.AirHurt > 0:
		out = append(out, "Damage is being mended.") // DRAFT
	case sh.mendCalled != nil:
		out = append(out, colonistName(sh.mendCalled)+" is on the way to mend it.") // DRAFT
	default:
		out = append(out, "Nobody is mending the damage.") // DRAFT
	}
	return out
}
