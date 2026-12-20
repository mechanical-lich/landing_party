package scenario

import (
	"regexp"
	"testing"
)

// What the Star Map's info panel shows of a visited world's scenario is
// written for the player: no plan stage ("phase D") and no word about how
// the game builds it ("setup script"). Notes for developers go in the
// file's "_comment".
func TestScenarioDescriptionsAreForThePlayer(t *testing.T) {
	saved := append([]Scenario(nil), enabled...)
	t.Cleanup(func() { enabled = saved })
	if err := Load("../../data/scenarios"); err != nil {
		t.Fatal(err)
	}
	dev := regexp.MustCompile(`(?i)\(phase [a-z0-9]+\)|\bphase [A-Z]\b|setup script|stage [0-9]`)
	found := false
	for _, s := range AllEnabled() {
		if s.ID == "boarding" {
			found = true
		}
		if m := dev.FindString(s.Description); m != "" {
			t.Errorf("%s's description says %q: %q", s.ID, m, s.Description)
		}
	}
	if !found {
		t.Error("the boarding scenario is not loaded")
	}
}
