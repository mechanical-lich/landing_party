//go:build ebitenginevmguest

package game

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/mechanical-lich/landing_party/internal/components"
	"github.com/mechanical-lich/landing_party/internal/factory"
	fspath "github.com/mechanical-lich/landing_party/internal/path"
	"github.com/mechanical-lich/landing_party/internal/skills"
	"github.com/mechanical-lich/landing_party/internal/task_requests"
	"github.com/mechanical-lich/landing_party/internal/world"
	"github.com/mechanical-lich/ml-rogue-lib/pkg/rlcomponents"
	"github.com/mechanical-lich/mlge/ecs"
	"github.com/mechanical-lich/mlge/state"
)

// The radiation vmtest hooks (radiation_avoidance_plan.md). Offsets are
// from the anchor: where the level's first colonist of the player stood
// when "radiation anchor" ran.

var (
	vmRadAnchor [3]int
	vmRadWalks  = map[int]map[string]any{}
	vmRadItem   *ecs.Entity
)

// vmRadCrew is the player's people on the level, in level order.
func vmRadCrew(s *MainState) []*ecs.Entity {
	var out []*ecs.Entity
	for _, e := range s.level.Entities {
		if components.IsColonyWorker(e, s.colonyName()) && !e.HasComponent(rlcomponents.Dead) {
			out = append(out, e)
		}
	}
	return out
}

// vmRadiationDebug is "radiation <sub>":
//
//	anchor                        the first colonist's tile becomes the anchor
//	strip                         every colonist's worn gear off
//	suit <n>                      a radiation helmet on colonist n
//	patch <dx0> <dy0> <dx1> <dy1> <r>   radiation r on the box
//	walk <n> <dx> <dy>            colonist n sent there (a Move); its route
//	                              is noted in the state (radiation.walks.n)
//	drop <blueprint> <dx> <dy>    an item there, focused for a click
func vmRadiationDebug(cur state.StateInterface, rest string) (string, error) {
	s, ok := cur.(*MainState)
	if !ok || s.level == nil {
		return "", fmt.Errorf("radiation: needs a level on screen")
	}
	f := strings.Fields(rest)
	if len(f) == 0 {
		return "", fmt.Errorf("usage: radiation anchor|strip|suit|patch|walk|drop")
	}
	nums := func(from int) ([]int, error) {
		var out []int
		for _, v := range f[from:] {
			n, err := strconv.Atoi(v)
			if err != nil {
				return nil, fmt.Errorf("radiation %s: %q is no number", f[0], v)
			}
			out = append(out, n)
		}
		return out, nil
	}
	crew := vmRadCrew(s)
	at := func(i int) (*ecs.Entity, error) {
		if i < 0 || i >= len(crew) {
			return nil, fmt.Errorf("radiation: no colonist %d (%d here)", i, len(crew))
		}
		return crew[i], nil
	}
	a := vmRadAnchor
	switch f[0] {
	case "anchor":
		if len(crew) == 0 {
			return "", fmt.Errorf("radiation anchor: nobody here")
		}
		x, y, z, _ := entityXYZ(crew[0])
		vmRadAnchor = [3]int{x, y, z}
		return fmt.Sprintf("anchor %d,%d,%d", x, y, z), nil
	case "strip":
		for _, e := range crew {
			if inv, ok := e.GetComponent(rlcomponents.Inventory).(*rlcomponents.InventoryComponent); ok {
				inv.Head, inv.Torso, inv.Legs, inv.Feet = nil, nil, nil, nil
			}
		}
		return fmt.Sprintf("%d stripped", len(crew)), nil
	case "suit":
		n, err := nums(1)
		if err != nil || len(n) != 1 {
			return "", fmt.Errorf("usage: radiation suit <n>")
		}
		e, err := at(n[0])
		if err != nil {
			return "", err
		}
		helmet, err := factory.Create("radiation_head", 0, 0, 0)
		if err != nil {
			return "", err
		}
		e.GetComponent(rlcomponents.Inventory).(*rlcomponents.InventoryComponent).Head = helmet
		return "suited", nil
	case "patch":
		n, err := nums(1)
		if err != nil || len(n) != 5 {
			return "", fmt.Errorf("usage: radiation patch <dx0> <dy0> <dx1> <dy1> <r>")
		}
		c := 0
		for y := a[1] + n[1]; y <= a[1]+n[3]; y++ {
			for x := a[0] + n[0]; x <= a[0]+n[2]; x++ {
				if t := s.level.GetTilePtr(x, y, a[2]); t != nil {
					t.Radiation = uint8(n[4])
					c++
				}
			}
		}
		return fmt.Sprintf("%d tiles at %d", c, n[4]), nil
	case "walk":
		n, err := nums(1)
		if err != nil || len(n) != 3 {
			return "", fmt.Errorf("usage: radiation walk <n> <dx> <dy>")
		}
		e, err := at(n[0])
		if err != nil {
			return "", err
		}
		tx, ty := a[0]+n[1], a[1]+n[2]
		x, y, z, _ := entityXYZ(e)
		from, to := s.level.GetTilePtr(x, y, z), s.level.GetTilePtr(tx, ty, a[2])
		if from == nil || to == nil {
			return "", fmt.Errorf("radiation walk: off the map")
		}
		fspath.ResetFrameCounter()
		steps := fspath.GetPossiblePathForEntity(s.level, e, from, to, nil)
		rad := 0
		for _, id := range steps {
			if s.level.GetTilePtrIndex(id).Radiation > 0 {
				rad++
			}
		}
		vmRadWalks[n[0]] = map[string]any{"len": len(steps), "radiated": rad, "protected": skills.RadiationProtected(e)}
		if orderMove(e, tx, ty, a[2]) == nil {
			return "", fmt.Errorf("radiation walk: the move was refused")
		}
		return fmt.Sprintf("route %d steps, %d radiated", len(steps), rad), nil
	case "drop":
		if len(f) != 4 {
			return "", fmt.Errorf("usage: radiation drop <blueprint> <dx> <dy>")
		}
		n, err := nums(2)
		if err != nil {
			return "", err
		}
		it, err := factory.Create(f[1], a[0]+n[0], a[1]+n[1], a[2])
		if err != nil {
			return "", err
		}
		s.level.AddEntity(it)
		vmRadItem, vmFocused = it, it
		s.camera.CenterOn(a[0]+n[0], a[1]+n[1], a[2])
		return fmt.Sprintf("%s at %d,%d", f[1], a[0]+n[0], a[1]+n[1]), nil
	}
	return "", fmt.Errorf("radiation: unknown %q", f[0])
}

// vmRadiationState is the radiation script's view: each colonist's
// protection and offset from the anchor, the walks' routes, the open fetch
// orders (and how many the player gave), and whether the dropped item still
// lies on the ground.
func vmRadiationState(s *MainState) map[string]any {
	if s.level == nil {
		return nil
	}
	out := map[string]any{}
	var crew []any
	for _, e := range vmRadCrew(s) {
		x, y, _, _ := entityXYZ(e)
		crew = append(crew, map[string]any{"protected": skills.RadiationProtected(e), "dx": x - vmRadAnchor[0], "dy": y - vmRadAnchor[1]})
	}
	out["crew"] = crew
	walks := map[string]any{}
	for i, w := range vmRadWalks {
		walks[strconv.Itoa(i)] = w
	}
	out["walks"] = walks
	fetch, ordered := 0, 0
	if st := s.MainSettlement; st != nil {
		for _, t := range st.Tasks.GetTasks() {
			if t.Completed || t.Action != task_requests.RetrieveAction {
				continue
			}
			fetch++
			if st.Ordered(t) {
				ordered++
			}
		}
	}
	out["fetch_tasks"], out["ordered_fetch"] = fetch, ordered
	onGround := false
	if vmRadItem != nil {
		if x, y, z, ok := entityXYZ(vmRadItem); ok {
			var here []*ecs.Entity
			s.level.GetEntitiesAt(x, y, z, &here)
			for _, h := range here {
				onGround = onGround || h == vmRadItem
			}
			out["item_radiation"] = int(world.RadiatedTarget(s.level, x, y, z))
		}
	}
	out["item_on_ground"] = onGround
	out["hint"] = s.contextBody
	return out
}
