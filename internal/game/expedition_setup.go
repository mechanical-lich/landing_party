package game

import (
	"fmt"
	"maps"
	"slices"

	"github.com/mechanical-lich/landing_party/internal/campaign"
	"github.com/mechanical-lich/landing_party/internal/components"
	"github.com/mechanical-lich/landing_party/internal/expedition"
	"github.com/mechanical-lich/landing_party/internal/factory"
	"github.com/mechanical-lich/landing_party/internal/lives"
	"github.com/mechanical-lich/landing_party/internal/ship"
	"github.com/mechanical-lich/landing_party/internal/world"
)

// The expedition's setup (expedition_setup_plan.md, stages 1 and 2): a
// human run's vessel, mission and crew size, chosen on New Expedition's
// rows (Random rolled from the seed), shape the hull, the hold, what the
// crew already knows and who sleeps in the pods. Data:
// data/expeditions.json (internal/expedition).

// randomIsColony makes a Random vessel the colony ship and a Random crew
// standard: the game package's TestMain and the vmtest guest set it, so the
// tests and scripts written before the rows keep the ship they were written
// for; `debug expedition random` turns it off. A Random mission still rolls.
var randomIsColony bool

// resolveSetup is a new human run's choices: the guided first landing's
// fixed ones (decision 10), or the rows' picks with each Random rolled from
// the seed.
func resolveSetup(seed int64, p expedition.Picks, tutorial bool) *expedition.Chosen {
	d := expedition.Get()
	if len(d.Vessels) == 0 {
		return nil
	}
	if tutorial {
		p = d.Tutorial
	} else if randomIsColony {
		if p.Vessel == expedition.Random {
			p.Vessel = d.Tutorial.Vessel
		}
		if p.Crew == expedition.Random {
			p.Crew = expedition.SizeStandard
		}
	}
	ch := d.Resolve(seed, p)
	return &ch
}

// setupVessel is the run's vessel: the chosen one, else the colony ship (a
// campaign built by hand, or one whose vessel left the data); nil without
// the data.
func setupVessel(c *campaign.Campaign) *expedition.Vessel {
	d := expedition.Get()
	if c != nil && c.Setup != nil {
		if v := d.Vessel(c.Setup.Vessel); v != nil {
			return v
		}
	}
	return d.Vessel(d.Tutorial.Vessel)
}

// hullOf is the run's starting hull (expedition plan, stage 2): its
// vessel's, the colony's for a run with no vessel (another race's colony
// grid, a campaign built by hand).
func hullOf(c *campaign.Campaign) *ship.Hull {
	if v := setupVessel(c); v != nil {
		return ship.HullFor(v.Hull)
	}
	return ship.Colony()
}

// hull is the ship's starting hull.
func (wm *WorldManager) hull() *ship.Hull { return hullOf(wm.Campaign) }

// setupMission is the run's mission (nil when none was chosen).
func setupMission(c *campaign.Campaign) *expedition.Mission {
	if c == nil || c.Setup == nil {
		return nil
	}
	return expedition.Get().Mission(c.Setup.Mission)
}

// setupRoll is how the run's starting sleepers are rolled: the vessel's
// and the mission's lean together, the mission's past, the vessel named in
// it, everyone of this expedition (decision 8). ok is false with no setup
// (a campaign built by hand rolls as before the rows).
func setupRoll(c *campaign.Campaign) (o lives.RollOptions, n int, ok bool) {
	if c == nil || c.Setup == nil {
		return o, 0, false
	}
	v := setupVessel(c)
	if v == nil {
		return o, 0, false
	}
	lean := v.Lean
	if m := setupMission(c); m != nil {
		lean = lean.Plus(m.Lean)
		o.Past = m.Past
	}
	o.Lean = &lean
	o.Fills = map[string][]string{"vessel": {v.Short}}
	o.Origin = lives.OriginExpedition
	return o, c.Setup.Sleepers, true
}

// setupHold is the run's starting hold: the vessel's fuel, rations and
// materials (ok false with no setup: the defaults).
func setupHold(c *campaign.Campaign) (fuel, rations int, stock map[string]int, ok bool) {
	if c == nil || c.Setup == nil {
		return 0, 0, nil, false
	}
	v := setupVessel(c)
	if v == nil {
		return 0, 0, nil, false
	}
	return v.Hold.Fuel, v.Hold.Rations, maps.Clone(v.Hold.Stock), true
}

// applySetupKnowledge gives the run the vessel's techs already researched.
func applySetupKnowledge(c *campaign.Campaign) {
	if c == nil || c.Setup == nil {
		return
	}
	if v := setupVessel(c); v != nil {
		for _, k := range v.Knowledge {
			c.UnlockTech(k)
		}
	}
}

// setupPremise is the premise for the first-run message, the vessel named
// (expedition plan: the FTL estimates were wrong and the ship arrived far
// later than it expected; never how late as a number, decision 9). "" with
// no setup.
func setupPremise(c *campaign.Campaign) string {
	if c == nil || c.Setup == nil {
		return ""
	}
	v := setupVessel(c)
	if v == nil {
		return ""
	}
	sent := ""
	if m := setupMission(c); m != nil && m.Premise != "" {
		sent = " was " + m.Premise + "." // DRAFT
	} else {
		sent = " set out across the crossing." // DRAFT
	}
	return fmt.Sprintf("The %s %s%s The FTL estimates were wrong: it has arrived far later than anyone planned, and the mission is old news. ", v.Short, c.Name, sent) // DRAFT
}

// seedStowed fills the vessel's stowage (expedition plan, stage 2): for
// each of its hull's fixtures named in the vessel's stowed (a military
// ship's racks, a transport's stacks), each thing stowed is shared out
// across them in level order, a stackable split evenly (the remainder to
// the first), anything else one at a time round the fixtures.
func seedStowed(c *campaign.Campaign, lvl *world.Level) {
	v := setupVessel(c)
	if v == nil || len(v.Stowed) == 0 {
		return
	}
	for _, fixture := range slices.Sorted(maps.Keys(v.Stowed)) {
		var stores []*components.StorageComponent
		for _, e := range lvl.Entities {
			if e != nil && e.Blueprint == fixture && e.HasComponent(components.Storage) {
				stores = append(stores, e.GetComponent(components.Storage).(*components.StorageComponent))
			}
		}
		if len(stores) == 0 {
			continue
		}
		for _, bp := range slices.Sorted(maps.Keys(v.Stowed[fixture])) {
			qty := v.Stowed[fixture][bp]
			if stackable(bp) {
				each, extra := qty/len(stores), qty%len(stores)
				for i, sc := range stores {
					n := each
					if i == 0 {
						n += extra
					}
					addToStorage(sc, bp, n)
				}
				continue
			}
			for i := 0; i < qty; i++ {
				addToStorage(stores[i%len(stores)], bp, 1)
			}
		}
	}
}

// stackable reports whether bp is a stackable material.
func stackable(bp string) bool {
	e, err := factory.Create(bp, 0, 0, 0)
	if err != nil || !e.HasComponent(components.Material) {
		return false
	}
	return e.GetComponent(components.Material).(*components.MaterialComponent).IsStackable()
}
