package game

import (
	"fmt"
	"log"
	"math"
	"math/rand"
	"os"
	"path/filepath"

	"github.com/mechanical-lich/landing_party/internal/components"
	"github.com/mechanical-lich/landing_party/internal/derelict"
	"github.com/mechanical-lich/landing_party/internal/factory"
	"github.com/mechanical-lich/landing_party/internal/generation"
	"github.com/mechanical-lich/landing_party/internal/lore"
	"github.com/mechanical-lich/landing_party/internal/world"
	"github.com/mechanical-lich/mechanical-basic/pkg/basic"
	"github.com/mechanical-lich/ml-rogue-lib/pkg/rlcomponents"
	"github.com/mechanical-lich/mlge/ecs"
	"github.com/mechanical-lich/mlge/message"
)

type setupContext struct {
	Level *world.Level

	// rng is the seed-derived source every registered script function draws
	// from, so setup/structure placement reproduces from the location seed.
	// Never nil — each entry point (RunSetupScripts, RunStructureScript*,
	// quest fixtures) supplies one.
	rng *rand.Rand

	// seed is the seed the top-level stamp was made with (0 for a setup
	// script): a wreck's look is rolled from it and its rect, never from rng
	// (derelicts_corruption_plan.md, stage 1).
	seed int64

	// paramStack holds one frame per active gen_structure call. set_param/
	// get_param operate on the top frame; gen_structure pushes a copy of the
	// caller's frame so seeded params flow down without children leaking up.
	paramStack []map[string]any

	// genDepth guards against runaway recursion (a structure that calls
	// itself, directly or via a cycle).
	genDepth int

	// mirrors holds one frame of reflections per active gen_structure call
	// (the builtin mirror; setup_mirror.go).
	mirrors [][]mirrorFlip

	// bindTarget, when set, lets mark_quest_target push the script-chosen NPC
	// name back into the campaign quest. nil for plain setup scripts.
	bindTarget func(questID, npc string)
}

const maxGenDepth = 8

func (c *setupContext) topParams() map[string]any {
	if len(c.paramStack) == 0 {
		c.paramStack = append(c.paramStack, map[string]any{})
	}
	return c.paramStack[len(c.paramStack)-1]
}

func (c *setupContext) pushParamsCopy() {
	src := c.topParams()
	dst := make(map[string]any, len(src))
	for k, v := range src {
		dst[k] = v
	}
	c.paramStack = append(c.paramStack, dst)
}

func (c *setupContext) popParams() {
	if len(c.paramStack) > 0 {
		c.paramStack = c.paramStack[:len(c.paramStack)-1]
	}
}

// structScriptCache memoizes structure script source by name so repeated
// stamping reads each file once (the interpreter still re-parses per call —
// fresh interp per invocation — but file I/O is amortized).
var structScriptCache = map[string]string{}

// runGenStructure resolves name → data/scripts/structures/<name>.basic, builds
// a fresh interpreter with the full builtin set (including gen_structure
// itself, so structures compose), and calls its generate(x,y,w,h) entrypoint.
func runGenStructure(ctx *setupContext, name string, x, y, w, h int) error {
	if ctx.genDepth >= maxGenDepth {
		return fmt.Errorf("gen_structure %q: max recursion depth %d exceeded", name, maxGenDepth)
	}
	code, ok := structScriptCache[name]
	if !ok {
		path := filepath.Join("data", "scripts", "structures", name+".basic")
		b, err := os.ReadFile(path)
		if err != nil {
			return fmt.Errorf("gen_structure %q: %w", name, err)
		}
		code = string(b)
		structScriptCache[name] = code
	}
	interp := basic.NewMechanicalBasic()
	registerSetupFuncs(interp, ctx)
	if err := interp.Load(code); err != nil {
		return fmt.Errorf("gen_structure %q load: %w", name, err)
	}
	if !interp.HasFunction("generate") {
		return fmt.Errorf("gen_structure %q: missing function generate(x,y,w,h)", name)
	}
	ctx.pushParamsCopy()
	ctx.mirrors = append(ctx.mirrors, nil)
	ctx.genDepth++
	_, err := interp.Call("generate", float64(x), float64(y), float64(w), float64(h))
	ctx.genDepth--
	ctx.mirrors = ctx.mirrors[:len(ctx.mirrors)-1]
	ctx.popParams()
	if err != nil {
		return fmt.Errorf("gen_structure %q: %w", name, err)
	}
	return nil
}

// ClearStructureScriptCache drops cached structure-script source. Tools that
// edit and reload a script while running (e.g. structure-viewer) call this
// between stamps so changes on disk take effect.
func ClearStructureScriptCache() {
	structScriptCache = map[string]string{}
}

// RunStructureScript stamps a named structure script onto level at (x,y) with
// the given width and height. Used by tools (e.g. structure-viewer) that want
// to invoke the same script dispatch the runtime generator uses, without a
// surrounding scenario / quest context. seed makes the script's randomness
// reproducible.
func RunStructureScript(level *world.Level, name string, x, y, w, h int, seed int64) error {
	return RunStructureScriptWithParams(level, name, x, y, w, h, nil, seed)
}

// RunStructureScriptWithParams is like RunStructureScript but seeds the
// top param frame with the given key/value pairs so the script can read them
// via get_param(...). Mirrors the way the runtime dispatcher seeds quest_id
// before calling runGenStructure.
func RunStructureScriptWithParams(level *world.Level, name string, x, y, w, h int, params map[string]any, seed int64) error {
	ctx := &setupContext{Level: level, rng: rand.New(rand.NewSource(seed)), seed: seed}
	if len(params) > 0 {
		top := ctx.topParams()
		for k, val := range params {
			top[k] = val
		}
	}
	return runGenStructure(ctx, name, x, y, w, h)
}

// RunSetupScripts executes each .basic file listed in the scenario's
// setup_scripts. Each script must define function on_setup(). All scripts share
// one seed-derived RNG so a given location's setup phase reproduces exactly.
func RunSetupScripts(scripts []string, level *world.Level, seed int64) {
	rng := rand.New(rand.NewSource(seed))
	for _, path := range scripts {
		if err := runSetupScript(path, level, rng); err != nil {
			log.Printf("setup script %s: %v", path, err)
		}
	}
}

func runSetupScript(path string, level *world.Level, rng *rand.Rand) error {
	code, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("read: %w", err)
	}
	ctx := &setupContext{Level: level, rng: rng}
	interp := basic.NewMechanicalBasic()
	registerSetupFuncs(interp, ctx)
	if err := interp.Load(string(code)); err != nil {
		return fmt.Errorf("load: %w", err)
	}
	if !interp.HasFunction("on_setup") {
		return fmt.Errorf("missing on_setup function")
	}
	_, err = interp.Call("on_setup")
	return err
}

func registerSetupFuncs(interp *basic.MechBasic, ctx *setupContext) {
	level := ctx.Level
	reg := func(name string, fn func(args ...any) (any, error)) {
		registerMirrored(interp, ctx, name, fn)
	}
	registerMirror(interp, ctx)

	reg("get_z_count", func(args ...any) (any, error) {
		return float64(level.GetDepth()), nil
	})
	reg("get_width", func(args ...any) (any, error) {
		return float64(level.GetWidth()), nil
	})
	reg("get_height", func(args ...any) (any, error) {
		return float64(level.GetHeight()), nil
	})

	reg("set_tile", func(args ...any) (any, error) {
		if len(args) < 4 {
			return nil, nil
		}
		x := int(toSetupFloat(args[0]))
		y := int(toSetupFloat(args[1]))
		z := int(toSetupFloat(args[2]))
		tileName := fmt.Sprint(args[3])
		tI := level.GetTileAt(x, y, z)
		if tI == nil {
			return nil, nil
		}
		t := tI.(*world.Tile)
		world.SetTileTypeAndVariant(t, tileName, world.TileVariantAt(tileName, x, y, z))
		return nil, nil
	})

	reg("get_tile_type", func(args ...any) (any, error) {
		if len(args) < 3 {
			return "", nil
		}
		x := int(toSetupFloat(args[0]))
		y := int(toSetupFloat(args[1]))
		z := int(toSetupFloat(args[2]))
		tI := level.GetTileAt(x, y, z)
		if tI == nil {
			return "", nil
		}
		t := tI.(*world.Tile)
		// Prefer Middle (walls/ore), then Floor (ground), else empty.
		slot := t.Middle
		if slot.IsEmpty() {
			slot = t.Floor
		}
		if slot.IsEmpty() {
			return "", nil
		}
		return world.TileIndexToName[slot.Type], nil
	})

	reg("spawn_entity", func(args ...any) (any, error) {
		if len(args) < 4 {
			return nil, nil
		}
		bp := fmt.Sprint(args[0])
		x := int(toSetupFloat(args[1]))
		y := int(toSetupFloat(args[2]))
		z := int(toSetupFloat(args[3]))
		e, err := factory.Create(bp, x, y, z)
		if err != nil {
			return nil, nil
		}
		level.AddEntity(e)
		return nil, nil
	})

	// spawn_entity_owned(blueprint, x, y, z, owner) — like spawn_entity but sets
	// OwnedBy on Door, Storage, and Workbench components.
	reg("spawn_entity_owned", func(args ...any) (any, error) {
		if len(args) < 5 {
			return nil, nil
		}
		bp := fmt.Sprint(args[0])
		x := int(toSetupFloat(args[1]))
		y := int(toSetupFloat(args[2]))
		z := int(toSetupFloat(args[3]))
		owner := fmt.Sprint(args[4])
		e, err := factory.Create(bp, x, y, z)
		if err != nil {
			return nil, nil
		}
		if e.HasComponent(rlcomponents.Door) {
			e.GetComponent(rlcomponents.Door).(*rlcomponents.DoorComponent).OwnedBy = owner
			// Door must sit in a walkable cell: floor underneath, nothing
			// blocking the middle. Clear the wall that carve_room stamped.
			level.SetFloor(x, y, z, "hull_floor", world.TileVariantAt("hull_floor", x, y, z))
			level.ClearMiddle(x, y, z)
		}
		if e.HasComponent(components.Storage) {
			e.GetComponent(components.Storage).(*components.StorageComponent).OwnedBy = owner
		}

		level.AddEntity(e)
		return nil, nil
	})

	// set_ai_var(x, y, z, name, value) — set a scripted-AI variable on the
	// creature standing at the tile (the gate vault's guards: hostility 10,
	// so every one defends the vault). Returns 1 when one was set.
	reg("set_ai_var", func(args ...any) (any, error) {
		if len(args) < 5 {
			return float64(0), nil
		}
		x, y, z := int(toSetupFloat(args[0])), int(toSetupFloat(args[1])), int(toSetupFloat(args[2]))
		e := level.GetSolidEntityAt(x, y, z)
		if e == nil || !e.HasComponent(components.ScriptedAI) {
			return float64(0), nil
		}
		ai := e.GetComponent(components.ScriptedAI).(*components.ScriptedAIComponent)
		if ai.Vars == nil {
			ai.Vars = map[string]any{}
		}
		ai.Vars[fmt.Sprint(args[3])] = args[4]
		return float64(1), nil
	})

	// spawn_entity_named(blueprint, x, y, z, name) — spawn and set its display
	// name. For guards / flavor NPCs a structure wants to customize.
	reg("spawn_entity_named", func(args ...any) (any, error) {
		if len(args) < 5 {
			return float64(0), nil
		}
		bp := fmt.Sprint(args[0])
		x := int(toSetupFloat(args[1]))
		y := int(toSetupFloat(args[2]))
		z := int(toSetupFloat(args[3]))
		name := fmt.Sprint(args[4])
		e, err := factory.Create(bp, x, y, z)
		if err != nil {
			return float64(0), nil
		}
		if name != "" {
			if e.HasComponent(rlcomponents.Description) {
				e.GetComponent(rlcomponents.Description).(*rlcomponents.DescriptionComponent).Name = name
			} else {
				e.AddComponent(&rlcomponents.DescriptionComponent{Name: name})
			}
		}
		level.AddEntity(e)
		return float64(1), nil
	})

	// add_epithet(x, y, z) — decorate the name of the entity at (x,y,z) with a
	// random epithet, e.g. "Warden of the Sealed Bunker the Destroyer". Call
	// before mark_quest_target so the quest title adopts the boss name.
	reg("add_epithet", func(args ...any) (any, error) {
		if len(args) < 3 {
			return float64(0), nil
		}
		x := int(toSetupFloat(args[0]))
		y := int(toSetupFloat(args[1]))
		z := int(toSetupFloat(args[2]))
		e := level.GetEntityAt(x, y, z)
		if e == nil {
			log.Printf("add_epithet: no entity at [%d,%d,%d]", x, y, z)
			return float64(0), nil
		}
		if e.HasComponent(rlcomponents.Description) {
			dc := e.GetComponent(rlcomponents.Description).(*rlcomponents.DescriptionComponent)
			dc.Name = lore.NameWithEpithet(dc.Name)
		} else {
			e.AddComponent(&rlcomponents.DescriptionComponent{Name: lore.NameWithEpithet("")})
		}
		return float64(1), nil
	})

	// mark_quest_target(x, y, z) — designate the entity already standing at
	// (x,y,z) as this structure's quest target. Tags it with the param
	// "quest_id" so target_killed fires, and feeds its display name back into
	// the campaign so the quest title adopts the script-chosen name.
	reg("mark_quest_target", func(args ...any) (any, error) {
		if len(args) < 3 {
			return float64(0), nil
		}
		x := int(toSetupFloat(args[0]))
		y := int(toSetupFloat(args[1]))
		z := int(toSetupFloat(args[2]))
		e := level.GetEntityAt(x, y, z)
		if e == nil {
			log.Printf("mark_quest_target: no entity at [%d,%d,%d]", x, y, z)
			return float64(0), nil
		}
		qid := ""
		if v, ok := ctx.topParams()["quest_id"]; ok {
			qid = fmt.Sprint(v)
		}
		if qid == "" {
			return float64(0), nil
		}
		e.AddComponent(&components.QuestTargetComponent{QuestID: qid})
		npc := ""
		if e.HasComponent(rlcomponents.Description) {
			npc = e.GetComponent(rlcomponents.Description).(*rlcomponents.DescriptionComponent).Name
		}
		if ctx.bindTarget != nil {
			ctx.bindTarget(qid, npc)
		}
		return float64(1), nil
	})

	var lastOpenX, lastOpenY, lastOpenZ int
	reg("find_open_tile", func(args ...any) (any, error) {
		if len(args) < 1 {
			return float64(0), nil
		}
		z := int(toSetupFloat(args[0]))
		w := level.GetWidth()
		h := level.GetHeight()
		for attempt := 0; attempt < 200; attempt++ {
			x := ctx.rng.Intn(w)
			y := ctx.rng.Intn(h)
			tI := level.GetTileAt(x, y, z)
			if tI == nil {
				continue
			}
			t := tI.(*world.Tile)
			if !t.IsSolid() && !t.IsWater() && level.GetEntityAt(x, y, z) == nil {
				lastOpenX = x
				lastOpenY = y
				return float64(1), nil
			}
		}
		return float64(0), nil
	})
	// find_open_tile_near(x, y, z, radius) is find_open_tile within radius tiles
	// of (x, y): how a threat grows from a history origin.
	reg("find_open_tile_near", func(args ...any) (any, error) {
		if len(args) < 4 {
			return float64(0), nil
		}
		cx, cy := int(toSetupFloat(args[0])), int(toSetupFloat(args[1]))
		z, r := int(toSetupFloat(args[2])), int(toSetupFloat(args[3]))
		if r < 1 {
			r = 1
		}
		for attempt := 0; attempt < 200; attempt++ {
			x := cx + ctx.rng.Intn(2*r+1) - r
			y := cy + ctx.rng.Intn(2*r+1) - r
			if (x-cx)*(x-cx)+(y-cy)*(y-cy) > r*r {
				continue
			}
			tI := level.GetTileAt(x, y, z)
			if tI == nil {
				continue
			}
			t := tI.(*world.Tile)
			if !t.IsSolid() && !t.IsWater() && level.GetEntityAt(x, y, z) == nil {
				lastOpenX = x
				lastOpenY = y
				return float64(1), nil
			}
		}
		return float64(0), nil
	})
	// find_open_tile_any_z() is find_open_tile on a random level of the map
	// (every deck of a station); get_open_z reads the level it found.
	reg("find_open_tile_any_z", func(args ...any) (any, error) {
		w, h, depth := level.GetWidth(), level.GetHeight(), level.GetDepth()
		for attempt := 0; attempt < 400; attempt++ {
			x, y, z := ctx.rng.Intn(w), ctx.rng.Intn(h), ctx.rng.Intn(depth)
			tI := level.GetTileAt(x, y, z)
			if tI == nil {
				continue
			}
			t := tI.(*world.Tile)
			if !t.IsSolid() && !t.IsWater() && !world.IsSpaceTile(t) && level.GetEntityAt(x, y, z) == nil {
				lastOpenX, lastOpenY, lastOpenZ = x, y, z
				return float64(1), nil
			}
		}
		return float64(0), nil
	})
	reg("get_open_z", func(args ...any) (any, error) {
		return float64(lastOpenZ), nil
	})
	reg("get_open_x", func(args ...any) (any, error) {
		return float64(lastOpenX), nil
	})
	reg("get_open_y", func(args ...any) (any, error) {
		return float64(lastOpenY), nil
	})

	reg("set_flag", func(args ...any) (any, error) {
		if len(args) < 2 {
			return nil, nil
		}
		level.Flags[fmt.Sprint(args[0])] = args[1]
		return nil, nil
	})
	// get_flag_or(key, default) is get_flag with a value for a flag the level
	// does not have (a lore flag on a site with no history).
	reg("get_flag_or", func(args ...any) (any, error) {
		if len(args) < 2 {
			return nil, nil
		}
		if v, ok := level.Flags[fmt.Sprint(args[0])]; ok && v != nil {
			return v, nil
		}
		return args[1], nil
	})

	reg("get_flag", func(args ...any) (any, error) {
		if len(args) < 1 {
			return nil, nil
		}
		return level.Flags[fmt.Sprint(args[0])], nil
	})

	// debug_log(text) writes to the developer log, not the player's.
	reg("debug_log", func(args ...any) (any, error) {
		if len(args) > 0 {
			log.Printf("[script] %v", args[0])
		}
		return nil, nil
	})
	reg("add_message", func(args ...any) (any, error) {
		if len(args) < 1 {
			return nil, nil
		}
		message.PostMessage("world", fmt.Sprint(args[0]))
		return nil, nil
	})

	reg("num_to_str", func(args ...any) (any, error) {
		if len(args) < 1 {
			return "", nil
		}
		return fmt.Sprint(args[0]), nil
	})
	reg("chr", func(args ...any) (any, error) {
		if len(args) < 1 {
			return "", nil
		}
		return string(rune(int(toSetupFloat(args[0])))), nil
	})
	reg("rnd_int", func(args ...any) (any, error) {
		if len(args) < 1 {
			return float64(0), nil
		}
		n := int(toSetupFloat(args[0]))
		if n <= 0 {
			return float64(0), nil
		}
		return float64(ctx.rng.Intn(n)), nil
	})
	reg("dist", func(args ...any) (any, error) {
		if len(args) < 4 {
			return float64(0), nil
		}
		dx := toSetupFloat(args[0]) - toSetupFloat(args[2])
		dy := toSetupFloat(args[1]) - toSetupFloat(args[3])
		return math.Sqrt(dx*dx + dy*dy), nil
	})

	// set_radiation(x, y, z, level) — set a single tile's radiation (0..255).
	reg("set_radiation", func(args ...any) (any, error) {
		if len(args) < 4 {
			return nil, nil
		}
		x := int(toSetupFloat(args[0]))
		y := int(toSetupFloat(args[1]))
		z := int(toSetupFloat(args[2]))
		lv := int(toSetupFloat(args[3]))
		if lv < 0 {
			lv = 0
		} else if lv > 255 {
			lv = 255
		}
		t := level.GetTilePtr(x, y, z)
		if t == nil {
			return nil, nil
		}
		t.Radiation = uint8(lv)
		return nil, nil
	})

	// place_radiation_blob(cx, cy, z, radius, peak) — circular blob with linear
	// falloff from `peak` at the center to 0 at the edge. Existing radiation
	// is preserved if higher (blobs add, never reduce).
	reg("place_radiation_blob", func(args ...any) (any, error) {
		if len(args) < 5 {
			return nil, nil
		}
		cx := int(toSetupFloat(args[0]))
		cy := int(toSetupFloat(args[1]))
		z := int(toSetupFloat(args[2]))
		r := int(toSetupFloat(args[3]))
		peak := int(toSetupFloat(args[4]))
		if r < 1 || peak <= 0 {
			return nil, nil
		}
		if peak > 255 {
			peak = 255
		}
		for dy := -r; dy <= r; dy++ {
			for dx := -r; dx <= r; dx++ {
				dist2 := dx*dx + dy*dy
				if dist2 > r*r {
					continue
				}
				t := level.GetTilePtr(cx+dx, cy+dy, z)
				if t == nil {
					continue
				}
				dist := math.Sqrt(float64(dist2))
				falloff := 1.0 - dist/float64(r)
				lv := int(float64(peak) * falloff)
				if lv > int(t.Radiation) {
					t.Radiation = uint8(lv)
				}
			}
		}
		return nil, nil
	})

	// scatter_radiation(count, max_radius, peak) — drop `count` random blobs
	// across the current Z level. Convenience wrapper that the scenario can
	// call once instead of looping in script. Each blob also seeds 1–3
	// radioactive_ore tiles near its centre to represent the leak's source.
	reg("scatter_radiation", func(args ...any) (any, error) {
		if len(args) < 3 {
			return nil, nil
		}
		count := int(toSetupFloat(args[0]))
		maxR := int(toSetupFloat(args[1]))
		peak := int(toSetupFloat(args[2]))
		if count <= 0 || maxR < 1 || peak <= 0 {
			return nil, nil
		}
		if peak > 255 {
			peak = 255
		}
		w, h, depth := level.GetWidth(), level.GetHeight(), level.GetDepth()
		for i := 0; i < count; i++ {
			cx := ctx.rng.Intn(w)
			cy := ctx.rng.Intn(h)
			z := ctx.rng.Intn(depth)
			r := 1 + ctx.rng.Intn(maxR)
			for dy := -r; dy <= r; dy++ {
				for dx := -r; dx <= r; dx++ {
					dist2 := dx*dx + dy*dy
					if dist2 > r*r {
						continue
					}
					t := level.GetTilePtr(cx+dx, cy+dy, z)
					if t == nil {
						continue
					}
					dist := math.Sqrt(float64(dist2))
					lv := int(float64(peak) * (1.0 - dist/float64(r)))
					if lv > int(t.Radiation) {
						t.Radiation = uint8(lv)
					}
				}
			}
			// Plant 1–3 radioactive_ore tiles within a 1-tile cluster at
			// the centre, only on tiles that aren't air/space/water.
			oreSeeds := 1 + ctx.rng.Intn(3)
			for j := 0; j < oreSeeds; j++ {
				ox := cx + ctx.rng.Intn(3) - 1
				oy := cy + ctx.rng.Intn(3) - 1
				t := level.GetTilePtr(ox, oy, z)
				if t == nil || t.Middle.IsEmpty() {
					continue
				}
				def := world.TileDefinitions[t.Middle.Type]
				if def.Air || def.Space || def.Water {
					continue
				}
				world.SetTileTypeAndVariant(t, "radioactive_ore", world.TileVariantAt("radioactive_ore", ox, oy, z))
			}
		}
		return nil, nil
	})

	// get_biome(x, y) — returns the biome ID at column (x,y), or "".
	reg("get_biome", func(args ...any) (any, error) {
		if len(args) < 2 {
			return "", nil
		}
		x := int(toSetupFloat(args[0]))
		y := int(toSetupFloat(args[1]))
		return level.GetBiome(x, y), nil
	})

	// get_surface_z(x, y) — returns the surface Z for the column, -1 if none.
	reg("get_surface_z", func(args ...any) (any, error) {
		if len(args) < 2 {
			return float64(-1), nil
		}
		x := int(toSetupFloat(args[0]))
		y := int(toSetupFloat(args[1]))
		return float64(level.GetSurfaceZ(x, y)), nil
	})

	// find_cave_tile() — random search for a TKCavern tile anywhere in the level.
	// Returns 1 on success; use get_cave_x/y/z to retrieve the coords.
	var lastCaveX, lastCaveY, lastCaveZ int
	reg("find_cave_tile", func(args ...any) (any, error) {
		w := level.GetWidth()
		h := level.GetHeight()
		depth := level.GetDepth()
		for attempt := 0; attempt < 500; attempt++ {
			x := ctx.rng.Intn(w)
			y := ctx.rng.Intn(h)
			z := ctx.rng.Intn(depth)
			if level.GetTerrainKind(x, y, z) != world.TKCavern {
				continue
			}
			tI := level.GetTileAt(x, y, z)
			if tI == nil {
				continue
			}
			t := tI.(*world.Tile)
			if t.IsSolid() || t.IsWater() || level.GetEntityAt(x, y, z) != nil {
				continue
			}
			lastCaveX = x
			lastCaveY = y
			lastCaveZ = z
			return float64(1), nil
		}
		return float64(0), nil
	})
	// find_cave_tile_near(x, y, radius) is find_cave_tile within radius tiles
	// of (x, y) at any depth: eggs festering under an impact site.
	reg("find_cave_tile_near", func(args ...any) (any, error) {
		if len(args) < 3 {
			return float64(0), nil
		}
		cx, cy, r := int(toSetupFloat(args[0])), int(toSetupFloat(args[1])), int(toSetupFloat(args[2]))
		if r < 1 {
			r = 1
		}
		depth := level.GetDepth()
		for attempt := 0; attempt < 800; attempt++ {
			x := cx + ctx.rng.Intn(2*r+1) - r
			y := cy + ctx.rng.Intn(2*r+1) - r
			z := ctx.rng.Intn(depth)
			if (x-cx)*(x-cx)+(y-cy)*(y-cy) > r*r || level.GetTerrainKind(x, y, z) != world.TKCavern {
				continue
			}
			tI := level.GetTileAt(x, y, z)
			if tI == nil {
				continue
			}
			t := tI.(*world.Tile)
			if t.IsSolid() || t.IsWater() || level.GetEntityAt(x, y, z) != nil {
				continue
			}
			lastCaveX, lastCaveY, lastCaveZ = x, y, z
			return float64(1), nil
		}
		return float64(0), nil
	})
	reg("get_cave_x", func(args ...any) (any, error) { return float64(lastCaveX), nil })
	reg("get_cave_y", func(args ...any) (any, error) { return float64(lastCaveY), nil })
	reg("get_cave_z", func(args ...any) (any, error) { return float64(lastCaveZ), nil })

	// tag_region(name, x, y, z) — record an anchor point for later lookup.
	reg("tag_region", func(args ...any) (any, error) {
		if len(args) < 4 {
			return nil, nil
		}
		name := fmt.Sprint(args[0])
		x := int(toSetupFloat(args[1]))
		y := int(toSetupFloat(args[2]))
		z := int(toSetupFloat(args[3]))
		level.TagRegion(name, x, y, z)
		return nil, nil
	})

	// get_region_count(name) — number of anchors for a tag.
	reg("get_region_count", func(args ...any) (any, error) {
		if len(args) < 1 {
			return float64(0), nil
		}
		name := fmt.Sprint(args[0])
		return float64(len(level.Regions[name])), nil
	})

	// get_region_x(name, i) / _y / _z — read the i-th anchor.
	reg("get_region_x", func(args ...any) (any, error) {
		return regionCoord(level, args, 0)
	})
	reg("get_region_y", func(args ...any) (any, error) {
		return regionCoord(level, args, 1)
	})
	reg("get_region_z", func(args ...any) (any, error) {
		return regionCoord(level, args, 2)
	})

	// carve_room(x, y, z, w, h, wall_tile, floor_tile) — bordered room. The
	// floor tile is always stamped (Floor slot) so destroyed walls leave a
	// walkable cell; wall tiles are also stamped on edges (Middle slot).
	reg("carve_room", func(args ...any) (any, error) {
		if len(args) < 7 {
			return nil, nil
		}
		x := int(toSetupFloat(args[0]))
		y := int(toSetupFloat(args[1]))
		z := int(toSetupFloat(args[2]))
		w := int(toSetupFloat(args[3]))
		h := int(toSetupFloat(args[4]))
		wallTile := fmt.Sprint(args[5])
		floorTile := fmt.Sprint(args[6])
		for dy := 0; dy < h; dy++ {
			for dx := 0; dx < w; dx++ {
				edge := dx == 0 || dy == 0 || dx == w-1 || dy == h-1
				level.SetFloor(x+dx, y+dy, z, floorTile, world.TileVariantAt(floorTile, x+dx, y+dy, z))
				if edge {
					level.SetMiddle(x+dx, y+dy, z, wallTile, world.TileVariantAt(wallTile, x+dx, y+dy, z))
				} else {
					level.ClearMiddle(x+dx, y+dy, z)
				}
			}
		}
		return nil, nil
	})

	// carve_rect(x, y, z, w, h, tile) — fill a rectangle (no border).
	reg("carve_rect", func(args ...any) (any, error) {
		if len(args) < 6 {
			return nil, nil
		}
		x := int(toSetupFloat(args[0]))
		y := int(toSetupFloat(args[1]))
		z := int(toSetupFloat(args[2]))
		w := int(toSetupFloat(args[3]))
		h := int(toSetupFloat(args[4]))
		tile := fmt.Sprint(args[5])
		for dy := 0; dy < h; dy++ {
			for dx := 0; dx < w; dx++ {
				level.UpdateTileAt(x+dx, y+dy, z, tile, world.TileVariantAt(tile, x+dx, y+dy, z))
			}
		}
		return nil, nil
	})

	// clear_middle(x, y, z) — remove whatever occupies the blocking Middle
	// slot (wall/ore), leaving the Floor intact. Use to knock a hole in a
	// wall or open a passage; the cell becomes walkable if it has a floor.
	reg("clear_middle", func(args ...any) (any, error) {
		if len(args) < 3 {
			return nil, nil
		}
		x := int(toSetupFloat(args[0]))
		y := int(toSetupFloat(args[1]))
		z := int(toSetupFloat(args[2]))
		level.ClearMiddle(x, y, z)
		return nil, nil
	})

	// carve_round_room(cx, cy, z, r, wall_tile, floor_tile) — bordered disc.
	// The disc is the cells within r + 0.5 of the centre (d² <= r² + r), so
	// its four tips are flat rather than single protruding cells. Its outline
	// is every disc cell with any neighbour (of 8) outside the disc, less the inner
	// cell of any 2x2 block it would lay: a wall that steps diagonally in
	// L-shaped runs, never touching only at a corner nor doubled (the
	// autotiler draws both as posts). Floor is stamped beneath the wall too,
	// so a destroyed wall leaves a walkable cell, as carve_room does.
	reg("carve_round_room", func(args ...any) (any, error) {
		if len(args) < 6 {
			return nil, nil
		}
		cx := int(toSetupFloat(args[0]))
		cy := int(toSetupFloat(args[1]))
		z := int(toSetupFloat(args[2]))
		r := int(toSetupFloat(args[3]))
		wallTile := fmt.Sprint(args[4])
		floorTile := fmt.Sprint(args[5])
		if rr := world.NewRoundRoom(r); rr != nil {
			rr.Carve(level, cx, cy, z, wallTile, floorTile)
		}
		return nil, nil
	})

	// carve_circle(cx, cy, z, radius, tile) — disc fill.
	reg("carve_circle", func(args ...any) (any, error) {
		if len(args) < 5 {
			return nil, nil
		}
		cx := int(toSetupFloat(args[0]))
		cy := int(toSetupFloat(args[1]))
		z := int(toSetupFloat(args[2]))
		r := int(toSetupFloat(args[3]))
		tile := fmt.Sprint(args[4])
		for dy := -r; dy <= r; dy++ {
			for dx := -r; dx <= r; dx++ {
				if dx*dx+dy*dy <= r*r {
					level.UpdateTileAt(cx+dx, cy+dy, z, tile, world.TileVariantAt(tile, cx+dx, cy+dy, z))
				}
			}
		}
		return nil, nil
	})

	// name_room(x, y, z, w, h, name) — name a rectangle: the hover panel
	// shows "Room: <name>" over its tiles. Later names win where rooms nest.
	reg("name_room", func(args ...any) (any, error) {
		if len(args) < 6 {
			return nil, nil
		}
		level.AddRoom(int(toSetupFloat(args[0])), int(toSetupFloat(args[1])), int(toSetupFloat(args[2])),
			int(toSetupFloat(args[3])), int(toSetupFloat(args[4])), fmt.Sprint(args[5]))
		return nil, nil
	})

	// spawn_lore_datapad(x, y, z) — a datapad bound to the structure's
	// history event (param "event"), reading the param "clue" when the
	// history gave one. Returns 1 if placed.
	reg("spawn_lore_datapad", func(args ...any) (any, error) {
		if len(args) < 3 {
			return float64(0), nil
		}
		x, y, z := int(toSetupFloat(args[0])), int(toSetupFloat(args[1])), int(toSetupFloat(args[2]))
		ev, _ := ctx.topParams()["event"].(string)
		clue, _ := ctx.topParams()["clue"].(string)
		if ev == "" && clue == "" {
			return float64(0), nil
		}
		e, err := factory.Create("datapad", x, y, z)
		if err != nil {
			return float64(0), nil
		}
		dp, ok := e.GetComponent(components.Datapad).(*components.DatapadComponent)
		if !ok {
			dp = &components.DatapadComponent{}
			e.AddComponent(dp)
		}
		dp.EventID, dp.Text = ev, clue
		level.AddEntity(e)
		return float64(1), nil
	})

	// fill_container(x, y, z, table) — fill the storage container at (x, y,
	// z) from a loot table (data/history/loot.json), rolling each entry's
	// chance and quantity on the structure's seeded stream. Returns how many
	// stacks went in.
	reg("fill_container", func(args ...any) (any, error) {
		if len(args) < 4 {
			return float64(0), nil
		}
		x, y, z := int(toSetupFloat(args[0])), int(toSetupFloat(args[1])), int(toSetupFloat(args[2]))
		return float64(fillContainer(level, x, y, z, fmt.Sprint(args[3]), ctx.rng)), nil
	})

	// place_feature(kind, count) — invoke a registered feature placer with
	// no biome restriction and default params. For richer placement use the
	// scenario JSON's features block.
	reg("place_feature", func(args ...any) (any, error) {
		if len(args) < 2 {
			return nil, nil
		}
		kind := fmt.Sprint(args[0])
		count := int(toSetupFloat(args[1]))
		spec := generation.FeatureSpec{Kind: kind, Count: count}
		if p := generation.GetFeature(kind); p != nil {
			// Draw from the setup context's seeded RNG so script-driven
			// placement reproduces from the location seed like the rest of gen.
			_ = p(level, spec, ctx.rng)
		}
		return nil, nil
	})

	// set_param(key, value) — stage a parameter for the next gen_structure
	// call. Children inherit a copy of the current frame.
	reg("set_param", func(args ...any) (any, error) {
		if len(args) < 2 {
			return nil, nil
		}
		ctx.topParams()[fmt.Sprint(args[0])] = args[1]
		return nil, nil
	})
	// get_param(key) — read a parameter seeded by the caller. Returns "" if
	// unset (callers comparing numerically should add +0).
	reg("get_param", func(args ...any) (any, error) {
		if len(args) < 1 {
			return "", nil
		}
		if v, ok := ctx.topParams()[fmt.Sprint(args[0])]; ok {
			return v, nil
		}
		return "", nil
	})

	// lock_door(x, y, z, key) — lock the door at (x, y, z); key names the
	// item blueprint that opens it (KeyDoorSystem), "" for none. Returns 1 if
	// there was a door.
	reg("lock_door", func(args ...any) (any, error) {
		if len(args) < 3 {
			return float64(0), nil
		}
		x, y, z := int(toSetupFloat(args[0])), int(toSetupFloat(args[1])), int(toSetupFloat(args[2]))
		key := ""
		if len(args) > 3 {
			key = fmt.Sprint(args[3])
		}
		for _, list := range [][]*ecs.Entity{level.Entities, level.StaticEntities} {
			for _, e := range list {
				if pc, ok := entityPos(e); ok && e.HasComponent(rlcomponents.Door) && pc.GetX() == x && pc.GetY() == y && pc.GetZ() == z {
					d := e.GetComponent(rlcomponents.Door).(*rlcomponents.DoorComponent)
					d.Locked, d.KeyId, d.Open = true, key, false
					if !e.HasComponent(rlcomponents.Solid) {
						e.AddComponent(&rlcomponents.SolidComponent{})
					}
					return float64(1), nil
				}
			}
		}
		return float64(0), nil
	})

	// spawn_station_log(x, y, z) — a station's log console: a datapad that,
	// read, makes every event with an origin on this level known.
	reg("spawn_station_log", func(args ...any) (any, error) {
		if len(args) < 3 {
			return float64(0), nil
		}
		x, y, z := int(toSetupFloat(args[0])), int(toSetupFloat(args[1])), int(toSetupFloat(args[2]))
		e, err := factory.Create("datapad", x, y, z)
		if err != nil {
			return float64(0), nil
		}
		e.AddComponent(&components.DatapadComponent{Log: true})
		if e.HasComponent(rlcomponents.Description) {
			e.GetComponent(rlcomponents.Description).(*rlcomponents.DescriptionComponent).Name = "Station Log"
		}
		level.AddEntity(e)
		return float64(1), nil
	})

	// claim_module_storage(module_id, owner) — every storage container in a
	// station module (Level.Modules) becomes owner's: the colony's to use.
	// Returns how many.
	reg("claim_module_storage", func(args ...any) (any, error) {
		if len(args) < 2 {
			return float64(0), nil
		}
		m := level.ModuleByID(fmt.Sprint(args[0]))
		if m == nil {
			return float64(0), nil
		}
		owner := fmt.Sprint(args[1])
		n := 0
		for _, list := range [][]*ecs.Entity{level.Entities, level.StaticEntities} {
			for _, e := range list {
				if pc, ok := entityPos(e); ok && e.HasComponent(components.Storage) && m.Contains(pc.GetX(), pc.GetY(), pc.GetZ()) {
					e.GetComponent(components.Storage).(*components.StorageComponent).OwnedBy = owner
					n++
				}
			}
		}
		return float64(n), nil
	})

	// has_param(key) — 1 when the caller seeded the param (even as 0), else 0:
	// tells an absent numeric param (a station module's z) from a set one.
	reg("has_param", func(args ...any) (any, error) {
		if len(args) < 1 {
			return float64(0), nil
		}
		if _, ok := ctx.topParams()[fmt.Sprint(args[0])]; ok {
			return float64(1), nil
		}
		return float64(0), nil
	})

	// dress_place(kind, x, y, z, w, h) — give the place in the rect on deck z
	// its make and condition as looks (derelicts_corruption_plan.md, stage
	// 1): kind "ship" (a wreck, its make weighted by the param class) or
	// "station" (a station module stamped alone). The params make, decay and
	// corruption set them; what is not set is rolled from the stamp's seed,
	// never from the script's draws. The param looks = "none" leaves it
	// plain. A wreck's decay (stage 2: its lights, holes, loot, sleepers and
	// defences) is queued for the end of the site's build
	// (derelict.LayPending). Returns 1 when dressed.
	reg("dress_place", func(args ...any) (any, error) {
		if len(args) < 6 {
			return float64(0), nil
		}
		p := ctx.topParams()
		if v, _ := p["looks"].(string); v == "none" {
			return float64(0), nil
		}
		kind := fmt.Sprint(args[0])
		x, y, z := int(toSetupFloat(args[1])), int(toSetupFloat(args[2])), int(toSetupFloat(args[3]))
		w, h := int(toSetupFloat(args[4])), int(toSetupFloat(args[5]))
		seed := placeSeed(ctx.seed, x, y, w, h)
		// A place whose seed was given before it was built (a history stamp's,
		// a fixture's: place_seed) rolls from that, so the Star Map can read
		// its condition before landing (stage 2).
		if v, ok := paramInt64(p, "place_seed"); ok {
			seed = v
		}
		var look derelict.Look
		if kind == derelict.Station {
			purpose, _ := p["purpose"].(string)
			look = derelict.RollStation(purpose, 0, seed)
		} else {
			class, _ := p["class"].(string)
			look = derelict.RollShip(class, seed)
		}
		look = derelict.Override(look, p)
		derelict.Dress(level, look, x, y, w, h, []int{z}, seed)
		// A wreck's decay in play (stage 2) waits for the site to be built.
		if kind == derelict.Ship {
			frame, _ := p["frame"].(string)
			derelict.Queue(level, world.PendingPlace{Kind: look.Kind, Make: look.Make, Decay: look.Decay, Corruption: look.Corruption,
				X: x, Y: y, Z: z, W: w, H: h, Seed: seed, Docked: frame == "station"})
		}
		return float64(1), nil
	})

	// gen_structure(name, x, y, w, h) — stamp a structure script. Reentrant:
	// a structure may call gen_structure to compose sub-structures. Returns 1
	// on success, 0 on failure (logged).
	reg("gen_structure", func(args ...any) (any, error) {
		if len(args) < 5 {
			return float64(0), nil
		}
		name := fmt.Sprint(args[0])
		x := int(toSetupFloat(args[1]))
		y := int(toSetupFloat(args[2]))
		w := int(toSetupFloat(args[3]))
		h := int(toSetupFloat(args[4]))
		if err := runGenStructure(ctx, name, x, y, w, h); err != nil {
			log.Printf("gen_structure: %v", err)
			return float64(0), nil
		}
		return float64(1), nil
	})
}

// paramInt64 reads a whole-number param (a JSON number or an int).
func paramInt64(p map[string]any, key string) (int64, bool) {
	switch v := p[key].(type) {
	case float64:
		return int64(v), true
	case int64:
		return v, true
	case int:
		return int64(v), true
	}
	return 0, false
}

// placeSeed is a place's own seed: its stamp's seed and its rect.
func placeSeed(seed int64, x, y, w, h int) int64 {
	s := uint64(seed) ^ uint64(x)*0x9E3779B97F4A7C15 ^ uint64(y)*0xC2B2AE3D27D4EB4F ^ uint64(w)<<20 ^ uint64(h)<<40
	s ^= s >> 33
	s *= 0xFF51AFD7ED558CCD
	s ^= s >> 33
	return int64(s)
}

func regionCoord(level *world.Level, args []any, axis int) (any, error) {
	if len(args) < 2 {
		return float64(0), nil
	}
	name := fmt.Sprint(args[0])
	i := int(toSetupFloat(args[1]))
	pts := level.Regions[name]
	if i < 0 || i >= len(pts) {
		return float64(0), nil
	}
	return float64(pts[i][axis]), nil
}

func toSetupFloat(v any) float64 {
	switch t := v.(type) {
	case float64:
		return t
	case int:
		return float64(t)
	case int64:
		return float64(t)
	}
	return 0
}
