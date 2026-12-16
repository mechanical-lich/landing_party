# Derelicts and corruption plan

Status: plan, first decisions settled (see Decisions); stage 1 built (see
"As built (stage 1)"). Written
2026-12-02 against dev at 45ea2d4. It uses the art recorded in
`content_variety_plan.md` ("More variety, drawn ahead") and
`ship_stations_art.md`, and builds what `ftl_travel_plan.md` left out of
scope: derelict and cult-ship scenarios.

## Goal

- **Ships and stations to find,** in different makes and in different
  conditions: sound, decayed, or with something growing in them.
- **Corruption as something that happens in play,** not only a look: the
  growth the art shows at three levels.
- **The setting's scenarios made playable** (`setting_lore.md`): haunted
  ships, ships where cryosleep failed, possessed and cult ships.

## What exists today

- **Wrecks on worlds:** `crashed_ship` builds several ship classes as
  ruins from section scripts (bridge, cryo bay, cargo, armoury, engine,
  hangar, quarters, reactor), with a damage level and a crew state. All
  use one hull tile set.
- **One abandoned station,** built from module scripts (dock, generator,
  lab, medbay, archive, botany and others), with decks. One look.
- **Derelicts from bad hops** (FTL stage 6): a rival ship lost to a hop
  leaves a `crashed_ship` at its destination, sometimes with the cryo bay
  still full.
- **A haunting aboard the player's ship** (FTL stage 5): a found thing
  the crew will not work near, cleared by an order. Also "something comes
  through", corrupt and turned robots, and people marked or changed.
- **A mission's derelict** (expedition stage 3) with survivors in pods.
- **Spreading ground already exists** for two factions: the hive's resin
  and the autonz's wire grow tile by tile and change what stands on them.
- **The setting** says the other reality corrupts, that the game's voice
  never confirms anything supernatural, and that threats from it are
  rare.
- **Art drawn, none wired:**
  - seven ship hull styles (standard, liner, warship, freighter, science,
    builder, scrap) with walls, floors and doors, each clean and at three
    corruption levels;
  - four station shells (industrial, research, bastion, habitat), each
    clean, at three decay levels and at three corruption levels;
  - corruption growths (pustules, tendril, eye stalk, flesh mound, maw,
    spore sac, vein node, taken console);
  - derelict and corrupt versions of the colony's fixtures and of all
    120 ship stations; corrupt wildlife; corrupt robots (wired).

## Design

### 1. A derelict is a make, a condition and a story

Every ship or station the player finds is rolled from three things:

- **Make:** its hull style or station shell. It says who built it and
  what it was for: a liner, a warship, a freighter, a research station.
- **Condition:** how decayed it is and how corrupted it is. These are two
  separate scales, because the art has both.
- **Story:** what happened aboard. The story sets who or what is still
  there, what is worth taking and what the datapads say.

### 2. Decay

Decay is age and neglect. It is rolled when the place is made and does
not change during a run.

| Level | What it means in play |
|---|---|
| Clean | Recently left, or still kept. Power is on, doors work, defences and robots may be live, sleepers may still be alive. |
| Stained | Left for years. Some systems dead; most rooms whole. |
| Failing | Left for decades. Breached sections, dead doors that must be forced, little power. |
| Derelict | Left for centuries. Open to space in places, stripped or collapsed, almost nothing works. |

The older the place, the less is intact, and the older and rarer what
does survive. Ship hulls have no decay tiles of their own; an old ship
shows its age in breaches, debris and derelict fixtures.

### 3. Corruption

**What it is, to the crew:** a growth. Violet, veined, and at its worst
watching. The game never says what it is or where it is from
(`setting_lore.md`, decision 8); the crew and the datapads guess.

**In play** (decisions 1 to 4):

- **It has sources.** A corrupted place has a few growths that feed it
  (vein nodes, maws).
- **It spreads from them,** slowly, tile by tile, as hive resin does. The
  three levels are how much of a place it holds: creeping, spreading,
  consuming.
- **It changes what it covers:** walls, floors, doors and fixtures take
  their corrupt look; a console becomes a taken console; a robot left in
  it goes wrong; animals in it become the corrupt kind.
- **It works on people near it:** unease first, then the same outcomes an
  awake hop gives (shaken, marked, changed), rolled per person by time
  spent close.
- **It can be removed:** kill the sources and what they fed dies back.
- **It can travel:** rarely, something brought back from a corrupted
  place starts it aboard the player's ship.

### 4. Stories

Draft list, every name for the owner. Each sets inhabitants, loot and
what the place's datapads tell.

| Story | Condition | Who is there |
|---|---|---|
| Abandoned in good order | clean to stained | nobody; things left stowed |
| Lost to an accident or attack | failing to derelict | the dead; scavenging animals; sometimes live defences |
| Cryosleep failed, long ago | failing, some corruption | descendants of the crew, changed over generations |
| Still asleep | clean to stained | sleepers in pods, who can be woken and join |
| Haunted | any decay, creeping | nobody alive; the place itself is wrong, and people aboard suffer for it |
| Possessed | spreading | the crew, still moving, no longer themselves |
| A cult | clean to stained, creeping | living people who made meaning of it; not always hostile at first |
| Consumed | consuming | growths, corrupt animals, and what came through |
| Machines woke | any | autonz sleepers and enforcers, as today |

### 5. Where they are found

- **On worlds,** as crashed ships are today, now in every make and
  condition.
- **In space,** as a place the ship can dock with and board: a ship
  adrift, a station in orbit. The abandoned station is the first of
  these.
- **From history:** a dead star-age people leaves ships and stations in
  its own makes, decayed by how long ago it fell.
- **From play:** a rival ship lost to a hop, a mission's derelict, a
  colony ship from an earlier crossing.
- **The builder make** (pale stone-metal, gold rim) is for the gate
  builders' own vessels and is rare.

### 6. What a derelict is worth

- **Salvage:** materials, fixtures and parts, more from a cleaner place.
- **People:** sleepers who join.
- **Knowledge:** logs and datapads that say what happened, and sometimes
  where something else is.
- **Risk against reward:** the most corrupted places hold things found
  nowhere else, and cost the people sent in.

### 7. Ships that came back wrong, as actors

Later, and its own stage: a possessed or cult ship that travels, as rival
fleets do, and is met in space or arrives at a world
(`setting_lore.md`: "as actors, not only as wrecks"). Rare, by the
setting's rule that the minority stays rare.

## Stages

1. **Makes and conditions, as looks:** every hull style, station shell,
   door, fixture and station sprite wired with its states; the wreck and
   station scripts take a make, a decay and a corruption level; existing
   wrecks and the abandoned station roll them. No new rules.
2. **Decay in play:** what each level does to power, doors, breaches,
   defences and loot. More station layouts from the existing modules.
3. **Derelicts in space:** ships adrift and stations in orbit as places
   to board, from history and from play.
   (2026-12-13) A ship adrift is meant to be an entry with no owner in
   the campaign's one list of ships (`multiple_ships_plan.md`, the
   2026-12-13 decision and its follow-up stage "every ship in the one
   list").
4. **Corruption in play:** sources, spreading, what it changes, what it
   does to people, removing it.
5. **Stories:** the table above, with their inhabitants and datapads.
6. **Corruption that travels,** aboard the player's ship and in a colony;
   **claiming a cleared station.**
7. **Ships that came back wrong, as actors.**

## Decisions (owner, 2026-12-02)

1. **Corruption spreads from sources** while the player is there: slowly,
   tile by tile, as hive resin does.
2. **Near it, people feel unease, then meet the FTL outcomes:** a mood
   cost first; with time close to it, the rolls an awake hop gives
   (shaken, marked, changed). One set of rules for both.
3. **It can reach the player's ship or colony, rarely,** through
   something brought back from a corrupted place.
4. **It can be removed by killing its sources;** what they fed dies back,
   so a corrupted derelict can be cleaned and used.
5. **A cleared station can be claimed; a ship cannot.** A sound or
   cleaned station becomes one of the player's places, like an outpost in
   orbit. Ships stay salvage; owning more than one ship is its own plan.
   Amended the same day by `multiple_ships_plan.md` (decision 1): a
   sound or cleaned derelict ship can be repaired into one of the
   player's ships under that plan.
   (2026-12-13) Claiming a ship adrift changes its owner in the
   campaign's one list of ships (`multiple_ships_plan.md`, the 2026-12-13
   decision and its follow-up stage).
6. **A cult is wary and can turn:** it starts neutral or welcoming and can
   be traded with. Staying, taking its things or refusing it turns it.
   Some want the player's people to join.
7. **Decay is fixed:** a place keeps the age it was made with.
8. **Corruption is a minority:** roughly one derelict in five has any, and
   consuming is rare.

## Open for the build

- What claiming a station gives: room to build, its working fixtures, a
  place people live. It needs the outposts idea from
  `simulation_direction.md` ("The player's footprint"), which is not
  built.
- What a cult wants, how its stance is kept (the pairwise relationships
  of `civilizations_plan.md` when that exists; a simple stance before),
  and what "join" costs the player.
- The rates: how fast corruption spreads, how close is near, how long
  before the rolls start.
- What starts corruption aboard the player's ship, and how the player is
  warned.
- How docking with a ship or station in space works on the Star Map.

## Out of scope

- Crew jobs at ship stations (`ship_stations_art.md`); its own plan.
- The new biomes, caves and wildlife (`content_variety_plan.md`).
- The player's own vessels taking the hull styles; a small plan of its
  own.
- Naming or explaining what the growth is.

## As built (stage 1)

Built 2026-12-13 on `claude/derelicts-1-396c93` from dev c8b7b7a.
Developer docs: `lore.md` "Derelict looks", `structure_scripts.md`
(`dress_place`, `crashed_ship`), `tile_definitions.md` (`base`),
`the_ship.md` (looks), `vmtest.md`; player docs: `dangers_and_ruins.md`
"Makes and condition". Every name, label, description and number is DRAFT.

### What was built

- **A make, a decay and a corruption for every wreck and the abandoned
  station**, rolled from the place's own seed (`internal/derelict`,
  `data/derelicts.json`). Decay (clean, stained, failing, derelict) and
  corruption (none, creeping, spreading, consuming) are separate scales.
- **Tiles**: 112 tile definitions, every ship hull style at its four
  states and every station shell at its seven, walls and floors
  (`data/tiledefinitions/zzzz_derelicts.json`, written by
  `scripts/derelict_looks.py`). Each is a look of `hull_wall` or
  `hull_floor` (`base`): a rule that names a hull tile holds on it.
- **Doors**: 56 door blueprints (`data/blueprints/structures/derelicts.json`),
  every make at every state. A place's airlocks and blast doors are drawn
  as its make's door in place, keeping what they are.
- **Fixtures**: the colony's fixtures (`colony_structures`) and the 126
  ship stations take their derelict or corrupt look by sheet swap, the
  mechanism of `looks.go`, whichever place they stand in.
- **Growths**: the eight drawn growths as blueprints, inanimate, not
  solid, doing nothing; laid on corrupted floor once the site is built.
- **Scripts**: `crashed_ship` takes `make`, `decay`, `corruption` (and
  `looks: "none"`) and dresses itself last (`dress_place`); the station
  takes them in its terrain params (`generation.DressStation`).
- **Every existing place rolls**: wrecks on worlds (history stamps), a
  rival lost to a bad hop, a mission's derelict, a station's docked wreck,
  and the abandoned station. Not the saucer (a grey ship, its own hull;
  the greys' landing scar reads its walls by name) and not the living
  rival ship a boarding builds (`looks: "none"`).
- **Shown** only as what is drawn and the tile and fixture names on hover
  ("Liner deck, overgrown", "Research station wall, stained", "Vein
  knot"). No panel.

### Makes and levels

| Kind | Make (row) | States | Walls | Floors | Doors |
|---|---|---|---|---|---|
| Ship | standard 0, liner 1, warship 2, freighter 3, science 4, builder 5, scrap 6 | 0 clean, 1 creeping, 2 spreading, 3 consuming | `tiles_ships`, piece m at (m * 32, (row * 4 + s) * 32) | `tiles_ship_floors`, (s * 96 + v * 32, row * 32) | `ship_doors`, closed (s * 64, row * 32), open + 32 |
| Station | industrial 0, research 1, bastion 2, habitat 3 | 0 clean, 1 stained, 2 failing, 3 derelict, 4 creeping, 5 spreading, 6 consuming | `tiles_stations`, (m * 32, (row * 7 + s) * 32) | `tiles_station_floors`, (s * 96 + v * 32, row * 32) | `station_doors`, closed (s * 64, row * 32), open + 32 |

Tile names: `ship_<make>_wall_<s>`, `ship_<make>_floor_<s>`,
`station_<shell>_wall_<s>`, `station_<shell>_floor_<s>`; doors
`ship_<make>_door_<s>`, `station_<shell>_door_<s>`. Fixtures:
`<sheet>_derelict`, `<sheet>_corrupt` beside `colony_structures` and
`ship_stations`. Growths on `corruption_props` at x = 0 to 224:
`growth_pustules` (Pustules), `growth_tendril` (Tendril),
`growth_eye_stalk` (Stalk), `growth_flesh_mound` (Mound), `growth_maw`
(Maw), `growth_spore_sac` (Spore sac), `growth_vein_node` (Vein knot),
`growth_taken_console` (Overgrown console).

How a place is drawn:

| | Ship | Station |
|---|---|---|
| Walls and floors | the make, at the tile's corruption (clean where there is none) | the shell, at the tile's corruption, else the place's decay (one tile in four a level cleaner) |
| Doors | the make's, at the tile's corruption | the shell's, at the tile's state |
| Fixtures | corrupt on a corrupted tile; else derelict from failing on | the same |
| Growths | on corrupted floor | the same |

A tile's corruption: the place has sources (a vein knot or a maw in turn,
the level times its floor tiles over 150, at least the level); a tile is
the place's level less one for every 3, 5 or 7 tiles (creeping, spreading,
consuming) from the nearest source on its deck, its edge ragged by up to a
tile and a half; a consuming place is at least creeping everywhere.
Growths: 3, 6 and 12 percent of corrupted floor by state, creeping only
pustules and tendrils, spreading adds mounds and spore sacs, consuming adds
stalks and, rarely, an overgrown console.

### The roll (draft odds, `data/derelicts.json`)

Drawn from a source of its own seeded from the place's seed (a wreck's
stamp seed mixed with its rect; the station's level seed), never from a
shared one: the make, the decay, whether corrupted, how far, all four
always drawn, then the params override.

| Ship make, by class | standard | liner | warship | freighter | science | builder | scrap |
|---|---|---|---|---|---|---|---|
| scout | 30 | 3 | 10 | 8 | 27 | 2 | 20 |
| freighter | 20 | 8 | | 55 | | 2 | 15 |
| colony | 40 | 35 | | | 10 | 2 | 13 |
| warship | 20 | | 65 | | | 2 | 13 |
| mothership | 30 | | 50 | | | 2 | 18 |
| other | 30 | 10 | 10 | 18 | 14 | 2 | 16 |

| Station shell, by purpose | industrial | research | bastion | habitat |
|---|---|---|---|---|
| research | 15 | 70 | | 15 |
| garrison | 20 | 10 | 70 | |
| habitat | 15 | 15 | | 70 |
| refinery, shipyard | 75 | | 15 | 10 |
| relay | 45 | 40 | 15 | |
| other | 35 | 25 | 15 | 25 |

| | clean | stained | failing | derelict |
|---|---|---|---|---|
| Ship decay | 15 | 35 | 30 | 20 |
| Station decay (at least its history's station damage) | 10 | 35 | 35 | 20 |

Corruption: 20 percent of places (decision 8), then creeping 60, spreading
30, consuming 10 (consuming in 2 percent of places). The builder make is 2
percent of wrecks.

### Choices on open points (drafts for the owner)

1. **Make by class and purpose**: a warship is mostly the warship make, a
   research station mostly the research shell; the tables above.
2. **A station's decay is at least its history's damage** (a breached or
   lost station is never clean); a ship's decay is independent of its crash
   damage (damage is the crash, decay is the years).
3. **A ship's age**: stained looks as clean; failing and derelict turn its
   fixtures derelict. No new breaches or debris: those would move the
   layout.
4. **Corruption over decay** on a station tile: a corrupted tile shows the
   growth, not the rust (the art has no tile with both).
5. **Where the growth is**: sources and distance, as the plan's spreading
   (decision 1) will work, so stage 4 can start from what is drawn.
6. **The overgrown console** is a growth standing on its own, not a console
   replaced: replacing would change what can be used and taken.
7. **Names**: the builder make reads "Pale" (the crew cannot know who built
   it); the eye stalk "Stalk", the vein node "Vein knot", the taken console
   "Overgrown console"; descriptions say what a crew sees.
8. **The saucer and a boarded rival keep the plain hull.**

### What differs from the plan, and why

- **The growths are placed last.** Laid with their wreck, they took tiles a
  later feature of the same site would have used: on one history site a
  zombie and some alien alloy moved (found by the layout test). They now
  wait on the level (`Pending`) and go down once the site is built, each
  only on a tile still free, so nothing the site places moved.
- **The station is dressed after its setup script**, for the same reason:
  the setup's mutants and lockers are placed first.
- **Spawn rules and the station's checks read a tile's base**: a station
  floor restyled from `hull_floor` still lets the station's mutants and the
  scenarios' spawns appear on it.
- **The standard make is renamed too** (`ship_standard_*`, drawn from
  `tiles_ships` row 0, a copy of `tiles_hull`): a wreck docked inside a
  station then keeps its own make when the station is dressed.

### Not built

Stages 2 to 7. Decay does nothing to power, doors, breaches, defences or
loot; corruption does not spread, harm or change anything; the growths do
nothing. No ships adrift or stations in orbit, no stories, no claiming. No
hull breaches on stations or derelicts beyond what was there. The colony's
own hull and the player's ships are untouched.

### Known problems

- **Wrecks on worlds have no doors**: `crashed_ship` cuts doorways. Only a
  wreck docked at a station has doors (its hangar's blast doors), so the
  ship door art is seen there and in vmtest; the station's own airlocks and
  blast doors show the shell's.
- **A growth takes its tile once placed**: in play, a beam-down, a drop or
  a spawn looking for a free tile passes over one, as it would over any
  fixture. Placing them last keeps the site's own build as it was.
- **The station's stairs, wires and rubble keep their own tiles**: only the
  hull is restyled.
- **The hover reads the plain hull as "hull_wall"** (it has no label; as
  before).

### Art

Used: `tiles_ships.png`, `tiles_ship_floors.png`, `tiles_stations.png`,
`tiles_station_floors.png`, `ship_doors.png`, `station_doors.png`,
`corruption_props.png`, `colony_structures_derelict.png`,
`colony_structures_corrupt.png` (now in `data/assets.json`), and the ship
stations' looks already wired. Every cell used is drawn and inside its
sheet, and each lines up with its clean cell (drawn area within 2 px across
states; checked by a script, not in the repo).

Nothing is missing. The photosynthesis pool's derelict and corrupt looks,
cell (224, 128) of `colony_structures_derelict.png` and
`colony_structures_corrupt.png`, were drawn by hand on dev 489fd3d (merged
here); the pool takes them like any fixture (vmtest frame `pool_looks`).
The same sheets' cells (192, 320) and (224, 320), the straw floor's tile
cells, stay empty by design: tiles take no fixture looks.

Not used: `wildlife_corrupt_32x48.png` (corrupt wildlife is out of scope),
`ruin_props_overgrown.png` and the other variant sheets.

### Checks

After merging dev 489fd3d (the pool's art) and taking the pool off the
missing looks (fafeaa9): `make test` passes (2m45s), `make vmtest-all`
78 of 78 pass (3m15s), with the new frame `pool_looks` in `derelicts`.
The soaks were not rerun: two sprite cells and one look entry cannot move
them, and the 7f289ea soak stands. Before that:

Logs under `.claude/checks/<commit>/` in the main checkout. Code and data
are final at 7f289ea; later commits change docs only.

- `make test` (7f289ea): passes (1m50s). The first run failed
  `TestContentShipsBuild` on its 100 ms budget (a colony ship built in
  148 ms with ten test processes running; `make-test-run1.log`); alone the
  test takes the same on this branch and on dev (1.2 s), and the look adds
  about 0.05 ms to a build. A second run passed (`make-test.log`).
- `make vmtest-check` (7f289ea): ok. `make vmtest-all` (7f289ea): 78 of 78
  pass, new script `derelicts`. Against dev c8b7b7a's run, the frames that
  moved show a wreck or the station: `lore_station` (all), `lore_ship`,
  `lore_hazard`, `lore_xenos`, `lore_autonz`, `expedition_mission` (its
  derelict rolls scrap, spreading). Also moved, and not from this stage:
  `tutorial` from s18 and `expedition_opening` part_freed (dev differs from
  itself between two runs at the same frames), `race_autonz` and
  `factions_greyish` (states identical, pixel noise), `lives_family` (two
  names in a message in the other order).
- `make soak` (7f289ea) against dev c8b7b7a (`.claude/checks/c8b7b7a/soak.log`,
  soaked from a worktree of dev): both pass, every table row identical.
  dev's first soak log had another process's output written into its
  autonz table (kept as `soak-run1-interleaved.log`); it was run again.
- `TestDerelictLayoutUnchanged`: the golden was written twice on dev with
  the same result.

