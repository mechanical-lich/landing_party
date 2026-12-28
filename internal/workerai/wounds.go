package workerai

import (
	"math/rand"

	"github.com/mechanical-lich/landing_party/internal/components"
	"github.com/mechanical-lich/landing_party/internal/emotes"
	"github.com/mechanical-lich/landing_party/internal/lives"
	"github.com/mechanical-lich/landing_party/internal/sickness"
	"github.com/mechanical-lich/landing_party/internal/task_requests"
	"github.com/mechanical-lich/landing_party/internal/world"
	"github.com/mechanical-lich/landing_party/internal/wounds"
	"github.com/mechanical-lich/ml-rogue-lib/pkg/rlai"
	"github.com/mechanical-lich/ml-rogue-lib/pkg/rlcomponents"
	"github.com/mechanical-lich/mlge/ecs"
	"github.com/mechanical-lich/mlge/task"
)

// Wounds and the Medic (wounds_sickness_plan.md, stage 1;
// docs/developer/wounds.md): a wounded body's turn (healing, worsening,
// being down), the carrying of the downed to a bed or a pod, and the
// Medic's treatment.

// MedicJob is the Medic's job id (data/lives.json).
const MedicJob = "medic"

// Mood reason ids (data/lives.json).
const (
	MoodHurt    = "hurt"
	MoodTreated = "treated"
	// Stage 2: a friend's or kin's worry when one goes down or a wound
	// turns infected (labelled per person: id + ":" + their stable id).
	MoodFriendHurt = "friend_hurt"
	MoodKinHurt    = "kin_hurt"
)

// carryGiveUp is how many turns a carry or a treatment walk may fail to
// advance before it is given up; carryRetry the ticks a downed person who
// could not be carried waits before anyone tries again.
const (
	carryGiveUp = 30
	carryRetry  = 750
	// carryMaxTurns ends any carry that takes longer (a pair stuck going
	// back and forth at a stair).
	carryMaxTurns = 600
	// carriedFor: a downed person counts as held while a carrier touched
	// them within this many ticks (a person acts about every 10).
	carriedFor = 25
	// downCycle is the turns of a rest cycle of a downed person laid in a
	// bed (the needs system's bed cycle).
	downCycle = 10
)

// OnWoundChange, when set, hears a wound that eased, worsened or healed and
// a person who got up (the game's news).
var OnWoundChange func(e *ecs.Entity, res wounds.StepResult)

// IsDown reports whether e is down, with a grave wound or a grave sickness.
func IsDown(e *ecs.Entity) bool {
	if wc := components.WoundsOf(e); wc != nil && wc.Down {
		return true
	}
	sc := components.SicknessOf(e)
	return sc != nil && sc.Down
}

// Hurt reports whether e holds a wound.
func Hurt(e *ecs.Entity) bool {
	wc := components.WoundsOf(e)
	return wc != nil && len(wc.List) > 0
}

// inBed reports whether e is resting on a bed.
func inBed(wc *components.WorkerComponent) bool {
	if wc == nil || wc.CurrentTask == nil || wc.CurrentTask.Completed {
		return false
	}
	sr, ok := wc.CurrentTask.Data.(*task_requests.SleepRequest)
	return ok && sr.OnBed
}

// InBed reports whether e is resting on a bed.
func InBed(e *ecs.Entity) bool {
	w, _ := e.GetComponent(components.Worker).(*components.WorkerComponent)
	return inBed(w)
}

// TickWounds is the turn of a body that is wounded or sick, before its state
// runs: its wounds age, heal (faster in a bed and treated) and may worsen; a
// rival's camp tends its own; a person with a medkit and no Medic in reach
// dresses their own; its sicknesses run (sickness.go); the hurt and sick moods
// follow. true when the body is down and its turn was spent lying there (the
// caller runs nothing else for it).
func TickWounds(level *world.Level, entity *ecs.Entity) bool {
	if entity.HasComponent(rlcomponents.Dead) {
		return false
	}
	tickCatching(level, entity) // a sick world's air, someone near (catching.go)
	wc, sc := components.WoundsOf(entity), components.SicknessOf(entity)
	if wc == nil && sc == nil {
		return false
	}
	wasDown := IsDown(entity)
	if !wasDown {
		// Up again: off the floor and back to their day.
		if ai, ok := entity.GetComponent(rlcomponents.AIMemory).(*rlcomponents.AIMemoryComponent); ok && ai.State == "down" {
			ai.State = "idle"
		}
	}
	hurt := wc != nil && len(wc.List) > 0
	if wc != nil && !hurt && !Sick(entity) {
		wc.Worry, wc.Worried = 0, nil // healed: a new hurt is a new worry
	}
	if !hurt && (sc == nil || len(sc.List) == 0 && sc.Dose == 0 && len(sc.Caught) == 0) {
		return false
	}
	worker, _ := entity.GetComponent(components.Worker).(*components.WorkerComponent)
	l := lifeOf(entity)
	var res wounds.StepResult
	if hurt {
		if l == nil && components.PrisonerOf(entity) == nil {
			// No Medic and no day (a rival's or an observer run's people): the
			// camp tends every wound, never with supplies, so none worsens. A
			// prisoner has no camp: the holder's Medic treats them.
			for i := range wc.List {
				if !wc.List[i].Treated() {
					wounds.Treat(&wc.List[i], wounds.TreatCamp)
				}
			}
		} else if wc.List[0].Age%10 == 0 {
			selfTreat(level, entity, wc)
		}
		res = wounds.Step(wc, wounds.StepOpts{InBed: inBed(worker), Roll: rand.Float64, Turn: turnMult(entity, l)})
		if res.Damage > 0 {
			infectionTakes(entity, wc, &res)
		}
	}
	sick := tickSickness(entity, l, inBed(worker), &res)
	if sc = components.SicknessOf(entity); sc != nil {
		// Down with either: up when neither keeps them down.
		wc = components.WoundsOf(entity)
		res.WentDown = res.WentDown && !wasDown
		res.Up = wasDown && !IsDown(entity)
		sick.WentDown = !wasDown && !res.WentDown && IsDown(entity)
	}
	if l != nil && wc != nil {
		for _, w := range res.Healed {
			if id := rollMark(entity, l, w); id != "" {
				res.Marks = append(res.Marks, wounds.Marked{ID: id, Wound: w})
			}
		}
		worryOver(level, entity, wc)
	}
	if OnSickness != nil && (len(sick.Began) > 0 || sick.Changed() || sick.WentDown) {
		OnSickness(entity, sick)
	}
	if res.Changed() && OnWoundChange != nil {
		OnWoundChange(entity, res)
	}
	if res.Died {
		return true
	}
	if l != nil && lives.Now != nil {
		if hurt && (len(wc.List) == 0 || wc.List[0].Age%10 == 0 || res.Up || res.WentDown) {
			noteHurt(l, wc)
		}
		if sc != nil && (len(sick.Began) > 0 || sick.Changed() || len(sc.List) > 0 && sc.List[0].Age%10 == 0) {
			noteSick(l, sc)
		}
	}
	seekBed(level, entity, sick)
	if !IsDown(entity) || worker == nil || worker.RogueControlled {
		return false // the player's control ends on their next move (MainState.rogueDown)
	}
	return lieDown(level, entity, wc, worker)
}

// patientTurn is a clock of a hurt or sick body's turns, for what is looked at
// every few of them: its first wound's age, else its first sickness's.
func patientTurn(e *ecs.Entity) int {
	if wc := components.WoundsOf(e); wc != nil && len(wc.List) > 0 {
		return wc.List[0].Age
	}
	if sc := components.SicknessOf(e); sc != nil && len(sc.List) > 0 {
		return sc.List[0].Age
	}
	return 0
}

// turnMult is the odds of an untreated day for e (stage 2): hungry, tired,
// old.
func turnMult(e *ecs.Entity, l *components.LifeComponent) float64 {
	hungry, ex, maxEx, age := false, 0, 0, 0
	if nc, ok := e.GetComponent(components.Needs).(*components.NeedsComponent); ok {
		hungry, ex, maxEx = nc.IsHungry() || underfedWorsens(e), nc.Exhaustion, nc.MaxExhaustion
	}
	if l != nil {
		age = l.Age
	}
	return wounds.TurnMult(hungry, ex, maxEx, age)
}

// infectionTakes takes the health an untreated infection took this turn;
// the last of it kills them, the wound named as the cause (stage 2).
func infectionTakes(e *ecs.Entity, wc *components.WoundsComponent, res *wounds.StepResult) {
	hc, ok := e.GetComponent(rlcomponents.Health).(*rlcomponents.HealthComponent)
	if !ok {
		return
	}
	hc.Health -= res.Damage
	if hc.Health > 0 {
		return
	}
	hc.Health = 0
	if res.Killer != nil {
		wc.DiedOf = wounds.Named(*res.Killer)
	}
	if k := feverOf(e); k != "" {
		wc.DiedOf = sickness.Name(k) // the blood by now, not the wound (stage 3)
	}
	res.Died = true
	e.AddComponent(&rlcomponents.DeadComponent{})
}

// rollMark rolls whether a healed wound leaves a lasting mark on e and gives
// it (a trait of group wound); the mark's id, "" for none (stage 2).
func rollMark(e *ecs.Entity, l *components.LifeComponent, w components.Wound) string {
	p := wounds.MarkChance(w)
	if p <= 0 || rand.Float64() >= p {
		return ""
	}
	id := wounds.PickMark(w.Kind, func(id string) bool { return lives.HasTrait(l, id) }, rand.Float64())
	if id == "" || !lives.Mark(e, id) {
		return ""
	}
	return id
}

// worryOver lets e's friends and kin worry for them once a step, as it gets
// worse (down, then a wound infected; stage 2): those on the level at the
// time, and one elsewhere when they share a level again while e still holds
// a wound (looked for every tenth turn). Worry is the worst step since they
// were last whole.
func worryOver(level *world.Level, e *ecs.Entity, wc *components.WoundsComponent) {
	step := 0
	if IsDown(e) {
		step = 1
	}
	if wounds.Infected(wc) {
		step = 2
	}
	rose := step > wc.Worry
	if rose {
		wc.Worry = step
	}
	if wc.Worry == 0 || !Hurt(e) && !Sick(e) || !rose && patientTurn(e)%10 != 0 || lives.Now == nil || level == nil {
		return
	}
	id := components.EnsureStableID(e)
	name := personName(e)
	now := lives.Now()
	reasons := lives.Get().Mood.Reasons
	for _, o := range level.Entities {
		ol := components.LifeOf(o)
		if ol == nil || o == e || o.HasComponent(rlcomponents.Dead) {
			continue
		}
		oid := components.EnsureStableID(o)
		if worriedAt(wc, oid) >= wc.Worry {
			continue
		}
		if k := lives.KinOf(ol, id); k != nil && !k.Dead {
			noteWorried(wc, oid)
			if r, ok := reasons[MoodKinHurt]; ok {
				lives.AddMoodLabelled(ol, MoodKinHurt+":"+id, "Worried for "+name+", their "+lives.RelName(k.Rel), r.Value, r.Ticks, now) // DRAFT
			}
			continue
		}
		if t := lives.TieOf(ol, id); t != nil && lives.IsFriend(lives.TieLevelOf(t.Opinion).ID) {
			noteWorried(wc, oid)
			if r, ok := reasons[MoodFriendHurt]; ok {
				lives.AddMoodLabelled(ol, MoodFriendHurt+":"+id, "Worried for "+name, r.Value, r.Ticks, now) // DRAFT
			}
		}
	}
}

// worriedAt is the step id has felt worry for wc's wearer at, 0 none.
func worriedAt(wc *components.WoundsComponent, id string) int {
	for _, n := range wc.Worried {
		if n.ID == id {
			return n.Step
		}
	}
	return 0
}

// noteWorried records that id has felt the worry at wc's present step.
func noteWorried(wc *components.WoundsComponent, id string) {
	for i := range wc.Worried {
		if wc.Worried[i].ID == id {
			wc.Worried[i].Step = wc.Worry
			return
		}
	}
	wc.Worried = append(wc.Worried, components.WorryNote{ID: id, Step: wc.Worry})
}

// noteHurt keeps the hurt mood at the wounds' value (dropped once healed).
func noteHurt(l *components.LifeComponent, wc *components.WoundsComponent) {
	holdMood(l, MoodHurt, wounds.MoodValue(wc))
}

// holdMood keeps a mood reason held while its condition lasts at v; 0 drops it.
func holdMood(l *components.LifeComponent, id string, v int) {
	now := lives.Now()
	if v == 0 {
		if lives.HasMood(l, id) {
			lives.DropMood(l, id, now)
		}
		return
	}
	for _, m := range l.Moods {
		if m.ID == id && m.Value == v {
			return
		}
	}
	lives.AddMoodValue(l, id, v, 0, now)
}

// lieDown is a downed body's turn: in a bed it rests there; carried, it is
// held; otherwise it lies where it is, gives up its work (keeping a walk to
// a pod as a wish for its carrier), eats from its bag when hungry, and with
// nothing there is brought food.
func lieDown(level *world.Level, entity *ecs.Entity, wc *components.WoundsComponent, worker *components.WorkerComponent) bool {
	ai, _ := entity.GetComponent(rlcomponents.AIMemory).(*rlcomponents.AIMemoryComponent)
	if ai == nil {
		return false
	}
	nc, hasNeeds := entity.GetComponent(components.Needs).(*components.NeedsComponent)
	if hasNeeds {
		if nc.IsHungry() {
			eatFromBag(entity, nc) // they cannot fetch food: what they carry
		}
		feedDowned(level, entity, wc, nc) // else what another brings (feed_downed.go)
	}
	if inBed(worker) {
		ai.State = "task"
		handleSleepTask(level, entity, worker, ai)
		return true
	}
	ai.State = "down"
	if t := worker.CurrentTask; t != nil && !t.Completed && t.Action != task_requests.StasisAction {
		if t.Interruptible {
			t.ReQueue()
		} else {
			t.Stop()
		}
		worker.CurrentTask = nil
	}
	if patientTurn(entity)%15 == 0 {
		if wounds.Infected(wc) || Sick(entity) {
			emotes.Set(entity, emotes.Infected, 8, 2)
		} else {
			emotes.Set(entity, emotes.Hurt, 8, 2)
		}
	}
	if hasNeeds && nc.Exhaustion > 0 {
		nc.Exhaustion-- // lying still rests them, slowly
	}
	return true
}

// eatFromBag eats the first food item in e's bag.
func eatFromBag(e *ecs.Entity, nc *components.NeedsComponent) {
	inv, ok := e.GetComponent(rlcomponents.Inventory).(*rlcomponents.InventoryComponent)
	if !ok {
		return
	}
	for _, it := range inv.Bag {
		if it == nil || !it.HasComponent(rlcomponents.Food) {
			continue
		}
		nc.Eat(it.GetComponent(rlcomponents.Food).(*rlcomponents.FoodComponent).Amount)
		inv.RemoveItem(it)
		return
	}
}

// Carried reports whether a carrier holds e now.
func Carried(level *world.Level, e *ecs.Entity) bool {
	wc := components.WoundsOf(e)
	return wc != nil && wc.CarriedAt != 0 && level.Tick-wc.CarriedAt <= carriedFor
}

// selfTreat: a person with a medkit and no Medic able to reach them dresses
// their own worst untreated wound that a medkit treats (a weaker result).
func selfTreat(level *world.Level, entity *ecs.Entity, wc *components.WoundsComponent) {
	if wounds.UntreatedNeedingMedkit(wc) == 0 || countInBag(entity, wounds.Get().Medkit) == 0 {
		return
	}
	sc, ok := entity.GetComponent(components.Settlement).(*components.SettlementComponent)
	if ok && medicOn(level, sc.Name) {
		return
	}
	for i := range wc.List {
		w := &wc.List[i]
		if w.Treated() || !wounds.NeedsMedkit(w) {
			continue
		}
		if !takeFromBag(entity, wounds.Get().Medkit) {
			return
		}
		wounds.Treat(w, wounds.TreatSelf)
	}
}

// medicOn reports whether the settlement has a Medic on the level able to
// work now: on shift (or drafted? no: a drafted Medic fights), not down.
func medicOn(level *world.Level, sname string) bool {
	for _, e := range level.Entities {
		if medicAtWork(e, sname) {
			return true
		}
	}
	return false
}

func medicAtWork(e *ecs.Entity, sname string) bool {
	l := components.LifeOf(e)
	if l == nil || l.WorkingJob() != MedicJob || l.Drafted || !components.IsColonyWorker(e, sname) || IsDown(e) || SickWantsBed(e) {
		return false
	}
	return lives.Now == nil || lives.PhaseAt(personName(e), l, lives.HourNow()) == lives.PhaseWork
}

// countInBag counts the items of blueprint in e's bag.
func countInBag(e *ecs.Entity, blueprint string) int {
	inv, ok := e.GetComponent(rlcomponents.Inventory).(*rlcomponents.InventoryComponent)
	if !ok {
		return 0
	}
	n := 0
	for _, it := range inv.Bag {
		if it != nil && it.Blueprint == blueprint {
			n++
		}
	}
	return n
}

// takeFromBag removes one item of blueprint from e's bag.
func takeFromBag(e *ecs.Entity, blueprint string) bool {
	inv, ok := e.GetComponent(rlcomponents.Inventory).(*rlcomponents.InventoryComponent)
	return ok && inv.RemoveItemByName(blueprint)
}

// WalkSlowed is a wounded walker's limp (a break, or the lasting limp an
// old wound left): true when this step is lost. The lost share of steps is
// 1 - the walking speed.
func WalkSlowed(entity *ecs.Entity) bool {
	wc := components.WoundsOf(entity)
	if wc == nil {
		return false // a limp is left by a wound, so its body holds the component
	}
	m := lives.WalkMult(components.LifeOf(entity)) // a limp (stage 2)
	if len(wc.List) > 0 {
		m *= wounds.WalkMult(wc)
	}
	if m >= 1 {
		return false
	}
	wc.WalkDebt += 1 - m
	if wc.WalkDebt >= 1 {
		wc.WalkDebt--
		return true
	}
	return false
}

// woundWorkMult is the wounds' work speed, 1 for anyone unhurt.
func woundWorkMult(entity *ecs.Entity) float64 {
	return wounds.WorkMult(components.WoundsOf(entity))
}

// dist is a walk's rough length between two tiles: Chebyshev on a level,
// ten a level apart.
func dist(ax, ay, az, bx, by, bz int) int {
	return max(abs(ax-bx), abs(ay-by)) + 10*abs(az-bz)
}

func posOf(e *ecs.Entity) (int, int, int, bool) {
	pc, ok := e.GetComponent(rlcomponents.Position).(*rlcomponents.PositionComponent)
	if !ok {
		return 0, 0, 0, false
	}
	return pc.GetX(), pc.GetY(), pc.GetZ(), true
}

// carrierOf is who on the level is carrying (or walking to carry) target.
func carrierOf(level *world.Level, target *ecs.Entity) *ecs.Entity {
	for _, e := range level.Entities {
		wc, ok := e.GetComponent(components.Worker).(*components.WorkerComponent)
		if !ok || wc.CurrentTask == nil || wc.CurrentTask.Completed {
			continue
		}
		if r, ok := wc.CurrentTask.Data.(*task_requests.CarryRequest); ok && r.Target == target {
			return e
		}
	}
	return nil
}

// treaterOf is who on the level is on the way to treat target.
func treaterOf(level *world.Level, target *ecs.Entity) *ecs.Entity {
	for _, e := range level.Entities {
		wc, ok := e.GetComponent(components.Worker).(*components.WorkerComponent)
		if !ok || wc.CurrentTask == nil || wc.CurrentTask.Completed {
			continue
		}
		if r, ok := wc.CurrentTask.Data.(*task_requests.TreatRequest); ok && r.Target == target {
			return e
		}
	}
	return nil
}

// needsCarry reports a downed person lying out of a bed whom nobody is
// carrying and who is not waiting out a failed carry.
func needsCarry(level *world.Level, e *ecs.Entity) bool {
	wc := components.WoundsOf(e)
	if wc == nil || !IsDown(e) || e.HasComponent(rlcomponents.Dead) || Carried(level, e) || level.Tick < wc.NoCarryUntil {
		return false
	}
	w, _ := e.GetComponent(components.Worker).(*components.WorkerComponent)
	return !inBed(w) && carrierOf(level, e) == nil
}

// downedNear is the nearest person of the settlement on the level who
// needs carrying, within reach of e.
func downedNear(level *world.Level, e *ecs.Entity, sname string) *ecs.Entity {
	x, y, z, ok := posOf(e)
	if !ok {
		return nil
	}
	var best *ecs.Entity
	bestD := wounds.Get().Reach + 1
	for _, o := range level.Entities {
		if o == e || !components.IsColonyWorker(o, sname) || !needsCarry(level, o) {
			continue
		}
		ox, oy, oz, _ := posOf(o)
		if d := dist(x, y, z, ox, oy, oz); d < bestD {
			best, bestD = o, d
		}
	}
	return best
}

// patientNear is the nearest person of the settlement on the level with a
// wound or a sickness not treated today whom no one is on the way to treat.
// Someone on their feet whom e, unprotected, could only reach over radiated
// ground is passed over for carryRetry ticks; someone down is gone to.
func patientNear(level *world.Level, e *ecs.Entity, sname string) *ecs.Entity {
	for {
		o := nearestPatient(level, e, sname)
		if o == nil || o == e || IsDown(o) {
			return o
		}
		x, y, z, _ := posOf(o)
		wc := components.WoundsOf(o)
		if wc == nil || !radiatedWay(level, e, x, y, z) {
			return o
		}
		wc.NoTreatUntil = level.Tick + carryRetry
	}
}

// PatientNear is patientNear, for tests.
func PatientNear(level *world.Level, e *ecs.Entity, sname string) *ecs.Entity {
	return patientNear(level, e, sname)
}

func nearestPatient(level *world.Level, e *ecs.Entity, sname string) *ecs.Entity {
	x, y, z, ok := posOf(e)
	if !ok {
		return nil
	}
	var best *ecs.Entity
	bestD := wounds.Get().Reach + 1
	for _, o := range level.Entities {
		if !components.IsColonyWorker(o, sname) && !components.HeldBy(o, sname) || !needsTreating(o) || treaterOf(level, o) != nil {
			continue
		}
		if o != e && Carried(level, o) {
			continue // treated once laid down
		}
		if wc := components.WoundsOf(o); o != e && wc != nil && level.Tick < wc.NoTreatUntil && !IsDown(o) {
			continue
		}
		ox, oy, oz, _ := posOf(o)
		if d := dist(x, y, z, ox, oy, oz); d < bestD {
			best, bestD = o, d
		}
	}
	return best
}

// assign gives e a task directly (not from the queue), not interruptible.
func assign(e *ecs.Entity, action task.TaskAction, x, y, z int, data any) {
	wc := e.GetComponent(components.Worker).(*components.WorkerComponent)
	t := &task.Task{Action: action, X: x, Y: y, Z: z, Data: data}
	t.Start()
	wc.CurrentTask = t
	wc.ApproachFailTicks = 0
	if ai, ok := e.GetComponent(rlcomponents.AIMemory).(*rlcomponents.AIMemoryComponent); ok {
		ai.State = "task"
	}
}

// medicRounds is a Medic's own work on shift, from idle: carry the downed
// to a bed first, then treat whoever has a wound not treated today. true
// when it gave them something to do.
func medicRounds(level *world.Level, e *ecs.Entity, sname string) bool {
	if IsDown(e) {
		return false
	}
	if t := downedNear(level, e, sname); t != nil {
		x, y, z, _ := posOf(t)
		assign(e, task_requests.CarryAction, x, y, z, &task_requests.CarryRequest{Target: t})
		return true
	}
	if t := patientNear(level, e, sname); t != nil {
		x, y, z, _ := posOf(t)
		assign(e, task_requests.TreatAction, x, y, z, &task_requests.TreatRequest{Target: t})
		return true
	}
	return false
}

// carryWithoutMedic: with no Medic at work on the level, anyone free (not
// asleep, not down, not drafted) carries a downed person to a bed. true
// when it gave them the carry.
func carryWithoutMedic(level *world.Level, e *ecs.Entity, sname string) bool {
	if IsDown(e) {
		return false
	}
	t := downedNear(level, e, sname)
	if t == nil || medicOn(level, sname) {
		return false
	}
	x, y, z, _ := posOf(t)
	assign(e, task_requests.CarryAction, x, y, z, &task_requests.CarryRequest{Target: t})
	return true
}

// bedClaims is the beds someone is sleeping in or on the way to (a sleep
// task's bed, a carry's bed), other than self's.
func bedClaims(level *world.Level, self *ecs.Entity) map[[3]int]bool {
	out := map[[3]int]bool{}
	for _, e := range level.Entities {
		if e == self {
			continue
		}
		wc, ok := e.GetComponent(components.Worker).(*components.WorkerComponent)
		if !ok || wc.CurrentTask == nil || wc.CurrentTask.Completed {
			continue
		}
		switch r := wc.CurrentTask.Data.(type) {
		case *task_requests.SleepRequest:
			out[[3]int{r.X, r.Y, r.Z}] = true
		case *task_requests.CarryRequest:
			if r.Bed {
				out[[3]int{r.DestX, r.DestY, r.DestZ}] = true
			}
		}
	}
	return out
}

// BedClaims is bedClaims for the needs system's bed search.
func BedClaims(level *world.Level, self *ecs.Entity) map[[3]int]bool { return bedClaims(level, self) }

// bedFor is the bed a downed person is carried to: the nearest free
// treatment bed on the level, else the nearest free bed (a bed someone
// sleeps in, walks to or is carried to is taken).
func bedFor(level *world.Level, carrier *ecs.Entity) (x, y, z int, ok bool) {
	cx, cy, cz, _ := posOf(carrier)
	claimed := bedClaims(level, carrier)
	best := -1
	for _, list := range [][]*ecs.Entity{level.StaticEntities, level.Entities} {
		for _, b := range list {
			if !b.HasComponent(components.Bed) || b.HasComponent(rlcomponents.Dead) {
				continue
			}
			bx, by, bz, has := posOf(b)
			if !has || claimed[[3]int{bx, by, bz}] {
				continue
			}
			if o := level.GetSolidEntityAt(bx, by, bz); o != nil && o != b && o.HasComponent(components.Worker) {
				continue // someone lies on it
			}
			d := dist(cx, cy, cz, bx, by, bz)
			if !components.IsTreatmentBed(b) {
				d += 1000 // a treatment bed first, wherever it is
			}
			if best < 0 || d < best {
				best, x, y, z, ok = d, bx, by, bz, true
			}
		}
	}
	return
}

// walkTo is a step toward (x, y, z): the pathfinder, else the flood over
// open floor through people (the crowded ship). It counts the turns that
// do not advance on wc; true once they pass carryGiveUp.
func walkTo(level *world.Level, e *ecs.Entity, wc *components.WorkerComponent, x, y, z int) (gaveUp bool) {
	pc := e.GetComponent(rlcomponents.Position).(*rlcomponents.PositionComponent)
	if moved, _ := MoveTowardsTarget(level, e, x, y, z); moved || (pc.GetZ() == z && floodStep(level, e, pc, x, y)) {
		wc.ApproachFailTicks = 0
		return false
	}
	wc.ApproachFailTicks++
	return wc.ApproachFailTicks >= carryGiveUp
}

// handleCarryTask: walk to the downed person, take them up, carry them to a
// bed (a treatment bed first) or to the pod they were sent to, and lay
// them there. Give up when they get up, die, or cannot be reached.
func handleCarryTask(level *world.Level, entity *ecs.Entity, wc *components.WorkerComponent, aiMemory *rlcomponents.AIMemoryComponent) {
	t := wc.CurrentTask
	r, ok := t.Data.(*task_requests.CarryRequest)
	done := func(msg string) {
		CompleteTaskWithMessage(entity, t, msg)
		aiMemory.State = "idle"
		wc.ApproachFailTicks = 0
	}
	if !ok || r.Target == nil || r.Target.HasComponent(rlcomponents.Dead) || !IsDown(r.Target) {
		done("No one to carry") // DRAFT
		return
	}
	tw := components.WoundsOf(r.Target)
	tworker, _ := r.Target.GetComponent(components.Worker).(*components.WorkerComponent)
	if inBed(tworker) {
		done("Already in a bed") // DRAFT
		return
	}
	if r.Turns++; r.Turns > carryMaxTurns {
		tw.NoCarryUntil = level.Tick + carryRetry
		done("Could not carry them there") // DRAFT
		return
	}
	cx, cy, cz, _ := posOf(entity)
	tx, ty, tz, _ := posOf(r.Target)

	if !r.Picked {
		if !rlai.WithinRange(cx, cy, cz, tx, ty, tz, 1, 1, 0) {
			if walkTo(level, entity, wc, tx, ty, tz) {
				tw.NoCarryUntil = level.Tick + carryRetry
				done("Could not reach them") // DRAFT
			}
			return
		}
		// Beside them: where to? A pod they were sent to, else a bed.
		if st, ok := taskStasis(tworker); ok {
			r.DestX, r.DestY, r.DestZ, r.AX, r.AY, r.Pod = st.X, st.Y, st.Z, st.AX, st.AY, true
		} else if bx, by, bz, found := bedFor(level, entity); found {
			r.DestX, r.DestY, r.DestZ, r.AX, r.AY, r.Bed = bx, by, bz, bx, by, true
		} else {
			tw.NoCarryUntil = level.Tick + carryRetry
			done("No bed to carry them to") // DRAFT
			return
		}
		r.Picked = true
		wc.ApproachFailTicks = 0
		emotes.Set(entity, emotes.Exclamation, 5, 2)
	}
	tw.CarriedAt = level.Tick

	if r.Pod {
		if _, still := taskStasis(tworker); !still {
			done("No longer bound for a pod") // DRAFT
			return
		}
	}
	if rlai.WithinRange(cx, cy, cz, r.DestX, r.DestY, r.DestZ, 1, 1, 0) {
		layDown(level, entity, r, tworker)
		tw.CarriedAt = 0
		done("Carried them to safety") // DRAFT
		return
	}
	// Not adjacent to them any more (pushed apart): close up first.
	if !rlai.WithinRange(cx, cy, cz, tx, ty, tz, 1, 1, 0) {
		if walkTo(level, entity, wc, tx, ty, tz) {
			tw.NoCarryUntil = level.Tick + carryRetry
			done("Lost hold of them") // DRAFT
		}
		return
	}
	if walkTo(level, entity, wc, r.AX, r.AY, r.DestZ) {
		tw.NoCarryUntil = level.Tick + carryRetry
		done("Could not carry them there") // DRAFT
		return
	}
	nx, ny, nz, _ := posOf(entity)
	if nx != cx || ny != cy || nz != cz {
		drag(level, entity, r.Target, cx, cy, cz)
	}
}

// drag brings the carried person after their carrier: onto the tile the
// carrier left when it is free and on the carrier's level (a stair taken
// carries them up or down with it), else any free tile beside the carrier.
func drag(level *world.Level, carrier, target *ecs.Entity, fx, fy, fz int) {
	cx, cy, cz, _ := posOf(carrier)
	if fz == cz && canStand(level, fx, fy, fz) {
		level.PlaceEntity(fx, fy, fz, target)
		return
	}
	for dy := -1; dy <= 1; dy++ {
		for dx := -1; dx <= 1; dx++ {
			if (dx != 0 || dy != 0) && canStand(level, cx+dx, cy+dy, cz) {
				level.PlaceEntity(cx+dx, cy+dy, cz, target)
				return
			}
		}
	}
}

// layDown puts the carried person into the pod (the game takes them in)
// or onto the bed, resting there.
func layDown(level *world.Level, carrier *ecs.Entity, r *task_requests.CarryRequest, tworker *components.WorkerComponent) {
	target := r.Target
	if r.Pod {
		if EnterPod != nil {
			EnterPod(level, target, r.DestX, r.DestY, r.DestZ)
		}
		return
	}
	px, py, pz, _ := posOf(target)
	level.PlaceEntity(r.DestX, r.DestY, r.DestZ, target)
	if tworker == nil {
		return
	}
	t := &task.Task{Action: task_requests.SleepAction, X: r.DestX, Y: r.DestY, Z: r.DestZ,
		Data: &task_requests.SleepRequest{X: r.DestX, Y: r.DestY, Z: r.DestZ, Required: downCycle,
			OnBed: true, PrevX: px, PrevY: py, PrevZ: pz}}
	t.Start()
	tworker.CurrentTask = t
	if ai, ok := target.GetComponent(rlcomponents.AIMemory).(*rlcomponents.AIMemoryComponent); ok {
		ai.State = "task"
	}
	emotes.Set(target, emotes.Sleeps, 5, 2)
}

// taskStasis is a downed person's walk to a pod, kept as the wish their
// carrier fulfils.
func taskStasis(w *components.WorkerComponent) (task_requests.StasisRequest, bool) {
	if w == nil || w.CurrentTask == nil || w.CurrentTask.Completed || w.CurrentTask.Action != task_requests.StasisAction {
		return task_requests.StasisRequest{}, false
	}
	r, ok := w.CurrentTask.Data.(task_requests.StasisRequest)
	return r, ok
}

// handleTreatTask: the Medic fetches medkits and medicine from the stores when
// a patient needs them and their bag has none, walks to the patient, works
// beside them, then treats every wound and sickness not treated today (Treat).
func handleTreatTask(level *world.Level, entity *ecs.Entity, wc *components.WorkerComponent, aiMemory *rlcomponents.AIMemoryComponent) {
	t := wc.CurrentTask
	r, ok := t.Data.(*task_requests.TreatRequest)
	done := func(msg string) {
		CompleteTaskWithMessage(entity, t, msg)
		aiMemory.State = "idle"
		wc.ApproachFailTicks = 0
	}
	if !ok || r.Target == nil || r.Target.HasComponent(rlcomponents.Dead) || !needsTreating(r.Target) {
		done("No one to treat") // DRAFT
		return
	}
	d, sd := wounds.Get(), sickness.Get()
	cx, cy, cz, _ := posOf(entity)

	// What the patient needs and the bag has none of, first.
	if wounds.UntreatedNeedingMedkit(components.WoundsOf(r.Target)) > 0 && fetchSupply(level, entity, wc, d.Medkit, d.MedkitCarry, &r.Fetched) {
		return
	}
	if (sickness.NeedsMedicine(components.SicknessOf(r.Target)) || feverShortOfMedkits(entity, r.Target)) && fetchSupply(level, entity, wc, sd.Medicine, sd.MedicineCarry, &r.FetchedMedicine) {
		return
	}

	tx, ty, tz, _ := posOf(r.Target)
	if !rlai.WithinRange(cx, cy, cz, tx, ty, tz, 1, 1, 0) {
		if walkTo(level, entity, wc, tx, ty, tz) {
			done("Could not reach the patient") // DRAFT
		}
		return
	}
	r.Progress += workStep(wc, entity, "Int")
	emotes.Set(entity, emotes.Dots3, 2, 1)
	if r.Progress < d.TreatTurns {
		return
	}
	Treat(entity, r.Target)
	done("Treated a patient") // DRAFT
}

// medicineStandsIn reports whether medicine does for a medkit on patient's
// wound w: an infected one, when they have Blood fever.
func medicineStandsIn(patient *ecs.Entity, w *components.Wound) bool {
	return w.Infected && wounds.NeedsMedkit(w) && feverOf(patient) != ""
}

// feverShortOfMedkits reports a patient with a wound to treat that medicine
// does for, and fewer medkits in the Medic's bag and theirs than they need.
func feverShortOfMedkits(medic, patient *ecs.Entity) bool {
	wc, kit := components.WoundsOf(patient), wounds.Get().Medkit
	if wc == nil || countInBag(medic, kit)+countInBag(patient, kit) >= wounds.UntreatedNeedingMedkit(wc) {
		return false
	}
	for i := range wc.List {
		if w := &wc.List[i]; !w.Treated() && medicineStandsIn(patient, w) {
			return true
		}
	}
	return false
}

// fetchSupply is a Medic's trip to the nearest store holding item, for up to
// carry of it, when their bag has none: true while this turn went on it.
// fetched is set once it is over, with or without any: they go without.
func fetchSupply(level *world.Level, e *ecs.Entity, wc *components.WorkerComponent, item string, carry int, fetched *bool) bool {
	if *fetched || countInBag(e, item) > 0 {
		return false
	}
	store := storeHolding(level, e, item)
	if store == nil {
		*fetched = true
		return false
	}
	x, y, z, _ := posOf(e)
	sx, sy, sz, _ := posOf(store)
	if !rlai.WithinRange(x, y, z, sx, sy, sz, 1, 1, 0) {
		if walkTo(level, e, wc, sx, sy, sz) {
			*fetched = true // go without
			wc.ApproachFailTicks = 0
		}
		return true
	}
	sc := store.GetComponent(components.Storage).(*components.StorageComponent)
	inv, has := e.GetComponent(rlcomponents.Inventory).(*rlcomponents.InventoryComponent)
	for i := 0; has && i < carry; i++ {
		it := sc.TakeOne(item)
		if it == nil {
			break
		}
		inv.AddItem(it)
	}
	*fetched = true
	return true
}

// Treat is the Medic's treatment of every wound of patient not treated
// today: a medkit (medic's bag, then the patient's) on each serious or
// grave one while there are any, else without; and of every sickness, with a
// medicine each the same way. With no medkit left, medicine does for one on the
// infected wound of someone with Blood fever. The patient is glad of it.
func Treat(medic, patient *ecs.Entity) {
	wc := components.WoundsOf(patient)
	if wc == nil {
		wc = &components.WoundsComponent{} // sick and never hurt
	}
	medicine := sickness.Get().Medicine
	takeMedicine := func() bool { return takeFromBag(medic, medicine) || takeFromBag(patient, medicine) }
	sickness.Treat(components.SicknessOf(patient), takeMedicine)
	kit := wounds.Get().Medkit
	for i := range wc.List {
		w := &wc.List[i]
		if w.Treated() {
			continue
		}
		how := wounds.TreatPlain
		if wounds.NeedsMedkit(w) && (takeFromBag(medic, kit) || takeFromBag(patient, kit)) {
			how = wounds.TreatMedkit
		} else if medicineStandsIn(patient, w) && takeMedicine() {
			how = wounds.TreatMedicine
		}
		wounds.Treat(w, how)
	}
	if l := lifeOf(patient); l != nil && lives.Now != nil {
		lives.AddMood(l, MoodTreated, lives.Now())
	}
	emotes.Set(patient, emotes.Heart, 6, 2)
}

// storeHolding is the nearest container of e's settlement on its level
// holding item, or nil.
func storeHolding(level *world.Level, e *ecs.Entity, item string) *ecs.Entity {
	sc, ok := e.GetComponent(components.Settlement).(*components.SettlementComponent)
	if !ok {
		return nil
	}
	x, y, z, _ := posOf(e)
	var best *ecs.Entity
	bestD := -1
	for _, list := range [][]*ecs.Entity{level.StaticEntities, level.Entities} {
		for _, s := range list {
			st, ok := s.GetComponent(components.Storage).(*components.StorageComponent)
			if !ok || st.OwnedBy != sc.Name || !st.HasItem(item) {
				continue
			}
			sx, sy, sz, has := posOf(s)
			if !has {
				continue
			}
			if d := dist(x, y, z, sx, sy, sz); bestD < 0 || d < bestD {
				best, bestD = s, d
			}
		}
	}
	return best
}

// MedicWanted reports that a settlement's Medic job should be held: it is
// open on the level, nobody holds it, and someone there has a wound or a
// sickness not treated today or is down.
func MedicWanted(level *world.Level, sname string) bool {
	if woundedOn(level, sname) == 0 { // the cheap test first: most turns nobody is hurt
		return false
	}
	j := lives.Get().Job(MedicJob)
	return j != nil && JobHolders(level, sname, MedicJob, nil) == 0 && jobOpen(level, j)
}

// woundedOn counts the settlement's people on the level with a wound or a
// sickness not treated today, or down.
func woundedOn(level *world.Level, sname string) int {
	n := 0
	for _, e := range level.Entities {
		if !components.IsColonyWorker(e, sname) && !components.HeldBy(e, sname) {
			continue // the prisoners it holds are its Medic's patients too
		}
		if IsDown(e) || needsTreating(e) {
			n++
		}
	}
	return n
}
