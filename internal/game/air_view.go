package game

import (
	"fmt"
	"image/color"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"github.com/mechanical-lich/landing_party/internal/components"
	"github.com/mechanical-lich/landing_party/internal/ship"
	"github.com/mechanical-lich/landing_party/internal/workerai"
	"github.com/mechanical-lich/landing_party/internal/world"
	"github.com/mechanical-lich/mlge/ecs"
)

// What the player sees of the air aboard (ship_stations_plan.md, stage 2b,
// section 10): a cold tint over a room without air, its hover line, the
// alert, and pods that will not open into it.

// noAirPod is why a pod in a room without air will not open or take a
// sleeper.
const noAirPod = "no air in this room" // DRAFT

// airRefilling is how a tile stands whose room, closed again, is filling.
const airRefilling = "refilling" // DRAFT

// airTint is the colour laid over a tile without air.
var airTint = color.NRGBA{70, 130, 220, 80}

// drawAir tints the tiles without air in view on this deck.
func (s *MainState) drawAir(img *ebiten.Image) {
	if s.level == nil || s.level.Air == nil || !s.level.Air.Any() {
		return
	}
	if sh := s.wm.shipOfState(s); sh != nil && !sh.airMatters() {
		return
	}
	cam := s.camera
	tw, th := cam.TileW, cam.TileH
	for sx := 0; sx < cam.ViewW(); sx++ {
		for sy := 0; sy < cam.ViewH(); sy++ {
			x, y := cam.X+sx, cam.Y+sy
			if t := s.level.GetTilePtr(x, y, cam.Z); t == nil || t.Floor.IsEmpty() || !s.level.Airless(x, y, cam.Z) {
				continue // bare space beside a deck needs no telling
			}
			if !s.level.RevealAll && !s.level.GetVisible(x, y, cam.Z) {
				continue
			}
			vector.DrawFilledRect(img, float32(sx*tw), float32(sy*th), float32(tw), float32(th), airTint, false)
		}
	}
}

// airState is how a tile aboard sh stands for air (airStateOn).
func (sh *playerShip) airState(x, y, z int) string { return airStateOn(sh.level(), &sh.air, x, y, z) }

// airStateOn is how a tile of lvl stands for air: "" with air, "no air", or
// "refilling" once its last breach is patched.
func airStateOn(lvl *world.Level, a *deckAir, x, y, z int) string {
	if lvl == nil || !lvl.Airless(x, y, z) {
		return ""
	}
	if _, ok := a.refill[(z*lvl.Height+y)*lvl.Width+x]; ok {
		return airRefilling
	}
	return "no air" // DRAFT
}

// protectForDeck sees e safe to go to (x, y, z) on lvl from sh: nothing to
// do where there is air or when they are protected; else they take a space
// suit from sh's racks, over whatever they wear. The reason they cannot go,
// with none left; where names the place.
func (sh *playerShip) protectForDeck(e *ecs.Entity, lvl *world.Level, x, y, z int, where string) error {
	if !lvl.Airless(x, y, z) || workerai.AirProtected(e) {
		return nil
	}
	if workerai.SuitFromStores(sh.level(), sh.name(), e) {
		return nil
	}
	return fmt.Errorf("%s has no air, and no space suit is left on the racks: they need a full enviro outfit (Suit up)", where) // DRAFT
}

// airlessRooms is the names of the rooms aboard sh without air (refilling
// ones too), with a tile of each, in the hull's order. On a ship with no
// hull map a room is what its walls and doors close in, with no name of its
// own; what lies outside the hull (a gantry) is no room.
func (s *MainState) airlessRooms(sh *playerShip) (names []string, at [][3]int) {
	lvl := sh.level()
	if lvl == nil || lvl.Air == nil || !lvl.Air.Any() {
		return nil, nil
	}
	h := sh.mapHull(lvl)
	if h == nil {
		for _, t := range sh.air.in {
			names, at = append(names, "aboard"), append(at, t) // DRAFT
		}
		return names, at
	}
	for _, r := range h.Rooms() {
		if lvl.Airless(r.X, r.Y, ship.HullDeck) || lvl.Airless(r.X+r.W-1, r.Y+r.H-1, ship.HullDeck) {
			name := s.roomName(r.X, r.Y, ship.HullDeck)
			if name == "" {
				name = "a room" // DRAFT
			}
			names = append(names, name)
			at = append(at, [3]int{r.X + r.W/2, r.Y + r.H/2, ship.HullDeck})
		}
	}
	return names, at
}

// airMatters reports whether air is anyone's concern on sh: always, but on
// the greys' saucer only while someone aboard breathes (a captive), since
// its crew do not and it stands open whenever its hull grows.
func (sh *playerShip) airMatters() bool {
	if sh == nil || sh.ms == nil || sh.ms.saucerSpec() == nil {
		return sh != nil
	}
	for _, e := range sh.level().Entities {
		if components.Breathes(e) {
			return true
		}
	}
	return false
}

// airAlert is rooms aboard without air: "NO AIR: ENGINE ROOM", or how many.
// Its place is the first such room.
func airAlert(s *MainState) (shipAlert, bool) {
	sh := s.wm.shipOfState(s)
	names, at := s.airlessRooms(sh)
	if len(names) == 0 || !sh.airMatters() {
		return shipAlert{}, false
	}
	text := "NO AIR: " + strings.ToUpper(names[0]) // DRAFT
	switch {
	case len(names) > 1:
		text = fmt.Sprintf("NO AIR: %d ROOMS", len(names)) // DRAFT
	case sh.mapHull(sh.level()) == nil:
		text = "NO AIR ABOARD" // DRAFT
	}
	return shipAlert{Key: "no_air", Text: text, Order: 1, At: &at[0]}, true
}

// noAirStart is why a sleeper is not woken into a start room without air.
const noAirStart = "no air in the room they step out into" // DRAFT

// stepsOutAirless reports a pod aboard one of the player's ships whose
// sleeper would step out into a start room without air. With nobody awake
// aboard they may be woken all the same: nobody else can close it up.
func (wm *WorldManager) stepsOutAirless(pod *ecs.Entity) bool {
	sh := wm.shipOfPod(pod)
	if sh == nil || !sh.level().Air.Any() || len(sh.colonists()) == 0 {
		return false
	}
	x, y, z := sh.hull().Center()
	x, y, z = freeLandingTile(sh.level(), x, y, z)
	return sh.level().Airless(x, y, z)
}

// podAirless reports a pod aboard one of the player's ships standing
// without air.
func (wm *WorldManager) podAirless(pod *ecs.Entity) bool {
	sh := wm.shipOfPod(pod)
	if sh == nil {
		return false
	}
	x, y, z, ok := entityXYZ(pod)
	return ok && sh.level().Airless(x, y, z)
}

// vmAirState is the vmtest sidecar's "air" (stage 2b), nil while the ship
// in view has air everywhere: the rooms without it (names in the hull's
// order), the tiles, how many of them are refilling, and the people awake
// aboard who stand without air unprotected.
func vmAirState(wm *WorldManager) map[string]any {
	sh := wm.viewedShip()
	lvl := sh.level()
	if lvl == nil || lvl.Air == nil || !lvl.Air.Any() || sh.ms == nil {
		return nil
	}
	names, _ := sh.ms.airlessRooms(sh)
	tiles, refilling := 0, 0
	for z := 0; z < lvl.GetDepth(); z++ {
		for y := 0; y < lvl.Height; y++ {
			for x := 0; x < lvl.Width; x++ {
				switch sh.airState(x, y, z) {
				case "no air":
					tiles++
				case "refilling":
					tiles++
					refilling++
				}
			}
		}
	}
	caught := []string{}
	for _, e := range sh.colonists() {
		if workerai.CaughtWithoutAir(lvl, e) {
			caught = append(caught, colonistName(e))
		}
	}
	return map[string]any{"rooms": names, "count": len(names), "tiles": tiles, "refilling": refilling, "caught": caught}
}
