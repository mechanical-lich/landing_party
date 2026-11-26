package game

import (
	"github.com/mechanical-lich/landing_party/internal/campaign"
	"github.com/mechanical-lich/landing_party/internal/components"
	"github.com/mechanical-lich/landing_party/internal/settlement"
	"github.com/mechanical-lich/landing_party/internal/storage"
	"github.com/mechanical-lich/landing_party/internal/world"
	"github.com/mechanical-lich/mlge/ecs"
)

// The Mother Plant (docs/brainstorm/hive_rework_plan.md, c and d): every
// spawn.every_ticks each standing Mother Plant of a hive settlement spawns a
// Crawler on an open tile beside it (lichen first), paying spawn.cost from
// the settlement's pools, while the settlement's bodies (pods included) are
// under its cap: spawn.cap plus spawn.per_node for each standing Hive Node,
// never above the site's capacity, which Tier 1 grows the presence to. With
// no Mother Plant standing nothing spawns; the nest lives on while it has
// bodies, and a Lobber may mature into a new one.

// hivePopulation is a hive settlement's bodies on level: its typed bodies
// (workers, young, eggs) and its pods (hiveBodies).
func hivePopulation(level *world.Level, id, name string) int {
	return len(hiveBodies(level, id, name))
}

// hiveNodes is the standing nodes (spawn.node) of a hive settlement centred
// at st, within the director's radius.
func hiveNodes(level *world.Level, d *campaign.Doctrine, st *settlement.Settlement) int {
	sp := d.Settlement.Spawn
	if sp == nil || sp.Node == "" {
		return 0
	}
	return len(hiveStructures(level, sp.Node, st.CenterX, st.CenterY, st.CenterZ, hiveRadius(d)+2))
}

// hiveSpawnCap is a hive settlement's population cap on level for a site of
// capacity (0: no bound).
func hiveSpawnCap(level *world.Level, d *campaign.Doctrine, st *settlement.Settlement, capacity int) int {
	return d.Settlement.SpawnCap(hiveNodes(level, d, st), capacity)
}

// hiveMothers is settlement name's standing bodies of type typ (its Mother
// Plants), in place order.
func hiveMothers(level *world.Level, name, typ string) []*ecs.Entity {
	var out []*ecs.Entity
	for _, e := range settlementWorkers(level, name) {
		if k := components.KinOf(e); k != nil && k.Type == typ && maturingInto(e) == "" {
			out = append(out, e)
		}
	}
	return out
}

// spawnTile is an open tile a body can stand on near (x, y, z): the
// nearest ring first (out to three), lichen before bare ground within a
// ring, in a fixed order; ok false when all are taken.
func spawnTile(level *world.Level, x, y, z int) (int, int, bool) {
	for r := 1; r <= 3; r++ {
		for _, lichen := range []bool{true, false} {
			for dy := -r; dy <= r; dy++ {
				for dx := -r; dx <= r; dx++ {
					if max(absI(dx), absI(dy)) != r {
						continue
					}
					nx, ny := x+dx, y+dy
					if !isStandable(level, nx, ny, z) || level.GetSolidEntityAt(nx, ny, z) != nil {
						continue
					}
					if lichen != (floorNameAt(level, nx, ny, z) == resinTile) {
						continue
					}
					return nx, ny, true
				}
			}
		}
	}
	return 0, 0, false
}

// stepHiveSpawn is the Mother Plants' spawn on a tick (deterministic per
// tick): see the file comment. capacity is the site's (crewCap).
func stepHiveSpawn(level *world.Level, d *campaign.Doctrine, p *campaign.FactionPresence, st *settlement.Settlement, tick, capacity int) {
	sp := d.Settlement.Spawn
	if sp == nil || sp.EveryTicks <= 0 || tick%sp.EveryTicks != 0 {
		return
	}
	n, cap := hivePopulation(level, p.ID, st.Name), hiveSpawnCap(level, d, st, capacity)
	prov := storage.LevelProvider{Level: level}
	for _, m := range hiveMothers(level, st.Name, sp.From) {
		if n >= cap {
			return
		}
		if len(sp.Cost) > 0 && !storage.Check(prov, []string{st.Name}, sp.Cost) {
			return // the pools are empty: the plant waits
		}
		pc, _ := entityPos(m)
		x, y, ok := spawnTile(level, pc.GetX(), pc.GetY(), pc.GetZ())
		if !ok {
			continue
		}
		if spawnHiveCrew(level, d, p, st.Name, sp.Type, x, y, pc.GetZ(), false) == nil {
			continue
		}
		if len(sp.Cost) > 0 {
			storage.Deduct(prov, []string{st.Name}, sp.Cost)
		}
		n++
	}
}

// hiveSpawnState is a Mother Plant's spawn line for its panel: the bodies
// against the cap, the nodes, and whether it is spawning, at the cap, or out
// of biomass. DRAFT words.
func hiveSpawnState(level *world.Level, d *campaign.Doctrine, p *campaign.FactionPresence, st *settlement.Settlement, capacity int) (bodies, cap, nodes int, state string) {
	bodies, nodes = hivePopulation(level, p.ID, st.Name), hiveNodes(level, d, st)
	cap = hiveSpawnCap(level, d, st, capacity)
	sp := d.Settlement.Spawn
	switch {
	case sp == nil:
		state = "does not spawn"
	case bodies >= cap && capacity > 0 && cap >= capacity:
		state = "at the world's limit" // DRAFT
	case bodies >= cap:
		state = "at the cap: grow a node" // DRAFT
	case len(sp.Cost) > 0 && !storage.Check(storage.LevelProvider{Level: level}, []string{st.Name}, sp.Cost):
		state = "waiting for biomass" // DRAFT
	default:
		state = "spawning" // DRAFT
	}
	return
}
