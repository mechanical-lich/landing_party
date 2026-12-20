package game

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/mechanical-lich/landing_party/internal/campaign"
	"github.com/mechanical-lich/landing_party/internal/config"
	"github.com/mechanical-lich/landing_party/internal/derelict"
	"github.com/mechanical-lich/landing_party/internal/expedition"
	"github.com/mechanical-lich/landing_party/internal/factory"
	"github.com/mechanical-lich/landing_party/internal/generation"
	"github.com/mechanical-lich/landing_party/internal/history"
	"github.com/mechanical-lich/landing_party/internal/lives"
	"github.com/mechanical-lich/landing_party/internal/lore"
	"github.com/mechanical-lich/landing_party/internal/paperdoll"
	"github.com/mechanical-lich/landing_party/internal/prisoners"
	"github.com/mechanical-lich/landing_party/internal/ship"
	"github.com/mechanical-lich/landing_party/internal/sitescript"
	"github.com/mechanical-lich/landing_party/internal/takeapart"
	"github.com/mechanical-lich/landing_party/internal/tasklook"
	"github.com/mechanical-lich/landing_party/internal/tutorial"
	"github.com/mechanical-lich/landing_party/internal/world"
	"github.com/mechanical-lich/landing_party/internal/wounds"
)

// TestMain: every game test runs from the repo root, on absolute data
// paths and the real content tables. A new data-path variable goes on its list.

func TestMain(m *testing.M) {
	// MainState construction reads config and data relative to the repo root.
	if err := os.Chdir("../.."); err != nil {
		panic("chdir to repo root: " + err.Error())
	}
	// Many tests t.Chdir into a temp dir. A data path left relative would
	// then name a file that is not there, and whatever read it during that
	// test would cache the defaults for the tests after it: generation.json
	// is cached and looked at again only once a second of wall time, so the
	// next test's galaxy depended on the test before it and on the clock.
	// Absolute paths keep every test reading the repo's data.
	for _, p := range []*string{
		&campaign.GenerationConfigPath, &campaign.FactionsPath,
		&campaign.LocationTemplatePath, &campaign.QuestTemplatePath,
		&generation.LoreBudgetPath, &sitescript.LootPath, &lives.Path, &lore.NamesPath,
		&paperdoll.ManifestPath, &tutorial.DefinitionPath, &expedition.Path,
		&ship.HullsPath, &wounds.Path, &tasklook.Path, &derelict.Path, &takeapart.Path,
		&prisoners.Path,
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
	if err := loadContentTables(); err != nil {
		panic("load content tables: " + err.Error())
	}
	// Tests written when six started awake get them woken (colonist lives,
	// after play); the zero-awake tests clear it (noWakeOnSeed).
	testWakeOnSeed = true
	// Tests written before the damaged opening start with a sound ship
	// (expedition plan, stage 0); the opening's own tests turn it on
	// (openingOn).
	soundOpening = true
	// And the colony ship with a standard crew when the rows are left on
	// Random (expedition plan, stage 1); the setup's own tests clear it.
	randomIsColony = true
	if len(expedition.Get().Vessels) == 0 {
		panic("expedition data did not load")
	}
	// The lives data loads lazily from data/; prime it before tests chdir to
	// their temp dirs.
	if lives.Get().Sleepers == 0 {
		panic("lives data did not load")
	}
	if paperdoll.Get() == nil { // people's looks (and the young builds)
		panic("the colonist layer manifest did not load")
	}
	// Both load lazily once and are cached, so prime them before tests chdir to
	// their temp save dirs.
	config.Global()
	lore.RandomSettlementName()
	campaign.LoadFactionData() // the player's doctrine, read by every MainState
	if _, err := history.DefaultLibrary(); err != nil {
		panic("load history library: " + err.Error())
	}
	os.Exit(m.Run())
}
