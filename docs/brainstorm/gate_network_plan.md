# Gate network plan

Status: built 2026-11-29 and merged to dev (90d903b); see "As built" at the
end. Written 2026-11-28 against dev e1eca9f. This is step 7 of `simulation_direction.md`.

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

> **Note, 2026-12-23:** the Keeper's sheet is in `data/assets.json` (texture
> `builders`) and its blueprint in `data/blueprints/entities/builders.json`.
> The save version step 7 to 8 is from before the numbering was restarted at
> 1 (04eaf21, 2026-12-13); the code's `CampaignVersion` is 16 today.

## Out of scope

- Gates on planet surfaces or anywhere but space.
- Who built them.
- Leaving the galaxy.
- Building or moving more than one ship.

## Design note (build, 2026-11-29)

Written before coding, against dev fcbf74f.

**Data model.** `Galaxy.Gates []Gate` replaces the five single fields. A
`Gate` holds its location ID, its controls world's ID, its guardian set
(an ID into data), its fragment (an index into data), and `On`, `OnBy`,
`OnDay`. The gate's name is its Location's `Name`. The first gate keeps the
location ID `gate` and is chosen exactly as today (same stream, same
controls world); the others are `gate_2` ... `gate_N`. Save version 7 -> 8.

**Counts and tuning in data** (`data/generation.json`): `gates` on each
galaxy size (3 / 5 / 7) and a `galaxy.gates` block: `jump_fuel` (10),
`jump_days` (0), the draft names, the guardian sets, the builders'
guardian, the fragment texts.

**Placement of the extra gates.** After every system's history and quests
are made, from a stream of their own, so no system's archetype, history or
quests change: each extra controls world is a system rolled as a start
archetype (a planet with ground for the vault) whose bound history is
quiet, outside every safe start, in the landfalls' cluster, picked
farthest from the controls worlds already chosen (rolled among those
within 85% of the farthest). Its gate is placed as today's, a short hop
away and outside every safe start. Choosing among systems already quiet,
instead of forcing them quiet as the first gate's world is, is what keeps
the off-screen history identical to dev while no gate is lit.

**Readers moved to the list.** `GateLocation` / `ControlsLocation` /
`GateIsOn` / `GateSummary` / `SwitchGateOn` become per-gate (`Gates`,
`GateAt(locID)`, `GateByControls(locID)`, `LitGates`, `GateOn(g)`,
`SwitchGateOn(g, by)`, `GateSummaryOf(g)`). Callers: `Identify` (a gate
identifies its own controls world), the chart reveal in `generate.go`,
`safeStart`, the world manager's per-frame `checkGate` (now every loaded
controls world), the vault fixture's spawn (its params now come from the
gate), the Star Map's kind label, status lines and drawing, the vmhook
state and its `controls` / `gate` aliases, and the tests.

**The jump.** `Campaign.GateJump(toID)`: the ship's location is a lit gate
and `toID` another lit gate. `FuelCost` returns `jump_fuel` for it and a
new `Campaign.TravelDays(toID)` returns `jump_days` (ordinary travel keeps
`JumpDays(FuelCost)`); `WorldManager.Travel` uses `TravelDays` and skips the
interception roll on a gate jump (no time in flight). The Star Map's
Travel button reads "Gate Jump" when the selected row is a jump, the info
line says so, and the lit network (every pair of identified lit gates) is
drawn as solid gold lines, under the dashed trade routes, which skip
gate-to-gate pairs. No auto-routing: travel to anywhere else is priced as
before.

**The reveal.** `SwitchGateOn` marks every other gate seen (not
identified) and says how many answered.

**Rivals.** Only ships fly: greyish ships and colony expeditions (and the
observer's expedition, which is one). Hive eggs and autonz signals are not
ships and keep straight lines. A new `Campaign.shipRoute(from, to)` gives
the cheaper of the straight line and from -> lit gate A, jump, lit gate B
-> to (cost: both legs plus `jump_fuel`); with fewer than two lit gates it
is the straight line, so the simulation is unchanged. It is used for a
ship's range (`shipCandidates`), its fuel (`fleetView`, `DepartShip`) and
its flight (`setOut`, which records the two gates on the fleet so `Pos`
follows the legs). The scatter after a mothership is destroyed stays
straight (from open space to the nearest site).

**Vaults.** The structure script reads its guards from params: a heavy and
two guards from the gate's set (mutants, zombies, wild hive, robots,
sentinels; rolled per galaxy so the first five gates all differ), plus the
builders' guardian by the controls in every vault, and a datapad holding
the gate's fragment.

## As built (2026-11-29)

All seven steps, on `claude/gate-network-36ff13`. Developer reference:
[campaign.md](../developer/campaign.md) ("The gates"),
[factions.md](../developer/factions.md) ("Ships and the gates"); player:
[star_map.md](../player/star_map.md) ("The gates").

**As the design note said**, with these settled or changed:

- **Extra controls worlds** are systems already rolled temperate, alien,
  scorched or frozen (`controls_archetypes`, data) and already quiet. The
  first try allowed only the start archetypes (temperate, alien), which ran
  out of quiet worlds on a small ring galaxy and put a vault on a threat
  world; a second allowed moons, whose ambient radiation killed every guard
  without radiation resistance (zombies, turrets) within minutes. Spread:
  over 36 test galaxies no two controls worlds were closer than 21.
- **The builders' guardian is in every vault**, by the controls, beside the
  vault's rolled set (the open question). It is the one piece of the
  builders the player meets, so every vault shows it; a vault made wholly
  of keepers would leave the others without. The old brute's place by the
  controls is the keeper's; the set's heavy stands in the far room's corner
  and a guard in each room between, four guards as before.
- **The guardian sets**, dealt shuffled per galaxy so the first five vaults
  differ (gates 6 and 7 on a large galaxy repeat two): mutants (brute,
  grunts), zombies (elite, rage), wild hive (Wild Hive Guard, Wild Scythe),
  robots (the autonz enforcer and the dormant enforcer: the game has no
  other hostile robot; the security robot is the colony's own) and
  sentinels (sentry turrets). The set's guards are given
  `ignored_factions` "wildlife,builders" and the keeper ignores every set's
  faction, so they never fight one another (the vmtest watches all five for
  400 ticks).
- **The keeper's draft stats:** 40 HP, Str 14, Int 6, Dex 10, AC 14, 2d6
  melee, initiative 12, vacuum and radiation resistant, faction `builders`,
  `faction_humanoid` AI at hostility 10 (`data/blueprints/entities/builders.json`).
  Its sprite is the owner's: `assets/entities/builders_32x48.png` (texture
  `builders`, two 32 x 48 walk frames), added 2026-11-29.
- **Which rival ships route by distance** (the open question): only two
  doctrines fly ships, greyish and the colony's rival view (the human
  expedition, also the observer's expedition); both now take `shipRoute`.
  Hive eggs and the autonz signal are not ships and keep straight lines
  (the plan's "autonz" in "any ship" has no ship to give it).
- **The reveal and the flat gate fuel** landed in the steps 1-2 commit,
  since they live in `SwitchGateOn` and `FuelCost`.
- **A lit gate's summary** counts the other lit gates it reaches; the Star
  Map rebuilds its list when the lit count changes while it is open (a gate
  lit by a party working while the player watches the dashboard).
- **vmtest:** `light_gate <n>`, the aliases `gate<n>` / `controls<n>`, the
  state keys `campaign.gates`, `gate_count`, `gates_lit`,
  `selected_location.gate_jump` / `travel_days`, `travel_button`,
  `vault_guards`; the script is `gate_network.jsonl`. `galaxy.jsonl` now
  counts every gate (43 / 85 / 157 points) and one more seen at the start on
  small and medium.

**The off-screen history.** With no gate lit it is identical to dev
fcbf74f: the default and charted dumps byte for byte; the faction dumps
(0..4 rivals, seeds 1-5, 100 days, and 1..4, seeds 1-6, 300 days, with
detail) in every presence, population, day and tech. The only difference is
the "row N" column, a site's place on the opening Destinations list: an
extra gate within sight of the landfall is one more point on that list.
Nothing in generation moves (`TestExtraGatesChangeNoHistory`: a galaxy with
one gate and with its full count share every system's archetype, name,
history, tier and quests). **Once two gates are lit it differs, by
design:** a ship whose straight flight costs more than flying to a lit gate,
crossing and flying on takes the gates, so its days in flight, its fuel and
the sites in its range change, and with them where and when it lands, and
everything that follows from that. Hive eggs and the autonz signal do not
change. The history dump has no option to light gates; the measure is
`TestRivalShipsUseLitGates` (every gate of three large galaxies lit: 22 of
164 rival flights over 300 days went through the gates).

**Watch:**

- Zombies wander the vault's rooms rather than wait in theirs.
- The vaults' frames in the vmtest are dark (unlit, unexplored), as in the
  gate vmtest; the keeper is seen only by playing.
- The tutorial: gates are all farther from the Wreck Site than the Training
  Ground and outside its safe radius, and its travel lock refuses every gate
  (`TestGatesClearOfTheTutorial`); the tutorial vmtest passes.
- Remote command: a jump moves the ship between two level-less gates; a
  staffed world stays loaded through it (`TestGateJumpInPlay`), and the
  viewer stays where it was.
- Ordinary travel costs are unchanged (Decision 10); the FTL plan can build
  on `jump_fuel` and `jump_days` and on `Campaign.TravelDays`.
