package game

import (
	"strings"
	"testing"

	"github.com/mechanical-lich/landing_party/internal/campaign"
	mlge_text "github.com/mechanical-lich/mlge/text"
)

// New Expedition's rival box names each choice as every other screen does:
// the colony's rival view is "Human Expedition", not the colony's own name.
func TestRivalChoiceNames(t *testing.T) {
	seen := false
	for _, k := range campaign.RivalChoices() {
		name := rivalChoiceName(k)
		if k == campaign.RivalColonyDoctrine {
			seen = true
			if want := campaign.LoadFactionData().Doctrine(k).Name; name != want || name == "Humans" {
				t.Errorf("rival colony box reads %q, want %q", name, want)
			}
		}
		if name == "" || name == k && campaign.LoadFactionData().Doctrine(campaign.BaseDoctrine(k)) != nil {
			t.Errorf("choice %q named %q", k, name)
		}
	}
	if !seen {
		t.Errorf("no rival colony among the choices %v", campaign.RivalChoices())
	}
}

// Every rival box's choice fits between its arrows ("Human Expedition"
// printed over them): each line it is drawn in is no wider than the room.
func TestRivalNamesFitBetweenArrows(t *testing.T) {
	names := []string{"Random", "Human Expedition"}
	for _, k := range campaign.RivalChoices() {
		names = append(names, rivalChoiceName(k))
	}
	for _, name := range names {
		size, lines := rivalNameFit(name)
		if strings.Join(lines, " ") != name {
			t.Errorf("%q drawn as %q", name, lines)
		}
		if len(lines) > 2 {
			t.Errorf("%q takes %d lines", name, len(lines))
		}
		for _, l := range lines {
			if w, _ := mlge_text.Measure(l, size); int(w) > rivalNameRoom {
				t.Errorf("%q: line %q is %.0f wide at %v, room %d", name, l, w, size, rivalNameRoom)
			}
		}
	}
}
