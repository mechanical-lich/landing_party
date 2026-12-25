# Developer Guide

Architecture notes, system references, and guides for extending the game.

## Guides

- [Entities & Blueprints](entities.md) — adding and configuring entities via JSON
- [Colonist Lives](lives.md) — the humans' age, origin, traits and past (`data/lives.json`), the sleepers' stasis pods, waking, grave markers
- [The Expedition's Setup](expedition.md) — New Expedition's Vessel, Mission and Crew rows, `data/expeditions.json`, the crew's lean, the hold per vessel, a hull per vessel (`data/hulls.json`)
- [Wounds and the Medic](wounds.md) — named wounds from hits (`data/wounds.json`), their slowing, healing and worsening, being down and carried, the Medic and the treatment bed, medkits, the pod's pause (wounds plan, stage 1); infection, death of a wound, lasting marks, Legends and worry (stage 2); feeding the downed, and sickness (`data/sickness.json`: Blood fever, Radiation sickness; stage 3, pieces 1 and 2)
- [Surrender and the brig](prisoners.md) — a rival ship's crew surrendering or fighting on at a claim, the downed spared and taken alive, prisoners, the brig's cells and makeshift cells, let out, release, keep (`data/prisoners.json`; getting a ship plan, stage 2)
- [Task looks](task_looks.md) — the task squares' families, colours and icons and the cursor's look in each mode (`data/task_looks.json`): the label by the cursor, the build ghost, the drag box, the task named on hover
- [Farming](farming.md) — the algae vat, the Farmer and the Refiner, algae as food, the digester, the food line (farming plan, stage 1); crops, plots and trays (stage 2); animals, pens, feed, breeding, produce and slaughter (stage 3)
- [Materials](materials.md) — wood and fruit, the forage order, furniture of wood, the hive's and autonz' conversion (materials plan, stage 1); fibre, resin and hide, the loom, press and tannery, cloth for sleeping bags and medkits (stage 2)
- [Colonist Layers](colonist_layers.md) — the 32x48 layered colonist sheets, the manifest, drawing order and the doll viewer
- [AI Systems](ai.md) — worker AI states and faction hostile behavior
- [Buildings](buildings.md) — adding buildable structures
- [Taking things apart](take_apart.md) — the Take apart order: the work, what comes back (`data/take_apart.json`), what is refused, what counts as the player's own (dismantling plan, stage 1)
- [Crafting](crafting.md) — workbenches, recipes, and items
- [Research](research.md) — adding technologies to the tech tree
- [Scenarios](scenarios.md) — scenario configuration, biome maps, spawn rules, and setup scripts
- [Stamps](stamps.md) — hand-authored multi-tile templates painted during world generation
- [Biomes](biomes.md) — biome definitions, terrain rules, and biome-specific features
- [World Generation](world_generation.md) — Z-levels, terrain, and lighting
- [Structure Scripts](structure_scripts.md) — procedural structure generation via mechanical-basic scripts; quest-target binding
- [Tile Definitions](tile_definitions.md) — the `data/tiledefinitions/` catalog, load order, the `empty` sentinel invariant, and save portability
- [Names](names.md) — `data/names.json`, the `<type>` placeholder pattern for blueprints, seeded vs unseeded generation, and epithets
- [Lore & History](lore.md) — the generated history, its data files, the star date, lore flags for scripts, live history, Legends and history quests
- [Rival Factions](factions.md) — enemy presences on the campaign: `data/factions.json`, the daily step, seeding, visibility, Legends events
- [Campaign & Overworld](campaign.md) — the ship hub, Star Map, fuel travel, beaming, quests, and multi-location persistence
- [Tutorial](tutorial.md) — the guided first landing: step data, the director, ui.* flags, highlights, the Training Ground
- [VM Play-Testing](vmtest.md) — run the real game headless from a script, read its frames and state, diff two runs
- [Audio](audio.md) — the mixer/music engine, positional SFX, entity & material sound resolution, buses/volumes, and `data/audio.json`

---

## Running the tests

`make test` runs every package. The game and campaign packages run as one
process per CPU each (`scripts/test_par.sh`): their tests share package
globals and chdir, so they cannot be `t.Parallel`, but separate processes
share nothing but the disk. The tests are dealt to the processes longest
first, by the times the last run recorded in `.cache/test_times/`
(gitignored). `make test-game` runs the game package alone;
`TESTFLAGS=-test.short` skips the long builds, `TESTFLAGS=-test.run=Foo`
narrows it, `TESTJOBS` sets the process count.

Because the processes deal the tests differently each time, a test must not
depend on what ran before it in its process:

- Don't leave a package global changed. Restore it with `t.Cleanup`.
- Seed the global `math/rand` source (`seedGlobalRand`) when the test needs
  particular rolls (names, stats, traits), unless a `WorldManager` seeds it.
- Data paths are absolute in the game package (its `TestMain`), so a
  `t.Chdir` into a temp dir doesn't turn a data read into its defaults. A
  new path variable belongs on that list.

`go test -test.shuffle=on` (or `make test-game TESTFLAGS=-test.shuffle=on`)
flushes out an order dependence.

Name a Go file, test file or test for its subject, not for the plan
stage, part or fix that added it: `ships_transfer.go`,
`ships_transfer_test.go` and `TestPartsRule`, not `ships_stage4.go`,
`materials4_test.go`, `fix_stack_counts_test.go` or `TestStage4PartsRule`.
A later stage's work on the same subject goes in that subject's files.
`TestFilesNamedBySubject` (game package) enforces it.

The game package's `TestMain` is in `main_test.go`. Helpers that tests of
more than one subject use live in `helpers_<subject>_test.go`: setup
(content tables, real costs, isolated settlements, seeded rand), ship,
crew, e2e (the hand-built colony), background (several planets live),
lore, hazard, derelict, hive, faction, runs (race and observer runs) and
soak. Look there before writing a new fixture; a helper only one file uses
stays in that file. The game tests stay in `package game`: they reach
into unexported state too much for an external `game_test` package or a
helper package to pay (one cluster needed some fifty private names).

The structure and setup scripts' bindings are their own package,
`internal/sitescript`, and the tests of what a script lays down (the
content tests) are there, in `package sitescript_test` with their own
`TestMain`. The helpers both they and the game's tests build structures
with (open ground, the data a stamp needs, a checked build, a charted
site's terrain, wall posts) are in `internal/sitescript/sitescripttest`.
A test that needs a `MainState` (a site built through a scenario, a
hazard hurting a colonist) stays in the game package.

---

## Architecture Overview

The game uses an **ECS (Entity-Component-System)** architecture provided by `mlge` and `ml-rogue-lib`.

| Layer | Location |
|-------|----------|
| Components | `internal/components/` |
| Systems | `internal/systems/` |
| AI state handlers | `internal/ai/` |
| Game loop & state machine | `internal/game/` |
| Campaign / overworld model | `internal/campaign/` |
| Shared stockpile accessor | `internal/storage/` |
| Level swap / lifecycle | `internal/game/world_manager.go` |
| Generation templates/tuning | `data/location_templates.json`, `data/quest_templates.json`, `data/generation.json` |
| Entity blueprints | `data/blueprints/` (entities, items, structures) |
| Build data | `data/build.json` |
| Crafting recipes | `data/crafting_recipes.json` |
| Research data | `data/research.json` |
| Scenario data | `data/scenarios/` |
| Scenario setup scripts | `data/scripts/scenarios/*.basic` |
| Structure generation scripts | `data/scripts/structures/*.basic` |
| Biome definitions | `data/biomes/` |
| Tile definitions | `data/tiledefinitions/*.json` |
| Name pools | `data/names.json` |
| Asset references | `data/assets.json` |
| Engine config | `data/config.json` |

All content (entities, buildings, crafting, research, scenarios, biomes) is **data-driven via JSON**. Adding new content typically requires only a JSON edit (and possibly a `.basic` script for scenarios or structure generation) — no Go code change.

### Blueprint Loading

`cmd/game/main.go` loads the entire `data/blueprints/` tree at startup via `factory.FactoryLoadDir`. The directory layout is convention only — every `.json` file under that path is read and merged into a single blueprint registry keyed by ID. Files are typically organized as:

```
data/blueprints/
    entities/      # colonists, aliens, critters, flora
    items/         # weapons, armor, consumables, resources
    structures/    # workbenches, doors, furniture
```

Blueprint IDs must be globally unique across the tree.
