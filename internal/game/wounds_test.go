package game

import (
	"testing"

	"github.com/mechanical-lich/landing_party/internal/components"
	"github.com/mechanical-lich/landing_party/internal/factory"
	"github.com/mechanical-lich/landing_party/internal/lives"
	"github.com/mechanical-lich/landing_party/internal/task_requests"
	"github.com/mechanical-lich/landing_party/internal/workerai"
	"github.com/mechanical-lich/landing_party/internal/world"
	"github.com/mechanical-lich/landing_party/internal/wounds"
	"github.com/mechanical-lich/ml-rogue-lib/pkg/rlcomponents"
	"github.com/mechanical-lich/mlge/ecs"
)

// Wounds and the Medic (wounds_sickness_plan.md, stage 1). Every test sets
// up its own ship and the people it uses by name (job, place, wound), so
// none depends on another's state or on who the seed made first.

func woundPerson(t *testing.T, e *ecs.Entity, kind, severity string) {
	t.Helper()
	if wounds.Inflict(e, kind, severity, "a test", 1) == nil {
		t.Fatalf("%s took no wound", colonistName(e))
	}
}

// onBed reports whether e rests on a bed, and which.
func onBed(level *world.Level, e *ecs.Entity) *ecs.Entity {
	wc, _ := e.GetComponent(components.Worker).(*components.WorkerComponent)
	if wc == nil || wc.CurrentTask == nil || wc.CurrentTask.Completed {
		return nil
	}
	sr, ok := wc.CurrentTask.Data.(*task_requests.SleepRequest)
	if !ok || !sr.OnBed {
		return nil
	}
	for _, list := range [][]*ecs.Entity{level.StaticEntities, level.Entities} {
		for _, b := range list {
			if pc, ok := entityPos(b); ok && b.HasComponent(components.Bed) && pc.GetX() == sr.X && pc.GetY() == sr.Y && pc.GetZ() == sr.Z {
				return b
			}
		}
	}
	return nil
}

// holdOf is a container of the ship's settlement aboard.
func holdOf(t *testing.T, wm *WorldManager) *components.StorageComponent {
	t.Helper()
	for _, list := range [][]*ecs.Entity{soleShip(wm).level().StaticEntities, soleShip(wm).level().Entities} {
		for _, e := range list {
			if sc, ok := e.GetComponent(components.Storage).(*components.StorageComponent); ok && sc.OwnedBy == soleShip(wm).name() {
				return sc
			}
		}
	}
	t.Fatal("no container aboard")
	return nil
}

func giveMedkits(t *testing.T, to func(*ecs.Entity), n int) {
	t.Helper()
	for i := 0; i < n; i++ {
		kit, err := factory.Create("medkit", 0, 0, 0)
		if err != nil {
			t.Fatal(err)
		}
		to(kit)
	}
}

func bagOf(e *ecs.Entity) *rlcomponents.InventoryComponent {
	return e.GetComponent(rlcomponents.Inventory).(*rlcomponents.InventoryComponent)
}

func countKits(items []*ecs.Entity) int {
	n := 0
	for _, it := range items {
		if it != nil && it.Blueprint == "medkit" {
			n++
		}
	}
	return n
}

// A hard enough hit leaves a named wound: kind from the weapon, severity
// from the share of health; a graze leaves none; a person's bare hands a
// break.
func TestWoundsFromHits(t *testing.T) {
	_, wm := livesExpedition(t, 5)
	crew := soleShip(wm).colonists()
	a, b := crew[0], crew[1]
	bagOf(a).RightHand = nil // bare hands
	maxH := b.GetComponent(rlcomponents.Health).(*rlcomponents.HealthComponent).MaxHealth
	share := func(f float64) int { return int(f*float64(maxH) + 0.999) }
	if w := wounds.FromHit(a, b, share(0.15), 7); w != nil {
		t.Fatalf("a graze (15%%) left %+v", w)
	}
	w := wounds.FromHit(a, b, share(0.4), 7)
	if w == nil || w.Kind != "break" || w.Severity != "serious" || w.Cause != colonistName(a) || w.Day != 7 {
		t.Fatalf("bare hands, 40%% of health: %+v", w)
	}
	laser, err := factory.Create("laser_pistol", 0, 0, 0)
	if err != nil {
		t.Fatal(err)
	}
	bagOf(a).RightHand = laser
	w = wounds.FromHit(a, b, share(0.6), 7)
	if w == nil || w.Kind != "burn" || w.Severity != "grave" {
		t.Fatalf("a laser, 60%% of health: %+v", w)
	}
	if !workerai.IsDown(b) || len(components.WoundsOf(b).List) != 2 {
		t.Fatalf("down %v, wounds %+v", workerai.IsDown(b), components.WoundsOf(b).List)
	}
	robot, err := factory.Create("hauler_robot", 0, 0, 0)
	if err != nil {
		t.Fatal(err)
	}
	if wounds.FromHit(a, robot, 20, 7) != nil {
		t.Error("a robot took a wound")
	}
}

// A wound slows: a cut the work, a break the walk and the load.
func TestWoundsSlow(t *testing.T) {
	_, wm := livesExpedition(t, 5)
	e := soleShip(wm).colonists()[0]
	capBefore := workerai.CarryCapacity(e)
	woundPerson(t, e, "break", "serious")
	if got := workerai.CarryCapacity(e); got >= capBefore {
		t.Errorf("a break left the load at %d (was %d)", got, capBefore)
	}
	lost := 0
	for i := 0; i < 100; i++ {
		if workerai.WalkSlowed(e) {
			lost++
		}
	}
	if lost != 25 {
		t.Errorf("a serious break lost %d of 100 steps, want 25", lost)
	}
}

// With no Medic, someone free carries a downed person to a bed, where they
// rest; nobody walks off it while down.
func TestWoundsDownCarriedToBed(t *testing.T) {
	_, wm := livesExpedition(t, 5)
	lvl := soleShip(wm).level()
	setHour(wm, 10)
	crew := soleShip(wm).colonists()
	for _, e := range crew {
		workerai.SetJob(e, "labourer")
	}
	down := crew[0]
	woundPerson(t, down, "cut", "grave")
	var bed *ecs.Entity
	for i := 0; i < 2000 && bed == nil; i++ {
		shipTicks(wm, 1)
		bed = onBed(lvl, down)
	}
	if bed == nil {
		pc, _ := entityPos(down)
		t.Fatalf("never carried to a bed (at %d,%d)", pc.GetX(), pc.GetY())
	}
	shipTicks(wm, 300)
	if onBed(lvl, down) == nil && workerai.IsDown(down) {
		t.Error("left the bed while down")
	}
}

// The Medic: with a treatment bed aboard, the Medic carries a downed person
// to it, fetches medkits from the hold and treats the grave wound with one;
// the patient is glad of it.
func TestWoundsMedicCarriesAndTreats(t *testing.T) {
	_, wm := livesExpedition(t, 5)
	ms := soleShip(wm).ms
	cx, cy, cz := shipHullCenter()
	tbed := placeEntity(t, ms, "treatment_bed", cx+2, cy+1, cz)
	setHour(wm, 10)
	crew := soleShip(wm).colonists()
	for _, e := range crew {
		workerai.SetJob(e, "labourer")
	}
	medic, patient := crew[1], crew[0]
	workerai.SetJob(medic, workerai.MedicJob)
	if components.LifeOf(medic).Job != workerai.MedicJob {
		t.Fatal("the Medic's job is not open with a treatment bed aboard")
	}
	hold := holdOf(t, wm)
	giveMedkits(t, func(k *ecs.Entity) { hold.AddItem(k) }, 2)
	woundPerson(t, patient, "burn", "grave")

	treated := false
	for i := 0; i < 3000 && !treated; i++ {
		shipTicks(wm, 1)
		w := components.WoundsOf(patient).List[0]
		treated = w.Treated() && onBed(ms.level, patient) != nil
	}
	if !treated {
		t.Fatalf("not treated in a bed: %+v, on bed %v", components.WoundsOf(patient).List, onBed(ms.level, patient) != nil)
	}
	if onBed(ms.level, patient) != tbed {
		t.Error("carried to a plain bed with a treatment bed free")
	}
	if w := components.WoundsOf(patient).List[0]; w.Treatment != wounds.TreatMedkit {
		t.Errorf("treated %q, want with a medkit", w.Treatment)
	}
	if got := countKits(hold.Items) + countKits(bagOf(medic).Bag); got != 1 {
		t.Errorf("%d medkits left, want 1", got)
	}
	if !lives.HasMood(components.LifeOf(patient), workerai.MoodTreated) || !lives.HasMood(components.LifeOf(patient), workerai.MoodHurt) {
		t.Errorf("moods %+v", components.LifeOf(patient).Moods)
	}
}

// Treatment without a medkit still counts (no worsening) but heals slower.
func TestWoundsTreatWithoutMedkit(t *testing.T) {
	_, wm := livesExpedition(t, 5)
	crew := soleShip(wm).colonists()
	medic, patient := crew[1], crew[0]
	woundPerson(t, patient, "cut", "serious")
	workerai.Treat(medic, patient)
	w := components.WoundsOf(patient).List[0]
	if w.Treatment != wounds.TreatPlain || wounds.Rate(&w, false) >= wounds.Get().Rates[wounds.TreatMedkit] {
		t.Fatalf("treated %q at %v", w.Treatment, wounds.Rate(&w, false))
	}
}

// A person carrying a medkit with no Medic at work dresses their own
// serious wound with it.
func TestWoundsSelfTreat(t *testing.T) {
	_, wm := livesExpedition(t, 5)
	setHour(wm, 10)
	e := soleShip(wm).colonists()[0]
	workerai.SetJob(e, "labourer")
	giveMedkits(t, func(k *ecs.Entity) { bagOf(e).AddItem(k) }, 1)
	woundPerson(t, e, "cut", "serious")
	for i := 0; i < 400 && !components.WoundsOf(e).List[0].Treated(); i++ {
		shipTicks(wm, 1)
	}
	w := components.WoundsOf(e).List[0]
	if w.Treatment != wounds.TreatSelf || countKits(bagOf(e).Bag) != 0 {
		t.Fatalf("treatment %q, %d medkits in the bag", w.Treatment, countKits(bagOf(e).Bag))
	}
}

// A body with no life (a rival's, an observer run's) is tended by its camp:
// its wounds never worsen, and heal.
func TestWoundsCampTendsTheLifeless(t *testing.T) {
	_, wm := livesExpedition(t, 5)
	lvl := soleShip(wm).level()
	e := soleShip(wm).colonists()[0]
	e.RemoveComponent(components.Life)
	woundPerson(t, e, "cut", "serious")
	seedGlobalRand(t, 1)
	for i := 0; i < wounds.Get().TurnsPerDay; i++ { // a day: a camp-tended serious wound heals in 1.6 (2 days at 1.25)
		workerai.TickWounds(lvl, e)
	}
	wc := components.WoundsOf(e)
	if len(wc.List) != 1 || wc.List[0].Severity != "serious" || wc.List[0].TreatedUntil == 0 || wc.List[0].Worsened {
		t.Fatalf("%+v", wc.List)
	}
}

// A pod pauses a wound: it goes into the pod with the person, neither heals
// nor worsens while they sleep, and wakes with them (the Body is the save
// form, so this is also the wound's save).
func TestWoundsPausedInPod(t *testing.T) {
	c, wm := livesExpedition(t, 21)
	e := soleShip(wm).colonists()[0]
	woundPerson(t, e, "break", "serious")
	wounds.Treat(&components.WoundsOf(e).List[0], wounds.TreatMedkit)
	components.WoundsOf(e).List[0].Age = 30
	pod := freePod(t, wm)
	if err := wm.PutInPod(e, pod); err != nil {
		t.Fatal(err)
	}
	shipTicks(wm, 3000)
	c.StarDate += 5
	back, err := wm.WakeSleeper(pod)
	if err != nil {
		t.Fatal(err)
	}
	wc := components.WoundsOf(back)
	if wc == nil || len(wc.List) != 1 {
		t.Fatalf("woke with %+v", wc)
	}
	if w := wc.List[0]; w.Kind != "break" || w.Severity != "serious" || w.Age != 30 || !w.Treated() || w.Treatment != wounds.TreatMedkit {
		t.Errorf("the wound changed asleep: %+v", w)
	}
}

// A downed person sent to a pod is carried there.
func TestWoundsDownCarriedToPod(t *testing.T) {
	_, wm := livesExpedition(t, 22)
	setHour(wm, 10)
	crew := soleShip(wm).colonists()
	for _, e := range crew {
		workerai.SetJob(e, "labourer")
	}
	down := crew[0]
	woundPerson(t, down, "break", "grave")
	shipTicks(wm, 2) // lies down
	pod := freePod(t, wm)
	if err := wm.SendToPod(down, pod); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 3000 && components.StasisPodOf(pod).Sleeper == nil; i++ {
		shipTicks(wm, 1)
	}
	if components.StasisPodOf(pod).Sleeper == nil {
		pc, _ := entityPos(down)
		t.Fatalf("never carried to the pod (at %d,%d)", pc.GetX(), pc.GetY())
	}
}

// Only the hurt sleep in a treatment bed; the Medic's job opens with one.
func TestWoundsTreatmentBedIsForTheHurt(t *testing.T) {
	_, wm := livesExpedition(t, 5)
	ms := soleShip(wm).ms
	if hasJob(workerai.OpenJobs(ms.level), workerai.MedicJob) {
		t.Fatal("the Medic's job is open with no treatment bed")
	}
	cx, cy, cz := shipHullCenter()
	b := placeEntity(t, ms, "treatment_bed", cx+2, cy+1, cz)
	if !components.IsTreatmentBed(b) || !hasJob(workerai.OpenJobs(ms.level), workerai.MedicJob) {
		t.Fatal("no Medic's job with a treatment bed aboard")
	}
	// Bedtime for everyone: nobody unhurt takes the treatment bed.
	setHour(wm, 2)
	for i := 0; i < 600; i++ {
		shipTicks(wm, 1)
		for _, e := range soleShip(wm).colonists() {
			if onBed(ms.level, e) == b && !workerai.Hurt(e) {
				t.Fatalf("%s, unhurt, sleeps in the treatment bed", colonistName(e))
			}
		}
	}
}

func hasJob(jobs []*lives.Job, id string) bool {
	for _, j := range jobs {
		if j.ID == id {
			return true
		}
	}
	return false
}

// A brawl leaves both a minor wound.
func TestWoundsBrawl(t *testing.T) {
	_, wm := livesExpedition(t, 5)
	crew := soleShip(wm).colonists()
	a, b := crew[0], crew[1]
	al, bl := components.LifeOf(a), components.LifeOf(b)
	sour(a, b, 20)
	lives.AddMoodValue(al, "test", -40, 0, 0)
	lives.AddMoodValue(bl, "test", -40, 0, 0)
	workerai.Argue(soleShip(wm).level(), a, al, b, bl, 10)
	for _, e := range []*ecs.Entity{a, b} {
		wc := components.WoundsOf(e)
		if wc == nil || len(wc.List) != 1 || wc.List[0].Severity != "minor" || wc.List[0].Kind != "break" {
			t.Fatalf("%s after a brawl: %+v", colonistName(e), wc)
		}
	}
}

// A grave wound that heals to serious lets them up: off the floor and back
// to their day.
func TestWoundsGetUp(t *testing.T) {
	_, wm := livesExpedition(t, 5)
	setHour(wm, 10)
	e := soleShip(wm).colonists()[0]
	workerai.SetJob(e, "labourer")
	woundPerson(t, e, "cut", "grave")
	shipTicks(wm, 20)
	ai := e.GetComponent(rlcomponents.AIMemory).(*rlcomponents.AIMemoryComponent)
	if !workerai.IsDown(e) || (ai.State != "down" && !workerai.InBed(e) && !workerai.Carried(soleShip(wm).level(), e)) {
		t.Fatalf("down %v, state %q", workerai.IsDown(e), ai.State)
	}
	w := &components.WoundsOf(e).List[0]
	w.Heal = wounds.Get().Severities[2].Days - 0.001
	for i := 0; i < 100 && workerai.IsDown(e); i++ {
		shipTicks(wm, 1)
	}
	shipTicks(wm, 30)
	if workerai.IsDown(e) || ai.State == "down" {
		t.Fatalf("still down: %v, state %q, %+v", workerai.IsDown(e), ai.State, components.WoundsOf(e).List)
	}
	if components.WoundsOf(e).List[0].Severity != "serious" {
		t.Errorf("eased to %q, want serious", components.WoundsOf(e).List[0].Severity)
	}
}
