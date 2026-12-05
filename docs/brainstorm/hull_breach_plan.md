# Hull breach plan

Status: plan, first decisions settled (see Decisions), not built. Written
2026-12-04 against dev at eda1ee0.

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
- Art is drawn, not wired (`ship_stations_art.md`, "Added for the
  plans"): the space suit as a worn layer (column 17 of the four armour
  sheets) and as an item at (176, 128); the suit rack was drawn before.

## Out of scope

- Air itself (`ship_stations_plan.md`, decision 6).
- What causes new breaches (`ship_combat_plan.md`).
- Walking on the outside of the hull.
