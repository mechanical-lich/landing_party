# Derelicts and corruption plan

Status: plan, first decisions settled (see Decisions), not built. Written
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
