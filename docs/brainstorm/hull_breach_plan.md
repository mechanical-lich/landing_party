# Hull breach plan

Status (corrected 2026-12-23): stage 1 built (see "Stage 1 (as built)");
stage 3 (air) built under `ship_stations_plan.md` stage 2b, build stages 1
and 2; stage 2 (suits for reaching things) not built as a stage of its own,
though the suit rule and the air now apply aboard derelicts and boarded
ships too. No recipe for space suits yet. Written 2026-12-04 against dev at
eda1ee0.

## Goal

A hull breach can be patched. The work is done in a space suit (owner,
2026-12-04: "my thought was to have space suits they can equip for this
purpose").

## What exists today

- **Breaches are scenery nobody can fix.** The damaged opening rolls one
  on one run in two: two to four corner tiles of a dark room become
  `hull_breach`, a tile open to space. It stays after the drive is
  repaired (`expedition_setup_plan.md`, stage 0, "Not built": "no way to
  patch a hull breach").
- **A tile open to space is impassable** to anyone without the
  `vacuum_resist` skill. The pathfinder and the movement rule already let
  someone with it walk there.
- **A suit already exists, in four pieces:** Enviro Suit, Enviro Helmet,
  Enviro Pants and Enviro Boots, each made at the armour bench and each
  carrying `vacuum_resist` and `radiation_resist`. They are worn through
  the Gear tab, by hand.
- **One place already needs it:** a breached section on a station
  (`hull_breach` structure) keeps its stores on a deck plate in the
  middle of vacuum, "which a colonist can only cross in a full enviro
  outfit".
- **Nothing aboard holds suits.** The art has a suit rack (shuttle bay
  row, `ship_stations_art.md`) and an "eva helmet" in the colonist layers.
- **No air.** A breach harms nobody; it only blocks the tiles.
  `ship_stations_plan.md` (decision 6) decides the ship has air, simply:
  a breached room has none until it is patched.
- **More breaches are coming:** `ship_combat_plan.md` has hits open them,
  and `derelicts_corruption_plan.md` has failing and derelict hulls full
  of them.

> **Note, 2026-12-23:** the ship has air now, and a breached room loses it
> and harms whoever is in it unsuited (`ship_stations_plan.md`, "As built
> (stage 2b, build stage 1: air in breached rooms)"). The suit rack is built
> (stage 1 below). Vacuum now wants all four enviro pieces, and crews wake
> in uniform (`enviro_outfit_plan.md`).

## Design

### 1. Patching

- **A Patch order on a breach tile:** click it, or drag over several.
  It is a build order like any other, with a cost in hull material
  (draft: 2 metal ore a tile, metal after `materials_plan.md` stage 3).
- **The patcher works in vacuum,** standing at the hole, so they must be
  suited. Nobody unsuited will take the order, and the order says why it
  is waiting.
- **A patched tile is hull again:** floor where it was floor, wall where
  it was wall. The room is whole.
- **Who does it:** the Labourer, as every build today. Later the Engineer
  (`ship_stations_plan.md`).

### 2. Suits

- **A space suit is one new item** (decision 2): a single suit that
  covers the whole body, worn over ordinary gear. The four enviro pieces
  stay as armour for hostile worlds.
- **Suits live on a suit rack,** a fixture aboard (the drawn sprite). A
  rack holds a few.
- **Suiting up is automatic** (decision 1): a person who takes work in
  vacuum walks to a rack, suits up, does the work and puts the suit back,
  with no order from the player.
- **Suits are finite.** How many people can work outside at once is how
  many suits there are.
- **A suit's air does not run out** (decision 3). A suited person is
  slower and carries less (draft), so nobody lives in one.

### 3. What else a suit is for

- **Crossing a breached section** to reach what is behind it, aboard the
  player's ship, on a station or in a derelict.
- **Salvage in a derelict** open to space.
- **Later, with air:** entering any room that has none; surviving a hit
  that opens the room a person is in, for those already suited.

### 4. With air (when `ship_stations_plan.md` builds it)

- A breach empties its room. Everyone in it without a suit is harmed
  until they get out.
- Patching every breach in a room lets it fill again.
- The Patch order and the suit rule here do not change; only the cost of
  leaving a breach does.

This plan is built before air and works without it.

### 5. The opening and the tutorial

- A run that rolls a breach now has something to do about it. The
  first-run message can say a section is open to space.
- The ship must be able to patch its first breach: it starts with suits
  on a rack, by vessel (decision 4), and the hold carries the material.
- The tutorial ship gets one breached tile and a step to patch it
  (decision 5), which also teaches the suit rack.

## Stages

1. **Patch and suit up:** the Patch order, the suit rack with the ship's
   starting suits, automatic suiting for vacuum work, the opening's
   breach patchable.
2. **Suits for reaching things:** breached sections on stations and
   derelicts, salvage in vacuum.
3. **With air,** when it is built: the harm, and rooms refilling.

## Decisions (owner, 2026-12-04)

1. **Suiting up is automatic, from a rack.** The number of suits limits
   how many work in vacuum at once.
2. **The space suit is one new item,** kept on racks. The enviro pieces
   stay as armour for hostile worlds.
3. **A suit's air does not run out.**
4. **Every ship starts with a suit rack and a few suits, by vessel**
   (more on a military or exploration ship), so the opening's breach can
   be patched on day one.
5. **The tutorial teaches patching, in one step:** the tutorial ship gets
   one breached tile and a step to patch it, between ordering the drive's
   repair and travelling.
6. **A breach never grows.** It stays the size it was made.
7. **The enviro pieces still resist vacuum.** A full enviro outfit crosses
   vacuum as today; the space suit is the easier, rack-kept way.

## Open for the build

- What a patch costs after `materials_plan.md` stage 3 (metal, not ore).
- How many suits each vessel starts with, and where its rack stands in
  the hull map.
- How much slower a suited person works, and how much less they carry.
- Whether a person in a full enviro outfit also takes vacuum work by
  themselves, or only someone suited from a rack does.
- Art is drawn and, since stage 1, wired (`ship_stations_art.md`, "Added
  for the plans"): the space suit as a worn layer (column 17 of the four
  armour sheets) and as an item at (176, 128); the suit rack was drawn
  before.

## Out of scope

- Air itself (`ship_stations_plan.md`, decision 6).
- What causes new breaches (`ship_combat_plan.md`).
- Walking on the outside of the hull.

## Stage 1 (as built)

Built on `claude/hull-breaches-ba4be9` (2026-12-04), from dev at 72088db;
dev merged in at 80a5579 (the owner's art and docs) and e6bda75 (farming
stage 2).
Developer detail: `docs/developer/the_ship.md`, "Hull breaches and suits";
the tutorial's part in `docs/developer/tutorial.md`, "Hull breach". Save
version 17 (older saves refused; farming stage 2 took 16). All text and
numbers DRAFT for the owner.

### What was built

- **The Patch order** (Orders → Patch, the human doctrine's orders list):
  click a breach, or drag over several. A build of `hull_patch`, taken by
  a Labourer as every build. A patched tile is hull again: floor where it
  was floor, a hull wall where the breach was the hull's edge (beside open
  space or nothing to stand on). The opening's breaches are inside the
  hull, so they become floor.
- **The space suit** (`space_suit`, decision 2): one item, worn over the
  ordinary gear (in no slot: a `Suit` component on the wearer), giving
  vacuum_resist. Slower work and less carried; its air never runs out
  (decision 3). It saves on its wearer and drops with everything else on
  a death.
- **The suit rack** (`suit_rack`): the owner's sprite, 4 slots that take
  suits only, buildable (Structures).
- **Suiting up is automatic and general** (decision 1): any task whose
  tile is open to space, not only a Patch. A person takes it only when a
  stored suit is free for them (suits less those already being fetched),
  walks to the nearest suit, puts it on, works, and once no vacuum work is
  left open hangs it on the nearest rack with room (else any container
  that takes it; with nowhere reachable, into their bag, from where the
  ordinary return stores it). The number of suits limits how many work in
  vacuum at once. Anyone already resisting vacuum (the enviro pieces the
  crew wake in) works as they are. Robots cannot wear one. Stage 2 only has to give its
  tasks a tile in vacuum, or widen `TaskInVacuum`.
- **Every ship starts with a rack and suits** (decision 4), at an `S` in
  each hull map, placed on a human run only (other races' ships have
  none), the suits from the vessel's `stowed`. Every hold already carries
  far more metal ore than a breach takes (40 or more against 8 at most).
- **The opening's breach is patchable on day one:** it now opens 2 to 4
  corners of the engine room (reached from the start room without
  digging) instead of a dark pod room's, and the first-run message says a
  section of the engine room is open to space and that someone suited
  from the rack can patch it.
- **The tutorial** (decision 5): the tutorial ship always has one breach
  tile, the engine room's top left corner, and a new step `patch` between
  `drive` and `to_bridge` (37 steps, every id kept). It passes on the order
  (nobody is awake yet, so it waits, as the drive's repair does), so it
  never stalls on a choice. The hold carries the patch's 2 metal on top of
  the 10 the beam step takes.
- **A breach never grows** (decision 6): nothing changes a breach but a
  Patch.
- **The order says why it waits:** a "Waiting:" line in the tile hover
  panel and in the Patch cursor's context: nobody here is a Labourer to do
  it; nobody here can wear a suit; no suit rack here, and no suit; no suit
  on the racks; every suit is in use. (Missing metal shows as the build's
  usual "Needs" lines.)
- **Field Manual:** "Suits and breaches" (topic `suits`).
- **The breach is drawn:** a space tile over a floor was never drawn (a
  vision marker), so the opening's breach was invisible since stage 0; the
  tile def gained `drawn`, set on `hull_breach` only.

### Numbers (DRAFT, in data)

| | | |
|---|---|---|
| Patch cost | 2 metal ore a tile | `build.json` `hull_patch` |
| Patch work | 40 | `build.json` `hull_patch` |
| Suit: work rate while worn | x0.75 | `items/expedition.json` `space_suit` `Suit.WorkMult` |
| Suit: carry while worn | x0.5 (20 units become 10) | `Suit.CarryMult` |
| Suit rack | 4 suits; 4 metal ore, 15 work to build | `structures/expedition.json`, `build.json` |
| Starting suits | colony 2, science 2, transport 2, military 4, exploration 4 | `expeditions.json` `stowed.suit_rack` |
| Opening breach | 1 run in 2, 2 to 4 engine room corners (unchanged odds and size) | `generation.json` `opening` |
| Tutorial breach | 1 tile; hold metal 10 + 2 | code (`breach`, `tutorialPatchMetal`) |

### Choices on open points

- **Starting suits and where the rack stands:** two on the civilian
  ships, four on the military and exploration ships (decision 4's "more"),
  all on one rack. The rack stands in the start room (science, military,
  exploration, transport) or, on the colony ship whose start room is full
  of beds, in the engine room beside the drive; never beside a doorway
  (the hull test checks it), so a crowd in a doorway cannot block the way
  to it more than to the breach itself.
- **How much slower and how much less:** three quarters the work rate,
  half the carry. Walking speed is unchanged (no movement speed exists to
  slow).
- **The enviro outfit counts** (the owner, 2026-12-04, after the first
  build had it not count): anyone resisting vacuum, by the enviro pieces,
  a worn suit or their body, takes vacuum work as they are. Every colonist
  starts wearing the enviro pieces (`colonists.json` StartingInventory),
  so a rack's suits are used only by people out of them (gear taken off,
  given away, lost); the tests and the vmtest take the gear off to try the
  suit rule.
- **The suit worn:** the owner's suit (`7e4e2b2`, column 17 of the four
  armour sheets in every build, brought onto this branch), as the armour
  tag `space_suit` on all four slots, the back piece hidden; the item's
  icon the owner's at (176, 128) on `items.png`.
- **Patch at the hull's edge:** a hull wall. None of today's breaches is
  at an edge; it is there for stage 2's.
- **Where the patcher stands:** beside the hole, like every build (within
  one tile); the rule asks for a suit because the work's tile is in
  vacuum.

### What differs from the plan and why

- **The opening's breach moved** from a dark pod room's corners to the
  engine room's: a dark room is sealed until the drive is repaired, which
  would have made decision 4's "patched on day one" impossible.
- **Suits come from any container holding one**, the racks first for
  their return: a suit stored elsewhere (a death's drop gathered into a
  locker) is still used.
- **Space suits cannot be made yet:** the plan names none, so there is no
  recipe; more come only from a build of racks (empty) and what each ship
  starts with.

### Not built

- Air and its harm, rooms refilling (stage 3, `ship_stations_plan.md`).
- New causes of breaches (ship combat); stations' and derelicts' breached
  sections (`space` tiles, not `hull_breach`: Patch does not apply to
  them) are unchanged (stage 2).
- Walking on the outside of the hull.
- A recipe for suits; a rack whose sprite shows how many suits it holds.

> **Note, 2026-12-23:** air, its harm and rooms refilling are built, under
> `ship_stations_plan.md` stage 2b. Ship combat now opens breaches
> (`ship_combat_plan.md`, stage 1). A docked or derelict wreck's hull holes
> are patchable breach tiles since derelicts stage 2. Save version numbers
> up to 21 in this plan are from before the numbering was restarted at 1
> (04eaf21, 2026-12-13). The code's `CampaignVersion` is 16 today.

### Known problems

- The build's message-log line reads "Built hull_patch" (the id, as every
  build's line does).
- When two Labourers start on one Patch, the one that loses it may carry
  its gathered 2 metal ore back later (the ordinary return), or into a
  pod, so the hold can show 2 less than spent for a while (the tutorial
  script allows for it).
- Suiting up waits for a person to pick the task; in the vmtest the
  Labourer took about 1,100 ticks to start, behind the woken crew's first
  chores.

### Older defects found (not fixed here, for the owner)

- **Colonists start in the full enviro outfit** (`data/blueprints/entities/colonists.json`,
  StartingInventory), so the opening's breach was never impassable to the
  crew, and the station `hull_breach` script's "a colonist can only cross
  in a full enviro outfit" is true of every colonist. With enviro gear
  counting, the racks matter only for people out of it.
  Decided 2026-12-20: crews wake in uniform with the enviro outfit
  stowed (the owner picked that option of three; recorded in
  `ship_stations_plan.md`, "Open for the owner"). Not built.
- **A hull breach was never drawn** (`internal/world/drawing.go`
  `drawTile` skips a space middle over a floor). Fixed narrowly here
  (`drawn` on `hull_breach` only) because the Patch order needs the
  breach seen; other space-over-floor tiles are unchanged.

> **Note, 2026-12-23:** built: crews wake in uniform with the enviro outfit
> stowed in a suit locker, and vacuum wants the whole set
> (`enviro_outfit_plan.md`, "As built (stages 1 to 3)").

### Art still needed

The worn suit and its icon are drawn and wired (the owner's `7e4e2b2`).

- **A suit rack with fewer suits** (optional): `ship_stations.png` row 160
  shows the rack with two suits always; an empty and a one-suit cell
  (32x32) would let it show its stock.

### Checks

Rerun after the owner's follow-up (enviro gear counts, the suit art) and
the merge of dev e6bda75 (farming stage 2), at d2f6011 on a quiet machine:

- `make test` passes (the game package 486 tests, campaign 162), run at
  71c1624; d2f6011 after it changes only the vmtest debug command
  (`breach strip all`) and two scripts.
- `make vmtest-all` passes (68 scripts); `make vmtest-check` ok. Two
  scripts needed changes for enviro gear counting: `hull_breach` takes
  everyone's enviro gear off (`debug breach strip all`), since a second
  Labourer in enviro gear patched it unsuited; `tutorial`'s hold and site
  metal checks allow the Patch's 2 ore already delivered (hold 6 to 8 at
  `crew_up`) or drawn twice (4 or more at `land_again`, `land_cargo`):
  a Labourer who gathered them and lost the order keeps them in their bag
  (here into a pod) while the next gathers 2 more. That ore is carried,
  not lost; it is the ordinary build's gathering (see Known problems).
- `make soak-observer` and `make soak-expedition` pass, and every row of
  both tables (12 and 10) matches the same soaks on dev e6bda75 exactly:
  neither soak meets a breach, the suit rule acts only on a task whose
  tile is open to space, and the starting rack and suits draw nothing
  from the shared random stream.

Earlier, at 7644c25 (before the follow-up), the same checks passed against
dev 72088db; on a loaded machine `TestContentShipsBuild` and
`TestContentPresetsBuild` failed their 100 ms build-time limit (125 ms) and
passed rerun quiet.
