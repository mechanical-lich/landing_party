# World Generation — Developer Guide

World generation creates the multi-level map the colony is placed on. It is driven primarily by **map definitions** (`data/maps/*.json` → `internal/mapdef`) — terrain primer, size, biome map, and features — with the scenario augmenting them (extra features, spawn rules). Everything derives from the location seed, so a given seed reproduces exactly (see [Determinism](#determinism)).

---

## Z-Level Bands

The world is divided into semantic altitude bands. Each band has a range of Z indices:

| Band | Description |
|------|-------------|
| Underground | Caverns, ore deposits, rock tunnels below the surface |
| Surface | Open regolith, the main colony layer (flat) |
| Sky | Air where flat, **mountains** (solid rock + interior caverns) where terrain rises |
| Space | Vacuum cap at the very top |

Z-level metadata is stored in `internal/world/level.go`. Each `Level` struct carries its band, lighting mode, and current sun intensity.

**Band allocation** (`generation.DefaultPlanetConfig`): bedrock at z=0, an underground band (rock + caverns), the single surface near the middle, then a tall "sky" band and a thin space cap. The surface is floored at `surfaceZ >= 4` so **every** size roll keeps an underground cavern band (caverns carve z in `[2, surfaceZ-2]`) and real mining depth, where a plain `depth/2` split used to collapse them to zero on shallow maps. Planet `z` ranges are ~12–14 (moon ~10–12) to leave room for both underground and mountains.

**The surface is a single, flat, walkable z-level** — it is *not* a heightmap. The default colonist pathfinder (`internal/path`) can only change z via stairs (no ramps/slopes exist), so a varying-height surface would strand colonists on unreachable terraces.

**Mountains** rise *above* the flat surface instead: where a low-frequency 2D noise field exceeds a threshold, the sky band is filled with solid rock (`PlanetPrimer` + `mountainHeight`), carved with interior caverns from the same 3D cave noise. At the colony layer a mountain reads as a rock obstacle you path around; its interior is reached exactly like the underground — mine into the base and build stairs up (building a stairs tile auto-carves its matched pair through rock). Params (per map `terrain_params`): `mountain_frequency` (~fraction of the map that is mountainous, default 0.15; Perlin concentrates near its midpoint, so the noise is spread before thresholding and the fraction is approximate) and `mountain_scale` (range breadth). Peak height is capped so the space layer stays clear. Note mountain and underground cave systems are separated by the solid surface layers today; through-surface shafts linking them would be a future addition.

---

## Tile Definitions

Tiles are loaded from every `*.json` file in the `data/tiledefinitions/` directory (not a single file), each an array of `TileDefinition` objects (`name`, `layer`, `solid`, `variants`, `resource`, …). The **layered** tile model gives every cell a `Floor` and a `Middle` slot; a tile paints into the slot its `layer` field names. Mineable deposits are identified in code (`world.DepositDrop` / `world.IsDepositTileName`), not by a tile field. See **[Tile Definitions](tile_definitions.md)** for the full schema, loader, and how to add a tile.

---

## Level Generation

Generation runs in three phases (`internal/generation/`):

1. **Primer**: paints a default tile per terrain kind so a column has reasonable defaults even without a biome map.
2. **Biome application**: if the map defines a `biome_map`, each surface column samples temperature/humidity noise and the nearest-matching biome's `rules` paint the entire vertical column. See [Biomes](biomes.md).
3. **Features**: map-, scenario-, and biome-level `features` (ore veins, radiation pockets, scattered entities) are placed in order. A feature's `count` may be a fixed number or a rolled `[count, count_max]` range, and the areal kinds are additionally scaled by map area so density stays constant across the size roll — see [Scenarios → Feature Specs](scenarios.md#feature-specs).

Surface variation is driven by **Perlin noise**; underground levels use a cavern-carving algorithm. Generation parameters (size, primer, noise scale, cavern density, features, mountains) live per map in `data/maps/*.json`; a scenario can layer on extra `features` — see [Scenarios](scenarios.md#features).

### Determinism

Generation is fully reproducible from a location's seed:

- Each location derives its size and terrain from `seed`; primers seed their Perlin/RNG sources from it.
- Feature placement, station layout, and setup/structure scripts draw from a single seed-derived `*rand.Rand` (never the global RNG), so the same seed reproduces the same map. A biome feature with a `stream` is the exception: it is placed last, from a source of its own (seed and stream name), so adding it moves nothing else (`TestStreamFeaturesLeaveTheRestAlone`).
- Tile **variant** selection is hashed from tile position (`world.TileVariantAt`) rather than drawn from an RNG, so it stays reproducible even though primers paint across multiple goroutines.

The only intentionally non-reproducible generation randomness is gameplay-time deposit richness for mined rubble (`world.RollDepositRichness`), which is created during play rather than at generation.

### Spawnables and regrowth (while a site is played)

A biome lists what may appear on its open natural ground while its site is
played: `spawnables` in `data/biomes/*.json`, each a `blueprint`, a `max`
standing in the biome's columns and a `per_day` (DRAFT numbers: plants up
to their scatter `count`, a tenth of it a day; the critter, 8 at 6 a day, in
plains, forest, alien forest, tundra and the crystal field;
`tutorial_plain` has none). `MainState.stepSpawnables` (`game/spawnables.go`)
checks once an hour of the campaign clock (750 ticks): under its max, each
spawns `per_day` / 24 on average. A spawn goes on **natural ground**
(`naturalGround`: the floor is one of the biome's surface tiles, nothing
solid in the tile; a built floor, a wall or the hive's resin is not), with
nothing on the tile or beside it. Each check draws from a source of its own,
seeded by the site's seed, the biome, the blueprint and the hour
(`spawnRand`), as the wild crops' `stream` does, so a seed plays the same
and no other draw moves. The ship and a level whose game master is quiet
(`suppressSpawns`) spawn nothing.

Wildlife is the biomes' now: the scenarios that spawned the critter
(`earth_like`, `frozen_calm`, `alien_wilds`, `crystalline_blight`) no longer
list it, and the game master's `hostiles` leaves wildlife (faction
`wildlife`) out of `hostile_max`, so critters never hold a scenario's waves
back and waves never crowd the critters out.

Gathered plants regrow by the campaign clock (`stepRegrowth`): a picked
fruit tree or wild crop after 4 days, and since spawnables a felled tree's
stump (`round_tree_stump`, `pointed_tree_stump`,
`frosted_pointed_tree_stump`, `orange_tree_stump`, `spikey_tree_cut`) after
8 (DRAFT), each only where its ground is still natural. Cut alien flora and
a tapped resin bloom do not regrow; the alien forest's spawnables bring
alien flora back.

---

## Planet Generator

`make run-planet-generator` (or `go run ./cmd/planet-generator -map earth_like -scenario earth_like -seed 42`) opens a tool for trying generation options. It edits private copies of a map and scenario, so nothing in `data/` changes, and generates through the same `MainState.generate` path as the game (`internal/game/planet_lab.go`).

- **Options (left):** map, scenario, seed, size, primer params, biome map, features, spawn rules, lighting. Changes regenerate automatically when the mouse is released. Sliders for primer params come from the `primerParams` table in `cmd/planet-generator/options.go`, so add new primer params there too.
- **Simulation (top):** run/pause (Space), step (`.`), speed (1/2/3). This runs the game's real systems.
- **Dummy colonists:** Place Colonist (C), then click a walkable tile. They are ordinary workers in a "Lab Colony" settlement. Click any entity to inspect its AI state, task, needs and target, and turn on Paths to see its route.
- **Camera:** WASD, Q/E, scroll to zoom, as in the game. `Level.RevealAll` removes fog of war for drawing only, so FOV and AI behave as they do in the game. Fullbright also ignores lighting, so caverns stay visible.

---

## Lighting

Sun intensity is calculated per-turn in `internal/world/level.go` based on the lighting mode:

- `day_night`: intensity follows a sine curve over the day cycle. Full daylight at noon, darkness at midnight.
- `fixed`: intensity held constant at a configured value.
- `pitch_dark`: intensity is always 0; only placed `work_light` entities provide illumination.

Visibility range for colonists and the player camera is derived from ambient intensity plus any local light sources.

---

## Adding a New Tile Type

See **[Tile Definitions → Adding a Tile](tile_definitions.md)**. Once defined, reference the tile from a biome's `rules` ([Biomes](biomes.md)), a feature's `params` (e.g. `ore_vein`'s `tile`), a `spawn_rules` `tiles` list, or generation code in `internal/generation/`.
