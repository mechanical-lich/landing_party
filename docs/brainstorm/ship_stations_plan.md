# Ship stations plan

Status: plan, first decisions settled (see Decisions); stage 1 built (see "As built (stage 1)"); stage 2a built (see "As built (stage 2a)"). Written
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
  short list is essential and does nothing unstaffed: the guns and
  treatment in sick bay. (The helm at regular speed was on it until
  2026-12-20: the computer flies, and a Pilot flies faster; decision 2.)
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
2. **Bridge and engine room,** in two parts (decision 9):
   - **2a, the bridge and the Engineer:** the Pilot, Navigator, Sensors
     officer and Engineer; the helm, navigation and sensors; bridge
     cover; upkeep of the drive and shield as work; the awake limit by
     beds. Designed below ("Stage 2a: design"); built (see "As built
     (stage 2a)").
   - **2b, air and Life support:** a breached room without air, the harm,
     life support and its failing, the Life support job. Not designed.
     The enviro-outfit question it waited on is decided (below): the
     outfit stowed is built first.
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
   (2026-12-20: the helm at regular speed is off that list. The owner:
   "I think the pilot is intended to make it faster at regular speed,
   but with no pilot the ship's computer handles it." Draft: a Pilot at
   the helm brings a regular-speed journey from four times an FTL hop's
   days to three. `multiple_ships_plan.md`, decision 27.)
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

## Decisions on stage 2 (owner, 2026-12-20)

The coordinating session put eight points on stage 2, each with a
recommendation. The helm was answered in the owner's words (decision 2's
note); the other seven by the owner asking "What are the recommendations?",
reading them, and answering "As recommended". So 9 to 15 are the owner's
by approving recommendations, not their own wording.

9. **Stage 2 is split:** 2a the bridge and the Engineer, 2b air and Life
   support. Air is as much work as the rest together, makes every breach
   dangerous (the damaged opening, derelicts, gantry yards), and harms
   nobody until the enviro outfit is settled.
10. **Four jobs arrive in 2a:** Pilot, Navigator, Sensors and Engineer,
    each with something to act on today. Comms waits for hailing and
    trade, the Gunner for ship combat, the Captain for a decision on what
    a captain does, Life support for 2b. This stages decision 1's
    eighteen jobs; it does not drop any.
11. **One job per person.** A ship job opens when its station stands on
    the ship the person is aboard; on the ground, with no station of
    theirs, they do general labour.
12. **What a staffed station does:** the helm as decision 2's note (a
    Pilot: three times an FTL hop's days at regular speed, not four);
    navigation, about 15% less fuel on any journey; sensors, a scan about
    25% cheaper and more known of a ship met (its crew and hold) in the
    Contact popup. All drafts.
13. **Cover is half effect.** A bridge officer at another's bridge
    station gives half its bonus. The Engineer and Life support cover
    each other the same way. No other pairs.
14. **Upkeep is light.** The drive's and the shield's condition drifts
    down with travel; an Engineer keeps it up unordered; with none it
    settles at a floor (somewhat slower travel, a weaker shield) and
    never strands the ship.
15. **The awake limit is the beds aboard,** never less than the twelve
    every ship has today; building quarters raises it (decision 4).

### Stage 2a: design (built: see "As built (stage 2a)")

- **Stations.** The helm, the navigation table and the sensor console
  are bridge stations; the engine room's are the Engineer's (the power
  board, damage control, the drive). Each hull starts with its core
  stations where its map has a bridge and an engine room (decision 3:
  core stations come with the hull); every hull has a helm today.
- **A station is staffed** while someone whose job is its own, or who is
  covering, stands at it on shift. What it gives is counted by the share
  of the time it is staffed: over a journey for the helm and navigation,
  at the moment of a scan or a meeting for sensors.
- **The four jobs** are ordinary jobs: they open when their station
  stands on the ship the person is aboard, people take them by their
  stats and traits as they take any job, and the player can set them.
  Draft leanings: Pilot by Dexterity, Navigator and Sensors by
  Intelligence, Engineer by Intelligence and Constitution.
- **The helm:** nobody there, the computer flies as today. A Pilot there
  for the journey: three times an FTL hop's days. FTL is unchanged, and
  flown asleep.
- **Navigation:** staffed over a journey, about 15% less fuel, in either
  mode. For an FTL hop the Navigator plots it before the crew sleep:
  staffed when the journey begins is enough.
- **Sensors:** staffed when Scan is pressed, the scan costs about 25%
  less; staffed when a ship is met, the Contact popup also tells its
  crew and what it carries.
- **Cover** (decision 13): any of the Pilot, Navigator and Sensors
  officer at another's bridge station gives half. One person alone on the
  bridge gives one station's half or their own station's whole, not all
  three.
- **Upkeep** (decision 14): the drive and the shield each have a
  condition. The shield's already wears with FTL (`ftl_travel_plan.md`)
  and is repaired by a Crafter; that repair becomes the Engineer's, done
  unordered. The drive gains a condition that drifts down with days
  under way; below a mark, journeys take somewhat longer, never
  impossible. An Engineer at the engine room's stations holds both up.
  Numbers are drafts for the build.
- **The awake limit** (decision 15): the count of beds aboard, twelve at
  least. Today's hulls have 4 to 8 beds, so every ship stays at twelve
  until quarters are built. A claimed or launched ship counts its beds
  the same way.
- **Each ship for itself.** Stations, jobs, upkeep and the awake limit
  are per ship. A ship out of sight with a Pilot aboard gets the Pilot's
  days; its report says so when a route's leg is faster for it.
- **The tutorial and the opening** are unchanged: with nobody at the
  helm the computer flies.
- **Rivals and the soaks.** Rival and grey ships fly by the daily step
  and have no stations; nothing here applies to them. A directed colony
  does not staff a ship. The soaks and the history dump should not move.

### Open for the owner

- **The enviro outfit: decided 2026-12-20.** Every colonist starts in
  the full enviro outfit and any one piece resists vacuum and radiation,
  so a breach blocks nobody and air (2b) would harm nobody. Three options
  were put to the owner (leave it; need the full set; crews wake in
  uniform with the outfit stowed), with the coordinating session
  recommending the third. The owner: "Go with the third option, outfit
  stowed". So this is the owner's by picking an option, not their own
  wording of it: **crews wake in uniform, with the enviro outfit stowed.**
  Not decided by that answer, and still the owner's (noted by the
  coordinating session): where the outfit is stowed and how a person
  comes to put it on; whether one piece still protects (on radiation the
  owner said earlier that one piece stays enough "for now"); what the
  damaged opening and the tutorial do about their breaches; and whether
  rival crews, printed colonists and people on the ground start the same
  way. Not built; it needs a design note first. 2b no longer waits on
  the question, only on that build and its own design.
- **What a Captain does.** Not decided. An idea from the owner,
  2026-12-20, as a thought and not yet a decision: "I wonder if a captain
  could also be used to optionally offload some of the player's need to
  assign jobs, tasks, handle emergencies, etc. May be useful when
  multiple ships are involved. How good they are at it could be based on
  a skill level or stat." From the coordinating session, not the owner:
  the settlement director already runs a colony by rungs, and the
  playable races have it "in assist" with groups the player switches on
  and off (`playable_races_plan.md`), so a Captain could be that, aboard
  one ship, with the Captain's stat setting how quickly or how well it
  acts. To design before it is built.

  The coordinating session then asked three things, and the owner
  answered the same day in their own words:
  - Which stat or skill it runs on: "I think a mixture of stats.
    Charisma can help improve crew moral, intelligence improves decision
    making, perception helps them notice things sooner."
  - What happens when the Captain is asleep, hurt or dead (and whether a
    bridge officer covers at half): "For V1, if the captain is asleep the
    ship should function like it does without one. But emergencies could
    trigger waking them. Ideally the ship shouldn't need so much
    intervention that a captain sleeping puts it in disarray unless
    there's an emergency or everyone is incompetent." Cover by a bridge
    officer was not answered.
  - Whether the Captain's orders show in the log: "Yes they should."
  - When: "Let's make it its own note that we do after ship combat."

  Found by the coordinating session (`internal/lives/lives.go`,
  `validStat`): people have four stats today, Str, Dex, Int and Con.
  There is no Charisma and no Perception, so the Captain's note must say
  whether they become new stats for everyone, traits, or something the
  existing stats and traits stand in for.

## Decisions on stage 2a as built (owner, 2026-12-20)

The build session ended its report with seven questions, the first five
with a recommendation. The coordinating session put them to the owner in
a table, agreeing with 1 to 5. The owner: "Take the session
recommendations for the ship station 2a questions." So 16 to 20 are the
owner's by approving the build session's recommendations, not their own
wording.

16. **The opening's first crew choose other jobs** (Guard and Farmer
    where they chose Farmer and Labourer), because the Crafter no longer
    opens aboard a ship with no bench: accepted. The Crafter does not
    keep the shield's repair.
17. **The Engineer is taken up by choice** only once the drive is below
    70 or the shield is failing, as built.
18. **The Engineer mends the shield for free,** 5 points a day, and the
    Repair Shield order that costs materials stays as the faster repair.
19. **Docked, nobody becomes Navigator or Sensors by choice;** the player
    sets one for a scan or a plotted hop.
20. **No automated stations now.** A researched autopilot or nav computer
    may come in a later stage.

Two of the seven had no recommendation to take, and the owner answered
them in their own words the same day:

21. **The tutorial's job help page names the four ship jobs,** in a pass
    of its own. The owner: "Yes, but we'll do this as a separate pass on
    the tutorial."
22. **The bridge stays behind rubble.** The owner: "Keep it rubbled so
    players have to clear the rubble to get started." (The coordinating
    session had suggested opening it.)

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

## As built (stage 1)

Built 2026-12-12 on `claude/ship-stations-1-87fe31` from dev 5921f88 (dev
a8a129a merged in). Developer docs: `the_ship.md` "Ship stations",
`lives.md` "The ship's living fixtures", `buildings.md`, `vmtest.md`;
player docs: `buildings.md` "Ship stations", `star_map.md`. Every number
and line is DRAFT.

### What was built

- **126 blueprints** (`data/blueprints/structures/ship_stations.json`):
  every cell of `ship_stations.png` except the suit rack (already
  `suit_rack`) and the open cell door (a look of the cell door, not a
  blueprint). Each has a `ShipStation` component (`Department`,
  `AuxDark`), is inspectable (Department, Look, "Dark on auxiliary power"
  in the inspector) and does nothing else. The bunk, crew bed and
  captain's bed are beds.
- **Four looks by sheet swap** (section 6): `ship_stations_dark`,
  `_derelict`, `_corrupt` in `data/assets.json`; a station's
  `Appearance.Resource` is its look, the mechanism the strange person's
  corrupted robot already used. A vmtest `debug look` sets them; nothing in
  play makes a ship derelict or corrupt yet.
- **The dark look on auxiliary power**: a station marked `AuxDark` is drawn
  from the dark sheet while the drive is down (a draw-time hook,
  `world.EntityResource`) and gets no struck-out bolt. Pods, the research
  lab and the powered workstations keep the icon.
- **The living fixtures** in colonist lives (section 5), no new job: mess
  hall, rec room, crew quarters (beds owned), small comforts. Numbers
  below.
- **Each hull's rooms** (decision 3): departments with their core stations
  in `data/hulls.json`; rooms named by their stations (the hover panel's
  Room, vmtest `view_room`), computed, not stored.
- **Built aboard**: every station but the guns and the shipyard pieces in
  `build.json`, `ship_only`, in twelve Build menu categories shown only
  aboard (a doctrine menu category with `"aboard": true`).

### Each hull's departments

| Hull | Departments and core stations |
|---|---|
| Colony ship | bridge (helm, captain's chair, navigation table, comms, sensors, viewscreen), cryo (cryo console in the crew's pod room), engine room (engine console, power board, life support), sick bay (diagnostic arch, surgery table, pharmacy cabinet), hydroponics (hydro console, two grow racks), mess (galley unit, ship's range: no tables) |
| Science vessel | science bay (the lab, microscope bench, sample fridge, telescope, holo globe), bridge (helm, sensors, viewscreen, comms, navigation), computing (computer terminal, databank core), sick bay, engine room (engine console, power board), mess hall (galley, range, two mess tables, two bench seats) |
| Military ship | bridge (as the science vessel's, plus the tactical console), armoury (the four racks, gun rack, armour stand, weapons bench), crew quarters (the start room: two clothes lockers and two keepsake shelves by the lower bunks), engine room, mess hall |
| Exploration ship | bridge, mess hall (galley, range, two tables), science bay (telescope, microscope, sample fridge), sick bay, engine room |
| Transport | bridge, mess hall, cargo hold (the bay: manifest terminal, cargo lift, four shipping containers, a teleporter console and pad), engine room |

Every new room is behind rubble (the owner, 2026-12-12). The start room,
pod rooms, engine room and extras, their doorways among them, are as they
were.

### Numbers (all DRAFT)

| What | Number |
|---|---|
| Ate in the mess (`ate_in_mess`) | +3 for a day, on top of Ate at a table (+5): a mess table or long table with a galley fixture within 6 |
| Free time in the rec room (`rec_room`) | +3 for a day, on top of Had free time (+5); a rec seat chosen over a nearer seat less than 10 tiles nearer |
| A place of their own (`own_quarters`) | +6 for a day: waking in one's own bed with a locker and a keepsake within 2 |
| Small comforts (`small_comforts`) | +2 for a day: a wash unit within 4 of the bed, or free time in a lounge chair or within 4 of a view port |
| Costs | console 3 metal, 1 crystal, 1 circuits, 20 work; machine 4 metal, 1 machine parts, 25; heavy 6 metal, 2 crystal, 1 machine parts, 1 circuits, 40; furniture 2 metal, 8; beds and soft seats 1 metal, 1 cloth, 6 (the owner accepted these, with stations counting as ship machinery, 2026-12-12) |

New strings (DRAFT): the 126 names and descriptions (one line per
department, or the fixture's use for the living fixtures); the four mood
labels above; inspector lines "Whose: <name>", "Department: <d>", "Look:
<l>", "Dark on auxiliary power"; Build menu labels Bridge, Computing &
Transport, Cryo & Sick Bay, Engineering, Science Bay, Shuttle Bay,
Hydroponics, Cargo Hold, Armoury & Brig, Crew Quarters, Mess Hall, Rec
Room; department names Bridge, Computing, Transport, Cryo, Sick bay,
Engine room, Science bay, Shuttle bay, Hydroponics, Cargo hold, Armoury,
Brig, Crew quarters, Mess hall, Rec room, Gunnery, Shipyard.

### Bed ownership

A bed is the first person's to sleep a cycle in it who has no other bed on
that level. Others pass it over while a bed of their own or a free one is
left (so nobody sleeps on the floor who did not before); when its owner is
not on the level (dead, in a pod, beamed down) it is free and the next
sleeper may take it. Treatment beds are nobody's; robots and rival camps
never own beds. It builds on how beds were already claimed (a person's
known bed, beds being slept in or walked to).

### What differs from the plan, and why

- **Engineering and the engine room are one department** ("Engine room")
  in the room names; the Build menu keeps an Engineering category holding
  both art rows.
- **The colony's mess has no tables.** Before free time passed over seats
  it cannot reach (below), tables on the colony ship pulled walkers across
  the crowded start room from day one and the `materials` script's clicks
  and hauls jammed. The tables are built (the owner kept the table as
  suggested, 2026-12-12).
- **Free time passes over seats it cannot reach** (the owner, 2026-12-12):
  a seat with no path, or whose path crosses a solid tile (the path search
  lets a route run through rubble at a cost), is added to the person's
  `SeatsOut` until bedtime and the next seat is tried, or none
  (`TestFreeTimeSkipsUnreachableSeat`).
- **The colony ship keeps its old random draws.** Its old grid is the
  hull's `core`; the flanks hash their tile variants and wall damage, so
  the ship builds and leaves the shared random source exactly as before.
  Without that, every seeded run after the ship's build moved, and a
  rival's forty-day survival test lost one of four.
- **Made parts in the costs**: ship stations count as the ship's own
  machinery under materials stage 4's rule (the owner, 2026-12-12;
  `shipMachinery` in `materials4_test.go`).
- **Stores do not store.** The cargo hold row, lockers and racks are
  fixtures only; storage would change hauling and the soaks.
- **The ship's range does not cook**: a range aboard would open the Cook's
  job on ships that never had one.
- **Not wired**: the shuttle (64x64; two-tile anchoring untried), the open
  cell door (a look for a cell door that opens, stage 6). The guns,
  munitions stores and shipyard pieces are blueprints, not buildable.

### Art

Every cell of all four sheets is filled and lines up with the normal
look (each cell's drawn area within 2 px across looks; checked by a script,
not in the repo). No problems found.

### Known problems

- A starving person still carries food to a table first: after vmtest's
  `debug hungry` on the military ship the crew was gone within 250 ticks.
  The new script uses `debug hungry soft`. Not looked into further.
- Two workers dropping off at the hold in the colony's one-tile corridor
  between the bunks can swap places for up to 600 turns (the existing
  `maxDropOffTicks` give-up). Seen while the colony mess had tables; not
  changed.
- A derelict or corrupt station aboard while the drive is down keeps the
  no-power icon (only the normal look is swapped to dark).

### Checks (2026-12-12, after merging dev a8a129a and the owner's answers)

- `make test`: passes (1m35s). `make vmtest-check`: ok.
- `make vmtest-all`: 75 of 75 pass (2m44s), the tutorial among them with no
  script change; new script `ship_stations`. Frames that moved against dev
  are all aboard the ship: the wider colony hull and the other hulls' new
  rooms in view, and the Build tab's twelve aboard categories. Frames on
  sites and the Star Map match.
- `make soak` against dev (both pass, about 7.5 min each): observer,
  expedition, autonz and greyish tables identical; seed 6 moved slightly in
  three (hive: biomass 59 to 68, chops 178 to 180, hauls 114 to 115;
  hive run: biomass 50 to 52; autonz run: biomass 28 to 25). Every other
  row is identical; the cause was not traced (no rival has a life, so most
  likely the shared random source by way of the player's ship).


## As built (stage 2a)

Built 2026-12-20 on `claude/ship-stations-2a-bf9ccc` from dev 6d40066.
Commits: 6ee6056 (fields and tuning nothing reads, save version 12: proved
identical to the baseline), fd6e412 (the jobs, the posts and their
effects), ed84fea (an FTL hop's navigation plotted before the crew
sleep), then this section. Developer docs: `the_ship.md` "The bridge and
the Engineer", `campaign.md` "The transit shield", `lives.md` (jobs),
`vmtest.md`; player docs: `colonists.md` "The ship's jobs", `star_map.md`
(regular speed, the shield, the drive). Every number and line is DRAFT.

### What was built

- **Four post jobs** in `data/lives.json` (decision 10): Pilot (the helm
  and the flight engineer's console), Navigator (the navigation table),
  Sensors (the sensor console and the probe rack), Engineer (the engine
  room's machines, the power board, damage control and the FTL drive; and
  the transit shield's repair). A job's `posts` are its workplaces, so it
  opens where one stands: aboard, never on the ground (decision 11).
  `workerai/posts.go`, `game/ship_posts.go`.
- **Taken as jobs are,** by stat and traits, but only while the game says
  the post wants someone and the person can reach one of its posts
  without digging. The bridge wants people while the ship is under way or
  has a route (the helm at regular speed only); the engine room once the
  drive has worn to where journeys slow, or the shield is failing; an
  Engineer keeps the job while either is below full. The player can set
  any of them at any time; set, the job holds on the ground (they labour
  there) and comes back aboard.
- **Staffed** while one of the job stands beside one of its posts on
  shift, with nothing else in hand: looked at every 10 ticks, so each
  effect counts the share of the time staffed.
- **The helm** (decision 2's note, decision 12): a regular-speed journey
  advances 4/3 of a tick a tick while a Pilot stands at the helm, so a
  Pilot there the whole way makes it three times an FTL hop's days, not
  four. Nobody there: exactly as before (the journey's ticks count one a
  tick). FTL unchanged.
- **Navigation:** 15% less fuel. An FTL hop: the table staffed as it
  leaves, or within a day before (the plot holds while the crew go to
  their pods; the hop spends it). Regular speed: by the share of the way
  staffed, given back to the hold on arrival.
- **Sensors:** a scan 25% cheaper with the console staffed as Scan is
  pressed (the button shows the cut); a ship met on arrival with the
  console staffed: the Contact popup adds the ship's crew, and with a
  Sensors officer (not cover) what its hold carries.
- **Cover** (decision 13): a bridge officer whose own post is staffed by
  another of their job, or out of reach, stands at a bridge post nobody
  staffs, for half its bonus. A person stands at one post, so one person
  alone on the bridge gives one station's half or their own's whole.
- **Upkeep** (decision 14): the drive has a condition (`Ship.DriveWear`)
  that drifts down a point a day under way and settles at 50; below 70 a
  journey runs longer, up to a fifth longer at 50; never stranded. An
  Engineer at the engine room's stations restores 3 points a day (one
  there the whole day holds a ship under way and recovers it docked), and
  mends the shield 5 points a day up to full, unasked. An FTL hop's wear
  stops at the shield's failing line (25): worn at its worst, never failing
  by wear alone. The Repair Shield order (+25 for its materials) is the
  Engineer's now; the shield is no longer a Crafter workplace.
- **The awake limit** (decision 15): the beds aboard (not treatment beds),
  never fewer than twelve; building bunks raises it. A claimed, launched or
  made ship's floor is twelve or the people already aboard.
- **Each ship for itself:** posts, staffing, the drive and the limit are
  the ship's. A ship out of sight steps its people as before, so a Pilot
  aboard flies it faster, and its log says so on arrival ("A Pilot at the
  helm: 2.1 days sooner.").
- **What the player sees:** the drive's condition on the Ships tab row
  ("drive 59") and in the dashboard header ("Drive: 59") while worn; the
  travel window's regular line with a Pilot aboard ("24 days (18 with a
  Pilot)") and its FTL fuel after navigation; the log's lines on leaving
  and arriving; the stations' descriptions.
- **Save version 12:** a ship's `drive_wear`, `shield_mend`, `nav_plot`,
  `nav_plot_at`; a journey's `carry`, `gained`, `lost`, `elapsed`, `nav`;
  an encounter's `sensed`. Version 11 saves are refused.

### Numbers (all DRAFT; `generation.json` `travel.stations` unless said)

| What | Number |
|---|---|
| Regular-speed days with a Pilot at the helm the whole way (`pilot_days_mult`) | 3 times an FTL hop's (4 with nobody: `regular_days_mult`, as before) |
| Cover (`cover_share`) | half the bonus: the helm 3.5 times an FTL hop's days; navigation 7.5%; a scan 12.5% off; at a meeting the crew only |
| Navigation (`nav_fuel_cut`) | 15% of the fuel |
| An FTL plot holds (`nav_plot_days`) | 1 day before the hop |
| Sensors (`sensors_scan_cut`) | 25% off a scan: 40, 25, 15 fuel become 30, 19, 11 (cover 35, 22, 13) |
| Drive drift (`drive_drift_per_day`) | 1 point a day under way (not a gate jump) |
| Engineer on the drive (`engineer_per_day`) | 3 points a day staffed the whole day |
| Drive floor (`drive_floor`) | 50 |
| Journeys slow below (`drive_mark`) | 70; at the floor a fifth longer (`drive_slow_at_floor` 0.2), in proportion between |
| Shield wear stops at (`shield_floor`) | 25 (the failing line) |
| Engineer on the shield (`shield_per_day`) | 5 points a day staffed the whole day, up to full |
| Awake limit floor (`min_awake`) | 12 |
| Looked at every (`sample_ticks`) | 10 ticks |
| A wanted post with nobody in it, in a person's choice of job (`workerai.ChooseJob`) | +6 (as six queued tasks) +5 (nobody in the job) |
| Shifts (`data/lives.json`) | Pilot, Navigator, Sensors 6 to 18 and a night shift 18 to 6 (half each, as the guard); Engineer 8 to 18 |
| Stats and traits | Pilot Dex, quick hands, tireless; Navigator Int, sharp, diligent; Sensors Int, sharp, loner; Engineer Int, hardy, diligent (the design's "Int and Con": one stat a job, Con through hardy) |
| The Engineer taken up | the drive below 70 or the shield failing; kept while the drive or the shield is below full |
| A log line on arrival | when the helm gained, or the drive lost, a tenth of a day or more |

### New strings (DRAFT)

- Jobs: "Pilot", "Navigator", "Sensors", "Engineer" and their
  descriptions in `data/lives.json`.
- Stations' descriptions (`ship_stations.json`): the helm ("The Pilot's
  post: a journey at regular speed goes faster with a Pilot here. With
  nobody here the ship's computer flies."), the flight engineer's
  console, the navigation table, the sensor console, the probe rack and
  the ten engine room posts ("An Engineer's post: an Engineer here keeps
  the drive in condition.").
- The ship's log: "Plotted at the navigation table: N fuel saved.",
  "Navigation saved N fuel on the way.", "A Pilot at the helm: X days
  sooner.", "The worn drive: X days later."
- Contact popup: "Sensors: a crew of N." and " In the hold: 7 fuel, 3
  metal." or " The hold is empty."
- "Drive: N" (dashboard header), "drive N" (Ships tab row), " (N with a
  Pilot)" (the travel window's regular line).
- Player docs: `colonists.md` "The ship's jobs", the awake limit line;
  `star_map.md` the Pilot and Navigator, the shield's floor and the
  Engineer, the drive.

### Choices on open points

- **Automated stations:** none built. The unstaffed ship is the automated
  version (the computer flies, navigation and sensors as before). A
  researched autopilot or nav computer giving part of the bonus could come
  later; nothing needs it now.
- **How bad cover is:** half, as decision 13. At a meeting, half is the
  crew without the hold.
- **The awake limit for each hull:** decision 15 as written: twelve on
  every hull today (4 to 8 beds); the thirteenth bed aboard raises it.
- **How the jobs sit beside the nine:** separate jobs; a person holds one.
  The Engineer takes over the shield's repair from the Crafter (the plan's
  design); nothing else moved.
- **When people take a post** (not in the design): only while it wants
  someone and is in reach. Docked, nobody becomes a Navigator or Sensors
  officer by choice; the player sets one for a scan or a plotted hop.

### What differs from the design, and why

- **The shield's repair "done unordered"** is a slow free mending by the
  Engineer at the engine room (5 a day), and the Repair Shield order (+25
  for 2 metal, 2 machine parts, 1 circuit) is the Engineer's. A first
  build had the Engineer queue the order unasked: in the tutorial's awake
  hop it spent the metal the player had packed for the landing
  (`TestTutorialWalkthroughAwakeHop`: "cargo did not survive the jump").
- **People take a post only while it is wanted** (the design: "as they
  take any job"). With a post always open to choice, a Dex or Int person
  aboard took the helm or the table with nothing to do there and left
  their work, and the tutorial's ship (every hull has a helm) would play
  differently. Wanted: the journey for the bridge, a worn drive for the
  engine room.
- **The Engineer is taken up late:** only once the drive slows journeys
  (below 70, some 30 days under way) or the shield is failing, so the
  tutorial and the opening (whose shield starts at 45 to 80) never draw
  one; an Engineer, once there, keeps everything at full.
- **An FTL hop's navigation holds for a day** (the design: "staffed when
  the journey begins is enough"): staffed at the moment of the jump means
  the Navigator rides the hop awake; a day's plot lets them go to their
  pod with the others.
- **The shield's floor applies always:** wear stops at 25 with or without
  an Engineer (the design: "with none it settles at a floor"); damage still
  takes it lower.
- **The drive keeps a condition only while it runs:** not on the damaged
  opening's auxiliary power, not on a launched ship with no drive built. So
  the opening's regular-speed trip is as before.
- **Life support's pairing with the Engineer** (decision 13) is 2b's and
  not built.
- **The Pilot's stats do not nudge the helm** (a coordinating draft in
  `multiple_ships_plan.md` decision 27): a Pilot is a Pilot.

### Not built

- Comms, Gunner, Captain, Life support (decision 10, 2b).
- Air and anything about the enviro outfit (2b).
- The job icons (`assets/interface/icons.png` row y = 64: pilot (0),
  navigator (32), sensors (64), engineer (144)) are drawn but not used: no
  job has an icon in the game yet.
- A tutorial step at the helm (the plan's section 7 "perhaps one step"):
  the tutorial is unchanged.
- The tutorial's help page listing the jobs (`data/tutorial.json`, the
  "Everyone holds one job" body) does not name the four; the player docs
  do.

### Known problems

- **Every hull's bridge is behind rubble** (stage 1; kept by the owner,
  decision 22, so this is how a ship starts and not a fault), so on a new ship
  nobody can reach the helm, the table or the console until a Labourer
  digs the doorway: the jobs are open but nobody takes them (out of
  reach), and a player-set Pilot passes the helm over and stands in at
  nothing. The engine room is open from the start room on every hull.
- **Two Pilots may share a shift** (the night shift is half by a name
  hash): the second stands in at another bridge station instead of
  covering the other half of the day.
- **The staffing look is not saved:** for the first 10 ticks after a
  load nobody counts as at a post.
- vmtest's `debug arrive` runs the journey's ticks without the posts'
  looks or the upkeep: the helm's last staffing counts to the end.
- A Pilot by choice gives the job up at the next rethink after arriving
  (dawn); a player-set one keeps it.

### Art needed

None for this stage. Stand-ins: the stations are stage 1's. The four job
icons are drawn and unused (above).

### Tests

- `internal/game/ship_posts_test.go`: the jobs open aboard and are
  nobody's dislike; nobody a Pilot docked, one taken up under way at
  regular speed who stands at the helm, the journey at 4/3 a tick, the
  log's line on arrival; a Navigator with the table out of reach stands in
  at the helm at half and staffs nothing else; the rates (Pilot, cover, a
  worn drive, both; unstaffed is one a tick); navigation's fuel (regular
  given back by share; an FTL plot within a day, spent, stale after two);
  the scan's cut and the Contact line (none, cover, full); upkeep (drift
  to 70 in 30 days, the floor at 90, a fifth slower, an Engineer's 2 a
  day net under way and the shield mended; no condition with the drive
  down; who takes and keeps the job); the shield's floor; the awake limit
  by beds.
- `internal/workerai/posts_test.go`: a post job off the ship (held if
  set, labouring; given up if chosen); one person staffs one post.
- Changed: `ships_transfer_test.go` (the awake limit: the beds now set
  it, so the test takes the second ship's beds away).
- vmtest `ship_posts` (new, seed 914), frames in
  `vmtest/out/ship_posts/<commit>/`: `0001_docked_nobody_at_posts`,
  `0002_pilot_at_helm`, `0003_crew_pilot`, `0004_engineer_at_post`,
  `0005_ships_drive_worn`, `0006_arrived_log`, `0007_travel_modal_pilot`.
  State `posts` (absent until someone holds a post job or the drive
  wears); `debug drive wear <n>`, `debug journey regular|ftl [id]`.

### Checks

On ed84fea (the code; this section is docs only), logs in the main
checkout's `.claude/checks/ed84fea/`; the baseline is b33978b's. The first
commit's own checks are in `.claude/checks/6ee6056/`. (A partial
`make-test.log` in `.claude/checks/fd6e412/` was stopped when ed84fea
superseded it; it says so.)

- **6ee6056 proved identical:** `make test` passes (8 min 23 s, the
  machine shared with a dev soak), `make vmtest-all` 100 of 100 (7 min
  49 s), the history dump identical to the baseline's, `make soak` (16 min
  32 s) every table row and PASS line identical to the baseline's.
- **`make test`** (5 min 23 s): every package passes (704 tests in the
  game package, 183 in the campaign package).
- **`make vmtest-all`** (5 min 33 s): 101 of 101 pass, `ship_posts` and the
  tutorial among them with no script change. **`make vmtest-check`**
  (`vmhook.go` changed): ok.
- **vmtest states against 6ee6056's run:** 34 scripts byte for byte
  identical. The 66 others differ for two reasons only. (1) The Crafter no
  longer opens aboard a ship with no bench (the shield's repair is the
  Engineer's), so people aboard choose other jobs (crafter to miner,
  labourer or farmer), and what follows from it: tasks, places, moods,
  ties, messages, the vat tended, the ground's job counts after landing.
  (2) The unit panel's job buttons list the four post jobs aboard; and a
  `posts` block (the drive's condition) appears after FTL hops
  (`ftl_journey`, `ftl_exposure`, `ships_route`, `ships_travel`, the
  tutorial: 77 at the lowest, above the mark). No journey's length
  changed in any script and nobody took a post job outside `ship_posts`.
  The tutorial differs only in (2). The damaged opening (`expedition_opening`)
  differs in (1): its first crew choose guard and farmer where they chose
  farmer and labourer, and the script plays through.
- **History dump** (3 s): identical to the baseline's.
- **`make soak`** (16 min 49 s, beside other sessions' work): every table
  row and PASS line identical to the baseline's. No soak has a player's
  ship with people aboard; a directed colony has no posts.
- **The game's log** from the `ship_posts` run: no new repeating line.
