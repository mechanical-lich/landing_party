# The Ship

The Ship is the campaign's home base, reframed from an abstract roster/hold into
a **real, always-loaded level** that simulates in the background. It's where
every colonist who isn't currently beamed down physically lives, and it's the
first concrete consumer of the background-simulation architecture
(see [background_simulation.md](background_simulation.md)).

Status: **built**, held by ship since multiple ships stage 1, and more than
one ship since stage 2 (below).

## Ships by ship (multiple ships, stage 1)

`internal/game/player_ship.go`, `internal/campaign/ship.go`;
docs/brainstorm/multiple_ships_plan.md, "As built (stage 1)".

- **The record.** The campaign keeps one list of ships (`Campaign.Ships`),
  each with an owner: the player's, and every faction's ship (with its
  `Fleet`; factions.md, "Every ship in the one list"), so code that means
  the player's asks by owner (`ShipsOf(OwnerPlayer)`). A run has the
  player's one ship in it (`Owner` `OwnerPlayer`, `Deck` true): its place
  (`LocationID`), journey
  (`Transit`), awake limit (`RosterCap`, now its floor: the beds aboard
  raise it, ship stations stage 2a), damage from the crossing
  (`Opening`), Patch kits, name (its settlement) and make (its hull id).
- **The level.** The game holds each of the player's ships with a deck as
  a `playerShip`: the record, its `MainState` (always loaded, parked,
  stepped every frame in `TickBackground`, saved as
  `ship_<id>.json.gz`) and `orbitID`, the loaded location it orbits: its
  place's world, or the deck of a faction's ship held or left there, which
  it goes into orbit of and back with no jump (`deckOrbit`, `switchOrbit`;
  factions.md, "Boarding").
  What it carries is on the level: the hold and fuel, the shield, the
  drive, pods and sleepers, the vat, the people awake. Per-ship helpers
  are methods on it (`colonists`, `pods`, `shield`, `drive`, `locker`,
  `addToHold`, `hull`, `breaches`, `people`, `awakeAboard`, ...).
- **Which ship.** Code says which ship it means: the ship in view
  (`WorldManager.viewedShip`: the panels, the Star Map's travel, beaming,
  the crew list, the dashboard header, quest rewards, the tutorial); the
  ship a level, person or pod belongs to (`shipOfLevel`, `shipOfState`,
  `shipOfEntity`, `shipOfPod`: worker hooks, pods, drawing a deck); each
  ship's own journey and drive (`stepTransit(sh)`, `checkDrive(sh)`); or
  every ship (`wm.ships`: stepping, saving, counting, grief, haunts, the
  clock's fast forward).
- **The view** (`WorldManager.view`) is what the player looks at, apart
  from where any ship is: the ship in view and the world viewed
  (`Viewing`, remote command). `Current()` is the level the ship in view
  orbits. Since stage 2 a save records the last ship or world the player
  was on (`WorldManager.lastPlace`, set by `EnterShip`, `EnterCurrent`,
  `ViewLocation`; written as `Campaign.ViewShip` and `ViewWorld`, "" for
  aboard), wherever it is saved from, and a load opens on it
  (`ResumeView`): that world, else aboard that ship, else (no ship) the
  dashboard. A run that has been nowhere opens aboard its first ship.

## No ship left (ship combat plan, stage 3, piece 1)

`internal/game/no_ship.go`, `ship_removed.go`;
docs/brainstorm/ship_combat_plan.md, "As built (stage 3, piece 1)".

- **`noShipLeft`** is a run that flies ships and has none now. It is not
  `shiplessRun` (hive, autonz, observer), which never has one. The dashboard
  opens on Colonies, the Star Map has no ship's controls, the crew list is
  the colonies', and `site()` (the last colony on screen) stands in for the
  world under the ship. Quests are met and paid at the colony
  (`EvaluateQuestsAt`, `rewardColony`).
- **A load** makes no ship for a campaign that ever had one (`ensureShips`,
  by `ShipSeq`) and brings the loaded worlds back.
- **The run ends** by `runOver`: nobody awake on any ship or world, and no
  sleeper aboard any of the player's ships who can be woken (grown, with air
  or a room refilling). A level asks at its quest tick, the dashboard as it
  steps.
- **Taking a ship out:** `letGoShip` ends her being the player's and drops
  what waited on her, leaving her entry, level and all aboard; `RemoveShip`
  then drops those. Only the console's `ship lose [id]` calls it. Call it
  between ticks.

## More than one ship (multiple ships, stage 2)

`internal/game/ships_multiple.go`; docs/brainstorm/multiple_ships_plan.md,
"As built (stage 2)".

- **Making one.** Only the developer console makes a second ship:
  `ship [make]` (`AddPlayerShip`) at the place of the ship in view, in
  orbit where it is, of the hull named (the ship in view's when none). It
  gets its own level, hold (20 fuel, the default stock, 10 rations),
  shield, drive, vat, suit rack, bunks, an awake limit of its bunks, and
  six people in pods, two woken. A ship race (the greys) gets its start
  crew in a saucer of its own instead. Refused under way and in a run
  with no ship.
- **Names.** A ship's own name (`Ship.Title`, "Patient Heron") comes from
  lore's ship names (`lore.RandomShipName`, the "ship" type in
  `data/names.json`), from a source seeded by the campaign and the ship
  (`shipTitleFor`; never the global source), and is what the player sees
  (`playerShip.title`). Its settlement is apart: "<colony> Ship", then
  "<colony> Ship 2", ... (`shipNameFor`), the key of its task queue and
  hold; `isShipName` reads them for the storage pocket and
  `isPlayerSettlementName`.
- **Quest rewards** come aboard a ship of the player's at the quest's
  world (its `Location`, else where it was met; met aboard a ship, that
  ship), else the ship in view (`rewardShip`).
- **Kept apart.** Everything a ship carries is on its own level, so it is
  its own: fuel, hold, shield, pods, crew, power, orders, food, beds, jobs,
  alerts, its settlement. What reaches "the ship" without a level names
  it: the ship in view (`viewedShip`) for the player's orders, the ship of
  a level, person or pod for the simulation, the encounter's ship
  (`Encounter.ShipID`), the incident's (`Incident.ShipID`). A container
  aboard another ship never beams through the ship in view's hold
  (`beamDownFrom`, and `BeamResourceUpFrom` refuses a ship's container).
- **Names on screen,** only with more than one ship (`manyShips`): the
  dashboard header, the Global Inventory's
  hold per ship, the crew list, the food line, the Star Map's crew list,
  the view label (`ABOARD <NAME>` on a deck, `<NAME> AT <world>` on a
  world), the away reason, incidents, notifications, the encounter, an
  arrival, and the ship messages of the simulation (`shipWord`,
  `theShip`). With one ship every line reads as before.
- **The Ships tab** (`ships_panel.go`): the dashboard's last tab, in every
  run with a ship: a row per ship (`shipLine`: name, make, place, fuel,
  shield, awake against the limit, asleep; the ship in view marked ">"),
  a click going aboard (`enterShipByID`).
- **Switching.** The cycle key has a stop per ship (`shipStop`,
  "ship:<id>") with more than one ship ("" the ship in view with one); a
  ship's stop puts it in view and goes aboard. To Ship goes to the ship
  in view.
- **Several orbits.** Each ship has its orbit; a world two ships are over
  stays loaded when one leaves (`otherShipOrbiting`); a load puts every
  ship back in orbit (`orbitOthers`); the landing zone is kept per orbit
  (`WorldManager.land`).
- **Travel** (stage 3, `ships_travel.go`, `starmap_ships.go`). Every ship travels on its own,
  several at once, each with its own journey, fuel, shield wear and FTL
  moments (`stepTransit(sh)`). The Star Map plans for the ship in view; it
  draws every ship (a marker by its world, or along its journey) and
  selects one by a click on its marker or **Next ship** (`selectShip`,
  `ViewShip`). An arrival is news (named, `arrivedShip`) and ends the
  player's fast forward; the header's journey line is the ship in view's,
  else another's by name, with how many are under way. Encounters met
  while one is pending wait their turn (`Campaign.EncounterQueue`, saved
  since stage 6).
- **A ship out of sight** (stage 6). *Routes* (`ship_route.go`,
  `starmap_route.go`): a ship's `Route` is the stops after its journey,
  each with its mode; on arrival `finishJourney` calls `nextLeg`, which
  begins the next leg (`beginJourney`, so fuel, the drive and refusals
  apply) or stops the route short with a report when a leg cannot begin
  or the ship has an encounter or an incident waiting (`routeHeld`). A
  stop on the way keeps the player's fast forward; the last ends it.
  `RouteFrom` is where it began, for Return. The Star Map's Add stop,
  Return and Clear route (two or more ships) order the ship in view; the
  travel window plans a stop from the route's end (`legShip`,
  `Ship.LegFrom`). *Reports* (`ship_reports.go`): `report` posts a line
  and keeps it in the ship's log (`Ship.Reports`, 50 lines, saved);
  `stop` ends the fast forward and sets `autoHeld`, which holds the
  fast forward that runs with nobody to play until the player sets it
  again. Stops: a death aboard (from the death hook, `reportDeath`; the
  wound hook leaves a ship's death line to it, `woundDeathAboard`),
  someone starving for `shipStarvingReportTicks` (config, once a bout,
  `watchShips`; 30, the first look: starving kills in about 200 ticks), prisoners breaking out, a route stopped short. Logged
  without a stop: departures, arrivals, encounters, attacks, the hop's
  and the haunt's lines, the unguarded cell. With one ship the log and the
  stops are the same and no line names the ship (`aboardWord`). The Ships
  tab shows the ship in view's log under the rows (read once shown),
  "(n new)" on another ship's row, and Next ship. *Rings*: with two or
  more ships the Star Map draws the sight ring round every ship at a place
  and, with a scanner, the scanner ring round every ship
  (`drawFleetRings`). *Memory*: a world under a ship out of sight may be
  frozen past the cap (`orbit_freeze.go`; background_simulation.md).
- **Renaming** (stage 3): the Ships tab's name field renames the ship in
  view (`RenameShip`: trimmed, at most 32 letters, none another ship has;
  `Title` only).
- **Between ships** (stage 4, `ships_transfer.go`): at the same place (both
  at it, neither under way: `together`), a person awake
  (`TransferPerson`, against the other's awake limit), a sleeper
  (`TransferSleeper`, into a free powered pod) and cargo
  (`TransferCargo`) move across, from the Ships tab's transfer section
  (`ships_transfer_panel.go`). Ship names come from "<doctrine>_ship" in
  `data/names.json` when there is one (`shipNameType`: the greys'), else
  "ship"; a line from a ship's level names it with more than one
  (`shipWordOfLevel`, `hullWho`).

## Concept

- The Ship is a small fixed **10×10** level built from the abandoned-station
  tiles, with a single storage container to start.
- Every colonist not beamed down exists as a **real entity on the ship level**.
- It is **always loaded and always ticking** — in the foreground when you visit
  it, in the background (logic only, no rendering) otherwise. It is never frozen
  to disk while a campaign is active.
- Reached from the **Star Map via its own "Ship" button**.
- Beaming works exactly as today: open the Star Map, pick a colonist from the
  list, click **Beam Down** / **Beam Up** — but that now transfers an entity
  between the ship level and the orbited planet level.

## Why this reuses the background-sim work

| Piece | How the Ship uses it |
|-------|----------------------|
| Phase 1 — per-level event bus (`level.Events`, done) | The ship fires/consumes its own sim events, isolated from whatever planet is live. Free. |
| Phase 2 Part A — `stepBackground` | The ship **is** the first always-background ticker. Building it builds that path. |
| Phase 2 Part B — multi-loaded WorldManager | Contained to a **dedicated `shipLevel` slot + the current planet** = 2 levels, not the full `loaded map[string]` rewrite. A clean stepping stone to generalizing later. |

## The reframe: abstract `ShipState` → real `*world.Level`

Today `campaign.ShipState` is abstract — `Hold []*SaveEntity` + `Roster
[]*SaveEntity` with lazy `LiveHold()`/`Sync()`/`RebuildLiveEntity` round-tripping.
The Ship replaces that with a level:

| Today (abstract) | The Ship (real level) |
|---|---|
| `Roster []*SaveEntity` | colonist **entities on the ship level** |
| `Hold []*SaveEntity` | a **storage container entity** on the ship level |
| `storage.ShipProvider` scans `Hold` | scans the ship level's storage entities |
| bespoke ship serialization | the ship saves/loads like any level |

"Storage linked to the containers on the ship" falls out for free — the hold *is*
the container on the map. Beam-down/up become plain **entity transfer between two
live levels**.

## Decisions (settled)

1. **Layout** — fixed hand-authored 10×10 station template for v1 (reuses station
   tiles; not the `abandoned_station` *generator*, which makes 120–160-tile maps).
2. **What ticks** — **everything**, including `ScriptedAI`. The long-term vision
   is colonists keeping **"terrariums"** — captured creatures / found things they
   rebuild from mined material — so the ship must run the full AI stack, not a
   reduced subset. (Background ticks still skip only the rendering systems:
   Lighting, FOV, Emote, effects.)
3. **Needs** — colonists on the ship have needs (hunger, exhaustion) **just like
   on a planet**. This makes keeping the ship stocked with food a real logistics
   layer.
4. **Migration** — none. Nobody is playing yet, so the abstract `ShipState` can
   be replaced outright; no save converter needed.
5. **Capacity** — keep `RosterCap` as a numeric cap (it limits beaming up and,
   since colonist lives, waking sleepers; the bio-printer it once limited is gone).
6. **Beaming** — unchanged flow: Star Map → pick colonist from the roster list →
   Beam Down / Beam Up. The roster list is now "colonists currently on the ship
   level." Beam-down targets the **currently orbited location's** planet, which
   loads/enters on beam-down while the ship keeps ticking.

## Architecture

- **`shipLevel` slot.** `WorldManager` gains a dedicated always-loaded ship
  `MainState` (separate from `Locations`, which are star-map planets). It is
  never frozen while the campaign is active and is background-ticked whenever it
  isn't the live level.
- **Template.** A fixed 10×10 station layout (a stamp / structure template) with
  one storage container. Built once when a campaign is seeded.
- **Seeding.** `SeedNewCampaign` stops stocking abstract `Hold`/`Roster` and
  instead: build the ship level from the template, spawn the starting colonists
  as entities on it, place a storage container stocked with starting resources.
- **Storage.** `ShipProvider` reads the ship level's storage entities (owned by
  `ShipSettlementName = "ship"`), so crafting/quests still see the campaign-wide
  stockpile via the existing `MultiProvider{Level, Ship}`.
- **Star-Map "Ship" button.** `OverworldState` gets a button that enters the ship
  level (foreground) like landing on a planet; leaving returns to the Star Map,
  ship stays loaded + ticking.
- **Beam transfer.** `BeamDown(rosterIdx)` moves a colonist entity from the ship
  level → orbited planet level; `BeamUp(e)` moves planet → ship. Both levels are
  loaded simultaneously (ship always, planet when landed).
- **Background tick.** The ship runs `stepBackground` (Phase 2 Part A) — full
  logic/AI/needs stack, skipping rendering — whenever it isn't the live level.
  Its scenario has no hostile spawns, so `gm.Update()` is a no-op there.
- **Win/lose.** The total-wipe loss check must now count **ship-level colonists**
  (they were the `Roster` before).

## Build order

1. **Ship template + level** — fixed 10×10 station stamp with one storage
   container; build it headless and verify it generates.
2. **`shipLevel` slot on WorldManager** — always loaded, never frozen.
3. **Reseat Hold/Roster onto it** — colonists as entities, hold as the container;
   repoint `ShipProvider`; update `SeedNewCampaign`; fix the wipe check.
4. **Star-Map "Ship" button** — enter/leave the ship level.
5. **Beam-down/up as entity transfer** between ship and orbited planet.
6. **`stepBackground` for the ship** + tick it whenever it isn't live.

Steps 1–5 give a visitable, persistent ship. Step 6 makes it *live* in the
background — and is the reusable Phase 2 Part A machinery.

## Scenario interaction (decided; amended 2026-10-31)

The scenario stays a **global singleton** (= the currently-orbited location's
scenario); it is deliberately **not** isolated per-level. This is a feature hook:
a location's scenario can have **ship side-effects** (boarding parties,
contamination leaking up, derelict encounters) since the ship reads the same
active scenario.

Consequences:
- The ship's **lighting is intrinsic**, not scenario-derived — it's an enclosed
  powered hull, so `buildShip` sets `LightingMode: "fixed"`, `LightingAmbient:
  100` via `SettlementConfig`. `applyScenarioLighting` was guarded with
  `scenario.HasActive()` because the ship is built at campaign start, before any
  scenario is selected (this was a startup panic).
- **Gotcha for the background-tick step:** `gm.Update` spawns hostiles up to the
  active scenario's `HostileMax`. With a shared scenario, once the ship ticks in
  the background it would spawn the *orbited planet's* hostiles **on the ship**.
  So ship hostile-spawning must be **gated off** until a scenario explicitly
  opts in via a future `ship_effects` block — otherwise orbiting an infested
  planet dumps enemies onto your ship. (Handled: `suppressSpawns` on the
  ship's GameMaster.)
- **Amendment for background planets.** The global-scenario decision holds
  for *the ship* only. Once more than one planet is loaded
  ([background_simulation.md](background_simulation.md) Part B0), each planet
  must read its **own** scenario or a background planet spawns the orbited
  planet's hostiles. The ship keeps reading the orbited scenario explicitly,
  which preserves the `ship_effects` hook.

## The ship is its own settlement (decided)

The ship has its **own settlement**, distinct from the colony — name
`"<colony> Ship"` (`wm.shipSettlementName`). This is forced by the simulation
model: workers find their task queue via a **global, name-keyed lookup**
(`settlement.Settlements[colonist.SettlementName].Tasks`), and build orders go
into the level's `MainSettlement.Tasks`. If the ship shared the colony name it
would collide with planet settlements in that one global map slot, so ship
workers would pull the wrong queue. A distinct name keeps the ship's queue
separate while the colony's current planet stays loaded.

Consequences:
- `buildShip` creates/assigns the ship settlement (`ensureShipSettlement`,
  centered on the hull). Without a `MainSettlement`, build orders silently no-op
  — that was the "can't build on the ship" bug.
- Ship colonists are tagged with the ship settlement; **beaming re-tags** them
  (ship ↔ colony) as they transfer levels (`tagColonistSettlement`).
- Ship storage (starting locker + anything built aboard) is owned by the ship
  settlement, so it all aggregates in the ship inventory automatically — which
  also fixes the original "built containers don't show up" question.
- `WorldManager.IsShipEntity` is used where code needs "is this on the ship"
  (e.g. the storage inspector) rather than an owner check.

> Earlier this was attempted as "unify on the colony owner," but the global
> name-keyed task lookup makes a distinct ship settlement the correct shape.

### Teleporter Storage

A buildable `teleporter` ("Teleporter Storage", 50 cap) acts as the ship's
**beam staging area**: `shipBeamHoldEntity` prefers it over plain lockers, so resources
beamed up / quest rewards / seeded cargo land there for sorting. Falls back to
the first container if no teleporter exists. ("If present, the beam prefers it.")

## Stasis pods (colonist lives, stage 0)

A human run's ship holds the sleepers' stasis pods (`data/lives.json`
`sleepers`, 24) in the rooms other than the start room, eight to a room
(`ship.PodSpots`, `ship.MaxPods`: 32 since the engine room), and its level is drawn revealed so
the pods behind the rubble show. After play: everyone starts asleep (30
pods, the first six the ship's crew) and the start room has seven bunks
(`ship.BunkSpots`). The saucer has neither. See [lives.md](lives.md).
Since stage 2 of the expedition plan the pods, beds and rooms are the
vessel's hull's ("Hulls", below); the numbers here are the colony's.

Since the FTL plan's stage 1 the pods are reusable and buildable, and the
doorway from the start room up to the room above it starts open, with the
first pods in that room, so a person can walk back to one without digging
(lives.md, "Reusable pods").

## The algae vat (farming plan, stage 1)

A human run's ship starts with one algae vat (`seedVat`, at `ship.VatSpot()`:
the start room's bottom right corner, interior 5,5), so a Farmer can feed
about three people from the start. It grows by the campaign clock and so
grows the same in the background and in transit. See [farming.md](farming.md).

## Future

- **Scenario `ship_effects`** — opt-in block letting a location's scenario drive
  events on the ship (boarders, contamination, supply finds). The motivation for
  keeping the scenario global rather than per-level.

- **Terrariums** — captured creatures and found things, housed on the ship and
  rebuilt from mined material (the motivation for full `ScriptedAI` ticking).
- **Generalize** the `shipLevel`-slot pattern to N background planets (the
  original Phase 2 Part B), once the 2-level case is proven.
- **Ship expansion** beyond the fixed 10×10 (build out rooms, more storage,
  research/crafting stations aboard).

## The damaged opening (expedition plan, stage 0)

[expedition_setup_plan.md](../brainstorm/expedition_setup_plan.md) stage 0.
Code: `internal/campaign/opening.go` (what is saved, the part's place),
`internal/game/opening.go` (the damage aboard, power, repair, drawing),
tuning `data/generation.json` `opening` (`campaign.OpeningConfig`), text and
numbers DRAFT.

**The hull.** The bottom right room is now the **engine room**
(`ship.EngineRoom`), no longer a pod room, so `ship.MaxPods` is 32 (30
sleepers). Its doorway from the start room starts open (`isOpenDoor`), like
the crew's pod room's. Every human hull places the FTL drive at
`ship.DriveSpot` (running, `ftl_drive`) and the auxiliary generator
(`aux_generator`, the station generator's working cell, tinted) at
`ship.AuxSpot`, from `seedDrive` in `seedShipLives`. `ship.PodRooms`,
`ship.StartRoom`, `ship.Doorways` (each with the two rooms it joins) expose
the geometry the opening rolls on.

**Laid.** `WorldManager.applyOpening`, from `newExpeditionOpts` after the
crew and hold are seeded, for a human run (`livesRun`: not an observer run,
not another race) unless `soundOpening` is set. `Campaign.BeginOpening`
saves the ship's `Ship.Opening{DriveDown, PartAt, Dead, RestoredDay}` and adds the
part's fixture to `PartAt` (the Training Ground when the tutorial is on,
else `StartID`). Then, from `Campaign.OpeningRNG` (the seed alone, its own
stream: the galaxy, the crew and the simulation draw nothing different):

- the drive is swapped for `ftl_drive_down` (`Repairable` into `ftl_drive`,
  setting the ship level's flag `power:drive`);
- `dark_pod_rooms` (2) of the pod rooms holding pods, never the crew's own,
  go dark: their pods `StasisPodComponent.Unpowered`, every doorway into
  them a `sealed_door` (solid; the rubble there is cleared);
- `dead_min..dead_max` (1 to 3) sleepers die (`killInCrossing`), never
  leaving fewer than `min_survivors` (6) alive or `min_wakeable` (4) in lit
  pods: the pod becomes `stasis_pod_failed` (no longer a pod), a grave
  marker goes beside it (`graveSpot`, cause "in the crossing, asleep in
  stasis"), Legends records `died_in_crossing`;
- `debris_min..debris_max` (2 to 4) `ship_debris` (Choppable, not solid,
  drops a metal ore) on open floor in the crew's room and the engine room;
- one run in `breach_one_in` (2), `breach_tiles` (2 to 4) corners of the
  engine room become `hull_breach` (a middle tile with `space: true`,
  `drawn: true`: passable only to someone resisting vacuum). Since hull
  breach stage 1 it is the engine room, reached on day one, so it can be
  patched then (it was a dark room's, behind sealed doors); in the
  tutorial always one tile, the engine room's top left corner (see "Hull
  breaches and suits", below);
- the shield's health is rolled between `shield_min` and `shield_max`;
- the ship's light is `aux_ambient` (45; `shipAmbient` also sets it when a
  save is loaded).

**While the drive is down** (`Ship.DriveDown`):

- FTL is refused (`openingRefuses` in `BeginJourney`; the travel modal's FTL
  line and button read "drive down"); regular speed and gate jumps go. The
  debug and test instant `Travel` is not checked.
- The scanner is refused (`scanRefuses`; the button reads "Scan (no
  power)").
- A dark pod cannot be woken (`wakeReason`) or slept in (`SendToPod`,
  `PutInPod`, the free-pod search); its inspector says so.
  The one exception, so a run cannot lock: `emergencyRelease` opens a dark
  pod by hand once no lit pod holds anyone and nobody of the player's is
  awake anywhere (aboard, on a loaded level, or counted on a parked one).
- `workerai.Unpowered` (`unpoweredWork`): aboard, craft at a station in
  `powered_stations` and, with `research_powered`, research wait; checked in
  `pickAffordableTask` for everyone, robots too.
- Drawing (`drawOpening`, aboard): the world image is dimmed by
  `(100 - ambient) * 2` alpha, then the no-power icon (icons.png (112,16))
  over each dark structure (`unpoweredEntity`). The ship alerts
  (`ship_alerts.go`) show "AUX POWER - FTL DRIVE DOWN" while it lasts (the
  red alarm frame round the screen was removed, 2026-12-12).
- The dashboard header shows "Drive: down (auxiliary power)"; the Star Map
  list tags `PartAt` "[the drive's part]".

**The part.** `spawnLocationFixtures` places the `drive_wreck` fixture
(`DrivePartKind`, no quest component) by `partOffset`: on the Training
Ground at `tutorial_part_offset` (-1, -7) from the landing; elsewhere
`partSite`, a tile the landing walks to (4-way flood) at
`part_distance_min..max` (6 to 12) from it, in a direction from the fixture
hash. The landfall system is a safe start, so nothing guards it. The wreck
is Choppable (6) and drops `drive_part` (a material, tag `drive_part`); in
the clean-up, the drive wreck's drop goes into the clearer's bag instead of
the ground (a landing with no container still carries it home).
`handInPart` (every tick while down) moves a part carried aboard by anyone
not on a task or carrying it to storage into the hold. A carrier who dies
drops it where they fell, like everything they carried (lives.md, "Death"):
on a site the player clicks it and another picks it up; aboard it counts
as aboard (`partAboard`) and the tutorial's repair status says to click it
(`partOnDeck`).

**Repair.** The ordinary repair order: a click on the drive aboard
(`addRepairTask`), a build of `ftl_drive` (`build.json`: cost 1
`drive_part` and 2 `machine_parts` since materials stage 4, 120 work; every
hold carries the parts) that waits until the part can be had. While the part
is delivered and the work under way the drive shows its auxiliary cell
(`partFitted`). The finished build sets `power:drive`; `checkDrive` (from
`TickBackground`) then calls `restoreDrive`: `Campaign.RestoreDrive`, the
sealed doors removed, every pod powered, the light to 100, the alarm off, a
message and the Legends line `drive_restored`.

**Tests and vmtest.** The game package's `TestMain` sets `soundOpening`
(older tests get a sound ship); `openingOn(t)` turns the opening on
(`opening_test.go`, the tutorial walkthroughs). The vmtest guest also starts
sound: `debug opening damaged` before New Expedition turns it on; scripts
`expedition_opening` and `tutorial` play it. See vmtest.md.

## Hulls (expedition plan, stage 2)

[expedition_setup_plan.md](../brainstorm/expedition_setup_plan.md) stage 2.
Each vessel (`data/expeditions.json` `hull`) has its own starting hull, an
ASCII map in `data/hulls.json`, every shape and room DRAFT. Code:
`internal/ship/hull.go` (`ship.HullsPath`, on the game package's `TestMain`
absolute-path list; the ship tests set it themselves).

**The map.** One glyph a tile, centred on the bottom deck
(`Hull.OX`/`OY` = `(100 - w) / 2`, `(100 - h) / 2`):

| Glyph | Tile |
|---|---|
| ` ` | space |
| `#` | wall |
| `+` | a doorway shut by rubble |
| `/` | a doorway open from the start |
| `.` | floor |
| `p` | a stasis pod spot |
| `b`, `B` | a bed's lower tile (where it is placed) and its head above |
| `H` | the hold (teleporter) |
| `D`, `A` | the FTL drive, the auxiliary generator |
| `T` | the transit shield |
| `V` | the algae vat |
| `S` | the suit rack's spot, at most one (placed by the game on a human run: hull breach stage 1) |
| others | a fixture, by the file's `fixtures` (glyph to blueprint) |

`ship.ParseHull` refuses a map that breaks its rules: a room (4-connected
floor between walls) that is not a rectangle or touches space; a doorway not
in a wall between two different rooms; not exactly one of `H`, `D`, `A`,
`T`, `V`; the hold and drive in one room; a bed without its head; an
unknown glyph; no pod room with an open doorway to the start room. Rooms are
indexed in reading order of their top-left tile (`Room.Index`); a
`Doorway` names the two it joins (`A` left or above, `B` right or below).

- **Start room:** the room holding `H`. `Hull.Center` is its middle (crew
  spawn, the camera, the ship settlement's centre, where the woken step
  out).
- **Engine room:** the room holding `D`.
- **Pod rooms:** rooms with `p`. The crew's own is the pod room with an open
  doorway to the start room (the lowest index if several); it fills first,
  then the others in reading order, each room's pods in reading order
  (`PodSpots`). The opening darkens only the others.

**Built.** `Hull.Build(owner)`: `hull_floor` under every tile, `hull_wall`
on `#` and `+`, then one in `wallDamageOneIn` (4) inner walls (not touching
space on any of eight sides, open doorways never) become rubble walls (a
wall run up and down is vertical, facing its open side; any other
horizontal), rubble in every `+`, the hold and the fixtures (storage owned
by the ship). The draws from `math/rand` and their order are the old
colony grid's (doorways: vertical walls' in reading order, then horizontal
walls' column by column), so the colony hull builds tile for tile and
variant for variant as before, and leaves the source where it did (checked
when it was written). The game places the rest from the hull: beds, pods,
shield, drive and generator, vat (`seedShipLives`).

**Which hull.** `hullOf(c)` / `WorldManager.hull()`: the run's vessel's
(`setupVessel`, the colony when there is no setup: another race's colony
grid, a campaign built by hand). `buildShipLevelFor`, `seedShipLives`,
`applyOpening`, the camera, the ship settlement, `wakePod`, `SeedShipCrew`,
the strange person and a colonist beamed up all ask it. The package
functions (`ship.HullCenter`, `ship.PodSpots`, `ship.BuildShipLevel` and the
rest) are the colony hull's, for the other races and older tests.

**Stowage.** `seedStowed` fills a vessel's `stowed`: for each fixture
blueprint named, each thing is shared across that hull's fixtures in level
order (a stackable split evenly, the remainder to the first; anything else
one at a time round them). The armoury rack and cargo stack
(`data/blueprints/structures/expedition.json`, the owner's sprites at
(192, 288) and (224, 288)) are unrestricted storage (6 and 8 slots), so the
haulers use them like lockers and the stowage counts in the ship's stock.

| Hull | Size | Pods | Beds | Fixtures |
|---|---|---|---|---|
| colony | 36 x 15 (the old 22 x 15 grid with a flank of two rooms each side) | 32 | 7 | stations (below) |
| science | 25 x 24 (a cross, its corners filled with rooms) | 20 | 5 | a research lab, stations |
| military | 25 x 21 (wings, an armoury, a bridge and a mess) | 24 | 8 | 4 armoury racks, stations |
| exploration | 31 x 17 (a dart with a band of rooms above and below) | 14 | 4 | stations |
| transport | 30 x 19 (a tower on a bay, a room each side of the top) | 12 | 4 | 8 cargo stacks, stations |

**Tests.** `internal/ship`: every hull in the file parses, the file's
colony is the built-in map, the parser refuses each broken rule, and the
colony tests written for the grid. `internal/game/hulls_test.go`, per
vessel: every feature is there (pods for a large crew, two or more pod
rooms, beds in the start room, the hold, the drive and generator in the
engine room, the shield, the vat, the fixtures, the stowage); walking four
ways (the path search's moves) from the centre without digging reaches the
start, crew, engine, shield and vat rooms and every needed structure;
dug out, every room, structure and pod spot, with no floor shut in; a dark
room's corners are bare and opening them cuts nothing off; there is room
for at least four more pods outside the start room. `TestHullsOpening`
runs the opening on every vessel at every crew size. vmtest: `debug hull`
frames the whole hull (16px tiles); state `setup.hull`; script
`expedition_hulls`.

## Ship stations (ship stations plan, stage 1)

[ship_stations_plan.md](../brainstorm/ship_stations_plan.md), "As built
(stage 1)". Every number and line DRAFT.

**The blueprints.** `data/blueprints/structures/ship_stations.json`: every
cell of `assets/structures/ship_stations.png` but the suit rack (already
`suit_rack`) and the open cell door (a look of the cell door, unwired) is a
blueprint (126), `Resource` `ship_stations`, `Inanimate`, `Solid` (not the
pad marking or the privacy curtain), and a `ShipStation` component
(`internal/components/ShipStationComponent.go`): `Department` (the room it
makes: Bridge, Computing, Transport, Cryo, Sick bay, Engine room, Science
bay, Shuttle bay, Hydroponics, Cargo hold, Armoury, Brig, Crew quarters,
Mess hall, Rec room, Gunnery, Shipyard; the view port none) and `AuxDark`.
The bunk, crew bed and captain's bed are `Bed`s. They do nothing else: no
storage, crafting or job. The autocannon and munitions rack are buildable
since ship combat, and the beam lance and torpedo tube (see "The ship's
guns"); the magazine and the shipyard pieces are not aboard. The shuttle
(`shuttle.png`, 64x64) is not wired.

**Looks** (`internal/game/looks.go`). A look is a sheet beside the
station's own, `ship_stations_<look>` (`data/assets.json`): a station
keeps SpriteX/SpriteY and swaps `Appearance.Resource`, as the strange
person's corrupted robot does. `setStationLook`, `stationLookOf`; derelict
and corrupt are the entity's own (saved with it); vmtest `debug look`.
A wreck or the abandoned station sets them by its condition
(`internal/derelict`, `docs/developer/lore.md` "Derelict looks"), with the
colony's fixtures on `colony_structures_derelict` and `_corrupt`.
**Dark on auxiliary power:** `unpoweredEntity` counts a station with
`AuxDark` while the drive is down; `darkLook` is such a station in its
normal look, and `world.EntityResource` (a hook set round `DrawLevel` by
`MainState.Draw`) draws it from the dark sheet; `drawOpening` skips the
no-power icon for it. Pods, the research lab and the powered workstations
keep the icon. Dark on aux: the bridge, computing and transport, sick bay,
science bay, the engine room's machines, the shuttle bay's consoles and
lights, hydroponics' consoles and racks, the cargo hold's machines, the
charging rack, the brig's field and cell control, the guns. Lit (aux runs
them): cryo, engineering's life support and power board, the galley, the
quarters and the rec room.

**Departments.** A room is a department by what stands in it:
`departmentOf` counts the stations in a hull room by department, the most
wins (ties alphabetical); `MainState.roomName` (the hover panel's Room and
vmtest's `view_room`) gives it aboard, else the level's own room name.
Nothing is stored: building or removing a station renames the room.

**Each hull's departments** (decision 3: core stations come with the hull,
`data/hulls.json` glyphs in `fixtures`):

| Hull | Departments it starts with (core stations) |
|---|---|
| colony | bridge (helm, captain's chair, navigation, comms, sensors, viewscreen), cryo (cryo console in the crew's pod room), engine room (engine console, power board, life support), sick bay (diagnostic arch, surgery table, pharmacy), hydroponics (hydro console, grow racks), mess (galley unit, ship's range; no tables) |
| science | science bay (the lab, microscope, sample fridge, telescope, holo globe), bridge, computing (terminal, databank), sick bay, engine room (engine console, power board, life support), mess hall (galley, range, two mess tables, bench seats) |
| military | bridge (with the tactical console), armoury (the racks, gun rack, armour stand, weapons bench), crew quarters (the start room's bunks, two clothes lockers and keepsake shelves), engine room, mess hall |
| exploration | bridge, mess hall, science bay (telescope, microscope, sample fridge), sick bay, engine room |
| transport | bridge, mess hall, cargo hold (the bay: manifest terminal, cargo lift, containers, teleporter console and pad), engine room |

Every hull's engine room has a life support unit (stage 2b, decision 27).
Every new room is behind rubble (the owner, 2026-12-12); free time passes
over a seat it cannot reach (lives.md). Mess tables stand at least three tiles from a
doorway: a person in free time beside a seat is not moved on, and one
by the only doorway shut a room (`TestPersonWorksTheShiftAndSleepsOnce`).

**The colony's core.** `HullDef.Core` (`[7, 0, 22, 15]`, the old grid):
its tiles draw from the shared random source in the old order and the
flanks' variants and wall damage are hashed from their place, so the
colony ship builds and leaves the source exactly as before
(`TestColonyCoreDrawsAsBefore`); without it every seeded run after the
ship was built moved (the mirror's forty days starved one of four). The
old grid keeps its place on the level (36 wide, centred), so the tutorial's
tiles are where they were.

**Built aboard.** `data/build.json`: every station but the guns and the
yard, `ship_only`, in an aboard category of the colony doctrine's menu
(buildings.md). Costs by kind: a console 3 metal, 1 crystal and 1 circuits
(20 work), a machine 4 metal and 1 machine parts (25), heavy equipment 6
metal, 2 crystal, 1 machine parts and 1 circuits (40), furniture 2 metal
(8), beds and soft seats 1 metal and 1 cloth (6). Stations count as the
ship's machinery under materials stage 4's parts rule (`shipMachinery`).

**The living fixtures:** lives.md, "The ship's living fixtures".

**Tests:** `ship_stations_test.go` (the blueprints and sheets, the looks,
the Build menu, each hull's departments, dark on aux), `hulls_test.go`,
`internal/ship` (the core's draws), `internal/workerai/places_test.go`.
vmtest `ship_stations`.

## The bridge and the Engineer (ship stations plan, stage 2a)

[ship_stations_plan.md](../brainstorm/ship_stations_plan.md), "As built
(stage 2a)". Every number and line DRAFT; the numbers are
`generation.json` `travel.stations` (`campaign.StationsConfig`).

**Post jobs.** Four jobs in `data/lives.json` stand at stations (`posts`):
the Pilot (helm, flight engineer's console), the Navigator (navigation
table), Sensors (sensor console, probe rack) and the Engineer (the engine
room's machines and the FTL drive; also `craft` at the transit shield, its
`stations`). Their posts are their workplaces, so a post job opens where
one stands: aboard, never on the ground. The Pilot, Navigator and Sensors
share the cover group `bridge` and work a day and a night shift (half each,
as the guard); the Engineer 8 to 18. `workerai/posts.go`:

- **Choosing.** `ChooseJob` passes over a post job unless the game says
  its post wants someone (`workerai.PostWanted`, `WorldManager.postWanted`)
  and one of its posts is in the person's reach (a path that crosses no
  solid tile: not behind rubble). The bridge wants people while the ship
  is under way or has a route (the helm at regular speed only); the engine
  room while the drive runs and has worn below the mark (`drive_mark`) or
  the shield is failing, and an Engineer keeps the job while either is
  below full. A wanted post with nobody in it scores as six queued tasks
  plus five (nobody in the job). `PostCall` makes people rethink once a day
  when a post wants someone (as `MedicWanted`). A post job is nobody's
  disliked job (`lives.Disliked` leaves them out, so every old dislike
  stands).
- **Standing.** On shift with no queue work of theirs, `manPost` (from the
  idle state, before the idle count) walks the person to a post
  (`choosePost`): their own job's nearest while no other of their job
  stands at one; else, for a bridge officer, the nearest post of a cover
  group's job nobody staffs; else their own job's nearest free one. A post
  with no way there is passed over until bedtime (`WorkerComponent.PostsOut`).
  Beside it they set `WorkerComponent.Post` (and its tile; not saved).
- **Staffed.** `PostStaff` reads, for each post job, 1 while one of the job
  stands at one of its posts, `cover_share` (0.5) while only another of the
  cover group does: someone with a post set, no task in hand, beside the
  station, on shift, not drafted or down. A person stands at one post, so
  one person alone on the bridge gives one station's half or their own's
  whole.
- **Off the ship.** A post job the player set holds on the ground
  (`jobHeld`): the person takes the default job's work there
  (`effectiveJob`) and is that job again aboard (decision 11). One chosen
  by the person is given up.

**The game's side** (`internal/game/ship_posts.go`). `stepStations` (each
ship, each tick, from `TickBackground`) looks at the posts every
`sample_ticks` (10) and keeps it on the ship (`playerShip.staff`, not
saved), then runs the upkeep:

- **The helm.** `advanceJourney` (from `stepTransit`, in place of
  `Done++`) moves a journey by `journeyRate` thousandths of a tick a tick,
  the rest carried in `Transit.Carry`: 1000 as before with nobody at the
  helm and a sound drive; at regular speed with the helm staffed b,
  `regular_days_mult / (regular_days_mult - b * (regular_days_mult -
  pilot_days_mult))` (4/3 a Pilot, 8/7 cover); divided by `driveSlow` for a
  worn drive. `Transit.Gained` and `Lost` count the ticks ahead and behind;
  `Elapsed` the clock's. FTL is not sped.
- **Navigation.** An FTL hop's fuel is cut by `nav_fuel_cut` (0.15) times
  the table's staffing as it leaves, or the plot made there within
  `nav_plot_days` (1) before (`Ship.NavPlot`, `NavPlotAt`, saved: the
  Navigator plots the hop and the crew go to their pods; the hop spends
  it) (`navigatedFuel`, in `beginJourney`; the shield wears by the uncut
  fuel). A regular journey counts the table's
  staffing each tick (`Transit.Nav`: 2 a Navigator, 1 cover) and gives back
  that share of the cut on arrival (`arrivalLines`).
- **Sensors.** `scanFuel` cuts a scan by `sensors_scan_cut` (0.25) times the
  console's staffing (the Star Map's Scan button and the scan itself,
  looked at as it is pressed). `sense` marks the encounter a ship meets on
  arrival (`Encounter.Sensed`: 2 a Sensors officer, 1 cover); the Contact
  popup's third line (`sensedLine`) gives the crew (`Presence.Population`)
  and with 2 the hold (`Presence.Stockpile`).
- **Upkeep.** `Ship.DriveWear` (saved) is 100 less the drive's condition.
  Under way (not a gate) it gains `drive_drift_per_day` (1); an Engineer at
  their post takes off `engineer_per_day` (3) times the staffing; it is held
  between 0 and 100 - `drive_floor` (50). Only a ship whose drive runs
  keeps it (`driveKept`: a human run's, not on the opening's auxiliary
  power, not a launched ship with no drive). Below `drive_mark` (70) a
  journey runs up to `drive_slow_at_floor` (a fifth) longer. The Engineer
  mends the shield too, `shield_per_day` (5) times the staffing, a whole
  point at a time (`Ship.ShieldMend`, saved). An FTL hop's wear stops at
  `shield_floor` (25, the failing line: worn at its worst, never failing by
  wear alone). The Repair Shield order (`repair_shield`, +25 for its
  materials) is the Engineer's now (the Crafter lost the shield as a
  workplace).
- **Lines.** "Plotted at the navigation table: N fuel saved." on leaving;
  on arrival "Navigation saved N fuel on the way.", "A Pilot at the helm: X
  days sooner.", "The worn drive: X days later." (a tenth of a day or more)
  in the ship's log; the drive's condition on the Ships tab row ("drive
  59") and the dashboard header ("Drive: 59") while worn; the travel
  window's regular line adds "(18 with a Pilot)" with a Pilot aboard, and
  its FTL fuel is the navigated fuel.
- **The awake limit** (decision 15): `playerShip.awakeLimit` is the beds
  aboard (`sleepingBeds`: not treatment beds), never fewer than
  `Ship.RosterCap`, which is now the floor: twelve for the run's ship
  (`roster_cap`), `min_awake` (12) or the people aboard for a ship claimed,
  launched or made (`awakeFloor`). Waking, beaming up and moving between
  ships read it.

Rival and grey ships have no posts (no deck, or no lives); a directed
colony has no ship. A ship out of sight steps its people, so its posts
count as any ship's.

**Tests:** `ship_posts_test.go` (the jobs open aboard and nobody's
dislike, a Pilot taken up under way and the journey's rate, cover at half,
the rates, navigation's fuel, the sensors, upkeep, the shield's floor, the
awake limit), `internal/workerai/posts_test.go` (a post job off the ship,
one post a person). vmtest `ship_posts`.

## Life support (ship stations plan, stage 2b, stage 2 of its build)

[ship_stations_plan.md](../brainstorm/ship_stations_plan.md), decisions 27
and 29 and "As built (stage 2b, build stage 2)". Code:
`internal/game/life_support.go`, `workerai/posts.go` (`chooseIdlePost`).
Numbers: `generation.json` `travel.stations.life_support`
(`campaign.LifeSupportConfig`). Every number and line DRAFT.

**The condition.** `Ship.AirWear` (saved) is 100 less life support's
condition, kept while a `life_support_unit` stands aboard (`airKept`; every
hull of `data/hulls.json` starts with one in its engine room). `upkeepAir`
(each look at the posts, after the engine room's `upkeep`) adds
`wear_per_awake` (0.25) a day for each person awake aboard
(`breathersAwake`: anyone not in a pod, prisoners and sleepers in beds too;
not robots or animals), docked or under way and on auxiliary power, takes off
`per_day` (4) times the staffing, and holds it between 0 and 100 - `floor`
(50). **A ship with no unit** (claimed, launched without one, the unit taken
apart) has no condition: nothing wears, the air is never stale, a room
refills in `refill_ticks`; what it had worn to waits for a new unit. Failing
is build stage 3.

**Stale** (`airStale`, below `mark`, 70): each look renews the `stale_air`
mood (`data/lives.json`: -2, 750 ticks, so it runs out within the hour of the
air clearing or the person leaving) on everyone awake aboard, and a refill
takes `stale_refill_mult` (2) times as long.

**The job** `life_support`: posts the unit and the `water_reclaimer` (built,
not placed); Con, diligent and tireless; a day and a night shift as the bridge
(6 to 18 and 18 to 6, half each by name). One officer staffs about half the
day, two on opposite shifts all of it. Of any post job with a night shift
(the bridge's too), nobody chooses it while another holds it on their own
shift and the other shift is empty (`otherShiftEmpty`, in `ChooseJob`); the
player's choice is not held to that. Wanted (`lifeSupportWanted`)
when the air is stale; one who has it keeps it while life support, the drive
or the shield is below full. The Engineer's keep counts life support too. A
reclaimer on a ship with no unit opens the job but holds nothing up.

**Cover when idle** (decision 29; the mirror is the design's reading). The
two share the cover group `engine` with `cover_idle`, a looser rule than the
bridge's, which is unchanged. Each turn `chooseIdlePost` asks where they
should stand: their own post while it has work and no other of their job is
at one; else one of the other's, if it has work and nobody is there, for
`cover_share`; else their own. `workerai.PostHasWork` (`postHasWork`) is the
work: a condition a whole point down (`workPoint`), then until it is full
once they stand there, so nobody walks to and fro over a sliver; the shield
below full. One standing in leaves when someone of the post's own job stands
there.

**Seen:** the dashboard header's "Air: N" (`airHeader`) after "Drive: N",
while a point or more is worn; not the Ships tab's row. vmtest: `posts.air`,
`posts.stale`, `posts.holders.life_support`, `posts.staff.life_support`;
`debug air wear <n>`; script `life_support`. Tests: `life_support_test.go`.

## The ship's guns (ship combat plan, stage 1, piece 1)

[ship_combat_plan.md](../brainstorm/ship_combat_plan.md), "As built (stage
1, piece 1)". Every number and line DRAFT; the numbers are
`generation.json` `travel.stations.guns` (`campaign.GunsConfig`: `kinds`
names the blueprints that are guns, with each one's `reload_ticks` and
`hull`). `internal/game/ship_guns.go`, `gun_panel.go`.

- **Behind research:** `autocannon`, `munitions_rack` (`required_tech`) and
  `make_munitions` (`requires_tech`) need `ship_gunnery`; `beam_lance` needs
  `beam_weapons` and `torpedo_tube` `torpedoes`, each after it. All three are
  `manual_only`, so no director takes them. The military vessel starts with the
  first (`knowledge`).
- **A gun's kind** (`campaign.GunKind`): `reload_ticks`, `hull`, `guns_hurt`,
  `engines_hurt`, `munitions` a shot (0: power alone; `fed`, `anyFed`),
  `pierces` armour, `hole_one_in` of its own, `firing` cells. A new gun is a
  kind, a buildable and a place in the Gunner's `posts` and `workplaces`.
- **The Gunner** is a post job (above) with posts at `tactical_console` and
  `autocannon`, and `workplaces` only the gun, so it is open only where a
  gun stands. `lead_post` (`lives.Job.LeadPost`): the post that serves for
  all the job's others. A Gunner goes there first, and only there does the
  cover group stand in. `workerai.PostShares` gives how well each post tile
  is worked; `postWanted` never wants a Gunner, so nobody chooses the job.
- **The call** (`callGunner`, from `orderFire` and `stepGuns`):
  `workerai.CallToPost` (`workerai/post_call.go`) sets
  `LifeComponent.Called` (not saved) on someone awake who can reach a post.
  While it is set `LifeComponent.WorkingJob` is that job and
  `lives.PhaseAt` says work at any hour; `Job` and `JobSetBy` are left
  alone. `endGunCall` clears it when the order ends, or there is no power
  or munitions. With nobody to call it looks again every `gunCallLooks`
  looks.
- **The order** is `Ship.FireOn`, the target's id, saved. `orderFire`,
  `holdFire`; `gunTarget` is the ship alongside that may be fired on, or
  why not (owned, somebody aboard awake or asleep, no hull left).
  A crippled ship still held beside the shooter may be fired on too, to
  finish her ("Finishing a ship", below).
- **`stepGuns`** (each ship, from `TickBackground`, after `stepStations`)
  loads each worked gun by its share every `sample_ticks` and fires it when
  full for one munition. The loads are not saved.
- **`strike`** lands a hit on the target's loaded deck: `Ship.Hits`,
  `HullLost`, `Holes`; a random tile of `hullDeck` through `damageTile`;
  one in `hole_one_in` through `openHull`, which turns outer wall into
  `hull_breach`, so air, patching and suits need nothing new. Each hit
  rolls from its own source (`hitSource`: the campaign's seed, the ship,
  its hits so far), never the shared one.
- **After a load** `resumeAlongside` puts a firing ship back alongside its
  target, and the ship in view alongside the derelict it lies at.
- **What is drawn** (`ship_damage.png`): a gun's `firing` cells over it, and
  `hitFrames` where a hit lands (`showHit`), as `effect.TileFlash`. A wrecked
  fixture leaves `wreckage_of` by its name (`wreckageOf`), else `wreckage`.
  Test: `ship_damage_art_test.go`.
- **The scorches** are `hit_scorch` and `hit_scorch_wide`
  (`data/blueprints/structures/ship_damage.json`, sheet `ship_damage.png`).

**Tests:** `ship_guns_test.go`. vmtest `ship_guns`: state `guns`, `debug
focus breach`.

## The ship fight (ship combat plan, stage 1, piece 2a)

[ship_combat_plan.md](../brainstorm/ship_combat_plan.md), "As built (stage
1, piece 2a)". `campaign/ship_fight.go` holds the saved `Campaign.Fight` and
the numbers (`GunsConfig.Rivals`, `.Fight`); `game/ship_fight.go` runs it.

- **Starting:** `AnswerFight`. `fightOffer` says why not, or whom to wake;
  `startFight` holds the other ship's deck alongside as Board does.
- **`stepFight`** (after `stepGuns`, every `sample_ticks`) looks after the
  crew (`lookAfterCrew`), loads and fires their guns (`strikeOurs`), and
  settles breaking off, their flight and the end (`endFight`). Ended,
  `clearUp` patches, then stows. No fight, no work done.
- **Staying put:** `stayReason` (fighting, or `beaten`: no hull left) is
  asked by `travel`, `journeyReason` and `routeHeld`; `shipAwayReason`
  refuses beaming to the enemy mid-fight. `heldBeside` is where a load puts
  the ship back.
- **`LifeComponent.Called`** is used for the one who patches too
  (`workerai.CallToWork`); `FightSuit` marks whom the fight dressed.
- **Repair Hull** (`hull_repair.go`): a hidden build with `mend`, reported
  by `workerai.HullMended`. `repairKind` picks `hull_repair`, or
  `hull_repair_bare` with no hull left and too little metal `aboard`;
  `stepRepair` changes an open order as that changes. `cleanScorches`.
- **Damage** (`station_damage.go`, piece 2b): `damageStation` has a hit
  damage one `hittable` station of its compartment. `Ship.DriveHurt`,
  `AirHurt`, `ShieldHurt` and `GunHurt` (by place) are beside the wear and
  part of `driveCondition` and `airCondition`; the shield's is a part of its
  health. `mendDamage` (from `stepStations`) spends the Engineer's and Life
  support's staffing on it; `postHasWork` sends the Engineer to life support
  when that is next. `callMender` calls someone (`workerai.CallToPost`).
- **Outfits** (`sendForOutfits`): `suitQueue` at a time, the nearest to the
  locker first; more jam before it.
- **Turning a neutral:** `Campaign.FightTurns`, `TurnedByFight` (its own
  Legends event), `markHostile` (every loaded level at once).
- **Aiming** (`fight_aim.go`, piece 3a): `Fight.Aim` (`setAim`), one for the
  ship. `aimedShot` rolls each shot's mark (`markShare`: `on_mark`, more by the
  sensors' staffing) from a source of its own and takes the gun kind's
  `guns_hurt` or `engines_hurt` off her: `Ship.GunHurt` by `HerGun`, and
  `Ship.DriveHurt`. `strike` lands a hit on her engines in the room named
  `engine_room`, and a shot on the mark takes `mark_hull` of its hull.
  `stepFight`: a gun out does not load; none left, she tries to leave
  (`flee_disarmed`, less by her engines' loss); engines at nothing, she cannot;
  neither, she is crippled. `ClaimShip` wipes both.
- **Finishing a ship** (stage 3, piece 2): `game/ship_finish.go`,
  `campaign/ship_wreck.go`. `finishable`: the ship crippled in the last fight
  and still held (`heldBeside`). The panel's Finish her is the order to fire;
  Hold fire takes it back. `TakeHit` counts what a hit on a ship with no hull
  takes in `Ship.HullPast` (the hit that takes the last of the hull counts
  nothing); at `finish_hull` (`BreaksUp`) `breakUp` kills all aboard
  (`killAllAboard`), opens `wreck_holes` hull tiles that can be walked to
  from the helm (`tearHull`; no store is wrecked by it) and calls
  `Campaign.BreakUp`: `dropFleet`, `Ship.Wreck` and `NeedsDrive` set, the
  Legends line `faction_ship_destroyed`, `Fight.Ended` "finished".
  `beingFinished` keeps `reconcileBoarding` from counting her as taken when
  the last of her crew dies under the guns. `ClaimShip` clears `Wreck` and
  `HullPast` and leaves `NeedsDrive`. Tests: `ship_finish_test.go`,
  `ship_wreck_test.go`; vmtest `ship_finish`.
- **Losing the player's ship** (stage 3, piece 3): `game/ship_lost.go`,
  `campaign/ship_lost.go`, `game/ship_notice.go`. Beaten, `comeApart` sets
  `Ship.Apart` (`apart_ticks`), orders Repair Hull and queues a notice.
  `stepApart` counts it down: `holdHer` keeps one person at the order
  (`holdStuck` tries another), `runForPods` sends everyone from `pod_ticks`
  on, `findPodless` is who has none; any hull back ends it (`sheHolds`). At
  nothing `settleLosses`, between ticks, calls `loseShip`: `tearHull`, the
  drive wrecked, `killAwake` (the ordinary death), `letGoShip`,
  `Campaign.LoseShip` (her deck as a location, `Wreck` and `Lost`), and her
  level frozen to `wreck_<id>.json.gz`, so the last save keeps her own file
  until the next. A party aboard belongs to her own settlement's name
  (`foundWreckParty`). `claimDeck` on a `Lost` ship calls `Campaign.Reclaim`,
  not `ClaimShip`: she keeps her names, `RosterCap` and damage. `noticePopup`
  stops the clock as the incident popup does. Tests: `ship_lost_test.go`;
  `LP_HOLD=2,6` prints how often she is saved (`TestHoldTable`). vmtest
  `ship_held`, `ship_lost`, `ship_lost_all`.
- **Who else is called** (`fight_crew.go`, piece 3a): `callTheRest`, after the
  patcher and the mender: holders of `bridgeJobs` (`workerai.CallHolder`), then
  a Gunner for every gun in reach (`gunnersNeeded`; one, if the console can be
  walked to). `spareGunner` gives one back to patch or mend. `bridgeLast` puts
  the bridge's people last for the other calls. `tryPostsAgain` clears the
  posts someone gave up on when the route search's ration for the tick was
  spent. `breakFails` counts the helm.
- **Armour** (piece 3b): `pastArmour`. The player's ship by make
  (`guns.armour`, `sh.armour`), the other by class (`rivals.<class>.armour`,
  `herArmour`), in a fight only.
- **Emergencies** (`emergencies.go`, piece 3b): `wm.emergencies(sh)` is what is
  wrong aboard, from `emergencySources`, worked out when asked and not saved.
  Somebody of the player's down (`downEmergency`) counts in a fight or not.
  `shipAlerts` shows them with the alerts that are no emergency; in a fight
  `noteEmergencies` tells the log as each begins and ends. An alert may have an
  `Icon` (a cell of `icons.png`).
- **A holed ship's crew:** `dressHoledCrew`, as a shot opens her and as someone
  goes aboard: space suits and no armour for a vessel that `arms` its crew, the
  whole outfit for other people.
- **The deck plan:** `deck_plan.go` in `game` (what is shown) and `gui`
  (the `deck_plan` panel row).

**Tests:** `ship_fight_test.go`, `station_damage_test.go`,
`fight_neutral_test.go`, `hull_repair_test.go`, `fight_aim_test.go`,
`ship_gun_kinds_test.go`, `emergencies_test.go`, and
`TestFightTable` prints fights by vessel with `LP_FIGHTS` (`LP_AIM`, `LP_GUNS`,
`LP_SENSORS`). vmtest `ship_fight`, `ship_fight_lost`, `ship_fight_guns`,
`ship_fight_engines`, `ship_fight_lance`, `ship_fight_torpedo`,
`ship_fight_damage`: state `guns.fight` and `guns.damage`, target
`popup:fight`, `debug shiphit gun|drive|air|shield|land`, `debug focus hit`.

## Hull breaches and suits (hull breach plan, stage 1)

[hull_breach_plan.md](../brainstorm/hull_breach_plan.md), "Stage 1 (as
built)". Code: `internal/workerai/suit.go` (the suit rule, `PatchBreach`),
`internal/game/hull_breach.go` (the Patch order, why it waits, the rack
seeded, the vmtest state and debug), `internal/components/SuitComponent.go`.
Every number and line DRAFT.

**The Patch order** (Orders → Patch, `gui.CursorModePatch`, the human
doctrine's `orders`): click or drag (the marquee) over `hull_breach`
tiles; `orderPatch` posts a build of `hull_patch` (`build.json`: 2 metal
ore, 40 work, `patch: true`), taken by a Labourer as every build. When
done, `workerai.PatchBreach` clears the breach: floor where it was floor,
a `hull_wall` where a 4-neighbour is open space or has nothing to stand on
(the hull's edge). Dig never touched a breach (it digs solid tiles only).

**The suit rule** (decision 1), for any task whose tile is in vacuum
(`TaskInVacuum`: a space middle), not only a Patch. A worker who is not
`VacuumReady` (resisting vacuum by any means: a worn suit, gear such as
the enviro pieces, or its own skills) takes such a task only if it can wear a suit (`CanWearSuit`: a
worker with a bag and no chassis cap, so not a robot) and a stored suit is
free (`SuitsStored` less those claimed by workers already walking to one).
`HandleTaskState` then suits them up first (`handleSuitUp`: the nearest
container holding a `space_suit`, `PutOnSuit`), and the task runs as
usual. Idle and suited with no vacuum work left open, they hand it back
(`returnSuit`: the nearest rack with room, else any container that takes
it; with none reachable it comes off into the bag, where the ordinary
return stores it). The whole enviro outfit gives `vacuum_resist` (decision
7, and the enviro outfit's decision 3: the full set); a crew woken aboard
wear uniform, their outfits in the suit locker, so the rack's suits are
what a patch is done in (see "The enviro outfit stowed" below).

**The suit** (`space_suit`, `data/blueprints/items/expedition.json`): a
material (tag `space_suit`, `MaxStack` 1, so haulers store it and a rack
takes only suits), `Skills` vacuum_resist, and a `Suit` component
(`WorkMult` 0.75, `CarryMult` 0.5, `Armour` space_suit); its icon is the
owner's at (176, 128) on `items.png`. Worn, it is a
`Suit` component on the person (`Blueprint` set, the item's skills
copied), in no slot or bag: `skills.Has`/`All` read it, `moodMult`
multiplies the work rate by it, `CarryCapacity` the carry, the paperdoll
draws its armour tag (`space_suit`: the owner's suit, column 17 of the four
armour sheets in every build) on all four slots, the back piece hidden. It saves with the
person; a death drops it (`dropCarried`).

**The rack** (`suit_rack`, `data/blueprints/structures/expedition.json`,
the owner's sprite on `ship_stations.png` (128, 160)): storage, 4 slots,
`AllowedTags` `space_suit`; buildable (4 metal). A human run's hull
places it at its `S` (`seedSuitRack`, owned as the hold is), and the
vessel's `stowed` hangs its suits: colony, science and transport 2,
military and exploration 4. Another race's ship has none.

**Waiting, said plainly:** the tile hover panel's `Waiting:` line
(`HoveredTileInfo.TaskWaiting`, from `taskWaitingAt`/`vacuumTaskWaiting`)
and the Patch cursor's context: nobody here is a Labourer to do it, nobody
here can wear a suit, no suit rack here and no suit, no suit on the racks,
every suit is in use.

**Drawing:** a space middle over a floor is not drawn (a vision marker),
which left the opening's breach invisible since stage 0; the tile def's
`drawn` (`hull_breach` only) draws it.

**Tests:** `hull_breach_test.go` (every vessel patches its breach on day
one, suiting up (out of their enviro gear) and hanging the suit back; the patch floor or wall; the
waiting reasons and nobody unsuited working in vacuum; one suit, two
Labourers; an enviro wearer needs no suit; the worn suit's numbers, look, save
and death), `hulls_test.go` (the rack in the start room or the crew's pod room, never the engine room (the outfit's decision 11), off any
doorway, reached without digging; the engine room's corners reached and
cutting nothing off), the tutorial walkthroughs. vmtest `hull_breach`.

### The enviro outfit stowed

<!-- DRAFT: docs/brainstorm/enviro_outfit_plan.md, stages 1 to 3. -->
**The locker** (`enviro_locker`, "Suit Locker",
`data/blueprints/structures/expedition.json`): storage with no limit,
`AllowedTags` `enviro`, not solid; buildable (4 metal, Structures, in the
colony doctrine's list); the armoury locker's sprite on `ship_stations.png`
(224, 96) stands in. `StorageComponent.Accepts` takes a non-material item
whose armour tags name an allowed tag (no other container names an armour
tag). `seedEnviroLocker` (`enviro_outfit.go`) places one on every new
human ship (`seedShipLives`, `seedSecondCrew`), after the pods, on the
first free floor beside the suit rack in its room (left, right, above,
below, then the corners; never a doorway, a bed's head or a fixture),
owned as the rack is. The opening's debris shuffle keeps the locker's
tile in and passes it over, as it does the stations', so a seed's opening
is as before. `playerShip.enviroLocker` finds it; a ship without one (an
older save, a claimed hull) leaves everything as it was.

**Waking:** `wakePod` makes a sleeper from the `colonist` blueprint as
before (the same items, the same draws), then `workerai.StowOutfit` moves
the four pieces into the locker. A body woken from a stasis of its own
(`wakeBody`) is as it went under, and `PutInPod` stows the outfit first.
Anyone made elsewhere (an observer run's crew, rival and directed
colonies, a sleeper found on a site, boarders) wears it as before.

**The set** (`internal/skills`): `SetSkills` maps a skill to a piece
skill; `Has` and `All` hold the skill when head, torso, legs and feet each
hold the piece skill (`FullSet`). `vacuum_resist` wants `vacuum_seal`,
which each enviro piece holds (`armor.json`); `radiation_resist` stays on
each piece. Pathing, the step and the suit rule all read `skills.Has`.

**The orders** (`workerai/enviro.go`): `OutfitOnAction` (Suit up) and
`OutfitOffAction` (Stow outfit), set as a worker's current task as Equip
is, never queued or saved (a current task is cleared on load), taking
over from the task in hand (re-queued, or stopped). Suit up walks to the
nearest container holding a piece the person lacks and puts on a piece for
every slot without one (`SuitUpFrom`; what it covers goes to the bag);
Stow walks to the nearest suit locker (else any container that takes a
piece) and hangs every worn piece up, each freed slot taking back the best
gear for it from the bag (`StowOutfit`). The Gear tab shows `[Suit up]`
while a piece is missing and `[Stow outfit]` while one is worn
(`OutfitRequestedEvent`).

**Beaming:** `BeamDown`, unless `WorldManager.beamBare` (the Star Map's
"Beam down in enviro gear" toggle, `enviroToggle`, shown on a ship with a
locker; not saved), fills only empty outfit slots from the locker
(`FillEmptyFrom`: the owner, decision 9); the Star Map's line says what
they landed in (`beamedDownLine`). `BeamUp` stows the outfit into the
locker. **Teens** (`becomeTeen`) lose the pieces the new body was made in.

**Tests:** `enviro_outfit_test.go` (the locker on every vessel and what it
takes; Suit up and Stow, the displaced helmet back on; the full set; woken
in uniform, the random source unmoved; vacuum wants the whole outfit,
radiation one piece; beaming in the outfit and back, bare, over other
armour and with every slot full; a pod stows it), `lives_family_test.go`
(a teen in uniform), `hull_breach_test.go`. vmtest `enviro_outfit`.

## Air aboard (ship stations plan, stage 2b, stage 1 of its build)

[ship_stations_plan.md](../brainstorm/ship_stations_plan.md), "Stage 2b:
air and Life support: design" and decisions 23 to 31. Code:
`internal/game/air.go` (compartments, the air map, the refill),
`internal/game/air_view.go` (the tint, the Room line, the alert, pods,
the vmtest state), `internal/world/air.go` (`Level.Air`, `Airless`),
`internal/workerai/air.go` (kept out, walking out), `internal/systems/AirSystem.go`
(the harm). What keeps it: "Life support" below (the build's stage 2).
Every number and line DRAFT.

**Compartments** (decision 23): on each of the player's ships
(`wm.ships`) and each deck they board (below; never a site or station), the walkable
floor parts into compartments, closed in by walls, solid middles
(rubble), door entities (open or shut) and the hull map's doorways
(`ship.Hull.Doorways`: seals people walk through). Stairs join decks. A
compartment touching a space tile (a breach), a tile with nothing to
stand on, or the level's edge has no air; so do the breaches beside it.
A doorway or door has air while a compartment beside it has.
`findCompartments` floods the level; `stepAir` (every `sample_ticks`)
finds them again only when a hash of the tiles in the ship's bounds and
its doors' places (and whether an airlock's stands open) changes, or while a room refills (finding them every
look slowed a fast-forwarded journey). The map is `world.Level.Air`, not
saved.

**Airlocks and boarded hulls** (decisions 34 and 36, `ship_airlocks.go`): each hull
of `data/hulls.json` names an `airlock`, an outer wall tile, where `Build`
puts the inner door of a sealed one (`ship.SealedAirlock`): a chamber of
3 by 2 tiles built out from the hull, closed in by hull wall, and an outer
door across from the inner. Both are shut and locked; each seals on its own, so the
chamber is a compartment apart, named "Airlock" on the level (it is outside
the hull's map, so not one of its `Rooms`). A map with no room for the
chamber outside that wall is refused. A boarded ship's deck gets one
as it is built, and the gaps its script tore (`hullGaps`: floor beside open
space) and the rubble in its outer wall (`outerRubble`) become hull wall
(`finishBoardedHull`), so it has air from boarding on. A deck built
between decisions 34 and 36 keeps the `hull_breach` tiles its gaps became,
and once claimed has no air until patched (`claimedAirLine` tells of it, as
of a claimed derelict). A deck built before that, without the level flag
`airlocks_fitted`, has its gaps closed with airlocks on its first tick as
the player's (`fitClaimedAirlocks`).

**Using an airlock** (`internal/airlock`, `airlock_orders.go`,
`workerai/door_orders.go`): there is one kind of airlock door, marked by
`AirlockDoor` (`Held`: another's lock, forced before it opens to an order).
It opens and shuts by order only and knows nothing of any other door; two
round a room make an airlock. Shut is `Locked`, so no route goes through and
`FactionDoorSystem` leaves it alone; open is neither locked nor solid. The
orders are `open_door`, `close_door` and `force_door`, taken by anyone who
can reach the door from their side (`PlayerSent`, `doorSide`); one nobody can
reach, or a close with somebody in the doorway, stays queued with its reason
(`DoorWaiting`). An open one holds no seal (`LetsAirThrough`): the one kind
of door `findCompartments` floods through. A room between two of them with
the ship's air held behind one is not told of as a room without air
(`isAirlock`). `ontoSpace` reads which door is the outer one, for the hover.
A boarded ship's party beams onto a gantry outside the outer door
(`layGantry`). An `airlock` built where the level has an air map (aboard a
ship) is fitted as one (`airlock.Fit`); one without `AirlockDoor` (on the
ground, an older save's) does as any door.

**Boarded decks** (decision 35): `stepDeckAirs` keeps the air of every
loaded deck of a ship not the player's (`MainState.deckAir`; the player's
own is `playerShip.air`, both a `deckAir`). `BeamDown` and `TransferPerson`
see people safe (`protectForDeck`): one not `AirProtected` going where there
is no air puts on a space suit from the racks (`SuitFromStores`), or is
refused. `returnSuit` never takes a suit off without air.

**Ships with no hull map** (`mapHull` nil: claimed, launched, the greys'
saucer): a room is what walls and doors close in. A gantry (`gantryTiles`:
nine tiles or more closed in on one side at most) is outside: no alert, and
a breach beside it patches as wall (`workerai.OutsideHull`). The saucer's
tint and alert show only while someone who breathes is aboard
(`airMatters`).

**The refill**: a compartment that had no air and is closed again (its
last breach patched, its airlock door shut) stays without air for
`refill_ticks_per_tile` (30) for each of its tiles, `refill_ticks` (750) at
most, then has air (`refillTicks`). The countdown (`deckAir.refill`) is not saved: a load starts
it again. On stale air it runs at half speed (`deckAir.slow`, from
`refillSlow`: "Life support").

**Kept out** (decision 25): a body that breathes
(`components.Breathes`: a person or a kept animal, alive) and is not
`ResistsVacuum` never steps from a tile with air onto one without: the
route (`world.PathCostFunctionForBreather`, refused after the search by
`entersAirless`) and the step (`canMoveTo`, `airStepOK`). One already
without air may walk on, to get out. **Work there is suited work:**
`TaskInVacuum` is true for a task on a tile without air, so the suit
rule applies as to a breach (a Labourer suits up at the rack to repair
the drive in an engine room without air). A post in such a room is out
of reach.

**Walking out**: `FleeAir`, at the top of a worker's turn after the
wounds: caught without air and unprotected (and not down, not under the
player's direct control), they drop their task (a sleep ends), and step
toward `nearestAir` (by steps a walker takes; round furniture, through
doors that open, never a sealed door). A prisoner walks out the same way
and is held where they stand (`TickPrisoner`).

**The harm** (decision 24): `AirSystem`, on a body's turn without air and
unprotected, takes 1 health every `harm_turns` (4) of its turns: from 20
health about 800 ticks. On getting out, the health lost names a
**vacuum** wound by the wounds system's thresholds (`wounds.SeverityFor`:
a fifth of max health minor, 35% serious, half grave), cause "no air".
Dying of it sets `WoundsComponent.DiedOf` "lack of air" (the grave, the
news, the ship's report). The exposure under way is not saved.

**Pods** (decision 26): a pod standing without air will not open or take
a sleeper (`noAirPod`, "no air in this room"); its sleeper is safe.

**What the player sees**: a blue tint over tiles without air
(`drawAir`), the hover's Room line "Engine room (no air)" or
"(refilling)" (`roomLine`), and the alert "NO AIR: ENGINE ROOM" (or "NO
AIR: 2 ROOMS"; `airAlert`, under the breach line), a click going to the
room.

**The colony ship's suit rack** stands in the crew's own pod room
(decision 30), not the engine room the opening breaches, so suiting up
never means walking in without air (`hulls_test.go` checks the rack is in
the start room or the crew's pod room).

**Debug and vmtest**: state `air` (absent with air everywhere): `rooms`,
`count`, `tiles`, `refilling`, `caught`. Script `air`.

## Shipyards (getting a ship, stages 4 and 5)

`internal/game/shipyard.go`, `deck_move.go`, `internal/world/shipyard.go`;
docs/brainstorm/getting_a_ship_plan.md, "As built (stage 4)".

- **A yard** is a rectangle on one deck of a site's level
  (`world.Yard`, kept in `Level.Yards`, saved with the level). The build
  menu's Shipyard category (a site's only: `site` in the doctrine's
  `build_menu`) offers three sizes (`data/build.json`'s `shipyard_*`, each
  with its `yard` size); a click lays the yard out with its top-left there
  if every tile is clear ground (`yardClearWhy`) and orders its plates
  (`shipyard_floor`, a floor build) tile by tile. A plate laid takes its
  variant from its place in the yard (`Yard.FloorVariant`: the hazard band
  on the outer rows, the keel mark on the middle row), not from the random
  source. The category also lists the ship pieces built on a yard whose
  own category is the ship's (`types`: the helm), which build.json marks
  `yard_piece`.
- **The hull** is anything on the yard but a bare plate (`hullPieceAt`): a
  middle (a wall, a window), a floor laid over the plate, a door. Its
  floors closed in (`insideTile`) are open where one touches a tile that is
  not the hull or the yard's edge (4-connected, as people walk). The
  criteria (`checkYard`, `yardReport.problems`): the yard finished, a hull,
  closed, a helm on it, at least `least_size` floors inside
  (`data/hulls.json`'s `shipyard`).
- **The console** (`shipyard_console`) serves the yard within
  `console_reach` of it; a click opens the entity inspector with its
  readout and Launch (`launchFromConsole`). **A welding arm** multiplies
  build work on a yard tile within `arm_reach` of it by `arm_speed`
  (`workerai.BuildSpeed`, read only on a level with a yard).
- **The launch** (`launchYard`): a new entry of the player's at the site,
  make `yard_built` (a hull of no map, as a claimed ship's: `claimedShip`,
  named "Yard-built hull"), a name from the lore; `moveYard` moves the
  hull's tiles and what stands on them into a ship level of the standard
  size, its box centred as `Hull.Build` centres a hull, its middle marked
  (`ship_middle`); a floor under a wall or door that is not a laid floor
  becomes hull floor; a body not the colony's stays on the site. The
  colony's people moved are the ship's crew, what they built and its
  containers the ship's (`takeOver`). The yard's tiles are left bare plates;
  the colony's orders on the hull are dropped. The ship is in orbit of the
  site; with no ship of the player's left it is the ship in view.
- **The move** (`deckMove`) is shared with a claim: `enlargedDeck` moves a
  boarded or derelict deck whole into a standard level (tiles, entities,
  rooms, regions, stamps, modules, flags, its settlements' orders), and the
  claim makes the ship's state on it (`shipStateFor`); claimed under the
  player, the game goes on aboard the new state.
- **Hulls of several decks** (stage 5, decision 23): a yard marks a
  column, its deck and the decks over it, `world.YardDecks` (4, the
  standard depth) in all, or as many as the level has (`Yard.Top`,
  `InColumn`, `Level.YardColumnAt`). On the decks over the yard only what
  was built counts as the hull (`yardPieceAt`: a built wall, window or
  stairs, a laid floor, a door), not the site's air or rock. Stairs are
  inside (with or without a floor under them); stairs up from the top
  deck, down from the yard's, or into no hull open it. `checkYard` runs on
  every deck: `Decks` (the decks with hull), `Unjoined` (a deck above the
  yard's with no stairs inside the hull to the deck below), the helm on any
  deck, the least size over all of them; with the hull on more than the
  yard's own deck the readout names each problem's deck. `moveYard` moves
  the column by one offset, the yard's deck to `ship.HullDeck` and each
  deck above to the next, and leaves the site's air or vacuum inside the
  hull behind (the hull is sealed); `clearYard` gives the decks over the
  yard back their air (a world) or vacuum (a station). Ship pieces may be
  built anywhere in the column (`onYard`); a welding arm on the yard's deck
  reaches up the column. The yard's outline is drawn on the decks over it
  (`shipyard_outline.go`). Yards' columns may not overlap.
- **A station's gantry** (stage 5, decision 24, `shipyard_gantry.go`): on a
  station's level (`stationLevel`: it has modules) a yard may instead lie
  wholly over open space (`openSpace`) with its edge against the station
  (`stationTile`), any size (`gantrySpot`, through `yardSpotAt`, which
  `yardClearWhy` reads). Its builders need a way out: a station floor one
  can stand on beside it (the docking arm's mouth), or else a hatch cut
  through the wall it meets, where a deck lies behind (the one nearest the
  middle of the shared edge): `gantry_hatch`, an airlock build marked
  `hatch` that clears the wall first (`workerai.cutHatch`). The record says
  `Gantry`. Its plates are floors over vacuum (the tile's middle stays
  `space`), so work on them and on the hull built there is suited work (the
  suit rule); at the launch the hull is sealed and the bare plates are open
  to space again. The ship launched is at the station's place (beside it).
- **The Shipbuilding techs** (stage 5, decision 26): `shipbuilding` (after
  Basic Metallurgy: the small yard, the console, the hull window),
  `yard_machinery` (the welding arm, the medium yard), `heavy_yards` (the
  large yard), and `ftl_drive_construction` now after `shipbuilding`; every
  one `manual_only`. Hull walls, floors, doors, stairs and the helm are not
  locked (ships and the directors build them).
- **The FTL drive** (decision 21): FTL Drive Construction (research,
  `manual_only`: no director takes it) unlocks `ftl_drive_build`, which
  places the run's `ftl_drive` (an entity build places its entry's `type`).
  A ship with `needs_drive` (launched from a yard, a derelict claimed:
  decision 22, or a wreck) and no running drive aboard is refused FTL (`ftlRefuses`,
  beside the opening's `openingRefuses`); regular speed is not. A claimed
  rival's hull, and a ship taken and left then claimed, fly under their
  own drive.
