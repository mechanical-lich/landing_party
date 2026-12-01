# Expedition setup plan

Status: plan, decisions settled (see Decisions), not built. Written 2026-11-28
against `claude/lives-stage0-e581f9` at 8d15194 (colonist lives, about to be
merged). Build after that merge.

## Goal

When starting a human expedition, the player sets three things that shape the
ship and the crew they wake up with:

- **Type of vessel:** science, colony, military, exploration, transport.
- **Original mission:** find something, discover the gates, answer a distress
  signal, deliver goods to a colony, and so on.
- **Crew size.**

The premise for every human start: **the FTL estimates were wrong, and the
ship arrived far later than it expected.** The mission the crew was sent on
is old news by the time anyone wakes. The colony waiting for the goods may be
dead. Whoever sent the distress signal is long past helping.

**The opening** (owner, 2026-11-28): a human game starts with the ship
dropping out of FTL, in distress and in need of repair. Nobody is awake.

## What exists today

- **The start is already "adrift":** every expedition begins at the Wreck
  Site outside the rim with nothing to land on, and stays there until the
  player's first jump. Nothing aboard is broken, and nothing needs repair.

- **New Expedition** has rows for name, seed, the guided first landing,
  galaxy size, race and the rival boxes (`internal/game/title_state.go`).
  Race and galaxy size are deliberate choices; what is in the galaxy is
  rolled.
- **One ship.** Every human run gets the same hull (`internal/ship`): a start
  room with seven bunks, rooms of stasis pods, room for 40 pods.
- **One crew recipe.** 30 people asleep in pods, ages 20 to 60, two or three
  traits each, stats rolled the same way for everyone. The first six are
  "this expedition"; the rest roll an origin (this expedition, an earlier
  crossing, a forgotten world) from `data/lives.json`.
- **One hold:** the same starting fuel and materials for every run.
- **No mission.** Runs have no fixed ending (`simulation_direction.md`), and
  optional goals ("Aims", that document's step 9) are not built.
- **Wreck scripts** already build several ship classes as ruins (colony
  ship, warship and others in `lore_content_plan.md`), with sections such as
  bridge, cryo bay, cargo, armoury and lab.

## Design

### 0. The opening: out of FTL, damaged

Every human run opens the same way, whatever the vessel:

- **The ship has just come out of FTL, late and hurt.** The first thing the
  player sees is the ship, dark, with alarms and nobody awake. The first-run
  message says the clocks disagree and systems are failing.
- **The FTL drive is down, and the ship is on auxiliary power**
  (decisions 3 and 4). No FTL; regular speed still works. Some systems are
  dark until the drive is restored: the long scanner, some pod rooms that
  will not open, powered workstations aboard.
- **Other damage is rolled** from a list by vessel, so no two starts are
  quite the same: a breached room, damaged structures, failed pods.
- **The drive cannot be fixed from the hold.** It needs something from a
  nearby world, and the game always starts with one in reach at regular
  speed. That is the purpose of the first landing.
- **Repair is ordinary work** by woken crew. Who to wake is who can fix the
  ship and who can make the first landing.
- **A few sleepers did not survive the crossing** (decision 2); their pods
  open on the dead, who get graves.
  This is where the late arrival is first felt.

This replaces "adrift with nothing wrong" and fits what exists: the start
outside the rim, everyone asleep, and the tutorial, whose first steps (wake
three, then travel) gain a repair step between them.

### 1. Three rows on New Expedition

Under Race, shown only for a human run:

- **Vessel**, **Mission**, **Crew**. Each has Random first, and starts on
  it (decision 5).
- A short line under each says what the choice changes.
- The choices are saved with the campaign. The same seed with the same
  choices gives the same run. The galaxy for a seed does not change with
  them, except for what the mission adds (see 4).

This is setup of who the player is, like the race pick. Maps and scenarios
stay rolled.

### 2. Vessel

A vessel is a row in a new data file (`data/expeditions.json`) that sets:

- **The ship's hull:** its own shape and size (decision 12), which rooms
  it has and what stands in them at the start, and how many pods and bunks
  it holds.
- **The hold:** starting fuel and materials.
- **The crew's leaning:** which stats run higher and which traits and jobs
  are more common among the sleepers.
- **Starting knowledge:** a few technologies already researched.
- Later, with `ftl_travel_plan.md`: the shield's strength.

Draft table, every number and name for the owner:

| Vessel | The ship | The hold | The crew |
|---|---|---|---|
| Colony | most pods and bunks, a workshop | materials to build with, seed stock | balanced; more labourers and crafters |
| Science | a research lab aboard, fewer pods | little material, good instruments (longer scans) | high Intelligence; researchers |
| Military | an armoury, weapons and armour aboard, a strong hull | fuel and munitions, little else | high Strength and Constitution; guards |
| Exploration | small and fast, long sight range | the most fuel | few people, each good at several things |
| Transport | a large hold, few pods | a great deal of cargo, some of it not yours | fewest people; labourers |

### 3. Crew size

- **Small, standard, large** as a row, with the number shown. Each vessel
  has its own three numbers (decision 7).
- Everyone still starts asleep. Crew size is how many pods are full.
- A small crew is a harder run (people are finite) with less to feed; a
  large one is safer and hungrier.

### 4. Mission

A mission is what the crew was sent to do. It gives:

- **A past.** The crew's Life pages and the first-run message speak of it
  ("sent to resupply the colony at ...").
- **A place in the galaxy.** The mission's target is added to the galaxy
  from its own random source, as the tutorial's Training Ground is, so the
  generated galaxy for a seed is otherwise unchanged. The player starts
  knowing roughly where it is.
- **The first Aim:** an optional goal in the sense of the direction
  document. Reaching it never ends the run.
- **A leaning for the crew,** added to the vessel's (a rescue mission
  carries medics; a survey carries researchers).

**The mission is stale.** Because the ship arrived late, what is at the
target is rolled from that mission's outcomes, and it is rarely what the
crew expected. Draft list:

| Mission | What they expected | What may be there now |
|---|---|---|
| Deliver goods to a colony | a young colony waiting for supplies | a dead colony; a thriving one that forgot them; one that became something else |
| Answer a distress signal | a ship or outpost in trouble | a derelict, long silent; the thing that caused the signal |
| Discover the gates | rumours of builder ruins | a gate and its vault, as `gate_network_plan.md` places them |
| Find something or someone | a lost expedition, an artefact, a survey target | their wreck, their descendants, or nothing but a marker |
| Survey and settle | an empty, mapped world | the world, changed: taken, overgrown, or settled by an earlier arrival |

How late the ship is, is rolled and never shown as a number (decision 9).
The player learns it from what they find.

### 5. What changes for the crew

- **Stats and traits lean** by vessel and mission, as weights on the same
  seeded roll. People stay individuals; a military ship still has a
  dreamer.
- **Job leanings** follow, since people choose jobs from their stats and
  traits.
- **Origins.** A chosen vessel is one expedition, so its sleepers are all of
  this expedition (decision 8).

### 6. Others

- **Other races** have no vessel or mission; the rows do not show.
- **The tutorial** uses a colony ship and a standard crew, rows locked
  (decision 10).
- **Rival human expeditions** are unchanged at first. Later they can roll a
  vessel and mission too, so the player meets a military ship or a
  transport that also arrived late.
- **Saves** break: the campaign records the three choices.

## Stages

0. **The damaged opening:** broken systems rolled at the start, repair as
   work, auxiliary power, the part on the nearby world, the dead in the
   crossing, the first-run message, the tutorial's repair steps.
1. **The rows, crew size and the leaning crew:** the data file, three rows,
   the crew roll weighted, the hold per vessel, the premise in the first-run
   message. One hull for now.
2. **A hull per vessel,** with its rooms and starting structures.
3. **Missions:** the target in the galaxy, the stale outcomes, the first
   Aim as one dashboard line (decision 11).
4. **Rival expeditions with vessels and missions.**

## Decisions (owner, 2026-11-28)

1. **The opening:** a human game starts with the ship dropping out of FTL,
   in distress and in need of repair, with nobody awake.
2. **A few sleepers die in the crossing** (one to three, rolled). Their
   pods open on the dead, who get graves.
3. **The drive needs something from a nearby world.** The FTL drive cannot
   be repaired from the hold. The game always starts with a world nearby to
   land on, and the ship can still travel at regular speed, so it is never
   dead in the water.
4. **Auxiliary power until the drive is up.** The drive is also the ship's
   sustainable power. On auxiliary power there is no FTL and some systems
   are dark: the long scanner, some pod rooms that cannot be opened, powered
   workstations aboard. Restoring the drive lights the ship.
5. **Each row offers Random, and Random is the default.**
6. **Any vessel can take any mission.**
7. **Crew size is set by the vessel:** each vessel has its own small,
   standard and large.
8. **Origins:** starting sleepers are all of this expedition. "An earlier
   crossing" and "a world that forgot" are kept for people found later.
9. **The player is never told how late they are as a number.**
10. **The tutorial uses a colony ship with a standard crew,** and the three
    rows are locked while the guided first landing is on.
11. **The mission shows as one line on the dashboard** and a marked place on
    the Star Map. The later Aims system can absorb it.
12. **Each vessel has its own hull from the start:** its own shape and
    size, not the same outline with different rooms.
13. **The damaged opening is built first,** as its own stage.

## Open for the build

- **Regular speed is needed by the opening** (decision 3), and it is
  defined in `ftl_travel_plan.md`. Either that plan's first two stages land
  before the opening, or the opening brings a minimal regular-speed rule
  (slower, cheaper, no FTL offered) that the FTL plan then extends.
- **The nearby world and the part:** the start already has a landfall
  system close by. The part must be guaranteed there (or on the nearest
  landable world), findable without combat a new crew cannot win.
- **What "dark" means per system,** and what restoring power looks like on
  screen.
- **The dead in the crossing** come out of the crew size, so a small crew
  can start very small; a floor may be needed.
- **Every ship feature on every hull** (decision 12): pod rooms, bunks, the
  start room, the hold pad, the shield and drive, the tutorial's highlights
  (the tutorial is fixed to the colony ship, which limits that last one).
  Five hulls are also five layouts for the owner to judge by eye.
- **Art:** drawn; see "Art". Hulls need no new tiles.

## Art

Drawn 2026-11-29, in the game's style. **Art only: none of it is in any
blueprint.** Positions are (SpriteX, SpriteY). The generator is
`scripts/art/expedition.py` (local, not in the repo); its positions are
also in `scripts/art/expedition.layout.json`.

**Structures,** 32x32 on `assets/structures/colony_structures.png`
(texture `colony_structures`, now 256x352):

| Sprite | Position | For |
|---|---|---|
| FTL drive, down | (64, 288) | the opening: dark, cracked windings |
| FTL drive, auxiliary power | (96, 288) | amber, dim core |
| FTL drive, restored | (128, 288) | violet, lit core |
| stasis pod, failed | (160, 288) | decision 2: a sleeper who died in the crossing |
| armoury rack | (192, 288) | the military hull |
| cargo stack | (224, 288) | the transport hull |
| door, unpowered | (0, 320) | decision 4: a pod room that will not open |
| ship debris | (64, 320) | rolled damage: fallen plating and live cable |
| drive part, where found | (96, 320) | decision 3: the part on the nearby world |

Already in the game or drawn: the auxiliary generator (station generator,
broken (0, 128) and working (32, 128)), the reactor idle (0, 288) and
running (32, 288) from `materials_plan.md`, the grave marker, the transit
shield, and the hull tile set, which covers five hull shapes.

**Hull breach,** a floor tile: three variants at (128, 0), (160, 0) and
(192, 0) on `assets/tilesets/tiles_hull.png` (texture `tiles_hull`),
beside `hull_floor`'s own three at (0 to 64, 0). Each is the hull floor
with a ragged hole to space. It needs a tile definition like
`hull_floor` in `data/tiledefinitions/hull.json`. The cell at (32, 320)
on `colony_structures` is empty.

**Item:** the drive part, 16x16 at (80, 112) on `assets/items/items.png`.

**Icons,** 16x16 on `assets/interface/icons.png` (not yet in
`data/assets.json`):

- **No power** at (112, 16): a struck-out bolt, to draw over any powered
  structure that is dark. This is the cheap answer to "what dark means
  per system"; only the door has a dark look of its own.
- **Row y = 48,** x = 16 * its place in this list: vessels colony,
  science, military, exploration, transport; then missions deliver
  goods, distress signal, discover the gates, find something, survey and
  settle. New Expedition is text today, so using them is a choice.

**Not drawn:** a dark look per workstation and for the long scanner (the
no-power icon stands in); a mission marker for the Star Map, which is
drawn procedurally.

## Out of scope

- Vessels or missions for other races.
- Winning or ending a run by completing the mission.
- Building or choosing further ships during a run.
- The FTL mechanics themselves (`ftl_travel_plan.md`).
