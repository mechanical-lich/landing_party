# Multiple ships plan

Status: plan, first decisions settled (see Decisions), not built. Written
2026-12-02 against dev at 45ea2d4. The figures in "What exists today" come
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

## Out of scope

- Fleet battles and ship weapons.
- Ships for the other races and for rival expeditions beyond what they
  have.
- Trade routes run by ships on their own (`civilizations_plan.md`,
  decision 8, has the player order each route).
