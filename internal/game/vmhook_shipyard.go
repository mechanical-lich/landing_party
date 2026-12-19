//go:build ebitenginevmguest

package game

import (
	"fmt"
	"strconv"

	"github.com/mechanical-lich/landing_party/internal/components"
	"github.com/mechanical-lich/landing_party/internal/construction"
	"github.com/mechanical-lich/landing_party/internal/factory"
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
func vmYard(s *MainState, f []string) (string, error) {
	if s.level == nil || s.MainSettlement == nil || len(f) < 2 {
		return "", fmt.Errorf("usage: yard <small|medium|large> <dx> <dy> | hull <id> (needs a site with a settlement)")
	}
	st := s.MainSettlement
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
			"problems": vmList(r.problems()),
		})
	}
	return map[string]any{"yards": yards}
}
