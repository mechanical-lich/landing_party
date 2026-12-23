package game

import (
	"slices"
	"strings"
	"testing"

	"github.com/mechanical-lich/landing_party/internal/campaign"
	"github.com/mechanical-lich/landing_party/internal/components"
	"github.com/mechanical-lich/landing_party/internal/expedition"
	"github.com/mechanical-lich/landing_party/internal/lives"
	"github.com/mechanical-lich/landing_party/internal/ship"
	"github.com/mechanical-lich/landing_party/internal/world"
	"github.com/mechanical-lich/ml-rogue-lib/pkg/rlcomponents"
	"github.com/mechanical-lich/mlge/ecs"
)

// Every vessel's hull (expedition_setup_plan.md, stage 2) carries every
// feature built so far, and every room that is needed is reachable on foot
// from the start room. docs/developer/the_ship.md, "Hulls".

// hullWalk is the tiles reachable on foot (four ways) from (x, y) on the
// hull deck: open floor, no solid structure. dug: rubble (shut doorways,
// damaged walls) counts as cleared. blocked: tiles also shut.
func hullWalk(lvl *world.Level, x, y int, dug bool, blocked map[[2]int]bool) map[[2]int]bool {
	open := func(x, y int) bool {
		if blocked[[2]int{x, y}] {
			return false
		}
		t := lvl.GetTilePtr(x, y, ship.HullDeck)
		if t == nil || t.Floor.IsEmpty() || world.IsSpaceTile(t) {
			return false
		}
		if !t.Middle.IsEmpty() && !(dug && strings.HasPrefix(world.TileDefinitions[t.Middle.Type].Name, "rubble_")) {
			return false
		}
		var at []*ecs.Entity
		lvl.GetEntitiesAt(x, y, ship.HullDeck, &at)
		for _, e := range at {
			if e.HasComponent(rlcomponents.Solid) && !e.HasComponent(components.Life) {
				return false
			}
		}
		return true
	}
	seen := map[[2]int]bool{{x, y}: true}
	queue := [][2]int{{x, y}}
	for len(queue) > 0 {
		c := queue[0]
		queue = queue[1:]
		for _, d := range [][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
			n := [2]int{c[0] + d[0], c[1] + d[1]}
			if !seen[n] && open(n[0], n[1]) {
				seen[n] = true
				queue = append(queue, n)
			}
		}
	}
	return seen
}

// besideReach reports whether (x, y) or a tile beside it is reached.
func besideReach(reach map[[2]int]bool, x, y int) bool {
	for _, d := range [][2]int{{0, 0}, {1, 0}, {-1, 0}, {0, 1}, {0, -1}} {
		if reach[[2]int{x + d[0], y + d[1]}] {
			return true
		}
	}
	return false
}

// roomReached reports whether any tile of r is reached.
func roomReached(reach map[[2]int]bool, r ship.Room) bool {
	for y := r.Y; y < r.Y+r.H; y++ {
		for x := r.X; x < r.X+r.W; x++ {
			if reach[[2]int{x, y}] {
				return true
			}
		}
	}
	return false
}

// shipStructures is every entity on the ship's level by blueprint.
func shipStructures(lvl *world.Level) map[string][]*ecs.Entity {
	out := map[string][]*ecs.Entity{}
	for _, list := range [][]*ecs.Entity{lvl.Entities, lvl.StaticEntities} {
		for _, e := range list {
			if e != nil {
				out[e.Blueprint] = append(out[e.Blueprint], e)
			}
		}
	}
	return out
}

func TestHullsEveryVessel(t *testing.T) {
	for _, v := range expedition.Get().Vessels {
		t.Run(v.ID, func(t *testing.T) {
			h := ship.HullFor(v.Hull)
			if h.ID != v.Hull {
				t.Fatalf("no hull %q", v.Hull)
			}
			large := v.Crew[expedition.Sizes[len(expedition.Sizes)-1]]
			if h.MaxPods() < large {
				t.Fatalf("%d pods for a large crew of %d", h.MaxPods(), large)
			}
			if len(h.PodRooms()) < 2 {
				t.Fatalf("%d pod rooms: the opening has no room to darken", len(h.PodRooms()))
			}
			if len(h.BunkSpots()) == 0 {
				t.Fatal("no bunks")
			}
			_, wm := newSetupRun(t, 7, expedition.Picks{Vessel: v.ID, Crew: "large"})
			lvl := soleShip(wm).level()
			if got := soleShip(wm).hull(); got != h {
				t.Fatalf("the run's hull is %s", got.ID)
			}
			st := shipStructures(lvl)
			// The airlock's outer door is beyond its locked inner one: nobody
			// reaches it.
			st["airlock"] = slices.DeleteFunc(st["airlock"], func(e *ecs.Entity) bool {
				pc, _ := entityPos(e)
				return h.Glyph(pc.GetX(), pc.GetY()) == ' '
			})
			if len(st["airlock"]) != 1 {
				t.Errorf("%d airlock doors in the hull's own walls, want 1", len(st["airlock"]))
			}
			start, engine := h.StartRoom(), h.EngineRoom()
			in := func(bp string, r ship.Room) *ecs.Entity {
				t.Helper()
				if len(st[bp]) != 1 {
					t.Fatalf("%d %s", len(st[bp]), bp)
				}
				e := st[bp][0]
				pc, _ := entityPos(e)
				if !r.In(pc.GetX(), pc.GetY()) {
					t.Fatalf("%s at (%d,%d), not in its room", bp, pc.GetX(), pc.GetY())
				}
				return e
			}
			shieldAt, vatAt := h.ShieldSpot(), h.VatSpot()
			shieldRoom, _ := h.RoomOf(shieldAt[0], shieldAt[1])
			vatRoom, _ := h.RoomOf(vatAt[0], vatAt[1])
			needed := []*ecs.Entity{
				in("teleporter", start),
				in(driveBlueprint, engine),
				in(auxBlueprint, engine),
				in("life_support_unit", engine), // stage 2b, decision 27: a unit in every hull's engine room
				in(shieldBlueprint, shieldRoom),
				in(lives.Get().Farm.Vat, vatRoom),
			}
			// The suit rack (hull_breach_plan.md, decision 4): reached
			// without digging, off any doorway; in the start room or the
			// crew's own pod room, never the engine room the opening
			// breaches (enviro_outfit_plan.md, decision 11: the colony
			// ship's moved to its pod room), and so its suit locker.
			if len(st[suitRackBlueprint]) != 1 {
				t.Fatalf("%d suit racks", len(st[suitRackBlueprint]))
			}
			rack := st[suitRackBlueprint][0]
			crew := h.PodRooms()[0]
			if pc, _ := entityPos(rack); !start.In(pc.GetX(), pc.GetY()) && !crew.In(pc.GetX(), pc.GetY()) || engine.In(pc.GetX(), pc.GetY()) {
				t.Fatalf("the suit rack at (%d,%d) is not in the start room or the crew's pod room", pc.GetX(), pc.GetY())
			} else {
				for _, d := range h.Doorways() {
					if absI(d.X-pc.GetX())+absI(d.Y-pc.GetY()) <= 1 {
						t.Fatalf("the suit rack at (%d,%d) stands in a doorway's way", pc.GetX(), pc.GetY())
					}
				}
			}
			needed = append(needed, rack)
			if len(st["bed"]) != len(h.BunkSpots()) {
				t.Fatalf("%d beds of %d", len(st["bed"]), len(h.BunkSpots()))
			}
			for _, b := range st["bed"] {
				if pc, _ := entityPos(b); !start.In(pc.GetX(), pc.GetY()) {
					t.Fatalf("a bed outside the start room")
				}
			}
			needed = append(needed, st["bed"]...)
			pods := soleShip(wm).pods()
			if len(pods) != large {
				t.Fatalf("%d pods for %d sleepers", len(pods), large)
			}
			crewRoom := h.PodRooms()[0]
			crewPods := podsIn(pods, crewRoom)
			if len(crewPods) == 0 {
				t.Fatal("no pods in the crew's room")
			}
			needed = append(needed, crewPods...)
			for _, f := range h.Fixtures() {
				if e := lvl.GetEntityAt(f.At[0], f.At[1], f.At[2]); e == nil || e.Blueprint != f.Blueprint {
					t.Fatalf("no %s at %v", f.Blueprint, f.At)
				}
			}

			// Without digging: the start room, the crew's pods, the engine
			// room, the shield's and the vat's rooms, and their structures.
			cx, cy, _ := h.Center()
			if !start.In(cx, cy) {
				t.Fatal("the centre is not in the start room")
			}
			r0 := hullWalk(lvl, cx, cy, false, nil)
			for name, r := range map[string]ship.Room{"start": start, "crew": crewRoom, "engine": engine, "shield": shieldRoom, "vat": vatRoom} {
				if !roomReached(r0, r) {
					t.Errorf("the %s room is not reachable without digging", name)
				}
			}
			for _, e := range needed {
				if pc, _ := entityPos(e); !besideReach(r0, pc.GetX(), pc.GetY()) {
					t.Errorf("%s at (%d,%d) cannot be reached without digging", e.Blueprint, pc.GetX(), pc.GetY())
				}
			}

			// Dug out: every room, every structure and every pod spot, and
			// no floor shut in.
			r1 := hullWalk(lvl, cx, cy, true, nil)
			for _, r := range h.Rooms() {
				if !roomReached(r1, r) {
					t.Errorf("room %d is not reachable dug out", r.Index)
				}
				for y := r.Y; y < r.Y+r.H; y++ {
					for x := r.X; x < r.X+r.W; x++ {
						if lvl.GetEntityAt(x, y, ship.HullDeck) == nil && !r1[[2]int{x, y}] {
							t.Errorf("floor (%d,%d) is shut in", x, y)
						}
					}
				}
			}
			for bp, list := range st {
				for _, e := range list {
					if pc, _ := entityPos(e); !besideReach(r1, pc.GetX(), pc.GetY()) {
						t.Errorf("%s at (%d,%d) cannot be reached dug out", bp, pc.GetX(), pc.GetY())
					}
				}
			}
			for _, p := range h.PodSpots(h.MaxPods()) {
				if !besideReach(r1, p[0], p[1]) {
					t.Errorf("pod spot %v cannot be reached", p)
				}
			}

			// The breach: the engine room's corners (the opening's breach
			// since hull breach stage 1) and a dark room's (a breach there
			// later) open to space hold no structure and cut off no room,
			// structure or pod spot (an empty aisle behind a row of pods
			// may be); the engine room's are beside floor reached without
			// digging, so the opening's breach is patched on day one.
			reached := func(reach map[[2]int]bool) bool {
				for _, r := range h.Rooms() {
					if !roomReached(reach, r) {
						return false
					}
				}
				for _, list := range st {
					for _, e := range list {
						if pc, _ := entityPos(e); !besideReach(reach, pc.GetX(), pc.GetY()) {
							return false
						}
					}
				}
				for _, p := range h.PodSpots(h.MaxPods()) {
					if !besideReach(reach, p[0], p[1]) {
						return false
					}
				}
				return true
			}
			for _, c := range roomCorners(engine) {
				if !besideReach(r0, c[0], c[1]) {
					t.Errorf("the engine room's corner %v is not reached without digging", c)
				}
			}
			for _, r := range append(h.PodRooms()[1:], engine) {
				corners := map[[2]int]bool{}
				for _, c := range [][2]int{{r.X, r.Y}, {r.X + r.W - 1, r.Y}, {r.X, r.Y + r.H - 1}, {r.X + r.W - 1, r.Y + r.H - 1}} {
					if h.Glyph(c[0], c[1]) != '.' {
						t.Errorf("room %d's corner (%d,%d) is not bare floor", r.Index, c[0], c[1])
					}
					corners[c] = true
				}
				if !reached(hullWalk(lvl, cx, cy, true, corners)) {
					t.Errorf("a breach in room %d cuts something off", r.Index)
				}
			}

			// Room to build more pods: free floor outside the start room
			// where a pod would cut off no room, structure or pod spot.
			free := 0
			for p := range r1 {
				if free >= minFreePodTiles {
					break
				}
				if lvl.GetEntityAt(p[0], p[1], ship.HullDeck) != nil || h.Glyph(p[0], p[1]) != '.' || start.In(p[0], p[1]) {
					continue
				}
				ok := reached(hullWalk(lvl, cx, cy, true, map[[2]int]bool{p: true}))
				if ok {
					free++
				}
			}
			if free < minFreePodTiles {
				t.Errorf("room for %d more pods, want %d", free, minFreePodTiles)
			}

			// The stowed things are in the hull's fixtures.
			for fixture, items := range v.Stowed {
				if len(st[fixture]) == 0 {
					t.Fatalf("stowed in %s, the hull has none", fixture)
				}
				for bp, want := range items {
					got := 0
					for _, e := range st[fixture] {
						got += e.GetComponent(components.Storage).(*components.StorageComponent).OwnCount(bp)
					}
					if got != want {
						t.Errorf("%d %s in the %ss, want %d", got, bp, fixture, want)
					}
				}
			}
		})
	}
}

// minFreePodTiles is how many more pods a hull must have room for, past
// its own (the plan: room to build more pods).
const minFreePodTiles = 4

// The damaged opening on every hull at every crew size: the dark rooms are
// pod rooms other than the crew's, their doorways sealed, and still the
// start room, the crew's pods and the engine room are reachable without
// digging; a breach opens only the engine room's corners, beside floor
// reached without digging (hull_breach_plan.md, decision 4).
func TestHullsOpening(t *testing.T) {
	openingOn(t)
	cfg := campaign.OpeningConfiguration()
	for _, v := range expedition.Get().Vessels {
		for i, size := range expedition.Sizes {
			c, wm := newSetupRun(t, int64(60+i), expedition.Picks{Vessel: v.ID, Crew: size})
			h, lvl := soleShip(wm).hull(), soleShip(wm).level()
			crewRoom := h.PodRooms()[0]
			dark := map[int]bool{}
			for _, p := range soleShip(wm).pods() {
				if components.StasisPodOf(p).Unpowered {
					pc, _ := entityPos(p)
					r, _ := h.RoomOf(pc.GetX(), pc.GetY())
					if r.Index == crewRoom.Index {
						t.Fatalf("%s %s: a dark pod in the crew's room", v.ID, size)
					}
					dark[r.Index] = true
				}
			}
			cand := 0
			for _, r := range h.PodRooms()[1:] {
				if len(podsIn(soleShip(wm).pods(), r)) > 0 {
					cand++
				}
			}
			if len(dark) != min(cand, cfg.DarkPodRooms) {
				t.Fatalf("%s %s: %d dark rooms of %d", v.ID, size, len(dark), cand)
			}
			cx, cy, _ := h.Center()
			r0 := hullWalk(lvl, cx, cy, false, nil)
			for _, r := range []ship.Room{h.StartRoom(), crewRoom, h.EngineRoom()} {
				if !roomReached(r0, r) {
					t.Fatalf("%s %s: room %d cut off by the opening", v.ID, size, r.Index)
				}
			}
			for y := 0; y < lvl.Height; y++ {
				for x := 0; x < lvl.Width; x++ {
					tl := lvl.GetTilePtr(x, y, ship.HullDeck)
					if tl == nil || tl.Middle.IsEmpty() || world.TileDefinitions[tl.Middle.Type].Name != breachTile {
						continue
					}
					r, _ := h.RoomOf(x, y)
					if r.Index != h.EngineRoom().Index || (x != r.X && x != r.X+r.W-1) || (y != r.Y && y != r.Y+r.H-1) {
						t.Fatalf("%s %s: a breach at (%d,%d), not an engine room corner", v.ID, size, x, y)
					}
					if !besideReach(r0, x, y) {
						t.Fatalf("%s %s: the breach at (%d,%d) is not reached without digging", v.ID, size, x, y)
					}
				}
			}
			if len(runShip(c).Opening.Dead) > cfg.DeadMax {
				t.Fatalf("%s %s: %d dead", v.ID, size, len(runShip(c).Opening.Dead))
			}
		}
	}
}

// roomCorners is a room's four corner tiles.
func roomCorners(r ship.Room) [][2]int {
	return [][2]int{{r.X, r.Y}, {r.X + r.W - 1, r.Y}, {r.X, r.Y + r.H - 1}, {r.X + r.W - 1, r.Y + r.H - 1}}
}
