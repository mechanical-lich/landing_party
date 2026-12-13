package game

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"

	"github.com/mechanical-lich/landing_party/internal/campaign"
	"github.com/mechanical-lich/landing_party/internal/components"
	"github.com/mechanical-lich/landing_party/internal/history"
	"github.com/mechanical-lich/landing_party/internal/lives"
	"github.com/mechanical-lich/landing_party/internal/workerai"
	"github.com/mechanical-lich/landing_party/internal/world"
	"github.com/mechanical-lich/landing_party/internal/wounds"
	"github.com/mechanical-lich/ml-rogue-lib/pkg/rlcomponents"
	"github.com/mechanical-lich/mlge/ecs"
	"github.com/mechanical-lich/mlge/event"
)

// Wounds stage 2 (wounds_sickness_plan.md): infection, death, lasting
// marks, the Legends and the moods. Each test sets up its own ship and
// names the people it uses; the odds it needs sure are set in a copy of the
// data, restored after.

// woundData runs f on a copy of the wound data and uses the copy for the
// test.
func woundData(t *testing.T, f func(d *wounds.Data)) {
	t.Helper()
	d := *wounds.Get()
	d.Severities = append([]wounds.Severity(nil), d.Severities...)
	cp := func(m map[string]float64) map[string]float64 {
		out := map[string]float64{}
		for k, v := range m {
			out[k] = v
		}
		return out
	}
	d.Marks.Chance, d.Marks.Care = cp(d.Marks.Chance), cp(d.Marks.Care)
	byKind := map[string]map[string]int{}
	for k, m := range d.Marks.ByKind {
		byKind[k] = map[string]int{}
		for id, w := range m {
			byKind[k][id] = w
		}
	}
	d.Marks.ByKind = byKind
	f(&d)
	t.Cleanup(wounds.Set(&d))
}

// toDayTurn sets e's first wound to the turn before its day's roll.
func toDayTurn(e *ecs.Entity) *components.Wound {
	w := &components.WoundsOf(e).List[0]
	w.Age = wounds.Get().TurnsPerDay - 1
	return w
}

// newsHas delivers the queued messages and reports whether the log holds
// text.
func newsHas(text string) bool {
	event.GetQueuedInstance().HandleQueue()
	return logHas(text)
}

func hpOf(e *ecs.Entity) *rlcomponents.HealthComponent {
	return e.GetComponent(rlcomponents.Health).(*rlcomponents.HealthComponent)
}

// An untreated serious wound turns infected on its day's roll: the news,
// the person's page and the crew list say so.
func TestWoundTurnsInfected(t *testing.T) {
	_, wm := livesExpedition(t, 5)
	woundData(t, func(d *wounds.Data) { d.Severities[1].Worsen, d.Severities[1].Infect = 0, 1 })
	e := wm.ShipColonists()[0]
	woundPerson(t, e, "cut", "serious")
	toDayTurn(e)
	workerai.TickWounds(wm.shipLevel.level, e)
	wc := components.WoundsOf(e)
	if !wc.List[0].Infected || !wounds.Infected(wc) {
		t.Fatalf("not infected: %+v", wc.List[0])
	}
	name := colonistName(e)
	if !newsHas(name + "'s cut has turned: it is infected") {
		t.Error("no news of the infection")
	}
	if !strings.Contains(woundTag(e), "infected") {
		t.Errorf("crew tag %q", woundTag(e))
	}
	if lines := wounds.Lines(components.WoundsOf(e)); len(lines) == 0 || !strings.Contains(lines[0], "infected") {
		t.Errorf("page %q", lines)
	}
	if sum := woundSummary(nil, []*ecs.Entity{e}); !strings.Contains(sum, "infected 1") {
		t.Errorf("crew summary %q", sum)
	}
}

// The Medic's treatment stops the turning: a treated serious wound neither
// worsens nor turns on sure rolls, and a treated infection takes no health
// and clears. The patient is glad of it (the treated mood).
func TestWoundTreatmentStopsTurning(t *testing.T) {
	_, wm := livesExpedition(t, 5)
	woundData(t, func(d *wounds.Data) {
		d.Severities[1].Worsen, d.Severities[1].Infect = 1, 1
		d.Infection.ClearUntreated = 0
	})
	lvl := wm.shipLevel.level
	crew := wm.ShipColonists()
	medic, a, b := crew[0], crew[1], crew[2]
	giveMedkits(t, func(k *ecs.Entity) { bagOf(medic).AddItem(k) }, 2)
	woundPerson(t, a, "cut", "serious")
	workerai.Treat(medic, a)
	toDayTurn(a)
	workerai.TickWounds(lvl, a)
	if w := components.WoundsOf(a).List[0]; w.Infected || w.Severity != "serious" || w.Care != wounds.TreatMedkit {
		t.Fatalf("a treated wound turned: %+v", w)
	}
	if !lives.HasMood(components.LifeOf(a), workerai.MoodTreated) {
		t.Error("no treated mood")
	}

	woundPerson(t, b, "burn", "serious")
	components.WoundsOf(b).List[0].Infected = true
	workerai.Treat(medic, b)
	h := hpOf(b).Health
	for i := 0; i < wounds.Get().TurnsPerDay && components.WoundsOf(b).List[0].Infected; i++ {
		workerai.TickWounds(lvl, b)
	}
	if components.WoundsOf(b).List[0].Infected || hpOf(b).Health != h {
		t.Fatalf("a treated infection: %+v, health %d to %d", components.WoundsOf(b).List[0], h, hpOf(b).Health)
	}
	if !newsHas("The infection in " + colonistName(b) + "'s burn has cleared") {
		t.Error("no news of the cure")
	}
}

// An untreated infection takes health each day and can kill: the death is
// named in the news, the Legends and on the grave, and a friend grieves.
func TestWoundInfectionKills(t *testing.T) {
	c, wm := livesExpedition(t, 5)
	woundData(t, func(d *wounds.Data) { d.Infection.ClearUntreated = 0 })
	crew := wm.ShipColonists()
	e, friend := crew[0], crew[1]
	id := components.EnsureStableID(e)
	lives.Meet(components.LifeOf(friend), id, colonistName(e)).Opinion = 80
	lives.Meet(components.LifeOf(e), components.EnsureStableID(friend), colonistName(friend)).Opinion = 80
	woundPerson(t, e, "cut", "serious")
	toDayTurn(e).Infected = true
	hpOf(e).Health = wounds.Get().Infection.Damage
	events := len(c.History.Events)
	shipTicks(wm, 40)
	if !e.HasComponent(rlcomponents.Dead) {
		t.Fatalf("alive at %d health", hpOf(e).Health)
	}
	name := colonistName(e)
	if !newsHas(name + " has died of an infected cut") {
		t.Error("no news of the death")
	}
	var died *history.Event
	for i := events; i < len(c.History.Events); i++ {
		if ev := &c.History.Events[i]; ev.Type == "person_died" && ev.Vars["colonist"] == name {
			died = ev
		}
	}
	if died == nil || died.Vars["cause"] != ", of an infected cut" {
		t.Fatalf("Legends: %+v", died)
	}
	var grave *components.GraveComponent
	for _, s := range wm.shipLevel.level.StaticEntities {
		if g := components.GraveOf(s); g != nil && g.Person.Name == name {
			grave = g
		}
	}
	if grave == nil || grave.Cause != ", of an infected cut" {
		t.Fatalf("grave: %+v", grave)
	}
	if !lives.HasMood(components.LifeOf(friend), lives.MoodGrief+":"+id) {
		t.Error("the friend does not grieve")
	}
}

// A bad case that heals can leave a lasting mark: a limp that slows their
// walk, in their Past, the Legends and on their page.
func TestWoundLeavesAMark(t *testing.T) {
	c, wm := livesExpedition(t, 5)
	woundData(t, func(d *wounds.Data) {
		d.Marks.Chance["serious"] = 1
		d.Marks.Care[wounds.CareNone] = 1
		d.Marks.ByKind["break"] = map[string]int{"limp": 1}
	})
	e := wm.ShipColonists()[0]
	woundPerson(t, e, "break", "serious")
	w := &components.WoundsOf(e).List[0]
	w.Severity, w.Heal = "minor", wounds.Get().Severities[0].Days-1e-9 // healing out of a serious case
	events := len(c.History.Events)
	workerai.TickWounds(wm.shipLevel.level, e)
	l := components.LifeOf(e)
	if len(components.WoundsOf(e).List) != 0 || !lives.HasTrait(l, "limp") {
		t.Fatalf("healed %v, traits %v", components.WoundsOf(e).List, l.Traits)
	}
	if lives.WalkMult(l) != 0.85 {
		t.Fatalf("a limp walks at %v", lives.WalkMult(l))
	}
	lost := 0
	for i := 0; i < 100; i++ {
		if workerai.WalkSlowed(e) {
			lost++
		}
	}
	if lost < 14 || lost > 16 {
		t.Errorf("a limp lost %d steps in 100, want 15", lost)
	}
	name := colonistName(e)
	if !newsHas(name + "'s break from a test has healed, and left its mark: limp") {
		t.Error("no news of the mark")
	}
	if n := len(l.Past); n == 0 || !strings.Contains(l.Past[n-1], "left its mark: limp") {
		t.Errorf("past %q", l.Past)
	}
	found := false
	for _, ev := range c.History.Events[events:] {
		found = found || ev.Type == "marked_by_wound" && ev.Vars["colonist"] == name && ev.Vars["mark"] == "limp"
	}
	if !found {
		t.Error("no marked_by_wound in the Legends")
	}
	// The old wound is shown apart from the wounds held (the owner's
	// signifier, a draft): its own section and a crew tag.
	if lines := oldWoundLines(e); len(lines) != 1 || !strings.HasPrefix(lines[0], "Limp: ") {
		t.Errorf("old wounds %q", lines)
	}
	if page := woundLines(e); len(page) != 2 || page[0] != "— Old wounds —" {
		t.Errorf("page %q", page)
	}
	if tag := woundTag(e); tag != " [old wound]" {
		t.Errorf("crew tag %q", tag)
	}
}

// Each mark does what it says: a weak arm slows work, weak lungs tire
// sooner, a scar does nothing; none is rolled at birth or inherited.
func TestWoundMarkEffects(t *testing.T) {
	_, wm := livesExpedition(t, 5)
	e := wm.ShipColonists()[0]
	wk := e.GetComponent(components.Worker).(*components.WorkerComponent)
	nc := e.GetComponent(components.Needs).(*components.NeedsComponent)
	work, maxEx := wk.WorkMult, nc.MaxExhaustion
	if work == 0 {
		work = 1
	}
	if !lives.Mark(e, "weak_arm") || !lives.Mark(e, "weak_lungs") || !lives.Mark(e, "scar") {
		t.Fatal("not marked")
	}
	if wk.WorkMult < work*0.9-1e-9 || wk.WorkMult > work*0.9+1e-9 {
		t.Errorf("weak arm: work %v, want %v", wk.WorkMult, work*0.9)
	}
	if nc.MaxExhaustion >= maxEx {
		t.Errorf("weak lungs: most exhaustion %d, was %d", nc.MaxExhaustion, maxEx)
	}
	for _, id := range wounds.Get().MarkIDs() {
		tr := lives.Get().Trait(id)
		if tr == nil || tr.Group != lives.GroupWound {
			t.Errorf("mark %s: %+v", id, tr)
		}
	}
}

// Friends and kin worry when someone goes down and again when a wound
// turns infected; strangers do not. The hurt mood holds the infection.
func TestWoundWorry(t *testing.T) {
	_, wm := livesExpedition(t, 5)
	woundData(t, func(d *wounds.Data) { d.Severities[2].Infect = 1 })
	crew := wm.ShipColonists()
	e, friend, kin, stranger := crew[0], crew[1], crew[2], crew[3]
	id := components.EnsureStableID(e)
	lives.Meet(components.LifeOf(friend), id, colonistName(e)).Opinion = 80
	lives.AddKin(components.LifeOf(kin), id, colonistName(e), lives.RelSibling)
	for _, x := range []*ecs.Entity{friend, kin, stranger} {
		lives.Forget(components.LifeOf(x), "") // nothing
	}
	if t2 := lives.TieOf(components.LifeOf(stranger), id); t2 != nil {
		t2.Opinion = 0
	}
	lvl := wm.shipLevel.level
	woundPerson(t, e, "cut", "grave")
	workerai.TickWounds(lvl, e)
	if !lives.HasMood(components.LifeOf(friend), workerai.MoodFriendHurt+":"+id) {
		t.Error("the friend does not worry")
	}
	if !lives.HasMood(components.LifeOf(kin), workerai.MoodKinHurt+":"+id) {
		t.Error("the kin do not worry")
	}
	if lives.HasMood(components.LifeOf(stranger), workerai.MoodFriendHurt+":"+id) {
		t.Error("a stranger worries")
	}
	if components.WoundsOf(e).Worry != 1 {
		t.Fatalf("worry %d after going down", components.WoundsOf(e).Worry)
	}
	toDayTurn(e)
	workerai.TickWounds(lvl, e)
	wc := components.WoundsOf(e)
	if !wc.List[0].Infected || wc.Worry != 2 {
		t.Fatalf("infected %v, worry %d", wc.List[0].Infected, wc.Worry)
	}
	l := components.LifeOf(e)
	hurt := 0
	for _, m := range l.Moods {
		if m.ID == workerai.MoodHurt {
			hurt = m.Value
		}
	}
	if want := wounds.MoodValue(wc); hurt != want || want >= wounds.Get().Severities[2].Mood {
		t.Errorf("hurt mood %d, want %d (with the infection)", hurt, want)
	}
}

// A pod pauses an infection: no health taken, no cure, no clearing while
// they sleep.
func TestWoundInfectionPausedInPod(t *testing.T) {
	c, wm := livesExpedition(t, 21)
	woundData(t, func(d *wounds.Data) { d.Infection.ClearUntreated = 0 })
	e := wm.ShipColonists()[0]
	woundPerson(t, e, "cut", "serious")
	w := toDayTurn(e)
	w.Infected = true
	hpOf(e).Health = 10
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
	if wc == nil || len(wc.List) != 1 || !wc.List[0].Infected || wc.List[0].Age != wounds.Get().TurnsPerDay-1 {
		t.Fatalf("woke with %+v", wc)
	}
	if h := hpOf(back).Health; h != 10 {
		t.Errorf("health %d asleep, want 10", h)
	}
}

// A save keeps an infected wound, its peak and care, the worry, and a mark
// with its effect.
func TestWoundStage2SaveRoundTrip(t *testing.T) {
	_, wm := livesExpedition(t, 5)
	ms := wm.shipLevel
	e := wm.ShipColonists()[0]
	woundPerson(t, e, "burn", "serious")
	wc := components.WoundsOf(e)
	w := &wc.List[0]
	w.Infected, w.WasInfected, w.Cure, w.Peak = true, true, 0.25, "grave"
	wounds.Treat(w, wounds.TreatSelf)
	wc.Worry = 2
	wc.Worried = []components.WorryNote{{ID: "a friend", Step: 1}}
	if !lives.Mark(e, "weak_arm") {
		t.Fatal("not marked")
	}
	name := colonistName(e)
	type snap struct {
		wounds components.WoundsComponent
		traits []string
		work   float64
	}
	take := func(lvl *world.Level) snap {
		for _, x := range lvl.Entities {
			if colonistName(x) == name && components.LifeOf(x) != nil {
				s := snap{traits: components.LifeOf(x).Traits,
					work: x.GetComponent(components.Worker).(*components.WorkerComponent).WorkMult}
				if wc := components.WoundsOf(x); wc != nil {
					s.wounds = *wc
				}
				return s
			}
		}
		t.Fatal("not on the level")
		return snap{}
	}
	before := take(ms.level)
	raw, err := json.Marshal(world.SaveLevel(ms.level))
	if err != nil {
		t.Fatal(err)
	}
	var data world.SaveData
	if err := json.Unmarshal(raw, &data); err != nil {
		t.Fatal(err)
	}
	after := take(world.LoadSaveData(data))
	if !reflect.DeepEqual(before, after) {
		t.Errorf("save lost something:\nbefore %+v\nafter  %+v", before, after)
	}
}

// stripStage2 removes, in place, every stage 2 field from a save's JSON
// tree: a wound's infected, cure, was_infected, peak and care (an object
// with kind and severity), a body's worry (an object with a wound list).
// It returns how many it removed.
func stripStage2(v any) int {
	n := 0
	switch x := v.(type) {
	case map[string]any:
		if _, k := x["kind"]; k {
			if _, s := x["severity"]; s {
				for _, f := range []string{"infected", "cure", "was_infected", "peak", "care"} {
					if _, ok := x[f]; ok {
						delete(x, f)
						n++
					}
				}
			}
		}
		if _, l := x["list"]; l {
			if _, ok := x["worry"]; ok {
				delete(x, "worry")
				n++
			}
		}
		for _, c := range x {
			n += stripStage2(c)
		}
	case []any:
		for _, c := range x {
			n += stripStage2(c)
		}
	}
	return n
}

// A save in the version 21 shape (stage 1's: no infection, worst severity,
// best care or worry) loads on version 21, and its wound then behaves as an
// uninfected, untreated one: it turns on a sure roll, its mark's odds are
// an untreated wound's of its present severity.
func TestWoundsLoadVersion21Shape(t *testing.T) {
	if campaign.CampaignVersion != 21 {
		t.Fatalf("save version %d, the owner kept 21", campaign.CampaignVersion)
	}
	_, wm := livesExpedition(t, 5)
	ms := wm.shipLevel
	e := wm.ShipColonists()[0]
	name := colonistName(e)
	woundPerson(t, e, "cut", "serious")
	wc := components.WoundsOf(e)
	// Every stage 2 field set, so the strip has something to take away.
	w := &wc.List[0]
	w.Infected, w.WasInfected, w.Cure, w.Peak, w.Care = true, true, 0.5, "grave", wounds.TreatMedkit
	wc.Worry = 2
	raw, err := json.Marshal(world.SaveLevel(ms.level))
	if err != nil {
		t.Fatal(err)
	}
	var tree any
	if err := json.Unmarshal(raw, &tree); err != nil {
		t.Fatal(err)
	}
	if n := stripStage2(tree); n != 6 {
		t.Fatalf("stripped %d stage 2 fields, want 6 (five on the wound, the worry)", n)
	}
	old, err := json.Marshal(tree)
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range []string{`"infected"`, `"was_infected"`, `"peak"`, `"care"`, `"worry"`, `"cure"`} {
		if strings.Contains(string(old), f) {
			t.Fatalf("the version 21 shape still holds %s", f)
		}
	}
	var data world.SaveData
	if err := json.Unmarshal(old, &data); err != nil {
		t.Fatal(err)
	}
	var back *ecs.Entity
	for _, x := range world.LoadSaveData(data).Entities {
		if colonistName(x) == name && components.LifeOf(x) != nil {
			back = x
		}
	}
	if back == nil {
		t.Fatal("not loaded")
	}
	lw := components.WoundsOf(back)
	if lw == nil || len(lw.List) != 1 {
		t.Fatalf("wounds %+v", lw)
	}
	got := lw.List[0]
	if got.Kind != "cut" || got.Severity != "serious" || got.Infected || got.WasInfected || got.Cure != 0 ||
		got.Peak != "" || got.Care != "" || got.Treated() || lw.Worry != 0 || wounds.Infected(lw) {
		t.Fatalf("loaded %+v, worry %d", got, lw.Worry)
	}
	untreated := components.Wound{Kind: "cut", Severity: "serious", Peak: "serious"}
	if wounds.MarkChance(got) != wounds.MarkChance(untreated) {
		t.Fatalf("mark odds %v, an untreated serious wound's %v", wounds.MarkChance(got), wounds.MarkChance(untreated))
	}
	// An untreated day on sure rolls: it worsens and turns, and from then on
	// carries its worst severity.
	d := wounds.Get()
	lw.List[0].Age = d.TurnsPerDay - 1
	res := wounds.Step(lw, wounds.StepOpts{Roll: func() float64 { return 0 }})
	if len(res.Worsened) != 1 || len(res.Infected) != 1 || res.Damage != 0 {
		t.Fatalf("untreated day: %+v", res)
	}
	if nw := lw.List[0]; nw.Severity != "grave" || !nw.Infected || nw.Peak != "grave" {
		t.Fatalf("after the day: %+v", nw)
	}
}

// A friend away when someone goes down worries when they share a level
// again, if a wound is still held; not once it has healed. Each feels it
// once a step.
func TestWoundWorryOnMeetingAgain(t *testing.T) {
	_, wm := livesExpedition(t, 5)
	lvl := wm.shipLevel.level
	crew := wm.ShipColonists()
	e, away, here := crew[0], crew[1], crew[2]
	id := components.EnsureStableID(e)
	for _, f := range []*ecs.Entity{away, here} {
		lives.Meet(components.LifeOf(f), id, colonistName(e)).Opinion = 80
	}
	mood := workerai.MoodFriendHurt + ":" + id
	lvl.RemoveEntity(away) // elsewhere: another level
	woundPerson(t, e, "cut", "grave")
	workerai.TickWounds(lvl, e)
	if !lives.HasMood(components.LifeOf(here), mood) || lives.HasMood(components.LifeOf(away), mood) {
		t.Fatal("only the friend here should worry")
	}
	// The friend here feels it once a step: dropped, it does not come back
	// while the step holds.
	lives.DropMood(components.LifeOf(here), mood, lives.Now())
	for i := 0; i < 20; i++ {
		workerai.TickWounds(lvl, e)
	}
	if lives.HasMood(components.LifeOf(here), mood) {
		t.Fatal("worried twice for one step")
	}
	// Back on the level while still wounded: worried within ten turns.
	lvl.AddEntity(away)
	for i := 0; i < 10; i++ {
		workerai.TickWounds(lvl, e)
	}
	if !lives.HasMood(components.LifeOf(away), mood) {
		t.Fatal("the friend back aboard does not worry")
	}

	// Healed before they meet again: no worry.
	_, wm2 := livesExpedition(t, 6)
	lvl2 := wm2.shipLevel.level
	crew2 := wm2.ShipColonists()
	e2, away2 := crew2[0], crew2[1]
	id2 := components.EnsureStableID(e2)
	lives.Meet(components.LifeOf(away2), id2, colonistName(e2)).Opinion = 80
	lvl2.RemoveEntity(away2)
	woundPerson(t, e2, "cut", "grave")
	workerai.TickWounds(lvl2, e2)
	wc := components.WoundsOf(e2)
	wc.List = nil // healed
	workerai.TickWounds(lvl2, e2)
	if wc.Worry != 0 || wc.Worried != nil {
		t.Fatalf("healed: worry %d, worried %v", wc.Worry, wc.Worried)
	}
	lvl2.AddEntity(away2)
	for i := 0; i < 20; i++ {
		workerai.TickWounds(lvl2, e2)
	}
	if lives.HasMood(components.LifeOf(away2), workerai.MoodFriendHurt+":"+id2) {
		t.Fatal("worried for someone already healed")
	}
}
