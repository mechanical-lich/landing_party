# Expedition setup plan

Status (corrected 2026-12-23): stages 0 to 4, all of them, built and on
`dev` (see the "as built" sections at the end). Written 2026-11-28 against
`claude/lives-stage0-e581f9` at 8d15194 (colonist lives, merged since).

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

> **Note, 2026-12-23:** wired by stages 0 and 2: the drive's looks, the
> failed pod, the armoury rack and cargo stack, the sealed door, the debris,
> the drive part, the hull breach tile and the no-power icon. The icon sheet
> is in `data/assets.json`.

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

> **Note, 2026-12-23:** a breach can be patched since `hull_breach_plan.md`
> stage 1. Save versions 11 to 13 in stages 0 to 3 are from before the
> numbering was restarted at 1 (04eaf21, 2026-12-13); stage 4's 10 and 11
> are in the new numbering. The code's `CampaignVersion` is 16 today.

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

## Stage 1 (as built)

Built on `claude/expedition-vessels-a80066` (2026-11-30). Developer detail:
`docs/developer/expedition.md`; player guide: `docs/player/star_map.md`,
"Your vessel, mission and crew". Save version 12 (older saves refused). All
text and numbers DRAFT for the owner.

### What was built

- **`data/expeditions.json`** (`internal/expedition`): five vessels, five
  missions, the three crew sizes, the tutorial's fixed picks. A vessel sets
  its hull id (stage 2), its own small/standard/large crew (decision 7),
  the hold (fuel, rations, materials), starting knowledge, the crew's lean
  and (stage 2) what is stowed aboard. A mission sets its premise, the
  first line of its crew's pasts and a lean.
- **Three rows on New Expedition** under Race, for a human run only (not
  another race, not observer mode): Vessel, Mission, Crew, each starting on
  Random (decision 5) and stepping through its choices; the line under each
  says what the choice changes; Crew shows the number once a vessel is
  picked. Locked, greyed, to the colony ship, Survey and settle, standard
  crew while the guided first landing is on (decision 10), with a line
  saying so.
- **Resolving:** Random rolls from the seed on a stream of its own; every
  row is rolled whatever was picked, so a pick never moves another row's
  roll. The same seed with the same choices gives the same run; the galaxy
  for a seed never changes with them (tested). Saved as `Campaign.Setup`
  (vessel, mission, crew, sleepers, and what was picked).
- **The crew:** the vessel's crew size of pods filled, everyone asleep,
  everyone of this expedition (decision 8). Each sleeper is rolled with the
  vessel's lean plus the mission's (weights on the same seeded roll: stat
  points to weighted stats, extra weight on traits, and on a favoured job's
  liked traits and stat). People stay individuals: with no lean the roll is
  draw for draw the old one, and a strong lean still rolls most traits.
- **The hold** per vessel; **knowledge** per vessel (techs unlocked at the
  start).
- **The premise** opens the first-run message: "The science vessel VM
  Setup was sent to carry supplies to a young colony. The FTL estimates
  were wrong: it has arrived far later than anyone planned, and the mission
  is old news." No number for how late (decision 9).

**What the Mission row does now:** it is recorded with the campaign, it
writes the first line of every starting sleeper's past ("Signed on to the
transport to carry supplies to a young colony."), it names the mission in
the first-run message, and it adds its lean to the crew. **What it does not
do yet** (stage 3): no target in the galaxy, no stale outcome there, no
dashboard line or Star Map mark, no Aim.

### Numbers per vessel (DRAFT, `data/expeditions.json`)

| Vessel | Crew S / Std / L | Fuel | Rations | Materials (metal, crystal, biomass, stone, radioactive) | Knowledge | Lean |
|---|---|---|---|---|---|---|
| Colony ship | 18 / 30 / 32 | 200 | 20 | 100 each | none | jobs: labourer +2, crafter +2 |
| Science vessel | 10 / 16 / 20 | 160 | 16 | 40, 60, 40, 30, 30 | ship_scanner_1, resource_scanner | 2 stat points (Int 3, Dex 1); jobs: researcher +3, refiner +1 |
| Military ship | 12 / 20 / 24 | 240 | 30 | 60, 20, 20, 20, 20 | combat_armor, tactical_systems | 2 stat points (Str 2, Con 2); traits: hardy +1; jobs: guard +3 |
| Exploration ship | 9 / 12 / 14 | 400 | 16 | 40 each | ship_scanner_1, fuel_refining | 3 stat points (Str, Dex, Int, Con 1 each); traits: diligent +2, tireless +2 |
| Transport | 8 / 10 / 12 | 200 | 24 | 150, 100, 150, 150, 100 | basic_metallurgy | 1 stat point (Str 2, Con 1); jobs: labourer +3, miner +1 |

| Mission | Lean |
|---|---|
| Deliver goods | jobs: labourer +1, cook +1 |
| Answer a distress signal (row: "Answer a distress signal") | traits: hardy +1, warm +1 |
| Discover the gates | jobs: researcher +2 |
| Find something | jobs: miner +1, researcher +1 |
| Survey and settle | jobs: farmer +2, labourer +1 |

Random: each row uniform over its choices. The colony ship's hold is the
old hold exactly (and the tutorial's is still that hold with 10 metal).

### Choices on open points

- **"Which stats run higher":** colonists' stats are all 10 in the
  blueprint (traits alone moved them), so a lean gives each sleeper a few
  +1 points drawn by weight (`Person.StatBonus`, added on waking).
- **"Which jobs are more common":** jobs are chosen by the people from
  their stats and traits, so a job's lean is weight on its liked traits and
  its stat rather than an assigned job.
- **A mission's crew past** replaces the expedition origin's first line;
  the shared lines follow as before.
- **The tutorial's mission** is Survey and settle (the plan locks the rows
  but names no mission).
- **Older tests and vmtest scripts** keep the colony ship with a standard
  crew when the rows are left on Random (`randomIsColony`, set by the game
  package's `TestMain` and the vmtest guest, as `soundOpening` is); `debug
  expedition random` and `rollRows(t)` roll them.
- **A campaign with no setup** (built by hand in tests) rolls its sleepers
  as before the rows.

### What differs from the plan and why

- **The crew of the colony ship changed** for every seed even at standard
  size: all of this expedition now (decision 8), the mission's past line,
  and the colony's own lean. Four vmtest scripts named people or counted
  ore a different crew changes: `lives` (Tam is now Soren, 43),
  `lives_friction` (Sera is now Ryn), `tutorial` (an awake-again crew
  member stows 4 ore they carried, so two asserts read "at least 6"), and
  `expedition_opening` (below). Three Go tests likewise:
  `TestStrangeChangedPerson` (seed 61 to 64: two of four seeds give no
  souring in a day), `TestLivesCookSeatTable` (the person starts on the
  row that reaches the table's corner, as the old one happened to), and the
  awake-hop walkthrough's cargo check (fails on loss, not on gain).
- **Two bugs the new crews found, fixed:** a person beamed between levels
  could keep a path into the other level's tile indices and crash the
  game when the target's coordinates matched (`workerai.MoveTowardsTarget`
  now plans again); and the path search's heuristic could route through a
  solid structure (a bed, the vat) and the path was then refused with no
  retry, so a Labourer on the start room's far side found no way to the
  drive (`expedition_opening`'s seed 21): the exact search that walls
  already got now runs for solid structures too (`internal/path`).

### Not built

- Stage 3 (the mission's target, stale outcomes, the dashboard line) and
  stage 4 (rivals with vessels).
- The vessel and mission icons (row y = 48 on `icons.png`): the rows are
  text, like the rest of New Expedition.
- The shield's strength per vessel (the plan's "later, with the FTL plan").

### Checks

`make test` passes. `make vmtest-all`: 63 scripts; four failed on the new
crews before the fixes above, and each passes after. `make soak-observer`
and `make soak-expedition` pass their thresholds. Against the base commit:
the expedition soak's table is identical (its expedition is a fleet with no
lives); the observer soak's rows moved (it plays a human run's woken crew,
who are different people now): first bed by -50 to +50 ticks, first
locker from 1750 to 200 on seed 3 and 200 to 800 on seed 6, research
-650 to +650 ticks per seed, stairs dug 0 to 6, mines 3 to 7, seed 6 no
longer digs two stairs down, cancelled orders 1 to 9; nobody lost on any
seed. Both were run before the path fix.

**Rerun on the commit (a5249b9), with the fixes:** `make test` passes;
`make vmtest-all` 63 of 63 pass; `make soak` (all eight, the fixes being
shared code) passes every threshold. Against the base commit, whose soaks
were run twice and are the same both times: expedition, autonz, greyish
and grey run identical; observer moved (the new crew, as above); and three
moved from the path and movement fixes alone, since they have no human
crew: the hive soak's lichen cover by up to 0.1 at 10k and 20k ticks; the
hive run's spire and first launch ticks by a few hundred to a thousand
ticks on most seeds, seed 2 now launching (23190) where it did not, seeds
1 and 6 reaching their second world on day 116 and 110 rather than 68 and
67, and biomass at the end moving both ways (seed 9: 0 to 17); and the
autonz run's seed 7 biomass 17 to 15. Nobody lost on any seed. No
threshold was changed.

### Sprites

None used or needed for stage 1 (the rows are text).

## Stage 2 (as built)

Built on `claude/expedition-vessels-a80066` (2026-12-01). Developer detail:
`docs/developer/the_ship.md`, "Hulls"; player guide:
`docs/player/star_map.md`, "Your vessel, mission and crew". Save version 12
(raised in stage 1 for both stages). Every hull's shape and room, and every
number, DRAFT for the owner.

### What was built

- **`data/hulls.json`:** a hull per vessel, each an ASCII map (one glyph a
  tile: walls, shut and open doorways, floor, pods, beds, the hold, drive,
  generator, shield, vat, and fixtures by a legend). `internal/ship` parses
  it into rooms, doorways and spots and builds the level from it. The
  colony's map is built in too, as the fallback.
- **The colony hull is the old grid, tile for tile:** same rooms, pods,
  beds, doorways and damage, the same draws from the random source in the
  same order (checked against the old code for four seeds: every tile, its
  variant, and the source's next number), so the tutorial, the soaks and
  every older test and script see the same ship.
- **Four new hulls**, each with every feature: the start room with the
  hold, the bunks and the vat; the crew's own pod room beside it through an
  open doorway, with the shield; the engine room with the drive and the
  auxiliary generator, open from the start room; other pod rooms behind
  rubble, for the opening's dark rooms and breach; rolled wall damage; and
  room to build more pods.
- **Starting structures:** the science vessel's research lab; the military
  ship's armoury, four armoury racks holding 4 laser pistols and 2 marine
  torsos; the transport's cargo bay, eight cargo stacks holding 100 metal
  ore, 100 stone, 60 biomass and 40 crystal. The racks and stacks are new
  storage blueprints with the owner's sprites; `stowed` in
  `expeditions.json` fills them.
- **Everything that meant "the ship's centre"** now asks the run's hull:
  the camera, the ship settlement, the crew's spawn, where the woken step
  out, a colonist beamed up, the strange person. Another race's grid is
  still the colony's.
- **The test** (`internal/game/hulls_test.go`) checks each hull for every
  feature and that every needed room and structure is reachable on foot
  from the start room, before and after digging, through a breach, and with
  four more pods built; `TestHullsOpening` runs the opening on every vessel
  at every crew size.
- **vmtest:** `expedition_hulls` launches each vessel with a large crew
  and frames the whole hull (`debug hull`).

### Numbers per hull (DRAFT, `data/hulls.json`, `data/blueprints/structures/expedition.json`)

| Hull | Size (tiles) | Rooms | Pods | Beds | Fixtures | Stowed |
|---|---|---|---|---|---|---|
| Colony | 22 x 15 | 6 | 32 | 7 | none | none |
| Science | 25 x 24, a cross | 6 | 20 (6 crew + 8 + 6) | 5 | research lab | none |
| Military | 25 x 21, wings and a nose armoury | 7 | 24 (6 crew + 8 + 4 + 6) | 8 | 4 armoury racks (6 slots) | 4 laser_pistol, 2 marine_torso |
| Exploration | 31 x 7, a dart | 5 | 14 (6 crew + 6 + 2) | 4 | none | none |
| Transport | 30 x 19, a tower on a bay | 5 | 12 (4 crew + 8) | 4 | 8 cargo stacks (8 slots) | 100 metal_ore, 100 stone, 60 biomass, 40 crystal |

Each hull's pods are exactly its vessel's large crew, except the colony
(32 for 32). The bunks are the ship's beds; the cap on how many are awake
is still the settlement's 12 for every vessel.

### Choices on open points

- **Hulls as ASCII maps** rather than rooms by numbers: the owner can draw
  a hull in the file and see it; the parser and the hull test hold every
  rule a hull must keep.
- **The crew's own pod room** is the pod room with an open doorway to the
  start room, so a map says which by its doorways, and the opening never
  darkens it.
- **The armoury's arms** are 2 `marine_torso` rather than the stage 1
  data's `combat_vest`, which is no item.
- **Stowage is ordinary storage,** unrestricted, so it counts in the
  ship's stock and the haulers use it; a transport's holdings are the hold
  plus the bay.
- **Hull frames** at 16px tiles for every hull, one scale for all, clear
  of the minimap and messages.

### What differs from the plan and why

- **No workshop on the colony ship.** The plan's table gives it one; a
  workstation aboard opens the Crafter's work in the tutorial and in every
  older test, and the colony hull is kept the old grid exactly. For the
  owner: add `W` to the colony map and a legend entry when wanted.
- **"Strong hull" (military), "long sight range" (exploration), "good
  instruments" (science), "some of it not yours" (transport)** are not
  built: they are not hull layout. The science vessel's lab is there; its
  power waits on the drive like any workstation.
- **The bunks and the awake cap:** the hulls have 4 to 8 beds, but the
  first-run message's "The ship holds twelve awake" is the settlement's
  `RosterCap`, the same for every vessel.

### Not built

- Stages 3 and 4.
- A tile set per hull: all five use the hull tiles (the plan: "hulls need no
  new tiles").

### Checks

`make test` passes (the new `TestHullsEveryVessel`, `TestHullsOpening`,
`TestHullsFile`, `TestParseHullRefuses` with it). `make vmtest-check`
passes (`vmhook.go` gained `debug hull` and `setup.hull`). `make
vmtest-all`: 64 of 64 pass, the new `expedition_hulls` with them; the
tutorial's highlights land (the tutorial is the colony ship, unchanged).
`make soak` (all eight) passes every threshold, and every table is
identical to stage 1's commit: the colony hull builds as before, and only
human runs on other vessels see a new hull. One test expectation changed:
the transport's ship stock in `TestSetupVesselsAndSizes` now counts the
cargo bay with the hold.

### Sprites

Used, the owner's: armoury rack (192, 288) and cargo stack (224, 288) on
`colony_structures`. No placeholder and nothing more needed.

## Stage 3 (as built)

Built on `claude/expedition-vessels-a80066` (2026-12-01). Developer detail:
`docs/developer/expedition.md`, "The mission's place"; player guide:
`docs/player/star_map.md`, "Where the mission was". Save version 13 (older
saves refused). Every word, weight and number DRAFT for the owner.

**The owner's direction, given before the build (2026-12-01):** the mission
should add flavour, not feel like a built-in objective; the game is
survival and the story that comes out of it. So the mission is a memory the
crew carry, and the galaxy answers it with what happened while they slept.
Nothing completes, nothing is paid, nothing nags, and it never ends a run.
Decision 11's "first Aim" is a sentence of story instead.

### What was built

- **A place in the galaxy,** from the mission's own random stream: a new
  world 60 to 140 from where the ship came out, inward, reachable at
  regular speed on every vessel's starting fuel; or, for Discover the gates,
  the vault of the gate nearest the arrival. The galaxy's own systems,
  gates and factions are the same with any mission (tested). The world is
  kept out of contracts, faction sites, fleets and history like the
  Training Ground, but is seen and identified like any system.
- **The old charts:** a dashed circle on the Star Map, labelled ("where
  the colony should be"), round a point near the place, until it is found.
  The place shows once the ship's sight or a scan reaches it; the list tags
  it ("[the colony?]") and the info panel shows THE MISSION.
- **One line on the dashboard** (bottom right): what the crew were sent to
  do ("Sent to resupply a young colony."), then what they found.
- **What is there now,** rolled by weight from the mission's outcomes (12
  in all, below), built from existing content: structure scripts (village,
  graveyard, crashed ship, bunker, burial mound, standing stones, outpost,
  landing pad) and scenarios (zombie plague, wild hive, autonz incursion,
  crystalline blight). How late the ship is, is rolled and never shown.
- **Finding it,** on the ship's first arrival there: the line and tag
  change, Legends records it, and everyone of this expedition who is awake
  takes the outcome's mood and a line of memory in their past; a sleeper
  woken later takes the mood.
- **Survivors:** the derelict has 2 to 4 people asleep in pods outside the
  wreck, of an earlier crossing (decision 8). One of your people on the site
  opens a pod, and its sleeper wakes into the landing party.

### Outcomes (DRAFT, `data/expeditions.json`)

| Mission | Outcome (weight) | World | What is there | Mood |
|---|---|---|---|---|
| Deliver goods | dead (3) | earth-like, calm | ruined village, graveyard | -10, 3000 ticks |
| | left (2) | earth-like, calm | whole empty village, landing pad | -6 |
| | changed (2) | earth-like, zombie plague | damaged village | -12, 3000 |
| Distress signal | derelict (3) | moon | crashed freighter, 2-4 survivors | +6 |
| | cause (2) | alien, wild hive (hunters) | freighter torn open | -10 |
| Discover the gates | vault (1) | the gate's controls world | the vault | +8 |
| Find something | wreck (3) | frozen, calm | crashed colony ship, graveyard | -8 |
| | dug_in (2) | desert, calm | sealed bunker, burial mound | -8 |
| | marker (2) | moon | standing stones | -5 |
| Survey and settle | taken (2) | earth-like, autonz incursion | the machines | -8 |
| | overgrown (2) | alien, crystalline blight | the blight | -6 |
| | settled (2) | earth-like, calm | empty outpost, landing pad | -4 |

Moods last 2250 ticks (three days) unless shown. Target: distance 60 to
140, old charts radius 25, offset up to 15, 60 to 400 years late.

### Choices on open points

- **Found on the first arrival,** when the site is built (the crew see it
  from orbit), not on the first footstep.
- **The guided first landing has no mission's place,** only the premise
  line: its galaxy and Star Map stay as they were.
- **The mission's world is not one of the galaxy's systems:** not counted
  in the Star Map header's systems, not offered contracts or faction
  spread.
- **A survivor never wakes alone:** a found pod opens only with one of
  your people on the site.
- **Those awake feel it and remember it; those asleep only feel it** on
  waking (they were not there).

### What differs from the plan and why

- **No living colonies.** "A thriving colony that forgot them", "their
  descendants" and "settled by an earlier arrival" need living people who
  are not a rival faction, and the game has none yet (minor factions,
  simulation_direction.md step 9). A rival colony faction placed there
  would be a whole simulated rival in every run. Instead: the colony
  "left", the lost expedition "dug in", the promised world "settled" by
  someone who built and went. When living settlements exist, these are
  the outcomes to bring back.
- **No new gate:** Discover the gates points at the nearest existing
  gate's vault.
- **No datapads** at the mission's place: the found line, Legends and the
  crew's memories carry the story.

> **Note, 2026-12-23:** minor factions are step 3 of
> `simulation_direction.md`; its step 9 is Aims.

### Not built

- Stage 4 (rivals with vessels and missions).
- A mission marker sprite (the old charts are drawn).

### Checks

`make test` passes (the new `TestMissionPlaced`, `TestMissionGalaxyUnchanged`,
`TestMissionOutcomesFound` over all twelve outcomes, `TestMissionTexts`).
`make vmtest-check` passes (`vmhook.go` gained the `mission` state, `debug
mission` and `debug reveal map`). `make vmtest-all`: 65 scripts, the new
`expedition_mission` with them; `galaxy` failed once on its systems count
(the mission's world was counted), fixed by keeping it out of that count,
and passes. `make soak` (all eight, since campaign code the factions read
changed) passes every threshold, every table identical to stage 2's: an
observer run has no setup, so no mission. One test expectation changed:
`TestSetupSeeded` compares the galaxy without the mission's own world.

### Sprites

None used or needed: the old charts and tags are drawn; the sites use
existing structures.

## Stage 4: rival expeditions: design

Written 2026-12-20 on `claude/rival-expeditions-d9ac03` (from `dev` at
276861b), before any code. Section 6 of the plan says only: "Later they can
roll a vessel and mission too, so the player meets a military ship or a
transport that also arrived late." Every number below is a draft.

### What is true today (checked in code)

- **A rival human expedition** is the `colony` doctrine's rival view
  (`colony!rival`, faction key `mirror`, a second one `mirror.2`), seeded
  from the second rival box on (`seed_from` 2) by `seedRivals` (the New
  Expedition boxes) or `seedFactions` (a count: the soaks, the history
  dump, tests). It arrives on day 0, landed on a free landfall system
  (`arrivalSite`, `seedArrival`, `newShip`), with `seed_population` 4 crew,
  the rival block's `kit` in its hold (30 metal, 15 crystal, 12 wood, 6
  cloth, 10 stone, 12 rations, 48 algae), 80 fuel (`fleet_fuel`) and no
  techs.
- **One ship per rival, for life.** It has no `ships` block, so no tiers
  and no mothership: its class is always `scout` (`fleetClass`), its make
  "scout", its Star Map tag "HUMAN EXPEDITION SHIP", and a boarded deck is
  `crashed_ship` class `scout` (15 x 11: engine, quarters, bridge), named
  "Human expedition scout", with the crew in the middle and the hold in a
  locker. The player's five hulls (`data/hulls.json`) are not used.
- **It flies by the colony's expedition table** (`fleetMove`,
  `DepartShip`): after 4 days on a site it moves to a site in reach (fuel,
  `base_range` 40) that scores better by the margin (site tier and tags,
  unvisited, other presences), else hops after 40 days; it packs up at 1
  crew. Landed off a loaded level it grows to the site's capacity,
  researches its walk (basic_metallurgy, combat_armor, tactical_systems)
  and refines 4 fuel a day. On a loaded level its camp is run by the
  settlement director like any colony.
- **The player meets it** by crossing its flight or arriving where it waits
  in orbit: the Contact popup says what it is and offers Evade (fuel, caught
  10% of the time at its tier index 0), Board, and Parley while neutral
  (Parley only writes a Legends line). It is neutral until the player beams
  someone onto a site it holds, then hostile everywhere. Boarded, its crew
  fight (hostility 8); claimed, they may surrender (`data/prisoners.json`);
  a prisoner's page says how they were taken and aboard what; one who joins
  gets a Past line "… aboard the Human expedition scout, and joined the
  crew."
- **What the player can see of it:** nothing until seen from orbit, by a
  scan, or in scanner range; then the Star Map's dart and tags, the
  Factions tab's block (crew, cargo, landed or heading, fuel), Legends
  (`faction_landed`, `faction_departed`, `faction_hostile`, …). A camp it
  leaves becomes a ruin with a datapad holding its departure line.
- **The player's own mission** (stage 3) is a new world (`Mission: true`)
  kept out of faction sites and fleets, or for Discover the gates the
  nearest gate's controls world. Its outcomes are built content on that
  world.
- **Random streams.** Seeding draws from streams of its own per rival; the
  daily step draws from one stream per day shared by every presence and
  ship (`Seed*31 + day*2654435761`, locations in ID order), so anything
  that changes how many draws one rival makes moves the draws of every
  faction after it that day.
- **Saves:** `CampaignVersion` 10.

### 1. A rival's vessel

**Exists:** five vessels in `data/expeditions.json`, each a hull, crew
sizes, hold, knowledge, lean and stowage, all built for the player's ship
and crew. **Missing:** nothing reads a vessel for a rival.

**Recommendation:** each human rival rolls one of the five vessels (uniform)
at seeding, and the vessel sets a rival block of its own in
`expeditions.json` (`rival`: class, crew, kit, knowledge, an encounter
index), so the rival's numbers never touch the player's. What each part
costs:

| Part | Cheap? | How |
|---|---|---|
| Class and make | cheap | the vessel names a `crashed_ship` class: colony ship to `colony`, military to `warship`, transport to `freighter`, science and exploration to `scout`. The ship's make, the Star Map tag ("HUMAN EXPEDITION WARSHIP"), the Factions tab's row and the deck's name follow. One trap: a make must not be a hull id, or a claimed ship is taken for the player's own hull (`claimedShip`), so the colony's make is `colony ship`, not `colony`. |
| The boarded deck | cheap | `crashed_ship` by that class at its own size (colony 31 x 17 with two cryo bays, warship 29 x 15 with hangar and armoury, freighter 27 x 15 with cargo); a science vessel's deck passes `room_` names for a lab. The player's hull maps are not used: they carry the drive, pods and opening rules, and a deck is placed beside the docking deck at a size the boarding code knows. **Alternative:** stamp the player's hull map for the rival's deck, so a claimed rival military ship is the player's military hull. Not recommended now: a hull level is built whole, with pods, the drive and the start room, and claiming one would have to be told it is a rival's. |
| Its hold | cheap | the vessel's kit replaces the rival block's kit (data); the hold is what a boarding loots, so a transport is worth boarding. |
| Crew at landing | cheap | `seed_population` per vessel. Never fewer than today's 4, so no rival starts weaker than it does now. |
| The crew's leaning | **not cheap** | rival crews have no lives (no stats lean, traits or jobs rolled per person): the settlement makes plain colonists. Recommended: no lean for rivals in this stage. |
| Starting knowledge | cheap | the vessel's knowledge that is in the rival's research walk goes into its known techs at seeding (military: combat_armor, tactical_systems; transport: basic_metallurgy). The player's other starting techs (scanners, fuel refining) are not in the rival's walk and would do nothing there, so they are left out. |
| How its colony starts | follows | kit, crew and techs are what the settlement director builds from on a loaded level; nothing else changes. |
| Arms | cheap | a military ship's boarders carry what its armoury holds (laser pistols in the kit, armed on the deck). |

Draft table (all DRAFT):

| Vessel | Class (make) | Crew at landing | Kit (in place of today's) | Knowledge | Evade index |
|---|---|---|---|---|---|
| Colony ship | colony (colony ship) | 6 | today's kit + 20 metal, 10 stone, 24 algae | none | 1 (caught 25%) |
| Science vessel | scout (science vessel) | 4 | today's kit + 10 crystal | none in its walk | 0 (10%) |
| Military ship | warship | 5 | today's kit + 2 laser pistols, 1 marine torso | combat_armor, tactical_systems | 2 (45%) |
| Exploration ship | scout | 4 | today's kit, fuel 120 (not 80) | none in its walk | 0 (10%) |
| Transport | freighter | 4 | today's kit + 60 metal, 30 crystal, 30 stone | basic_metallurgy | 1 (25%) |

**Whose call:** the owner's (the player sees the class, the deck, the hold
and the crew). Mine: the data layout and the make spelling.

### 2. A rival's mission

**Exists:** five missions, each with a premise, a past line, a dashboard
line and outcomes built as content on a new world. The rival block's
`objective` hook is empty (direction step 8, motivations). **Missing:**
everything for rivals.

**Recommendation:** a rival rolls a mission (uniform) with its vessel, and
the mission is a **target** in the galaxy plus a **way of behaving there**,
which is the first real use of the motivation hook:

- **The target is an existing site, not a new world.** Rolled from the
  rival's own stream among the sites a presence may be on, 60 to 140 from
  where it arrived (as the player's distance), never the player's landfall
  or the player's mission world. Discover the gates picks the controls
  world of the gate nearest its arrival. **Why:** a new world per rival
  would add systems to the galaxy whenever a human rival is seeded, which
  moves the galaxy and the history dump, and its outcome content would be
  built for nobody. **Alternative:** a new world per rival with a rolled
  outcome, as the player's. Not recommended.
- **It is stale too**, in words only: on arriving the rival records a
  Legends line from a short list per mission that holds on any site ("…
  found no trace of the colony it was sent to supply"). The site is what
  the galaxy made it; nothing is built there for the rival. How late it is
  is never shown, as for the player.
- **The daily step:** while the target is not reached, the expedition
  table adds a mission term to its site score: a bonus for each unit a
  site is nearer the target than where the ship stands, and a larger one
  for the target itself, so the ship works its way there hop by hop within
  its fuel and range. On landing there it is reached (a day recorded, the
  term off). Then by mission: **settle** (Deliver goods, Survey and
  settle) keeps a bonus for staying on the target, so it settles there
  until the 40-day hop or its crew packs up; **search** (Answer a distress
  signal, Find something, Discover the gates) goes back to the table as
  today. **Gives up** after `give_up_days` (draft 80) unreached: a Legends
  line, the term off. A rival that cannot reach its target never strands
  itself: the term only weights sites the table already allows (fuel
  reserve, range).
- **Sharing:** two rivals may roll the same target (each rolls on its own).
  The player's new mission world stays the player's alone (it is kept out
  of faction sites today, and a rival camp there would change what the
  player finds). A gate mission may share its controls world with the
  player's Discover the gates by chance. **Alternative, for the owner:**
  sometimes send one rival to the player's own target, a race to the same
  colony; that needs the mission world opened to that rival and the found
  outcome to allow a camp.

**Whose call:** the owner's (the player can watch a rival head somewhere,
settle or give up). Mine: the term's shape.

**Draft numbers:** target 60 to 140 from arrival; mission term +0.02 per
unit nearer, +3 for the target, settle bonus +2 on the target; give up
after 80 days.

### 3. What the player learns, and how

**Recommendation, in the order the player meets it:**

- **Unseen:** nothing, as today.
- **Seen** (orbit, scan, scanner range): the ship's class, because a hull is
  seen. Star Map tags "HUMAN EXPEDITION WARSHIP", the Factions tab's fleet
  row "warship · crew 5 · …". The vessel's name ("a military ship") is in
  the Contact popup and on the boarded deck; the class is what shows from
  afar.
- **Met** (the Contact popup): the line names the vessel ("A human
  expedition's military ship crosses your path."). **Parley tells the
  mission:** today Parley does nothing but a Legends line; with this it is
  how a neutral rival says what it was sent to do and that it came late
  ("They were sent to resupply a young colony. Their clocks disagree with
  the stars too."). The mission is then known.
- **Boarded:** a datapad on the bridge (the `crashed_ship` bridge already
  takes `clue` and `event`) holding the mission's premise; reading it makes
  the mission known. The hold is the vessel's.
- **Prisoners:** the prisoner's page adds "Of the military ship, sent to
  resupply a young colony." (known by asking). One who joins takes the
  mission's own Past line, as the player's crew have ("Signed on to the
  military ship to carry supplies to a young colony."), then the joining
  line.
- **Known mission, shown:** the Factions tab's block gets a line under its
  header ("A military ship, sent to resupply a young colony; reached Ember
  Pit, found nothing."), and the old-charts style dashed circle is **not**
  drawn for a rival (the player does not have its charts).
- **Legends:** `faction_mission_reached` and `faction_mission_given_up`,
  recorded beside the site as every faction event, hidden while the rival
  is unknown, as today.

**Stays unknown until met:** the vessel's name and its mission (the class
shows from afar). **Alternative:** show the mission as soon as the ship is
seen. Not recommended: Parley would have nothing to give.

**Whose call:** the owner's, all of it.

### 4. Meeting them

**Exists:** the same Contact for every human rival; evading costs fuel and is
caught by the ship's tier index; boarders fight; claimed crews may
surrender. **No ship combat**, and none is built here.

**Recommendation, by vessel (no new answers in the popup):**

- **Evade:** the vessel's evade index picks the intercept rules' entry
  (above): a military ship catches the player 45% of the time, a transport
  or colony ship 25%, a scout 10% (today's).
- **Parley:** offered while neutral, as today, for every vessel. A military
  ship turns **hostile when boarded** as today; it does not refuse Parley.
  **Alternative:** a military ship never parleys. Not recommended: the
  mission is learned by Parley.
- **Boarding:** the deck and hold by vessel (section 1); a military crew is
  armed from its armoury and **surrenders less** (its surrender chance
  divided by a vessel `fight_back`, draft 1.5, the same place the traits'
  fight back divides it); a transport's or colony ship's crew more (draft
  0.75).
- **Who starts it:** still only the player. A military rival does not hunt
  the player's ship; it raids by the raid rung on the ground as every
  rival does once hostile, now with its pistols.

**Whose call:** the owner's.

### 5. How many, and when they arrive

**Exists:** the rival boxes pick a doctrine (or Random) per rival; human
rivals arrive on day 0 on a landfall.

**Recommendation:** no change to the boxes: every human rival rolls its
vessel and mission, with no pick for them on New Expedition (the rows are
the player's own setup; the galaxy's are rolled). Every human rival still
arrives on day 0: they all came out of FTL late together. A count-seeded
rival (soaks, the history dump) rolls the same way, so every human rival
has a vessel and a mission.

**Alternative, for the owner:** "also arrived late" as a staggered arrival:
each rival drops in on a rolled day (draft 0 to 60) at the rim and flies
in. It reads well (a ship appearing out of FTL mid-run) but it moves every
history row with a human rival far more than the rest of this stage, and
it changes the early game (fewer rivals at the start). Not recommended for
this stage; it fits better with direction step 1's ages.

> **Note, 2026-12-23:** the ages are the direction's step 5 ("Powers with an
> age"); its step 1 is the reframe.

**Whose call:** the owner's.

### 6. The simulated sites and the daily step

- **Its own source.** A rival's vessel, mission and target are rolled at
  seeding from a stream of their own, keyed on the campaign seed and the
  ship's presence seed (`rand.New(rand.NewSource(p.Seed*… + salt))`), never
  the global source, the seeding streams or the day's stream. Saved on the
  faction's row (`Faction.Vessel`, `Mission`, `Target`, `ReachedDay`,
  `GaveUp`, `MissionKnown`) so a loaded campaign plays on the same.
  `CampaignVersion` 10 to 11 (new fields only; no migration).
- **Built in two commits**, to read the checks:
  1. **Rolled and saved, read by nothing.** Soaks and the history dump are
     identical to the baseline; a run with no human rival is untouched.
  2. **Used.** What is expected to move, on purpose:
     - **The history dump**, rows with 2 and 3 factions (those with a human
       rival): the rival's population (crew 4 to 6), its moves toward its
       target, its settling or giving up. Because the day's stream is
       shared, a rival that draws differently also moves the hive's and the
       greys' draws on those rows; that is traced row by row, not
       accepted blind. Rows with 0 and 1 factions do not move.
     - **The expedition soak** (`make soak-expedition`,
       `soak-full-expedition`): its observer runs have Rival factions 2, a
       hive and a human rival. The mirror lift-off columns (`mir t/s/f`)
       move (the mission term makes table moves). The expedition's own
       colony moves only where it shares a site or a crossing with the
       rival. No rival and no colony may do worse; a seed where one does
       is a fault to trace.
     - **No other soak** has a human rival (observer: none; hive, autonz,
       greyish: one presence placed by hand; hive run and grey run: Rival
       factions 1). They should be identical.
- **The observer run's own expedition** (the colony doctrine itself,
  `AddExpeditionFleet`) has no vessel or mission and is unchanged: the
  mission term is zero without a target.

### Questions for the owner

1. **Vessel effects:** class, deck, hold, crew at landing (never under 4),
   knowledge in its walk, the evade index and surrender, as in the draft
   tables; no crew lean for rivals. *Recommended: yes, as drafted.*
2. **The rival's mission target:** an existing site 60 to 140 away (gates:
   the nearest gate's controls world), never the player's mission world;
   two rivals may share one. *Recommended: yes.* Or should one rival
   sometimes race the player to the player's own target?
3. **What it does about it:** head there hop by hop, then settle
   (Deliver goods, Survey and settle) or move on (the searches), and give
   up after 80 days. *Recommended: yes.*
4. **Stale for rivals:** a Legends line on arrival from a short list per
   mission, nothing built at the site. *Recommended: yes.*
5. **How the player learns it:** class from afar; vessel at Contact; the
   mission by Parley, a datapad on the boarded bridge, or a prisoner;
   then a line in the Factions tab and Legends. *Recommended: yes.*
6. **Meeting by vessel:** military catches more and surrenders less, arms
   its boarders; transport and colony ship surrender more; Parley for all
   while neutral. *Recommended: yes.*
7. **Arrival:** every human rival still on day 0 (no staggered arrival this
   stage), no pick for a rival's vessel or mission on New Expedition.
   *Recommended: yes.*

### Stage 4 decisions (owner, 2026-12-20)

The coordinating session put the seven questions above to the owner with
this note's recommendation on each; the owner answered "Yes, all seven".
These are the owner's decisions by approving the recommendations, not the
owner's own wording:

1. Vessel effects as drafted (class, deck, hold, crew at landing never under
   4, knowledge in the rival's walk, the evade index, surrender); no crew
   lean for rivals.
2. A rival's mission target is an existing site 60 to 140 away (the gates:
   the nearest gate's controls world), never the player's mission world;
   two rivals may share one.
3. It heads there hop by hop, then settles (Deliver goods, Survey and
   settle) or moves on (the searches), and gives up after 80 days.
4. Stale for a rival is a Legends line on arrival; nothing is built there.
5. The player learns the class from afar, the vessel at Contact, and the
   mission by Parley, a boarded bridge's datapad or a prisoner; then a line
   in the Factions tab and Legends.
6. Meeting by vessel: a military ship catches more, surrenders less and
   arms its boarders; a transport or colony ship surrenders more; Parley
   for every vessel while neutral.
7. Every human rival still arrives on day 0; no pick for a rival's vessel
   or mission on New Expedition.

**Possible later addition** (not asked for): one rival sometimes sent to
the player's own target, a race to the same colony. It needs the mission
world opened to that rival and the found outcome to allow a camp there;
nothing built in this stage stands in its way.

### Stage 4 decisions while building (owner, 2026-12-20)

Two results the brief said to bring back went to the owner as choices,
each with this session's recommendation first; the owner picked:

- **Rivals lost to hops gone wrong** (10 of 40 over 20 seeds and 200 days,
  3 of 40 before missions): "Lower mission hop risk". A leg flown toward
  an open mission's target rolls a reduced hop risk, a draft factor in
  data, tuned until losses are back near today's; targets stay 60 to 140
  away.
- **The greys' pinned pace** (`TestGreyishPaceRivalThree`), moved only
  because the human rival takes different free sites: "Yes, re-pin it".

## Stage 4 (as built)

Built on `claude/rival-expeditions-d9ac03` (2026-12-20) in two commits:
the vessel and mission rolled and saved with nothing reading them
(eee6807; `make test`, the history dump and `make soak-full-expedition`
identical to `dev` at 276861b), then what uses them. Developer detail:
`docs/developer/expedition.md`, "Rival expeditions (stage 4)". Save
version 11. Every word and number DRAFT for the owner.

### What was built

- **Rolled at seeding**, for every human rival (the count, the rival boxes,
  a spreading race's rivals), from a stream of its own (the campaign seed
  and the faction key): a vessel and a mission, uniform, and a target, an
  existing site 60 to 140 from its arrival (Discover the gates: the nearest
  gate's controls world it may land on). Saved on the faction row.
- **The vessel:** crew at landing, kit, fuel, the starting knowledge in its
  research walk; the ship's class and make (the boarded deck by class at
  its own size, the Star Map tags, the Factions tab's row, a derelict left
  by a hop gone wrong); its evade index at an interception; its crew's
  fight back at the claim; a military crew's armour from its hold.
- **The mission:** while open, the expedition table scores sites by how
  much nearer the target they are, the target itself highest, and the crew
  is restless (staying costs) while a site nearer it, worth a landing, is
  in reach; its range is its fuel. Landing there reaches it (a Legends line
  with what it found: the stale line); 80 days unreached it gives up (a
  Legends line). Then a settling mission (Deliver goods, Survey and settle)
  stays on its target; the searches go back to the table.
- **What the player learns:** the class from afar ("HUMAN EXPEDITION
  WARSHIP"), the vessel at Contact ("A human expedition's military ship
  crosses your path …"), the mission by Parley (a Star Map message), the
  ship's log on a boarded bridge, or a prisoner (a message, a line on their
  page, the mission's Past line when they join); then a line under the
  rival's header in the Factions tab, and Legends.

### Numbers (DRAFT, `data/expeditions.json`)

Per vessel: see the design's table above and the developer page; as
drafted except the military ship's kit, one marine torso and no pistols
(below).

Mission: target 60 to 140 from arrival; `per_unit` 0.1 a unit nearer;
`bonus` 3 on the target; `stay_penalty` 3; `settle_bonus` 2;
`give_up_days` 80; `hop_risk` 0.25.

### Choices on open points

- **The pull was too weak as drafted** (0.02 a unit, no stay penalty): no
  rival in twelve seeds ever left its arrival, a rich landfall scoring
  about 4 against the table's move margin of 1. Raised to 0.1 a unit with a
  stay penalty of 3; the penalty applies only while a site nearer the
  target, worth a landing, is in reach (otherwise a rival with nowhere
  nearer wandered away from its target), and an open mission's range is
  its fuel rather than the doctrine's 40 (otherwise most could not get
  nearer at all). Seven of twelve seeds reach their target; the rest give
  up (a threat world, or nothing worth landing on nearer).
- **`hop_risk` 0.25:** over 60 seeds of Rival factions 2 and 3 and 200 days,
  the rivals fly 3077 days toward their targets and 2126 otherwise, where
  `dev`'s fly 2769 in all. Parity of expected losses (flight days times the
  risk) is 0.21; 0.25 is the nearest round value not below it (2895
  risk-weighted days, 4.5% over `dev`). The legs after the mission is
  reached or given up, the way back, and legs away from the target roll the
  ordinary rate. Counted losses are small numbers: 6 of 120 on `dev`, 12 of
  120 here at 0.25 and also at 0 (all twelve after the mission ended), 14 at
  0.5, 22 at 1; `dev`'s 6 is under the roughly 11 its own flight days
  predict.
- **Derelicts from play** move with the losses: each rival lost to a hop
  leaves a derelict adrift (now of its vessel's class: a lost warship is a
  warship derelict). Expected about 4.5% more than `dev`; in the 60-seed
  sample 12 against 6.
- **The Contact popup** is 680 wide (was 520): the longest line (a second
  ship's title, "exploration ship", a long place name) is about 95
  characters.

### What differs from the design and why

- **Arms:** every colonist already carries a pistol, so the military
  ship's two pistols were dropped from its kit (they changed nothing, and
  with them the kit was 21 items in a camp locker of 20: the wood, packed
  last, landed on the ground where the director does not count it, and the
  camp of `factions_mirror`'s seed never built a bed). Its kit is one
  marine torso, worn by a boarder; a test keeps every vessel's landing kit
  inside one locker. Pistols in a hold still go into an empty hand.
- **The vessel's crew lean** is not built (decided: rivals have no lives).

### Not built

- One rival sent to the player's own target (a possible later addition,
  above).
- A vessel or mission icon (the plan's row y = 48 on `icons.png`): tags and
  lines are text.

### Art

None needed: decks use `crashed_ship`'s classes, and the tags are text.
