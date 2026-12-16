package game

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"

	"github.com/mechanical-lich/landing_party/internal/campaign"
	"github.com/mechanical-lich/landing_party/internal/components"
	"github.com/mechanical-lich/landing_party/internal/expedition"
	"github.com/mechanical-lich/landing_party/internal/lives"
	"github.com/mechanical-lich/landing_party/internal/research"
	"github.com/mechanical-lich/landing_party/internal/workerai"
	"github.com/mechanical-lich/ml-rogue-lib/pkg/rlcomponents"
	"github.com/mechanical-lich/mlge/ecs"
)

// The expedition's setup (expedition_setup_plan.md, stage 1): the vessel,
// mission and crew size rows.

// rollRows: a new human run in this test rolls the rows left on Random from
// the seed, as the game does (the package's TestMain makes Random the
// colony ship with a standard crew for the older tests).
func rollRows(t *testing.T) {
	t.Helper()
	prev := randomIsColony
	randomIsColony = false
	t.Cleanup(func() { randomIsColony = prev })
}

// newSetupRun is a new human run with the picks, nobody awake.
func newSetupRun(t *testing.T, seed int64, p expedition.Picks) (*campaign.Campaign, *WorldManager) {
	t.Helper()
	rollRows(t)
	noWakeOnSeed(t)
	isolateSettlements(t)
	c, wm, err := newExpeditionOpts("Setup", seed, false, campaign.GenOptions{Expedition: p})
	if err != nil {
		t.Fatal(err)
	}
	return c, wm
}

// shipSleepers is the people asleep in the ship's pods.
func shipSleepers(wm *WorldManager) []components.Person {
	var out []components.Person
	for _, p := range soleShip(wm).pods() {
		if s := components.StasisPodOf(p).Sleeper; s != nil {
			out = append(out, *s)
		}
	}
	return out
}

// Every vessel at every crew size: the pods full are the size, everyone is
// of this expedition with the mission's past and the vessel named in it,
// the hold is the vessel's and its techs are known.
func TestSetupVesselsAndSizes(t *testing.T) {
	d := expedition.Get()
	for _, v := range d.Vessels {
		for _, size := range expedition.Sizes {
			c, wm := newSetupRun(t, 9, expedition.Picks{Vessel: v.ID, Mission: "deliver", Crew: size})
			if c.Setup == nil || c.Setup.Vessel != v.ID || c.Setup.Crew != size || c.Setup.Sleepers != v.Crew[size] {
				t.Fatalf("%s %s: setup %+v", v.ID, size, c.Setup)
			}
			people := shipSleepers(wm)
			if len(people) != v.Crew[size] {
				t.Fatalf("%s %s: %d asleep, want %d", v.ID, size, len(people), v.Crew[size])
			}
			m := d.Mission("deliver")
			for _, p := range people {
				if p.Life.Origin != lives.OriginExpedition {
					t.Fatalf("%s %s: %s is %s", v.ID, size, p.Name, p.Life.Origin)
				}
				ok := false
				for _, tpl := range m.Past {
					head, _, _ := strings.Cut(tpl, "{vessel}")
					if strings.HasPrefix(p.Life.Past[0], head) && strings.Contains(p.Life.Past[0], v.Short) {
						ok = true
					}
				}
				if !ok {
					t.Fatalf("%s: past %q not the mission's", p.Name, p.Life.Past[0])
				}
			}
			if got := holdCount(wm, "fuel"); got != v.Hold.Fuel {
				t.Errorf("%s: fuel %d, want %d", v.ID, got, v.Hold.Fuel)
			}
			if got := holdCount(wm, "ration_pack"); got != v.Hold.Rations {
				t.Errorf("%s: rations %d, want %d", v.ID, got, v.Hold.Rations)
			}
			for bp, n := range v.Hold.Stock {
				for _, items := range v.Stowed {
					n += items[bp] // the stowage counts with the hold (stage 2)
				}
				if got := holdCount(wm, bp); got != n {
					t.Errorf("%s: %s %d, want %d", v.ID, bp, got, n)
				}
			}
			for _, k := range v.Knowledge {
				if _, ok := research.GetTech(k); !ok || !c.HasTech(k) {
					t.Errorf("%s: tech %s not known (or not a tech)", v.ID, k)
				}
			}
		}
	}
}

// The same seed with the same choices gives the same run; the galaxy for a
// seed does not change with the choices.
func TestSetupSeeded(t *testing.T) {
	p := expedition.Picks{Vessel: "science", Crew: "small"}
	a, wa := newSetupRun(t, 33, p)
	b, wb := newSetupRun(t, 33, p)
	if *a.Setup != *b.Setup {
		t.Fatalf("setups differ: %+v vs %+v", a.Setup, b.Setup)
	}
	pa, pb := shipSleepers(wa), shipSleepers(wb)
	ja, _ := json.Marshal(pa)
	jb, _ := json.Marshal(pb)
	if string(ja) != string(jb) {
		t.Fatal("the same seed and picks woke different people")
	}
	galaxy := func(c *campaign.Campaign) string {
		var ids []string
		for id, l := range c.Locations {
			if id == campaign.TutorialLocationID || id == campaign.MissionLocationID {
				continue // the mission's own world comes with the mission (stage 3)
			}
			ids = append(ids, id+":"+l.Name)
		}
		slices.Sort(ids)
		return c.StartID + "|" + strings.Join(ids, ",")
	}
	c, _ := newSetupRun(t, 33, expedition.Picks{Vessel: "transport", Mission: "gates", Crew: "large"})
	r, _ := newSetupRun(t, 33, expedition.Picks{})
	if galaxy(a) != galaxy(c) || galaxy(a) != galaxy(r) {
		t.Fatal("the galaxy for seed 33 changed with the choices")
	}
	if r.Setup.Picked != (expedition.Picks{}) {
		t.Fatalf("Random not recorded as picked Random: %+v", r.Setup.Picked)
	}
}

// The vessel's lean shows over its crews: a science vessel's sleepers run
// higher in Int than a military ship's, a military ship's in Str and Con,
// and a military crew carries more of the guard's liked traits.
func TestSetupLeanShows(t *testing.T) {
	type tally struct{ str, int_, con, guard, n int }
	count := func(vessel string) tally {
		var tl tally
		guard := lives.Get().Job("guard").Traits
		for _, seed := range []int64{1, 2, 3} {
			_, wm := newSetupRun(t, seed, expedition.Picks{Vessel: vessel, Mission: "find", Crew: "large"})
			for _, p := range shipSleepers(wm) {
				tl.n++
				tl.str += p.StatBonus["Str"]
				tl.int_ += p.StatBonus["Int"]
				tl.con += p.StatBonus["Con"]
				for _, id := range p.Life.Traits {
					if slices.Contains(guard, id) {
						tl.guard++
					}
				}
			}
		}
		return tl
	}
	sci, mil := count("science"), count("military")
	if sci.int_*mil.n <= mil.int_*sci.n {
		t.Errorf("Int: science %d/%d, military %d/%d", sci.int_, sci.n, mil.int_, mil.n)
	}
	if mil.str*sci.n <= sci.str*mil.n || mil.con*sci.n <= sci.con*mil.n {
		t.Errorf("Str/Con: military %d,%d/%d, science %d,%d/%d", mil.str, mil.con, mil.n, sci.str, sci.con, sci.n)
	}
	if mil.guard*sci.n <= sci.guard*mil.n {
		t.Errorf("guard traits: military %d/%d, science %d/%d", mil.guard, mil.n, sci.guard, sci.n)
	}
	// And the stat points reach the woken person.
	_, wm := newSetupRun(t, 4, expedition.Picks{Vessel: "science", Crew: "small"})
	pod := firstSleeperPod(t, wm)
	p := *components.StasisPodOf(pod).Sleeper
	e, err := wm.WakeSleeper(pod)
	if err != nil {
		t.Fatal(err)
	}
	sc := e.GetComponent(rlcomponents.Stats).(*rlcomponents.StatsComponent)
	if got := sc.Int; got < 10+p.StatBonus["Int"] {
		t.Errorf("woken Int %d, bonus %d", got, p.StatBonus["Int"])
	}
}

// The guided first landing is the colony ship with a standard crew,
// whatever was picked (decision 10); other races and observer runs have no
// setup.
func TestSetupTutorialAndOthers(t *testing.T) {
	rollRows(t)
	noWakeOnSeed(t)
	isolateSettlements(t)
	loadTutorialData(t)
	d := expedition.Get()
	c, wm, err := newExpeditionOpts("Tut", 5, true, campaign.GenOptions{Expedition: expedition.Picks{Vessel: "military", Crew: "small"}})
	if err != nil {
		t.Fatal(err)
	}
	if c.Setup == nil || c.Setup.Vessel != d.Tutorial.Vessel || c.Setup.Crew != d.Tutorial.Crew || c.Setup.Mission != d.Tutorial.Mission {
		t.Fatalf("tutorial setup %+v", c.Setup)
	}
	if n := len(shipSleepers(wm)); n != d.Vessel("colony").Crew["standard"] {
		t.Fatalf("tutorial crew %d", n)
	}
	t.Cleanup(func() { observerRunActive = false }) // the observer run below sets it (as observerRunWorld does)
	for _, o := range []campaign.GenOptions{{Doctrine: "greyish"}, {Observer: true}} {
		o.Expedition = expedition.Picks{Vessel: "military"}
		c, _, err := newExpeditionOpts("Other", 5, false, o)
		if err != nil {
			t.Fatal(err)
		}
		if c.Setup != nil {
			t.Fatalf("%+v: setup %+v", o, c.Setup)
		}
	}
}

// The setup is saved with the campaign.
func TestSetupSaved(t *testing.T) {
	c, _ := newSetupRun(t, 12, expedition.Picks{Vessel: "exploration", Mission: "distress"})
	raw, err := json.Marshal(c)
	if err != nil {
		t.Fatal(err)
	}
	var back campaign.Campaign
	if err := json.Unmarshal(raw, &back); err != nil {
		t.Fatal(err)
	}
	if back.Setup == nil || *back.Setup != *c.Setup {
		t.Fatalf("saved %+v, loaded %+v", c.Setup, back.Setup)
	}
}

// The premise names the vessel and the mission and never a number.
func TestSetupPremise(t *testing.T) {
	c, _ := newSetupRun(t, 2, expedition.Picks{Vessel: "transport", Mission: "deliver"})
	p := setupPremise(c)
	if !strings.Contains(p, "transport") || !strings.Contains(p, expedition.Get().Mission("deliver").Premise) || strings.ContainsAny(p, "0123456789") {
		t.Fatalf("premise %q", p)
	}
}

// The title rows: hidden for another race, Random by default, locked to
// the tutorial's choices while the guided first landing is on.
func TestSetupTitleRows(t *testing.T) {
	ts := NewTitleState()
	ts.tutorialToggle.On = false
	if !ts.setupShown() || ts.setupPicks() != (expedition.Picks{}) {
		t.Fatalf("rows shown %v, picks %+v", ts.setupShown(), ts.setupPicks())
	}
	for _, r := range ts.setupRows {
		if n, _ := ts.setupValue(r); n != "Random" {
			t.Fatalf("%s starts on %q", r.key, n)
		}
	}
	ts.stepSetup(ts.setupRows[0], 1)
	ts.stepSetup(ts.setupRows[2], -1)
	p := ts.setupPicks()
	if p.Vessel != expedition.Get().Vessels[0].ID || p.Crew != expedition.SizeLarge {
		t.Fatalf("stepped picks %+v", p)
	}
	if n, _ := ts.setupValue(ts.setupRows[2]); !strings.Contains(n, "(") {
		t.Fatalf("crew row %q shows no number with a vessel chosen", n)
	}
	ts.tutorialToggle.On = true
	if ts.setupPicks() != expedition.Get().Tutorial {
		t.Fatalf("locked picks %+v", ts.setupPicks())
	}
	ts.tutorialToggle.On = false
	if len(ts.races) > 1 {
		ts.race = 1
		if ts.setupShown() {
			t.Fatal("rows shown for another race")
		}
	}
}

// From the damaged opening to a repaired drive on every vessel at every
// crew size: the floors for the dead hold, someone in a lit pod can be
// woken, the hold carries the first trip at regular speed, and a Labourer
// fits the part.
func TestSetupOpeningEveryVessel(t *testing.T) {
	if testing.Short() {
		t.Skip("long: fifteen repairs")
	}
	useRealCosts(t)
	openingOn(t)
	loadTutorialData(t)
	cfg := campaign.OpeningConfiguration()
	for _, v := range expedition.Get().Vessels {
		for i, size := range expedition.Sizes {
			c, wm := newSetupRun(t, int64(40+i), expedition.Picks{Vessel: v.ID, Crew: size})
			alive, wakeable := 0, 0
			var lit *ecs.Entity
			for _, p := range soleShip(wm).pods() {
				if sp := components.StasisPodOf(p); sp.Sleeper != nil {
					alive++
					if !sp.Unpowered {
						wakeable++
						if lit == nil {
							lit = p
						}
					}
				}
			}
			dead := len(runShip(c).Opening.Dead)
			if alive+dead != v.Crew[size] || alive < cfg.MinSurvivors || wakeable < cfg.MinWakeable || dead > cfg.DeadMax {
				t.Fatalf("%s %s: alive %d wakeable %d dead %d", v.ID, size, alive, wakeable, dead)
			}
			if pl := c.Plan(runShip(c), c.StartID, campaign.ModeRegular); pl.Fuel > v.Hold.Fuel {
				t.Fatalf("%s: the first trip costs %d fuel of %d", v.ID, pl.Fuel, v.Hold.Fuel)
			}
			ship, err := wm.EnterShip()
			if err != nil {
				t.Fatal(err)
			}
			e, err := wm.WakeSleeper(lit)
			if err != nil {
				t.Fatalf("%s %s: wake: %v", v.ID, size, err)
			}
			workerai.SetJob(e, "labourer")
			ship.addRepairTask(soleShip(wm).drive())
			if !soleShip(wm).putPartAboard() {
				t.Fatal("the part did not go aboard")
			}
			tick := tickClock(t)
			for n := 0; n < 20000 && runShip(c).DriveDown(); n++ {
				tick()
				wm.TickBackground(nil)
			}
			if runShip(c).DriveDown() {
				t.Fatalf("%s %s: the drive was not repaired", v.ID, size)
			}
		}
	}
}
