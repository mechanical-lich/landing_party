# Task looks: squares and the cursor

How a queued task's square on the map and the cursor in each order mode
look. One table, `data/task_looks.json`, read by `internal/tasklook`, gives
every task a **family** (its colour), a short **name** and an optional
**icon**, and every cursor mode the look it draws with. Everything in the
file is DRAFT: the owner rewrites the families, colours, names and icon
picks.

## The file

| Key | Is |
|---|---|
| `icon_sheet`, `icon_size` | The texture the icons are cut from (`icons`, `assets/interface/icons.png`) and their cell size (16) |
| `families` | `id`, `name`, `color` [r, g, b], in legend order |
| `fallback` | The look of a task with no entry: grey, "Task". A test keeps every action off it |
| `tasks` | Keyed by task id: the action (`task_requests.*Action`), plus `patch` (a Build of `hull_patch`) and `move_here` (the ground click, action `""`). `family`, `name`, optional `icon` [x, y], optional `color` |
| `modes` | Keyed by `gui.CursorModeType`. `task` starts from that task's look (so the cursor and its squares share a colour); `name`, `family`, `color`, `icon` override. A mode not listed (`default`, `take_over`) draws as the plain cursor |

`tasklook.Path` is on the game package's `TestMain` absolute-path list.
`tasklook.Get()` loads once; `tasklook.Set` swaps it in tests.

## Families (DRAFT)

| Family | Colour | Tasks |
|---|---|---|
| Construction | blue 70,150,255 | Build (hammer), Convert, Deploy |
| Digging and mining | orange 255,130,0 | Dig, Mine (pick) |
| Gathering and farming | green 80,220,60 | Forage (apple), Sow (seedling), Tend, Harvest, Collect |
| Hauling | yellow 255,235,60 | Retrieve (crate), Pick up, Relocate (goods box), Carry, Equip and Unequip (armour) |
| Combat | red 230,40,40 | Attack (crosshair) |
| Personal | white 240,240,240 | Sleep and Stasis (pod), Treat (red cross), Move and the ground click (flag), Passed out |
| Making and repair | violet 215,90,255 | Patch (breach), Craft (gear), Research (flask), Reforge |

Modes with looks of their own: Store (hauling, "Store"), Drop (hauling,
"Drop"), Mature (construction, "Mature"), Post Guard (personal, the guard
shield), Expand Hull and Add Deck (construction, hull icon), Cancel
(white, no icon), Follow (personal, eye), Direct (rogue mode, personal), Set
Location (personal, flag).

Icons are 16x16 cells on `icons.png`, reused from the job, travel, vessel,
mission and fight-panel rows (`docs/brainstorm/ship_stations_art.md`,
`colonist_lives_plan.md`, `ftl_travel_plan.md`, `expedition_setup_plan.md`).
A task without a fitting icon draws none.

## Drawing (`internal/game/task_looks.go`)

- **Squares** (`drawTasks`, also the planet lab's): the `task_reticle`
  sprite tinted with the task's colour, still the delivery gauge (dim until
  paid, filling bottom-up). The icon sits in the top-left of the task's
  first tile, half a tile across on a dark backing; none below a 24px tile
  (zoomed out).
- **Hover reticle**: the `cursor_reticle` tinted with the mode's colour,
  white in the default mode as before.
- **Label by the cursor** (`drawCursorLabel`): the mode's icon and name
  ("Mine", "Build: Bed", "Cancel") on a dark plate edged in its colour, below
  and right of the pointer, flipped at the screen's edges. Drawn over the
  world, under the HUD; only while the pointer is over the map. The corner
  tooltip stays.
- **Build ghost** (`drawBuildGhost`): in Build mode, in place of the reticle,
  the structure's sprite at half strength over its footprint (1x1 included),
  edged in the build colour; red where the click would order nothing.
  `canPlaceBuild` runs the click's checks: ship-only and site-only, then
  `buildAllowed` (the order path's: deploy-only, the required floor, a build
  already ordered there), which `orderBuild` also calls.
- **Drag box** (`drawMarquee`): the mode's colour for any draggable order
  (today Dig, Mine, Forage, Patch).
- **Tile hover**: `HoveredTileInfo.TaskName` ("Task: Mine", "Task: Build:
  Bed") above the Needs and Waiting lines, naming every open task whose
  square covers the tile (a sized build's whole footprint, `taskCovers`).

## Tests

`internal/tasklook`: every `task.TaskAction` constant in `task_requests`
and every `CursorModeType` constant in `gui` has an entry (parsed from the
source, so a new action or mode without one fails); modes share their task's
colour; Patch differs from Build; no two families are close. `internal/game`
`task_looks_test.go`: look ids and labels, the cursor label, the ghost's
check agreeing with the click, the footprint cover. vmtest `cursor_modes`.

## A legend (not built)

Proposed: a "Legend" row at the foot of the Orders submenu, or a small panel
under the minimap toggled with a key, listing each family's colour swatch
and name from `FamilyList()`.
