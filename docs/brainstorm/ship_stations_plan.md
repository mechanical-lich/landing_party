# Ship stations plan

Status: plan, first decisions settled (see Decisions), not built. Written
2026-12-02 against dev at 45ea2d4. It gives a design to the art recorded
in `ship_stations_art.md`, whose intent is "parts of the ship that crew
jobs are done at".

## Goal

What the ship does, it does because someone is at a station doing it.
The ship's rooms become departments with their own fixtures and their own
work, and the crew aboard have reasons to be awake.

## What exists today

- **The ship does things with nobody at a post:**
  - **Travel:** chosen on the Star Map. The ship flies itself.
    (`multiple_ships_plan.md`, decision 5, would have a regular-speed
    journey need someone awake.)
  - **Scanning:** a button, after research, for a fuel cost.
  - **Beaming** people and cargo: free and instant, from the hold.
  - **Waking and putting to sleep:** a click on a pod.
- **A few things are already work at a fixture:** the drive's repair (a
  Labourer), the shield's repair (a Crafter), research at a lab (a
  Researcher), meals at a stove (a Cook), the vat (a Farmer), the
  digester (a Refiner).
- **Nine jobs:** labourer, miner, crafter, cook, researcher, guard,
  minder, farmer, refiner. A job opens when its workplace stands, and
  craft stations belong to jobs in data.
- **Twelve awake aboard** at most, on every vessel.
- **Five hulls** as text maps (`data/hulls.json`), each with a start
  room, pod rooms, an engine room and its own extras (a lab, an armoury,
  a cargo bay).
- **Lives already use places:** a meal eaten at a table and free time
  spent at a bench or table give mood; sleep wants a bed.
- **No injuries to treat.** People have health and medkits; there is no
  wound, sickness or treatment.
- **No air.** Breaches are impassable tiles; nothing needs life support.
- **Art drawn, none wired** (`ship_stations_art.md`): 120 stations in 15
  departments (and, since 2026-12-04, a row of guns, munitions stores,
  shipyard pieces and the open cell door), each also in dark, derelict and corrupt looks; a shuttle
  two tiles square; 18 job icons; a draft of which job works where.

## Design

### 1. Three kinds of station

The art is not all one thing. The plan treats it as three:

| Kind | What it is | Rows |
|---|---|---|
| **Working stations** | a person at it makes the ship do something | bridge, computing and transport, cryo and sick bay, engineering and ops, science bay, shuttle bay, engine room, hydroponics, armoury, brig |
| **Living fixtures** | where people eat, rest and spend free time | living, crew quarters, mess hall, rec room |
| **Stores** | hold things | cargo hold, and the lockers and racks in other rows |

### 2. Departments

A room is a department by what stands in it. The player does not zone
rooms. Each hull starts with the stations its make would have, placed in
its map, and the player builds the rest aboard.

Draft of what each department does in play:

| Department | What staffing it does |
|---|---|
| **Bridge** | Helm: regular-speed travel, evading, manoeuvres in a fight. Navigation: shorter or surer journeys. Sensors: scanning and what is known of a ship met. Comms: hailing, parley, trade. Tactical: the guns (`ship_combat_plan.md`). |
| **Engine room, engineering** | Keeps the drive and shield in condition, repairs damage, runs power; on auxiliary power, decides what stays lit. |
| **Cryo** | Waking and putting to sleep done as work at the console; revival of a failed pod's sleeper, sometimes. |
| **Sick bay** | Treats wounds and sickness (decision 5). |
| **Science bay** | Research by kind: specimens, samples, the telescope for surveying systems from afar. |
| **Computing** | Stores what the expedition knows; speeds research and scanning. |
| **Transport** | Beaming as work: an operator at the console, a pad the party stands on. |
| **Shuttle bay** | A shuttle carries people and cargo where the beam cannot reach (decision 8). |
| **Hydroponics** | Farming aboard (`farming_plan.md`): trays, racks, the seed vault. |
| **Armoury** | Stores and issues weapons and armour; the weapons bench. |
| **Brig** | Holds prisoners (decision 7): people in cells; other captives in the science bay's containment. |
| **Cargo hold** | The hold as a room: containers, lift, manifest. |
| **Mess, galley** | Meals cooked and eaten aboard. |
| **Quarters, rec room** | Sleep, belongings and free time. |

### 3. Staffed and unstaffed

- **Mostly a bonus** (decision 2): the ship keeps working at a basic
  level with nobody at a post, and a person there makes it better. A
  short list is essential and does nothing unstaffed: the helm at regular
  speed, the guns, treatment in sick bay.
- **Some versions of a station run themselves** (decision 1): an
  automated version does its work with nobody at it, though not as well
  as the same station with its person. Which stations have such a
  version, and whether it is built, researched or found, is open for the
  build.

### 4. Jobs

**One job per role** (decision 1), as the art's draft has them:

| Job | Stations |
|---|---|
| Pilot | helm, flight engineer's console |
| Captain | captain's chair, viewscreen, duty roster |
| Navigator | navigation table |
| Comms | comms console |
| Sensors | sensor console, probe rack |
| Gunner | tactical console |
| Systems | the computing row |
| Transporter | teleporter pad and console, cargo beam console |
| Cryo tech | cryo console, coolant tank, revival bed |
| Surgeon | diagnostic arch, surgery table, pharmacy cabinet, quarantine tube |
| Scientist | the science bay |
| Engineer | the engine room, power board, damage control, the drive |
| Life support | life support unit, water reclaimer |
| Security | security console, the brig, the armoury |
| Quartermaster | the cargo hold |
| Shuttle pilot | the shuttle, bay control |
| Deckhand | carts, loaders and loads in the shuttle bay and hold |
| Steward | serving counter, pantry, drinks, the mess |

How these sit beside the nine jobs that exist is open for the build: the
Scientist and the Researcher, Security and the Guard, the Steward and the
Cook, the Deckhand and the Labourer look like the same people aboard and
on the ground.

**Bridge crew cover for each other** (decision 1): a Pilot, Navigator,
Comms officer, Sensors officer, Gunner and the Captain can each work any
bridge station, less well than its own officer would. One person alone on
the bridge can navigate, or defend the ship from a minor threat.

There are more posts than people awake. Automated stations and bridge
cover are what let a small crew run a ship, and what make a full crew
better.

A person's stats and traits matter at a station as they do at any work.

### 5. Living fixtures

These hook into what colonist lives already does:

- **Mess hall:** a meal at a table, served from the galley.
- **Rec room:** free time at a place of its own, with a better mood than
  a bench.
- **Crew quarters:** a bed that is someone's, a locker and a keepsake
  shelf. A person with a place of their own is happier.
- **Wash unit, view port, lounge:** small comforts.

They need no new job, and they are the cheapest part of the plan to
build and to feel.

### 6. Looks by state

Every station keeps its place on the sheet and swaps texture:

- **Dark:** on auxiliary power (`expedition_setup_plan.md`, stage 0),
  replacing the struck-out bolt icon used today.
- **Derelict and corrupt:** aboard ships and stations the player finds
  (`derelicts_corruption_plan.md`).

### 7. What else changes

- **Each hull's map** gains its departments and starting stations.
- **Vessels differ more:** the science vessel's science bay, the military
  ship's armoury and tactical console, the transport's cargo hold.
- **The awake limit** may need to rise, or vary by hull, once there is
  more to staff.
- **The tutorial** is on the colony ship and should gain little: perhaps
  one step at the helm or the sensors.
- **Other plans use this:** ship combat (Gunner and Pilot at stations),
  multiple ships (a pilot at regular speed), farming stage 2
  (hydroponics), derelicts (the looks).
- **Saves** break.

## Stages

1. **The sprites wired, and the living fixtures:** every station a
   blueprint with its four looks; mess hall, rec room and quarters
   working with colonist lives; the dark look on auxiliary power; each
   hull's map given its rooms.
2. **Bridge and engine room:** the bridge jobs with cover for each
   other, the Engineer and Life support; the helm, sensors and
   navigation; upkeep and repair as work; air.
3. **Cryo and sick bay:** the Cryo tech and Surgeon; waking as work;
   wounds, sickness and their treatment.
4. **Science bay and computing:** research by kind, surveying.
5. **Transport, shuttle bay and cargo hold.**
6. **Armoury and brig,** with prisoners.

## Decisions (owner, 2026-12-02)

1. **One job per role,** eighteen in the art's draft, with two things
   that make that workable:
   - **some versions of a station can run themselves,** not as well as
     they would be run if manned;
   - **bridge crew can all run each other's stations,** not as well as
     their own. A pilot can use navigation if necessary, or defend the
     ship alone from minor threats.
2. **Staffing is mostly a bonus:** the ship works at a basic level
   unstaffed; a short essential list does nothing unstaffed.
3. **Core stations come with the hull, the rest are built.**
4. **The awake limit is by hull,** tied to its bunks and quarters;
   building quarters raises it.
5. **Wounds and sickness exist.** A fight or accident leaves a wound that
   slows a person until it heals; some worlds, and the growth, cause
   sickness. A Surgeon and a bed heal faster; medkits still work in the
   field.
6. **The ship has air, simply.** A breached room has no air until it is
   patched, and people there are harmed without a suit. Life support
   keeps the rest breathable and can fail. No gas simulation.
7. **Anyone can be taken prisoner:** people, and greys and other
   creatures as captives or specimens. People are held in the brig, then
   questioned, traded back, recruited or released; the quarantine tube
   and containment field hold the rest.
8. **The shuttle reaches where the beam cannot:** on auxiliary power, to
   another body in the same system, or onto a derelict. It lands a party
   and cargo and stays down as a small base.

## Open for the build

- Which stations have an automated version, how one is got, and how much
  worse it is.
- How the eighteen ship jobs sit beside the nine existing jobs, and
  whether a person holds one job aboard and another on the ground.
- How much worse bridge cover is, and whether other departments cover
  for each other the same way.
- The awake limit for each hull.
- **Wounds and sickness** (decision 5) are a new system for everyone,
  not only aboard: what causes each, how they slow a person, how they
  heal untreated. It may deserve a short plan of its own before stage 3.
- **Air** (decision 6): which suits exist, what a breach does to a room's
  fixtures, and how life support fails. The damaged opening's breaches
  and ship combat's hits both become dangerous with it.
- **Prisoners** (decision 7): how someone is downed and not killed, what
  each kind of captive is worth, and what holding them does to
  relationships (`civilizations_plan.md`).
- **The shuttle** (decision 8): a two-tile structure's anchoring and
  blocking has not been tried; and beaming on auxiliary power works
  today, so the opening would have to refuse it for the shuttle to
  matter there.

## Out of scope

- Ship weapons and fights (`ship_combat_plan.md`).
- Crops and trays (`farming_plan.md`, stage 2).
- Stations on a colony's ground, beyond what already exists.
- An AI core or ship's computer as a character.
