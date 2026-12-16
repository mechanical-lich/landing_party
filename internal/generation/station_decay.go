package generation

import (
	"log"
	"math/rand"
	"sort"

	"github.com/mechanical-lich/landing_party/internal/components"
	"github.com/mechanical-lich/landing_party/internal/derelict"
	"github.com/mechanical-lich/landing_party/internal/factory"
	"github.com/mechanical-lich/landing_party/internal/world"
	"github.com/mechanical-lich/ml-rogue-lib/pkg/rlcomponents"
	"github.com/mechanical-lich/mlge/ecs"
)

// A station's decay in play (derelicts_corruption_plan.md, stage 2): the
// primer lays it as it builds (StationLook: the same look DressStation
// dresses it in), from the station's own source (derelict.DecaySalt):
// breached modules, the doors in its doorways, its bridge door, its lights
// and power, its loot and its sleepers. DressStation wakes its defences
// once the site's flags are known (none on a quiet site). Nothing a run
// needs is breached: the dock, the generator, the bridge, the keycard's and
// the log's modules, a chapter's, a sealed or an occupied one, the relay
// core and a hangar stay whole, and every doorway that dies can be forced.

// Frames added in stage 2.
const (
	FrameTwin = "twin" // two parallel spines joined at both ends
	FrameComb = "comb" // a spine with one arm north and one south
)

// ForceFrame, when set (a test), picks the frame a station is laid on from
// the one its plan names, before any roll.
var ForceFrame func(planned string) string

// frameSalt seeds a station's frame roll ("Fram").
const frameSalt = 0x4672616d

// defenceSalt seeds a station's defences ("Def").
const defenceSalt = 0x446566

// StationLook is a station's make and condition: its plan's purpose and
// damage, rolled from its seed, the params' make, decay and corruption over
// it. The primer lays its decay by it; DressStation dresses it in it.
func StationLook(params map[string]any, plan *StationPlan, seed int64) derelict.Look {
	return derelict.Override(derelict.RollStation(plan.Purpose, plan.StationDamage, seed), params)
}

// RollFrame is the frame a station is laid on: the data's weights for its
// plan's frame (derelicts.json station_frames), from its own source; the
// plan's frame when the data has none.
func RollFrame(planned string, seed int64) string {
	if ForceFrame != nil {
		return ForceFrame(planned)
	}
	if planned == "" {
		planned = FrameSpine
	}
	weights := derelict.Get().StationFrames[planned]
	keys := make([]string, 0, len(weights))
	total := 0
	for k, w := range weights {
		if w > 0 {
			keys = append(keys, k)
			total += w
		}
	}
	if total == 0 {
		return planned
	}
	sort.Strings(keys)
	n := rand.New(rand.NewSource(seed ^ frameSalt)).Intn(total)
	for _, k := range keys {
		n -= weights[k]
		if n < 0 {
			return k
		}
	}
	return planned
}

// breachableKinds are the module kinds decay may blow open to space.
var breachableKinds = map[string]bool{
	"bay": true, "cargo": true, "quarters": true, "botany": true, "medbay": true, "archive": true,
	"observatory": true, "lab": true, "reactor": true, "refinery": true, "cryo": true, "armoury": true,
}

// breachedModules picks the modules decay breaches (by index in mods).
func breachedModules(mods []placedModule, look derelict.Look, keyModule, logModule string, rng *rand.Rand) map[int]bool {
	n := derelict.Between(rng, derelict.Rules().Breached, look.Decay)
	var cands []int
	for i := range mods {
		m := &mods[i]
		s := m.slot
		if !m.placed || !breachableKinds[m.kind] || m.id == keyModule || m.id == logModule {
			continue
		}
		if min(s.w, s.h) < 7 || max(s.w, s.h) < 9 {
			continue // hull_breach needs 9x7
		}
		if p := m.plan; p != nil && (p.Event != "" || p.Hazard || p.Log || p.Sealed != "" || p.Occupants != "") {
			continue
		}
		cands = append(cands, i)
	}
	out := map[int]bool{}
	for _, i := range rng.Perm(len(cands)) {
		if len(out) >= n {
			break
		}
		out[cands[i]] = true
	}
	return out
}

// doorwayDoor puts a module's doorway door by decay: none (open, as it was
// built), a working airlock, or a dead one to force.
func doorwayDoor(level *world.Level, s slot, z, outcome int) {
	switch outcome {
	case derelict.DoorWorks:
		spawnDoor(level, "airlock", s.doorX, s.doorY, z, true)
	case derelict.DoorDead:
		derelict.KillDoor(spawnDoor(level, "airlock", s.doorX, s.doorY, z, false))
	}
}

// decayStationRest lays what decay does once every module stands: lights
// (and a live grid's generator), loot and sleepers, module by module in
// order, the dock's lockers (the opening's spares) untouched.
func decayStationRest(level *world.Level, mods []placedModule, look derelict.Look, live bool, rng *rand.Rand) {
	var lights []*ecs.Entity
	for i := range mods {
		m := &mods[i]
		if !m.placed {
			continue
		}
		for _, e := range derelict.EntitiesIn(level, m.slot.x, m.slot.y, m.z, m.slot.w, m.slot.h) {
			if derelict.IsLight(e) {
				lights = append(lights, e)
			}
		}
	}
	derelict.SortEntities(lights)
	derelict.DecayLights(lights, rng, look.Decay)
	for i := range mods {
		m := &mods[i]
		if !m.placed {
			continue
		}
		ents := derelict.EntitiesIn(level, m.slot.x, m.slot.y, m.z, m.slot.w, m.slot.h)
		if m.kind != "dock" {
			for _, e := range ents {
				derelict.DecayLoot(e, rng, look.Decay)
			}
		}
		derelict.DecaySleepers(level, ents, rng, look.Decay)
	}
	if live {
		liveGrid(level)
	}
}

// liveGrid starts a station's main generator: the broken one gives way to
// a running one and the grid's flag is set, so its lights and powered
// doors come on (StationPowerSystem).
func liveGrid(level *world.Level) {
	all := append(append([]*ecs.Entity(nil), level.Entities...), level.StaticEntities...)
	for _, e := range all {
		if e == nil || !e.HasComponent(components.Repairable) || !e.HasComponent(rlcomponents.Position) {
			continue
		}
		rc := e.GetComponent(components.Repairable).(*components.RepairableComponent)
		if rc.SetsFlag != "power:main" {
			continue
		}
		pc := e.GetComponent(rlcomponents.Position).(*rlcomponents.PositionComponent)
		x, y, z := pc.GetX(), pc.GetY(), pc.GetZ()
		level.RemoveEntity(e)
		if g, err := factory.Create(rc.Into, x, y, z); err == nil {
			level.AddEntity(g)
		} else {
			log.Printf("station: live grid: %v", err)
		}
		level.Flags[rc.SetsFlag] = 1.0
		// Found running: a goal waiting on the flag is met with no reward.
		level.Flags[rc.SetsFlag+FoundSuffix] = 1.0
	}
}

// FoundSuffix marks a level flag the place had set when it was found (a
// station's grid still live: "power:main:found"), not one the player set.
const FoundSuffix = ":found"

// StationGridLive reports whether a station's grid is still live when it is
// found (stage 2; the owner, 2026-12-15: sometimes off, sometimes on): only
// at clean, by its purpose, less when its history left it abandoned or a
// chapter's trouble is aboard, rolled from its seed through a source of its
// own. The Star Map reads it before the station is built.
func StationGridLive(plan *StationPlan, look derelict.Look, seed int64) bool {
	if plan == nil {
		return false
	}
	trouble := false
	for _, m := range plan.Modules {
		trouble = trouble || m.Hazard
	}
	return derelict.Rules().RollGridLive(seed, look.Decay, plan.Purpose, plan.StationKind == "abandoned", trouble)
}

// StationDefences wakes a station's defences (stage 2): the decay's count of
// turrets, each in a module other than the dock, none on a quiet site.
// Called once the site is set up (DressStation). Returns how many stand.
func StationDefences(level *world.Level, look derelict.Look, seed int64) int {
	if derelict.QuietSite(level) {
		return 0
	}
	rng := rand.New(rand.NewSource(seed ^ derelict.DecaySalt ^ defenceSalt))
	n := derelict.Between(rng, derelict.Rules().Defences[derelict.Station], look.Decay)
	var mods []world.Module
	for _, m := range level.Modules {
		if m.Kind != "dock" && m.Kind != WreckModule {
			mods = append(mods, m)
		}
	}
	placed := 0
	for i := 0; i < n && len(mods) > 0; i++ {
		m := mods[rng.Intn(len(mods))]
		placed += derelict.PlaceDefences(level, m.X, m.Y, m.Z, m.W, m.H, 1, rng, look.Decay, nil)
	}
	return placed
}
