package game

import (
	"github.com/mechanical-lich/landing_party/internal/components"
	"github.com/mechanical-lich/landing_party/internal/ship"
	"github.com/mechanical-lich/landing_party/internal/world"
	"github.com/mechanical-lich/mlge/ecs"
	"github.com/mechanical-lich/mlge/resource"
)

// Looks by state (ship_stations_plan.md, section 6; stage 1). A ship
// station keeps its place on its sheet and swaps the sheet: the look's
// sheet is the station's own with "_<look>" after it
// (ship_stations_dark, _derelict, _corrupt), the same swap the strange
// person's corrupted robot makes (strange.go). Derelict and corrupt are
// the entity's own (its Appearance.Resource, saved with it); dark is also
// the look of the moment for a station that is dark on auxiliary power,
// drawn so without changing the entity (entityResource).

// The looks a ship station has.
const (
	LookNormal   = "normal"
	LookDark     = "dark"
	LookDerelict = "derelict"
	LookCorrupt  = "corrupt"
)

// stationSheet is the ship stations' own sheet; the looks are beside it.
const stationSheet = "ship_stations"

// stationLooks lists the looks in the order the debug command and the
// tests walk them.
var stationLooks = []string{LookNormal, LookDark, LookDerelict, LookCorrupt}

// lookSheet is the sheet of a look of base: base itself for normal.
func lookSheet(base, look string) string {
	if look == LookNormal || look == "" {
		return base
	}
	return base + "_" + look
}

// hasLook reports whether res has a sheet for look (its texture loaded).
func hasLook(res, look string) bool {
	_, ok := resource.Textures[lookSheet(res, look)]
	return ok
}

// stationLookOf is a station's own look: normal, derelict, corrupt or
// dark (set by the debug command), "" when e is not a ship station.
func stationLookOf(e *ecs.Entity) string {
	ac, ok := e.GetComponent(components.Appearance).(*components.AppearanceComponent)
	if !ok || components.ShipStationOf(e) == nil {
		return ""
	}
	for _, l := range stationLooks {
		if ac.Resource == lookSheet(stationSheet, l) {
			return l
		}
	}
	return ""
}

// setStationLook gives a ship station its look; false when e is not one or
// the look is unknown.
func setStationLook(e *ecs.Entity, look string) bool {
	ac, ok := e.GetComponent(components.Appearance).(*components.AppearanceComponent)
	if !ok || components.ShipStationOf(e) == nil || stationLookOf(e) == "" {
		return false
	}
	known := false
	for _, l := range stationLooks {
		known = known || l == look
	}
	if !known {
		return false
	}
	ac.Resource = lookSheet(stationSheet, look)
	return true
}

// darkLook reports whether e is drawn in its dark look now: a station in
// its normal look, aboard sh, dark on auxiliary power while sh's drive is
// down. Such a station is drawn dark instead of under the no-power icon.
func darkLook(sh *playerShip, e *ecs.Entity) bool {
	return stationLookOf(e) == LookNormal && unpoweredEntity(sh, e)
}

// entityResource is world.EntityResource while this state draws: a station
// dark on auxiliary power aboard is drawn from its dark sheet.
func (s *MainState) entityResource(e *ecs.Entity, res string) string {
	sh := s.wm.shipOfState(s) // nil off a ship
	if sh == nil || res != stationSheet || !hasLook(res, LookDark) || !darkLook(sh, e) {
		return res
	}
	return lookSheet(stationSheet, LookDark)
}

// A room is a department by what stands in it (ship_stations_plan.md,
// section 2; stage 1): aboard, a hull room is named by the department most
// of its stations belong to (ties to the first in alphabetical order); a
// room with none keeps whatever name the level gives it.

// departmentOf is the department the stations in r name it by, "" for none.
func departmentOf(level *world.Level, r ship.Room, z int) string {
	count := map[string]int{}
	for _, list := range [][]*ecs.Entity{level.StaticEntities, level.Entities} {
		for _, e := range list {
			st := components.ShipStationOf(e)
			if st == nil || st.Department == "" {
				continue
			}
			if pc, ok := entityPos(e); ok && pc.GetZ() == z && r.In(pc.GetX(), pc.GetY()) {
				count[st.Department]++
			}
		}
	}
	best := ""
	for d, n := range count {
		if n > count[best] || n == count[best] && d < best {
			best = d
		}
	}
	return best
}

// roomName is the name of the room at (x, y, z): aboard, its department.
func (s *MainState) roomName(x, y, z int) string {
	if sh := s.wm.shipOfState(s); sh != nil && z == ship.HullDeck {
		if r, ok := sh.hull().RoomOf(x, y); ok {
			if d := departmentOf(s.level, r, z); d != "" {
				return d
			}
		}
	}
	return s.level.RoomAt(x, y, z)
}

// roomLine is the hover panel's Room line at (x, y, z): the room's name,
// and aboard a ship, "(no air)" or "(refilling)" while it has none (stage 2b).
func (s *MainState) roomLine(x, y, z int) string {
	name := s.roomName(x, y, z)
	air := &s.deckAir
	if sh := s.wm.shipOfState(s); sh != nil {
		air = &sh.air
	}
	switch st := airStateOn(s.level, air, x, y, z); {
	case st == "":
		return name
	case name == "":
		return "(" + st + ")"
	default:
		return name + " (" + st + ")"
	}
}
