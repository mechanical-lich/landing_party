# Multiple ships plan

Status: plan, decisions settled (see Decisions); stages 1 to 4 built (see
"As built (stage 1)" to "(stage 4)"); the follow-up "every ship in the one list" built (see its design and "As built (every ship in the one list)"). Written 2026-12-02 against dev at 45ea2d4. The figures in "What exists today" come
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

## Decisions (owner, 2026-12-18)

On the design for "every ship in the one list" (its section, points 5,
its a to d, and 6); the rest of that design drew no objection.

12. **A boarded ship's deck is the ship's own,** from the moment of
    boarding, not an encounter location. In the owner's words: "Do the
    alternative so we are ready for combat".
13. **A wreck on a world's surface is not an entry.** In the owner's
    words: "Wreck stays part of the site map." It becomes an entry only
    when stage 5's repair makes it one.
14. **A held ship is beside the player's** (point 5a): held at the
    player's ship's place and drawn beside it; no encounter place. The
    owner's pick: "Beside your ship".
15. **The boarding party beams down** onto the rival's deck as onto a
    world and stays the player's colony (point 5b). The owner's pick:
    "Beam down".
16. **A taken ship stays, with no owner** (point 5c): held where it was
    taken, its deck and hold as loot. The owner's pick: "Stays, no
    owner".
17. **The deck is the hull alone** (point 5d), boarded through its
    breaches; no docking deck. The owner's pick: "The hull alone".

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
- (2026-12-13) Whether a wreck on a world's surface is also an entry in
  the ship list: settled 2026-12-18, it is not (decision 13).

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

## As built (stage 2)

Built 2026-12-16 on `claude/ships-2-f7a4d1` from dev a48e4b0. Commits:
52f0384 (the second ship, each ship its own, switching, the dashboard's
rows, the view saved), 0e7999e (Tab off the cycle goes to the ship in
view; developer docs), then this section. Code: `internal/game/ships_stage2.go`
and its tests `ships_stage2_test.go`; small changes where each reader is.

### What was built

- **A second ship, by debug command only.** The developer console's
  `ship [make]` (`AddPlayerShip`; in vmtest `debug cheat ship <make>`)
  adds a ship of the player's to the campaign's list at the place of the
  ship in view, in orbit where it is, of the hull named (the ship in
  view's make when none; an unknown make is refused with the list). Its
  level is built as the first ship's (`buildShip`; a made ship keeps its
  make), and it gets as its hull gives them: bunks, the shield, the drive
  and auxiliary, the vat, the suit rack, six people in pods of whom two
  are woken (`seedSecondCrew`), an awake limit of its bunk count, and a
  hold of 20 fuel, the default stock and 10 rations. A grey run's second
  ship is a saucer of the greys' own with their start crew. Refused
  while the ship in view is under way, and in a run with no ship.
  Nothing in normal play makes one.
- **Both ships live at once.** Every ship's level steps every frame in
  `TickBackground` (as stage 1 built); the ship not on screen keeps its
  people's day, its vat and its pods. Trouble aboard it is reported with
  its name: an incident (`Incident.ShipID`, "Where" its name), a line from
  its level (`Notification.ShipID`), the hop's and the pods' messages.
- **Switching.** With two or more ships, Tab on a level and the Colonies
  tab have a stop per ship (`shipStop`, "ship:<id>"), in the list's order
  before the colonies; a ship's stop puts it in view and goes aboard
  (`enterShipByID`, `ViewShip`). From a level off the cycle (an orbited
  site nobody is on) Tab goes to the ship in view. The incident popup's
  Travel and View go to the incident's ship. To Ship goes to the ship in
  view, which the dashboard's header names.
- **The ships on the dashboard: a Ships tab** (`ships_panel.go`; the
  owner's choice of 2026-12-16, over the first build's ship rows atop the
  Colonies tab: ships and colonies apart, and the Ships tab is where stage
  3 can select a ship). It is the last tab, shown in every run with a
  ship, one ship included. A row per ship: "> name (make) · place · fuel
  · shield · awake/limit awake, m asleep", the ship in view marked ">", a
  click going aboard. The Colonies tab lists colonies only again. With
  two or more ships the header line starts with the ship in view's name; the Global
  Inventory's first row is "Ships' Holds" (all of them) and each ship has
  its own row below it.
- **Saving.** Any number of ships (stage 1's list) and where the player
  last was (decision 11, as the owner settled it on 2026-12-16): the last
  ship or world they were on (`WorldManager.lastPlace`), wherever they save
  from, the dashboard included, written as `Campaign.ViewShip` and
  `ViewWorld` ("" aboard). A load restores the ship in view
  (`restoreViewShip`), puts every ship back in orbit (`orbitOthers` from
  `EnterStartingOrbit`), and opens on that world, else aboard that ship
  (`ResumeView`, the title's Load); a run that has been nowhere opens
  aboard its first ship, a run with no ship on the dashboard. **Save
  version 3.**
- **Ship names** (owner, 2026-12-16): each ship of the player's has a name
  of its own (`Ship.Title`, "Patient Heron"), from lore's ship names
  (`lore.RandomShipName`, a "ship" type in `data/names.json`, DRAFT
  lists), from a source seeded by the campaign and the ship's place in
  the list (`shipTitleFor`), so naming one never moves the global source.
  It is what the player sees wherever ships are told apart; the
  settlement name stays the key of the ship's task queue and hold.
- **The seams stage 1 named:** the landing cache is one per orbit
  (`WorldManager.land`, forgotten for the worlds a ship leaves and
  reaches); the encounter names its ship (`Encounter.ShipID`, set when
  the jump meets it: that ship answers, pays the evasion's fuel and is
  boarded, and comes into view if it was not; the alert and popup name
  it with two or more ships).

### What each reader of "the ship" now means

Everything a ship carries is an entity on its own level, so the readers
that go through a level (`shipOfLevel`, `shipOfState`, `shipOfEntity`,
`shipOfPod`) were already per ship; the test below holds them. The rest:

- **The ship in view** (the player's orders, as stage 1): travel,
  beaming people and cargo, the hold, the crew list, the Star Map's crew
  list and travel, the dashboard header and food line, the away reason
  and view label (both name it with two or more), `landingZone` (its
  orbit's).
- **The ship at a quest's world** (owner, 2026-12-16): its reward (fuel,
  cargo, and star charts around it) comes aboard a ship of the player's
  at the quest's `Location`, else at the world it was met on (met aboard
  a ship: that ship), the ship in view first if it is there; with none
  there, the ship in view (`rewardShip`).
- **The ship of a level or person:** the ship alerts on a deck, the
  pods, waking (`wakePod` steps out on the pod's own ship), going into a
  pod (`PutInPod` refuses a pod of another ship), the incident and
  notification keys and labels (`levelKey`, `levelLabel`), the hop's and
  haunt's messages, the shield worn and the drive restored, the robot
  outcomes.
- **The encounter's ship:** answering it.
- **Any ship's orbit:** freezing (`inOrbit`, as stage 1); leaving an
  orbit keeps the world loaded while another ship of the player's is
  over it (`otherShipOrbiting`).
- **Every ship:** stepping, saving, `TotalColonists`, the clock, the
  Global Inventory's totals.
- **Settlement names:** "<colony> Ship", "<colony> Ship 2", ...
  (`shipNameFor`); `isShipName` reads them, so a second grey saucer's
  lockers are pocket doors of its own (`playerPocketOwner`) and the
  player's own (`isPlayerSettlementName`).
- **Moving goods by accident:** the storage inspector beams down only
  from the ship in view's hold, and refuses a container aboard another
  ship rather than draining the ship in view's (`beamDownFrom`);
  `BeamResourceUpFrom` refuses any ship's container. Beam up lands on
  the ship in view, over the world it is over. The teleporter pad is a
  ship's hold, on its own level. No code looks for "a store" or "a pod"
  across levels.
- **Messages naming the ship:** `shipWord` ("Ship", or the name) and
  `theShip` ("the ship", or the name), only with two or more ships.

### Choices on open points (drafts for the owner)

- The debug command: `ship [make]` in the console; the second ship's crew
  six (two awake, four asleep), its hold 20 fuel, the default stock and
  10 rations, its awake limit its bunk count (hulls carry no awake limit
  of their own; the first ship's comes from the setup).
- **Travel until stage 3:** (owner, 2026-12-16: keep this until stage 3,
  which must let every ship travel at the same time) the ship in view
  travels under today's rules;
  a journey is refused while another of the player's ships is under way
  ("another of your ships is under way"), so there is one journey at a
  time. The other ship stays where it is, in orbit; nothing breaks when
  they are over different worlds (tests). Beaming, landing and scanning
  work from the ship in view on the world it is over. A debug `travel`
  (instant) is not refused.
- **A load** opens on the last ship or world the player was on (owner's
  answer, 2026-12-16; above).
- **The Ships tab** shows in the tutorial too (the Colonies tab does not).
- Ship names are two words from draft lists ("Kindly Tide"); with one
  ship the name shows on the Ships tab only.
- `JobCaps` stay the expedition's (a cap per colony, applied to each
  ship's level as to each world's).

### What differs from the plan, and why

- The plan's "Remote command reaches aboard" (section 5) is met by going
  aboard: a ship not in view is a stop to switch to, not a level viewed
  while another ship is in view.
- One journey at a time (above): two at once is stage 3's.
- **With one ship, what changed:** a load opens where the player last
  was, aboard or on a world (decision 11; before, always the dashboard);
  the save carries `view_ship`, `view_world`, the ship's `title` and the
  encounter's `ship_id` (version 3); the console's hint lists `ship
  [make]`. Nothing else: every name on
  screen and in a message is the one-ship text unless there are two or
  more ships, the cycle's ship stop is still "", and nothing new draws
  from a shared random source (a made ship's people come from a source of
  their own seeded by the campaign and the ship's number; building its
  level draws from the global source, which only the debug command does).

### What a second ship costs

Measured on the test machine (a throwaway test: `newRemoteWorld` seed 42,
the heap after two GCs, 3000 `TickBackground` ticks from the dashboard):

- **Memory:** 3.3 MB of heap a ship (a 100x100x4 level; science and
  colony hulls the same), against 90 to 290 MB a planet.
- **Step time:** one ship level's `stepBackground` about 21 µs a tick
  with two awake; `TickBackground` went from 84 µs a tick (one ship, a
  colony and an orbited world loaded) to 137 µs with three ships: about
  27 µs a tick per added ship. At 60 frames a second and speed 1 that is
  about 0.16% of a frame per ship.

Freezing a ship nobody is awake on (Open for the build) is not needed for
memory at this size; a ship with many people awake would cost more step
time, as a staffed world does.

### What stage 3 and 4 need, and their seams

- **Stage 3 (the Star Map):** `starMapPanel.ship()` is still the one
  place it means the ship in view; drawing every ship and selecting one
  starts there. The owner wants every ship free to travel at the same
  time: `otherUnderWay` in `journeyReason` is the one guard to lift; `arrived` and `fastForward` are still one
  flag each; `transitLine` is the ship in view's. `stepTransit` and
  `finishJourney` are per ship already, and an arrival names its ship.
  The encounter names its ship already.
- **Stage 4 (between ships):** `beamDownFrom` and `BeamResourceUpFrom`'s
  ship check are where a move between ships at one place would be
  allowed; `BeamUp`/`BeamDown` take the ship in view and the world it
  is over (`Current()`); two ships at one place both have it as their
  orbit.
- **Losing a ship** (decision 4): nothing removes a ship yet. A removal
  must drop it from `wm.ships` and `Campaign.Ships`, move the view to
  another ship (`setViewShip`) or to none, and stop its incidents.

### Known problems

- **The Star Map shows the ship in view only** (its "here" ring, its crew
  list, its travel): the other ship is not drawn. Stage 3.
- `repairShield` (a worker mending a shield) posts "Transit shield
  repaired" without the ship's name; `postHullMessage` (a grey saucer's
  hull job) neither.
- The view label on a world both ships are over is empty, as with one
  ship: it does not say which ship is in view (the header and Tab do).
- A ship made while the ship in view sits at the Wreck Site or a gate is
  made there, with no orbit, as the first.
- Losing the ship in view is not built: no code path removes a ship, so
  nothing can crash on it today; see the seam above.

### Missing art

None. The ship rows are text; a second ship's level uses the hull tiles.

### Tests

`ships_stage2_test.go`:

- `TestTwoShipsKeptApart`: a quest reward, cargo and a person beamed down
  and up, a sleeper woken and one put in a pod, the shield worn, a breach
  and its Patch order, an incident aboard: done aboard the first ship,
  the second is unchanged in its record, hold, fuel, shield, sleepers,
  free pods, awake, tasks, breaches, entities, light, orbit, beds,
  settlement tags and incidents; then the same aboard the second, the
  first unchanged; both stepped 600 ticks, nobody crosses. (Checked to
  fail when `BeamUp` takes the wrong ship.)
- `TestTwoShipsReportsAndHolds`: an incident and a line from the second
  ship name it and Travel goes aboard it; each ship's hold row; no beam
  through another ship's container; two ships over different worlds keep
  their own landing zones and the world left stays loaded.
- `TestTwoShipsStepTogether`: both step from the dashboard and with
  either live.
- `TestTwoShipsSwitching`: Tab's stops, the view label and away reason,
  the Ships tab's rows and the Colonies tab without ships, a row going
  aboard, To Ship.
- `TestTwoShipsSave`: over the same world and apart, the view on each
  ship and on a world: both ships whole, in orbit where they were, the
  ship in view, the world viewed opened.
- `TestTwoShipsOneJourneyAtATime`, `TestGreyTwoSaucers` (two saucers,
  their pockets apart, saved and loaded), `TestShiplessRunsMakeNoShip`
  (hive, autonz, observer), `TestOneShipUnchanged`.
- Changed on purpose: `TestShipsSaveRemoteCommand` (the view is saved
  now: it checks the saved world and that `ResumeView` opens it);
  `b0_settlement_test` clears the landing cache by its new name.
- vmtest `ships_two` (seed 4343): frames
  `vmtest/out/ships_two/<commit>/`: aboard each ship, the colony with the
  second ship in view, the dashboard, the Colonies and Ships tabs, the
  holds, the
  load.

### Checks

Final, on 9b2c8c8: the branch with dev 40380c0 merged in (Take apart,
both stages, and its hover fix), the owner's answers of 2026-12-16 and
the Ships tab. Logs in the main checkout's `.claude/checks/9b2c8c8/`.

- **`make test`** (`make-test.log`): every package passes (615 tests in
  the game package, 161 in the campaign package).
- **`make vmtest-all`** (`vmtest-all.log`): 83 of 83 pass, `ships_two`
  among them. Dev 40380c0 was run the same way from a worktree
  (`dev-40380c0-vmtest-all.log`, 82 of 82). 74 of the 82 shared scripts'
  states are byte for byte identical: the Ships tab adds a tab to every
  dashboard but no state field, and a one-ship run names its ship only on
  that tab. Eight differ:
  - `save_load`, on purpose: a load now opens on the last place played,
    the site, not the dashboard (the owner's answer), so its loaded states
    are a site's.
  - `ftl_exposure`, `ftl_journey`, `ship_alerts` (the tick at capture,
    `star_tick`, the journey's `done` and `days_left`, the HUD's stocks),
    `lives_ties` (grief keys from random stable ids), `lives_family` (one
    partnership's two names in the other order), `expedition_opening` and
    `tutorial` (ticks, moods, phases): the wall-clock noise stage 1 traced,
    in no field this stage writes.
- **`make vmtest-check`** (`vmtest-check.log`, `vmhook.go` merged): ok.
- **`make soak`** and the **history dump** on d1c733a
  (`.claude/checks/d1c733a/`), the last commit before the merge and the
  Ships tab: every soak table line (8 headers, 90 rows) and PASS line
  identical to ecc6d72's; the dump identical to ed33d1d's. Not rerun: what
  came after changes screens only, and dev's Take apart matched its own
  soak baseline (`.claude/checks/b51bada/`).
- Earlier checks, kept for the record: 0e7999e (`.claude/checks/0e7999e/`)
  and d1c733a, as above; `TestContentGroundStructuresBuild` once over its
  100 ms budget under load on 0e7999e, passing three runs of three alone.

### Take apart with two ships (dev's, merged)

Take apart counts a fixture as the player's own and protects the drive,
shield, hold and fuel stores by the level the fixture is on
(`takeApartAboard`, through `shipOfLevel`), so it holds aboard any ship of
the player's, in view or not; an order goes on that ship's own
settlement. `TestTwoShipsTakeApartAboardOther` holds it. Its two techs in
`data/research.json` are the expedition's, so both ships have them.

## As built (stage 3)

Built 2026-12-17 on `claude/ships-2-f7a4d1`, on stage 2 (not yet merged
to dev), with renaming a ship (the owner's todo of 2026-12-16) folded in.
Code: `internal/game/ships_stage3.go`, tests `ships_stage3_test.go`, small
changes in `journey.go`, `faction_encounter.go`, `starmap_panel.go`,
`ships_panel.go`, `tutorial_highlight.go`.

### What was built

- **Every ship on the Star Map.** With two or more ships each is drawn: a
  small square beside the world it is at (offset by its place in the
  list, so two at one world are two markers) or along its journey, with
  its journey's dashed line and its name; the selected ship (the ship in
  view) brighter and ringed. With one ship the map draws as before.
- **Selecting a ship** puts it in view (`selectShip`, `ViewShip`): a click
  on its marker, or **Next ship** (top right of the map, with two or
  more). The Star Map's travel, scan, crew lists and fuel, and the
  dashboard's header, are then its: "selecting a ship shows its fuel,
  shield, who is awake, and its travel choices from where it is"
  (section 2) through the panels that already did so for the ship in view.
- **Several journeys at once** (the owner's wish of 2026-12-16): stage 2's
  guard is gone. Each ship's journey is its own (`Ship.Transit`), steps on
  with the clock (`stepTransit(sh)`), pays its own fuel, wears its own
  shield and has its own FTL moments (exposure, pod openings, the awake
  mood, the strange outcomes: all were per ship from stage 1).
- **The time rules** (section 4): one clock; fast forward is automatic
  only with nobody awake on any ship and no colony staffed (as built in
  stage 1); an incident anywhere stops a fast forward and names its ship or
  world (stage 2); **an arrival is news**: named ("Patient Morning arrived
  at ..."), it ends the player's fast forward (as one ship's did), and the
  Star Map refreshes, keeping its selection unless the ship that arrived
  is the one in view. The journey line in the header and the HUD is the
  ship in view's, else another's by name, with "(n under way)" when more
  than one is.
- **Encounters in turn:** a ship arriving with an encounter while another
  awaits its answer waits its turn (`encQueue`), then comes up naming its
  ship.
- **Renaming a ship:** the Ships tab has a name field and **Rename** for
  the ship in view (`RenameShip`): trimmed, 1 to 32 letters, not a name
  another of the player's ships has (case aside). It changes the ship's
  own name (`Title`) only, never its settlement's (`Name`). Saved with the
  ship.

### Choices (drafts for the owner)

- The selected ship is the ship in view: one selection, not a second one
  on the Star Map, so the dashboard header, the crew list and the map
  never disagree about which ship they show.
- The ship marker: a square and the name, 10 px text; the name can sit
  over a world's name at a crowded spot.
- An arrival ends the player's fast forward even while another ship is
  under way; they set it again.
- The rename rules (length, no two alike).

### What differs from the plan, and why

- Selecting a ship is the same as putting it in view, as above.
- The queued encounters are not saved: a save with one waiting loses it
  (known problem). One pending encounter is saved as before.

### With one ship

Nothing changes on the Star Map (no marker, no Next ship; the journey drawn
as before), in the journey line, the arrival message or the encounter. The
Ships tab gains the name field and Rename.

### What stage 4 needs, and its seams

- **Moving people and goods between ships at one place:** two ships at a
  place share its orbit (`orbitID`) and the Star Map draws both markers
  there; the guards stage 2 put in (`beamDownFrom`, `BeamResourceUpFrom`'s
  ship check) are where a move between ships would be allowed; the Ships
  tab is a natural place for it.

### Known problems

- Queued encounters are not saved (above).
- Ship markers and names can crowd a world's name on the map.
- The header line can still run under To Site / To Ship with a long
  journey line (as with one ship before).

### Missing art

None: the markers are drawn shapes.

### Tests

`ships_stage3_test.go`: two journeys at once (regular and FTL: own fuel,
own shield, own moments, each arriving where it was bound; the journey
line), an arrival ending the fast forward, encounters in turn, the Star
Map selecting a ship (Next ship, a click on a marker), one ship
unchanged on the map, renaming (the rules, the Ships tab, saved). Stage
2's `TestTwoShipsOneJourneyAtATime` is gone with its guard. vmtest
`ships_travel` (seed 4343): two ships set off at once and arrive at their
own worlds, the Star Map's Next ship, the rename; frames
`vmtest/out/ships_travel/<commit>/`.


### Checks

On 931c42c, logs in the main checkout's `.claude/checks/931c42c/`.

- **`make test`** (`make-test.log`): every package passes (620 tests in
  the game package).
- **`make vmtest-all`** (`vmtest-all.log`): 84 of 84 pass, `ships_travel`
  among them. Against stage 2's final run (9b2c8c8, the same machine and
  way), 76 of the 83 shared scripts' states are byte for byte identical,
  `ships_two` included; the other seven (`expedition_opening`,
  `ftl_exposure`, `ftl_journey`, `lives_family`, `lives_ties`,
  `ship_alerts`, `tutorial`) differ only in the wall-clock fields traced
  before (capture ticks, a journey's progress, grief keys, a
  partnership's order).
- **`make soak`** (`soak.log`): every table line (90 rows) and PASS line
  identical to ecc6d72's.
- **History dump** (`history-dump.log`): identical to ed33d1d's.
- `vmhook.go` is unchanged since 9b2c8c8, so its `vmtest-check` stands.

## As built (stage 4)

Built 2026-12-17 on `claude/ships-2-f7a4d1`, on stage 3 (not yet merged to
dev), with the owner's two grey todos of 2026-12-16 folded in. Code:
`internal/game/ships_stage4.go`, `ships_stage4_panel.go`, tests
`ships_stage4_test.go`.

### What was built

- **People, sleepers and cargo move between two of the player's ships at
  the same place** (section 3), by the beam:
  - **A person awake** (a worker or one of the young: `TransferPerson`)
    leaves one level for the other ship's start room; their task is
    dropped (and any walk to a pod), and a worker becomes the other ship's
    settlement's. A worker counts against the other ship's awake limit.
  - **A sleeper** (`TransferSleeper`) goes into a free powered pod of the
    other ship, asleep, with their body and their time asleep.
  - **Cargo** (`TransferCargo`): any stock of the hold, fuel included;
    what the other hold takes leaves, no more (a grey ship's pocket is
    linked first, as on a beam).
- **Nothing moves between ships apart:** both must be at a place, the same
  one; a ship under way is at no place, so it is with no other ship
  (`together`, `transferReason`).
- **The Ships tab's transfer section**, with two or more ships: "Move
  across to <ship>" (the first other ship at the place of the ship in
  view; **Other ship** cycles when there are more), a list of the ship in
  view's people (the awake, then "(asleep)" for each pod) with **Send
  across**, its hold's stocks with an amount (empty: all of it) and **Send
  cargo**. With no other ship at the place it says so. With one ship it is
  not there.
- **The greys** (the owner's todos): a saucer's hull lines and "Transit
  shield repaired" name their ship with more than one (`hullWho`,
  `shipWordOfLevel`); the player's ships are named from
  "<doctrine>_ship" in `data/names.json` when there is one
  (`shipNameType`): the greys' "greyish_ship" ("Glorp Disc"; DRAFT lists),
  everyone else lore's "ship" as before.

### Choices (drafts for the owner)

- A transfer is instant and costs nothing (as a beam between a ship and
  its world).
- People move one at a time; cargo one stock at a time.
- The young move too, keeping no worker's part.
- Rival grey ships' names: left open (they are fleets, not yet in the
  ship list; the follow-up decides).

### What differs from the plan

Nothing.

### Seams for what comes next

- **The follow-up ("every ship in the one list")** and **stage 5**
  (getting a ship): a claimed derelict or a ship that joins becomes a
  `playerShip` like the debug command's (`AddPlayerShip` builds and seeds
  one); once it is at a place with another of the player's ships, crew,
  sleepers and fuel move across by this stage, which is how a new ship
  gets its crew and fuel (section 6).
- **Stage 6** (orders out of sight): nothing here needs the ship in view
  but the Ships tab, which works from it.

### Known problems

- Names repeat: a ship's sleepers and another's can share a first name
  ("Oren" awake and "Oren (asleep)"), as names already repeat within a
  ship (lore's colonist names are 40).
- A bed claimed by someone who moved stays theirs on the old ship until
  the claim lapses, as with a beam down.

### Missing art

None.

### Tests

`ships_stage4_test.go`: a person across (the other ship's, the task
dropped, the awake limit), a sleeper across, cargo across (what lands
leaves; all of it back; an empty hold and the same ship refused),
nothing across under way or apart, the Ships tab's section (a person and
cargo, hidden with one ship), the greys (grey names, hull and shield
lines, cargo between saucers). vmtest `ships_transfer` (seed 4343): a
person awake, a sleeper and 10 fuel across on the Ships tab; frames
`vmtest/out/ships_transfer/<commit>/`.


### Display fixes (before the merge; the owner's request)

- **The dashboard header fits** the room left of To Site and To Ship
  (`headerLine`, `headerRoom`): the full line when it fits; else the
  journey's short form ("to <world>, 20.0 days", no "(n under way)",
  `shortTransitLine`); else that cut with an ellipsis. The full journey
  line stays at the Star Map's foot and in its In transit panel. It holds
  at the longest: a name at the 32-letter limit, a 48-letter destination,
  three ships under way (`TestDashboardHeaderFits`). It applies with one
  ship too, where a long journey line used to run under the buttons.
- **Ship names on the map are legible:** the markers of the ships at one
  world sit in a row above it, off its name; each ship's name is centred
  above its marker and moved up a line at a time while it would cover
  another ship's name or a world's (`labelSpot`), a faint line joining a
  name moved up to its marker. Chosen over one label listing them, so
  each name stays by its own marker when one leaves. Held with three
  ships at one world and one of them leaving (`TestStarMapShipLabelsApart`).
- **The Star Map's crew title** ("On <ship> · n awake · m asleep") is cut
  to its column, so a long name no longer runs into the planetside title.
- `ships_travel` now makes three ships, renames the first to the limit and
  adds frames: three at one world, one leaving, two journeys, the header
  at its longest.

### Checks

On 1dea918, logs in the main checkout's `.claude/checks/1dea918/`.

- **`make test`** (`make-test.log`): every package passes (626 tests in
  the game package).
- **`make vmtest-all`** (`vmtest-all.log`): 85 of 85 pass,
  `ships_transfer` among them. Against stage 3's run (931c42c), 78 of the
  84 shared scripts' states are byte for byte identical (`ships_two`,
  `ships_travel` and the grey scripts among them); six (`expedition_opening`,
  `ftl_exposure`, `ftl_journey`, `lives_family`, `lives_ties`, `tutorial`)
  differ only in the wall-clock fields traced before.
- **`make vmtest-check`** (`vmtest-check.log`, `vmhook.go` changed): ok.
- **Soaks and the history dump** not rerun: this stage changes no
  simulation (who is aboard which ship, and two lines' wording; a grey
  ship's name comes from its own seeded source). Stage 3's (931c42c) stand.

### Final checks (the branch before its merge)

On 52e0a75 (stages 2 to 4, the display fixes, dev 40380c0 merged), logs
in the main checkout's `.claude/checks/52e0a75/`.

- **`make test`** (`make-test.log`): every package passes (628 tests in
  the game package).
- **`make vmtest-all`** (`vmtest-all.log`): 85 of 85 pass. Against
  1dea918's run, 77 of the 85 scripts' states are byte for byte identical;
  `ships_travel` moved on purpose (three ships, the rename to the limit,
  six frames); six (`expedition_opening`, `ftl_exposure`, `ftl_journey`,
  `lives_family`, `lives_ties`, `ship_alerts`) differ only in the
  wall-clock fields traced before, and `tutorial` varies run to run on dev
  itself (stage 1's checks).
- **`make vmtest-check`**: `vmhook.go` unchanged since 1dea918, ok there.
- **`make soak`** (`soak.log`): every table line (8 headers, 90 rows) and
  every PASS line identical to dev's latest baseline
  (`.claude/checks/b51bada/soak.log`).
- **History dump** (`history-dump.log`): identical to ed33d1d's.


## Every ship in the one list: design

Written 2026-12-18 against dev 1243356, before any code (decision 9's
follow-up). It answers the seven points the follow-up left open. Each
says whose call it is: **owner** for anything the player would notice or
that closes off taking a ship over later, **build** for the rest.

What the code holds today, and what the design leans on:

- `Campaign.Fleets` is a slice of `Fleet` values: eggs (`Kind`
  "projectile") and faction ships (`Kind` "ship", the greys' scouts,
  warships and motherships, rival expeditions' ships, an observer run's
  expedition), mixed, in the order they were made. Every fleet is
  appended with the next `FleetSeq` and nothing reorders the slice, so
  its order is always the order of the fleets' numbers ("fl12" is 12).
- The daily step walks that slice once, in order, stepping each ship
  (which draws from the day's source) and landing each egg that is due
  (which draws nothing, but founds presences that a later ship's choice
  of site sees). Ships a mothership ordered are built after the walk.
- A fleet's number seeds its own draws (`fleetNum`: a ship's table, a
  lift-off, a mothership's build) and orders the pace's ships; the
  `Encounter`, `Boarding.FleetID` and the game's live landings name a
  fleet by its ID.
- No fleet ship carries the player's faction key ("player"): a race
  run's own fleets are eggs and signals, and an observer run's
  expedition is the faction "expedition".

### 1. A rival's ship is an entry that carries its fleet (build)

**Recommended:** every fleet of kind "ship" moves into `Campaign.Ships`
as an entry whose `Owner` is its presence's faction and which carries
its rival part as `Ship.Fleet` (a `*Fleet`: the presence with its crew,
hold and techs, the day-based flight, the tier, mothership, returning
and boarded marks). `Campaign.Fleets` keeps the eggs alone. The `Fleet`
type stays as the shape of anything flown by days, so the faction rules
keep their code and read `s.Fleet` where they read `&c.Fleets[i]`.

- **The daily step keeps its order** by walking the eggs and the
  fleet-carried ships merged by fleet number, which is exactly today's
  order (above). A test holds that the merged walk is the old one;
  the history dump and the soaks prove it.
- **One accessor for "everything in flight"** (`c.Flights()`, in fleet
  order) serves the readers that care about eggs and ships alike: the
  Star Map's drawing, the scanner's watch, `KnownFleets`, a launcher's
  "already bound there", the history dump's count, the vmtest state.
  The readers that mean ships only walk `c.Ships` and take those with a
  `Fleet`.
- **Removing** a ship (taken, a mothership destroyed, crew gone) removes
  the entry; `RemoveFleet` finds the ID in either list.
- **The player's filter stays the owner:** `ShipsOf(OwnerPlayer)`,
  `ShipAt(OwnerPlayer, …)`, `InTransitOf(OwnerPlayer)`. The game builds
  a ship level only for the player's ships with a deck. A guard refuses
  an entry with a `Fleet` whose owner is the player.

**Alternative:** `Fleets` keeps every ship as now and each gets a light
`Ship` entry that points at it by ID. Nothing in the daily step moves,
but the ship is two records kept in step (owner, place, make), and the
faction rules still treat `Fleets` as where ships are. Rejected: it is
the list the owner asked not to have ("I thought all ships were going
into a generic ship array"), and taking a ship over would have to unpick
two records.

### 2. Two kinds of flight, one per ship (build)

**Recommended:** a ship flies one way at a time. A ship the player
commands has `Transit` (ticks, between two places, stepped by the game
with its rolls and events); a ship a faction flies has its `Fleet`'s
flight (days, with coordinates, gate legs, and a start in open space
when it scattered from a lost mothership), stepped by the daily step.
Never both. Code that needs a ship's position asks `ShipXY`, which reads
whichever the ship has (`Fleet.Pos` at the star time for a faction's).

- **Its place:** for a ship with a `Fleet` the place is derived, not
  stored twice: landed, its `LandedID`; boarded, the encounter it is
  held at; arrived and not landed (a mothership in orbit, a ship docked
  at it, a ship waiting over a loaded site), its `ToID`; under way, none
  (decision 10). `ShipsAt`, `ShipAt` and `ShipLocation` read it through
  one function, so a rival over the player's world is "at" it, and only
  the owner filter keeps it from counting as the player's.
  `Ship.LocationID` stays the place of a ship flown by ticks.
- **Changing hands converts the flight** (point 7): a ship taken is
  boarded and so held still, which makes the conversion a place, not a
  journey half flown.

**Alternative:** one flight type for both. Rejected: a day-based flight
rounds differently from a tick-based one, starts from points that are
not places, and has gate legs the player's journey does not; merging
them would move the daily step's numbers, which this piece must not.

### 3. IDs: each keeps the one it has (build)

**Recommended:** a faction's ship keeps its `fl*` ID as the entry's ID
(`Ship.ID` and `Fleet.ID` the same, checked on load), numbered by
`FleetSeq` as now; the player's ships keep `ship*` and `ShipSeq`. The
two prefixes never meet, so IDs are unique in the one list. Every
reference stays valid untouched: `Encounter.FleetID`, `Boarding.FleetID`,
the presence's ID (`fp*`), a mothership's ships and orders (found by
faction, not ID), the game's live landings, and the seeds drawn from the
number. A ship that changes owner keeps its ID.

**Alternative:** renumber every ship as `ship*`. Rejected: the seeds
drawn from the fleet number would move, and every saved reference would
need a map.

### 4. `Known` stays with the flight (build)

**Recommended:** `Known` ("the player has seen it") stays on `Fleet`,
for eggs and faction ships alike, set where it is set now (in the
scanner's range, met, seen landing or lifting off at a place where one of
the player's ships is). An entry has no `Known` of its own: the player's
ships are always shown, and a derelict adrift (point 6) is known when its
place is. A ship leaving the player's hands later gets a flight that
starts known (they saw it go).

**Alternative:** a `Known` on every entry. It would be a second flag
beside the flight's, kept in step, for no reader that needs it yet.

### 5. A boarded ship's deck is the ship's own (owner: decision 12)

The owner chose the alternative (decision 12): from the moment of
boarding, the deck is the entry's own `Deck`, a ship level saved as
`ship_<id>.json.gz`, not an encounter location. In the owner's words,
"so we are ready for combat" (`ship_combat_plan.md`, decision 2: the
other ship is a real deck throughout, and boarding it walks into the
deck as the fight left it).

What follows from it, and is built here:

- **Boarding builds the entry's deck,** once: the ship's hull by its
  class (the crashed-ship stamp, its plain hull, `looks` "none"), its
  crew and its hold aboard, as today's boarding builds them, on a level
  that belongs to the ship (`Deck` true). The entry is held while the
  player is aboard (`BoardedAt`).
- **Released** (the player leaves without taking it), the ship flies on
  **with its deck**: the level is frozen and saved with the ship, its
  dead stay dead, and meeting it again walks onto the same deck. Its
  crew count is reconciled from the deck as now.
- **Taken** (its crew all dead), the ship is no longer the faction's.
  Today the fleet is removed and its deck stays as a place with its hold
  as loot; with the deck the ship's, removing the entry would take the
  loot with it, so the entry stays, its `Fleet` dropped, and is the
  deck the party loots.
- **Nothing else moves:** the daily step, interception and the answers
  (evade, parley) are as before; only the board answer and what follows
  it change.

**Settled by the owner on 2026-12-18** (decisions 14 to 17: the
recommendation on each), first put to them as open because ship
combat's plan had not settled them:

- **a. Where a held ship is, and what the Star Map shows.** Today the
  player's ship travels (free) to an encounter place two units from
  where the ships met, and the Star Map draws that place and the rival
  by its flight. Recommended: no new place; the rival is held at the
  player's ship's place (the jump's destination, where the encounter
  is answered), drawn there beside it. Alternative: a place of the
  ship's own beside where they met, as today's encounter place.
- **b. How the boarding party gets aboard.** Recommended: beamed down
  onto the deck as onto a world (the party stays the player's colony on
  another level, with remote command, as on a site). Alternative: stage
  4's move between ships ("Move across"), which today makes a person the
  other ship's crew and needs both ships to be the player's.
- **c. What a taken ship is.** Recommended: an entry with no owner
  (`OwnerNone`), held where it was taken, with its deck and its hold as
  loot: a derelict the player made, drawn on the Star Map as a ship
  nobody owns. Alternative: removed once the player leaves its deck, its
  loot with it.
- **d. What the deck holds around the hull.** Today's boarding level is
  a docking deck in open space with the hull beside it. Recommended: the
  hull alone on the ship's level, its breaches to board through.
  Alternative: keep the docking deck as part of the ship's level.

### 6. Derelicts adrift (build; one point the owner's)

Not built here. What a derelict adrift needs to be an entry, so that
`derelicts_corruption_plan.md` stage 3 can add them:

- `Owner` `OwnerNone`, its own ID (`ship*` from `ShipSeq`), no `Fleet`
  and no `Transit`: it goes nowhere and the daily step passes it by.
- `Make` the derelict make it rolled (the derelict plan's makes), plus
  its decay, corruption and story as a derelict part on the entry (a
  `Derelict` struct, as a faction's ship has its `Fleet`), so the level
  is built from the entry.
- A **place to travel to**: journeys run between locations, so a ship
  adrift needs a location of its own (a new kind, as an encounter is),
  and its `LocationID` names it. Being known is that location's.
- Its deck is the entry's own (`Deck`), as a boarded rival's is
  (point 5, decision 12); claiming it is a change of owner (point 7).

**A wreck on a world's surface (owner: decision 13, not an entry):**
It is part of its site's level: generated with the level, so the
campaign does not know of it until someone lands, with no place apart
from the site and no way to fly. It becomes an entry the day stage 5's
repair makes it one (owner the player, its make from the wreck, at that
world). The alternative, every wreck an entry with no owner, gives one
list of "ships at a place" but needs the campaign to know of wrecks no
one has seen, and puts many records into the list that nothing reads
until a repair.

### 7. Changing an entry's owner (build; designed, not built)

Taking over a grey or rival ship, claiming a derelict, or later losing
one of the player's, should be a change of `Owner` on the same entry,
with the same ID. What the change does, by direction:

- **To the player, from a faction** (a boarded ship taken whole): the
  `Fleet` is dropped (its presence ends: the crew were killed, or join
  as people on the deck; its hold is already aboard as loot); the place
  becomes stored, `LocationID` = where it was held; the deck the party
  fought on is already the entry's own (`Deck`, decision 12), and the
  game builds a player ship around that loaded level instead of a new
  one; the
  awake limit and what the deck has (drive, shield, fuel) come from its
  make; one Legends line. The faction's counts (its ships, its
  mothership) follow by themselves, being read off the list by owner.
- **To the player, from nobody** (a derelict claimed): the same without
  a presence to end.
- **From the player to a faction** (a ship lost to boarders, later): the
  ship gets a `Fleet` whose presence is who holds it, a flight starting
  at its place, known; its deck freezes or is dropped.
- **Between factions:** the `Fleet`'s presence changes faction with the
  owner.
- **Invariants** a load checks: a ship with a `Fleet` is not the
  player's; a ship of the player's has no `Fleet`; IDs are unique.

What it needs that this piece leaves: the game building a ship of the
player's from an existing level, and a make for a rival's hull that a
player ship can use (point 1 records the class: scout, freighter,
warship, mothership, saucer).

### What else is settled here (build)

- **Make** of a faction's ship: its class, as the boarding names it
  (the tier's name, "mothership", the saucer for the greys), updated
  when a tier rises at the mothership.
- **Save:** the shape changes (ships with a `fleet` part in `ships`,
  eggs alone in `fleets`), so `CampaignVersion` goes to 4 and older saves
  are refused, as before.
- **Tests,** each with a rival's ship at the same place as the player's:
  the place is not "seen" and no fleet there is made known by it, a
  location-bound quest does not move on, the Ships tab and the dashboard
  list only the player's, `ShipAt` is false for the player with only a
  rival there; the merged walk equals the old order; a save with ships of
  every owner round-trips.

### For the owner

Points 5 and 6 were answered on 2026-12-18 (decisions 12 and 13), and
point 5's a to d the same day (decisions 14 to 17).

## As built (every ship in the one list)

Built 2026-12-18 on `claude/ships-one-list-f8f89d` from dev 1243356.
Commits: 6c85243 (the design), 560053c and 382afce (the owner's decisions
12 to 17), 7ced3bf (factions' ships into the list), e195dbd (a boarded
ship's deck is its own), 9552bfe (a held deck across a save; developer
docs), d727a58 (the boarding party's settlement aboard the deck), then
this section.

### What each kind of ship is now, and where it lives

| Ship | Entry | Owner | ID | Make | Place | Flight | Deck |
|---|---|---|---|---|---|---|---|
| The player's (the colony's ship, a grey player's saucer) | `Campaign.Ships` | `OwnerPlayer` | `ship<n>` (`ShipSeq`) | hull id | `LocationID` | `Transit` (ticks) | its ship level, `ship_<id>.json.gz` |
| A rival expedition's ship (the mirror's) | `Campaign.Ships` with `Fleet` | its faction ("mirror") | `fl<n>` (`FleetSeq`) | its class | from its flight (`ShipPlace`) | `Fleet` (days) | none until boarded |
| The greys' scouts, warships | as above | "greyish" | `fl<n>` | the tier's name, or "saucer" | from its flight | `Fleet` | none until boarded |
| The greys' mothership | as above (`Fleet.Mothership`) | "greyish" | `fl<n>` | "mothership" | its orbit (`ToID`) | `Fleet` | none until boarded |
| An observer run's expedition | as above | "expedition" | `fl<n>` | its class | from its flight | `Fleet` | none |
| A boarded ship, held | as above, `Deck` true | its faction | `fl<n>` | as above | where it is held: the player's ship's place (`Fleet.BoardedAt`) | `Fleet`, held | its own level, `ship_<id>.json.gz`, reached through a location of kind encounter with its ID |
| A boarded ship, taken | `Campaign.Ships`, no `Fleet` | `OwnerNone` | `fl<n>` | as above | `LocationID`, where it was taken | none | as above, loot aboard |
| An egg | `Campaign.Fleets` (not a ship) | — | `fl<n>` | — | — | `Fleet` | — |

- **The daily step** walks the eggs and the ships' fleets merged by fleet
  number (`Flights`), which is the order the one fleet list had: every
  fleet is appended with the next number and nothing reorders either
  list. Ships a mothership orders are still built after the walk.
- **Lookups:** `AddFleet` (a ship to the list, an egg to `Fleets`),
  `FleetByID`, `FactionShips`, `ShipOfFleet`, `RemoveFleet` (from either
  list; a ship's deck location goes with it), `DeckOf`, `DeckShip`,
  `DeckShown`.
- **The owner filter:** everything that reads the player's ships asks by
  owner (`ShipsOf(OwnerPlayer)`, `ShipAt(OwnerPlayer, …)`); the game
  builds a `playerShip` only for the player's. `ShipsAt` is every
  owner's. A load refuses a list that breaks its rules (`checkShips`).
- **Save:** `CampaignVersion` is 4 (ships with a `fleet` part in `ships`,
  eggs alone in `fleets`); a version 3 save is refused.

### The boarded deck (decisions 12, 14 to 17)

What a player sees differently, all on the boarding path:

- **Board:** the ship no longer travels to an encounter place two units
  from where the ships met (a jump of a day). It stays where it is (Star
  Date unchanged) and goes into orbit of the other ship's deck. The
  header reads "in orbit: Grey mothership" as before; the Star Map draws
  no encounter place: the held ship is drawn beside the place, down and
  right of its icon, and its deck is a row of the list, "Grey mothership
  (a ship) — fuel 0 [in orbit]" (was "(encounter) — fuel 0"); the place
  reads "[here]" (was "fuel 3 [established]").
- **The deck:** the hull alone in open space, no docking deck; the party
  beams in at the hull's west end.
- **Back to the world, and to the deck again:** Travel to the place's row
  (or the deck's) changes the orbit at once, no fuel, no days (was a
  jump of a day back).
- **Released** (the player leaves the deck with nobody of theirs aboard):
  the ship goes on with its deck, kept as its level; met and boarded
  again, it is the same deck (its dead stay dead). Was: a new deck each
  time. With someone of the player's still aboard it stays held (was:
  released anyway, the deck left behind as a place).
- **Taken:** the ship stays where it was held with no owner, drawn grey
  beside the place, its deck a row "[taken, no owner]" to loot (was: the
  fleet gone, the encounter place left).
- **Saved and loaded while held:** the ship opens over the world (the
  orbit is not saved, as before); the deck is a row to go back to.

### Choices made in the build (drafts for the owner)

- **How the player goes between the world and a held ship's deck:** the
  deck is a row of the Star Map's list at fuel 0, and Travel to it (or
  back to the place's row) switches the orbit. Decision 15 said the party
  beams down onto the deck as onto a world; this is how the ship comes to
  be over it.
- **The deck is reached through a location.** The game holds every level
  but a ship of the player's by location, so the deck has one: kind
  encounter, its ID the ship's, at the held place's point, never drawn as
  a place. The level is the ship's: `ship_<id>.json.gz`, kept while the
  ship lives, built once. Building a rival ship's deck as a `playerShip`
  would have meant teaching every reader of `wm.ships` that some are not
  the player's.
- **A taken ship is drawn as a grey dart or saucer** by its make.
- **List words** (DRAFT): "a ship" for a deck's kind, "[held beside
  you]", "[taken, no owner]", "[here]"; the status "Beside the <ship>.
  Beam crew aboard, then use To Site."

### What differs from the design, and why

- Point 1 said removing a ship removes its entry; a taken ship now stays
  with no owner (decision 16) and only a ship with no deck is removed.
- Point 2's "held: the encounter it is held at" is now the place where it
  is held (decision 14).
- Point 6's derelict adrift would need a location of its own; a taken
  ship shows the shape (an entry with no owner, a deck reached through a
  location at its place).

### Seams for what comes next

- **Stage 5 (getting a ship):** taking a ship over is now a change of
  owner on an entry that already has a deck and a place: set `Owner` to
  the player, keep `LocationID`, and build a `playerShip` around the
  deck's loaded level (the level is saved as `ship_<id>.json.gz`
  already, as the player's ships' are); the deck's location then goes.
  What it lacks: an awake limit, a drive, a shield and fuel for a
  rival's class (the deck is a crashed-ship stamp), and the game building
  a `playerShip` from an existing level.
- **Derelicts stage 3 (ships adrift):** an adrift ship is an entry with
  `OwnerNone` and no flight, like a taken ship; it needs a place to travel
  to (a location of its own, a new kind, which the deck location can be)
  and its derelict part (make, decay, corruption, story) to build its
  deck from.
- **Ship combat:** the other ship's deck is a real level from the moment
  of boarding and stays with the ship; a fight before a boarding would
  build it the same way.

### Known problems

- A ship wiped for good drops its deck location, but its level file stays
  on disk in the campaign's folder.
- Building the hull-alone deck logs "landing reserve: no plaza fits on
  this level" once (there is no ground to reserve in open space).
- The faction-ship and encounter tests write frozen levels into the
  working folder's `saves/` (as before this piece).

### Tests

- Campaign (`ship_owner_test.go`): a faction's ship is an entry (owner,
  make, ID, place along its flight, removal); a rival's ship at the
  player's place and one alone elsewhere (`ShipAt`, seen landing, a brood
  landing unseen, the scanner watching from the player's ships only); a
  location-bound quest not moved on by a rival's ship; `Flights` in fleet
  order over 120 days of four factions; a save with ships of every owner;
  a load refusing a broken list. `faction_intercept_test.go`: the deck
  held at the destination, released with nobody aboard and not with
  someone, boarded again onto the same deck, taken with no owner; the
  mothership taken with no owner.
- Game (`ship_owner_test.go`): rival ships over the player's world and on
  its colony: the game's ships, the Ships tab, the Star Map's crew, the
  colonies list and the Global Inventory are the player's alone, before
  and after a load. `faction_encounter_test.go`: boarding orbits the
  deck (the hull alone, the party lands aboard, taken stays with no
  owner); released, the deck is kept as the ship's file; a held deck
  across a save and load.
- Changed: `TestDestroyingTheMothershipFreezesTiersAndScatters` passed on
  dev only because its pointer went stale after the in-place filter and
  read the wrong ship (fl3); the ship that scatters (fl2) goes to the
  mothership's site, freed, on dev and here alike; it now checks fl2.
  Tests that counted `c.Ships` as the player's ask `ShipsOf(OwnerPlayer)`.
  `factions_intercept` (vmtest) asserts the new boarding and has a frame
  of the taken ship.

### Checks

Logs in the main checkout's `.claude/checks/`. The `dev` baseline is
`1243356/` (history dump, soak, `vmtest-all`, the three boarding scripts
alone, and a rerun of 11 scripts alone).

- **On d727a58 (final):** history dump (1.4 s) identical to dev's; `make
  soak` (7 min 13 s) every table row and PASS line identical to dev's
  (only the temp folder names differ); `make test` (2 min 34 s) passes in
  full; `make vmtest-all` (3 min 30 s) 85 of 85 pass; `make vmtest-check`
  ok (`vmhook.go` changed).
- **On 7ced3bf** (factions' ships into the list, before the deck): the
  history dump and soak identical to dev's too.
- **vmtest against dev's `vmtest-all`:** 84 of 85 scripts' states are byte
  for byte identical. `factions_intercept` moved, all on the boarding
  path: the day stays 28 (was 29: no jump to an encounter place), so the
  scout fl1 has not landed on sys_28 yet; `location_id` stays sys_26 (was
  enc1), its name and scenario are Scorch Reach's; the deck is `fl2` (was
  enc1) in `loaded`, `viewing`, `crew_at` and `encounter.boarding`;
  `ship_fleets.fl2.boarded` is sys_26; the place's fuel and days read 0
  (were 3 and 1); the site's farm block is absent (the place is not
  loaded); the boarding party's settlement is aboard at the hull's west
  end (x 43, was 12 on the docking deck). Frames that differ with states
  identical (`day_length`, `lives_friction`, `lore_xenos`, `tutorial`
  just over the 0.2% threshold; `expedition_mission`, `lives_family`,
  `lore_ship`, `race_hive`, `ship_stations` also differ between two runs
  of the same code) are the animated stripes of wall-clock noise.
- **The game's log:** across all 85 scripts, one new line, once, in
  `factions_intercept`: "landing reserve: no plaza fits on this level"
  (building the hull-alone deck). No new repeating line.
- **Frames to look at:** `vmtest/out/factions_intercept/final2-all/`
  `0001_contact.png` (unchanged), `0002_mothership.png` (the held
  mothership beside Scorch Reach, the deck's row in orbit),
  `0003_deck.png` (the hull alone, the party aboard), `0004_taken.png`
  (the taken mothership grey beside Scorch Reach, its deck's row
  selected); dev's are under the dev worktree's
  `vmtest/out/factions_intercept/dev-all/`.
