package game

import (
	"encoding/json"
	"fmt"
	"reflect"
	"strings"
	"testing"

	"github.com/mechanical-lich/landing_party/internal/components"
	"github.com/mechanical-lich/landing_party/internal/factory"
	"github.com/mechanical-lich/landing_party/internal/lives"
	"github.com/mechanical-lich/landing_party/internal/sickness"
	"github.com/mechanical-lich/landing_party/internal/task_requests"
	"github.com/mechanical-lich/landing_party/internal/workerai"
	"github.com/mechanical-lich/landing_party/internal/world"
	"github.com/mechanical-lich/landing_party/internal/wounds"
	"github.com/mechanical-lich/ml-rogue-lib/pkg/rlcomponents"
	"github.com/mechanical-lich/mlge/ecs"
	"github.com/mechanical-lich/mlge/task"
)

// Sickness (wounds_sickness_plan.md, stage 3, piece 2). Each test sets up its
// own ship and the people it uses.

const (
	radSick    = "radiation_sickness"
	bloodFever = "blood_fever"
)

// sickShip is a ship at hour, its people labourers.
func sickShip(t *testing.T, hour int) (*WorldManager, *world.Level, []*ecs.Entity) {
	t.Helper()
	_, wm := livesExpedition(t, 5)
	setHour(wm, hour)
	crew := soleShip(wm).colonists()
	for _, e := range crew {
		workerai.SetJob(e, "labourer")
	}
	return wm, soleShip(wm).level(), crew
}

func makeSick(e *ecs.Entity, kind, severity string) {
	sickness.Give(sickness.Of(e), kind, severity, "a test", 1)
}

func sickOf(e *ecs.Entity) []components.Sick {
	if sc := components.SicknessOf(e); sc != nil {
		return sc.List
	}
	return nil
}

// irradiate lays radiation r on the whole of the level.
func irradiate(lvl *world.Level, r uint8) {
	for z := 0; z < lvl.Depth; z++ {
		for y := 0; y < lvl.Height; y++ {
			for x := 0; x < lvl.Width; x++ {
				if tile := lvl.GetTilePtr(x, y, z); tile != nil {
					tile.Radiation = r
				}
			}
		}
	}
}

// cross has the level radiated until e has lost health, then clean, and runs
// on until the crossing is over.
func cross(t *testing.T, wm *WorldManager, lvl *world.Level, e *ecs.Entity, health int) {
	t.Helper()
	from := hpOf(e).Health
	irradiate(lvl, 80)
	for i := 0; i < 1000 && hpOf(e).Health > from-health; i++ {
		shipTicks(wm, 1)
	}
	irradiate(lvl, 0)
	if got := from - hpOf(e).Health; got != health {
		t.Fatalf("the crossing took %d health, want %d", got, health)
	}
	shipTicks(wm, 10*(sickness.Get().CrossingTurns+5))
}

// A crossing of radiated ground makes the unprotected sick by the health it
// took: under a fifth, not at all; the suited, never.
func TestRadiationSicknessByDose(t *testing.T) {
	for _, c := range []struct {
		took int
		want string
	}{{3, ""}, {4, "minor"}, {7, "serious"}, {10, "grave"}} {
		t.Run(fmt.Sprint(c.took), func(t *testing.T) {
			wm, lvl, crew := sickShip(t, 10)
			e, suited := crew[0], crew[1]
			for _, o := range crew {
				if o != suited {
					stripVacuumGear(o)
				}
			}
			helmet(t, suited)
			cross(t, wm, lvl, e, c.took)
			got := ""
			if l := sickOf(e); len(l) > 0 {
				got = l[0].Severity
				if l[0].Kind != radSick || l[0].Cause != "radiated ground" {
					t.Errorf("sick with %+v", l[0])
				}
			}
			if got != c.want {
				t.Errorf("a crossing that took %d: %q, want %q", c.took, got, c.want)
			}
			if len(sickOf(suited)) != 0 {
				t.Error("the suited one is sick")
			}
			if c.want != "" && !newsHas(colonistName(e)+" has Radiation sickness from radiated ground: "+c.want) {
				t.Error("no news of it")
			}
		})
	}
}

func helmet(t *testing.T, e *ecs.Entity) {
	t.Helper()
	stripVacuumGear(e)
	it, err := factory.Create("radiation_head", 0, 0, 0)
	if err != nil {
		t.Fatal(err)
	}
	bagOf(e).Head = it
}

// Two dashes with a step of clean ground between are one crossing.
func TestRadiationCrossingJoinsAcrossAGap(t *testing.T) {
	wm, lvl, crew := sickShip(t, 10)
	e := crew[0]
	stripVacuumGear(e)
	from := hpOf(e).Health
	for _, upTo := range []int{3, 7} {
		irradiate(lvl, 80)
		for i := 0; i < 1000 && hpOf(e).Health > from-upTo; i++ {
			shipTicks(wm, 1)
		}
		irradiate(lvl, 0)
		shipTicks(wm, 30)
	}
	shipTicks(wm, 10*(sickness.Get().CrossingTurns+5))
	if l := sickOf(e); len(l) != 1 || l[0].Severity != "serious" {
		t.Fatalf("sick %+v, want one serious case", l)
	}
}

// People with no life (a rival camp's, an observer run's) catch nothing, nor
// do the young; a teen does.
func TestWhoFallsSick(t *testing.T) {
	_, _, crew := sickShip(t, 10)
	if !sickness.Catches(crew[0]) {
		t.Error("the crew do not fall sick")
	}
	components.LifeOf(crew[1]).Born = 1
	if !sickness.Catches(crew[1]) {
		t.Error("a teen (a colonist's body) does not fall sick")
	}
	crew[2].RemoveComponent(components.Life)
	if sickness.Catches(crew[2]) {
		t.Error("someone with no life falls sick")
	}
	workerai.Dose(crew[2], 10)
	if components.SicknessOf(crew[2]) != nil {
		t.Error("they took a dose")
	}
	f := lives.Get().Family
	for _, bp := range []string{f.Baby, f.Child, "hauler_robot"} {
		e, err := factory.Create(bp, 0, 0, 0)
		if err != nil {
			t.Fatal(err)
		}
		e.AddComponent(components.LifeOf(crew[0]))
		if sickness.Catches(e) {
			t.Errorf("%s falls sick", bp)
		}
	}
}

// The serious go to bed in the working day and stay there, to a treatment bed
// before their own; they get up to eat, go back, and work again once it is
// minor.
func TestSeriousSickKeepToBed(t *testing.T) {
	wm, lvl, crew := sickShip(t, 10)
	cx, cy, cz := shipHullCenter()
	tbed := placeEntity(t, soleShip(wm).ms, "treatment_bed", cx+2, cy+1, cz)
	stockFood(t, holdOf(t, wm), "ration_pack", 6)
	e := crew[0]
	makeSick(e, radSick, "serious")
	needsOf(e).Hunger = 20
	inBed := func() bool { return onBed(lvl, e) == tbed }
	for i := 0; i < 3000 && !inBed(); i++ {
		shipTicks(wm, 1)
	}
	if !inBed() {
		t.Fatalf("not in the treatment bed (in %v)", onBed(lvl, e))
	}
	shipTicks(wm, 1500)
	if !inBed() || hpOf(e).Health > hpOf(e).MaxHealth {
		t.Fatal("up again by day")
	}
	needsOf(e).Hunger = needsOf(e).HungerThreshold + 1
	ate := false
	for i := 0; i < 4000 && !(ate && inBed()); i++ {
		shipTicks(wm, 1)
		ate = ate || needsOf(e).Hunger < 50
	}
	if !ate || !inBed() {
		t.Fatalf("ate %v, back in bed %v", ate, inBed())
	}
	components.SicknessOf(e).List[0].Severity = "minor"
	setHour(wm, 10)
	needsOf(e).Exhaustion = 0
	hpOf(e).Health = hpOf(e).MaxHealth
	for i := 0; i < 500 && workerai.InBed(e); i++ {
		shipTicks(wm, 1)
	}
	if workerai.InBed(e) {
		t.Error("still in bed with a minor case")
	}
}

// With no bed aboard they lie down where they are, and still get up to eat.
func TestSeriousSickWithNoBed(t *testing.T) {
	wm, lvl, crew := sickShip(t, 10)
	for _, list := range [][]*ecs.Entity{append([]*ecs.Entity(nil), lvl.StaticEntities...), append([]*ecs.Entity(nil), lvl.Entities...)} {
		for _, b := range list {
			if b.HasComponent(components.Bed) {
				lvl.RemoveEntity(b)
			}
		}
	}
	stockFood(t, holdOf(t, wm), "ration_pack", 6)
	e := crew[0]
	makeSick(e, radSick, "serious")
	lying := func() bool {
		tk := e.GetComponent(components.Worker).(*components.WorkerComponent).CurrentTask
		return tk != nil && !tk.Completed && tk.Action == task_requests.PassoutAction
	}
	for i := 0; i < 2000 && !lying(); i++ {
		shipTicks(wm, 1)
	}
	shipTicks(wm, 500)
	if !lying() {
		t.Fatal("not lying down by day")
	}
	needsOf(e).Hunger = needsOf(e).HungerThreshold + 1
	for i := 0; i < 4000 && needsOf(e).Hunger > 50; i++ {
		shipTicks(wm, 1)
	}
	if needsOf(e).Hunger > 50 {
		t.Error("did not get up to eat")
	}
}

// Drafted, or hungry with nothing to eat, they are up: bed never starves them.
func TestSickLeaveBedWhenTheyMust(t *testing.T) {
	_, lvl, crew := sickShip(t, 10)
	e := crew[0]
	makeSick(e, radSick, "serious")
	needsOf(e).Hunger = 0
	if !workerai.KeepsToBed(lvl, e) {
		t.Fatal("the serious do not keep to bed")
	}
	noFoodAboard(lvl)
	needsOf(e).Hunger = needsOf(e).HungerThreshold + 1
	if workerai.KeepsToBed(lvl, e) {
		t.Error("hungry, no food, and in bed")
	}
	needsOf(e).Hunger = 0
	components.LifeOf(e).Drafted = true
	if workerai.KeepsToBed(lvl, e) {
		t.Error("drafted, and in bed")
	}
}

// Someone grave with it, never wounded, is down: carried to a treatment bed by
// the Medic, treated there without medicine, and fed.
func TestGraveSicknessCarriedTreatedFed(t *testing.T) {
	wm, lvl, crew := sickShip(t, 10)
	cx, cy, cz := shipHullCenter()
	tbed := placeEntity(t, soleShip(wm).ms, "treatment_bed", cx+2, cy+1, cz)
	medic, e := crew[1], crew[0]
	workerai.SetJob(medic, workerai.MedicJob)
	noFoodAboard(lvl)
	noMedicineAboard(wm)
	stockFood(t, holdOf(t, wm), "ration_pack", 4)
	makeSick(e, radSick, "grave")
	needsOf(e).Hunger = 20
	treated := func() bool { l := sickOf(e); return len(l) > 0 && l[0].Treated() }
	for i := 0; i < 6000 && !(treated() && onBed(lvl, e) == tbed); i++ {
		shipTicks(wm, 1)
	}
	needsOf(e).Hunger = 61
	for i := 0; i < 3000 && needsOf(e).Hunger > 60; i++ {
		shipTicks(wm, 1)
	}
	if !treated() || onBed(lvl, e) != tbed || needsOf(e).Hunger >= 60 {
		t.Fatalf("treated %v, in the bed %v, hunger %d", treated(), onBed(lvl, e) == tbed, needsOf(e).Hunger)
	}
	if c := sickOf(e)[0]; c.Treatment != sickness.TreatPlain {
		t.Errorf("treated %q", c.Treatment)
	}
	page := strings.Join(woundLines(e), "\n")
	for _, want := range []string{"— Sickness —", "Down: cannot work or walk", "Food: fed by " + colonistName(medic),
		"Radiation sickness, grave: a test, star date 1, treated, no medicine"} {
		if !strings.Contains(page, want) {
			t.Errorf("page %q, want %q", page, want)
		}
	}
	if tag := woundTag(e); tag != " [down, sick, treated]" {
		t.Errorf("crew tag %q", tag)
	}
	if sum := woundSummary(nil, crew); !strings.Contains(sum, "down 1") || !strings.Contains(sum, "sick 1") {
		t.Errorf("crew summary %q", sum)
	}
	if !lives.HasMood(components.LifeOf(e), workerai.MoodSick) {
		t.Error("no sick mood")
	}
	// Eased to serious: on their feet again, in the news.
	components.SicknessOf(e).List[0].Heal = 2 - 1e-10
	shipTicks(wm, 30)
	if workerai.IsDown(e) || !newsHas(colonistName(e)+" is back on their feet") {
		t.Errorf("eased, down %v", workerai.IsDown(e))
	}
}

// Sleep gives a serious case no health back; a minor one it does.
func TestSicknessAndSleep(t *testing.T) {
	for sev, heals := range map[string]bool{"minor": true, "serious": false} {
		t.Run(sev, func(t *testing.T) {
			wm, lvl, crew := sickShip(t, 0)
			e := crew[0]
			makeSick(e, radSick, sev)
			needsOf(e).Hunger = 0
			hpOf(e).Health = 8
			for i := 0; i < 2000 && onBed(lvl, e) == nil; i++ {
				shipTicks(wm, 1)
			}
			shipTicks(wm, 1000)
			if got := hpOf(e).Health > 8; got != heals {
				t.Errorf("health %d from 8", hpOf(e).Health)
			}
		})
	}
}

// Radiation sickness left alone can kill: the news, the Legends, the grave and
// the crew's grief name it.
func TestSicknessKills(t *testing.T) {
	c, wm := livesExpedition(t, 5)
	crew := soleShip(wm).colonists()
	e, friend := crew[0], crew[1]
	id := components.EnsureStableID(e)
	lives.Meet(components.LifeOf(friend), id, colonistName(e)).Opinion = 80
	lives.Meet(components.LifeOf(e), components.EnsureStableID(friend), colonistName(friend)).Opinion = 80
	d := *sickness.Get()
	d.Severities = append([]sickness.Severity(nil), d.Severities...)
	d.Severities[2].Clear = 1e-9
	t.Cleanup(sickness.Set(&d))
	makeSick(e, radSick, "grave")
	hpOf(e).Health = d.Severities[2].Damage
	sickOf(e)[0].Age = wounds.Get().TurnsPerDay - 1
	events := len(c.History.Events)
	shipTicks(wm, 40)
	if !e.HasComponent(rlcomponents.Dead) {
		t.Fatalf("alive at %d", hpOf(e).Health)
	}
	name := colonistName(e)
	if !newsHas(name + " has died of Radiation sickness") {
		t.Error("no news of the death")
	}
	told := false
	for _, ev := range c.History.Events[events:] {
		told = told || ev.Type == "person_died" && ev.Vars["colonist"] == name && ev.Vars["cause"] == ", of Radiation sickness"
	}
	if !told {
		t.Error("not in the Legends")
	}
	grave := ""
	for _, s := range soleShip(wm).level().StaticEntities {
		if g := components.GraveOf(s); g != nil && g.Person.Name == name {
			grave = g.Cause
		}
	}
	if grave != ", of Radiation sickness" {
		t.Errorf("grave %q", grave)
	}
	if !lives.HasMood(components.LifeOf(friend), lives.MoodGrief+":"+id) {
		t.Error("the friend does not grieve")
	}
}

// An infected wound's first untreated day after it turned starts Blood fever.
// It takes no health beyond the infection's, a medkit ends it with the
// infection, and it is remembered.
func TestBloodFeverFromAnInfection(t *testing.T) {
	_, lvl, crew := sickShip(t, 10)
	woundData(t, func(d *wounds.Data) { d.Infection.ClearUntreated, d.Severities[1].Worsen = 0, 0 })
	medic, e := crew[1], crew[0]
	woundPerson(t, e, "cut", "serious")
	components.WoundsOf(e).List[0].Infected = true
	h := hpOf(e).Health
	for day := 1; day <= 2; day++ {
		w := &components.WoundsOf(e).List[0]
		w.Age = day*wounds.Get().TurnsPerDay - 1
		workerai.TickWounds(lvl, e)
		if got := h - hpOf(e).Health; got != day*wounds.Get().Infection.Damage {
			t.Fatalf("day %d took %d health in all", day, got)
		}
		if l := sickOf(e); len(l) != 1 || l[0].Kind != bloodFever || l[0].Severity != "serious" || l[0].Cause != "an infected cut" {
			t.Fatalf("day %d: %+v", day, l)
		}
	}
	name := colonistName(e)
	if !newsHas(name + " has Blood fever from an infected cut: serious, and is keeping to bed") {
		t.Error("no news of it")
	}
	if !workerai.KeepsToBed(lvl, e) {
		t.Error("not keeping to bed")
	}
	if tag := woundTag(e); tag != " [hurt, sick]" {
		t.Errorf("crew tag %q", tag)
	}
	giveMedkits(t, func(k *ecs.Entity) { bagOf(medic).AddItem(k) }, 1)
	workerai.Treat(medic, e)
	if page := strings.Join(woundLines(e), "\n"); !strings.Contains(page, "Blood fever, serious: an infected cut,") || !strings.Contains(page, "treated through the wound") {
		t.Errorf("page %q", page)
	}
	h = hpOf(e).Health
	for i := 0; i < wounds.Get().TurnsPerDay && len(sickOf(e)) > 0; i++ {
		workerai.TickWounds(lvl, e)
	}
	if len(sickOf(e)) != 0 || hpOf(e).Health != h {
		t.Fatalf("treated: %+v, health %d from %d", sickOf(e), hpOf(e).Health, h)
	}
	if old := oldWoundLines(e); len(old) != 1 || old[0] != "Has had: Blood fever" {
		t.Errorf("old wounds %q", old)
	}
}

// An infection that kills someone with Blood fever is a death of the fever.
func TestBloodFeverNamesTheDeath(t *testing.T) {
	_, lvl, crew := sickShip(t, 10)
	woundData(t, func(d *wounds.Data) { d.Infection.ClearUntreated = 0 })
	e := crew[0]
	woundPerson(t, e, "cut", "serious")
	toDayTurn(e).Infected = true
	makeSick(e, bloodFever, "serious")
	hpOf(e).Health = 1
	workerai.TickWounds(lvl, e)
	if d := components.WoundsOf(e).DiedOf; !e.HasComponent(rlcomponents.Dead) || d != "Blood fever" {
		t.Fatalf("died of %q", d)
	}
}

// A Medic too sick to work treats themself and goes to bed, and gets up to do
// it again once a day.
func TestSickMedicTreatsThemself(t *testing.T) {
	wm, lvl, crew := sickShip(t, 10)
	cx, cy, cz := shipHullCenter()
	tbed := placeEntity(t, soleShip(wm).ms, "treatment_bed", cx+2, cy+1, cz)
	medic := crew[1]
	workerai.SetJob(medic, workerai.MedicJob)
	makeSick(medic, radSick, "serious")
	needsOf(medic).Hunger = 0
	for i := 0; i < 3000 && onBed(lvl, medic) == nil; i++ {
		shipTicks(wm, 1)
	}
	if onBed(lvl, medic) != tbed || !sickOf(medic)[0].Treated() {
		t.Fatalf("in the treatment bed %v, %+v", onBed(lvl, medic) == tbed, sickOf(medic))
	}
	sickOf(medic)[0].TreatedUntil = 0 // the next day
	for i := 0; i < 3000 && !(sickOf(medic)[0].Treated() && onBed(lvl, medic) == tbed); i++ {
		shipTicks(wm, 1)
	}
	if onBed(lvl, medic) != tbed || !sickOf(medic)[0].Treated() {
		t.Errorf("the next day: in the treatment bed %v, %+v", onBed(lvl, medic) == tbed, sickOf(medic))
	}
}

// Friends worry for someone down with a sickness, with no wound held.
func TestSicknessWorry(t *testing.T) {
	_, lvl, crew := sickShip(t, 10)
	e, friend := crew[0], crew[1]
	id := components.EnsureStableID(e)
	lives.Meet(components.LifeOf(friend), id, colonistName(e)).Opinion = 80
	makeSick(e, radSick, "grave")
	workerai.TickWounds(lvl, e)
	if !lives.HasMood(components.LifeOf(friend), workerai.MoodFriendHurt+":"+id) {
		t.Error("the friend does not worry")
	}
}

// A pod stops a sickness, and a crossing not yet counted, where they stand.
func TestSicknessPausedInPod(t *testing.T) {
	c, wm := livesExpedition(t, 21)
	e := soleShip(wm).colonists()[0]
	makeSick(e, radSick, "grave")
	sc := components.SicknessOf(e)
	sc.List[0].Age, sc.List[0].Heal = 1700, 0.5
	sc.Dose, sc.Clear = 5, 2
	h := hpOf(e).Health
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
	got := components.SicknessOf(back)
	if got == nil || len(got.List) != 1 || got.List[0].Age != 1700 || got.List[0].Heal != 0.5 || got.Dose != 5 || got.Clear != 2 || hpOf(back).Health != h {
		t.Fatalf("woke with %+v, health %d", got, hpOf(back).Health)
	}
}

// saveLoadLevel is the level as a save would bring it back; edit, if any,
// changes the save's JSON first.
func saveLoadLevel(t *testing.T, lvl *world.Level, edit func([]byte) []byte) *world.Level {
	t.Helper()
	raw, err := json.Marshal(world.SaveLevel(lvl))
	if err != nil {
		t.Fatal(err)
	}
	if edit != nil {
		raw = edit(raw)
	}
	var data world.SaveData
	if err := json.Unmarshal(raw, &data); err != nil {
		t.Fatal(err)
	}
	return world.LoadSaveData(data)
}

func personNamed(t *testing.T, lvl *world.Level, name string) *ecs.Entity {
	t.Helper()
	for _, e := range lvl.Entities {
		if components.LifeOf(e) != nil && colonistName(e) == name {
			return e
		}
	}
	t.Fatalf("%s is not on the level", name)
	return nil
}

func TestSicknessSaveRoundTrip(t *testing.T) {
	_, lvl, crew := sickShip(t, 10)
	e := crew[0]
	makeSick(e, radSick, "serious")
	sc := components.SicknessOf(e)
	sickness.Treat(sc, nil)
	sc.List[0].Worsened, sc.List[0].Heal, sc.Had, sc.Dose, sc.Clear = true, 0.25, []string{bloodFever}, 3, 1
	back := components.SicknessOf(personNamed(t, saveLoadLevel(t, lvl, nil), colonistName(e)))
	if !reflect.DeepEqual(sc, back) {
		t.Errorf("saved %+v, loaded %+v", sc, back)
	}
}

// A save from before sickness (version 17, with no Sickness component
// anywhere) loads with nobody sick, and its infected wound turns to Blood
// fever on its next untreated day.
func TestSaveFromBeforeSicknessLoads(t *testing.T) {
	_, lvl, crew := sickShip(t, 10)
	woundData(t, func(d *wounds.Data) { d.Infection.ClearUntreated = 0 })
	e := crew[0]
	woundPerson(t, e, "cut", "serious")
	toDayTurn(e).Infected = true
	loaded := saveLoadLevel(t, lvl, func(raw []byte) []byte {
		if strings.Contains(string(raw), `"Sickness"`) {
			t.Error("people never sick are saved with a Sickness component")
		}
		return raw
	})
	back := personNamed(t, loaded, colonistName(e))
	if len(sickOf(back)) != 0 {
		t.Fatalf("loaded sick: %+v", sickOf(back))
	}
	workerai.TickWounds(loaded, back)
	if l := sickOf(back); len(l) != 1 || l[0].Kind != bloodFever {
		t.Fatalf("after an untreated day: %+v", l)
	}
}

// With nobody sick a ship runs exactly as it does with no sickness in the
// data, wounded aboard or not.
func TestNobodySickRunsTheSame(t *testing.T) {
	run := func(t *testing.T, on bool) string {
		if !on {
			defer sickness.Set(&sickness.Data{})()
		}
		wm, _, crew := sickShip(t, 10)
		seedGlobalRand(t, 1)
		for i, e := range crew {
			needsOf(e).Hunger = 55 + 5*i
		}
		woundPerson(t, crew[1], "cut", "serious")
		woundPerson(t, crew[2], "burn", "grave")
		var b strings.Builder
		for i := 0; i < 40; i++ {
			shipTicks(wm, 100)
			for _, e := range crew {
				pc, _ := entityPos(e)
				ai := e.GetComponent(rlcomponents.AIMemory).(*rlcomponents.AIMemoryComponent)
				fmt.Fprintln(&b, i, colonistName(e), pc.GetX(), pc.GetY(), pc.GetZ(), ai.State, needsOf(e).Hunger, needsOf(e).Exhaustion, hpOf(e).Health)
			}
		}
		return b.String()
	}
	var with, without string
	t.Run("with", func(t *testing.T) { with = run(t, true) })
	t.Run("without", func(t *testing.T) { without = run(t, false) })
	if with == "" || with != without {
		t.Fatal("the runs differ")
	}
}

// Someone asleep already as the sickness turns serious gets up for a treatment
// bed.
func TestSickLeaveTheFloorForATreatmentBed(t *testing.T) {
	wm, lvl, crew := sickShip(t, 10)
	cx, cy, cz := shipHullCenter()
	e := crew[0]
	stripVacuumGear(e)
	pc, _ := entityPos(e)
	wc := e.GetComponent(components.Worker).(*components.WorkerComponent)
	tk := &task.Task{Action: task_requests.PassoutAction, X: pc.GetX(), Y: pc.GetY(), Z: pc.GetZ(),
		Data: &task_requests.PassoutRequest{Required: 10}}
	tk.Start()
	wc.CurrentTask = tk
	e.GetComponent(rlcomponents.AIMemory).(*rlcomponents.AIMemoryComponent).State = "task"
	needsOf(e).Hunger, needsOf(e).Exhaustion = 0, needsOf(e).MaxExhaustion
	makeSick(e, radSick, "serious")
	tbed := placeEntity(t, soleShip(wm).ms, "treatment_bed", cx+2, cy+1, cz)
	for i := 0; i < 4000 && onBed(lvl, e) != tbed; i++ {
		shipTicks(wm, 1)
	}
	if onBed(lvl, e) != tbed {
		t.Error("still on the floor")
	}
}

// The game never walks the unprotected over radiated ground for this: the
// Medic leaves a patient on their feet beyond it, and goes once they are down
// or the Medic is protected; the sick lie down on their own side of it.
func TestSicknessDoesNotCrossRadiation(t *testing.T) {
	ms, medic := radiationScene(t)
	lvl := ms.level
	patient := multiWorker(t, ms, 12, 2)
	stripVacuumGear(patient)
	for y := 0; y < lvl.Height; y++ {
		for x := 6; x <= 8; x++ {
			lvl.GetTilePtr(x, y, 0).Radiation = 80
		}
	}
	name := ms.MainSettlement.Name
	makeSick(patient, radSick, "serious")
	patient.AddComponent(&components.WoundsComponent{})
	if got := workerai.PatientNear(lvl, medic, name); got != nil {
		t.Error("the Medic would cross for someone on their feet")
	}
	fresh := func() { components.WoundsOf(patient).NoTreatUntil = 0 }
	fresh()
	helmet(t, medic)
	if got := workerai.PatientNear(lvl, medic, name); got != patient {
		t.Error("the Medic, protected, does not go")
	}
	fresh()
	bagOf(medic).Head = nil
	components.SicknessOf(patient).List[0].Severity = "grave"
	components.SicknessOf(patient).Down = true
	if got := workerai.PatientNear(lvl, medic, name); got != patient {
		t.Error("the Medic does not go to someone down")
	}
	components.SicknessOf(patient).List[0].Severity = "serious"
	components.SicknessOf(patient).Down = false
	placeEntity(t, ms, "treatment_bed", 2, 4, 0)
	if _, _, _, ok := workerai.SickBed(lvl, patient); ok {
		t.Error("the sick would cross for a bed")
	}
	components.SicknessOf(patient).NoBedUntil = 0
	helmet(t, patient)
	if _, _, _, ok := workerai.SickBed(lvl, patient); !ok {
		t.Error("the sick, protected, find no bed")
	}
}

// A death on radiated ground is told as of radiation: aboard and on a site, in
// the news, the Legends and on the grave. One already dying of something else
// as the ground takes its share is not.
func TestRadiationDeathGivesItsCause(t *testing.T) {
	c, wm := livesExpedition(t, 5)
	lvl, crew := soleShip(wm).level(), soleShip(wm).colonists()
	e := crew[0]
	stripVacuumGear(e)
	hpOf(e).Health = 1
	pc, _ := entityPos(e)
	lvl.GetTilePtr(pc.GetX(), pc.GetY(), pc.GetZ()).Radiation = 80
	name, events := colonistName(e), len(c.History.Events)
	shipTicks(wm, 40)
	if !e.HasComponent(rlcomponents.Dead) {
		t.Fatalf("alive at %d", hpOf(e).Health)
	}
	if !newsHas(name + " has died of radiation.") {
		t.Error("no news of the cause")
	}
	told := false
	for _, ev := range c.History.Events[events:] {
		told = told || ev.Type == "person_died" && ev.Vars["colonist"] == name && ev.Vars["cause"] == ", of radiation"
	}
	if !told {
		t.Error("the Legends do not say it")
	}
	grave := ""
	for _, s := range lvl.StaticEntities {
		if g := components.GraveOf(s); g != nil && g.Person.Name == name {
			grave = g.Cause
		}
	}
	if grave != ", of radiation" {
		t.Errorf("grave %q", grave)
	}

	other := crew[1]
	hpOf(other).Health = -1 // a blow took the last of it, then the ground 1
	workerai.Dose(other, 1)
	if wc := components.WoundsOf(other); wc != nil && wc.DiedOf != "" {
		t.Errorf("killed by a blow, told as of %s", wc.DiedOf)
	}
}
