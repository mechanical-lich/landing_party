package workerai

import (
	"testing"

	"github.com/mechanical-lich/landing_party/internal/components"
	"github.com/mechanical-lich/landing_party/internal/lives"
	"github.com/mechanical-lich/landing_party/internal/sickness"
	"github.com/mechanical-lich/landing_party/internal/world"
	"github.com/mechanical-lich/ml-rogue-lib/pkg/rlcomponents"
	"github.com/mechanical-lich/mlge/ecs"
)

// rawPile is a material stack of bp.
func rawPile(bp string) *ecs.Entity {
	e := &ecs.Entity{Blueprint: bp}
	e.AddComponent(&components.MaterialComponent{Quantity: 5})
	return e
}

func rawPiles(bps ...string) []*ecs.Entity {
	var out []*ecs.Entity
	for _, bp := range bps {
		out = append(out, rawPile(bp))
	}
	return out
}

// oldTake is the order raw food was taken in before Gut rot counted: the first
// with no eat mood, else the first.
func oldTake(bps []string) string {
	for _, bp := range bps {
		if _, mood := lives.Get().Farm.EatMoods[bp]; !mood {
			return bp
		}
	}
	return bps[0]
}

// Someone who can fall sick takes safe raw food before what can sicken them,
// from a store, a bag and the nearest store; otherwise, and for anyone who
// catches nothing, the order is what it was.
func TestSafeRawFoodFirst(t *testing.T) {
	d, err := sickness.Load("../../data/sickness.json")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(sickness.Set(d))
	person := &ecs.Entity{Blueprint: "colonist"}
	person.AddComponent(&components.LifeComponent{})
	rival := &ecs.Entity{Blueprint: "colonist"} // no life: a rival's, an observer run's
	for _, e := range []*ecs.Entity{person, rival} {
		e.AddComponent(&components.SettlementComponent{Name: "home"})
	}
	take := func(e *ecs.Entity, bps []string) string {
		it, _ := takeRaw(&components.StorageComponent{Items: rawPiles(bps...)}, e)
		return it.Blueprint
	}
	for _, tc := range []struct {
		store []string
		want  string
	}{
		{[]string{"bean", "fruit"}, "fruit"},
		{[]string{"algae", "lichen", "grain", "fruit"}, "grain"},
		{[]string{"algae", "bean", "lichen"}, "bean"}, // none safe: as before, algae last
		{[]string{"fruit", "gourd"}, "fruit"},
		{[]string{"algae"}, "algae"},
	} {
		if got := take(person, tc.store); got != tc.want {
			t.Errorf("a person takes %s of %v, want %s", got, tc.store, tc.want)
		}
		if got, want := take(rival, tc.store), oldTake(tc.store); got != want {
			t.Errorf("one who catches nothing takes %s of %v, want %s as before", got, tc.store, want)
		}
	}
	bag := rawPiles("bean", "fruit")
	if firstRaw(person, bag) != 1 || firstRaw(rival, bag) != 0 || firstRaw(person, bag[:1]) != 0 || firstRaw(person, nil) != -1 {
		t.Error("from a bag")
	}

	lvl := world.NewLevel(16, 16, 1)
	store := func(x int, bps ...string) *ecs.Entity {
		e := &ecs.Entity{}
		e.AddComponent(&rlcomponents.PositionComponent{X: x, Y: 1})
		e.AddComponent(&components.StorageComponent{OwnedBy: "home", Items: rawPiles(bps...)})
		lvl.Entities = append(lvl.Entities, e)
		return e
	}
	near, far := store(2, "algae"), store(9, "bean", "tuber")
	if closestStorageWithRaw(lvl, person, "home", 1, 1, 0) != far || closestStorageWithRaw(lvl, rival, "home", 1, 1, 0) != near {
		t.Error("which store they go to")
	}
	lvl.Entities = lvl.Entities[:1]
	if closestStorageWithRaw(lvl, person, "home", 1, 1, 0) != near {
		t.Error("with nothing safe anywhere, not the nearest")
	}
}
