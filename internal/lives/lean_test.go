package lives

import (
	"math/rand"
	"reflect"
	"strings"
	"testing"
)

// No lean, past or fills: RollWith draws exactly as Roll.
func TestRollWithNoLeanIsRoll(t *testing.T) {
	for s := int64(1); s <= 20; s++ {
		a := Roll(rand.New(rand.NewSource(s)), "")
		b := RollWith(rand.New(rand.NewSource(s)), RollOptions{})
		if !reflect.DeepEqual(a, b) {
			t.Fatalf("seed %d: %+v vs %+v", s, a, b)
		}
	}
}

// A lean shows over a crew without making everyone the same: stat points
// go to the weighted stats, a favoured job's liked traits are more common,
// and the mission's past and the vessel's name fill the first line.
func TestRollWithLean(t *testing.T) {
	lean := &Lean{StatPoints: 2, Stats: map[string]int{"Int": 3}, Jobs: map[string]int{"guard": 4}}
	past := []string{"Signed on to the {vessel}."}
	fills := map[string][]string{"vessel": {"test ship"}}
	rng := rand.New(rand.NewSource(3))
	plain := rand.New(rand.NewSource(3))
	ints, guardTraits, plainGuardTraits, kinds := 0, 0, 0, map[string]bool{}
	const n = 300
	guardLikes := Get().Job("guard").Traits
	for i := 0; i < n; i++ {
		p := RollWith(rng, RollOptions{Origin: OriginExpedition, Lean: lean, Past: past, Fills: fills})
		ints += p.StatBonus["Int"]
		for _, id := range p.Life.Traits {
			kinds[id] = true
			if hasString(guardLikes, id) {
				guardTraits++
			}
		}
		if p.Life.Origin != OriginExpedition || len(p.Life.Past) == 0 || !strings.Contains(p.Life.Past[0], "test ship") {
			t.Fatalf("person %d: origin %s past %v", i, p.Life.Origin, p.Life.Past)
		}
		q := Roll(plain, OriginExpedition)
		for _, id := range q.Life.Traits {
			if hasString(guardLikes, id) {
				plainGuardTraits++
			}
		}
	}
	// Int weighs 3 of 4 (the guard's Str 4 more): 3/7 of 600 points.
	if ints < n*2*3/7*8/10 || ints > n*2*3/7*12/10 {
		t.Errorf("Int points %d of %d", ints, n*2)
	}
	if guardTraits <= plainGuardTraits*3/2 {
		t.Errorf("guard traits %d leaning, %d without", guardTraits, plainGuardTraits)
	}
	if len(kinds) < 10 {
		t.Errorf("only %d traits ever rolled: the lean made everyone alike", len(kinds))
	}
}

// Lean.Plus adds two leanings.
func TestLeanPlus(t *testing.T) {
	a := Lean{StatPoints: 1, Stats: map[string]int{"Str": 2}, Jobs: map[string]int{"guard": 1}}
	b := Lean{StatPoints: 2, Stats: map[string]int{"Str": 1, "Int": 1}, Traits: map[string]int{"warm": 1}}
	c := a.Plus(b)
	if c.StatPoints != 3 || c.Stats["Str"] != 3 || c.Stats["Int"] != 1 || c.Jobs["guard"] != 1 || c.Traits["warm"] != 1 {
		t.Fatalf("%+v", c)
	}
	if a.Stats["Str"] != 2 {
		t.Fatal("Plus changed its receiver")
	}
}
