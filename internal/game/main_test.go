package game

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"testing"
	"time"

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
	"github.com/mechanical-lich/landing_party/internal/sickness"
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
		&ship.HullsPath, &wounds.Path, &sickness.Path, &tasklook.Path, &derelict.Path, &takeapart.Path,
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
	// No test may leave a save in the repo: a campaign saved under a shared
	// name is resumed by the next test of that name (a ship comes back from
	// its file), so a test's result would hang on what ran before it. A test
	// that saves does so in a folder of its own (ownSaves, or t.Chdir into
	// t.TempDir()). The soaks are left out: they are runs, not tests.
	repoSaves, err := filepath.Abs(campaignDir)
	if err != nil {
		panic("absolute saves path: " + err.Error())
	}
	began := time.Now()
	code := m.Run()
	if code == 0 && os.Getenv("LP_SOAK") == "" && os.Getenv("LP_SOAK_ROWS") == "" && os.Getenv("LP_SOAK_ONLY") == "" {
		if left := savesWrittenSince(repoSaves, began); len(left) > 0 {
			fmt.Fprintf(os.Stderr, "FAIL: tests wrote %d file(s) under %s; a test that saves a campaign must call ownSaves(t) or t.Chdir(t.TempDir()) first. The first few:\n", len(left), repoSaves)
			for i, f := range left {
				if i == 8 {
					break
				}
				fmt.Fprintln(os.Stderr, "  "+f)
			}
			code = 1
		}
	}
	os.Exit(code)
}

// savesWrittenSince lists the files under root written at or after since.
func savesWrittenSince(root string, since time.Time) []string {
	var out []string
	_ = filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return nil
		}
		if info, err := d.Info(); err == nil && !info.ModTime().Before(since) {
			out = append(out, path)
		}
		return nil
	})
	return out
}

// ownSaves points the game's campaign saves at a folder of the test's own
// for the rest of the test, so nothing it saves or freezes is seen by
// another test or left in the repo. Call it before the campaign is made;
// a second call in the same test keeps the first folder.
func ownSaves(t testing.TB) {
	t.Helper()
	if ownSavesOf[t.Name()] {
		return
	}
	ownSavesOf[t.Name()] = true
	was := campaignDir
	campaignDir = t.TempDir()
	name := t.Name()
	t.Cleanup(func() {
		campaignDir = was
		delete(ownSavesOf, name)
	})
}

// ownSavesOf is the tests that have a save folder of their own now.
var ownSavesOf = map[string]bool{}
