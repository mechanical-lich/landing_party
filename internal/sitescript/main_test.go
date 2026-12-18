package sitescript_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/mechanical-lich/landing_party/internal/derelict"
	"github.com/mechanical-lich/landing_party/internal/factory"
	"github.com/mechanical-lich/landing_party/internal/generation"
	"github.com/mechanical-lich/landing_party/internal/lore"
	"github.com/mechanical-lich/landing_party/internal/sitescript"
	"github.com/mechanical-lich/landing_party/internal/world"
)

// TestMain: the scripts read data/ relative to the repo root, so the tests
// run from there, on absolute data paths (a test that t.Chdirs still reads
// the repo's data), with the tiles and blueprints loaded. A new data-path
// variable a script reads goes on the list.
func TestMain(m *testing.M) {
	if err := os.Chdir("../.."); err != nil {
		panic("chdir to repo root: " + err.Error())
	}
	for _, p := range []*string{
		&sitescript.LootPath, &generation.LoreBudgetPath, &lore.NamesPath, &derelict.Path,
	} {
		abs, err := filepath.Abs(*p)
		if err != nil {
			panic("absolute data path: " + err.Error())
		}
		*p = abs
	}
	if err := world.LoadTileDefinitionsDir("data/tiledefinitions"); err != nil {
		panic("load tile definitions: " + err.Error())
	}
	if err := factory.FactoryLoadDir("data/blueprints"); err != nil {
		panic("load blueprints: " + err.Error())
	}
	os.Exit(m.Run())
}
