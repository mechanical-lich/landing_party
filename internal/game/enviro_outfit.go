package game

import (
	"log"

	"github.com/mechanical-lich/landing_party/internal/components"
	"github.com/mechanical-lich/landing_party/internal/factory"
	"github.com/mechanical-lich/landing_party/internal/ship"
	"github.com/mechanical-lich/landing_party/internal/workerai"
	"github.com/mechanical-lich/landing_party/internal/world"
	"github.com/mechanical-lich/mlge/ecs"
)

// The enviro outfit stowed (enviro_outfit_plan.md): a human ship carries a
// suit locker beside its suit rack, where the crew's enviro outfits are
// kept.

// enviroLockerSpot is where a ship's suit locker stands: the first free
// floor beside the suit rack in its room (left, right, above, below, then
// the corners), never a doorway, a pod, a bed or its head. ok false when
// the hull has no rack or no such tile.
func enviroLockerSpot(lvl *world.Level, h *ship.Hull) (at [3]int, ok bool) {
	rack, ok := h.SuitRackSpot()
	if !ok || lvl == nil {
		return at, false
	}
	room, inRoom := h.RoomOf(rack[0], rack[1])
	taken := map[[2]int]bool{}
	for _, d := range h.Doorways() {
		taken[[2]int{d.X, d.Y}] = true
	}
	for _, b := range h.BunkSpots() {
		taken[[2]int{b[0], b[1] - 1}] = true // a bed's head
	}
	for _, src := range [][]*ecs.Entity{lvl.Entities, lvl.StaticEntities} {
		for _, e := range src {
			if pc, ok := entityPos(e); ok && pc.GetZ() == rack[2] {
				taken[[2]int{pc.GetX(), pc.GetY()}] = true
			}
		}
	}
	for _, d := range [][2]int{{-1, 0}, {1, 0}, {0, -1}, {0, 1}, {-1, -1}, {1, -1}, {-1, 1}, {1, 1}} {
		x, y := rack[0]+d[0], rack[1]+d[1]
		if taken[[2]int{x, y}] || (inRoom && !room.In(x, y)) {
			continue
		}
		t := lvl.GetTilePtr(x, y, rack[2])
		if t == nil || t.Floor.IsEmpty() || !t.Middle.IsEmpty() || t.IsSolid() || t.IsWater() || world.IsSpaceTile(t) {
			continue
		}
		return [3]int{x, y, rack[2]}, true
	}
	return at, false
}

// seedEnviroLocker places a human ship's suit locker beside its suit rack,
// empty, owned as the rack is. Nothing for a hull with no rack, or no room
// beside it.
func seedEnviroLocker(lvl *world.Level, h *ship.Hull) {
	at, ok := enviroLockerSpot(lvl, h)
	if !ok {
		return
	}
	rack, _ := h.SuitRackSpot()
	owner := ""
	for _, e := range lvl.Entities {
		if pc, ok := entityPos(e); ok && e.HasComponent(components.Storage) && pc.GetX() == rack[0] && pc.GetY() == rack[1] && pc.GetZ() == rack[2] {
			owner = e.GetComponent(components.Storage).(*components.StorageComponent).OwnedBy
			break
		}
	}
	e, err := factory.Create(workerai.EnviroLockerBlueprint, at[0], at[1], at[2])
	if err != nil {
		log.Printf("[enviro] suit locker: %v", err)
		return
	}
	e.GetComponent(components.Storage).(*components.StorageComponent).OwnedBy = owner
	lvl.AddEntity(e)
}

// shipEnviroLocker is the first suit locker aboard sh owned by its
// settlement, nil when it has none (an older save's ship, a claimed hull).
func (sh *playerShip) enviroLocker() *components.StorageComponent {
	lvl := sh.level()
	if lvl == nil {
		return nil
	}
	for _, src := range [][]*ecs.Entity{lvl.Entities, lvl.StaticEntities} {
		for _, e := range src {
			if e == nil || !e.HasComponent(components.Storage) {
				continue
			}
			if sc := e.GetComponent(components.Storage).(*components.StorageComponent); workerai.IsEnviroLocker(sc) && sc.OwnedBy == sh.name() {
				return sc
			}
		}
	}
	return nil
}
