package lore

import (
	"math/rand"
	"strings"
	"testing"
)

// A ship's name is two words of the "ship" type, the same for the same
// seed, and leaves the global source alone.
func TestRandomShipName(t *testing.T) {
	old := NamesPath
	NamesPath = "../../data/names.json"
	t.Cleanup(func() { NamesPath = old; rand.Seed(1) })
	rand.Seed(5)
	want := rand.Int63()
	rand.Seed(5)
	a := RandomShipName(rand.New(rand.NewSource(11)))
	b := RandomShipName(rand.New(rand.NewSource(11)))
	if a != b || len(strings.Fields(a)) != 2 || a == "Unknown" {
		t.Errorf("ship names %q, %q", a, b)
	}
	if rand.Int63() != want {
		t.Error("naming a ship drew from the global source")
	}
}
