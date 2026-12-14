package game

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/mechanical-lich/landing_party/internal/campaign"
)

// A campaign of any other version than campaign.CampaignVersion is refused
// by LoadCampaign with a plain message, older or newer: no migration.
func TestLoadCampaignOtherVersionRefused(t *testing.T) {
	t.Chdir(t.TempDir())
	for _, tc := range []struct {
		version int
		word    string
	}{
		{campaign.CampaignVersion - 1, "older version"},
		{campaign.CampaignVersion + 1, "newer version"},
		{21, "newer version"},
	} {
		c := map[string]any{
			"version":             tc.version,
			"name":                "OtherRun",
			"seed":                7,
			"current_location_id": "planet",
			"locations":           map[string]any{"planet": map[string]any{"id": "planet", "name": "Planet"}},
		}
		root := campaignRoot("OtherRun")
		if err := os.MkdirAll(root, 0755); err != nil {
			t.Fatal(err)
		}
		if err := writeGz(filepath.Join(root, "campaign.json.gz"), c); err != nil {
			t.Fatal(err)
		}
		_, err := LoadCampaign("OtherRun")
		if err == nil || !strings.Contains(err.Error(), tc.word) {
			t.Errorf("a version %d save: %v", tc.version, err)
		}
	}
}
