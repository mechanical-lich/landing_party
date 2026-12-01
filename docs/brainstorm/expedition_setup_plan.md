# Expedition setup plan

Status: plan, decisions settled (see Decisions); stage 0 built (see "Stage 0 (as built)" at the end), stages 1 to 4 not built. Written 2026-11-28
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

## Stage 0 (as built)

Built on `claude/expedition-opening-bb7b6b` (2026-11-30). Developer detail:
`docs/developer/the_ship.md`, "The damaged opening"; the tutorial's part in
`docs/developer/tutorial.md`. Save version 11 (older saves refused). All
text and numbers DRAFT for the owner.

### What was built

- **The opening.** Every new human run (not an observer run, not another
  race) opens aboard, dark: the ship dimmed, a red alarm frame pulsing round
  the screen for its first 480 ticks, nobody awake. The first-run message
  (Alert) says the clocks disagree with each other and with the stars, the
  drive is down, systems are failing, how many pods failed, and that the
  long scanner caught an older human ship wrecked on the part's world, in
  reach at regular speed. It never gives a number for how late (decision 9).
- **The drive and auxiliary power** (decisions 3, 4). The hull's bottom
  right room is now the engine room, its doorway from the start room open,
  with the FTL drive and the auxiliary generator. While the drive is down:
  no FTL (refused in the travel modal and in `BeginJourney`; regular speed
  and gate jumps go), no scan, two pod rooms dark (doors sealed, pods
  refusing to open or take a sleeper), the powered workstations aboard
  waiting, the ship's light at 45. Restoring the drive lifts all of it at
  once.
- **Rolled damage** from the seed: fallen plating (2 to 4, cleared with
  Mine/Chop for a metal ore each), one run in two a hull breach (2 to 4
  corners of a dark room open to space), the shield's condition 45 to 80,
  and which pod rooms are dark.
- **The dead in the crossing** (decision 2): 1 to 3, rolled, their pods left
  failed, graves beside them by the lives rules' grave, a Legends line
  each.
- **The part** on the landfall system (the Training Ground in the
  tutorial): an Old Wreckage 6 to 12 tiles from the landing on ground the
  landing walks to; clearing it gives the part to whoever cleared it.
- **Repair** is the ordinary repair order (a click on the drive, as the
  station generator and the gate controls): a Labourer aboard fits the part.
  The drive shows its auxiliary cell while the part is fitted and the work
  goes on, then its restored cell.
- **The tutorial** (36 steps, every old id kept): `drive` (order the repair)
  after `sleepers`; `choose_planet` at regular speed; `salvage` after
  `mine_cargo`; `part_up` after `pack_cargo`; `repair_drive` after
  `crew_up`; `next_jump` is now the first FTL jump and carries the crew's
  words on why crews jump asleep. A Field Manual article, "The drive".

### Numbers (DRAFT, `data/generation.json` `opening`, `data/build.json`)

| | |
|---|---|
| Dead in the crossing | 1 to 3 (`dead_min`, `dead_max`) |
| Floors | at least 6 left alive (`min_survivors`), at least 4 in lit pods (`min_wakeable`) |
| Dark pod rooms | 2 of the three pod rooms other than the crew's own (`dark_pod_rooms`) |
| Fallen plating | 2 to 4 (`debris_min`, `debris_max`), 1 metal ore each |
| Hull breach | 1 run in 2 (`breach_one_in`), 2 to 4 corner tiles (`breach_tiles_min`, `_max`) |
| Shield at the start | 45 to 80 (`shield_min`, `shield_max`) |
| Light on auxiliary power | 45 of 100 (`aux_ambient`); the dimming is (100 - light) x 2 alpha |
| Powered workstations | `basic_workbench`, `basic_armor_bench`, `advanced_armor_bench`, `gun_bench`, `robot_workbench`, `fuel_refiner`, `digester`, `transit_shield`, and research (`research_powered`); the stove is not |
| The part's place | 6 to 12 tiles from the landing (`part_distance_min`, `_max`); Training Ground (-1, -7) (`tutorial_part_offset`) |
| Alarm | 480 ticks (`alarm_frames`) |
| Repair | 1 drive part, 120 work (`build.json` `ftl_drive`) |
| Wreck | Choppable 6 |
| Pods the hull holds | 32 (was 40: the fifth pod room is the engine room) |

**The first trip, measured** (`TestOpeningFirstTripFood`, seeds 1 to 3):
the landfall system is 8 away, so regular speed costs 4 fuel of 200 and 12
days. Asleep it costs no food. With three awake the whole way, peak hunger
reached 45 of the 70 that sends a person to eat: not one of the 20 rations
was used, and the vat (one of the three took the Farmer's job on two seeds)
had 24 algae in the hold on arrival. The Training Ground (tutorial) is 5 to
7 away: 3 to 4 fuel, 8 to 12 days; three awake through it used no rations
either. A new run cannot starve before its first landing on these numbers.
(Hunger rises about 3.75 a day in play, much slower than its rate field
suggests, because needs tick on a person's turn.)

### Choices on open points

- **What "dark" means:** the ship dimmed as a whole (it draws revealed, so
  the level's light alone did not show), the drawn struck-out bolt over
  every dark structure aboard (dark pods, powered workstations, labs), the
  drawn unpowered door on every doorway into a dark room, the drawn drive
  "down" cell, Scan reading "no power", the FTL button reading "Drive down",
  "Drive: down (auxiliary power)" on the dashboard header. **Restoring:**
  the sealed doors are removed (the doorway is open floor), the bolts go,
  the light comes up to 100, the drive shows its restored cell, a message
  and a Legends line.
- **Which world and where:** the landfall system, always the nearest world,
  a safe start (its history ends quiet) and in reach (8 at regular speed);
  in the tutorial the Training Ground. The wreck lies near the landing, on
  ground the landing walks to, so no walk through anything and no guard.
  **Told:** the first-run message names the world, the Star Map's list tags
  it "[the drive's part]", and the wreck is in view from the landing.
- **Which pod rooms are dark:** rolled, never the crew's own room, so the
  first choice of who to wake is the crew's room and one lit room (14 to 16
  pods less the dead).
- **The floor:** the dead are rolled from all pods but never so many that
  fewer than 6 live or fewer than 4 can be woken before the repair (three
  to land, one to repair). With 30 sleepers it never binds; it is there
  for stage 1's small crews.
- **Who repairs:** the Build order is a Labourer's work, as every repair.
  The tutorial's `repair_drive` frames the Labourer button and its status
  line says when nobody aboard is one (the walkthrough's three hold the
  player's jobs by then).
- **The part carried home:** clearing the wreck puts the part in the
  clearer's bag (a first landing has no container), and a part carried
  aboard by anyone not fitting it goes into the hold, so beaming the carrier
  up is enough.
- **The breach** is a middle tile with the space flag (impassable), in the
  corners of a dark room only, so nothing is cut off. It stays after the
  repair.
- **Tests and vmtest** start with a sound ship (`soundOpening`, as `journeys
  instant` does for travel); `openingOn(t)` and `debug opening damaged` turn
  the opening on.

### What differs from the plan and why

- **"Other damage rolled from a list by vessel":** one list for the one
  hull; vessels come in stage 1.
- **"Damaged structures"** is the shield only (its condition) plus the
  fallen plating; bunks, the vat and the hold are left whole so nothing the
  first hour needs is broken.
- **"Failed pods" and "the dead" are the same thing:** a failed pod is one
  whose sleeper died.
- **The hull lost a pod room** to the engine room (40 pods to 32): the
  drive needed a room the crew can reach without digging, and the start
  room is full. Stage 2's hulls will place it per vessel.
- **The tutorial travels asleep at regular speed for the crew's reason of
  food and age,** since regular speed is safe awake; the FTL reason moved
  to `next_jump`, now the first FTL jump.

### The part changing hands (owner, 2026-11-30)

The owner's fix for the lost part, as a general rule: **a person who dies
drops everything they carried.** Built for the player's own (a worker of
the level's player settlement, person or robot, not in an observer run):
the bag, both hands and the worn gear stay as loose items where they fell
(or the nearest tile that holds things), on a site, aboard and on a
background level alike, since all deaths go through the clean-up's death
hook (a frozen level runs no deaths). Before, every death lost all of it,
save the greys' rare `GearDrop` gear.

- **Worn gear and weapons drop too:** the owner said everything, and armour
  and a weapon are as useful to the next person as a bag of ore.
- **Nothing is ordered automatically:** an automatic gather order (as a
  harvest's drop gets) sent the last survivor in the gate vault off the
  repair toward the bodies, into the guards; so the player gathers by the
  ordinary rules (a click on an item, a Store order).
- **Rivals, the other factions and wild bodies are unchanged** (their
  things go with them); changing them would move every faction soak, and
  the rule asked was for people others can use.
- **The part:** dropped on a death, it is clicked, picked up by another and
  carried home (no container on a first landing: they keep it), beamed up
  with them and handed into the hold; aboard, a part lying on the deck
  counts as aboard and the tutorial's repair line says to click it. The
  tutorial's `part_up` text says so too; its flags already counted a part
  loose on the site.
- **Unreachable ground:** a body's things never land on water, space (a
  breach) or a solid tile; they can land somewhere walled or dug off later,
  which digging reaches again.
- **Ways it can still go missing, none for good:** someone who goes back
  into a pod while carrying it takes it into stasis (waking them brings it
  back; the opening's flags do not see it meanwhile); a colony left or
  wiped leaves it on its world, to land for again. No way to lose it for
  good was found, so no second part or fallback fixture was built.

Tests: `death_drop_test.go` (a loaded colonist's death on a site and on a
background level leaves the ore, ration and knife where they fell, with no
order, and a click has another gather them into the locker; a rival's body
keeps the old rule; the part's carrier dies on the landfall system, another
picks it up, beams up with it and a Labourer aboard fits it). vmtest
`lives` gains a frame of Tam's things on the grave tile.

### Not built

- No alarm sound (none in the game); the alarm is the red frame.
- No dark look per workstation or for the scanner (the plan's "Not drawn"):
  the bolt stands in.
- No quest-log entry or dashboard line for the part beyond the list tag,
  the header and the first-run message.
- No way to patch a hull breach (a Dig order clears the tile, since it is
  a middle tile; nothing teaches it).
- Rivals, observer runs and other races are unchanged.

### Known problems

- A repair order cancelled with Cancel Task needs the drive clicked again;
  the tutorial's status line says so.
- The engine room's open doorway removes two random draws from building
  every hull, so the global random stream shifts for every run: the soaks'
  rows move a little (see below), with no change in behaviour.
- The "Built ftl_drive" line in the message log uses the id, as every
  build's line does.

### Checks

`make test` passes (the game package 443 tests, campaign 162). `make
vmtest-all` passes (62 scripts, two new or reworked: `expedition_opening`,
`tutorial`); `make vmtest-check` ok. `make soak-observer` and `make
soak-expedition` pass their thresholds. Against the base commit their rows
moved slightly (observer: first-build ticks by up to 100, stairs, tunnels
and mines by up to 4, a stair or two more built on two seeds, cancelled
orders by up to 3, nobody lost on any seed; expedition: director orders by
up to 3, everything else the same). Both soaks run observer worlds, which
get no opening. The moves come from the random-stream shift above: adding
the two missing draws back moved the same columns by the same amounts.
The part-changing-hands rule (above) left both soaks' tables exactly as
they were before it: their worlds have no player's bodies.

### Sprites

Used, as drawn: the drive down (64, 288), auxiliary (96, 288), restored
(128, 288); failed pod (160, 288); unpowered door (0, 320); ship debris
(64, 320); the part where found (96, 320); the hull breach (128..192, 0) on
`tiles_hull` (as a middle tile with `space`, not a floor tile, so it is
impassable); the drive part item (80, 112); the no-power icon (112, 16),
with `assets/interface/icons.png` now registered as texture `icons`. The
auxiliary generator reuses the station generator's working cell (32, 128),
tinted amber. **Still needed:** an auxiliary generator of its own, 32x32
on `colony_structures` (optional; the tinted generator stands in); an alarm
sound (`data/audio.json`, optional). Not used: the armoury rack, cargo
stack and the row y = 48 vessel and mission icons (stages 1 to 3).
