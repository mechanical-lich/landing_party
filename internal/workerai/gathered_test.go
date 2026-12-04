package workerai

import (
	"testing"

	"github.com/mechanical-lich/landing_party/internal/components"
	"github.com/mechanical-lich/landing_party/internal/factory"
	"github.com/mechanical-lich/mlge/ecs"
)

// Building over a stump clears it (materials stage 1); a stump off the
// structure's tiles stays.
func TestBuildClearsStumps(t *testing.T) {
	lvl := physicalLevel(t, 10, 10)
	on, err := factory.Create("pointed_tree_stump", 4, 4, 0)
	if err != nil {
		t.Fatal(err)
	}
	off, _ := factory.Create("round_tree_stump", 7, 4, 0)
	lvl.AddEntity(on)
	lvl.AddEntity(off)
	bed, err := factory.Create("bed", 4, 4, 0)
	if err != nil {
		t.Fatal(err)
	}
	clearGathered(lvl, bed, 4, 4, 0)
	var here []*ecs.Entity
	lvl.GetEntitiesAt(4, 4, 0, &here)
	for _, e := range here {
		if components.GatheredOf(e) != nil {
			t.Error("the stump under the bed stayed")
		}
	}
	here = here[:0]
	lvl.GetEntitiesAt(7, 4, 0, &here)
	if len(here) != 1 {
		t.Error("a stump off the bed's tiles was cleared")
	}
}
