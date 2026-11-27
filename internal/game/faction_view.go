package game

import (
	"fmt"
	"strings"

	"github.com/mechanical-lich/landing_party/internal/campaign"
	"github.com/mechanical-lich/landing_party/internal/gui"
	"github.com/mechanical-lich/landing_party/internal/history"
)

// What the viewer is shown of the factions (docs/developer/factions.md,
// "What the player sees" and "Observer mode"). In a normal campaign it is
// what the player has seen (the records' Known flags). In an observer run
// the viewer is omniscient: every presence, every fleet and every faction
// event from day zero, with populations. It is
// a rule of the view alone: the Known flags are never written for it, so a
// normal campaign is untouched and an observer run's records read the same.

// shownPresences are the presences on loc the viewer is shown.
func shownPresences(loc *campaign.Location) []*campaign.FactionPresence {
	if !observerRun() {
		return loc.KnownPresences()
	}
	out := make([]*campaign.FactionPresence, 0, len(loc.Factions))
	for i := range loc.Factions {
		out = append(out, &loc.Factions[i])
	}
	return out
}

// shownFleets are the fleets the viewer is shown, in fleet order.
func shownFleets(c *campaign.Campaign) []*campaign.Fleet {
	if !observerRun() {
		return c.KnownFleets()
	}
	out := make([]*campaign.Fleet, 0, len(c.Fleets))
	for i := range c.Fleets {
		out = append(out, &c.Fleets[i])
	}
	return out
}

// fleetShown reports whether f is shown.
func fleetShown(f *campaign.Fleet) bool { return f.Known || observerRun() }

// eventShown reports whether a history event is in Legends: known, or in an
// observer run any faction event.
func eventShown(h *history.History, ev *history.Event) bool {
	if h.Known[ev.ID] {
		return true
	}
	return observerRun() && len(ev.Type) > 8 && ev.Type[:8] == "faction_"
}

func init() { gui.FactionLabel = hudFactionLabel }

// hudFactionLabel is the HUD's "Faction:" line for a selected entity: the
// faction's word (factionWord), "yours" for a race run's own bodies.
func hudFactionLabel(faction string) string {
	if faction == campaign.PlayerFaction {
		return "yours" // DRAFT: a race run's own bodies
	}
	return factionWord(faction)
}

// factionWord is a faction key as the inspector and the Encyclopedia name
// it: the humans by their race's name (the player's own doctrine, "colony"),
// a rival of that race by its view's ("human expedition"); any other key as
// it is.
func factionWord(faction string) string {
	dk := doctrineOfFaction(faction)
	if campaign.BaseDoctrine(dk) != campaign.DefaultPlayerDoctrine {
		return faction
	}
	if d := campaign.LoadFactionData().Doctrine(dk); d != nil {
		if dk == campaign.DefaultPlayerDoctrine {
			return strings.ToLower(d.Name) // DRAFT: "humans"
		}
		if d.Singular != "" {
			return d.Singular
		}
	}
	return faction
}

// presenceCount is " 12" (the population) in an observer run, "" otherwise.
func presenceCount(n int) string {
	if !observerRun() {
		return ""
	}
	return fmt.Sprintf(" %d", n)
}
