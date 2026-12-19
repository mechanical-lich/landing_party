package generation

import (
	"testing"

	"github.com/mechanical-lich/landing_party/internal/world"
)

// A level of open space alone (a ship's deck before its hull is stamped)
// has no ground: the landing reserve is skipped without a word. A docking
// deck is ground.
func TestLandingReserveOpenSpace(t *testing.T) {
	for _, tc := range []struct {
		deck   int
		ground bool
	}{{0, false}, {10, true}} {
		level := world.NewLevel(32, 24, 3)
		if err := (VoidPrimer{}).Prime(level, map[string]any{"deck_w": tc.deck, "deck_h": tc.deck}, 1); err != nil {
			t.Fatal(err)
		}
		if got := hasGround(level); got != tc.ground {
			t.Errorf("deck %d: ground %v, want %v", tc.deck, got, tc.ground)
		}
	}
}
