package game

import (
	"github.com/mechanical-lich/landing_party/internal/campaign"
	"sort"

	"github.com/mechanical-lich/landing_party/internal/storage"
)

// Tech gate keys read by the Global Inventory dashboard panel: Current Site →
// All Sites → By Site.
const (
	techGlobalInvCurrent  = "global_inv_current"
	techGlobalInvAll      = "global_inv_all"
	techGlobalInvDetailed = "global_inv_detailed"
)

// globalInventoryData summarizes campaign-wide storage for the Global Inventory
// panel. It is pure data — the panel renders the results inline. Ship hold and
// the currently-loaded location are computed live; every other site reads its
// cached StorageSummary (refreshed on Freeze).
type globalInventoryData struct {
	wm *WorldManager
}

func newGlobalInventoryData(wm *WorldManager) *globalInventoryData {
	return &globalInventoryData{wm: wm}
}

// aggregateAllSummaries totals ship hold + every loaded site (live) + every frozen
// location's cached summary.
func (g *globalInventoryData) aggregateAllSummaries() map[string]int {
	out := make(map[string]int)
	if g.wm.Campaign == nil {
		return out
	}
	for bp, qty := range g.siteSummary("ship") {
		out[bp] += qty
	}
	for id := range g.wm.Campaign.Locations {
		if g.lostHold(id) {
			continue
		}
		for bp, qty := range g.siteSummary(id) {
			out[bp] += qty
		}
	}
	return out
}

// lostHold reports id the wreck of a ship of the player's with nobody of
// theirs aboard: what is in her is out of reach.
func (g *globalInventoryData) lostHold(id string) bool {
	loc := g.wm.Campaign.Locations[id]
	s := g.wm.Campaign.DeckShip(loc)
	return s != nil && s.Lost && !isStaffed(g.wm.loaded[id])
}

type giSiteEntry struct {
	key   string // "ship" or location ID
	label string
}

// collectSites returns Ship Hold first (with a ship), then every established location
// (anything with a SaveFile). The currently-loaded site is included even before
// its first Freeze — its level is in memory, so live counts are available.
func (g *globalInventoryData) collectSites() []giSiteEntry {
	out := []giSiteEntry{{key: "ship", label: "Ship Hold"}}
	if g.wm.Campaign == nil {
		return out
	}
	if g.wm.noShipLeft() {
		out = nil // no hold to list
	}
	if g.wm.manyShips() {
		// Each ship's hold its own row (stage 2); the first row is all of them.
		out[0].label = "Ships' Holds" // DRAFT
		for _, sh := range g.wm.ships {
			out = append(out, giSiteEntry{key: shipStop(sh.rec.ID), label: sh.name() + " Hold"}) // DRAFT
		}
	}
	var ids []string
	for id, loc := range g.wm.Campaign.Locations {
		if loc.SaveFile == "" && !g.wm.IsLoaded(id) || g.lostHold(id) {
			continue
		}
		ids = append(ids, id)
	}
	sort.Slice(ids, func(i, j int) bool {
		return g.wm.Campaign.Locations[ids[i]].Name < g.wm.Campaign.Locations[ids[j]].Name
	})
	for _, id := range ids {
		loc := g.wm.Campaign.Locations[id]
		label := loc.Name
		if g.wm.Campaign.ShipAt(campaign.OwnerPlayer, id) {
			if loc.Kind == campaign.AdriftKind || loc.Kind == campaign.GateKind { // adrift there
				label += "  (ship here, adrift)"
			} else {
				label += "  (in orbit)"
			}
		}
		out = append(out, giSiteEntry{key: id, label: label})
	}
	return out
}

// siteSummary returns the storage totals for one site key.
func (g *globalInventoryData) siteSummary(key string) map[string]int {
	if g.wm.Campaign == nil {
		return nil
	}
	if id, ok := shipOfStop(key); ok {
		// One ship's hold, with more than one ship (stage 2).
		sh := g.wm.shipByID(id)
		if sh == nil {
			return nil // gone
		}
		return storage.Summarize(storage.ShipProvider{Level: sh.level()}, []string{sh.name()})
	}
	if key == "ship" {
		// Every ship's hold together: the Ship Hold row (with more than one
		// ship, the totals' row; each ship has its own below it).
		out := map[string]int{}
		for _, sh := range g.wm.ships {
			for bp, qty := range storage.Summarize(storage.ShipProvider{Level: sh.level()}, []string{sh.name()}) {
				out[bp] += qty
			}
		}
		return out
	}
	loc := g.wm.Campaign.Locations[key]
	if loc == nil {
		return nil
	}
	if ms := g.wm.loaded[key]; ms != nil && ms.level != nil {
		return storage.Summarize(
			storage.LevelProvider{Level: ms.level},
			[]string{ms.colonyName()},
		)
	}
	return loc.StorageSummary
}
