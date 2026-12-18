package components

import (
	"fmt"
	"math/rand/v2"
	"sync"

	"github.com/mechanical-lich/mlge/ecs"
)

// StableIDComponent gives an entity an identity that outlives its pointer, so a
// saved order can point at it across a save and load. The ID is a string because
// saved components pass through generic JSON, where a large number loses digits.
type StableIDComponent struct {
	ID string
}

func (s *StableIDComponent) GetType() ecs.ComponentType { return StableID }

// NewStableID returns a component holding a fresh random ID. Random rather than
// counted, so no counter has to be saved and levels saved apart can't collide.
func NewStableID() *StableIDComponent {
	stableIDMu.Lock()
	defer stableIDMu.Unlock()
	var v uint64
	if stableIDSrc != nil {
		v = stableIDSrc.Uint64()
	} else {
		v = rand.Uint64()
	}
	return &StableIDComponent{ID: fmt.Sprintf("%016x", v)}
}

var (
	stableIDMu  sync.Mutex
	stableIDSrc *rand.Rand // nil: the global source, different every run
)

// SeedStableIDs makes the IDs NewStableID gives out a fixed sequence from
// seed. The VM test guest seeds it (internal/game/vmhook.go): IDs order
// who a pairing is told of first and key a grief mood, so a script only
// replays the same way when they repeat. The game leaves them random.
func SeedStableIDs(seed uint64) {
	stableIDMu.Lock()
	defer stableIDMu.Unlock()
	stableIDSrc = rand.New(rand.NewPCG(seed, seed^0x9e3779b97f4a7c15))
}

// EnsureStableID returns e's ID, assigning one if it has none (an entity built
// by hand).
func EnsureStableID(e *ecs.Entity) string {
	if e.HasComponent(StableID) {
		if sc := e.GetComponent(StableID).(*StableIDComponent); sc.ID != "" {
			return sc.ID
		}
	}
	sc := NewStableID()
	e.AddComponent(sc)
	return sc.ID
}
