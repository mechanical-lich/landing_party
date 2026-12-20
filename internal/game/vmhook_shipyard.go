//go:build ebitenginevmguest

package game

import (
	"fmt"
	"strconv"

	"github.com/mechanical-lich/landing_party/internal/components"
	"github.com/mechanical-lich/landing_party/internal/construction"
	"github.com/mechanical-lich/landing_party/internal/factory"
	"github.com/mechanical-lich/landing_party/internal/ship"
	"github.com/mechanical-lich/landing_party/internal/task_requests"
	"github.com/mechanical-lich/landing_party/internal/world"
	"github.com/mechanical-lich/ml-rogue-lib/pkg/rlcomponents"
	"github.com/mechanical-lich/mlge/ecs"
	"github.com/mechanical-lich/mlge/task"
)

// The shipyard's vmtest hooks (getting_a_ship_plan.md, stage 4).

// vmYardTiles are the tiles the last "yard hull" left, by name: "gap" (the
// tile its wall lacks), "helm" (a free floor inside it).
var vmYardTiles = map[string][3]int{}

// vmYard is the "yard" debug command.
//
// "yard <small|medium|large> <dx> <dy>": a shipyard of that size laid out
// with its top-left at the player settlement's centre plus (dx, dy), or
// the first clear ground from there outward, ring by ring, its
// plates laid at once, its console under its bottom-left corner and a
// welding arm beside its top-right one, as built: a script's yard without
// a day of building. The camera centres on it.
//
// "yard hull <id>": a hull stamped on yard id, as built: hull floor in a
// box 9 by 7 tiles from the yard's (2, 1), hull walls round it, an airlock
// in its south wall and a window in its north, its east wall a tile short
// (target yard:gap) and no helm (target yard:helm is a floor inside it).
//
// "yard deck <id>": a second deck stamped over the hull "yard hull" left on
// yard id, as built: hull floor and walls over the same box, joined by
// stairs at the box's (2, 2), and no helm (target yard:helm_up is a floor
// on the upper deck, yard:stairs the stairs on the yard's deck).
//
// "yard spot <small|medium|large>": where a yard of that size may be laid
// near the colony (the first clear ground from its centre plus (4, -18),
// ring by ring), as target yard:spot; nothing is laid.
//
// "yard finish <id>": the hull "yard hull" left closed (its gap walled) and
// a helm stood at yard:helm, as built.
//
// "yard gantry <small|medium|large>": at a station, a gantry yard of that
// size laid over open space against the hull at the spot nearest the
// colony, its plates laid at once (in vacuum), its hatch cut (an airlock)
// and its console on the station's floor beside it, as built. The camera
// centres on it.
func vmYard(s *MainState, f []string) (string, error) {
	if s.level == nil || s.MainSettlement == nil || len(f) < 2 {
		return "", fmt.Errorf("usage: yard <small|medium|large> <dx> <dy> | hull <id> | deck <id> | gantry <size> (needs a site with a settlement)")
	}
	st := s.MainSettlement
	switch f[0] {
	case "deck":
		return vmYardDeck(s, f[1])
	case "spot":
		// Where a yard of that size may be laid near the colony (target
		// yard:spot, its top-left), nothing laid; the camera on it.
		w, h, ok := construction.GetBuildable("shipyard_" + f[1]).YardSize()
		if !ok {
			return "", fmt.Errorf("yard spot: no shipyard %q", f[1])
		}
		for r := 0; r <= 40; r++ {
			for oy := -r; oy <= r; oy++ {
				for ox := -r; ox <= r; ox++ {
					x, y := st.CenterX+4+ox, st.CenterY-18+oy
					if max(absI(ox), absI(oy)) == r && yardClearWhy(s.level, x, y, st.CenterZ, w, h) == "" {
						s.camera.Z = st.CenterZ
						s.camera.CenterOn(x+w/2, y+h/2, st.CenterZ)
						vmYardTiles["spot"] = [3]int{x, y, st.CenterZ}
						return fmt.Sprintf("spot %d,%d,%d", x, y, st.CenterZ), nil
					}
				}
			}
		}
		return "", fmt.Errorf("yard spot: no clear ground within 40 tiles")
	case "finish":
		// The hull "yard hull" left closed and its helm stood, as built.
		gap, helm := vmYardTiles["gap"], vmYardTiles["helm"]
		if _, ok := vmYardTiles["gap"]; !ok {
			return "", fmt.Errorf("yard finish: no hull stamped")
		}
		s.level.SetMiddle(gap[0], gap[1], gap[2], "hull_wall", 0)
		vmPlaceBuilt(s, helmBlueprint, helm[0], helm[1], helm[2], st.Name)
		return fmt.Sprintf("hull finished: wall %d,%d,%d helm %d,%d,%d", gap[0], gap[1], gap[2], helm[0], helm[1], helm[2]), nil
	case "gantry":
		return vmYardGantry(s, f[1])
	}
	if f[0] == "hull" {
		id, err := strconv.Atoi(f[1])
		yd := s.level.YardByID(id)
		if err != nil || yd == nil {
			return "", fmt.Errorf("yard hull: no yard %q", f[1])
		}
		x0, y0, z := yd.X+2, yd.Y+1, yd.Z
		x1, y1 := x0+8, y0+6
		var gap, helm [3]int
		for y := y0; y <= y1; y++ {
			for x := x0; x <= x1; x++ {
				s.level.SetFloor(x, y, z, "hull_floor", world.TileVariantAt("hull_floor", x, y, z))
				edge := x == x0 || x == x1 || y == y0 || y == y1
				switch {
				case !edge:
				case x == x1 && y == y0+3:
					gap = [3]int{x, y, z}
				case x == x0+4 && y == y1:
					if d := vmPlaceBuilt(s, "airlock", x, y, z, st.Name); d != nil {
						// Its builders' door, as a build leaves it.
						dc := d.GetComponent(rlcomponents.Door).(*rlcomponents.DoorComponent)
						dc.OwnedBy = st.Name
						for _, e := range s.level.Entities {
							if components.IsColonyWorker(e, st.Name) && e.HasComponent(rlcomponents.Description) {
								if f := e.GetComponent(rlcomponents.Description).(*rlcomponents.DescriptionComponent).Faction; f != "" {
									dc.OwnedBy = f
								}
								break
							}
						}
					}
				case x == x0+4 && y == y0:
					s.level.SetMiddle(x, y, z, "hull_window", 0)
				default:
					s.level.SetMiddle(x, y, z, "hull_wall", 0)
				}
			}
		}
		helm = [3]int{x0 + 4, y0 + 2, z}
		vmYardTiles["gap"], vmYardTiles["helm"] = gap, helm
		return fmt.Sprintf("hull on yard %d: gap %d,%d,%d helm %d,%d,%d", id, gap[0], gap[1], gap[2], helm[0], helm[1], helm[2]), nil
	}
	if len(f) != 3 {
		return "", fmt.Errorf("usage: yard <small|medium|large> <dx> <dy>")
	}
	kind := "shipyard_" + f[0]
	dx, e1 := strconv.Atoi(f[1])
	dy, e2 := strconv.Atoi(f[2])
	if e1 != nil || e2 != nil {
		return "", fmt.Errorf("usage: yard <small|medium|large> <dx> <dy>")
	}
	w, h, ok := construction.GetBuildable(kind).YardSize()
	if !ok {
		return "", fmt.Errorf("yard: no shipyard %q", kind)
	}
	// The first clear spot from there outward, ring by ring.
	x, y, found := 0, 0, false
	for r := 0; r <= 30 && !found; r++ {
		for oy := -r; oy <= r && !found; oy++ {
			for ox := -r; ox <= r && !found; ox++ {
				if max(absI(ox), absI(oy)) != r {
					continue
				}
				x, y = st.CenterX+dx+ox, st.CenterY+dy+oy
				found = yardClearWhy(s.level, x, y, st.CenterZ, w, h) == ""
			}
		}
	}
	if !found {
		return "", fmt.Errorf("yard: no clear ground within 30 tiles")
	}
	s.camera.Z = st.CenterZ
	if why := s.layYard(kind, x, y); why != "" {
		return "", fmt.Errorf("yard: %s", why)
	}
	yd := s.level.Yards[len(s.level.Yards)-1]
	for _, t := range append([]*task.Task(nil), st.Tasks.GetTasks()...) {
		if yd.In(t.X, t.Y, t.Z) {
			t.Complete()
			st.Tasks.RemoveTask(t)
		}
	}
	for ty := yd.Y; ty < yd.Y+yd.H; ty++ {
		for tx := yd.X; tx < yd.X+yd.W; tx++ {
			s.level.SetFloor(tx, ty, yd.Z, world.YardFloor, yd.FloorVariant(tx, ty))
		}
	}
	vmPlaceBuilt(s, yardConsoleBlueprint, yd.X, yd.Y+yd.H, yd.Z, st.Name)
	vmPlaceBuilt(s, weldingArmBlueprint, yd.X+yd.W, yd.Y, yd.Z, st.Name)
	s.camera.CenterOn(yd.X+yd.W/2, yd.Y+yd.H/2, yd.Z)
	return fmt.Sprintf("yard %d: %d,%d,%d %dx%d", yd.ID, yd.X, yd.Y, yd.Z, yd.W, yd.H), nil
}

// vmPlaceBuilt stands blueprint at (x, y, z), as settlement name's build
// would leave it.
func vmPlaceBuilt(s *MainState, bp string, x, y, z int, name string) *ecs.Entity {
	e, err := factory.Create(bp, x, y, z)
	if err != nil {
		return nil
	}
	components.MarkBuilt(e, name)
	s.level.AddEntity(e)
	return e
}

// vmShipyards is the state's "shipyard": each yard on the level and what
// stands on it against the criteria; nil on a level with none.
func vmShipyards(s *MainState) any {
	if s.level == nil || len(s.level.Yards) == 0 {
		return nil
	}
	var yards []any
	for _, yd := range s.level.Yards {
		r := checkYard(s.level, yd)
		yards = append(yards, map[string]any{
			"id": yd.ID, "size": yd.Size, "x": yd.X, "y": yd.Y, "z": yd.Z, "w": yd.W, "h": yd.H,
			"unlaid": r.Unlaid, "pieces": r.Pieces, "inside": r.Inside, "open": len(r.Open), "helms": r.Helms,
			"decks": len(r.Decks), "unjoined": len(r.Unjoined), "column": r.Top + 1, "gantry": yd.Gantry,
			"view_deck": s.camera.Z - yd.Z, // the camera's deck in the yard's column (0: the yard's own)
			"problems":  vmList(r.problems()),
		})
	}
	return map[string]any{"yards": yards}
}

// vmYardDeck is "yard deck <id>".
func vmYardDeck(s *MainState, arg string) (string, error) {
	id, err := strconv.Atoi(arg)
	yd := s.level.YardByID(id)
	if err != nil || yd == nil {
		return "", fmt.Errorf("yard deck: no yard %q", arg)
	}
	x0, y0, z := yd.X+2, yd.Y+1, yd.Z+1
	x1, y1 := x0+8, y0+6
	if z > yd.Top(s.level.GetDepth()) {
		return "", fmt.Errorf("yard deck: no deck over yard %d", id)
	}
	for y := y0; y <= y1; y++ {
		for x := x0; x <= x1; x++ {
			s.level.SetFloor(x, y, z, "hull_floor", world.TileVariantAt("hull_floor", x, y, z))
			if x == x0 || x == x1 || y == y0 || y == y1 {
				s.level.SetMiddle(x, y, z, "hull_wall", 0)
			} else {
				s.level.ClearMiddle(x, y, z)
			}
		}
	}
	sx, sy := x0+2, y0+2
	s.level.SetMiddle(sx, sy, yd.Z, "stairs_up", 0)
	s.level.SetMiddle(sx, sy, z, "stairs_down", 0)
	vmYardTiles["helm_up"] = [3]int{x0 + 5, y0 + 3, z}
	vmYardTiles["stairs"] = [3]int{sx, sy, yd.Z}
	return fmt.Sprintf("deck over yard %d: stairs %d,%d,%d helm_up %d,%d,%d", id, sx, sy, yd.Z, x0+5, y0+3, z), nil
}

// vmYardGantry is "yard gantry <size>".
func vmYardGantry(s *MainState, size string) (string, error) {
	st := s.MainSettlement
	kind := "shipyard_" + size
	w, h, ok := construction.GetBuildable(kind).YardSize()
	if !ok {
		return "", fmt.Errorf("yard gantry: no shipyard %q", kind)
	}
	z := st.CenterZ
	x, y, found := 0, 0, false
	var spot yardSpot
	limit := max(s.level.GetWidth(), s.level.GetHeight())
	for r := 0; r <= limit && !found; r++ {
		for oy := -r; oy <= r && !found; oy++ {
			for ox := -r; ox <= r && !found; ox++ {
				if max(absI(ox), absI(oy)) != r {
					continue
				}
				x, y = st.CenterX+ox, st.CenterY+oy
				spot = yardSpotAt(s.level, x, y, z, w, h)
				found = spot.why == "" && spot.gantry
			}
		}
	}
	if !found {
		return "", fmt.Errorf("yard gantry: no gantry spot on this level")
	}
	s.camera.Z = z
	if why := s.layYard(kind, x, y); why != "" {
		return "", fmt.Errorf("yard gantry: %s", why)
	}
	yd := s.level.Yards[len(s.level.Yards)-1]
	for _, t := range append([]*task.Task(nil), st.Tasks.GetTasks()...) {
		if br, ok := t.Data.(task_requests.BuildRequest); ok && (yd.In(t.X, t.Y, t.Z) || br.Type == gantryHatch) {
			t.Complete()
			st.Tasks.RemoveTask(t)
		}
	}
	for ty := yd.Y; ty < yd.Y+yd.H; ty++ {
		for tx := yd.X; tx < yd.X+yd.W; tx++ {
			s.level.SetFloor(tx, ty, z, world.YardFloor, yd.FloorVariant(tx, ty)) // over vacuum: still open to space
		}
	}
	hatch := "none"
	if spot.hatch != nil {
		hx, hy := spot.hatch[0], spot.hatch[1]
		s.level.ClearMiddle(hx, hy, z)
		s.level.SetFloor(hx, hy, z, "hull_floor", 0)
		vmPlaceBuilt(s, "airlock", hx, hy, z, st.Name)
		hatch = fmt.Sprintf("%d,%d,%d", hx, hy, z)
	}
	// The console on the station's floor beside the yard, within its reach.
	reach := ship.Shipyard().ConsoleReach
	placed := false
	for r := 1; r <= reach && !placed; r++ {
		for ty := yd.Y - r; ty < yd.Y+yd.H+r && !placed; ty++ {
			for tx := yd.X - r; tx < yd.X+yd.W+r && !placed; tx++ {
				if yd.In(tx, ty, z) || !standable(s.level, tx, ty, z) || builtOn(s.level, tx, ty, z) || doorAt(s.level, tx, ty, z) || s.level.GetSolidEntityAt(tx, ty, z) != nil {
					continue
				}
				vmPlaceBuilt(s, yardConsoleBlueprint, tx, ty, z, st.Name)
				placed = true
			}
		}
	}
	if !placed {
		return "", fmt.Errorf("yard gantry: no floor for the console within %d tiles", reach)
	}
	s.camera.CenterOn(yd.X+yd.W/2, yd.Y+yd.H/2, yd.Z)
	return fmt.Sprintf("gantry yard %d: %d,%d,%d %dx%d hatch %s", yd.ID, yd.X, yd.Y, yd.Z, yd.W, yd.H, hatch), nil
}
