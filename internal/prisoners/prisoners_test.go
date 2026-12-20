package prisoners

import "testing"

func load(t *testing.T) *Data {
	t.Helper()
	d, err := Load("../../data/prisoners.json")
	if err != nil {
		t.Fatal(err)
	}
	return d
}

// The repository's data loads and checks.
func TestPrisonersDataLoads(t *testing.T) {
	d := load(t)
	if !d.Holds("colonist") || d.Holds("greyish_crew") {
		t.Errorf("bodies held: %v", d.Bodies)
	}
	if d.Cell.Cot == "" || len(d.Cell.Needs) == 0 {
		t.Errorf("cell: %+v", d.Cell)
	}
}

// The greys and the hive never surrender (decision 12); a rival colony's
// crew can.
func TestGreysAndHiveNeverSurrender(t *testing.T) {
	d := load(t)
	for _, k := range []string{"greyish", "hive"} {
		if d.Surrenders(k) {
			t.Errorf("%s surrender", k)
		}
	}
	if !d.Surrenders("colony") {
		t.Error("a rival colony's crew never surrenders")
	}
}

// The chance rises the worse the crew is outnumbered and the more of them
// are hurt or down (decision 27), falls the more they fight back, and stays
// within its bounds.
func TestSurrenderChanceFollowsTheOddsAndTheHurt(t *testing.T) {
	d := load(t)
	base := Odds{Ours: 4, Theirs: 3, Crew: 3, Hurt: 0, FightBack: 1}
	c0 := d.SurrenderChance(base)
	worse := base
	worse.Ours = 8
	if c := d.SurrenderChance(worse); c <= c0 {
		t.Errorf("outnumbered worse: %.2f, not above %.2f", c, c0)
	}
	hurt := base
	hurt.Hurt = 2
	if c := d.SurrenderChance(hurt); c <= c0 {
		t.Errorf("more of them hurt: %.2f, not above %.2f", c, c0)
	}
	stubborn := base
	stubborn.FightBack = 2
	if c := d.SurrenderChance(stubborn); c >= c0 {
		t.Errorf("a crew that fights back harder: %.2f, not below %.2f", c, c0)
	}
	for _, o := range []Odds{{Ours: 100, Theirs: 1, Crew: 1, Hurt: 1, FightBack: 1}, {Ours: 1, Theirs: 1, Crew: 1, FightBack: 50}} {
		if c := d.SurrenderChance(o); c < d.Surrender.Min || c > d.Surrender.Max {
			t.Errorf("chance %.2f out of [%.2f, %.2f] for %+v", c, d.Surrender.Min, d.Surrender.Max, o)
		}
	}
	if c := d.SurrenderChance(Odds{Ours: 3}); c != 0 {
		t.Errorf("no crew able to fight: chance %.2f", c)
	}
}

// The two weights for later (the owner's wishes) work from data alone: a
// trait's fight back divides the chance; a trait's add lets a colonist kill
// the downed. Empty today, they change nothing.
func TestLaterWeightsComeFromData(t *testing.T) {
	d := load(t)
	if d.FightBackOf([]string{"anything"}) != 1 || d.KillDownedChance([]string{"anything"}) != 0 {
		t.Fatal("the shipped data already weighs a trait")
	}
	d.FightBack = map[string]float64{"stubborn": 2}
	d.KillDowned.Traits = map[string]float64{"ruthless": 0.4}
	if d.FightBackOf([]string{"stubborn", "kind"}) != 2 {
		t.Error("a trait's fight back is not read")
	}
	if d.KillDownedChance([]string{"ruthless"}) != 0.4 {
		t.Error("a trait's kill_downed add is not read")
	}
}
