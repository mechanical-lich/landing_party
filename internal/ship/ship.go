// Package ship builds and manages The Ship — the campaign's always-loaded home
// base level where colonists not beamed down live. See
// docs/developer/the_ship.md.
package ship

import (
	"github.com/mechanical-lich/landing_party/internal/components"
	"github.com/mechanical-lich/landing_party/internal/factory"
	"github.com/mechanical-lich/landing_party/internal/world"
)

// Ship level dimensions. The level is large (100x100x4) so the ship can grow,
// but the starting structure is a compact grid of rooms stamped at the centre of
// the bottom deck — the rest is empty void to build out into.
const (
	LevelWidth  = 100
	LevelHeight = 100
	LevelDepth  = 4
	HullDeck    = 0

	// wallDamageOneIn: 1-in-N inner wall tiles start as a damaged (rubble)
	// wall the player must clear.
	wallDamageOneIn = 4
)

// The functions below are the colony hull's (hull.go): another race's
// colony grid and code that has no campaign at hand. A human run's ship is
// built from its vessel's hull (the game's WorldManager.hull).

// HullCenter returns the centre tile of the colony hull's start room.
func HullCenter() (x, y, z int) { return Colony().Center() }

// BuildShipLevel constructs the ship level with the colony hull (Hull.Build).
func BuildShipLevel(storageOwner string) *world.Level { return Colony().Build(storageOwner) }

// middleEmpty reports whether the tile's Middle slot is empty (an open room
// interior rather than a wall).
func middleEmpty(level *world.Level, x, y int) bool {
	t := level.GetTilePtr(x, y, HullDeck)
	return t != nil && t.Middle.IsEmpty()
}

// placeShipHold spawns the ship's starting hold — a Teleporter Storage (the beam
// staging pad, high capacity) owned by owner at (x,y,z).
func placeShipHold(level *world.Level, x, y, z int, owner string) {
	e, err := factory.Create("teleporter", x, y, z)
	if err != nil {
		return
	}
	if e.HasComponent(components.Storage) {
		e.GetComponent(components.Storage).(*components.StorageComponent).OwnedBy = owner
	}
	level.AddEntity(e)
}

// Saucer is a round hull (phase F step 6c, the greys' ship): Decks decks
// from HullDeck, each a bordered disc of Radius round HullCenter, of the
// Floor and Wall tiles.
type Saucer struct {
	Radius      int
	Decks       int
	Floor, Wall string
}

// BuildSaucerLevel is BuildShipLevel for a saucer: the same level, the hull
// a round room (world.RoundRoom, as a rival's landed saucer is carved) at
// the centre, the hold (owned by storageOwner) by the hull centre. Decks
// above the first have no stairs yet (step 6d adds them with Add deck).
func BuildSaucerLevel(storageOwner string, s Saucer) *world.Level {
	level := world.NewLevel(LevelWidth, LevelHeight, LevelDepth)
	cx, cy, _ := HullCenter()
	rr := world.NewRoundRoom(s.Radius)
	for d := 0; d < max(s.Decks, 1) && rr != nil && HullDeck+d < LevelDepth; d++ {
		rr.Carve(level, cx, cy, HullDeck+d, s.Wall, s.Floor)
	}
	placeShipHold(level, cx-2, cy-2, HullDeck, storageOwner)
	return level
}

// MaxPods is how many pods the colony hull has room for.
func MaxPods() int { return Colony().MaxPods() }

// PodSpots is the colony hull's first n pod tiles, in fill order.
func PodSpots(n int) [][3]int { return Colony().PodSpots(n) }

// BunkSpots is where the colony hull's beds go.
func BunkSpots() [][3]int { return Colony().BunkSpots() }

// ShieldSpot is where the colony hull's transit shield stands.
func ShieldSpot() [3]int { return Colony().ShieldSpot() }

// VatSpot is where the colony hull's algae vat stands.
func VatSpot() [3]int { return Colony().VatSpot() }

// PodRooms is the colony hull's pod rooms in fill order.
func PodRooms() []Room { return Colony().PodRooms() }

// StartRoom is the colony hull's start room.
func StartRoom() Room { return Colony().StartRoom() }

// EngineRoom is the colony hull's engine room.
func EngineRoom() Room { return Colony().EngineRoom() }

// Doorways is the colony hull's doorways.
func Doorways() []Doorway { return Colony().Doorways() }

// DriveSpot is where the colony hull's FTL drive stands.
func DriveSpot() [3]int { return Colony().DriveSpot() }

// AuxSpot is where the colony hull's auxiliary generator stands.
func AuxSpot() [3]int { return Colony().AuxSpot() }
