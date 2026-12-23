# Content Variety From the Art Already in the Repo: Implementation Plan

Status (corrected 2026-12-23): not built, but for pieces other plans took:
seven harmless animals from the wildlife sheet (`farming_plan.md`, stage 4),
hide and meat (`materials_plan.md`, `farming_plan.md`), the gate's vault
(`gate_network_plan.md`), and from "More variety, drawn ahead" the ship and
station hulls, their doors, the corruption growths and the derelict and
corrupt fixtures (`derelicts_corruption_plan.md`, stage 1). The biomes,
caves, ground edges, worlds, ruin styles and hunters are not built. Planned
2026-11-14 against `dev` at 999140e. No game code or data was changed to
write it. Every name and line of
player-facing text here is a draft for the owner to rewrite, and so is
every tile, sprite and blueprint name: the owner decides what each
piece of art is in the game.

**Art update, 2026-11-27.** This plan was first written against the Oryx
sheets. The game no longer draws from them: every sheet was redrawn in
the game's own style, and the art this plan needs was then drawn to
match. The plan body now names that art. "The art available" lists every
piece with its sheet and position; nothing in it is wired into the game
yet.

## Decision

The owner plans a galaxy of 40, 80 or 150 systems made in one pass
(`pregenerated_galaxy_plan.md`). Today's content (11 biomes, 8 playable
world types, 9 archetypes, 20 scenarios, one harmless animal) repeats
quickly at that size. The owner asked how much variety can be added using
only art that is already in the repo, and for a plan to add it.

Constraints: the art is drawn and listed in "The art available";
scenarios and maps stay rolled; no CI test job; the owner commits; tests,
soaks and vmtests run locally.

## Headline

What this plan recommends, all with art that now exists:

| Kind | Today | Added | Look only | Plays differently |
|---|---|---|---|---|
| Biomes | 11 | **13** | 8 | 5 (slow ground, liquid barriers, surface radiation, ice underground, vacuum ice) |
| World and site types (maps) | 8 | **13** | 6 | 5 by data alone, 2 by a 50-line code pass |
| Existing maps given more biomes | | **5** | 5 | |
| Ruin and dungeon styles (wall and floor pairs) | 9 | **13** | 13 | |
| Structures (stamps) | about 50 scripts | **15** | | 7 history ruins, 2 for the elders and the gate, 4 natural landmarks, 2 station modules |
| Wildlife | 1 harmless, worms, yetis | **30** | | 10 harmless, 17 that hunt or guard, 3 stationary vents |
| Archetypes | 9 | **10** (19 in all) | | |

Two world types that would need new rules (a true cavern world with an
underground landing; cold and heat) are described and **not** recommended
now.

Code is small and optional in the order given: about 60 lines to draw
ground edges, 100 for ruin styles, 50 to let a new map inherit another's
chapter weights and roll a subset of its biomes, 50 for station palettes,
120 for galaxy distribution rules. Everything else is JSON and BASIC.

### What the first survey found that still matters

The first survey was of the Oryx sheets, and most of what it corrected
was about those sheets. What still matters:

1. **Station walls in three palettes already exist as tiles.** The green
   and teal wall and floor sets are `bunker_wall`/`bunker_floor` and
   `advanced_wall`/`advanced_floor`. A station in another palette is a
   code question (the station primer writes `hull_wall` by name), not an
   art one. Rubble now exists in all three palettes.
2. **Forests are single trees.** There is no multi-cell canopy art, and
   the scatter placer places one cell per entity.
3. **There is no temperature in the game.** "Temperature" exists only as
   the climate coordinate that places biomes on a map. Frozen and scorched
   worlds differ today by tiles, features and scenario text. This plan
   does not add a temperature rule.
4. **Colour is in the art, not in tints.** Where the first draft counted
   on tinting one sprite into several animals or urns, each colour is now
   its own sprite.

## Where the code is today

### How a world is made

1. **Archetype** (`data/location_templates.json`, `weightedArchetype` in
   `internal/campaign/generate.go:964`): a weight, a `kind` (`planet`,
   `moon`, `asteroid_field`, `station`: the Star Map draws by kind,
   `starmap_panel.go:1074`), `start_ok`, tags, a summary and a list of
   **maps**.
2. **Map** (`data/maps/*.json`, `internal/mapdef`): size ranges, a primer
   (`planet`, `asteroid_field`, `station`, `void`) with params, a
   `biome_map` (noise over temperature and humidity, or one biome), a list
   of features, a `present` block (what history must explain: life,
   status, arcs, tier weights, density) and a `base_scenario`.
3. **History** binds the site: an arc ends in a tier (threat, hazard,
   quiet), then a chapter of that tier **by per-map weight**. All 38
   chapters in `data/history/events.json` carry a `weight` object keyed by
   map id. A map with no weights can only ever be quiet.
4. **Scenario** (`data/scenarios/*.json`): spawn rules keyed by blueprint,
   each with a list of **ground tile names** it may spawn on; lighting
   mode; a setup script; extra features.
5. **Generation** (`internal/generation`): the primer paints defaults, the
   biome's `rules` paint each column (surface, subsurface, underground,
   cavern, atmosphere), then map, scenario and biome features run
   (`ore_vein`, `radiation_pocket`, `lava_lake` with any `tile`,
   `scatter_entity`, `scatter_tile`, `cave_spawner`, `stamp` and so on).
6. **Tiles** (`data/tiledefinitions/*.json`): a name, a layer (floor or
   middle), flags (`solid`, `water`, `air`, `space`), an autotile mode,
   variants with sprite coordinates, and per-faction `speed` (used by hive
   resin: `internal/game/resin_speed.go`).

### Autotile modes

From `ml-rogue-lib` `rllayered` and `internal/world/drawing.go`:

| Mode | Slot | Variants | Used by |
|---|---|---|---|
| 0 none | any | picked by position hash | floors, deposits |
| 1 wall | middle | 2 (has a neighbour below or not) | nothing |
| 2 bitmask | middle | 16 by N, S, W, E, plus an optional 17th for "all eight neighbours match" | every built wall set, wires |
| 2 on a **floor** def | floor | 16 by N, S, W, E, same tile only (`resolveFloorAutotileVariant`, `drawing.go:327`) | **nothing** |
| 3 blob47 | middle | 47, with corners | `rock`, `dirt`, `ice`; `cave_rock` and `organic_rock` once wired |

`mixId` makes different middle tiles count as neighbours (rock, dirt and
ice share 1). It applies to middle tiles only.

### What each addition costs

| Addition | Data | Code | Notes |
|---|---|---|---|
| A floor tile | about 15 lines | none | The minimap colours by flag, so no colour entry |
| A 16-variant wall | about 90 lines | none | Same piece order on every wall strip, so a set is a copy with `resource` and `spriteY` changed |
| A biome | a 20-line file, plus its id in a map's list | none | Its climate centroid must differ from the map's others (`TestEveryMapBiomeAppears`) |
| A biome on an existing map | one id | none | The cheapest addition there is |
| A world type (map) | a 45-line file; a base scenario (30 lines) and setup script (40 to 80) unless one is shared; **up to 38 chapter weights** | none, or 20 lines once | See `weights_as` below |
| An archetype | 8 lines | none while it keeps an existing `kind` | A new `kind` needs a Star Map marker |
| A ruin style | wall and floor tiles | today, an edit in every script | Each structure script picks its wall by tech in its own copy of `wall_of`/`floor_of`, or hard-codes it (`castle`, `circle_tower`, `underground_dungeon`) |
| A harmless animal | a 45-line blueprint, a spawn rule | none | `FactionAI` `wander` |
| A hunting animal | the same, with an AI script | none | Counts as hostile, so it may not appear on a quiet start (`TestContentQuietBasesSpawnNothingHostile` treats any `ScriptedAI` as hostile) |
| Per-biome wildlife | spawn rules list ground tiles | none | Works only where each biome has **its own ground tile name**, which is why this plan gives new biomes their own tile definitions |

### The two unknowns, settled

**Can ground have edges?** Yes, with one small code step.

- The floor autotile that already exists (mode 2 on a floor definition,
  `resolveFloorAutotileVariant`) picks one of sixteen pieces by which of
  the four neighbours is the same ground. A 16-piece edged set is drawn
  for every natural ground on `tiles_ground_edges` ("The art available",
  step 3), in exactly that order.
- It is still not usable as is, for one reason: **nothing is drawn under
  a floor.** The rim of an edge piece is transparent, and at a border
  both neighbours show their rim, so the border would be a black gap. The
  fix is small: a ground tile names an `underlay` tile that is drawn
  first (`dirt_floor` under grass, `rock_floor` under sand). About 60
  lines in `internal/world/drawing.go` and the game's own `TileDefinition`
  (`internal/world/tileDefinitions.go`); the library is not touched.
- Two smaller costs: an autotiled floor always uses one fill for its
  interior, so a ground's second variant needs a 17th "interior" slot or
  a hash; and the 16-case mode ignores diagonals, so a ground touching
  another only at a corner shows a small square step.
- **Verdict: flat floor today with no code; edged ground after one
  60-line step.** Every biome below works flat. The edges are polish that
  improves every existing biome border too, and are their own step.

**What does a new world do for underground walls?** The biome's
`subsurface` and `underground` rules name the tile, so it is data. The
choices are all 47-piece terrain sheets with the same layout:

- **`rock`, `dirt`, `ice`**: in the game already. `ice` is only used for
  surface lakes today, so an ice underground is a new look at no cost.
- **`cave_rock`** (ochre, banded): drawn for badlands, desert and dead
  worlds.
- **`organic_rock`** (purple, veined): drawn for the living crust.
- Give a new one `mixId` 1 so it joins cleanly where it meets `rock`.

Mining does not look at the wall's name, only at deposit names
(`world.DepositDrop`), so a new wall tile digs like rock. This was read
in the code, not tested.

## The art available

Drawn 2026-11-27. Everything below is **art only**. No tile definition,
blueprint, biome, map or `data/assets.json` entry was added for it, so
none of it appears in the game until it is wired.

> **Note, 2026-12-23:** wired since: `wildlife_32x48.png` (seven animals, in
> `data/blueprints/entities/wildlife.json`), and the hide and meat icons.
> "Not yet in `assets.json`" still holds for `cave_rock`, `organic_rock`,
> `tiles_ruins`, `ruin_props` and `tiles_ground_edges`.

### Conventions

- **Tiles** are 32 px cells; a definition's `spriteX`/`spriteY` are the
  pixel coordinates given here. Ground variants sit side by side.
- **Solid terrain** (`autoTile` 3, blob47) has one sheet per terrain under
  `assets/tilesets/autotile_source/`, 352x160, with **the same piece
  layout as `rock.png`**: copy the `rock` definition's `variants` array
  unchanged and point `resource` at the new texture. A new sheet needs a
  line in `data/assets.json` (as `rock_blob47` has). Give it `mixId` 1 to
  join `rock`, `dirt` and `ice`. The sheets are transparent outside the
  terrain, so a floor must be painted under it.
- **Flora and props** are 32x32 entity sprites on
  `assets/structures/flora.png` (texture `flora`) and
  `assets/structures/props.png` (texture `props`): an `Appearance` with
  `Resource`, `SpriteX`, `SpriteY`, tint 255. Copy an existing blueprint in
  `data/blueprints/entities/flora.json` or `world.json`.
- **No tints.** Colour is in the art: each colour of an animal or urn
  is its own sprite, and tint stays 255.
- **Creatures** are 32x48 with two frames side by side
  (`SpriteWidth` 32, `SpriteHeight` 48, `Bounces` true), like
  `data/blueprints/entities/yetis.json`.
- **Generators** are in `scripts/art/`, which `.gitignore` excludes, so
  they exist only on the machine that drew the art; wiring does not need
  them. They run from the repo root. Each batch script writes into free
  cells and refuses to draw over existing art unless given `--overwrite`.
  `preview_scene.py` renders a mock map.

### Step 1: biomes on existing maps (`scripts/art/step1_biomes.py`)

Ground floors on `assets/tilesets/tiles_world.png` (texture `tiles_world`),
two variants each:

| For | Draft tile name | Variant 0 | Variant 1 |
|---|---|---|---|
| B2 badlands | `badlands_ground` | (224, 0) | (256, 0) |
| B3 savanna | `savanna_ground` | (288, 0) | (320, 0) |
| B4 meadow | `meadow_ground` | (352, 0) | (384, 0) |
| B6 fern thicket | `fern_ground` | (416, 0) | (448, 0) |
| B5 dust mare | `dust_ground` | (224, 96) | (256, 96) |

Solid terrain:

| For | File | Notes |
|---|---|---|
| B2 badlands underground; also desert and dead worlds | `assets/tilesets/autotile_source/cave_rock.png` | blob47, `rock.png` layout; **not yet in `assets.json`** (suggest `cave_rock_blob47`) |

B1 glacier needs no new art: `ice_floor` and the existing `ice` terrain.

Flora, on `flora.png`:

| Sprite | (SpriteX, SpriteY) | Plan use |
|---|---|---|
| small cactus | (64, 32) | badlands |
| tall cactus | (96, 32) | badlands |
| green bush | (128, 32) | meadow, fern thicket |
| fern | (160, 32) | fern thicket |
| star fern | (192, 32) | fern thicket |
| white flowers | (224, 32) | meadow |

Props, on `props.png` (the sheet is now 256x64):

| Sprite | (SpriteX, SpriteY) | Plan use |
|---|---|---|
| brown spire | (0, 32) | badlands |
| grey spire | (32, 32) | badlands, dust mare |
| pebbles | (64, 32) | badlands |
| green leaf litter | (96, 32) | savanna, forest |
| orange leaf litter | (128, 32) | savanna |

The existing `rock` prop at (112, 0) on `props` serves as the boulder.
Red and green crystal clusters for S13 `vent_field` are at (160, 32) and
(192, 32) on `props` (`scripts/art/extras_crystals.py`); the blue one is
the existing `alien_crystal`.

### Step 4: new worlds (`scripts/art/step4_worlds.py`)

On `tiles_world.png` (the sheet is now 512x160):

| For | Draft tile name | Cells | Notes |
|---|---|---|---|
| B7 marsh pools, B12 sludge sea | `green_liquid` | (288, 96), (320, 96) | a liquid: flag it like `water` |
| B10 scorched crust pools | `red_liquid` | (352, 96), (384, 96) | a liquid |
| B8 mudflat | `mud` | (416, 96), (448, 96) | a **walkable floor** with `speed` |
| B9 ash waste | `ash_ground` | (0, 128), (32, 128) | dark olive with embers |
| B11 living crust | `organic_ground` | (64, 128), (96, 128), (128, 128) | three variants |

Marsh ground, scorched crust and frozen regolith reuse the `grass`,
`rock_floor` and `ice_floor` sprites under their own tile names. Comet
ice is the existing `ice` terrain.

Solid terrain:

| For | File | Notes |
|---|---|---|
| B11 living crust mountains and underground | `assets/tilesets/autotile_source/organic_rock.png` | blob47, `rock.png` layout; **not yet in `assets.json`** (suggest `organic_rock_blob47`) |

Flora, on `flora.png` (the sheet is now 256x96):

| Sprite | (SpriteX, SpriteY) | Plan use |
|---|---|---|
| autumn bush | (0, 64) | savanna, forest |
| lily pads | (32, 64) | marsh |
| cut stump | (64, 64) | ash waste |
| tendril plant | (96, 64) | living crust, alien forest (art gap 2) |
| glow bulb | (128, 64) | living crust, fern thicket (art gap 2) |
| red mushroom | (160, 64) | fern thicket, caves (art gap 2) |

The bare bush for ash waste is the existing `alien_flora` sprite at
(0, 0) on `flora`.

### Step 5: ruin styles (`scripts/art/step5_ruins.py`)

One new sheet, `assets/tilesets/tiles_ruins.png` (512x576), **not yet in
`assets.json`** (suggest `tiles_ruins`). It follows the `tiles_dungeons`
convention, so a wall definition is a copy of `stone_wall` in
`data/tiledefinitions/dungeons.json` with `resource` and `spriteY`
changed.

- **Walls** are 16-piece strips (`autoTile` 2): the piece for bitmask
  variant `m` is at `spriteX = m*32`, `spriteY` = the style's row below.
- **Floors** are three variants each (plain, a second plain, cracked or
  marked), at the pixel positions below.

| # | Style (draft tile prefix) | Plan level | Wall `spriteY` | Floors (x, y) |
|---|---|---|---|---|
| 0 | `sand_drystone` | stone age | 0 | (0, 480) (32, 480) (64, 480) |
| 1 | `grey_drystone` | stone age | 32 | (96, 480) (128, 480) (160, 480) |
| 2 | `red_drystone` | stone age | 64 | (192, 480) (224, 480) (256, 480) |
| 3 | `khaki_stone` | stone age | 96 | (288, 480) (320, 480) (352, 480) |
| 4 | `pale_stone` | iron age | 128 | (384, 480) (416, 480) (448, 480) |
| 5 | `red_studded` | iron age | 160 | (0, 512) (32, 512) (64, 512) |
| 6 | `dark_timber` | iron age | 192 | (96, 512) (128, 512) (160, 512) |
| 7 | `sandstone` | iron age | 224 | (192, 512) (224, 512) (256, 512) |
| 8 | `grated_metal` | industrial, atomic | 256 | (288, 512) (320, 512) (352, 512) |
| 9 | `steel_smooth` | star age | 288 | (384, 512) (416, 512) (448, 512) |
| 10 | `purple_organic` | hive and alien | 320 | (0, 544) (32, 544) (64, 544) |
| 11 | `green_organic` | hive and alien | 352 | (96, 544) (128, 544) (160, 544) |
| 12 | `dark_smooth` | **the gate's builders, reserved** | 384 | (192, 544) (224, 544) (256, 544) |
| 13 | `hedge` | dressing | 416 | none |
| 14 | `iron_fence` | dressing | 448 | none |

Notes for wiring:

- Every set, the drystone, organic and smooth ones included, is an
  ordinary 16-piece wall in the standard order.
- `iron_fence` is drawn on a transparent cell (posts, rails and pickets
  only), so the floor shows through. Making it see-through for sight as
  well is a flag on the tile, not art.
- `hedge` is a solid block like the other walls.
- A snow-weathered stone variant and a yellow set were not drawn; both
  are "default no" in the open questions.
- Floors are darker than their walls so the walls read on top of them.

### Steps 2 and 6: wildlife (`scripts/art/step6_wildlife.py`)

One new sheet, `assets/entities/wildlife_32x48.png` (512x240), **not yet
in `assets.json`** (suggest `wildlife`). Every sprite is a 32x48 cell
with its second frame directly to the right, so a blueprint's
`Appearance` is `SpriteWidth` 32, `SpriteHeight` 48, `Bounces` true and
the coordinates below; `data/blueprints/entities/yetis.json` is the
model. Animals face left. Colour is in the art, so tint stays 255.

**Harmless (plan step 2)**

| Draft blueprint | (SpriteX, SpriteY) |
|---|---|
| `fowl` | (0, 0) |
| `brown_scurrier` | (64, 0) |
| `black_beetle` | (128, 0) |
| `pink_beetle` | (192, 0) |
| `white_bird` | (256, 0) |
| `teal_bird` | (320, 0) |
| `bulb_walker` | (384, 0) |
| `mote_red` | (448, 0) |
| `mote_blue` | (0, 48) |
| `mote_grey` | (64, 48) |
| `mote_olive` | (128, 48) |
| `green_slime` | (192, 48) |
| `purple_slime` | (256, 48) |

**Hunters (step 6, `hostile_critter.basic`)**

| Draft blueprint | (SpriteX, SpriteY) |
|---|---|
| `grey_wolf` | (320, 48) |
| `brown_wolf` | (384, 48) |
| `black_wolf` | (448, 48) |
| `red_scorpion` | (0, 96) |
| `tan_scorpion` | (64, 96) |
| `red_spider` | (128, 96) |
| `black_spider` | (192, 96) |
| `snake` | (256, 96) |
| `floating_eye` | (320, 96) |
| `dark_bat` | (384, 96) |
| `red_bat` | (448, 96) |

**Heavy and territorial (step 6, the yeti script)**

| Draft blueprint | (SpriteX, SpriteY) |
|---|---|
| `brown_bear` | (0, 144) |
| `black_bear` | (64, 144) |
| `white_bear` | (128, 144) |
| `orange_lizard` | (192, 144) |

**Guardians (step 6)**

| Draft blueprint | (SpriteX, SpriteY) |
|---|---|
| `stone_construct` | (256, 144) |
| `clay_construct` | (320, 144) |

**Stationary (step 6, `spore_pod.basic`)**

| Draft blueprint | (SpriteX, SpriteY) |
|---|---|
| `fire_vent` | (384, 144) |
| `cold_vent` | (448, 144) |
| `gas_vent` | (0, 192) |

Notes for wiring:

- **One sprite per colour.** The three wolves, three bears, two
  scorpions, spiders, bats, beetles, birds and slimes and the four motes
  each have their own sprite; no tint is needed.
- The brown scurrier is a new sprite, not the existing grey `critter`.
- The orange lizard and the gas vent are on this sheet with the rest.
- The second frame is drawn, not a squash: legs step, wings flap, the
  constructs and floating things bob, flames and plumes change shape.
- Bears are about 28 px wide and 24 tall and the constructs fill the
  cell, which answers art gap 5 as far as one cell allows.

### Step 5b: structure floors, props, doors and wrecks (`scripts/art/step5b_props.py`)

**Floors**, added to `assets/tilesets/tiles_ruins.png` (the sheet is now
512x640). Plain floor tiles, variants side by side:

| Draft tile name | Cells (x, y) |
|---|---|
| `paving_olive` | (0, 576) (32, 576) |
| `paving_grey` | (64, 576) (96, 576) |
| `paving_sand` | (128, 576) (160, 576) |
| `paving_brown` | (192, 576) (224, 576) |
| `paving_teal` | (256, 576) (288, 576) |
| `paving_mossed` | (320, 576) (352, 576) |
| `plank_floor` | (384, 576) (416, 576) |
| `parquet_floor` | (448, 576) (480, 576) |
| `asphalt` | (0, 608) |
| `asphalt_cracked` | (32, 608) |
| `airstrip_line_h` | (64, 608) |
| `airstrip_line_v` | (96, 608) |
| `airstrip_threshold` | (128, 608) |

The paving sets are for S3 `market` and village squares, the plank and
parquet floors for barns and halls, and the asphalt set for S7 `airbase`
(a plain and a cracked surface, a centre line running each way, and
threshold stripes).

**Props, doors and wrecks** are on one new sheet,
`assets/structures/ruin_props.png` (256x224), **not yet in `assets.json`**
(suggest `ruin_props`). All are entity sprites; tint stays 255.

Props (32x32 unless a size is given):

| Draft blueprint | (SpriteX, SpriteY) | Size |
|---|---|---|
| `table` | (0, 0) | 32x32 |
| `chair` | (32, 0) | 32x32 |
| `shelf` | (64, 0) | 32x32 |
| `barrel` | (96, 0) | 32x32 |
| `crate` | (128, 0) | 32x32 |
| `urn_grey` | (160, 0) | 32x32 |
| `urn_blue` | (192, 0) | 32x32 |
| `urn_red` | (224, 0) | 32x32 |
| `urn_broken` | (0, 32) | 32x32 |
| `coffin` | (32, 32) | 32x32 |
| `gravestone` | (64, 32) | 32x32 |
| `gravestone_cracked` | (96, 32) | 32x32 |
| `bones` | (128, 32) | 32x32 |
| `skull` | (160, 32) | 32x32 |
| `ribcage` | (192, 32) | 32x32 |
| `cobweb` | (224, 32) | 32x32 |
| `statue` | (0, 64) | 32x32 |
| `fountain` | (32, 64) | 32x32 |
| `well` | (64, 64) | 32x32 |
| `campfire` | (96, 64) | 32x32 |
| `campfire_frame2` | (128, 64) | 32x32 |
| `weapon_rack` | (160, 64) | 32x32 |
| `grain_heap` | (192, 64) | 32x32 |
| `gravel_heap` | (224, 64) | 32x32 |
| `throne` | (0, 96) | 32x32 |
| `cave_mouth` | (32, 96) | 32x32 |
| `waystone` | (64, 96) | 32x32 |
| `long_table` | (96, 96) | 96x32 |

- `campfire` and `campfire_frame2` are adjacent, so one blueprint with
  `Bounces` true at the first cell animates it (as `work_light` does).
- `long_table` is three cells wide: `SpriteWidth` 96, or a `Size` of
  width 3 as the bed uses height 2.
- Urns are three colours and a broken grey one.
- `waystone` is drawn in the reserved gate style (dark with a violet
  line) for S8; a people's own waystone can be built from its wall tiles
  instead.
- `cave_mouth` is the marker for S11 `sinkhole`.

Doors (32x32), closed and open frames, for a `Door` component's
`SpriteX`/`OpenedSpriteX` as `data/blueprints/structures/doors.json` does:

| Draft blueprint | Closed | Open |
|---|---|---|
| `wooden_door` | (0, 128) | (32, 128) |
| `stone_door` | (64, 128) | (96, 128) |
| `barred_door` | (128, 128) | (160, 128) |
| `portcullis` | (192, 128) | (224, 128) |

The barred door and the portcullis are drawn on a transparent cell so
the floor shows between the bars.

Wrecks (multi-cell; `SpriteWidth`/`SpriteHeight`, or a `Size`):

| Draft blueprint | (SpriteX, SpriteY) | Size |
|---|---|---|
| `wrecked_tank` | (0, 160) | 64x32 |
| `wrecked_truck` | (64, 160) | 64x32 |
| `wrecked_aircraft` | (128, 160) | 64x64 |

Each wreck is one sprite, in one colour and one facing.

### Items and step 8 rubble (`scripts/art/step8_items_rubble.py`)

**Creature drops**, 16x16 icons on a new row of `assets/items/items.png`
(texture `items`; the sheet is now 256x112). Item blueprints use
`SpriteSize` 16, as every entry in `data/blueprints/items/` does:

| Draft item | (SpriteX, SpriteY) | From |
|---|---|---|
| `feather` | (0, 96) | fowl, birds |
| `fang` | (16, 96) | wolves, bears, spiders, snake |
| `meat` | (32, 96) | any animal (art gap 4) |
| `hide` | (48, 96) | wolves, bears (art gap 4) |
| `jelly` | (64, 96) | slimes |
| `chitin` | (80, 96) | beetles, scorpions |

Jelly and chitin are optional extras for slimes and for beetles and
scorpions.

**Rubble for the station palettes** (step 8), on
`assets/tilesets/tiles_rubble.png` (texture `tiles_rubble`; now 512x96).
Each new row is laid out **exactly like the grey row at y = 0**, so a
definition is a copy of the matching one in
`data/tiledefinitions/rubble.json` with every `spriteY` changed:

| Palette | `spriteY` | Matches |
|---|---|---|
| grey (existing) | 0 | `hull_wall` |
| bunker green | 32 | `bunker_wall` |
| advanced teal | 64 | `advanced_wall` |

In each row: `rubble_pile` at x = 0, 32, 64; `rubble_wall_h` at 96, 128,
160, 192; `rubble_wall_vl` at 224, 256, 288, 320; `rubble_wall_vr` at 352,
384, 416, 448.

### Step 3: edged ground (`scripts/art/step3_edges.py`)

One new sheet, `assets/tilesets/tiles_ground_edges.png` (512x448), **not
yet in `assets.json`** (suggest `tiles_ground_edges`). It holds a 16-piece
set for each natural ground, for the floor autotile (`autoTile` 2 on a
floor definition, `resolveFloorAutotileVariant`).

- The piece for variant `m` is at `spriteX = m*32`, `spriteY` = the
  ground's row below. `m` is the value that function computes: top = 1,
  bottom = 2, left = 4, right = 8, a bit set when that neighbour is the
  **same** ground.
- On each side whose bit is clear the ground stops two to four pixels
  short of the cell edge on a ragged **transparent** rim, with rounded
  outer corners, a light lip on the top and left and a dark one on the
  bottom and right. Something must be drawn underneath: this is the
  `underlay` field of step 3, which is still unbuilt.
- Variant 15 (all four neighbours the same) is the plain fill. Each set
  is cut from the ground's own first variant on `tiles_world.png`, so the
  edge pieces match the existing fill exactly. An interior that should
  still alternate between the fill's variants needs a 17th slot or a
  hash.

| Ground | `spriteY` | Cut from (`tiles_world.png`) |
|---|---|---|
| `grass` | 0 | (224, 64) |
| `sand` | 32 | (96, 0) |
| `ice_floor` | 64 | (416, 64) |
| `alien_ground` | 96 | (288, 64) |
| `dirt_floor` | 128 | (160, 64) |
| `regolith` | 160 | (0, 0) |
| `crater_ground` | 192 | (128, 96) |
| `badlands_ground` | 224 | (224, 0) |
| `savanna_ground` | 256 | (288, 0) |
| `meadow_ground` | 288 | (352, 0) |
| `fern_ground` | 320 | (416, 0) |
| `dust_ground` | 352 | (224, 96) |
| `ash_ground` | 384 | (0, 128) |
| `organic_ground` | 416 | (64, 128) |

Notes for wiring:

- There are 14 sets: the existing `grass`, `sand`, `ice_floor`,
  `alien_ground`, `dirt_floor`, `regolith` and `crater_ground`, and the
  seven new grounds from steps 1 and 4. Use only the ones wanted.
- The mode ignores diagonals, so where two cells of a ground touch only
  at a corner, or at an inside corner of a patch, the edge shows a small
  square step.
- Checked only in a mock map (grass and meadow over `dirt_floor`, sand
  over `rock_floor`, ice over `regolith`), since the game cannot draw an
  underlay yet.

### Not generated

- **Multi-cell canopy and spire ranges:** left out of the order of work.
- **Planet portraits** (open question 9): out of this plan.

Everything the steps below need now has art.

## Tone

What was drawn was chosen to fit a science-fiction colony game as
wildlife or hazard:

- **Plainly fits:** wolves, bears, rats, snakes, scorpions, spiders,
  beetles, bats, birds, slimes, motes, the bulb walker, the floating eye,
  the lizard, and vents of fire, cold and gas.
- **Fits with a reading:** the stone and clay constructs as dormant
  machines left by a people; the fowl as feral livestock on a fallen
  colony world.
- **Left out on purpose:** knights, wizards and other fantasy peoples;
  demons; skeletons and ghosts (the game's undead are its own zombies);
  anything that reads as a dragon.

Props: cacti, spires, bushes, ferns, flowers, stumps and litter fit
anywhere. Graves, urns, barrels, shelves, thrones and statues fit stone
and iron age ruins only.

## Design

### Three small mechanisms

Most of the list below is data. Three things are worth building once
because they make the rest cheap.

1. **`underlay` on a ground tile** (60 lines): the edged ground described
   above.
2. **`weights_as` on a map's `present` block** (20 lines in
   `internal/history`): "use the chapter weights of this other map". A
   look-only world then costs one file and no edits to `events.json`, and
   plays every threat and hazard its model plays. A map that should
   differ keeps its own weights. With it, **`biome_map.pick`** (25 lines
   in `internal/generation/biome_map.go`): a map lists six candidate
   biomes and each site rolls four from its seed, so two worlds of one
   type differ. At 150 systems this matters more than any single new
   biome.
3. **Ruin style as a stamp param** (100 lines; see "Ruin and dungeon
   styles").

### Biomes

Each gets its own ground tile name even where a sprite is shared, so
spawn rules can tell biomes apart. "T, H" is the climate centroid. Tile
and sprite names are the draft names in "The art available".

**First, on existing maps (no new map, no code):**

| # | Biome | Ground and art | Features | Goes on | Differs by | Cost |
|---|---|---|---|---|---|---|
| B1 | `glacier` | `ice_floor`; subsurface and underground `ice` | snowy pines (`frosted_pointed_tree`), more `ice` lakes, crystal veins | `frozen_planet` (cold, wet) | **ice underground**: a different mine, crystal-rich, ore-poor | 20 lines |
| B2 | `badlands` | `badlands_ground`; underground `cave_rock` | brown and grey spires, small and tall cactus, pebbles | `desert_planet`, `earth_like` (hot, dry) | spire fields block paths; ore near the surface, no biomass | 2 tiles, 5 props, 25 lines |
| B3 | `savanna` | `savanna_ground` | sparse `orange_tree`, boulders (the `rock` prop), leaf litter, autumn bush | `earth_like` (warm, middling) | open ground, little wood | 1 tile, 3 props, 20 lines |
| B4 | `meadow` | `meadow_ground` | white flowers, green bush, a few `round_tree` | `earth_like` (mild, wet) | no trees to clear, little biomass; the easy start | 1 tile, 2 props, 20 lines |
| B5 | `dust_mare` | `dust_ground`; atmosphere `space` | grey spires | `moon` | flat, low radiation, no ore: the safe place to build on a moon | 1 tile, 20 lines |
| B6 | `fern_thicket` | `fern_ground` | fern, star fern, green bush, glow bulb, red mushroom | `alien` | biomass without trees; home of the bulb walker and motes | 1 tile, 5 props, 25 lines |

**Then, for the new worlds:**

| # | Biome | Ground and art | Differs by | Cost |
|---|---|---|---|---|
| B7 | `marsh` | `grass` sprite under its own name; `green_liquid` pools by `lava_lake`; lily pads, ferns | water-flag pools break the ground into paths | 2 tiles, 25 lines |
| B8 | `mudflat` | `mud` as a **walkable floor** with `speed` `{"*": 1.5}` | **slow ground** for everyone, by the rule hive resin already uses | 1 tile, 20 lines |
| B9 | `ash_waste` | `ash_ground`; bare bushes (`alien_flora`), cut stumps, `lava` pools; surface `radiation` 30 | low constant radiation, dense ruins (the map's `density`) | 1 tile, 25 lines |
| B10 | `scorched_crust` | `rock_floor` sprite under its own name; surface `radiation` 120; `red_liquid` pools | **the surface is not survivable for long; caves are** (existing radiation system) | 2 tiles, 25 lines |
| B11 | `living_crust` | `organic_ground`; mountains and underground in `organic_rock`; tendril plant, glow bulb | the strongest new look in the repo; pairs with the hive arcs | 2 tiles (one a 47-piece terrain), 25 lines |
| B12 | `sludge_sea` | `green_liquid` as the surface, like `shallow_sea` | a recoloured ocean | 20 lines |
| B13 | `frozen_regolith` | `ice_floor` sprite; atmosphere `space`; underground `ice` | **vacuum and ice together**: suits needed, crystal underground | 20 lines |

Ranked for the owner, cheapest and most distinct first: B1 glacier (art
all in use already), B2 badlands, B11 living crust, B10 scorched crust,
B3 savanna, B4 meadow, B8 mudflat, B7 marsh, B9 ash waste, B5 dust mare,
B13 frozen regolith, B6 fern thicket, B12 sludge sea.

What the lore system can place: every biome on a solid-ground map takes
the history stamps as today. `sludge_sea` and `marsh` pools are skipped
by the stamp scorer like water.

### World and site types

**A new look on existing rules** (one map file each, an archetype, and
`weights_as`; base scenario shared with the model unless noted):

| # | Map | Kind | Biomes (candidates; `pick` in brackets) | Model for weights | Start |
|---|---|---|---|---|---|
| W1 | `garden_world` | planet | meadow, forest, marsh, savanna, plains (4) | `earth_like` | yes |
| W2 | `dead_world` | planet | ash_waste, badlands, desert (2); life none; `density` 80, arcs of collapse | `desert_planet` | no |
| W3 | `living_world` | planet | living_crust, alien_forest, fern_thicket (2) | `alien` | no |
| W4 | `toxic_ocean` | planet | volcanic_island, sludge_sea | `ocean_planet` | no |
| W5 | `ice_moon` | moon | frozen_regolith, crater (2) | `moon` | no |
| W6 | `comet_field` | asteroid_field | a `comet_ice` biome (asteroid primer, `ice` for rock) | `asteroid` | no |

Honest ranking: W3 and W1 look most unlike what exists; W5 and W6 change
what is mined; W2 changes how much history is on the ground; W4 is a
recolour and the least worth having.

**Play differently, by data alone:**

| # | Map | What changes | Needs |
|---|---|---|---|
| W7 | `mire_world` (marsh, mudflat, forest) | slow ground across much of the map; pools cut routes | a base scenario with marsh animals |
| W8 | `irradiated_world` (scorched_crust, badlands) | surface radiation everywhere; the colony must dig in or leave quickly; deep ore | a base scenario whose text warns of it; tuning of the radiation number against the suit; not near a landfall |
| W9 | `rogue_world` (glacier, tundra) | **no sun**: the base scenario's lighting is `fixed` and dim, so work lights and sight range matter all day | a base scenario and setup script (lighting belongs to the scenario) |
| W10 | `outpost_station` | a small station: 60×50, 3 decks, two or three modules | size and `station_purposes` only |
| W11 | `hub_station` | a large one: 180×140, 6 decks, a larger lore budget; at most two per galaxy | the same; check the station primer's frame at that size |

**Need a small code pass:**

| # | Map | What it needs |
|---|---|---|
| W12 | `military_station` (green) | a `retile` map on the map definition, applied after the primer and stamps: `hull_wall` to `bunker_wall`, `hull_floor` to `bunker_floor`. About 50 lines. The station primer, its module scripts and `hull_breach` all write `hull_*` by name; rewriting once at the end avoids touching them. Use the bunker-green rubble row |
| W13 | `research_station` (teal) | the same pass with `advanced_*` |

**Would need new rules, not recommended now:**

- **A cavern world with an underground landing.** The art supports it
  (natural wall sets, bats, the cave mouth), but the landing reserve, the
  ship, the sun and the stamp placer all assume a surface. W8 gives most
  of the feeling (a surface you cannot stay on) with no new rule. A true
  cavern start is a plan of its own, 300 lines or more.
- **Cold and heat.** No system exists. Frozen and scorched worlds would
  gain the most from one, and it is a needs-system design, not content.
- **Liquids that hurt.** A caustic sea or lava that damages on contact
  needs a small damage-on-tile rule (about 60 lines). Without it the new
  liquids are barriers, like water.

### Ruin and dungeon styles

Today a people's walls follow its tech level and nothing else: stone age
is always `overgrown_stone_wall`, iron age always `stone_wall`, so every
castle in the galaxy is the same castle.

**The mechanism.** `data/history/tech.json` gains, per level, a list of
styles (`{"wall": ..., "floor": ..., "weight": ...}`). `stampFor`
(`internal/history/render.go:533`) picks one **by the civilisation**, not
the site, and passes `wall` and `floor` to the stamp, as `ruin_pass`
already accepts them. Each script reads the param before falling back to
its own choice (two lines in each of about fourteen scripts). With no
param a script builds exactly what it builds today, so
`TestContentExistingStructuresUnchanged` holds.

Picking by civilisation is the point: the history pool's peoples span
sites, so **a people's masonry becomes recognisable across the galaxy**.
The player who has seen red studded walls on two worlds knows who built
the third. That is worth more at 150 systems than the count of styles.

| Level | Today | Added styles (on `tiles_ruins`) |
|---|---|---|
| stone age | overgrown stone | `sand_drystone`, `grey_drystone`, `red_drystone`, `khaki_stone` |
| iron age | stone | `pale_stone`, `red_studded`, `dark_timber`, `sandstone` |
| industrial, atomic | bunker (green) | `grated_metal` |
| star age | advanced (teal) | `steel_smooth` |
| hive and alien | resin floor only | `purple_organic`, `green_organic` |
| **the gate's builders** | | **`dark_smooth`, reserved** |

Thirteen pairs, each a 16-piece wall and three floors. `hedge` and
`iron_fence` are dressing for villages and graveyards, not styles. A
snow-weathered variant for cold maps was not drawn; default no.

**The history stamps.** No new structure scripts are needed for the
styles to show: villages, forts, castles, towers, mines, burial mounds,
bunkers and the three underground stamps all take the param. The
underground dungeon in particular (`dungeon_wall` everywhere today) takes
its builder's style.

**The gate's controls ruin** (galaxy plan, step 4). The forced dungeon
ending passes a `gate` style: `dark_smooth`, used nowhere else in
the galaxy. The player learns that wall once and knows the controls world
on sight; a datapad or a scan can then describe it without naming it.
This costs one tile pair and one line in the binding, and should land
with the gate.

**Dressing.** The props the new structures need (next section) are also
scattered by the existing stone and iron age scripts: a few lines each.

### New structures

Added 2026-11-15 at the owner's request. The styles above change what a
ruin is built of; these add shapes. The library has about 50 scripts, and
a structure reaches a site in one of four ways, which is how they are
grouped. Costs are from the existing scripts (`landing_platform` 111
lines, `graveyard` 126, `standing_stones` 156).

What a new script costs: 90 to 160 lines of BASIC; the param contract
(`tech`, `damage`, `occupants`, `holds`, `clue`, `room_<key>`, and now
`wall`/`floor`); `mirror` for four orientations; `ruin_pass` for wear; a
row in the content tests' footprint table; the presets regenerated
(`TestContentPresetsMatchData`). No Go, except one line per station
module (`ModuleKinds`).

**Props first** (about 30 `Inanimate` blueprints, 600 lines of JSON), all
on `ruin_props`: table, long table, chair, shelf, barrel, crate, urns
(grey, blue, red and a broken one), coffin, two gravestones, bones,
skull, ribcage, cobweb, statue, fountain, well, campfire, weapon rack,
grain heap, gravel heap, throne, cave mouth and waystone; a wrecked
tank, truck and aircraft; and wooden, stone and barred doors and a
portcullis. Today's scripts spawn almost nothing but lockers, lights,
beds and tanks, so these props lift every existing ruin as well.

**1. History ruins: a weighted alternative on a role in `tech.json`.**
No new events; history already asks for the role, and a site rolls which
shape it gets (as `seat` rolls castle or castle town today).

| # | Script | Role and age | What | Art | Differs in play | Footprint |
|---|---|---|---|---|---|---|
| S1 | `farmstead` | dwelling; stone, iron | fenced or hedged plots of `dirt_floor` with bushes in rows, a barn, a well | `hedge`, `iron_fence`, `plank_floor`, barrel, grain heap, well | open ground with nothing to breach; holds food, not trade goods | 21×17, small 17×13 |
| S2 | `longhall` | seat; stone | one long hall, a hearth down the middle, a high seat, benches | `dark_timber`, long table, campfire, throne | a small seat for small maps; one room, one door | 19×11, small 15×9 |
| S3 | `market` | dwelling; iron, industrial | a paved square, stalls round a fountain, a counting house | the paving floors, table, urns, crate, fountain | trade goods spread over many small containers in the open | 21×17, small 17×13 |
| S4 | `catacomb` | grave; iron and later | a chapel over a stair to one level of niches | coffin, bones, cobweb, urns, gravestones | grave goods underground; the natural home of `restless_graves`; counts against the underground lore budget | 15×13, small 11×11 |
| S5 | `quarry` | works; stone, iron | a cut one level down reached by a stair, squared blocks, a foreman's hut | gravel heap, pebbles, the `rock` prop, a drystone style | a ready way underground with ore showing in the cut | 19×15, small 17×13 |
| S6 | `compound` | fort; industrial, atomic (and the `prison` and `forced_labour` purposes) | a fence round rows of huts, corner posts, a gate, a yard with a wrecked truck | `iron_fence`, bunker tiles, beds, wrecked truck, barred door | see-through perimeter: hostiles inside see the party coming | 27×19, small 17×13 |
| S7 | `airbase` | fort; atomic | a strip, two or three parked or wrecked aircraft, fuel tanks, a control hut | the asphalt set, wrecked aircraft and tank, `fuel_tank` | fuel on the ground: the only ruin worth visiting for it | 31×13, small 19×11 |

Also, with no new script: the `battlefield` at the atomic and star ages
gains wrecked tanks among its wreckage.

**2. The elders and the gate.**

| # | Script | Placed by | What | Why |
|---|---|---|---|---|
| S8 | `waystone` | a new, cheap, repeatable interlude event (`waystone_raised`) on any solid map | a ring or pillar of the builders' own wall with one datapad; 7×7 to 11×11 | the carrier for datapads that point at **other places**, which the pregenerated galaxy makes possible (its Decision: "datapads that point at other places get simpler"). Small enough that the lore budget can afford several per site. A waystone of the gate's builders, in the reserved wall, points toward the gate |
| S9 | `gate_vault` | the galaxy plan's forced ending on the controls world | a wrapper: a marked entry building, `underground_dungeon` two or three levels deep in the reserved style, and a final chamber holding the gate controls, with the two constructs as its last guard | the galaxy plan says the controls sit "deep in it, not at the door" and leaves how they are guarded open (its question 12). This answers it from existing content. About 90 lines; lands with galaxy plan step 4, not before |

**3. Natural landmarks: a `stamp` feature in a biome or map file.** Not
history: nobody built them, they carry no datapad, and as unanchored
stamps they are never dropped by the lore budget. They are what makes a
biome have places in it.

| # | Script | Biomes | What | Differs in play | Footprint |
|---|---|---|---|---|---|
| S10 | `oasis` | desert, badlands, savanna | an irregular pool ringed by trees, bushes and ferns | the one source of biomass in a dry biome; harmless animals gather there | 13×11 |
| S11 | `sinkhole` | any with caverns | a ring of rubble round a collapsed shaft: stairs down into the first cavern, the cave mouth as its marker | a way underground on day one without digging; bats come up it | 9×9 |
| S12 | `predator_den` | by hunter (see Wildlife) | a hollow under a rock overhang, bones, a skull, the pack, a small cache | gives the `predator_pack` hazard a place and an origin, as the yetis' has none today | 9×9 |
| S13 | `vent_field` | scorched_crust, volcanic_island; glacier with cold vents | vents clustered round a `lava` or `red_liquid` pool, red and green crystals among them | crystal for the taking, guarded by ground that hurts to stand beside | 11×11 |

**4. Station modules.** One line of Go each, a script, and a place in the
`optional` lists of `data/history/purposes.json`.

| # | Script | Purposes | What |
|---|---|---|---|
| S14 | `station_brig` | garrison | cells behind blast doors, beds, a guard desk; sealed like the armoury |
| S15 | `station_workshop` | shipyard, refinery | `foundry`, `robot_workbench` and `gun_bench` (blueprints that exist), parts lockers |

Ranked for the owner: S11 sinkhole and S10 oasis first (small, on every
world, change play); S8 waystone (small, and the galaxy needs it); S1
farmstead and S6 compound (the two most unlike anything in the library);
S4 catacomb; S7 airbase; S3 market; S12 and S13 with the wildlife step;
S9 with the gate; S2, S5, S14, S15 last.

Not proposed: gantries and pipe runs. No art was drawn for them, and
each would be a multi-piece set of its own for one structure.

### Wildlife

Behaviour comes from what exists:

| Behaviour | Source | Hostile by the quiet test |
|---|---|---|
| wanders, harmless | `FactionAI` `wander` (the critter) | no |
| each animal rolls how aggressive it is; the bold ones hunt workers within 14 tiles | `data/scripts/ai/hostile_critter.basic` (in the repo, **used by nothing**) | yes |
| territorial heavy beast | `data/scripts/yeti/behavior.basic` | yes |
| burrower | `worm.basic` | yes |
| does not move, hurts whoever stands beside it | `spore_pod.basic` | yes |

Because every scripted animal counts as hostile, hunters cannot be in a
calm base scenario's spawn rules. They arrive three ways, all existing:
as a **hazard chapter** (finite, at an origin, like `hostile_fauna`), in
the spawn rules of threat scenarios, and by `cave_spawner` underground.
Harmless animals go in the calm scenarios' spawn rules, keyed by ground
tile, which is what makes them per-biome.

All sprites below are on `wildlife_32x48`, each 32x48 with a second
frame beside it.

**Harmless (10): spawn rules of the calm scenarios**

| Animal (draft name) | Sprite | Biomes | Drops |
|---|---|---|---|
| fowl | `fowl` | meadow, plains, garden worlds with a fallen colony | meat, a feather |
| brown scurrier | `brown_scurrier` | forest, savanna, badlands | meat |
| black beetle | `black_beetle` | desert, badlands, ash_waste | chitin |
| pink beetle | `pink_beetle` | alien_forest, fern_thicket, living_crust | biomass |
| white bird | `white_bird` | tundra, glacier | a feather |
| teal bird | `teal_bird` | forest, marsh, meadow | a feather |
| bulb walker | `bulb_walker` | fern_thicket, alien_forest | biomass |
| mote (four colours) | `mote_red`, `mote_blue`, `mote_grey`, `mote_olive` | living_crust, crystal_field | crystal, rarely |
| green slime | `green_slime` | marsh, mudflat | jelly or biomass |
| purple slime | `purple_slime` | living_crust, caves on alien worlds | jelly or biomass |

**Hunters (11): `hostile_critter.basic`, by hazard chapter and cave spawner**

| Animal | Sprite | Biomes | Threat |
|---|---|---|---|
| grey, brown and black wolf | `grey_wolf`, `brown_wolf`, `black_wolf` | forest and tundra; savanna and badlands; ash_waste and rogue worlds | fast, in twos and threes |
| red and tan scorpion | `red_scorpion`, `tan_scorpion` | badlands, desert | slow, hard hit |
| red and black spider | `red_spider`, `black_spider` | caves; fern_thicket | cave ambush |
| snake | `snake` | marsh, savanna | single, weak |
| floating eye | `floating_eye` | living_crust, alien_forest | flies |
| dark and red bat | `dark_bat`, `red_bat` | caves on any living world | weak, many, underground only |

**Heavy and territorial (4): the yeti script**

| Animal | Sprite | Biomes |
|---|---|---|
| brown, black and white bear | `brown_bear`, `black_bear`, `white_bear` | forest; ash_waste and dead worlds; glacier and tundra |
| orange lizard | `orange_lizard` | badlands, scorched worlds, volcanic islands |

**Guardians (2): placed by ruins, not by biome**

| | Sprite | Where |
|---|---|---|
| stone construct, clay construct | `stone_construct`, `clay_construct` | a new hazard beside `ancient_defences`: one or two dormant in a stone or iron age ruin, waking as the sentry turret does (its script, a melee attack) |

**Stationary (3): `spore_pod.basic`**

| | Sprite | Where |
|---|---|---|
| fire vent | `fire_vent` | scorched_crust, volcanic_island, desert |
| cold vent | `cold_vent` | glacier, frozen_regolith |
| gas vent | `gas_vent` | marsh, mudflat, sludge_sea shores |

Thirty in all. New hazard chapters in `events.json` (three rows, written
like `hostile_fauna`): `predator_pack` (two to four of the biome's
hunters), `old_guardians`, `vent_field`. `vent_field` may be
`safe_start`; the other two may not.

Left for later: hive "strains" that differ by region. They would need
new hive body sprites and are tied to the hive's growth scripts, so they
belong to a hive content pass.

### Distributing it across 40 to 150 systems

Today `weightedArchetype` rolls every system from nine weights. With
nineteen archetypes and a fixed galaxy, four rules are worth adding to the
galaxy generator (galaxy plan step 1, "Archetypes, seeds, names"). All
are fields on the archetype; about 120 lines together.

1. **Weights** (exists). Proposed, with the count each gives:

   | Archetype | Maps | Weight | at 40 | at 80 | at 150 |
   |---|---|---|---|---|---|
   | temperate | earth_like | 12 | 5 | 9 | 17 |
   | garden | garden_world | 8 | 3 | 6 | 12 |
   | alien | alien | 9 | 3 | 7 | 13 |
   | living | living_world | 3 | 1 | 2 | 4 |
   | mire | mire_world | 5 | 2 | 4 | 7 |
   | ocean | ocean_planet, toxic_ocean (3 to 1) | 8 | 3 | 6 | 12 |
   | scorched | desert_planet | 8 | 3 | 6 | 12 |
   | dead | dead_world | 4 | 2 | 3 | 6 |
   | irradiated | irradiated_world | 3 | 1 | 2 | 4 |
   | frozen | frozen_planet | 8 | 3 | 6 | 12 |
   | rogue | rogue_world | 2 | 1 | 2 | 3 |
   | moon | moon | 9 | 3 | 7 | 13 |
   | ice moon | ice_moon | 4 | 2 | 3 | 6 |
   | belt | asteroid | 8 | 3 | 6 | 12 |
   | comet | comet_field | 3 | 1 | 2 | 4 |
   | derelict | abandoned_station, military_station, research_station | 4 | 2 | 3 | 6 |
   | outpost | outpost_station | 2 | 1 | 2 | 3 |
   | hub | hub_station | 1 | 0 or 1 | 1 | 1 or 2 |
   | hive | alien, earth_like, living_world | 2 | 1 | 2 | 3 |

   About half of every galaxy stays the familiar types, so the new ones
   read as finds.

2. **`max` and `min` per galaxy.** `hub` max 2; `living`, `rogue` and
   `irradiated` min 1 at medium and large, so every galaxy of that size
   has each strange world somewhere; at least one station of any kind at
   every size. Without `min`, a 40-system galaxy misses a weight-2 type
   about one time in two.

3. **`region`: core, rim or any**, a bias (not a rule) by a system's
   distance from the galaxy's centre of mass, which every shape in the
   galaxy plan has:
   - **Core:** dead worlds, derelicts and hubs, irradiated worlds. The
     dense middle is where the history pool's peoples were, so its ruins
     are thickest. On a ring galaxy "core" is the inner clump.
   - **Rim:** garden and temperate worlds, belts and comets. This is also
     where every landfall is.
   - **Any:** the rest. Rogue worlds prefer the emptiest neighbourhoods
     (fewest systems within a radius), which puts them in a ring's gap
     and an irregular galaxy's voids.

4. **Landfalls stay mild.** A landfall system is rolled from the
   `start_ok` archetypes only (today temperate and alien; add garden).
   Within the safe radius of a landfall no `harsh` archetype is placed
   (`irradiated`, `rogue`, `dead`, `living`, `hive`): the site histories
   there are already bound safe, and the world itself should not be the
   danger. The new hunting-animal hazards are not `safe_start`.

5. **The controls world** is rolled from archetypes marked `gate_ok`:
   solid ground with an underground lore budget (not a station, belt or
   comet, and not `irradiated`, where the fight to the controls would be
   against the surface as well).

**Unique or regional?** Recommended: nothing is hand-unique. `hub` is
capped, the gate's wall style is unique by construction, and regions are
a bias. A unique named world is objective-plan material.

**Variety inside a type** comes from three rolls that already exist or
are added here: the map list on an archetype, `biome_map.pick`, and the
civilisation's ruin style. A galaxy of 150 has about 17 temperate worlds;
with four of six biomes each and a dozen peoples' styles, no two need
match.

## Order of work

Each step leaves the game playable and is checkable alone. Sizes are
rough; JSON counts are generous because a 16-variant wall is 90 lines.

0. **A content net** (150 lines of test, no content). One test walks
   every tile variant and every blueprint `Appearance` and fails if a cell
   is outside its sheet or fully transparent; another fails on a biome
   rule, feature param, spawn-rule tile or scenario blueprint that names
   something that does not exist (today unknown names "skip cleanly",
   which hides typos); a third generates every map on seeds 1 to 20 and
   fails on a nil level or a missing landing. Everything after leans on
   it.
1. **Biomes on existing maps** (B1 to B6; about 250 lines of JSON, no
   code). Six ground tiles, ten prop blueprints, six biome files, five
   map lists. Re-run `TestEveryMapBiomeAppears` and move centroids until
   every biome shows. vmtest: one surface frame per changed map, one
   underground frame on a glacier.
2. **Harmless wildlife** (450 lines of JSON). Ten blueprints, spawn rules
   in the calm base scenarios, and the feather, fang, meat, hide, jelly
   and chitin items if the owner wants drops (else protein and biomass
   only). Test: quiet starts still spawn nothing hostile.
3. **Ground edges** (60 lines of code; each edged ground is a
   16-variant floor definition pointing at its row of
   `tiles_ground_edges`, about 90 lines of JSON, or a 40-line helper
   that writes them since every row has the same layout). The `underlay` field and draw, then `grass`,
   `sand`, `ice_floor`, `alien_ground` and the new grounds switched to
   edged. vmtest: a frame on each biome border before and after
   (`vmtest-diff`).
4. **`weights_as` and `pick`, then the look-only worlds** (45 lines of
   code; W1 to W6: six maps, biomes B7, B9, B11 to B13 and `comet_ice`,
   six archetypes; about 500 lines of JSON). `make history-dump` must
   show each new map's tier shares equal to its model's. vmtest: a
   landing frame per map.
5. **Ruin styles** (100 lines of code, 45 of script, about 1,200 of JSON
   for thirteen walls and floors, or the same helper). Styles in
   `tech.json`, the pick by civilisation, the param in each script, the
   reserved `gate` style left unused until the galaxy plan's gate step.
   Tests: frozen structures unchanged with no param; every style builds
   every preset in `structure_presets.json`. Frames: the structure
   viewer's presets, one per style.
5b. **New structures** (about 1,900 lines of BASIC, 600 of JSON for
   props, 60 of data, 2 lines of Go). Props first; then S10, S11, S8;
   then the history alternatives S1 to S7 one at a time, each with its
   `tech.json` weight at 1 beside the existing script; S14 and S15 with
   or after step 8. S12 and S13 land with step 6, S9 with the galaxy
   plan's gate. Tests: each script at its smallest and largest footprint
   with every param, inside its footprint on every level, intact and
   ruined (the existing content tests' table); `sinkhole` always reaches
   an open cavern or builds nothing; `history-dump -stats` shows each
   alternative on a share of sites. Frames: one structure-viewer preset
   per script, intact and at damage 2.
6. **Hunters, guardians and vents** (about 900 lines of JSON, three
   chapters in `events.json`, 30 lines of BASIC for the guardian).
   Twenty blueprints. Tests: each new hazard spawns at its origin within
   the hostile budget; none appears on a safe start. Re-read
   `history-dump`: three new hazard chapters dilute the others' shares.
7. **Worlds that play differently** (W7 to W11; five maps, three base
   scenarios and setup scripts; about 600 lines). The irradiated world's
   surface number is tuned by playing it: a landing party in suits should
   get a working day on the surface, not a week. vmtest: the rogue
   world's lighting at noon.
8. **Station palettes** (50 lines of code, rubble tiles, two maps). Test:
   after `retile` no `hull_wall` or `hull_floor` remains and the station
   tests pass on all three palettes. The greyish settle check and the
   airlock code that name `hull_wall` must be read first (see riskiest
   assumptions).
9. **Distribution** (120 lines, with or after galaxy plan step 1): `max`,
   `min`, `region`, `harsh`, `gate_ok`, and the weights. Tests: over 200
   seeds at each size, every `min` is met, no `max` exceeded, no harsh
   system inside a safe radius, the controls world is `gate_ok`; a table
   of archetype counts by size is printed for the owner to read.
10. **Docs and a soak.** `docs/developer` (`biomes.md`, `world_generation.md`,
    `tile_definitions.md`, `lore.md`, `entities.md`), the player guide's
    world list, and the observer soak run once across a medium galaxy to
    see that no new map breaks a faction's landing or settlement.

About 550 lines of Go, 2,000 of BASIC (nearly all of it the fifteen new
structures) and 5,000 of JSON (3,100 if the helper writes the walls and
edged grounds). Steps 1 and 2 are a weekend
of data and change how every existing world looks. Steps 3, 5 and 8 are
independent of each other.

## Art gaps

The first draft listed six gaps in the Oryx art. With the art redrawn:

1. **Natural walls in other colours**: closed. `cave_rock` and
   `organic_rock` are drawn, and another colour is a palette change in
   `scripts/art`.
2. **Alien plants and a mushroom**: closed. Tendril plant, glow bulb and
   red mushroom.
3. **Organic ground with edges**: closed. `organic_ground` has an edged
   set like every other ground.
4. **A meat or hide icon**: closed. Both are on the items sheet.
5. **Anything larger than one cell that moves**: partly. Creatures are
   32x48 now, so bears and constructs fill their cell, but nothing is
   larger than one cell.
6. **Liquid animation**: open. Water, lava and the new liquids are still;
   each has two variants that could be alternated.

Still not drawn: multi-cell canopy blocks and spire ranges (a multi-cell
scatter, about 80 lines, would be needed to place them), and planet
portraits for the Star Map (open question 9).

## More variety, drawn ahead (2026-12-01)

Drawn at the owner's request to get ahead on assets. **Art only: no sheet
here is in `data/assets.json` and nothing is in a biome, tile definition
or blueprint.** Seen on the sheets and in mock scenes, not in the game.
Generators (local, not in the repo): `scripts/art/biomes2.py` and
`scripts/art/hulls.py`.

> **Note, 2026-12-23:** wired since, by derelicts stage 1: the ship hulls,
> station shells, their doors, the corruption growths, and the derelict and
> corrupt `colony_structures`. The biomes, caves, their props, the other
> variants and `wildlife2` are still in no data file.

### Twelve surface biomes

`assets/tilesets/tiles_biomes.png` (512x64). Each biome has a ground in
two variants: biome i at x = (i % 8) * 64, y = (i // 8) * 32, the second
variant 32 to the right. A solid terrain where listed is a 47-piece set
in `assets/tilesets/autotile_source/<name>.png` (352x160, the layout of
`rock.png`, wired like `rock` with `autoTile` 3). Props are 32x32 on
`assets/structures/biome_props.png` (256x96), two per biome: biome i's
at x = (i % 4) * 64 and x + 32, y = (i // 4) * 32.

| i | Biome | Ground | Solid terrain | Props |
|---|---|---|---|---|
| 0 | salt_flat | white, cracked | `salt_rock` | salt pillar, salt crust |
| 1 | obsidian_waste | black glass | `obsidian` | shard, boulder |
| 2 | fungal_marsh | teal muck, spores | `fungal_mound` | cap tree, spore stalks |
| 3 | coral_shelf | pale sand, shells | `coral_rock` | fan coral, brain coral |
| 4 | crimson_jungle | dark red leaf litter | | crimson tree, crimson fern |
| 5 | tar_pits | cracked brown | | tar bubble, bones in tar |
| 6 | methane_ice | pale blue ice | `methane_ice` | ice spire, frost vent |
| 7 | rust_dunes | orange rippled sand | `rust_rock` | arch, hoodoo |
| 8 | glass_desert | green fused glass | `glass_rock` | glass spike, fulgurite |
| 9 | bone_field | tan, strewn bones | | ribcage, giant skull |
| 10 | swamp | dark green, tufted | | mangrove, reeds |
| 11 | lichen_tundra | grey-green, lichen rings | | lichen rock, dwarf shrub |

Liquids, two variants each, on row y = 32 of `tiles_biomes.png`: tar
(256), swamp water (320), spore pool (384), brine (448).

### Eight underground biomes

`assets/tilesets/tiles_caves.png` (512x64): a cave floor in two variants,
cave i at x = i * 64 (and + 32), y = 0. Each cave's rock is a 47-piece
set, `assets/tilesets/autotile_source/cave_<name>.png`. Props are on
`assets/structures/cave_props.png` (256x64), cave i's at
x = (i % 4) * 64 and x + 32, y = (i // 4) * 32.

| i | Cave | Rock and floor | Props |
|---|---|---|---|
| 0 | crystal | violet, shards | crystal cluster, geode |
| 1 | mushroom | dark blue-green, glowing spores | glow cap, shelf fungus |
| 2 | magma | black basalt, lit cracks, a glowing lip | lava vent, basalt columns |
| 3 | ice | blue ice | icicles, frozen pillar |
| 4 | flooded | wet dark teal | wet stalagmite, pale weed |
| 5 | fossil | tan, fossil rings and bones | fossil slab, bone pile |
| 6 | slime | olive, a bright green face | slime pod, ooze drip |
| 7 | root | dark earth, roots | hanging roots, grub nest |

Liquids on row y = 32 of `tiles_caves.png`, two variants each: cave
water (0), glow pool (64), magma (128), ooze (192).

A biome's `underground` and `cavern` lines name a tile today (`rock`,
`air`), so a cave biome is a new solid tile and a new floor tile.

### Ship hulls, clean and corrupted

Every style is a 16-piece wall set (`autoTile` 2, like `hull_wall`) and
three floor variants.

- Walls: `assets/tilesets/tiles_ships.png` (512x896), piece m at
  x = m * 32, row y = (style * 4 + state) * 32.
- Floors: `assets/tilesets/tiles_ship_floors.png` (384x224), at
  x = state * 96 + v * 32, y = style * 32.
- States: 0 clean, 1 corruption creeping, 2 spreading, 3 consuming.

| Style | Look | Floor |
|---|---|---|
| 0 standard | the game's own hull, copied from `tiles_hull.png` | its floor |
| 1 liner | cream panels, wood trim | red carpet |
| 2 warship | olive armour slabs, hazard band | grating |
| 3 freighter | rust-orange corrugated steel, stencils | tread plate |
| 4 science | white and teal, seamless | glossy tile |
| 5 builder | pale stone-metal, gold rim, blue light (the Keeper's makers) | gold inlay |
| 6 scrap | mismatched welded plate | patched plate |

### Station shells, decayed and corrupted

- Walls: `assets/tilesets/tiles_stations.png` (512x896), row
  y = (style * 7 + state) * 32.
- Floors: `assets/tilesets/tiles_station_floors.png` (672x128), at
  x = state * 96 + v * 32, y = style * 32.
- States: 0 clean; 1 stained, 2 failing, 3 derelict (decay); 4 creeping,
  5 spreading, 6 consuming (corruption).
- Styles: 0 industrial (grey-blue grating), 1 research (white, cyan
  line), 2 bastion (dark armour, red band), 3 habitat (warm panels,
  green trim, teal carpet).

Decay is rust, grime streaks, dead lights, missing panels with wiring
showing, and cracks. Corruption is violet growth with veins, pustules
and, at the last level, the odd eye. Both are generated from the clean
tile, so any future style can be put through the same states.

### Corruption growths

`assets/structures/corruption_props.png` (256x32), 32x32, x = 0 to 224:
pustules, tendril, eye stalk, flesh mound, maw, spore sac, vein node,
taken console.

### Doors for every hull and station style

32x32, the style's colours, closed and open, put through the same states
as its walls. Wire like any door (`Door.OpenedSpriteX/Y`).

- `assets/structures/ship_doors.png` (256x224): row y = ship style * 32;
  state t at x = t * 64 (closed) and x + 32 (open); states as the ship
  walls (0 clean, 1 to 3 corruption).
- `assets/structures/station_doors.png` (448x128): row y = station
  style * 32; x = t * 64 and + 32; states as the station walls (0 clean,
  1 to 3 decay, 4 to 6 corruption).

### Variants of existing sheets

Each has its source's size and layout, so a variant keeps its SpriteX and
SpriteY and only swaps texture. Generator: `scripts/art/variants.py`.

| Source | Variants | Use |
|---|---|---|
| `tiles_ruins.png` | `tiles_ruins_overgrown.png`, `_scorched.png`, `_frosted.png` | the same ruin on a jungle, burnt or frozen world |
| `tiles_native.png` | `tiles_native_overgrown.png`, `_scorched.png`, `_frosted.png` | an abandoned, razed or snowbound settlement |
| `flora.png` | `flora_dead.png`, `flora_frost.png`, `flora_scorched.png`, `flora_alien.png` | dead, winter, burnt, and off-world colours (magenta leaves, blue wood) |
| `colony_structures.png` | `colony_structures_derelict.png`, `colony_structures_corrupt.png` | fixtures aboard a derelict or a taken ship |
| `ruin_props.png` | `ruin_props_overgrown.png` | |
| `wildlife_32x48.png` | `wildlife_corrupt_32x48.png` | animals the growth has got into |

All tile variants are under `assets/tilesets/`, structures under
`assets/structures/`, the wildlife under `assets/entities/`.

### Wildlife for the new biomes

`assets/entities/wildlife2_32x48.png` (512x144): 32x48 cells, each animal
with its second frame beside it; animal i at x = (i % 8) * 64,
y = (i // 8) * 48. Wire like `yetis.json`. Generator:
`scripts/art/wildlife2.py`.

| i | Animal | Biome | i | Animal | Cave |
|---|---|---|---|---|---|
| 0 | salt_skitter | salt flat | 12 | crystal_mite | crystal |
| 1 | obsidian_stalker | obsidian waste | 13 | glow_moth | mushroom |
| 2 | spore_drifter | fungal marsh | 14 | magma_newt | magma |
| 3 | reef_crawler | coral shelf | 15 | frost_bat | ice |
| 4 | crimson_prowler | crimson jungle | 16 | blind_eel | flooded |
| 5 | tar_lurker | tar pits | 17 | fossil_crab | fossil |
| 6 | ice_strider | methane ice | 18 | slime_blob | slime |
| 7 | dune_ray | rust dunes | 19 | root_grub | root |
| 8 | glass_beetle | glass desert | | | |
| 9 | bone_picker | bone field | | | |
| 10 | swamp_croaker | swamp | | | |
| 11 | tundra_grazer | lichen tundra | | | |

## Open questions

Each with a recommended default.

1. **Own ground tile per biome, or share `grass` and `sand`?** Default:
   own names (needed for per-biome animals), sharing sprites where the
   colour is the same.
2. **Edged ground at all?** It changes the look of every existing world.
   Default: yes, as its own step, judged from the before-and-after frames
   before anything is committed to it.
3. **Do peoples keep one masonry everywhere?** Default: yes, by
   civilisation. Alternative: by site, which gives more mixing and loses
   the recognition.
4. **Is the gate's wall reserved?** Default: yes, the dark smooth set
   appears only at the controls. Alternative: also on one or two "elder"
   ruins as a false lead.
5. **How lethal are the hunters?** Default: a pack is a hazard for an
   unarmed work party and trivial for an armed one, like the two yetis of
   `hostile_fauna`.
6. **Do harmless animals feed the colony?** Default: yes, a protein bar
   as the critter gives today, so living worlds are worth more than their
   biomass.
7. **Should `toxic_ocean` and `sludge_sea` exist without a liquid that
   hurts?** Default: no; drop W4 and B12 until there is one. It is the
   weakest addition.
8. **Should the irradiated world be landable at all early?** Default:
   never inside a safe radius, never the controls world, and its Star Map
   summary says what it is once identified.
9. **Planet portraits on the Star Map.** A portrait per world type
   would be new art; none is drawn. Default: out of this plan; raise it
   with the galaxy plan's Star Map step, where 150 identical circles are
   a known worry.
10. **Where the ruin props go.** Default: graves, urns, barrels, shelves,
    thrones and statues only inside stone and iron age ruins.
11. **Weathering by world** (snowed stone on cold maps). Default: no; it
    fights the recognition in question 3.
12. **Which new structures replace and which join?** Default: every
    history alternative joins at weight 1 beside the existing script, so
    half of stone age dwellings are farmsteads. Alternative: lower
    weights, keeping the village the norm.
13. **Do natural landmarks appear near a landfall?** Default: oasis and
    sinkhole anywhere; dens and vent fields never inside a safe radius.
14. **Is the gate vault this plan's or the galaxy plan's?** Default: the
    galaxy plan builds it in its step 4, using the style, guardians and
    props from here.

## Where the owner rewrites text

- Every biome, map and archetype name and summary; the base scenario
  names and descriptions for the mire, irradiated and rogue worlds and
  their setup scripts' landing lines.
- Every animal's name; the three hazard chapters' history text and
  datapad lines; the guardians' and vents' names.
- The style labels if they are ever shown (they need not be).
- Room names and clue lines for the new structures (barn, hall, counting
  house, crypt, cut, guard post, control hut, cells, workshop), the
  `waystone_raised` event text and the waystones' datapads, and every
  prop's name.
- The player guide's world list.

## Riskiest assumptions

- **A script can open the ground.** `quarry` and `sinkhole` assume a
  structure script can cut down a level and leave a usable stair, as
  `mine` and the underground stamps do, and that a sinkhole can find a
  cavern under its footprint on most seeds. Where it cannot, it must
  build nothing rather than a stair into rock.
- **Seven more ruin shapes fit the lore budget.** Alternatives replace,
  they do not add, so the count of stamps per site should not move; the
  larger footprints (compound, airbase) will be dropped more often on
  small maps, which is what their `small` sizes are for.
- **The floor autotile works as read.** `resolveFloorAutotileVariant` is
  in the draw path but no tile uses it, so it has never run in the game.
  Step 3 starts by proving one ground.
- **A new solid tile digs, lights and paths like rock.** Read in the
  code (only deposits are named), not tested. The faction directors' dig
  logic, the hive's and the autonz conversion may name `rock` or `dirt`
  in data or scripts; step 0's test and one soak find out.
- **`weights_as` is enough for a look-only map.** Scenarios also carry
  `supported_maps`, and setup scripts name ground tiles; a new map that
  inherits weights may be handed a scenario whose spawn rules list none
  of its tiles, which spawns nothing rather than failing. Step 0's test
  should fail on a scenario bound to a map none of whose tiles it lists.
- **Retiling a station is safe.** Code names `hull_wall` at run time
  (`faction_greyish_settle.go:513`, the ship, the build menu). If
  anything decides airtightness or ownership by that name, a green
  station leaks. Read before step 8; if it does, the palette becomes a
  primer parameter instead (about 150 lines).
- **Surface radiation makes a good world, not a tedious one.** W8 depends
  on one number and on suits. It may need the party to start with them.
- **Hunters behind hazard chapters are seen often enough.** Hazard
  chapters are rolled by weight among a dozen others, so a given world
  has wolves perhaps one time in eight. If animals should be a normal
  part of living worlds, they need a spawn rule in a non-quiet base
  scenario, and the quiet test needs a category between harmless and
  hostile.
- **`hostile_critter.basic` still works.** It is referenced by nothing
  and may have rotted against the builtins.
- **Nineteen archetypes do not thin the good ones.** At 40 systems the
  weights give three garden worlds and one living world. The `min` rule
  keeps the strange ones present, but a small galaxy has only so many
  slots.
- **The sprites read as intended at game scale** with fog and lighting.
  Everything here was judged on the sheets and in mock maps; the vmtest
  frames are the real check, and the owner's eye the final one.
- **Three new hazard chapters and thirteen maps move the pinned tables.**
  `history-dump`, the faction pace goldens and the soaks are all
  sensitive to which maps exist. This plan should land either before the
  galaxy plan re-pins them or after, not during.

## Sample images

The 2026-11-14 samples were composed from Oryx cells and no longer
apply. The generated art was checked on its sheets and in mock maps
(terrain on its ground, a room per ruin style, ground patches over an
underlay), written to `vmtest/out/` and not committed. None of it has
been seen in the running game.

## As built
