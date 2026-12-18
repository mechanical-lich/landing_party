package game

import (
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/mechanical-lich/landing_party/internal/campaign"
	"github.com/mechanical-lich/landing_party/internal/construction"
	"github.com/mechanical-lich/landing_party/internal/crafting"
	"github.com/mechanical-lich/landing_party/internal/research"
)

// Every game test runs on the real content tables, without asking for
// them (review note: they were empty unless a test loaded them, so what a
// test saw depended on which tests ran before it).
func TestContentTablesLoadedForEveryTest(t *testing.T) {
	if construction.GetBuildable("hull_wall").Name == "" {
		t.Error("build.json not loaded")
	}
	if _, ok := research.GetTech("combat_armor"); !ok {
		t.Error("research.json not loaded")
	}
	if _, ok := crafting.GetRecipe("marine_head"); !ok {
		t.Error("crafting_recipes.json not loaded")
	}
}

// A new campaign forgets the last one's presences: its IDs (fp1, ...)
// start again, and fp1's techs and settlement were the old campaign's
// (review note: presenceTechs and presenceSettlement were never cleared).
func TestNewCampaignForgetsPresenceTechs(t *testing.T) {
	isolateSettlements(t)
	t.Chdir(t.TempDir())
	notePresenceTechs("fp1", []string{"hive_guard_graft"})
	presenceSettlement["fp1"] = "hive:old"
	NewWorldManager(&campaign.Campaign{Version: campaign.CampaignVersion, Name: "Next",
		Locations: map[string]*campaign.Location{}})
	if len(techsOf("fp1")) != 0 || presenceSettlement["fp1"] != "" {
		t.Errorf("the last campaign's fp1 still knows %v (settlement %q)", techsOf("fp1"), presenceSettlement["fp1"])
	}
}

// Go files and tests are named for their subject, not for the plan stage,
// part or fix that added them: ships_transfer.go and ships_transfer_test.go,
// not ships_stage4.go and ships_stage4_test.go; TestPartsRule, not
// TestStage4PartsRule. A stage number means nothing once the plan is done,
// and a later stage's work on the same subject ends up in another file. A
// test file may not end in a bare number either (farm2_test.go); a source
// file may (blob47.go is the 47-tile autotiling scheme).
var (
	planFileName = regexp.MustCompile(`(^|_)(stage|phase|part|step)[0-9]|^[a-z][0-9]+_|^fix_`)
	numberedTest = regexp.MustCompile(`[0-9]_test\.go$`)
	planTestName = regexp.MustCompile(`^func (Test\w*(Stage|Phase|Step)[0-9]\w*)`)
)

func TestFilesNamedBySubject(t *testing.T) {
	// TestMain has put us at the repo root.
	for _, root := range []string{"internal", "cmd"} {
		err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() || !strings.HasSuffix(path, ".go") {
				return err
			}
			if planFileName.MatchString(d.Name()) || numberedTest.MatchString(d.Name()) {
				t.Errorf("%s: name the file for its subject, not a stage, plan part or fix", path)
			}
			if !strings.HasSuffix(path, "_test.go") {
				return nil
			}
			src, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			for _, line := range strings.Split(string(src), "\n") {
				if m := planTestName.FindStringSubmatch(line); m != nil {
					t.Errorf("%s: %s: name the test for its subject, not a stage", path, m[1])
				}
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
}
