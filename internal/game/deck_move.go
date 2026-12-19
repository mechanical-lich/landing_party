package game

import (
	"github.com/mechanical-lich/landing_party/internal/components"
	"github.com/mechanical-lich/landing_party/internal/settlement"
	"github.com/mechanical-lich/landing_party/internal/ship"
	"github.com/mechanical-lich/landing_party/internal/task_requests"
	"github.com/mechanical-lich/landing_party/internal/world"
	"github.com/mechanical-lich/ml-rogue-lib/pkg/rlcomponents"
	"github.com/mechanical-lich/mlge/ecs"
	"github.com/mechanical-lich/mlge/task"
)

// Moving a deck (getting_a_ship_plan.md, decision 16): what stands on some
// tiles of one level is moved, by one offset, into a ship level of the
// standard size, so every ship of the player's has the same room to grow.
// A shipyard's launch moves the hull built on its yard (shipyard.go); a
// claim moves a boarded or derelict deck (ship_claim.go). Built once, used
// by both.

// deckMove moves the tiles of src for which moves reports true, and what
// stands on them, into dst, (dx, dy, dz) from where they were.
type deckMove struct {
	src, dst   *world.Level
	dx, dy, dz int
	moves      func(x, y, z int) bool
	// stays, when set, keeps an entity on a moved tile where it is (a
	// creature not the player's left on the site at a launch).
	stays func(e *ecs.Entity) bool
	// x0, y0, z0, x1, y1, z1 bound the tiles looked at (inclusive).
	x0, y0, z0, x1, y1, z1 int
}

// standardOffset is the offset that centres the box (x0, y0)-(x1, y1) on a
// standard ship level, as Hull.Build centres a hull, with its deck z0 at
// the hull's deck.
func standardOffset(x0, y0, z0, x1, y1 int) (dx, dy, dz int) {
	w, h := x1-x0+1, y1-y0+1
	return (ship.LevelWidth-w)/2 - x0, (ship.LevelHeight-h)/2 - y0, ship.HullDeck - z0
}

// run makes the move and returns the entities moved.
func (m deckMove) run() []*ecs.Entity {
	src, dst := m.src, m.dst
	for z := m.z0; z <= m.z1; z++ {
		for y := m.y0; y <= m.y1; y++ {
			for x := m.x0; x <= m.x1; x++ {
				if !m.moves(x, y, z) {
					continue
				}
				from, to := src.GetTilePtr(x, y, z), dst.GetTilePtr(x+m.dx, y+m.dy, z+m.dz)
				if from == nil || to == nil {
					continue
				}
				to.Floor, to.Middle, to.LightLevel, to.Radiation = from.Floor, from.Middle, from.LightLevel, from.Radiation
				if i, j := from.Idx, to.Idx; i < len(src.Seen) && j < len(dst.Seen) {
					dst.Seen[j] = src.Seen[i]
				}
				if n := src.ResourceAmountAt(x, y, z); n > 0 {
					dst.SetResourceAmount(x+m.dx, y+m.dy, z+m.dz, n)
				}
			}
		}
	}
	var moved []*ecs.Entity
	for _, list := range [][]*ecs.Entity{append([]*ecs.Entity(nil), src.Entities...), append([]*ecs.Entity(nil), src.StaticEntities...)} {
		for _, e := range list {
			x, y, z, ok := entityXYZ(e)
			if !ok || x < m.x0 || x > m.x1 || y < m.y0 || y > m.y1 || z < m.z0 || z > m.z1 || !m.moves(x, y, z) {
				continue
			}
			if m.stays != nil && m.stays(e) {
				continue
			}
			src.RemoveEntity(e)
			pc, _ := entityPos(e)
			pc.SetPosition(x+m.dx, y+m.dy, z+m.dz)
			settleMoved(e)
			dst.AddEntity(e)
			moved = append(moved, e)
		}
	}
	// A room every tile of which moved goes with them.
	keep := src.Rooms[:0]
	for _, r := range src.Rooms {
		if m.roomMoves(r) {
			r.X, r.Y, r.Z = r.X+m.dx, r.Y+m.dy, r.Z+m.dz
			dst.Rooms = append(dst.Rooms, r)
			continue
		}
		keep = append(keep, r)
	}
	src.Rooms = keep
	return moved
}

// roomMoves reports whether every tile of r moves.
func (m deckMove) roomMoves(r world.Room) bool {
	for y := r.Y; y < r.Y+r.H; y++ {
		for x := r.X; x < r.X+r.W; x++ {
			if x < m.x0 || x > m.x1 || y < m.y0 || y > m.y1 || r.Z < m.z0 || r.Z > m.z1 || !m.moves(x, y, r.Z) {
				return false
			}
		}
	}
	return true
}

// settleMoved drops what a moved body was doing where it was: its task
// (back to its queue, as a beam does), its path and its drop-off, and the
// seats it found no way to.
func settleMoved(e *ecs.Entity) {
	if wc, ok := e.GetComponent(components.Worker).(*components.WorkerComponent); ok {
		if wc.CurrentTask != nil && !wc.CurrentTask.Completed {
			wc.CurrentTask.Stop()
		}
		wc.CurrentTask = nil
		wc.DropOffItem, wc.DropOffDestEntity = nil, nil
		wc.GatherList, wc.GatherTarget = nil, nil
	}
	if am, ok := e.GetComponent(rlcomponents.AIMemory).(*rlcomponents.AIMemoryComponent); ok {
		am.CurrentSteps = nil
		am.State = "idle"
	}
	if l := components.LifeOf(e); l != nil {
		l.SeatsOut = nil
	}
}

// shiftTasks moves the tiles st's queued orders name by (dx, dy, dz): the
// order's own tile and the tiles its request names.
func shiftTasks(st *settlement.Settlement, dx, dy, dz int) {
	if st == nil {
		return
	}
	st.CenterX, st.CenterY, st.CenterZ = st.CenterX+dx, st.CenterY+dy, st.CenterZ+dz
	for _, t := range st.Tasks.GetTasks() {
		shiftTask(t, dx, dy, dz)
	}
}

// shiftTask moves one order's tiles by (dx, dy, dz).
func shiftTask(t *task.Task, dx, dy, dz int) {
	t.X, t.Y, t.Z = t.X+dx, t.Y+dy, t.Z+dz
	switch r := t.Data.(type) {
	case task_requests.BuildRequest:
		r.X, r.Y, r.Z = r.X+dx, r.Y+dy, r.Z+dz
		t.Data = r
	case task_requests.ConvertRequest:
		r.X, r.Y, r.Z = r.X+dx, r.Y+dy, r.Z+dz
		t.Data = r
	case task_requests.DeployRequest:
		r.X, r.Y, r.Z = r.X+dx, r.Y+dy, r.Z+dz
		t.Data = r
	case task_requests.DigRequest:
		r.X, r.Y, r.Z = r.X+dx, r.Y+dy, r.Z+dz
		t.Data = r
	case task_requests.MineRequest:
		r.X, r.Y, r.Z = r.X+dx, r.Y+dy, r.Z+dz
		t.Data = r
	case task_requests.ReforgeRequest:
		r.StationX, r.StationY, r.StationZ = r.StationX+dx, r.StationY+dy, r.StationZ+dz
		t.Data = r
	case task_requests.CraftRequest:
		r.WorkbenchX, r.WorkbenchY, r.WorkbenchZ = r.WorkbenchX+dx, r.WorkbenchY+dy, r.WorkbenchZ+dz
		t.Data = r
	case task_requests.EquipRequest:
		r.StorageX, r.StorageY, r.StorageZ = r.StorageX+dx, r.StorageY+dy, r.StorageZ+dz
		t.Data = r
	case task_requests.UnequipRequest:
		r.StorageX, r.StorageY, r.StorageZ = r.StorageX+dx, r.StorageY+dy, r.StorageZ+dz
		t.Data = r
	case *task_requests.SleepRequest:
		r.X, r.Y, r.Z = r.X+dx, r.Y+dy, r.Z+dz
		r.PrevX, r.PrevY, r.PrevZ = r.PrevX+dx, r.PrevY+dy, r.PrevZ+dz
	}
}

// shiftLevelMarks moves the level's own marks (its regions, its stamps'
// footprints, its modules) by (dx, dy, dz) into dst, with its flags, its
// light and its clock: a whole level moved.
func shiftLevelMarks(src, dst *world.Level, dx, dy, dz int) {
	for name, pts := range src.Regions {
		out := make([][3]int, len(pts))
		for i, p := range pts {
			out[i] = [3]int{p[0] + dx, p[1] + dy, p[2] + dz}
		}
		dst.Regions[name] = out
	}
	for _, f := range src.StampFootprints {
		f[0], f[1] = f[0]+dx, f[1]+dy
		if f[4] >= 0 {
			f[4], f[5] = f[4]+dx, f[5]+dy
		}
		dst.StampFootprints = append(dst.StampFootprints, f)
	}
	for _, md := range src.Modules {
		md.X, md.Y, md.Z = md.X+dx, md.Y+dy, md.Z+dz
		md.DoorX, md.DoorY = md.DoorX+dx, md.DoorY+dy
		dst.Modules = append(dst.Modules, md)
	}
	for k, v := range src.Flags {
		dst.Flags[k] = v
	}
	dst.SurfaceZ, dst.AtmosphereZ, dst.SpaceZ = src.SurfaceZ+dz, src.AtmosphereZ+dz, src.SpaceZ+dz
	dst.LightMode, dst.FixedAmbient, dst.RevealAll = src.LightMode, src.FixedAmbient, src.RevealAll
	dst.Hour, dst.Day, dst.Tick = src.Hour, src.Day, src.Tick
}

// enlargedDeck is a claimed ship's deck moved whole into a ship level of the
// standard size (decision 16, the owner: "Yes, record both in the plan"):
// its tiles, what stands on them, its rooms, regions and marks, and the
// orders of the settlements aboard (sts), by one offset, the box of its
// floors centred as Hull.Build centres a hull, each deck kept. A deck
// already the standard size, or deeper than it, is returned as it is.
func enlargedDeck(old *world.Level, sts ...*settlement.Settlement) *world.Level {
	w, h, d := old.GetWidth(), old.GetHeight(), old.GetDepth()
	if w == ship.LevelWidth && h == ship.LevelHeight && d == ship.LevelDepth || w > ship.LevelWidth || h > ship.LevelHeight || d > ship.LevelDepth {
		return old
	}
	x0, y0, x1, y1 := w, h, -1, -1
	for z := 0; z < d; z++ {
		for y := 0; y < h; y++ {
			for x := 0; x < w; x++ {
				if t := old.GetTilePtr(x, y, z); t != nil && !t.Floor.IsEmpty() {
					x0, y0, x1, y1 = min(x0, x), min(y0, y), max(x1, x), max(y1, y)
				}
			}
		}
	}
	if x1 < 0 {
		x0, y0, x1, y1 = 0, 0, w-1, h-1
	}
	dx, dy, _ := standardOffset(x0, y0, 0, x1, y1)
	// The whole old level fits: keep it inside the new one.
	dx, dy = min(max(dx, 0), ship.LevelWidth-w), min(max(dy, 0), ship.LevelHeight-h)
	level := world.NewLevel(ship.LevelWidth, ship.LevelHeight, ship.LevelDepth)
	deckMove{src: old, dst: level, dx: dx, dy: dy,
		x0: 0, y0: 0, z0: 0, x1: w - 1, y1: h - 1, z1: d - 1,
		moves: func(int, int, int) bool { return true },
	}.run()
	shiftLevelMarks(old, level, dx, dy, 0)
	for _, st := range sts {
		shiftTasks(st, dx, dy, 0)
	}
	return level
}
