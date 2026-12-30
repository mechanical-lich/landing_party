# Derelicts and corruption plan

Status (corrected 2026-12-23): first decisions settled (see Decisions);
stages 1 and 2 built (see "As built (stage 1)" and "As built (stage 2)"); of
stage 3, ships adrift are built under `getting_a_ship_plan.md` stage 3, and
stations in orbit as places to board are not. Stages 4 to 7 not built.
Written 2026-12-02 against dev at 45ea2d4. It uses the art recorded in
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

> **Note, 2026-12-23:** all of this is wired since stage 1 (hulls, shells,
> doors, growths, derelict and corrupt fixtures), except the corrupt
> wildlife, which is still in no data file.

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

## Decisions on stage 2 (owner, 2026-12-15)

Answers to the stage 2 questions, in the owner's words (put to the owner by
the coordinating session):

1. A clean station's power: "This is a good content option. Sometimes it
   starts off and sometimes it's on. Could be something that's dependent on
   the scenario."
2. Sentry turrets as the defence: "Yes"
3. Doors on wrecks on worlds: "Sometimes"
4. The Star Map hinting at a site's condition: "Yes"
5. "Should a clean station's rooms have working doors? They're open
   doorways today." "Yes"
6. Salvaging fixtures and parts: the owner asked what was meant. Not
   decided; left open (see "Open for the build").
7. The draft numbers: "Yes for now"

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
- Salvage of a derelict's fixtures and parts (the plan's "more from a
  cleaner place"): nothing in play takes a fixture or a part apart today,
  so stage 2 applies the curve to what containers hold. Whether the crew
  should break down a derelict's fixtures for materials and parts, and
  get more from a cleaner place, is the owner's to decide (asked
  2026-12-15).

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

> **Note, 2026-12-23:** this list is as of stage 1. Stage 2 below made decay
> act on power, doors, breaches, turrets and loot; ships adrift, and
> claiming one, are built under `getting_a_ship_plan.md` stages 1 and 3.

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

**Redrawn 2026-12-19, cells unchanged.** The decayed and corrupted looks
(the four tile sheets, both door sheets, `colony_structures_derelict` and
`_corrupt`, `ship_stations_derelict` and `_corrupt`) were regenerated to
read more easily: the state shows by overall tone, walls stay lighter than
floors, and damage or growth is one low-contrast shape. Of a floor's three
variants, 0 is plain, 1 has a faint mark and 2 carries the damage, so a
weighting towards 0 would thin it further. Growth climbs a wall from its
foot. The clean cells, every size and every drawn area are as before.
Generator: `scripts/art/states2.py` (local).

**Six more floor variants per state, drawn and wired (2026-12-19).**
Three variants repeated too visibly, so every floor now has nine in every
state. Variants 0 to 2 are where they were. Variant v of a floor is at

- ships, `tiles_ship_floors.png` (now 384x672): (s * 96 + (v % 3) * 32, (row + (v / 3) * 7) * 32);
- stations, `tiles_station_floors.png` (now 672x384): (s * 96 + (v % 3) * 32, (row + (v / 3) * 4) * 32),

with v / 3 rounded down. Of the nine, 0, 3, 4 and 6 are plain, 1 and 7
have a faint mark, and 2, 5 and 8 are damaged, each differently (a stain,
a crack or scratch, a lifted panel; for the growth a patch, two small
patches, a patch with arms). In the clean state 3 to 8 repeat 0 to 2. Each
`ship_<make>_floor_<s>` and `station_<shell>_floor_<s>` definition has all
nine (`scripts/derelict_looks.py` writes them); the game picks a variant
evenly by position, so nothing else changed. A level saved before this
keeps the variants it had. Walls cannot vary this way: a wall's
piece is chosen by its neighbours, one cell for each shape.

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


## As built (stage 2)

Built 2026-12-15 on `claude/derelicts-2-9f80ac` from dev 67af038, then
revised the same day by the owner's answers ("Decisions on stage 2").
Developer docs: `lore.md` "Derelict decay", `structure_scripts.md`
(`dress_place`, `crashed_ship`), `vmtest.md`; player docs:
`dangers_and_ruins.md` "Makes and condition". Every number, name and line of
text is DRAFT (the owner: "Yes for now").

### What was built

Decay now acts in play, from each place's own source (the place's seed xor
"Rust"; the grid's xor "Grid"), on every wreck and the abandoned station
that stage 1 dresses (not the saucer, not a boarded rival's living ship:
`looks: "none"`).

- **Power.** Only a clean station's grid can still be live, and only
  sometimes (the owner: "Sometimes it starts off and sometimes it's on").
  Whether it is is rolled from the station's own source at a chance by what
  it is and what happened to it: by its purpose (an uncrewed relay kept on
  standby 85%, a garrison 60%, a habitat 55%, a research station 45%, a
  refinery or shipyard shut down when its crew left 35%, else 50%), at most
  15% when its history left it abandoned (shut down on leaving), at most 20%
  when a chapter's trouble is aboard (a module of the plan marked Hazard:
  the power cut when it went wrong). Over 50 history stations at clean, 28%
  are found with their power on. A live grid has its generator running from
  the start, its lights on, its bridge door open, and the opening's first
  line says so; a dark one opens as before ("The station is dark and
  cold..."). From stained on the grid is dead until the generator is
  repaired, and only part of its lights come back (70%, 35%, 10%); the rest
  stay dark for good, "(dead)". The bridge's powered door may have died with
  its circuit and must be forced. **A wreck's power** is its work lights:
  the same shares still burn. A wreck has no grid.
- **The Power Restored goal of a station found running** (draft, the
  coordinator's suggestion): the live grid sets `power:main` and marks it
  found (`power:main:found`); a goal met by a flag the place already had is
  met with a message and no reward. Everything else that reads `power:main`
  (the power system, the setup script, the objective, the repair's `:by`)
  works as before.
- **Doors.** Every module doorway of a station (not the dock's, the
  bridge's or a sealed keycard door) rolls by decay: a working airlock
  (opens for the crew), a dead one, or open (propped open at clean, gone at
  derelict). A clean station's rooms mostly have working doors (80%; the
  owner: "Yes"). **Some wrecks have doors** (40% of wrecks; the owner:
  "Sometimes"): each keel doorway (between its sections) rolls the same way,
  its doors in its make's door art; the others stay open doorways. A
  mothership's debris has no keel doorways. A **dead door** is shut,
  locked, nobody's, reads "(dead)" with two hover lines and an inspector
  line; a click orders it forced (the existing repair click: it carries a
  `Repairable` whose build is `force_door`); a Labourer works it open, no
  cost, and it stays open for good, "(forced)". Task look `force`.
- **Breaches.** A failing or derelict station has rooms blown open to space
  (the `hull_breach` script in their place); only rooms off a corridor that
  a run never needs. A wreck's hull is torn open in places from stained on:
  open ground on a world, a `hull_breach` tile on a hull docked at a
  station (the Patch order closes it).
- **Defences.** The existing `sentry_turret` (the owner: "Yes"), woken
  inside a clean place, fewer and weaker with age, none on a derelict one,
  none on a quiet site (a quiet tier, or none given). Each stands where it
  splits no walkable part of its place.
- **Loot.** Stacks survive at the level's share; a container may hold one
  old find (alien alloy, tech fragment, fission core, old steel blade),
  likelier the older the place. The dock's lockers and owned containers are
  never touched.
- **Sleepers.** Each "Cryo Sleeper" lived at the level's odds. A mission's
  survivors (in pods outside the hull), quest targets and a wreck's living
  crew are never touched.
- **More station layouts.** Two new frames from the existing pieces:
  **twin** (two parallel spines joined at both ends) and **comb** (a spine
  with an arm north and one south). There were **3** frames (spine, ring,
  cross; most purposes allowed one); there are **5**, each planned frame
  drawing from three.
- **The Star Map** (the owner: "Yes"): a site with a wreck or a station has
  one line, shown where and when its summary is (identified), above it: what
  a crew sees from orbit, never a level name and never the growth. Station:
  "the station's lights are still on" (live), "dark, its hull whole and
  bright" (clean), "dark and weathered, but whole", "dark, its hull holed in
  places", "long dead, open to space". Wreck: "a wreck, lately down, its
  lights still burning", "some years down", "decades down, its hull torn",
  "long dead, half fallen in". It is read from the same rolls the place is
  built with: a station's from its site's seed and plan; a wreck's from a
  seed it is given before it is built (`place_seed`: a history stamp's,
  from its site's seed and event, `history.PlaceSeed`; a fixture's, from its
  site's seed and fixture hash). A site's main place is a mission's or a
  lost rival's wreck first, else its station, else the first wreck its
  history left. **Not known before landing, so no line**: a wreck a
  scenario's own features stamp (its seed comes from where it lands), the
  saucer and a rival's living ship (no decay); a station's docked wreck is
  not described (the line is the station's).
- **The hover panel wraps** every line to its width (`wrapDetail`, 33
  characters, indent kept), so a dead door's lines and the longest tile
  names ("Research station floor, corroded", "Main Generator (dead)") fit.
- **Hooks**: `derelict.Queue` / `level.PendingPlaces`, `level.DecayedPlaces`,
  the level flags `station_decay` and `power:main:found`,
  `generation.ForceFrame`, `derelict.ForceGrid`.

### The numbers (draft, `data/derelicts.json` `decay`)

| | clean | stained | failing | derelict |
|---|---|---|---|---|
| Station grid live from the start (percent, by purpose; abandoned 15, trouble 20) | relay 85, garrison 60, habitat 55, research 45, refinery and shipyard 35, else 50 | 0 | 0 | 0 |
| Lights still wired / burning (percent) | 100 | 70 | 35 | 10 |
| Bridge door dead (percent) | 0 | 25 | 60 | 100 |
| Doorway: open / works / dead (weights) | 20 / 80 / 0 | 50 / 35 / 15 | 40 / 20 / 40 | 65 / 0 / 35 |
| Wrecks with doors (percent) | 40 | 40 | 40 | 40 |
| Work to force a door | 40 | 40 | 40 | 40 |
| Station modules breached | 0 | 0 | 1-2 | 2-4 |
| Wreck hull holes | 0 | 0-1 | 2-4 | 4-8 |
| Turrets: station / wreck | 2-3 / 1-2 | 1-2 / 0-1 | 0-1 / 0-1 | 0 / 0 |
| Turret health (percent) | 100 | 70 | 40 | - |
| Loot stacks kept (percent) | 100 | 70 | 40 | 15 |
| Containers with an old find (percent) | 0 | 10 | 30 | 55 |
| Sleepers alive (percent) | 100 | 80 | 40 | 10 |

Station frames by the plan's frame (weights): spine {spine 50, twin 25,
comb 25}, ring {ring 60, twin 20, comb 20}, cross {cross 60, twin 20, comb
20}.

### The effect in play, by level

From `TestDerelictReachable` (`go test ./internal/game -run
TestDerelictReachable -v`): 50 history stations and 50 of each wreck per
level, on a site that is not quiet. Loot is units in containers (a
station's not counting its dock or a docked wreck). Rooms are a station's
named rooms (modules and bays) or a wreck's sections; "open" is reached
without forcing a door, "reachable" with it. "Power on" is the stations
found with their grid live; "with doors" the wrecks with any door.

| Place | Level | Loot | Turrets | Power on | Lights lit | With doors | Dead doors | Rooms | Breached | Open | Reachable |
|---|---|---|---|---|---|---|---|---|---|---|---|
| station | clean | 168.6 | 3.38 | 28% | 100% | - | 0.0 | 51.6 | 0.3 | 99% | 99% |
| station | stained | 130.3 | 1.76 | 0% | 71% | - | 7.8 | 51.6 | 0.3 | 90% | 99% |
| station | failing | 102.5 | 0.80 | 0% | 35% | - | 19.7 | 51.6 | 1.9 | 71% | 96% |
| station | derelict | 85.0 | 0.00 | 0% | 9% | - | 17.4 | 51.6 | 3.3 | 70% | 94% |
| freighter wreck | clean | 234.2 | 1.48 | - | 100% | 24% | 0.0 | 5.4 | - | 98% | 98% |
| freighter wreck | stained | 156.4 | 0.52 | - | 68% | 22% | 0.3 | 5.4 | - | 98% | 98% |
| freighter wreck | failing | 94.9 | 0.52 | - | 36% | 24% | 0.6 | 5.4 | - | 100% | 100% |
| freighter wreck | derelict | 38.2 | 0.00 | - | 6% | 22% | 0.6 | 5.4 | - | 100% | 100% |
| colony wreck | clean | 90.3 | 1.50 | - | 100% | 28% | 0.0 | 6.0 | - | 98% | 98% |
| colony wreck | stained | 66.9 | 0.66 | - | 84% | 22% | 0.2 | 6.0 | - | 100% | 100% |
| colony wreck | failing | 41.7 | 0.66 | - | 38% | 24% | 0.7 | 6.0 | - | 100% | 100% |
| colony wreck | derelict | 18.9 | 0.00 | - | 10% | 20% | 0.6 | 6.0 | - | 100% | 100% |
| warship wreck | clean | 35.8 | 1.52 | - | 100% | 28% | 0.0 | 7.0 | - | 100% | 100% |
| warship wreck | stained | 27.2 | 0.44 | - | 71% | 34% | 0.2 | 7.0 | - | 100% | 100% |
| warship wreck | failing | 18.8 | 0.44 | - | 33% | 36% | 1.1 | 7.0 | - | 100% | 100% |
| warship wreck | derelict | 12.3 | 0.00 | - | 13% | 32% | 1.0 | 7.0 | - | 100% | 100% |
| scout wreck | clean | 1.2 | 1.54 | - | 100% | 22% | 0.0 | 3.0 | - | 90% | 90% |
| scout wreck | derelict | 0.7 | 0.00 | - | 17% | 20% | 0.2 | 3.0 | - | 100% | 100% |
| mothership field | clean | 35.1 | 1.58 | - | 100% | 0% | 0.0 | 3.9 | - | 100% | 100% |
| mothership field | derelict | 11.3 | 0.00 | - | 8% | 0% | 0.0 | 3.9 | - | 100% | 100% |
| bad hop's wreck (cryo) | clean | 176.3 | 1.40 | - | 100% | 30% | 0.0 | 5.4 | - | 100% | 100% |
| bad hop's wreck (cryo) | derelict | 37.5 | 0.00 | - | 8% | 34% | 1.0 | 5.4 | - | 100% | 100% |
| mission's derelict | clean | 94.0 | 1.52 | - | 100% | 18% | 0.0 | 6.0 | - | 100% | 100% |
| mission's derelict | derelict | 17.9 | 0.00 | - | 6% | 26% | 0.8 | 6.0 | - | 100% | 100% |

(The test's log has every kind at every level.) A wreck's share with doors
is below 40% because a wreck that rolls doors may roll every doorway open.
A clean place holds the most and is guarded; a derelict one holds about a
sixth (a wreck) to a half (a station, whose history's own stamps are not
thinned) of it, unguarded, with an old find in more than half its
containers. A landed hull (damage 0) has no way in on dev or here at clean
(the scout's 90%); holes open it from stained on.

### Reachability

`TestDerelictReachable`: every wreck class, a bad hop's wreck with
sleepers, a mission's derelict, and 50 history stations (every frame among
them), at every decay, on 50 seeds, wreck doors among them: **no
failures**. Checked from the way in (a station's dock; a wreck's open
ground) by a colonist with no suit: every stair tile, the generator, the
keycard, the station log, quest targets, sleepers, and every module that is
not breached. A dead door counts as passable (an ordinary colonist forces
it), a keycard door once the keycard is reached, the bridge's powered door
once the generator is; a breach, space and a shut door nobody owns do not;
a creature in the way is not a wall. `TestDerelictStationFrames` builds each
of the five frames forced, six stations each, at failing, with the same
check.

### Choices on open points (drafts for the owner)

1. **What decides a clean station's power** is its purpose and its history
   (abandoned, or a chapter's trouble aboard), with a roll; the numbers
   above. The primer does not know the site's scenario, so the plan's marks
   of it stand in (a Hazard module is a chapter's trouble).
2. **A station found running pays nothing for Power Restored** (the
   coordinator's suggestion): the goal is met on arrival with a message and
   no reward, so it leaves the quest list rather than waiting forever.
3. **A clean station's rooms mostly have working doors**: 80% of doorways a
   working door, 20% propped open.
4. **Doors on 40% of wrecks**, every keel doorway rolled; a 2-tile doorway
   gets a door in both tiles, one outcome.
5. **The Star Map line** stands above the summary (the info pane is short),
   in the summary's rule (shown once a site is identified).
6. **A dead door is the repair order's**; **a wreck on a world has holes,
   not breaches**; **defences are the sentry turret**, never on a quiet site.
7. **Sleepers** in a cryo berth live at the level's odds.
8. **Old finds** are relics already in the game.
9. **A station's frame** is rolled from its plan's.

### What differs from the plan, and why

- **A wreck's decay waits for its site** (as stage 1's growths do).
- **"Open to space" on a derelict station is its breached rooms**, never a
  corridor.
- **A wreck's look and decay now roll from its `place_seed`** where it has
  one (every history wreck, every fixture wreck), not from where it lands:
  that is what lets the Star Map know it. Its make and corruption roll from
  it too, so a history wreck may look different from stage 1's for the same
  site; its layout at clean is unchanged (the goldens).

### What the layout goldens check now

`TestDerelictLayoutUnchanged`: (1) at clean decay, on the frame its plan
names, with what a clean place gains on purpose switched off (a live grid,
woken turrets, working doors in its doorways, doors in a wreck's), every
wreck case, six station sites and four worlds with a wreck build exactly
stage 1's golden from dev c8b7b7a, whatever make and corruption they roll;
(2) as rolled, at stained, failing, derelict and the worst look, everything
on a world outside its wrecks (other features, wildlife, deposits) is
exactly the clean build's, so dev's; (3) every case in those five modes is
pinned by `testdata/derelict_decay_golden.json`, rewritten for this
revision and matched by a second run. What a clean place gains is checked
apart: `TestDerelictStationRulesByLevel` (a live grid only at clean, some
live and some dark, its flag marked found), `TestDerelictWreckDoors`,
`TestDerelictStarMapConditionMatchesTheSite`.

### Not built

Stages 3 to 7. Salvage of fixtures and parts (open, see "Open for the
build"). Corruption still does nothing. Hull breaches stage 2.

> **Note, 2026-12-30:** built for a rival's ship the player finishes
> (`ship_combat_plan.md`, "As built (stage 3, piece 2)"); the player's own
> comes with piece 3.
>
> **Note, 2026-12-27:** a ship lost in a fight is meant to leave a wreck:
> `ship_combat_plan.md`, "Stage 3: losing", decided and not built. The
> owner, the same day: "Wrecks can be reclaimed", so it is claimed and mended
> as a derelict adrift is. It keeps the ship's own deck and is not built from
> a make, a decay and a story, so nothing in this plan changes. Wrecks on
> worlds stay just wrecks.

> **Note, 2026-12-23:** ships adrift (part of stage 3) are built, under
> `getting_a_ship_plan.md` stage 3. Found fixtures can be taken apart for
> their parts since `dismantling_plan.md` stage 2. Corruption still does
> nothing.

**Left for hull breaches stage 2**: every breached station module holds a
locker and a lore datapad slot on a single deck plate in vacuum; a docked
wreck's hull holes are patchable breach tiles.

### Known problems

- **Turrets shoot**: a colonist working near a clean wreck on a threat or
  hazard site can be shot (seen in vmtest).
- **A landed scout (damage 0) has no way in** until decay opens it, as on
  dev.
- **The Star Map pane is short**: the condition line can push the summary
  out of view on a site whose yield graph and tags fill it.
- **A forced door stays "(forced)"** and open; nothing replaces it yet.

### Art

Nothing new. Used: the stage 1 looks (a wreck's doors now drawn from
`ship_doors` in play, not only docked), `sentry_turret`, the `hull_breach`
tile and script. Nothing missing.

### Checks

Code and data are final at ecc6d72 (the revision after the owner's
answers); the commit after it changes docs only. Logs under
`.claude/checks/ecc6d72/` in the main checkout. (The first build of stage
2, 35cf21c and bbcade3, has its own logs there too.)

- `make test`: passes in full (1m44s, `make-test.log`). The first run
  (`make-test-run1.log`) failed `TestContentMirroredScriptsBuild` on its
  100 ms budget (`circle_ruined_tower` seed 4 in 108 ms, ten processes
  running), a script this stage does not touch; alone the test takes 0.04 s
  on this branch and on dev 67af038 (three runs each). The two build tests
  named in the brief take the same alone on the branch and on dev (presets
  about 1.45 s, ships about 1.19 s): building is not measurably slower.
- `make vmtest-all`: 80 of 80 pass (2m59s), new script `derelicts_power`.
  `make vmtest-check`: ok. Against dev 67af038's run (made the same way),
  what moved is listed under the first build's checks below and still
  holds; against the first build's run, this revision moved: every script
  that selects a site (the new, mostly empty, state key
  `selected_location.condition`); `expedition_mission`, `lore_autonz`,
  `lore_hazard`, `lore_xenos`, `lore_ship`, `wild_hunters`, `tutorial` (their
  history or mission wrecks now roll from `place_seed`: another decay, doors
  in some, other turrets, dead lights and growths; the Star Map line on
  their site); `derelicts` and `derelicts_decay` (doors in the stamped wrecks
  move where turrets stand, so who gets burned). Noise as before:
  `ftl_exposure`, `ftl_journey`, `ship_alerts`, `lives_family`, `lives_ties`,
  `expedition_opening`.
- `make soak`: every soak passes; all 90 data rows are identical to
  ed33d1d's `soak.log`.
- `make history-dump`: not run; nothing in `internal/campaign` changed
  (`internal/history` gained one stamp param, `place_seed`, which no
  faction step reads).
- `TestDerelictLayoutUnchanged`: the stage 2 golden rewritten for this
  revision and matched by a second run.

First build (35cf21c, logs under `35cf21c` and `bbcade3`): `make test`
passed; `make vmtest-all` 79 of 79; `make vmtest-check` ok; `make soak` all
90 rows identical to ed33d1d's. Against dev, what moved from the stage:
`derelicts` (a turret at clean wrecks burns a colonist), `lore_station`
(its station rolled derelict), `lore_hazard`, `lore_xenos`, `wild_hunters`
(a wreck's turret), `lore_ship`, `lore_autonz`, `expedition_mission`,
`tutorial` (dead work lights); dev's own noise: `ftl_exposure`,
`ftl_journey`, `ship_alerts`, `lives_family`, `lives_ties`,
`expedition_opening`, `tutorial` from s18.
