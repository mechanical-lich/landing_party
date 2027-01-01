# Structure Scripts — Developer Guide

Structure scripts are `.basic` programs in `data/scripts/structures/` that procedurally stamp a self-contained structure (rooms, NPCs, loot) onto the world. They are invoked at runtime — when a location is first entered — so each structure is generated fresh inside the live level.

Structures can be generated two ways:

- **Quest fixture** — a quest template specifies `fixture_structure`; when the player lands at the bound location the fixture is stamped and the structure's NPC becomes the quest target.
- **Plain fixture** — a `Location` carries a `QuestFixture` with `Structure` set and `QuestID` empty; the structure is stamped but is purely flavor (no quest linkage).

---

## File Convention

Every structure script must live at:

```
data/scripts/structures/<name>.basic
```

and must define exactly one entry function:

```basic
function generate(x, y, w, h)
    # x, y = top-left corner of the allocated footprint
    # w, h = width and height in tiles
    ...
endfunction
```

The script is called by `gen_structure(name, x, y, w, h)` (see below). The dispatcher resolves the name to the path automatically; do **not** include a path or extension.

Scripts are source-cached; the file is read once per process lifetime and the parsed program is reused across all invocations.

The Go side is `internal/sitescript`: the builtins (`script.go`), the mirror (`mirror.go`) and the loot tables containers fill from (`loot.go`). Callers build through `sitescript.RunStructure` (params and one seed) or `sitescript.RunStructureWith` (the random source and the stamp's own seed apart, and a quest to bind the target to); scenarios' setup scripts run through `sitescript.RunSetup`. The tests of what scripts lay down are in that package (`content_*_test.go`, `station_content_test.go`).

---

## History stamps and the structure library

History evidence builds through these scripts with a fixed param contract
(`event`, `civ`, `species`, `tech`, `purpose`, `holds`, `clue`,
`room_<key>`, `size`, `damage`, `occupants`, and `class` for ships); every
script builds what it always did when a quest fixture or scenario passes none
of them. The full list of scripts with their params and footprint bounds is
in [lore.md](lore.md#the-structure-library). To see a script as history
stamps it, use the structure viewer's Presets… list
(`data/history/structure_presets.json`) and its Damage control.

## Builtins Available in Structure Scripts

Structure scripts share the same builtin set as scenario setup scripts, plus the following additions.

> **Determinism:** any randomness a script uses (e.g. `rnd_int`, `place_feature`, and tile-variant selection) draws from a per-location seeded source, so a given location reproduces its structures exactly. Stamps derive their seed from the world-gen stream; quest fixtures from the location seed. Authoring scripts need no special handling — just avoid reaching for wall-clock time. `and` and `or` stop early (mechanical-basic 1.4.0 on): a `rnd_int` on the right of one is drawn only when the left side leaves the answer open. The scripts that say `roll = rnd_int(...)` on a line of its own before an `if` draw every time on purpose; moving the draw back into the condition changes what every seed builds.

### `gen_structure(name, x, y, w, h)`

Invokes another structure script by name, stamping it into the given footprint. The child script inherits the parent's param frame (a copy — changes do not propagate back up). Recursion depth is capped at 8.

Use this to compose larger structures from smaller reusable pieces.

### `carve_room(x, y, z, w, h, wall_tile, floor_tile)`

Paints a rectangular room: floor inside, wall border. The floor and wall tiles must be existing tile definition IDs.

### `clear_middle(x, y, z)`

Removes the blocking middle layer at the given tile (e.g., a hull wall that was painted by `carve_room`). Use this to punch doorways or breaches after calling `carve_room`.

> **Why not `set_tile`?** `set_tile` (and `carve_room`) route tiles through `PaintTile`, which writes to a tile's declared layer. A hull wall sits in the Middle layer; painting a floor tile only updates the Floor slot and the wall remains. `clear_middle` bypasses layer routing and removes whatever is in the Middle slot directly.

### `spawn_entity(blueprint, x, y, z)`

Spawns an entity by blueprint ID at the given position.

### `spawn_entity_named(blueprint, x, y, z, name)`

Spawns an entity and sets its `DescriptionComponent.Name`. Use for unique characters — quest targets, named guards, boss creatures.

### `set_ai_var(x, y, z, name, value)`

Sets a scripted-AI variable on the creature standing at `(x, y, z)` and returns 1 (0 when there is none). `gate_vault` sets `hostility` to 10 on its guards so every one defends the vault (`faction_humanoid.basic` otherwise rolls 1 to 10 on its first turn, and low rolls leave a party alone).

### `add_epithet(x, y, z)`

Decorates the name of the entity at `(x, y, z)` with a random epithet from `data/names.json` — e.g. `"Grosk"` → `"Grosk the Destroyer, mauler of cities"`. A title epithet is always added; a suffix epithet is added about half the time.

Use it to promote a generic NPC into a boss name without hardcoding text. Call it before `mark_quest_target` so the rewritten quest title adopts the full boss name. If the entity has no `DescriptionComponent`, one is added with an empty base name.

The epithet pools live under `"epithets": { "title": [...], "suffix": [...] }` in `names.json`; edit them there.

### `mark_quest_target(x, y, z)`

Finds the entity at `(x, y, z)`, attaches a `QuestTargetComponent` linking it to the active quest, and rewrites the quest's title to include the NPC's name.

- Reads the current quest ID from the `quest_id` param (set automatically before the script runs when the fixture is quest-backed).
- If `quest_id` is empty (flavor fixture, no quest), this is a no-op — the NPC is still spawned, it just isn't a bounty target.
- Must be called *after* the NPC is spawned, since it reads the entity at the given tile.

### `carve_round_room(cx, cy, z, r, wall_tile, floor_tile)`

A bordered disc: the cells within `r + 0.5` of the centre, its outline every disc cell with a neighbour outside, thinned where it would lay a 2×2 block. The outline is 4-connected and single, so the autotiler draws a smooth round wall with no posts at the tips or the diagonal steps.

### `name_room(x, y, z, w, h, name)`

Names a rectangle; the hover panel shows `Room: <name>` over its tiles (saved with the level). Later names win where rooms nest.

### `fill_container(x, y, z, table)`

Fills the storage container standing at `(x, y, z)` from a loot table in `data/history/loot.json` (each entry rolls its percent `chance` and a quantity in `[min, max]` on the script's seeded stream; an item that does not stack goes in once whatever the quantity, unless the entry has `each`: then that many of it; an entry with a `stream` rolls from a source of its own, so adding it moves nothing else, and `loot_apart` in `data/derelicts.json` does the same for its decay). Returns how many stacks went in. Put relics and cargo in lockers with it rather than on the ground.

### `spawn_lore_datapad(x, y, z)`

Places a datapad bound to the structure's history event (param `event`); when the history passes a `clue` param the datapad reads that line (its purpose: "…the specimens are not to be fed after the third bell…") and still reveals the event. Returns 1 if placed.

### `mirror(x, y, w, h, flip_x, flip_y)`

From this call to the end of the structure, every coordinate the script passes to a builtin is reflected within the rect: left-right when `flip_x` is non-zero, top-bottom when `flip_y` is. Rects (`carve_room`, `name_room`) map to their reflection, a multi-tile entity (a bed) is re-anchored to cover the reflected tiles, and coordinates a builtin returns (`get_open_x`, regions, caves) come back in script space. A structure built with `gen_structure` inherits it. Write the layout once and call `mirror(x, y, w, h, rnd_int(2), rnd_int(2))` first, so the seed picks one of four orientations; the ground scripts, hazard props and history ships (those with a `purpose`) do. Scripts whose no-params output is frozen for quests and scenarios (castle, bunker, crashed_ufo, abandoned_reactor, underground_*) do not.

### `dress_place(kind, x, y, z, w, h)`

Gives the place in the rect on deck z its make and condition as looks
(`docs/developer/lore.md`, "Derelict looks"): kind `ship` (a wreck, its make
weighted by the param `class`) or `station`. The params `make`, `decay` and
`corruption` set them; the rest are rolled from the stamp's seed and the
rect, never from the script's draws. `looks: "none"` leaves the plain hull.
Restyles only `hull_wall` and `hull_floor`; its growths are placed once the
level is built. `crashed_ship` calls it last. For a ship it also queues the
wreck's decay in play (stage 2: dead lights, holes in its hull, thinner
loot, fewer sleepers, defences on a site that is not quiet), laid once the
level is built (`lore.md`, "Derelict decay"); `looks: "none"` leaves that
out too. The param `place_seed` (a whole number), when given, is the place's
seed instead of the stamp's seed and rect: a history stamp and a fixture
give one, so the Star Map can read the condition before landing.

### `ruin_pass` (helper script)

`set_param("wall", "<wall tile>")` (and `"floor"`) then `gen_structure("ruin_pass", x, y, w, h)` degrades the footprint by the `damage` param (1 worn, 2 broken, 3 ruin): short runs of that wall fall (half as rubble piles), damage 3 cracks that floor to dirt, and any wall left standing alone becomes a rubble pile. Only walls change, so doorways stay open.

### `set_param(name, value)` / `get_param(name)`

Read and write named parameters in the current param frame. Parameters are the primary mechanism for passing configuration into a script without embedding magic constants.

The caller (quest fixture dispatch) pre-populates `quest_id` before invoking `generate`. Child scripts invoked via `gen_structure` receive a copy of the parent's frame and cannot write back to it. A `stamp` feature passes every param except `script`, `w` and `h` through.

### `has_param(name)`, the deck param `z`

`has_param` is 1 when the caller set the param (even to 0). Station modules,
the ship sections, `crashed_ship`, `ruin_pass` and `hull_breach` build on the
deck in param `z` when it is set (`deck_z`), else on `get_surface_z`;
`frame=station` marks a station module (a section comes either way round,
a hangar keeps its blast doors, no furrow, no cracked floors). Station-only
builtins: `lock_door(x, y, z, key)`, `spawn_station_log(x, y, z)`,
`claim_module_storage(module_id, owner)`. See lore.md, "Stations".

### Ships: `crashed_ship`

`crashed_ship` lays a hull along its footprint: a crash furrow at the aft end, then its class's sections aft to fore (each its own script, sharing its end walls with the next, doorways cut along the keel), the bridge narrower at the nose. Params: `class` (`scout` 13×9 engine/quarters/bridge; `freighter` 25×13 engine/reactor/2–3 cargo/bridge; `colony` 31×17 engine/reactor/cargo/2 cryo bays/bridge; `warship` 29×15 engine/reactor/hangar/2 armouries/quarters/bridge; `mothership` a field of 3–5 wrecked sections ~60×60; `saucer` the round greyish hull `crashed_ufo` always built), `damage` (0 landed, 1 breaches, 2 broken in two with the aft half out of line, 3 broken and ruined), `crew` (`alive`: crew and a Commander quest target on the bridge; `dead`; `occupants: cryo` leaves sleepers in the cryo berths), `holds` (the cargo loot table), `clue`/`event` (the bridge datapad: why it came), `room_<section>` (room names), `make` / `decay` / `corruption` / `looks` (its look, rolled when not given; not the saucer; see `dress_place`). Sections: `ship_bridge`, `ship_quarters`, `ship_cargo`, `ship_reactor`, `ship_engine`, `ship_cryo_bay`, `ship_armoury`, `ship_hangar`; each names its room and fills its lockers. `crashed_ufo` is a wrapper for `class: saucer` and builds tile for tile what it did before (`TestContentCrashedUfoUnchanged`). Every class builds in about 1–5 ms.

### The `occupants` param

Every structure script reads `occupants`. `"none"` builds the structure empty: no mutant brute (and so no quest target), no named guards; lockers and loot stay. Anything else, or the param absent, keeps the structure's guards, so quest fixtures and scenario stamps (which pass nothing) are unchanged. History evidence passes `"none"` for every stamp (a ruin on a site is not a lair); `crashed_ufo` treats `"none"` like `crew: "dead"`.

| Script | Default occupants |
|---|---|
| `abandoned_reactor` | mutant brute (quest target) + 4 "Reactor Guard" grunts |
| `bunker` | mutant brute + 2 "Bunker Sentry" grunts |
| `castle` | mutant brute + 4 "Castle Guard" grunts |
| `circle_tower`, `circle_ruined_tower` | "Tower Guard" grunts on the floors + mutant brute on top |
| `underground_bunker` | mutant brute + 2 "Bunker Sentry" grunts at the bottom |
| `underground_dungeon` | mutant brute + 3 "Dungeon Guard" grunts (a passage always joins the stair to the brute's room; the shaft pairs every stairs_down with a stairs_up below it) |
| `gate_vault` | a gate's dormant controls in the far room; the builders' keeper (`keeper`, `keeper_name`) by them, the gate's guardian set's heavy (`heavy`, `heavy_name`) in that room and a guard (`guard`, `guard_name`) in each room between, all at hostility 10, the set given `guard_ignores` as its `ignored_factions` (`set_ai_var`); a datapad holding `clue` (`spawn_lore_datapad`). Params from `gateVaultParams`; without them, today's mutants |
| `underground_hideout` | mutant brute + 4 "Hideout Guard" grunts |
| `crashed_ufo` | four greys and a named Commander (quest target) |

---

## Quest-Backed Fixtures

### Template fields (`data/quest_templates.json`)

Add these fields to a quest template to make it generate a structure fixture instead of a simple entity fixture:

| Field | Type | Description |
|-------|------|-------------|
| `fixture_structure` | string | Name of the structure script (without path or `.basic`) |
| `fixture_struct_w` | int | Width of the allocated footprint in tiles |
| `fixture_struct_h` | int | Height in tiles |

When `fixture_structure` is set, the template must **not** include `target_blueprints` or `target_names`. The structure script is the sole authority on what spawns and who the target is.

Example — the bounty template:

```json
{
  "id": "bounty",
  "weight": 2,
  "spawn_archetype": "alien",
  "name": "Bounty",
  "desc": "A marked killer lairs on this world. Hunt it down and put it in the ground.",
  "trigger": "target_killed",
  "fixture_structure": "bunker",
  "fixture_struct_w": 11,
  "fixture_struct_h": 9,
  "reward_fuel_flat": 45,
  "reward_resources": { "crystal": 4 }
}
```

### Deferred quest naming

When a structure-backed bounty is first generated, the quest title is set to `"<template_name> — <location_name>"` (e.g., `"Bounty — Sigma Outpost"`). The NPC's identity is not known until the player lands and the structure script runs.

When `mark_quest_target` fires inside the script it calls `Campaign.BindQuestTargetName`, which rewrites the title to `"<template_name>: <npc_name> — <location_name>"` (e.g., `"Bounty: Grosk the Destroyer, mauler of cities — Sigma Outpost"`). This is intentional — the full name surfaces only after landing.

### `QuestFixture` struct fields

| Field | Type | Description |
|-------|------|-------------|
| `quest_id` | string | ID of the linked quest |
| `structure` | string | Structure script name; when set, `blueprint` is unused |
| `struct_w` | int | Footprint width (defaults to 9 if 0) |
| `struct_h` | int | Footprint height (defaults to 7 if 0) |
| `blueprint` | string | Entity blueprint (legacy path — not set for structure-backed fixtures) |
| `name` | string | Named override for entity fixtures (legacy) |
| `kind` | string | `"boss"`, `"datapad"`, etc. |
| `spawned` | bool | Set to `true` after the fixture has been stamped; prevents re-stamping |

---

## Example: `bunker.basic`

```basic
# bunker — a small walled hull room a quest fixture spawns inside.
# Entrypoint contract: generate(x, y, w, h) where (x,y) is the top-left
# corner of the footprint the dispatcher allocated.
function generate(x, y, w, h)
    cx = x + w / 2
    cy = y + h / 2
    sz = get_surface_z(cx, cy)
    if sz < 0 then
        return
    endif

    carve_room(x, y, sz, w, h, "bunker_wall", "bunker_floor")

    # Punch a 2-wide breach in a random wall.
    side = rnd_int(4)
    if side = 0 then
        bx = x + 1 + rnd_int(w - 3)
        clear_middle(bx, y, sz)
        clear_middle(bx + 1, y, sz)
    endif
    if side = 1 then
        bx = x + 1 + rnd_int(w - 3)
        clear_middle(bx, y + h - 1, sz)
        clear_middle(bx + 1, y + h - 1, sz)
    endif
    if side = 2 then
        by = y + 1 + rnd_int(h - 3)
        clear_middle(x, by, sz)
        clear_middle(x, by + 1, sz)
    endif
    if side = 3 then
        by = y + 1 + rnd_int(h - 3)
        clear_middle(x + w - 1, by, sz)
        clear_middle(x + w - 1, by + 1, sz)
    endif

    spawn_entity("storage_locker", x + 1, y + 1, sz)

    # The brute rolls its own mutant name from the blueprint (which uses
    # the "<mutant>" name placeholder). add_epithet promotes it to a boss
    # name before mark_quest_target picks it up. mark_quest_target no-ops
    # when there's no associated quest, so the warden exists either way.
    spawn_entity("mutant_brute", cx, cy, sz)
    add_epithet(cx, cy, sz)
    mark_quest_target(cx, cy, sz)

    spawn_entity_named("mutant_grunt", cx - 2, cy, sz, "Bunker Sentry")
    spawn_entity_named("mutant_grunt", cx + 2, cy, sz, "Bunker Sentry")
endfunction
```

---

## Adding a New Structure Script

1. Create `data/scripts/structures/<name>.basic`.
2. Define `function generate(x, y, w, h)`. Use `get_surface_z(cx, cy)` to find the surface Z and bail if it returns `< 0` (off-map or underground-only).
3. Use `carve_room` + `clear_middle` to carve the layout, then `spawn_entity` / `spawn_entity_named` to populate it.
4. If the structure can host a quest target, call `mark_quest_target(x, y, z)` immediately after spawning the target NPC. Use `add_epithet(x, y, z)` first (before `mark_quest_target`) if you want a boss name; pairs naturally with blueprints that already use a `<type>` name placeholder.
5. Reference the script name in a quest template (`fixture_structure`) or add a `QuestFixture{Structure: "<name>"}` directly to a `Location`.
6. Look at it in the game: on a site, open the cheat console and run `stamp <name> [w h] [key=value ...]` (default 21x19), e.g. `stamp crashed_ship 29 15 class=warship damage=2`. It builds the script around the camera centre with `occupants: none` (unless a param says otherwise), as history evidence does. With `debugDisableLighting` on, the whole footprint shows without a colonist nearby.

Carving notes: carve overlapping rooms in the order you want their walls to win (the last `carve_room` owns a shared wall), open doorways with `clear_middle` (`set_tile` with a floor type sets the floor slot and leaves the wall standing), and keep sizes whole with `int(w / 3)`: a fractional third rounds differently in different places.
