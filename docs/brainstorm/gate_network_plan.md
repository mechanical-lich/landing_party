# Gate network plan

Status: plan, decisions settled (see Decisions), not built. Written 2026-11-28
against dev e1eca9f. This is step 7 of `simulation_direction.md`.

## Goal

A galaxy has several gates. Each starts dark. Lighting a gate links it to
every other lit gate, and a ship at a lit gate can jump to any other lit gate
quickly and cheaply. In v1 every gate is a gate in space, as today's one is.

The builders stay a mystery: nobody knows who made the gates or where they
went.

## What exists today

- **One gate** (`internal/campaign/gate.go`, `galaxy.go`): a location of kind
  `gate`, a site in space with nothing to land on, placed a short hop (7 to
  11) from its **controls world**.
- **The controls world** carries a fixture that builds the `gate_vault`
  structure (27 x 23, guarded, with loot). Deep inside are the dormant gate
  controls.
- **Lighting it** is an ordinary repair order on the controls. The level flag
  `gate:on` is set, and `SwitchGateOn` records who did it and when, identifies
  the gate and its controls world, writes a Legends line, and posts an alert
  if someone other than the player did it. It is on for good.
- **A lit gate does nothing.** Its summary says it leads nowhere the ship can
  follow yet.
- **Travel** costs fuel equal to the distance on the Star Map
  (`Campaign.FuelCost`), and takes days in proportion (`JumpDays`). Galaxies
  have a radius of 110, 160 or 220, and a ship starts with 200 fuel, so
  crossing a large galaxy is several hundred fuel.
- **No rival** lights the gate any more; that went with the exit ending.

The galaxy holds the gate as single fields: `GateID`, `ControlsID`, `GateOn`,
`GateOnBy`, `GateOnDay`. About nineteen places in the code read them.

## Design

### 1. Several gates

- **How many** depends on the galaxy's size, set in data. 3 on a small
  galaxy, 5 on medium, 7 on large.
- **Where:** spread out, each in a different part of the galaxy, none inside
  a safe starting area. Each gate keeps today's arrangement: a site in space
  with its own controls world a short hop away.
- **Each gate has a name** (draft names from a list).
- **The data model** becomes a list of gates on the galaxy, each with its
  location, controls world, and whether, by whom and when it was lit. Saves
  break (a new save version).

### 2. Lighting

Unchanged per gate: fight through that gate's vault and repair its controls.
Each gate is lit separately and stays lit.

### 3. The jump

- **From a lit gate, the ship can jump to any other lit gate.** The Star Map
  offers it when the ship is at a lit gate and another lit gate is selected.
- **Cost:** a small flat amount of fuel (about 10, in data) and no days,
  whatever the distance.
- **The ship must be at the gate.** Getting to it and travelling on from the
  far gate are ordinary travel.
- **The route line** on the Star Map between lit gates is drawn differently
  from ordinary travel, so the network reads at a glance.

### 4. The first gate has to be worth lighting

One lit gate connects to nothing. Without help, the first vault a player
clears pays nothing until they clear a second. So lighting any gate
shows where every other gate is (seen on the Star Map, not identified), as if
the ring answered the rest of the network. The first gate then gives the
player a map of where to go.

### 5. Other powers

- **Any ship may pass through a lit gate:** human expeditions, grey
  freighters, autonz. A gate the player lights near home is also a door a
  rival can arrive through from across the galaxy.
- **Rivals do not light gates in v1.** The network grows only by the player's
  action. Rivals lighting gates can come later, with motivations.
- **A lit gate stays lit.** Nobody can switch one off.

This moves the off-screen simulation: once two gates are lit, a rival's route
between worlds can be shorter. With no gates lit it must be unchanged.

### 6. Vaults

Every vault is the same structure, but each rolls its guardians from a
different set, so no two vaults fight alike:

- **Existing sets,** one per vault: robots, mutants, zombies, wild hive
  growth, sentinels.
- **One new guardian made by the builders,** a machine that appears only in
  vaults. It needs a sprite and stats, and is the one piece of the builders
  the player actually meets.

How the builders' guardian is shared out (in every vault beside the rolled
set, or as one vault's whole set) is a design detail for the build.

### 7. Lore

Unchanged and unanswered. Each vault holds one datapad with a fragment about
the builders, a different one per gate. The text is a placeholder for the
owner to write.

## What this does not change

- Ordinary travel costs stay as they are in v1. (The direction document
  suggested raising them so gates matter more; that is a tuning step after
  playing with gates.)
- Remote command, the loaded-planet cap, and colonist lives.
- Races with no ship (a hive, grey or autonz player) do not jump. Whether a
  lit gate extends their reach is left for later.

## Steps

1. **Data and generation:** the list of gates, their placement and names,
   the count per galaxy size; every reader of the old single-gate fields moves
   to the list. Save version bump.
2. **Lighting per gate,** with its Legends line and alert naming the gate.
3. **The jump:** the rule, the fuel cost, the Star Map button and route
   drawing.
4. **The reveal** on lighting.
5. **Other powers:** rival ships route through lit gates.
6. **Vaults:** a guardian set per vault, the builders' guardian, and a
   fragment datapad in each.
7. **Tests, a vmtest** (light two gates by console, jump between them, check
   fuel and days), the off-screen history comparison, and docs.

## Decisions (owner, 2026-11-28)

1. **3 / 5 / 7 gates** for small, medium and large galaxies.
2. **A jump costs a small flat amount of fuel and no days.**
3. **The ship flies to a gate, then jumps.** The Star Map does not route
   through gates by itself.
4. **Lighting a gate reveals every other gate** (seen, not identified).
5. **Any ship may pass through a lit gate,** rivals included.
6. **Rivals do not light gates in v1.**
7. **Lit for good.** No switching off.
8. **Different guardians per vault:** existing sets, plus one new guardian
   made by the builders.
9. **A fragment datapad in each vault,** placeholder text for the owner.
10. **Ordinary travel cost is left alone** until gates have been played.

## Open for the build

- How the builders' guardian is shared between vaults.
- The builders' guardian needs a sprite (the owner's art) and stats.
  The sprite is drawn, art only: the Keeper, on the new sheet
  `assets/entities/builders_32x48.png` (64x48, not yet in
  `data/assets.json`), 32x48 at (0, 0) with a second frame at (32, 0).
  Colour is baked in, so its tint is white.
- Which rival ships already plan routes by distance, and so need the gate
  shortcut added.

## Out of scope

- Gates on planet surfaces or anywhere but space.
- Who built them.
- Leaving the galaxy.
- Building or moving more than one ship.
