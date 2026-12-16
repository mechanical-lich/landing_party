# Multiple ships plan

Status: plan, decisions settled (see Decisions); stage 1 built (see "As
built (stage 1)"). Written 2026-12-02 against dev at 45ea2d4. The figures in "What exists today" come
from searching the code, not from trying the change.

## Goal

A human player can own and command more than one ship. Each ship is a
place of its own, with its own crew, hold, fuel and journey.

`expedition_setup_plan.md` and `derelicts_corruption_plan.md` both left
"more than one ship" to a plan of its own. `remote_command_plan.md` kept
everything physical with the ship, "which is what will make extra ships
worth building later".

## What exists today

**One ship, assumed throughout:**

- **The save has one of everything:** one ship state (the awake limit),
  one place the ship is (`CurrentLocationID`), one journey in progress
  (`Transit`), one damaged opening and one vessel setup.
- **"Where the ship is" is also "where the player is".** That one field
  is read in about 69 places.
- **The game holds one ship level** (`shipLevel`), named about 109 times
  in 17 files: lives, pods, the shield, farming, the opening, journeys,
  the crew and colonies panels, the tutorial.
- **Fuel, the shield and the hold** are each one number or one stock.
- **Beaming** is between the ship and the world it is over.
- **Time in travel follows the one ship:** a journey is played day by
  day, and fast forward is automatic when nobody is on a planet and
  nobody is awake aboard.

**What already helps:**

- **A ship is a level** that steps in the background like a staffed
  world. Several levels already run at once.
- **Hulls are data** (`data/hulls.json`): five makes can be built today.
- **Remote command is built:** the player can view and give orders on any
  world they have people on, wherever the ship is.
- **Rival fleets** already have several ships with their own positions,
  journeys and landings, in the abstract.
- **Hive and autonz players hold many places at once.**

## Design

### 1. A fleet of ships

- The player has a **list of ships**. A new run starts with one, as
  today.
- **Each ship has its own:** hull and level, name, place on the Star Map,
  journey, fuel, shield, hold, pods and sleepers, people awake and awake
  limit, vat and fixtures, and its own damage.
- **The colony's knowledge is shared:** research, the Encyclopedia,
  Legends, quests and relationships belong to the expedition, not to a
  ship.
- **One ship is the one being looked at.** The player switches between
  ships as they switch between worlds with remote command.

### 2. The Star Map

- Every ship of the player's is drawn where it is.
- **Selecting a ship** shows its fuel, shield, who is awake, and its
  travel choices from where it is.
- **Each ship travels on its own.** Several can be under way at once, in
  either mode. Each makes its own FTL rolls, for its own people and
  behind its own shield.
- **Reach is per ship:** scanning, beaming and landing work from each
  ship on the world it is over.

### 3. People and goods

- **Between a ship and the world it is over:** as today, for each ship.
- **Between two ships at the same place:** people and cargo can be moved
  across, by the same beam.
- **Nothing moves between ships that are apart.** Moving it is what a
  ship is for.
- **The awake limit** is per ship, from its hull.

### 4. Time

- **The clock is one clock.** While any ship is under way, days pass for
  everyone.
- **Fast forward is automatic** only when nobody of the player's is on a
  planet and nobody is awake on any ship. Otherwise it is the player's
  choice, as today.
- **An incident anywhere stops a fast forward** and says which ship or
  world it is on.
- **Arrivals are news:** a ship reaching its destination is reported, and
  waits there.

### 5. A ship the player is not looking at

- It **steps in the background** like any staffed place: its people keep
  their day, the vat grows, the shield holds what it holds.
- It **follows its travel orders** (decision 3): go there, wait there.
  Landing, salvage and trade need the player to look in and order them.
- **Trouble is reported:** hunger, a haunting, a breach, an attack.
- **Remote command reaches aboard,** so the player can give orders on a
  ship they are not viewing as they can on a world.

### 6. Getting another ship

All three routes (decision 1):

- **Repair a derelict.** A sound or cleaned derelict ship
  (`derelicts_corruption_plan.md`) is fitted out and crewed. Its make is
  whatever was found.
- **Build one** at a shipyard, on a world or a claimed station, from a
  great deal of material (`materials_plan.md`), in any make the
  expedition knows. Art drawn, not wired (`ship_stations_art.md`): a
  shipyard console, a welding arm and a hull on the slip in three stages.
- **Be joined by one:** survivors found with a working ship, or a people
  who join the player (`civilizations_plan.md`).

A new ship needs a crew moved aboard, fuel, and a working drive and
shield before it goes anywhere.

### 7. What stays as it is

- **The opening and the tutorial** are for one ship. A second ship comes
  later in a run.
- **Other races** are unchanged: the hive and autonz have no ships, and
  the greys' ships keep their own rules.
- **Rivals** are unchanged.
- (2026-12-13) These two hold for stage 1 only: the follow-up stage
  "every ship in the one list" moves rival ships into the campaign's list
  (decision 9).

## Stages

1. **A list of one ship:** everything that is one-per-run and belongs to
   the ship becomes per ship; "where the ship is" is separated from
   "what the player is looking at". The game plays exactly as before.
   Most of the risk is here, guarded by the existing tests and vmtests.
2. **A second ship exists:** made by a debug command, with its own
   level, hold, fuel, shield, crew and pods; switching the view between
   ships; the ships listed on the dashboard.
3. **The Star Map with several ships:** selecting, travelling
   separately, several journeys at once, FTL outcomes per ship, the time
   rules.
4. **Moving people and goods between ships** at the same place.
5. **Getting a ship in play,** by the routes decided.
6. **Orders for a ship out of sight,** and its reports.

Follow-up (decision 9), before stage 5, which repairs a derelict into one
of the player's ships: **every ship in the one list.** Rival fleets'
ships, the greys' scouts and warships, and derelict ships adrift become
entries of the campaign's list of ships, with their owners (nobody, for a
derelict), keeping their own rules and the daily step as it is. Stage 1's
as-built, "For the follow-up", says what each holds today and what the
stage must decide.

## Decisions (owner, 2026-12-02)

1. **All three ways of getting a ship:** repair a derelict, build one,
   and be joined by one. This amends `derelicts_corruption_plan.md`
   (decision 5): a derelict ship can be claimed, by repairing it under
   this plan.
2. **No fixed limit on ships:** as many as the player can crew, fuel and
   afford. Memory is the build's problem; see "Open for the build".
3. **A ship out of sight follows its travel orders** and no more.
4. **A ship can be lost, and the run goes on** while the player has a
   ship or a colony left. That includes the first ship.
5. **Regular speed needs a pilot.** An FTL hop is made asleep and the
   ship flies itself, but a regular-speed journey needs at least one
   person awake aboard, who eats through it. This changes what is built
   today; see "Open for the build".
6. **Ships are boarded, not shot.** No ship weapons. A hostile that meets
   a ship boards it and the fight is on the deck, as interceptions work
   today. A ship is lost when everyone aboard is.
   Superseded the same day by `ship_combat_plan.md`: ships can shoot, and
   boarding is one way a fight ends.
7. **With no ship left, the run is a colony that must build one.** The
   player plays on from their colonies by remote command; nothing travels
   until a ship is built, repaired or joins.
8. **A ship can be scrapped or grounded:** broken up over a world for
   materials, or landed for good to become a colony's buildings and
   storage.

## Decisions (owner, 2026-12-13)

9. **One generic list of ships.** In the owner's words: "I thought all
   ships were going into a generic ship array", and choosing between the
   options, "Generic type now, rivals in a follow-up". The ship type
   carries an owner (the player's expedition, a faction, or nobody) and
   nothing in it assumes the player; its level is optional. Stage 1 puts
   only the player's ship in the list; rival fleets, grey ships and
   derelicts move in by the follow-up stage (see Stages). Asked "when we
   add abandoned ships they'll be in this list too?", the answer was yes:
   a ship adrift is an entry with no owner, and claiming it changes its
   owner (`derelicts_corruption_plan.md`, stage 3 and decision 5).
10. **A ship under way is at neither end.** In the owner's words: "The
    ship is at neither while it's traveling. But the ship still updates."
    Its place is empty from leaving to arriving; its journey says where
    it left and where it is bound, and where it is along the way counts
    for what it sees (its scanner, a quest's star charts). Its level
    steps on as before. Built after stage 1's checks, as its own change
    (see the as-built).
11. **The view is saved** (stage 2). Asked whether stage 2 should save
    which ship (and world) the player is looking at, the owner said
    "Yes".

## Open for the build

- **Memory with no limit on ships** (decision 2): each loaded level costs
  a noticeable amount. A ship with nobody awake aboard should be frozen
  and stepped cheaply (sleepers do not eat or age; a vat needs a Farmer
  to grow), and loaded when someone wakes or the player looks in.
- **Losing the first ship** (decision 4): today the run assumes a ship
  exists. The dashboard, the Star Map and saving must all work from a
  colony alone.
- **A pilot at regular speed** (decision 5) reverses what is merged:
  `ftl_travel_plan.md` has the ship fly itself in both modes, and the
  damaged opening and the tutorial both make their first trip at regular
  speed with everyone asleep. Under this decision that trip needs someone
  woken first. It applies to a single ship too, so it can be built on its
  own, ahead of the rest of this plan. Whether "pilot" is a job (the
  stations art has a helm and a Pilot icon) or anyone awake is open.
- What boarding a ship nobody is viewing looks like: fought in the
  background, or the player is called to it.
- What grounding a ship keeps: its fixtures, pods and hold as a colony's.
- Which fixtures a repaired derelict keeps, and what repair costs by its
  decay.
- (2026-12-13, open) Whether a wreck on a world's surface is also an
  entry in the ship list, or stays a feature of its site until someone
  repairs it.

## Out of scope

- Fleet battles and ship weapons.
- Ships for the other races and for rival expeditions beyond what they
  have. (2026-12-13: for stage 1 only; the follow-up stage moves rival
  ships into the one list, decision 9.)
- Trade routes run by ships on their own (`civilizations_plan.md`,
  decision 8, has the player order each route).

## As built (stage 1)

Built 2026-12-13 on `claude/ships-1-12d46c` from dev 04eaf21. Commits:
528eb9c (the list of one, the ship levels by ship, the view), 09d4204
(save and view tests), 0c11607 (the generic ship type, owner's decision 9;
the grey saucer's saves), then the docs. Nothing new on screen: the
measure is that nothing the player or a rival does changes (see Checks).

### Recount of the single-ship assumptions (dev 04eaf21)

Counted in non-test Go code, before the change:

| What | Uses | Files |
|---|---|---|
| `CurrentLocationID` (the ship's place, read as "where the player is") | 45 | 18 |
| `CurrentLocation()` | 25 | 14 |
| `shipLevel` (the one ship level) | 125 | 19 |
| `ShipLevel()`, `shipPods()` | 34 | 15 |
| `ShipColonists()` | 18 | 10 |
| `shipSettlementName()` | 25 | 13 |
| `hullOf(c)`, `wm.hull()` (one hull per run) | 16 | 9 |
| `Campaign.Transit` / `InTransit()` | 18 / 22 | 8 / 8 |
| `Campaign.Opening` / `DriveDown()` | 15 / 19 | 5 / 7 |
| `PatchKits` | 6 | 4 |
| `Campaign.Ship` (`ShipState`, the awake limit) | 3 | 3 |
| `currentID` (the loaded orbit) / `viewedID` (the world viewed) | 24 / 17 | 7 / 4 |
| `IsAdrift()` | 8 | 6 |

Fewer `CurrentLocationID` readers than the plan's 69 (it counted tests).
More is ship-owned than the plan listed: the ship stations' departments
and auxiliary looks, beds owned, the wounds stages' infirmary, the vat and
pens, the derelict looks on the ship, the hull breach and Patch kits. All
but the kits are entities or flags on the ship's level, so they moved with
the level.

### What moved to the ship, and what stayed

`campaign.Ship` (`internal/campaign/ship.go`) is one entry of the
campaign's list of ships (decision 9: generic, owned, deck optional):

- **Every ship:** `ID`, `Owner` (`OwnerPlayer` = "player", a faction key,
  or `OwnerNone`), `Make` (the hull id), `Name`, `LocationID` (its place),
  `Transit` (its journey).
- **A ship with a deck** (`Deck`): `RosterCap` (the awake limit), `Opening`
  (its damage from the crossing: the drive down, the part's world, the
  dead, the day restored), `PatchKits`.
- **On its level** (unchanged, now per ship because the game holds levels
  by ship): the hold and its fuel, the shield, the drive, pods and
  sleepers, the vat and pens, beds, stations, the people awake, the hull
  breach, a saucer's hull and hull job.

Left the `Campaign`: `CurrentLocationID`, `Ship` (`ShipState`),
`Transit`, `Opening`, `PatchKits`. Stayed on it: research and known
techs, the Encyclopedia, Legends and datapads, quests and their
progress, relationships and diplomacy, `Setup` and `Mission` (they
describe the run), the clock (`StarDate`, `StarTick`), `TravelSeq` and
`TravelEdges` (the expedition's jumps and routes), `JobCaps`, `Tutorial`,
the `Encounter` popup, `Lost`.

Judgement calls (one line each):

- **`PatchKits` on the ship:** they are the tutorial breach's metal,
  aboard. A Patch ordered on another level (a boarding deck) no longer
  spends one; the tutorial's breach is on its own ship, so it plays the
  same.
- **`TravelSeq`, `TravelEdges` stay:** the travel-quest roll and the
  route lines are the expedition's, whichever ship flew.
- **`Encounter` stays on the campaign:** one popup at a time. It does not
  record which ship met it; the ship in view answers (pays the evasion
  fuel, boards). Stage 3 must name the ship.
- **Quest rewards** come aboard the ship in view; star charts are the
  ones nearest it.
- **Posted quests** go near the ship that just jumped (`MaybeTravelQuests(s)`),
  never where any ship of the player's is.
- **A location-bound quest moves on** where any ship of the player's is
  (`ShipAt`), as it moved on where the one ship was.
- **Seen from orbit** (a fleet's landing, a landed brood, a signal's
  target, the scanner's range): from any ship of the player's.
- **The clock's fast forward** runs while any of the player's ships is
  under way, by itself when nobody is awake on any ship and no colony is
  staffed (the plan's section 4).
- **`Make` is recorded when a fresh level is built:** the vessel's hull,
  the tutorial vessel's for a run with no setup, as `hullOf` gave before.
- **The ship's name is its settlement's:** "<name> Colony Ship", as
  before; a later ship numbers itself ("... Ship 2").
- **Generation-time readers use the Wreck Site by name**, not a ship:
  the Training Ground's placement, the observer run's expedition fleet,
  the mission's fallback start. Every run begins there.
- **The Global Inventory's "Ship Hold" row sums every ship's hold** (one
  today); stage 2 may give each ship a row.
- **The owner key is "player"** (`PlayerFaction`) in every run, the
  colony's included, whose presence's faction is "colony": the owner is
  the expedition, not a doctrine.

### "Where the ship is" apart from "what the player is looking at"

The game keeps `WorldManager.view` (`player_ship.go`): the **ship in view**
(the ship whose hold, crew, fuel and travel the panels show and act on)
and the **world viewed** (the planet the viewer is on, which was
`viewedID`). Each ship has its own `orbitID` (which was the one
`currentID`). `Current()` is the level the ship in view orbits. The view is
not saved: a run opens on its first ship and no world (as before).

Reading each old reader by what its code does, every reader of
`CurrentLocationID` meant a ship's place; none meant the view (the view
was already `viewedID` and the level on screen). They split by which ship:

- **The ship that travels** (now a parameter): `FuelCost`, `GateJump`,
  `TravelDays`, `Plan`, `JourneyTicks`, the journey's RNG, `leave`,
  `arrive`, `travel`, `beginJourney`, `journeyReason`, `travelPaying`,
  the interception's origin, the route log.
- **The ship in view:** the Star Map (destinations, fuel, the travel
  modal, scan, the tags, framing, selection after a scan or arrival:
  `starMapPanel.ship()`), the dashboard header, the crew panel's site
  name, beaming (`BeamDown`, `BeamUp`, the colony name a beam tags with),
  `TutorialTravelLock`, `EnterStartingOrbit`, `EnterCurrent`, the
  incident's travel, the tutorial's `at()`, the vmtest state's
  `location_id` and `crew_on_site` and the `chart` command.
- **The ship a moment happens to** (its own journey): the Legends lines
  of a hop (`marked_by_hop`, `changed_by_hop`, `ship_unsettled`,
  `came_through_hop`), the arrival's travel quests.
- **Any ship of the player's at a place** (`ShipAt(OwnerPlayer, id)`):
  location-bound quests, quest targets, a fleet seen landing, a landed
  brood known, a signal's target known, the colonies list's "ship here",
  the Global Inventory's "in orbit" label.
- **Each ship of the player's:** the scanner's range (`spotFleets`).
- **No ship, the Wreck Site:** the generation-time readers above.

The readers of `currentID` split too: the alerts about the planet in
orbit (an autonz alert, a launch, a raid, a ship landing, a boarding
taken) and the guards that never freeze an orbited level (the loaded cap,
the unstaffed sweep, `EndView`) mean **any ship's orbit**
(`wm.inOrbit`); `ViewedElsewhere`, `ViewLocation`, `viewLabel` and
`EnterCurrent` mean **the ship in view's orbit**; `leave` and `arrive`
mean **the travelling ship's**.

Where the two can now differ, a test holds it (`ships_stage1_test.go`):
remote command with the ship elsewhere (the view, the label, the ship's
place and orbit, `ShipAt`, the beam's colony, the colonies list, the away
reason, beaming up refused, ending the view, aboard, To Site), and in
transit while viewing a colony.

### The game holds its ship levels by ship

`WorldManager.ships` is a `playerShip` per ship of the player's with a
deck: the record, its `MainState` (built, parked, stepped every frame,
saved as `ship_<id>.json.gz`), its `orbitID`, and a back-pointer for the
pod queue. Per-ship helpers are its methods (`colonists`, `pods`,
`shield`, `drive`, `locker`, `addToHold`, `hull`, `breaches`, `people`,
`awakeAboard`, `podAt`, `partAboard`, ...). Code says which ship it means:
the ship in view (`viewedShip`), the ship of a level, state, person or pod
(`shipOfLevel`, `shipOfState`, `shipOfEntity`, `shipOfPod`: the worker
hooks `EnterPod`, `Unpowered`, `Shunned`, the pods, drawing a deck), each
ship's own journey and drive (`stepTransit(sh)`, `checkDrive(sh)`), or
every ship (stepping, saving, `TotalColonists`, grief, haunts, the
clock). There is no accessor that means "the first ship"; the run opens
its view on the player's first ship with a deck, said where it is set.

### The save

`campaign.CampaignVersion` is **2**; a version 1 save is refused, with no
migration. The campaign's JSON loses `current_location_id`, `ship`,
`transit`, `opening` and `patch_kits` and gains:

```
"ships": [{"id": "ship1", "owner": "player", "make": "<hull id>",
           "name": "<name> Colony Ship", "location_id": "...",
           "transit": {...}, "deck": true, "roster_cap": 12,
           "opening": {...}, "patch_kits": 1}],
"ship_seq": 1
```

Each ship's level is `ship_<id>.json.gz` beside the campaign (was
`ship.json.gz`). Tests save and load a run (save, a fresh settlement map,
load, `NewWorldManager`, `EnterStartingOrbit`) aboard with people awake in
orbit, everyone asleep, in transit in each mode (and run on to arrive at
the same tick), with the opening's damage unrepaired, and with people on a
world by remote command; a grey player's run aboard in orbit, in transit
in each mode and by remote command, and a saucer with a hull job in
progress (the job and the deck's radius come back and the job finishes).

### Each playable race's list

- **The colony (humans):** one ship, the player's, with a deck: the
  vessel's hull.
- **The greys:** one ship, the player's saucer, with a deck: the same
  ship level and record as the human ship; its own rules (growing rings
  and decks, the hull job in the level's flags) are unchanged. Its crew
  have no pods and its run opens sound, so there is no asleep or opening
  state for it. Rival grey scouts, warships and motherships are fleets,
  not in the list.
- **The hive and the autonz:** no ship: the list is empty and the game
  holds no ship level (since 5b30ede; before it, a hidden ship sat at the
  Wreck Site, see below).
- **An observer run:** no ship; the expedition is a fleet.

### What stage 2 needs, and its seams

- **Switching ships:** set `WorldManager.view.ship`. The view is saved
  (decision 11): the ship in view and the world viewed go into the save,
  and a load opens on them.
- **A second ship:** `Campaign.AddShip(OwnerPlayer, loc)` with `Deck`;
  `NewWorldManager` builds a `playerShip` for each; `shipNameFor` numbers
  its settlement. A ship made in play needs the same build call.
- **The cycle key and colonies list** (`nextColony`): the stop "" is the
  ship in view; a stop per ship goes there.
- **The Star Map:** `starMapPanel.ship()` is the one place it says "the
  ship in view"; stage 3 makes it the ship selected.
- **The landing cache** (`landSet`, `landX..Z`) is one, for the orbit of
  the ship in view; with ships over different worlds it is per orbit.
- **`arrived`** (the Star Map's refresh) is one flag; with several
  journeys, arrivals are news per ship (section 4).
- **The encounter** must name its ship (above).

### The open items and decision 5

- **A pilot at regular speed** (decision 5) is easier: a journey is per
  ship, so the check is `len(sh.awakeAboard()) > 0` in `beginJourney(sh)`.
- **Memory with no limit on ships:** `Ship.Deck` and the game building a
  level only for a decked ship let a ship exist as a record; freezing a
  ship nobody is awake on needs a ship level that can be absent while the
  ship still has one (a `playerShip` with no `ms`), which the helpers
  already tolerate (`level()` is nil-safe).
- **Losing the first ship** is harder in one way: the game assumes the
  ship in view exists. `viewedShip()` can be nil only in a run with no
  ship, and several readers then reach `sh.rec` (`NoSiteReason`,
  `currentColonyName`, `BeamUp`, `applyQuestReward`, `incident`,
  `title_state`); the dashboard and Star Map would need a no-ship path.

### Known problems

- **A run with no ship** relies on `shiplessRun` guards to keep the
  ship's surface off screen; the ship's orders (travel, journeys, the
  incident's travel, entering the ship) answer `errNoShip`, and a quest
  reward's fuel and resources have nowhere to go (as in a race run,
  which posts no quests; an observer run's expedition is a fleet).
- The view is not saved (as before).

### For the follow-up ("every ship in the one list")

What each kind of ship holds today, what generic fields it would fill,
what it lacks, and what the follow-up must decide:

- **Rival fleets' ships** (`campaign.Fleet`, `Kind` "ship"; the greys'
  scouts, warships and motherships are these too, `ShipTier`,
  `Mothership`): an ID ("fl3", `FleetSeq`), its `Presence` (faction,
  doctrine, crew as population, stockpile, techs), `FromID`/`ToID` with
  coordinates, `LaunchDay`/`ArriveDay`, the gate legs (`ViaA`, `ViaB`,
  `AX..BY`), `LandedID`/`LandedDay`, `Returning`, `BoardedAt`, `Known`,
  `LastMove`. Fills: `Owner` (the presence's faction), `Make` (its class
  or tier), `LocationID` (`LandedID`, or where it lifted from), `Transit`
  (its flight). Lacks a deck (a landed ship's crew live as its
  settlement on the world's level), and a hold or fuel of its own apart
  from its presence. To decide: whether a fleet becomes a `Ship` plus its
  presence or keeps its `Fleet` as the ship's rival part; how a
  day-based flight with coordinates and gate legs fits `Transit` (ticks,
  location IDs); IDs and numbering (`fl*` vs `ship*`); what `Known`
  becomes.
- **Projectiles** (a launcher's eggs, `Fleet` kind "projectile"): not
  ships; they stay fleets.
- **The living rival ship a boarding builds**: a `Location` of kind
  encounter with `Boarding` (`FleetID`, class, crew, built, taken) whose
  level is the deck (the derelict looks with `looks: "none"`). It would
  be the fleet's entry's deck: decide whether a rival ship's deck is a
  ship level (`Deck`) or stays a location, and what taking it does to its
  owner (decision 1's "be joined by one" and claiming).
- **Derelict ships** (`derelicts_corruption_plan.md`): today wrecks are
  features of a site's level (derelict stage 1: makes, decay and
  corruption as looks). Stage 3's ships adrift would be entries with
  `OwnerNone`, a `Make`, a place and a level to board; claiming one sets
  its owner. Lacks: a hold, fuel, a working drive (section 6). Open:
  whether a wreck on a world's surface is an entry too (Open for the
  build).

**At risk in the daily step** (what the follow-up's history dump will
guard): `StepFactions` walks `c.Fleets` in order and draws from the
galaxy's source as it goes, so a fleet moved into the ships list must
keep the same order and the same draws; interception (`DetectInterception`),
the mothership's ship orders, `spotFleets` and every `ShipAt` reader must
keep filtering by owner, or a rival's ship would make places "seen" and
quests move on; `FleetSeq`/`FactionSeq` numbering, the `Encounter` and
`Boarding` references by `FleetID`, and the grey motherships' parked
fleets must keep their IDs.

### A ship under way is at neither end (decision 10)

Built after the stage 1 checks, as a change of its own, so stage 1's
"plays exactly as before" stays checked on c194806.

- `beginJourney` clears the ship's `LocationID` as it leaves; `arrive`
  sets it. `Transit.From` is where it left.
- `ShipXY` is where a ship is on the Star Map: its place, or its point
  along the journey by the share done. The scanner's watch
  (`spotFleets`), a scan (`Scan`) and a quest's star charts
  (`RevealCharts(x, y, n)`) go from there.
- What changed for a ship under way, against stage 1: it is at no place,
  so `ShipAt` is false at the world it left (a location-bound quest
  there waits, a landing there is not seen from it, the colonies list
  and Global Inventory do not put it there); the view label reads "IN
  TRANSIT" and the away reason "The ship is in transit."; Legends lines
  of a hop name no place; the Star Map tags the world it left `[left]`
  from the journey and draws no "here" ring at it; the vmtest state's
  `location_id` is "" while under way; a scan or the scanner's watch
  goes from its point along the way, not from the world it left;
  `EnterStartingOrbit`, `EnterCurrent` and the incident's travel check
  "in transit" before "no place".
- Tests that dropped a journey by clearing `Transit` now put the ship
  back where it left (`cancelJourney`); their checks are unchanged.
- Checks on 877aa48 (`.claude/checks/877aa48/`): `make test` passes in
  full; `make vmtest-all` 78 of 78. Against c194806, 71 scripts' states
  are identical; `ftl_journey` and `ftl_shield` moved as this change
  should: while under way `location_id` is "" and `adrift` false, the
  place's own fields are absent, and the Star Map's `fuel_cost` and
  `travel_days` to a destination read 0 (no place to measure from; no
  journey can begin until it arrives). `lives_family` swaps the order of
  one partnership's two lines; a rerun of the same commit matches
  c194806's states exactly, so it is noise, as `tutorial`,
  `expedition_opening`, `lives_ties` and `ship_alerts` are. `make soak`
  output and the history dump are identical to b7c62ba's (no soak or
  dump flies the player's ship).

### The hidden ship removed (owner, 2026-12-13)

The owner asked for the hidden ship of a hive, autonz or observer run to
be removed as its own change (5b30ede). It was a leftover: the ship
level came with the colony ("Add ship and tie into it", 15d3e4f); the
playable races and observer mode hid it (`shiplessRun`, 17 guards)
rather than not building it. It sat empty at the Wreck Site, stepped
every frame and was saved; nothing in a hive or autonz run read it
(their doctrines cannot research the scanner); in an observer run its
scanner, had the colony research reached it, watched from the Wreck
Site.

- `GenerateCampaignOpts` adds the player's ship only for a run that
  flies one (not an observer run, not a spreading race); the opening
  contract is placed near the Wreck Site by name, as it was by the ship
  there. `ensureShips` gives a campaign built by hand none in such a
  run.
- With no ship, `viewedShip()` is nil; the ship's orders answer
  `errNoShip` (travel, `beginJourney`, `travelPaying`, the incident's
  travel), and the readers that reached the ship in view without a
  guard read it nil-safely (`NoSiteReason`, `currentColonyName`, quest
  rewards, the Star Map's opening tag, the vmtest state).
- The vmtest state's `location_id` reads "" in such a run (was
  "adrift"), and `adrift` false.
- Tests: `TestShiplessRunsHaveNoShip` (hive, autonz, observer: an empty
  list, no level, the orders refused, a run that plays on and saves and
  loads; the greys' saucer still the one ship). Two observer-run tests
  that read the hidden ship now check there is none.
- What it makes easier: the "run with no ship" decision 4 and 7 ask for
  (losing the first ship) now has a working path in the game, guarded
  by these runs.
- Checks on ed33d1d (5b30ede's code; `.claude/checks/ed33d1d/`):
  - `make test`: everything passes but `TestContentPresetsBuild`, the
    level-build timing test (over its 100 ms budget, as before); it
    passes three runs of three alone (`make-test-rerun-build-timing.log`).
  - `make vmtest-all`: 73 of 78 pass. The other five (`unit_tab_tooltips`,
    `wild_hunters`, `wild_thicket`, `wounds`, `wounds_infection`, the
    last of the run) never ran a tick before their guests were killed;
    the run took 7429 s overnight against about 170 s: the machine, not
    the code. Rerun (`vmtest-rerun-5.log`): all five pass, their states
    identical to 877aa48's. Of the 73, the race and observer scripts moved
    only in the ship's blocks (`materials.ship`, `farm.ship`, `breach`,
    and the Wreck Site's fields on `campaign`: `location_id` "",
    `adrift` false), except `race_hive_takeover`'s combat and order
    lines (below).
  - `make soak`: passes its thresholds. 8 rows moved, all race runs:
    hive run seeds 2, 3, 5, 6, 7, 8, 10 and autonz run seed 10.
  - History dump: identical to b7c62ba's.
- **Why the race rows moved, traced:** the hidden ship was built right
  after `seedSimRand` seeds the run's global random source, and building
  it drew from that source (the hull's wall damage,
  `ship.Hull.damageWalls`, and the level's setup); without those draws
  every later global roll of a hive or autonz run falls differently.
  Experiments on scratch builds, hive run soak: the hidden ship built
  but never stepped gives b7c62ba's rows exactly (10 of 10; autonz run 10
  of 10), so stepping it is not the cause; ed33d1d with the old ship
  built in full and dropped gives b7c62ba's rows exactly, with or without
  its settlement left in the global map, so the cause is the draws, not
  the settlement; the hull's draws alone give neither. With the full
  build restored, `race_hive_takeover`'s state matches 877aa48 outside
  the ship blocks, so its messages moved for the same reason. The new
  rows are a different roll of the same runs, not a change in what the
  hive or autonz do.

### Checks

All on c194806 (the last code commit; later commits change docs only),
logs in the main checkout's `.claude/checks/c194806/`, compared with
dev's tree (b7c62ba = 04eaf21) and its logs in `.claude/checks/b7c62ba/`.

- **`make test`** (`make-test.log`): every package passes but two tests
  in the game package, `TestContentShipsBuild` (a crashed ship built in
  102 ms) and `TestContentPresetsBuild` (a mine preset in 115 ms), each
  over its 100 ms build budget. Both are level-generation timings this
  stage does not touch; the machine's load average was 8 to 10 (other
  sessions). Both pass three runs out of three alone
  (`make-test-rerun-build-timing.log`). The 9 new tests and every other
  test pass (573 in the game package).
- **`make vmtest-all`** (`vmtest-all.log`): 78 of 78 pass. Dev's frames
  and states for b7c62ba were gone, so dev (04eaf21) was run again the
  same way from a worktree. 72 scripts' state files are byte for byte
  identical. Four differ: `ftl_exposure`, `ftl_journey`, `lives_ties`,
  `ship_alerts`; a second run of each, on dev and on the branch, differs
  from the first in as many files and in the same fields (the tick at
  capture, `star_tick`, the journey's `done` and `days_left`, food, which
  crew lines are in the recent window, a grief key built from a random
  stable id): wall-clock noise, not this stage. `tutorial` and
  `expedition_opening` vary on dev itself; for them compared instead:
  both pass, the same 50 and 5 states and frames with the same names,
  and at every state the same ship place, adrift and orbit flags,
  tutorial step and drive state; what moves is ticks, moods, positions
  and stocks.
- **`make vmtest-check`** (`vmtest-check.log`, `vmhook.go` changed): ok.
- **`make soak`** (`soak.log`): passes; with the progress lines and
  timings left out, its output is identical to b7c62ba's: every table
  line (8 headers, 90 rows) and every PASS line.
- **History dump** (`make history-dump HFACTIONS=0,1,2,3 HFSEEDS=1-5
  HFDAYS=100`, `history-dump.log`): identical to b7c62ba's.
