package workerai

import (
	"hash/fnv"
	"math/rand"
	"strconv"

	"github.com/mechanical-lich/landing_party/internal/components"
	"github.com/mechanical-lich/landing_party/internal/emotes"
	"github.com/mechanical-lich/landing_party/internal/lives"
	"github.com/mechanical-lich/landing_party/internal/sickness"
	"github.com/mechanical-lich/landing_party/internal/task_requests"
	"github.com/mechanical-lich/landing_party/internal/world"
	"github.com/mechanical-lich/landing_party/internal/wounds"
	"github.com/mechanical-lich/ml-rogue-lib/pkg/rlcomponents"
	"github.com/mechanical-lich/mlge/ecs"
)

// Sickness (wounds_sickness_plan.md, stage 3, piece 2; docs/developer/wounds.md,
// "Sickness"): how a person falls sick, their turn of it, and the serious
// keeping to bed. Someone grave with it is down, and is carried, fed and
// treated by the code for the wounded. A body with no Sickness component is
// passed over everywhere.

// MoodSick is the sick mood's reason id (data/lives.json).
const MoodSick = "sick"

// crossedGround is the cause Radiation sickness is given. DRAFT.
const crossedGround = "radiated ground"

// bedFailsMost is how many steps toward a treatment bed may fail before the
// sick look for another bed, for carryRetry ticks.
const bedFailsMost = 10

// SicknessNews is what a person's turn of sickness has to tell: what they
// fell sick with, what changed, and whether it put them down.
type SicknessNews struct {
	Began []components.Sick
	// Caught is how those of Began that were caught were (catching.go).
	Caught []components.Caught
	// Mark is the lasting mark a sickness of Marks has left them.
	Mark string
	sickness.StepResult
	WentDown bool
}

// OnSickness, when set, hears it (the game's news).
var OnSickness func(e *ecs.Entity, n SicknessNews)

// RadiationDeath is what a death on radiated ground is of
// (WoundsComponent.DiedOf).
const RadiationDeath = "radiation" // DRAFT

// Dose tells e's body that radiated ground has just taken health from it: part
// of the crossing under way (tickSickness ends it), or, the last of their
// health, what they died of. It changes nothing about the dying.
func Dose(e *ecs.Entity, health int) {
	if health <= 0 || !sickness.Catches(e) {
		return
	}
	if hc, ok := e.GetComponent(rlcomponents.Health).(*rlcomponents.HealthComponent); ok && hc.Health <= 0 {
		if hc.Health+health > 0 { // alive until this: not a blow's or hunger's death
			wc := components.WoundsOf(e)
			if wc == nil {
				wc = &components.WoundsComponent{}
				e.AddComponent(wc)
			}
			wc.DiedOf = RadiationDeath
		}
		return
	}
	sc := sickness.Of(e)
	sc.Dose += health
	sc.Clear = 0
}

// tickSickness is a person's turn of sickness, after their wounds' step (res):
// a crossing of radiated ground that is over makes them sick by the health it
// took; what they have caught shows when its time is up; an infected wound's untreated day starts Blood fever; and what they
// have runs its turn. A death of it is set in res, as an infection's is.
func tickSickness(e *ecs.Entity, l *components.LifeComponent, bed bool, res *wounds.StepResult) SicknessNews {
	var n SicknessNews
	var began []string
	give := func(from, severity, cause string) {
		k := sickness.Get().KindFrom(from)
		if k == nil || severity == "" {
			return
		}
		if _, worse := sickness.Give(sickness.Of(e), k.ID, severity, cause, today()); worse {
			began = append(began, k.ID)
		}
	}
	hc, hasHealth := e.GetComponent(rlcomponents.Health).(*rlcomponents.HealthComponent)
	if sc := components.SicknessOf(e); sc != nil && sc.Dose > 0 {
		if sc.Clear++; sc.Clear > sickness.Get().CrossingTurns {
			dose := sc.Dose
			sc.Dose, sc.Clear = 0, 0
			if hasHealth && hc.Health > 0 {
				give(sickness.FromRadiation, wounds.SeverityFor(dose, hc.MaxHealth), crossedGround)
			}
		}
	}
	if sc := components.SicknessOf(e); sc != nil && len(sc.Caught) > 0 && hasHealth && hc.Health > 0 {
		for _, c := range sickness.Showing(sc) {
			sickness.Give(sc, c.Kind, wounds.Minor(), c.Cause, today())
			began = append(began, c.Kind)
			n.Caught = append(n.Caught, c)
		}
	}
	if res.Damage > 0 && !res.Died && res.Killer != nil && feverOf(e) == "" && sickness.Catches(e) {
		give(sickness.FromInfection, wounds.Serious(), wounds.Named(*res.Killer))
	}
	sc := components.SicknessOf(e)
	if sc == nil || len(sc.List) == 0 || res.Died {
		return n
	}
	wc := components.WoundsOf(e)
	if wc == nil {
		// Being down, carried and fed are kept with the wounds.
		wc = &components.WoundsComponent{}
		e.AddComponent(wc)
	}
	n.StepResult = sickness.Step(sc, sickness.StepOpts{InBed: bed, Turn: turnMult(e, l), Roll: sickRoll(e), Wounds: wc})
	for _, c := range sc.List {
		for _, k := range began {
			if c.Kind == k {
				n.Began = append(n.Began, c) // as bad as its first turn found it
			}
		}
	}
	for _, c := range n.Marks {
		if mark := sickness.Get().Kind(c.Kind).Mark; l != nil && lives.Mark(e, mark) {
			n.Mark = mark
		}
	}
	if n.Damage > 0 && hasHealth {
		if hc.Health -= n.Damage; hc.Health <= 0 {
			hc.Health = 0
			wc.DiedOf = sickness.Name(n.Killer.Kind)
			res.Died = true
			e.AddComponent(&rlcomponents.DeadComponent{})
		}
	}
	if len(n.Began) > 0 {
		emotes.Set(e, emotes.Infected, 10, 3)
	}
	return n
}

// today is the star date, 0 with no campaign clock.
func today() int {
	if lives.Now == nil {
		return 0
	}
	return lives.Now() / lives.TicksPerDay
}

// feverOf is the kind of e's sickness that runs by an infected wound (Blood
// fever), "" for none.
func feverOf(e *ecs.Entity) string {
	if sc := components.SicknessOf(e); sc != nil {
		for _, c := range sc.List {
			if k := sickness.Get().Kind(c.Kind); k != nil && k.ByWound() {
				return c.Kind
			}
		}
	}
	return ""
}

// sickRoll draws e's sickness rolls from a source of their own, by who they
// are, the sickness, when it began and its age: never the shared one, so that
// someone sick moves nobody else's rolls.
func sickRoll(e *ecs.Entity) func(components.Sick, string) float64 {
	return func(c components.Sick, what string) float64 {
		h := fnv.New64a()
		h.Write([]byte(components.EnsureStableID(e) + "|" + c.Kind + "|" + strconv.Itoa(c.Day) + "|" + strconv.Itoa(c.Age) + "|" + what))
		return rand.New(rand.NewSource(int64(h.Sum64()))).Float64()
	}
}

// Sick reports whether e has a sickness.
func Sick(e *ecs.Entity) bool {
	sc := components.SicknessOf(e)
	return sc != nil && len(sc.List) > 0
}

// SickWantsBed reports someone too sick to work, up or not.
func SickWantsBed(e *ecs.Entity) bool { return sickness.WantsBed(components.SicknessOf(e)) }

// KeepsToBed reports someone serious with a sickness who goes to bed by
// themselves now and stays there. Not one who is down (they are carried),
// drafted, or called to a post; nor one hungry with nothing to eat, who gets
// up to work for food as anyone would.
func KeepsToBed(level *world.Level, e *ecs.Entity) bool {
	if !SickWantsBed(e) || IsDown(e) {
		return false
	}
	l := lifeOf(e)
	if l == nil || l.Drafted || l.Called != "" {
		return false
	}
	nc, ok := e.GetComponent(components.Needs).(*components.NeedsComponent)
	return !ok || !nc.IsHungry() || FoodAvailable(level, e)
}

// sickIdle is an idle person keeping to bed: a Medic treats themself first,
// what they carry is put away, and then to bed (the floor with none).
func sickIdle(level *world.Level, e *ecs.Entity, wc *components.WorkerComponent, ai *rlcomponents.AIMemoryComponent, l *components.LifeComponent) {
	wc.Post, wc.PostsOut = "", nil
	sc, ok := e.GetComponent(components.Settlement).(*components.SettlementComponent)
	if ok && treatsSelf(level, e, l) {
		x, y, z, _ := posOf(e)
		assign(e, task_requests.TreatAction, x, y, z, &task_requests.TreatRequest{Target: e})
		return
	}
	if ok && startReturningMaterials(level, e, wc, ai, sc.Name) {
		return
	}
	if Rest != nil {
		Rest(level, e)
	}
}

// treatsSelf reports a Medic, sick themself, whose shift it is and whom nobody
// has treated today: they do it before they lie down again.
func treatsSelf(level *world.Level, e *ecs.Entity, l *components.LifeComponent) bool {
	return l != nil && l.WorkingJob() == MedicJob && needsTreating(e) && PhaseOf(e) == lives.PhaseWork && treaterOf(level, e) == nil
}

// floorTurns is how often someone sick in bed looks up: on the floor, for a
// treatment bed; a Medic, to treat themself.
const floorTurns = 100

// seekBed gets someone who keeps to bed up from where they already sleep, for
// a treatment bed: as they turn serious, and now and then while on the floor;
// and a Medic to treat themself, once a day. They pick where to lie down again from idle (sickIdle).
func seekBed(level *world.Level, e *ecs.Entity, n SicknessNews) {
	if !SickWantsBed(e) {
		return
	}
	wc, ok := e.GetComponent(components.Worker).(*components.WorkerComponent)
	if !ok || wc.RogueControlled || wc.CurrentTask == nil || wc.CurrentTask.Completed || !KeepsToBed(level, e) {
		return
	}
	look := patientTurn(e)%floorTurns == 0
	if look && treatsSelf(level, e, lifeOf(e)) {
		GetUp(level, e) // nothing for anyone not asleep
		return
	}
	switch wc.CurrentTask.Action {
	case task_requests.PassoutAction:
		if len(n.Began)+len(n.Worsened) == 0 && !look {
			return
		}
	case task_requests.SleepAction:
		if len(n.Began)+len(n.Worsened) == 0 || components.IsTreatmentBed(bedAt(level, wc.CurrentTask.X, wc.CurrentTask.Y, wc.CurrentTask.Z)) {
			return
		}
	default:
		return
	}
	if _, _, _, ok := SickBed(level, e); ok {
		GetUp(level, e)
	}
}

// MayUseTreatmentBed reports whether self may lie in a treatment bed: the
// hurt, and those sick enough to keep to bed (unless they could not get to one
// a moment ago).
func MayUseTreatmentBed(level *world.Level, self *ecs.Entity) bool {
	if SickWantsBed(self) {
		return level.Tick >= components.SicknessOf(self).NoBedUntil
	}
	return Hurt(self)
}

// SickBed is the treatment bed someone keeping to bed goes to before any
// other: the nearest free one on the level, within the Medic's reach.
func SickBed(level *world.Level, self *ecs.Entity) (x, y, z int, ok bool) {
	if !SickWantsBed(self) || !MayUseTreatmentBed(level, self) {
		return 0, 0, 0, false
	}
	cx, cy, cz, _ := posOf(self)
	claimed := bedClaims(level, self)
	best := wounds.Get().Reach + 1
	for _, list := range [][]*ecs.Entity{level.StaticEntities, level.Entities} {
		for _, b := range list {
			if !components.IsTreatmentBed(b) || b.HasComponent(rlcomponents.Dead) {
				continue
			}
			bx, by, bz, has := posOf(b)
			if !has || claimed[[3]int{bx, by, bz}] {
				continue
			}
			if o := level.GetSolidEntityAt(bx, by, bz); o != nil && o != b && o != self && o.HasComponent(components.Worker) {
				continue // someone lies on it
			}
			if d := dist(cx, cy, cz, bx, by, bz); d < best {
				best, x, y, z, ok = d, bx, by, bz, true
			}
		}
	}
	if ok && radiatedWay(level, self, x, y, z) {
		components.SicknessOf(self).NoBedUntil = level.Tick + carryRetry // another dose is worse than the floor
		return 0, 0, 0, false
	}
	return
}

// NoWayToBed reports someone keeping to bed who could only reach the bed at
// (x, y, z) over radiated ground: they lie down where they are instead.
func NoWayToBed(level *world.Level, self *ecs.Entity, x, y, z int) bool {
	return SickWantsBed(self) && radiatedWay(level, self, x, y, z)
}

// noteBedWalk counts a sick person's failed steps toward a treatment bed:
// after bedFailsMost, or with no way there at all, they take another bed.
func noteBedWalk(level *world.Level, e *ecs.Entity, x, y, z int, pathFound bool) {
	if !SickWantsBed(e) || !components.IsTreatmentBed(bedAt(level, x, y, z)) {
		return
	}
	sc := components.SicknessOf(e)
	if sc.BedFails++; !pathFound || sc.BedFails >= bedFailsMost {
		sc.BedFails, sc.NoBedUntil = 0, level.Tick+carryRetry
	}
}

// sleepHeals reports whether e's sleep gives back health: not with an infected
// wound (wounds stage 2), nor with a serious or grave sickness, nor badly
// underfed.
func sleepHeals(e *ecs.Entity) bool {
	return !wounds.Infected(components.WoundsOf(e)) && !sickness.NoRest(components.SicknessOf(e)) && !underfedNoRest(e)
}

// needsTreating reports a wound or a sickness of e's not treated today.
func needsTreating(e *ecs.Entity) bool {
	return wounds.Untreated(components.WoundsOf(e)) || sickness.Untreated(components.SicknessOf(e))
}

// sickWorkMult is a sick person's work speed, 1 for anyone well.
func sickWorkMult(e *ecs.Entity) float64 { return sickness.WorkMult(components.SicknessOf(e)) }

// noteSick keeps the sick mood at the worst sickness's value (dropped once
// they are over it).
func noteSick(l *components.LifeComponent, sc *components.SicknessComponent) {
	holdMood(l, MoodSick, sickness.MoodValue(sc))
}
