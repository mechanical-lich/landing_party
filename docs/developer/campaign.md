# Campaign & Overworld

Landing Party wraps the single-level colony sim in a campaign: a space
overworld of locations, an abstract ship hub, fuel-gated travel, and
beam-down/up of colonists. Only one location's level is live at a time; the
rest are paused (serialized to disk or parked in memory).

## Packages

| Concern | Location |
|---------|----------|
| Campaign / overworld model | `internal/campaign/` |
| Shared stockpile accessor | `internal/storage/` |
| Level swap / lifecycle | `internal/game/world_manager.go` |
| Star Map UI | `internal/game/overworld_state.go` |
| Generation templates | `data/location_templates.json`, `data/quest_templates.json` |
| Generation tuning | `data/generation.json` |

### `internal/campaign`

- `Campaign` — `Name`, `Seed`, `Locations map[string]*Location`,
  `Ships []*Ship` (the one list of ships, below), `Day`, persisted
  `QuestDefs`, `GenSeq`, `TravelSeq`, `Lost` (there is no win: runs are
  endless). Built by `GenerateCampaign` (procedural; there is no static
  constructor). `FuelCost(s, toID)` is the rounded star-map distance from
  ship `s`'s place (0 if it is there).
- `Ship` (`ship.go`, `ship_fleet.go`; multiple_ships_plan.md stage 1 and
  "every ship in the one list") — one entry in the campaign's list of
  ships, which holds every ship: the player's, each faction's, and ships
  with no owner. `ID`, `Owner` (`OwnerPlayer`, a faction's key, or
  `OwnerNone`), `Make` (the hull id; a faction's ship its class), `Name`,
  `LocationID` (where a ship flown by ticks is; "" while under way),
  `Transit` (its journey), `Fleet` (a faction's ship: its presence and
  day-based flight, never with a `Transit`), and for a ship with a level of
  its own (`Deck`) its `RosterCap` (the awake limit's floor; the beds aboard
  raise it), its `DriveWear` and `ShieldMend` (ship stations stage 2a), `Opening` (its damage
  from the crossing) and `PatchKits`. A faction's ship keeps its fleet ID
  (`fl<n>`); its place comes from its flight. Ask by owner: `ShipsOf`,
  `ShipAt(owner, locID)`, `InTransitOf`; `ShipsAt` is every owner's;
  `ShipPlace(s)`, `ShipXY(s)`, `ShipLocation(s)`, `ShipAdrift(s)`. A load
  checks the list's rules (`checkShips`: IDs unique, no fleet on the
  player's ship, no ship among the eggs). A ship of the player's also
  carries its route (`Route`, `RouteFrom`) and its log (`Reports`)
  (`ship_orders.go`, multiple ships stage 6). `CampaignVersion` was then 10.
  Research, the Encyclopedia, Legends, quests, relationships, the setup and
  the clock stay on the `Campaign`.
- `Location` — a **descriptor**, never holds a `*world.Level`. Holds the
  generation recipe (`MapID`, `ScenarioID`, `Seed`), star-map `X`/`Y`,
  discovery/visited flags, `QuestTag`, `Colonists` (frozen-wipe tally), the
  per-location `SaveFile` (set once frozen), and cached view state
  (`CameraX/Y/Z`, `BuildMode`).
- What a ship carries (the hold and its fuel, the shield, pods and
  sleepers, the vat, the people awake) are entities on its level, which the
  game holds by ship (`game.playerShip`; see [the_ship.md](the_ship.md)).
- `BeamUp` / `OpenToSky` — roster transfer + the "no beaming through ground"
  rule (clear column above, no ceiling).

### `internal/storage`

Centralizes settlement-stockpile queries so resource counting/checking/
deduction works against any source of `StorageComponent` entities instead of
assuming one `*world.Level`:

- `Provider` interface (`Sources() [][]*ecs.Entity`), with `LevelProvider`,
  `ShipProvider`, and `MultiProvider`.
- `CountResource` / `CountAll` / `Check` / `Deduct`, all taking an `owners
  []string` set so colony-owned and `"ship"`-owned containers both match.

Worker AI resolves its provider through the `ai.StorageProviderFor` hook.
`installCampaignStorageHook` (in `world_manager.go`) points it at
`MultiProvider{LevelProvider, ShipProvider}` so a landing party crafts from
**both** on-planet storage and the ship hold.

## WorldManager lifecycle

`WorldManager` holds the `Campaign` and the loaded location's `*MainState`
(`current`). A location is in one of three states:

- **frozen** — serialized to `loc_<id>.json.gz`, not in memory.
- **parked** — in memory as `wm.current`, but its event listeners are detached
  (`MainState.teardown`) so it doesn't react to input while the Star Map is up.
- **live** — entered; listeners attached (`MainState.reattach`).

Key methods:

- `buildParked(locID)` — loads (`SaveFile` set) or generates the location's
  `MainState` with `SettlementConfig.CampaignMode = true` (suppresses the
  legacy 5-colonist auto-spawn), then `teardown()`s it (parked, not entered).
- `Travel(locID)` — the ship in view travels: if it orbits a different
  location, `Freeze` that first (unless staffed or viewed); set the ship's
  `LocationID`; `buildParked` the destination and put the ship in orbit of
  it (`playerShip.orbitID`). Stays on the Star Map. `TravelPaying` charges
  the ship's own fuel around it.
- `EnterCurrent()` — clears the parked state's stale `done`/`next` (set when it
  opened the Star Map, otherwise it bounces straight back), `reattach()`es it,
  and returns it for the state machine. This is **Resume / Land**.
- `Freeze(s)` — records view state and writes the location's `saveFile` gzip.
  Ship and site storage are decoupled: site materials stay at the site,
  transferred only via the Star Map's Storage Inspector.
- `BeamDown(rosterIdx)` / `BeamUp(e)` — move one colonist between roster and
  the loaded level. Beam-down uses a cached `landingZone()` (colony settlement
  centre, else a one-time plaza search) and `freeLandingTile()` (spiral search
  for a standable, unoccupied tile) so the party clusters without stacking;
  `landSet` resets on `Travel`.
- `SeedNewCampaign(c, colonists, fuel)` — stocks a new expedition's hold and
  roster via `factory.Create`.

`MainState.openStarMap` parks the live state (`teardown`, `wm.current = s`) and
pushes `OverworldState` — it does **not** serialize, so beaming is lossless and
instant; disk writes happen only on Travel-away or Save.

### Listener hygiene

`newMainStateBase` registers process-wide singleton listeners exactly once
(`sharedListenersOnce`) and per-instance listeners via `registerListeners`.
`teardown` (UnregisterListenerFromAll) detaches; `reattach` re-registers. This
is what makes parking/resuming the same `MainState` safe across many swaps.

## Save format

```
saves/campaign/<sanitized-name>/
    campaign.json.gz      # Campaign incl. its ships (records), locations
    ship_<ship id>.json.gz  # each ship's level with a deck: hold, crew, pods
    loc_<id>.json.gz      # one per visited location: saveFile{Meta, world.SaveData}
```

`SaveCampaign(s)` freezes the live/parked level (if any), `Ship.Sync()`s, and
writes the root. `LoadCampaign(name)` reads only the root; the current location
is loaded lazily on Resume. `ListCampaigns()` enumerates `saves/campaign/*`.

### Entity round-tripping

Roster/hold `SaveEntity`s built in memory by `world.EntityToSaveEntity` hold
live component structs, which plain `RebuildEntity` cannot decode. Use
`world.RebuildLiveEntity` (JSON marshal → unmarshal → rebuild) for anything
reconstructed from the ship — beaming and `LiveHold` both do.

## Quests / objectives

The generic condition engine (`TriggerType`, `Rule`, `Evaluator`,
`EvalContext`) lives in `internal/objective` (no win/lose framing). Quests are
the only consumer.

- `internal/campaign/quest.go` — `Quest` (its `Objective` is one
  `objective.Rule`; `Reward` = fuel/resources/`spawn_systems`; optional
  `RequiresQuest`, `Location`, `AutoAccept`, `TitlePrefix`), `QuestProgress`
  (serialized status: hidden/available/active/completed). `BindQuests` rebuilds
  runtime indices each session from the persisted `QuestDefs` and reconciles
  saved progress (a persistent per-quest `objective.Evaluator` is kept so
  "kill all" objectives retain their seen-entity history).
  - **Deferred quest naming**: quests whose target is identified by a structure
    script (see [Structure Scripts](structure_scripts.md)) carry a `TitlePrefix`
    (e.g., `"Bounty"`). The title starts as `"Bounty — <location>"`. When the
    player lands and the structure script calls `mark_quest_target`, it invokes
    `Campaign.BindQuestTargetName(questID, npcName)` which rewrites the title to
    `"Bounty: <npc> — <location>"`. This is intentional — the full name is only
    known once the structure has been generated.
- Lifecycle: `AcceptQuest` (available→active, reveals a bound `Location`),
  `EvaluateQuests(ctx)` (active objectives → completed, unlocks
  `requires_quest` dependents, `auto_accept`).
- Evaluation runs from `MainState.evaluateQuests` on the periodic `tick%30`
  refresh, building the shared `buildEvalContext` and merging ship-hold
  resource counts so gather/deliver objectives see the campaign-wide stockpile.
- Rewards: `WorldManager.applyQuestReward` adds fuel/resources to the ship
  hold and charts new systems for `spawn_systems`.
- UI: `QuestLogState` (opened from the Star Map) lists offered/active/
  completed with an Accept action; active quests also surface in the in-game
  Goals tab.

## Procedural campaign generation

Campaigns are **fully procedural** — there is no static overworld/quest file
and no static fallback. The whole galaxy is made at the start
(`docs/brainstorm/pregenerated_galaxy_plan.md`); nothing creates a system
during play. Generation (`internal/campaign/galaxy.go`, `generate.go`) is
driven by data templates + a tuning file:

- **Templates:** `data/location_templates.json` (archetypes: kind, candidate
  `map_id` pools, tags, summary, `start_ok`, an optional `spawn_event`) and
  `data/quest_templates.json` (parameterised objectives with amount ranges,
  reward formulas, `requires_tag`, `spawn_systems` (star charts) and
  `spawn_archetype` for "contract" quests that point at a system of that
  archetype). Templates with `trigger: "target_killed"` support either a
  legacy entity list (`target_blueprints` / `target_names`) or a **structure
  script** (`fixture_structure`, `fixture_struct_w`, `fixture_struct_h`) —
  not both. When a structure script is specified the script is the sole
  authority on what spawns and who the target is; see
  [Structure Scripts](structure_scripts.md).
- **Tuning:** `data/generation.json` → `campaign.GenConfig` (`genConfig()`,
  re-read when the file changes; defaults if the file/fields are absent).
  Holds `start_fuel`/`start_colonists`/`roster_cap`, `start_radius` (a
  landfall point's distance outside the rim), `safe_start_radius`,
  `travel_quest_one_in`/`_max`, `contract_one_in`, `min_separation` (for
  locations placed beside the galaxy), the scanner tiers and costs, and the
  `galaxy` block: `sizes` (id, draft name, systems, radius, the systems' own
  `min_separation`, `gates`: how many gates), `default_size`, `shapes` (id,
  draft name, weight), `landfall_spare`, `landfall_min_distance`,
  `rim_bins`, `gate_hop_min/max`, and `gates` (the gate network:
  `jump_fuel`, `jump_days`, `names_draft`, `guardian_sets`, `keeper`,
  `keeper_name_draft`, `fragments_draft`, `controls_archetypes`; see "The
  gates" below).
  `campaign.GenerationConfig()` exposes it.
- **`GenerateGalaxy(seed, size)`** makes everything true of the galaxy
  whoever arrives, from the galaxy stream alone, in order: (1) a shape rolled
  by weight, each a density function over the unit disc
  (`galaxy_shapes.go`: spiral, barred spiral, elliptical, lenticular, ring,
  irregular, each rolling its own arms, bar, axis or clumps), sampled into
  `systems` min-separated points; (2) the **rim** (the outermost system in
  each of `rim_bins` angular slices round the centre of mass, among systems
  with three others within 30) and up to `factions_max + 1 +
  landfall_spare` **landfalls**, `landfall_min_distance` apart, each a point
  `start_radius` outward from its rim system and owning the system nearest
  it; (3) the **controls world**, rolled among the systems farthest from
  every landfall, and the first **gate** (`GateKind`, ID `gate`) a short
  hop beside it; (4) archetypes (a start archetype for every system within a
  landfall's safe radius), names (`uniqueName`), seeds and maps; (5) every
  site's history in one loop (`bindHistory`: safe within any landfall's safe
  radius, else the archetype's `spawn_event`, else free); (6) each system's
  1–2 posted quests and its datapad quests; (7) the other gates
  (`placeExtraGates`) and every gate's name, guardian set and fragment
  (`assignGateDetails`), each from a stream of its own, so nothing before
  them changes. `Campaign.Galaxy` records the size, shape, radius, centre,
  landfalls and the gates (`Galaxy.Gates`).
- **`GenerateCampaignOpts(name, seed, opts)`** makes the galaxy
  (`opts.Size`), then the expedition from streams of its own: a landfall
  rolled for it (`Campaign.Landfall`, its system `Campaign.StartID`), the
  **Wreck Site** (`Kind == AdriftKind`, ID `adrift`) on that landfall's point
  where the player's one ship (`Ships`, `Owner` `OwnerPlayer`, `Deck`) is
  put, one opening contract, and the rivals.
  The same seed and size give the same galaxy whatever the options
  (`TestGalaxyIndependentOfExpedition`).
- **Level-less location kinds.** `GateKind` and `AdriftKind` have no map or
  scenario and never get a level; `Location.HasSite()` is false for both and
  `ShipAdrift(s)` true for a ship at either. `WorldManager.Travel` to either just clears
  the current level (the Star Map refuses the jump back to the Wreck Site).
  While the current location has no site, `Current()` is nil:
  `EnterStartingOrbit` parks nothing (and still restores away planets),
  `EnterCurrent` returns an error naming the adrift state, Beam Down / To
  Site / Beam Resources refuse with `WorldManager.NoSiteReason()`, the
  dashboard shows "ADRIFT", the ship keeps ticking and the total-wipe check
  counts the crew aboard. From a lit gate the ship can jump to another (see
  "The gates").
- **Persistence:** generated quests live in `Campaign.QuestDefs` (serialized);
  locations in `Campaign.Locations`. `GenSeq`/`TravelSeq` number systems and
  quests and count jumps. Loading a save **replays** the persisted data and
  `BindQuests()` rebuilds runtime indices/evaluators — content is never
  re-derived. `CampaignVersion` (`campaign.go`, 18 since a ship finished and her wreck, 17 since aiming
  in a fight, ship combat; 16 since what a
  fight damages aboard, 15 since the ship fight,
  14 since the guns' order and a ship's hits, ship combat stage 1; 10 since a ship's route and
  log and the encounters waiting their turn, multiple ships stage 6; 3 since the saved view of
  multiple ships stage 2: `view_ship`, `view_world`; 2 since the list of
  ships) is the save's schema version,
  bumped when a save's shape changes; `campaign.CheckLoadedCampaign` (called by
  `game.LoadCampaign`) refuses any other version, older or newer: there is no
  migration.
- **Star charts:** a quest reward with `spawn_systems > 0` calls
  `Campaign.RevealCharts(x, y, n)`: the n systems nearest the ship in view
  (`ShipXY`) the player does not know
  become known. Nothing is created.
- **Travel roll:** every actual jump to a system calls
  `Campaign.MaybeTravelQuests` — a **1-in-6** chance to post **1d4** quests on
  existing unvisited systems, nearer the ship more likely (`questTarget`), a
  third of them contracts (`makeContract`: a system of the template's
  archetype outside every safe start, one whose chapter is the template's
  `spawn_event` first). `TravelSeq` (persisted, incremented every jump)
  feeds the RNG so the roll varies per jump even on a miss while staying
  deterministic.
- **Knowledge.** Unseen, then `Location.Seen` (a point on the map, saved,
  never lost; `Campaign.IsSeen` also counts identified locations, and the
  Wreck Site, Training Ground and boarding decks, which are not
  `GalaxyPoint`s, are always seen), then `Location.Identified` (type, tags,
  tier, summary, holders once revealed, a gate as a gate), then
  `Visited` (landed). Seeing: `SeeAround` (within `SightRange()`:
  `sight_range`, or the galaxy size's own `sight_range`, plus `sight_bonus`
  by scanner level) at the start from the
  landfall point and on every arrival in `WorldManager.Travel`; identifying
  sees; `offerQuest` sees a news quest's system; `ChartRaceReach` sees within
  sight of each world a spreading race holds. `MapLocations` returns only
  seen locations, so the Star Map's list, clicks, selection and jumps cover
  nothing unseen. A new expedition identifies only its landfall system (an observer
  run everything). Identifying: `Campaign.Scan`, arriving
  (`WorldManager.Travel`, so a blind jump learns on arrival), accepting a
  quest (`revealQuestLocation`), star charts (`RevealCharts`), a spreading
  race's reach (`ChartRaceReach`). Rivals track no knowledge: they act on
  the whole galaxy by their own range rules. `Campaign.KnownName` and
  `UnidentifiedName` are what the Star Map shows. A system's own quests
  are offered (`AvailableQuests`) only once it is identified; news
  (`Quest.Offered`: contracts and a travel roll's quests) is offered at once.
- **Ship scanner:** a **player-triggered**, fuel-costed sweep (the **Scan**
  button on the star map). `Campaign.Scan(level)` identifies every system
  and the gate within the tier's range (`ScanRange`, `IdentifyWithin`), no
  chance roll, and reveals what holds the worlds there; the caller
  (star-map panel) spends the fuel. Two research chains drive it: **power**
  — `ship_scanner_1/2/3` set `ScannerLevel()` (0 = no scanner), indexing
  `scanner_tiers` (range 40/70/110); **cost** — `scan_efficiency_1/2`
  advance `ScanFuelCost()` down `scan_fuel_costs` (40/25/15).
- **The Star Map** (`starmap_panel.go`) lists and draws every seen location:
  unidentified ones as dim points (`unidentifiedRadius`) with no label, listed
  as "Unidentified system — fuel N", Travel reading **Jump Blind**. Under
  them it draws the galaxy haze (`drawBackdrop`, specks from
  `campaign.GalaxyBackdrop(seed, shape, radius)`, which replays the shape's
  density function from the galaxy seed and never reads system positions).
  It frames what is seen plus the sight range round the ship (at least
  `minFrameRadius`), draws the sight range as a faint ring and the scan reach
  while Scan is hovered or its report is open, a gate as a dark ring once
  identified (filled when lit), the gate network as gold lines between lit
  gates (`drawGateNetwork`), and names the shape, the system count, the found count and the
  identified count in the canvas header. A fleet is drawn only when one end
  of its flight is seen (`fleetOnMap`), with no line to an unseen
  destination (its tag reads DEEP SPACE); the Factions tab names an unseen
  world "an unseen world" and does not link it.
- **The resource hint** (`starmap_yield.go`): an identified world's info
  column draws three labelled bars, Wood, Fibre and Ore (Fibre in place
  of Biomass since materials stage 2: no wild plant drops biomass; resin
  has no bar, as lichen blooms grow only where the hive spreads lichen;
  the third was labelled Metal until materials stage 3 made metal a smelted
  material: it counts ore veins, `worldYield.Metal`)
  (`drawYieldGraph`, between the tags and the summary, 26 px). The values
  come from the location's map type alone (`Location.MapID`), never from
  generating the level: `rawYield` sums, over the map's own features and
  each listed biome's (`biome_map.biomes`/`single`, unless
  `skip_biome_features`), every `scatter_entity`'s mean count
  (`count..count_max` averaged) times the `wood` and `fibre` its
  blueprint's `Drops` hold, and every `ore_vein` whose tile's `material` is
  `metal` as mean count times mean radius squared. Each resource is then
  scaled by its largest value across all map types (`yieldFor`, built once
  after `mapdef.Load`), so a full bar is the richest kind of world. The seed
  only rolls counts and size, so two worlds of one type read alike; history
  overlays, fruit and salvage are not counted. Nothing shows before a
  world is identified (no vaguer pre-scan reading). Words for the state and
  the guide (`yieldWord`, DRAFT): 0 none, under 0.34 scarce, under 0.67
  some, else rich. Data changes (a new tree in a biome, a new map type)
  move the bars with no code change; `TestWorldYieldEstimate` pins the
  treeless worlds at no wood.
- **Spreading races** have a milestone, not a win: `race.milestone` (sites,
  title, text) in a doctrine's race block; `Campaign.SpreadMilestone` fires
  once (`MilestoneReached`), recording a `race_milestone` Legends event, and
  the game posts its alert.
- **The gates** (`gate.go`, `internal/game/gate.go`;
  [gate_network_plan.md](../brainstorm/gate_network_plan.md)). A galaxy has
  `sizes[].gates` of them (3 / 5 / 7), `Galaxy.Gates []Gate`: each a
  location (ID `gate`, then `gate_2`...), its controls world
  (`ControlsID`), its guardian set and fragment, and `On` / `OnBy` (a
  faction key or `player`) / `OnDay`. Lookups: `Gates`, `GateAt(locID)`,
  `GateByControls(locID)`, `GateLocationOf`, `ControlsOf`, `LitGates`,
  `AnyGateOn`, `GateLit`.
  - *Placement.* The first gate's controls world is picked as before
    (`pickControls`: among systems linked to most landfalls by hops of at
    most 40, as far from them as the galaxy allows; forced to a start
    archetype; bound safe by `safeStart`). The others (`placeExtraGates`)
    come after every history and quest: each controls world is a system
    already rolled one of `controls_archetypes` (temperate, alien,
    scorched, frozen: not a moon, whose ambient radiation kills most
    guards) and already quiet (then hazard, then anything), outside every
    safe start, in the landfalls' cluster, farthest from the controls
    worlds already chosen (rolled within 85% of the farthest). Each gate
    sits `gate_hop_min..max` from its world, outside every safe start.
    `TestExtraGatesChangeNoHistory` pins that a galaxy with one gate and
    with its full count share every system's archetype, name, history,
    tier and quests.
  - *The vault.* Each controls world holds a `gate_controls` structure
    fixture: the `gate_vault` script, a guarded BSP dungeon two or three
    levels down with the dormant controls (`gate_controls_dormant`,
    `Repairable` into `gate_controls`, setting the level flag `gate:on` and
    `gate:on:by`) in its far room, placed on ground the landing walks to
    (`vaultSite`). `gateVaultParams` feeds the script the gate's guardian
    set (`heavy`, `guard` and their draft names), the builders' `keeper`
    (in every vault, by the controls), `guard_ignores` (so the set and the
    keeper never fight) and the gate's fragment (`clue`, read by
    `spawn_lore_datapad`).
  - *Lighting.* Repairing the controls is the ordinary repair order; the
    world manager's `checkGate` (every frame, for each dark gate whose
    world is loaded) turns the flag into `SwitchGateOn(g, by)`: lit for
    good, the gate and its controls world identified, **every other gate
    seen** (the reveal), every lit gate's summary refreshed, a
    `gate_switched_on` Legends line naming the gate (`{gate}`), an alert
    (`News`, `postNews`) when anyone but the player did it. Rivals never
    order the repair. Identifying a gate identifies its controls world.
  - *The jump.* `GateJump(toID)`: the ship is at a lit gate and `toID` is
    another. `FuelCost` is then `jump_fuel` (10) and `TravelDays`
    `jump_days` (0); otherwise `TravelDays` is `JumpDays(FuelCost)`.
    `WorldManager.Travel` uses `TravelDays` and skips the interception roll
    on a jump. The Star Map's Travel button reads **Gate Jump**, the info
    line says "gate jump: fuel N / M, no days", and trade routes between two
    lit gates are left to the network's line. Nothing routes through the
    gates by itself. The Star Map rebuilds its list when the lit count
    changes while it is open (`listLit`).
  - *Other ships* route through lit gates (`shipRoute`, see
    [factions.md](factions.md), "Ships and the gates").
  Leaving the galaxy (the Leave action, `gate.leave_fuel`, `LeaveGalaxy`,
  the "Through the Gate" end screen and its `gate_left` Legends line) was
  removed in the reframe (step 1); the `legacy` branch keeps it.
- **Endings.** No win: the run ends only as a loss, when the player's
  people are gone (a ship run's total wipe below; a spreading race with
  nothing held and nothing in flight). `CampaignEndState` is a loss screen.
- **Lose:** `WorldManager.runOver`, asked by a level each quest tick
  (`MainState.checkTotalWipe`) and by the dashboard as it steps, ends the run
  if no colonists remain anywhere (`TotalColonists`: none live on a loaded
  level or aboard any ship, none recorded on a frozen system in
  `Location.Colonists`) and no ship of the player's has a sleeper who can be
  woken. Both end states route to `CampaignEndState`.

## Journeys (FTL travel, stage 2)

[ftl_travel_plan.md](../brainstorm/ftl_travel_plan.md) stage 2. Code:
`internal/campaign/transit.go`, `internal/game/journey.go`,
`internal/game/starmap_travel.go`.

**Modes.** `Campaign.Plan(toID, mode)` is a journey's fuel and length:
`ModeFTL` the distance in fuel and `JumpDays` days with a range of plus or
minus `ftl_spread`; `ModeRegular` `regular_fuel_mult` of the fuel (rounded
up) and `regular_days_mult` times the days; a gate jump is always
`ModeGate` (flat fuel, no days). `JourneyTicks` rolls an FTL hop's real
length once from the campaign seed, `TravelSeq` and the hop's two ends
(its own source; the galaxy's is not touched): the spread, and one in
`ftl_long_one_in` longer by `ftl_long_min..max`. Tuning: `generation.json`
`travel` (`TravelConfig`).

**In transit.** `Ship.Transit` (saved, each ship's own): `From`,
`To`, `Mode`, `Ticks`, `Done`, `Fuel`, `Seq`, `Met` (the interception found
on leaving, answered on arrival), `Events` (the journey's moments not yet
spent: `At`, `Kind`, `Who`, `Arg`, `Done`). A ship under way is at
neither end: its `LocationID` is "" until it arrives (`Transit.From` is
where it left), and `Campaign.ShipXY` is its point along the way, which
its scanner, a scan and a quest's star charts go from. `WorldManager.Travel` is split into `leave` (the
interception roll, the orbit frozen unless staffed or viewed, the route
recorded) and `arrive` (orbit, identify, see, fixtures, the orbit alert,
the interception, the travel roll). `Travel` is still the instant jump
(`AdvanceDays` and `StepFactions` between the two halves): the debug
console's `travel`, boarding a ship met in space, a resumed orbit and the
tests use it. `BeginJourney(toID, mode)` is the played journey: a gate jump
or a jump of no days goes through `TravelPaying` as before; otherwise it
pays the fuel, `leave`s and sets the transit. `stepTransit` (from
`TickBackground`, after `TickStarDate`) moves it a tick, plays moments as
they fall due (`journeyMoment`) and on the last tick `finishJourney`s
(`arrive`, a message, `TakeArrived` for the Star Map). The galaxy steps
through the days by the ordinary daily rule, so the off-screen history is
the same as an instant jump's of those days.

While in transit nothing reaches the ship: `Current()` is nil,
`NoSiteReason` says so, `EnterCurrent` refuses, `EnterStartingOrbit`
parks nothing (away planets still come back), Beam, To Site and Scan are
refused. Remote command (View, the Colonies tab) works as before. The
incident popup's Travel serves only an incident aboard; for a colony it
says to View it instead (the ship cannot be there now).

**The drive down** (the damaged opening, [the_ship.md](the_ship.md)):
while the ship's `Ship.DriveDown`, `BeginJourney` refuses `ModeFTL`
(`openingRefuses`) and the Star Map's Scan is refused; regular speed and
gate jumps go.

**Stage 2's only consequence.** An FTL hop schedules `awake_mood` at its
middle: every person awake aboard then takes `ftl_awake` ("Awake through
the hop", -8 for 3 days, `data/lives.json`). Regular speed has none.

**Fast forward.** `nobodyToPlay` (nobody awake aboard, no staffed loaded
planet) makes `AutoForward`; `SetFastForward` is the player's choice;
`FastForwarding` is either. `fastForwardFrame(live, ran)` (after the frame's
own ticks, `ran` of them at the speed keys' factor, from
`MainState.stepFrame` and `WorldManager.stepDashboardFrame`) runs more ticks
of the live level (`stepWorld`, `advanceClock`, now idempotent per tick)
and `TickBackground`: up to `ff_ticks_per_frame` (960, 24 times the 40 of the
750-tick day) for the player's choice, `auto_ticks_per_frame` (72,000,
24 times 3,000) by itself, within `frame_budget_ms`
(14) of wall clock, stopping at arrival, a stopped clock, Rogue mode or a
popup (an incident ends the player's fast forward). Staffed away planets
get a tick for every one (the background budget of 2 a call covers two
planets at full speed, as before). Measured on the vmtest guest with the
750-tick day: an FTL hop of 3 days with three awake, fast forwarded aboard,
about 60 frames; a regular-speed journey of 24 days from the Star Map,
under 500. With the 18,000-tick day (day length plan) both run into the
frame budget long before their cap: with three awake aboard about 300
ticks a frame (a day in about 60 frames, a second, where it was about 19),
with nobody awake about 3,500 (a day in about 5 frames, where a frame ran
four days).

**The Star Map.** Travel Here opens the travel modal
(`starMapPanel.openTravelModal`): FTL and regular speed, each a line with
its fuel and days ("2 to 4 days, sometimes longer") and a button; the awake
list (`awakeAboard`: everyone on the ship's level with a life or a worker,
robots included); with anyone awake the FTL button reads "FTL (3 awake)"
and the first click arms it ("Jump: 3 awake"), the second jumps. While in
transit the Travel button is Fast forward / Normal speed (disabled, "Fast
forwarding", while it runs by itself), the info column and the header show
the journey (`transitLine`), the canvas draws the ship along a dashed line
between its ends (`drawTransit`), the list tags `[bound here]` and
`[left]`. Aboard or on a site the HUD's view line shows the journey and a
Fast forward button sits left of Dashboard (`ffBtn`).

**vmtest.** The guest starts with `instantJourneys` (the old instant
Travel) so older scripts keep their timing; `debug journeys played` turns
journeys on (`ftl_journey`). `debug arrive` ends a journey.

## The transit shield (FTL travel, stage 4)

Code: `internal/game/shield.go`; tuning `generation.json`
`travel.shield` (`campaign.ShieldConfig`).

- **The structure.** `transit_shield` (`data/blueprints/structures/
  workbenches.json`): a static, solid crafting station (`StationID`
  `transit_shield`) with `Health` 100; its condition is its health as a
  percentage (`ShieldCondition`), so it is damaged like any structure. A
  human run's hull places one in the crew's pod room (`ship.ShieldSpot`,
  `seedShield` from `seedShipLives`). It is buildable aboard (ship only, 20
  metal ore and 10 crystal); with several, the best counts
  (`shipShield`); with none the condition is 0.
- **Bands.** Above `sound_above` (60) sound, below `failing_below` (25)
  failing, worn between (`shieldBand`). The look follows the band
  (`setShieldSprite`: (160,192), (192,192), (224,192) on
  `colony_structures`).
- **Wear.** An FTL hop wears it by `wear_per_fuel` (0.5) of its fuel as it
  leaves (`wearShield`, before the hop's rolls), never below
  `travel.stations.shield_floor` (25; a shield already below it wears no
  more: ship stations stage 2a); regular speed and gates do not. A band
  change is a message.
- **Exposure.** `shieldExposure` multiplies stage 3's chance: 1 sound,
  rising linearly to `worn_exposure_max` (2) across worn, `failing_exposure`
  (3) failing or with no shield.
- **Pods.** `schedulePodOpenings` (as the hop leaves, from the journey's
  source): failing, each occupied pod opens with `failing_pod_chance`
  (0.06) at a moment of the hop; sound with nobody awake, one pod opens one
  hop in `asleep_pod_one_in` (60: decision 8, the mildest outcome only);
  worn, none. `podOpens` wakes the sleeper past the cap on the awake
  (`wakeSleeperForced`), posts an alert and ends the player's fast forward;
  a journey running by itself stops doing so, since someone is now awake.
- **Repair.** The feed-station recipe `repair_shield` (2 metal, 2
  machine parts, 1 circuit since materials stage 4; the Engineer's since
  ship stations stage 2a: `transit_shield` is among the Engineer's
  `stations` in `data/lives.json`, no longer a Crafter workplace) at the
  shield; an Engineer at the engine room also mends it unasked
  (the_ship.md, "The bridge and the Engineer"); `workerai.OnStationFed` is now
  `onStationFed`, which restores `repair_amount` (25) on a shield and passes
  anything else to the hive's `onPodFed`.
- **Shown** beside fuel in the dashboard header ("Shield: 96 (sound)") and
  on the travel modal, under the FTL line ("Shield 100 to 96 (sound)").
- **vmtest.** Script `ftl_shield`; state `shield` (`condition`, `band`);
  `debug shield <0-100>`.

## The rare outcomes (FTL travel, stage 5)

Code: `internal/game/strange.go`, `internal/workerai/life.go`
(`changedPresence`, `Shunned`); tuning `generation.json` `travel`; text
(DRAFT) in `data/blueprints/entities/transit.json`, `data/lives.json`,
`data/history/events.json`. All come from an awake FTL hop's exposure
moments (stage 3), after the people's rolls.

- **Changed** (a person's outcome, weight 2 of 100): `Life.Changed`. They
  break without the low mood (`breakingPoint`), and every turn of chores
  sour a point on each person within the ties' near reach while each of
  those warms a point toward them (`changedPresence`): a feud or a
  following, the seed of a cult. Nothing shows it; a Legends line
  `changed_by_hop` says the crew thought them not themselves.
- **Robots** (decision 6): a robot awake aboard rolls the same chance on
  `robot_outcomes`: **corrupt** (80: `WorkMult` x0.5) or **turned** (20:
  `AllowedTasks` empty, it takes no work). Either swaps its texture to
  `robots_corrupt` (the same cell, darkened; registered in
  `data/assets.json`), which also marks it as done (`robotCorrupt`).
- **The ship's roll** (decision 3): at each moment, `ship_chance_per_awake`
  (0.002) for everyone awake aboard (robots included), times
  `shieldExposure`; a hit draws from `ship_outcomes`. An asleep crew never
  rolls it.
- **Haunt** (75): a found thing (`found_stone`, `found_growth`,
  `found_stain`, `found_door`, props row y = 64; component `FoundThing`,
  `Choppable`) on a reachable floor tile aboard outside the start room.
  Nobody works within `shun_reach` (3) of it (`workerai.Shunned` in
  `lifeTaskFilter`; the order on its own tile is taken), and each day
  everyone aboard takes `ship_wrong` (-6, `hauntDaily`) while one remains:
  it never fades (decision 4). Found and removed: a click orders it
  mined (the ordinary Mine order), and destroying it ends both.
- **Incursion** (25, only on a hop of `long_hop_days` (6) or more behind a
  shield that is not sound; otherwise a haunt): one to three hostiles
  (`transit_shade`, `transit_crawler`, `transit_tall_one`,
  `transit_flicker`; the `transit` sheet, 32x48, the yetis' wiring; faction
  `transit`, the humanoid AI) together on a tile aboard, mid-hop. An alert,
  and the player's fast forward ends.
- **vmtest.** Script `ftl_strange`; `debug outcome haunt|incursion|corrupt
  <name>|turned <name>`; focus specs `found` and `transit`.

## Crew replenishment

Humans are not printed (colonist lives, stage 0: the bio-printer and
`print_colonist` were removed). A human run's crew grows only by waking the
sleepers in the ship's stasis pods (`WorldManager.WakeSleeper`), a finite
number set in `data/lives.json`; see [lives.md](lives.md). While any pod
still holds a sleeper the total-wipe loss check above does not end the run:
someone can still be woken.

## Not yet implemented

- Richer lore / quest-chain authoring on top of the generator.
