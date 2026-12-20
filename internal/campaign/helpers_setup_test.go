package campaign

import (
	"testing"

	"github.com/mechanical-lich/landing_party/internal/derelict"
	"github.com/mechanical-lich/landing_party/internal/expedition"
	"github.com/mechanical-lich/landing_party/internal/history"
	"github.com/mechanical-lich/landing_party/internal/lore"
)

// Setup every kind of campaign test uses: the repo's data, a generated
// campaign, and looking for an event.

// The derelict looks and the adrift rules (internal/derelict) are loaded
// once per process: pointed at the repo's file before any test runs, so
// no test's rolls depend on which test loaded them first.
func init() {
	derelict.Path = "../../data/derelicts.json"
	expedition.Path = "../../data/expeditions.json"
}

// useRepoData points the data-driven loaders at the real templates/config in
// the repo's data/ directory (tests run from the package dir).
func useRepoData(t *testing.T) {
	t.Helper()
	LocationTemplatePath = "../../data/location_templates.json"
	QuestTemplatePath = "../../data/quest_templates.json"
	GenerationConfigPath = "../../data/generation.json"
	lore.NamesPath = "../../data/names.json"
	history.DataDir = "../../data/history"
	history.MapsDir = "../../data/maps"
	FactionsPath = "../../data/factions.json"
}

func genCampaign(t *testing.T, seed int64) *Campaign {
	t.Helper()
	c, err := GenerateCampaign("Test", seed)
	if err != nil {
		t.Fatalf("GenerateCampaign: %v", err)
	}
	return c
}

func hasEvent(c *Campaign, typ, place string) bool {
	for _, ev := range c.History.Events {
		if ev.Type == typ && ev.Vars["place"] == place {
			return true
		}
	}
	return false
}

func hasEventType(c *Campaign, typ string) bool {
	for _, ev := range c.History.Events {
		if ev.Type == typ {
			return true
		}
	}
	return false
}
