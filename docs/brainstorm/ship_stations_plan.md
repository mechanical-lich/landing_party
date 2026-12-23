# Ship stations plan

Status (corrected 2026-12-23): stages 1 and 2a built (see "As built (stage
1)" and "As built (stage 2a)"); of stage 2b (see "Decisions on stage 2b"),
build stages 1 and 2 built (see "As built (stage 2b, build stage 1: air in
breached rooms)" and "As built (stage 2b, build stage 2: life support and
its job)"), build stage 3 (failing, the reserve, the emergency suit-up) not.
Also built: rival ships sealed, airlocks as chambers, and people working the
airlock, stage 1 (see "As built (decision 36: rival ships start sealed)" to
"As built (people work the airlock, stage 1: through the airlock)"); airlock
stage 2 (outside at home) is not. Stages 3 to 6 not built, except the brig,
whose prisoners came with `getting_a_ship_plan.md` stage 2. Written
2026-12-02 against dev at 45ea2d4.
It gives a design to the art recorded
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
     life support and its failing, the Life support job. The
     enviro-outfit question it waited on is decided (below): the outfit
     stowed is built first. Designed below ("Stage 2b: air and Life
     support: design") and decided ("Decisions on stage 2b"); build
     stage 1 (air in breached rooms) built (see "As built (stage 2b,
     build stage 1)"); build stage 2 (life support and its job) built (see
     "As built (stage 2b, build stage 2)").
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

## Decisions on stage 2b (owner, 2026-12-20)

How it was asked: the coordinating session put the nine questions at the
end of "Stage 2b: air and Life support: design" to the owner in a table
(question, recommended, alternative). It said it agreed with all but 7,
and on 7 wrote: "The session says cover under the bridge's rule 'would
rarely happen': a person covers only when someone else of their own job
holds their post. With one Engineer aboard, they would never tend life
support. Your decision 13 says the two cover each other, so I'd take the
alternative there: an idle Engineer tends the unit at half." It asked:
"Are the recommendations approved with the alternative on 7, or do you
want any changed?" The owner, in full: "Approve with 7 alt".

So 23 to 28, 30 and 31 are the owner's by approving the design's
recommendations, and 29 by approving the coordinating session's
suggestion to take the design's alternative. None is the owner's own
wording. Each names the question it answers.

23. **What a room is** (question 1): a compartment, the floor closed in
    by walls, rubble, doors and the hull map's doorways, which hold air
    as seals people walk through; on a hull map, its rooms. A breach
    empties its compartment at once; it refills an hour of the day after
    its last breach is patched, with life support working.
24. **The harm** (question 2): 1 health every 4 turns without air and
    unprotected (death in about an hour of the day), and on getting out
    a vacuum wound named by the share of health lost, by the wounds
    system's thresholds.
25. **What people do** (question 3): nobody unprotected walks into a
    room without air; work there is suited work from the rack; anyone
    caught walks out and sleepers in beds wake; the downed are carried
    out by the suited. Nobody suits up in the outfit unordered, except
    when no room with air is in reach.
26. **Who** (question 4): pods keep their sleepers safe and will not open
    into a room without air; prisoners walk out to air and are held
    where they stand; animals and captives are harmed; robots and bodies
    that resist vacuum are not.
27. **Life support** (question 5): a unit in every hull's engine room; a
    condition worn by people awake aboard, settling at 50 unstaffed;
    stale air (a small mood, slower refill) below 70; it runs on
    auxiliary power.
28. **Failing** (question 6): only with no working unit aboard (a claimed
    or launched ship without one, the unit taken apart) and, later,
    damage; a day's reserve, then no air anywhere until a unit stands.
29. **The Life support job** (question 7, the alternative): the unit and
    the water reclaimer as posts, taken when the air wears below 70,
    Constitution with diligent and tireless (DRAFT), and **the looser
    cover rule: an idle Engineer tends the life support unit at half
    without a second Engineer.** The mirror case (a Life support officer
    with nothing to do tends the engine room's posts at half) is the
    design's reading of decision 13's "each other", not the owner's: see
    "7. The Life support job" below for what was done and why.
30. **The opening and the tutorial** (question 8): the colony ship's suit
    rack (and the outfit's suit locker) move out of the engine room to
    the crew's pod room; breaches unchanged; taught in words, no new
    tutorial step.
31. **Where air applies** (question 9): the player's own ships only, in
    view or out of sight; not rival decks, derelicts before claiming,
    stations or gantry yards; failing life support and someone caught
    without air stop a fast forward.

Not decided by this: the DRAFT numbers and words, and the build details
the design names as the build's.

### The tutorial patches before the landing (owner, 2026-12-21)

How it was asked: after stage 1's checks the owner asked whether the
tutorial's slow drive repair was an issue (with the breach still open
when the part comes aboard, the repair is suited work), then asked why the
patch is not done first. The trace: the crew are woken in orbit in their
sleeping hours and beamed down within about 100 ticks, so nobody patches
before the landing; back aboard, the drive's repair, ordered first, takes
both of the colony ship's suits and outlasts the shift, and the tutorial
then sends everyone to the pods. Offered "patch before travel" or words
only, the owner chose "Patch before travel"; asked where, since the first
journey is made asleep (before beaming down, before the drive's repair,
or a Patch outranking other work in its room), the owner chose "Before
beaming down".

32. **The tutorial asks for the patch before the landing:** a step after
    the crew are woken in orbit holds the landing until the breach is
    patched. The owner's own choice of the options put, in their words
    above. It sets aside decision 30's "no new tutorial step" for this
    one step.

### Airlocks on claimed ships (owner, 2026-12-21)

Told that a claimed ship had no air inside, and offered sealing its
openings or leaving them to the player, the owner asked: "Should docking
openings have an airlock? That's how they'd work in real life.", then:
"Yes, build it with the airlocks". The build found the openings are holes
torn for boarding, not docking ports (see "As built").

33. **When a ship is claimed, each opening in its outer walls gets an
    airlock,** the player's (hull wall in the rest of a wide one). Hull
    breaches stay for the player to patch. (Replaced the same day by 34.)

Then the owner asked: "Why don't ships generate with an airlock as part of
the design?" No reason was found recorded. Offered as later work, or in
this branch: one airlock on each boarded ship with its boarding holes made
real breaches, and one on each of the five hulls; told that a claimed ship
would then start without air until patched. The owner: "Change this branch
before merging."

34. **Every ship is built with an airlock:** one on each of the five hulls
    and one on each boarded ship. The holes a party boards by are hull
    breaches, so a claimed ship has no air until the player patches them.

Then: "Why do the air rules only apply when the ship is mine?" The reason
given with decision 31, that a rival's crew wake in uniform and would die at
the holes, no longer held: the outfit build left them dressed. Told so, with
the oddity (safe in uniform aboard until the helm is taken, then in danger
at once), and offered it here or next, the owner: "Add it to this branch".

35. **Air applies aboard a boarded ship and a derelict from the moment the
    party boards,** not from the claim. Stations and gantry yards stay out.
    This replaces decision 31's "not rival decks, derelicts before
    claiming".

Told on 2026-12-21 that a boarded rival ship is built with holes in its
hull (so its own crew stand in a ship without air, and a military crew
wear a space suit over their marine armour to live), and offered two
changes, the owner: "Yah, I think there was a misunderstanding. Rival
ships should start sealed and have a sealed airlock for boarding. Combat
would later introduce the idea of shooting holes into those ships as
well."

36. **A rival ship starts sealed, with a sealed airlock for boarding.**
    Holes in a rival's hull come later, from ship combat. This replaces
    decision 34's "the holes a party boards by are hull breaches, so a
    claimed ship has no air until the player patches them". Not built
    yet. Open for its build (the coordinator's reading, not the owner's
    words): how the party gets in (today it beams aboard; "for boarding"
    may mean entering by the airlock), that a claimed ship then has air
    from the start, that the military crew's space suit over armour is
    no longer needed, and that derelicts keep their holes.

## Stage 2b: air and Life support: design

Decided: see "Decisions on stage 2b" (23 to 31) above; question 7
took the alternative.

Written 2026-12-20 against `dev` at d836ac9 (stage 2a built, save
version 12), before any code. The enviro outfit build
(`claude/enviro-outfit-stowed-a9657b`, plan `enviro_outfit_plan.md` on
that branch) is not on `dev`; where this design leans on it, it says so.
Every number and line here is DRAFT. Each open point says whose it is:
**owner** for what the player would notice, **build** for the rest. The
questions are gathered at the end.

### What is decided

- **Decision 6** (recorded in this plan as the owner's, 2026-12-02; the
  plan does not mark it as a quotation): "The ship has air, simply. A
  breached room has no air until it is patched, and people there are
  harmed without a suit. Life support keeps the rest breathable and can
  fail. No gas simulation."
- **Decision 13** (the owner's by approving a recommendation,
  2026-12-20): "Cover is half effect. … The Engineer and Life support
  cover each other the same way. No other pairs." 2a left the pair for
  2b.
- **Decision 10** (approval, 2026-12-20): Life support is one of the
  jobs left "for 2b".
- **Decision 11** (approval, 2026-12-20): one job per person; a ship job
  opens where its station stands on the ship the person is aboard.
- **Decision 2** (the owner's, 2026-12-02): staffing is mostly a bonus;
  the ship works at a basic level unstaffed. **Decision 14** (approval):
  upkeep is light and never strands the ship (said of the drive and the
  shield).
- **Hull breaches** (the owner's, 2026-12-04, `hull_breach_plan.md`):
  suiting up for vacuum work is automatic, from a rack, and the suits on
  the racks limit how many work in vacuum at once (1); a suit's air never
  runs out (3); a breach never grows (6). The plan's stage 3 is "with air":
  "A breach empties its room. Everyone in it without a suit is harmed
  until they get out. Patching every breach in a room lets it fill
  again."
- **The enviro outfit** (2026-12-20): the owner picked an option, "Go
  with the third option, outfit stowed": crews wake in uniform. Then
  approved all eight recommendations ("Take recommendations for the
  enviro outfit."), among them: one set per person in a suit locker
  beside the suit rack; Suit up and Stow outfit by order aboard, nobody
  suiting up aboard by themselves; vacuum needs the full set, radiation
  one piece; anyone made aboard a ship wakes in uniform, anyone made on a
  site wears it as today. And, approving the coordinating session's
  suggestion ("Yes, fill only empty slots and leave equipped armour
  on"), beaming down fills only empty slots. Not built.
- **Wounds** (the owner's, 2026-12-05, `wounds_sickness_plan.md`): the
  plan lists a **vacuum** wound kind ("a room without air, unsuited",
  slowing "everything, for a short time") and leaves "vacuum wounds with
  air" to its stage 5. Not built.

Nothing else about air is decided: not what a room is, the harm's speed,
what people do, how life support fails, or the job's shape.

### What is true today (checked in code at d836ac9)

**Breaches and vacuum.**

- A breach is a middle tile, `hull_breach`, whose definition has
  `space: true` (`data/tiledefinitions/hull.json`); `world.IsSpaceTile`
  reads the flag. `workerai.InVacuum` is that tile check and nothing more
  (`internal/workerai/suit.go`). Vacuum is a property of the one tile:
  the floor beside a breach is ordinary floor.
- A space tile is impassable to a walker without `vacuum_resist` or
  `spacefaring` (`internal/path/path.go`, `getPossiblePath`;
  `workerai/movement.go`). `ResistsVacuum` reads `skills.Has`, true for a
  worn space suit, any one equipped item with the skill, or the body.
  Nothing harms anyone for being near a breach.
- The suit rule: a task whose tile is in vacuum (`TaskInVacuum`) is
  taken only by someone who resists vacuum or can fetch a free suit; they
  wear it at 0.75 work and 0.5 carry and hang it back when no vacuum work
  is left. Its comment and the hull breach plan say a later stage "only
  has to give its tasks a tile in vacuum, or widen `TaskInVacuum`".
- `sh.breaches()` (`internal/game/hull_breach.go`) scans the deck for
  `hull_breach` tiles; the ship alert "HULL BREACH xN - NO PATCH / PATCH
  ORDERED" (`ship_alerts.go`, `breachAlert`) is the only alert beside
  "AUX POWER - FTL DRIVE DOWN". Alerts are read-only sources; adding one
  is a function in `shipAlertSources`.
- Derelict decay lays the same `hull_breach` tile (`internal/derelict/
  decay.go`), so a claimed derelict's holes are patchable.

**Rooms.** There is no general notion of an enclosed space.

- The five hulls of `data/hulls.json` are text maps whose rooms are
  rectangles of floor between walls (`ship.Hull.Rooms`, `RoomOf`,
  `Doorways`); a room is named at draw time by the department most of its
  stations belong to (`game/looks.go`, `departmentOf`). Nothing is
  stored.
- A **claimed** ship's hull (`ship.Claimed`) names no rooms: a 1x1
  placeholder. A **launched** ship from a gantry yard has no hull map
  either; the yard check (`game/shipyard.go`, `checkYard`) finds whether
  the hull is closed (its `Open` list) and its size, by deck, joined by
  stairs, but keeps no rooms.
- `world.Level.Rooms` is a list of named rectangles for sites (the hover
  panel's Room line), unrelated to air.

**Doors and airlocks.**

- A hull map's doorway (`/` open, `+` rubble) is a gap in a wall: floor,
  or a `rubble_pile` middle. **No hull doorway has a door.** The only
  doors the hull places are the damaged opening's `sealed_door` on the
  dark pod rooms (`opening.go`, `sealDoorway`), removed when the drive
  runs.
- Doors exist as entities (`data/blueprints/structures/doors.json`:
  `airlock`, `blast_door`, `pen_gate`; derelicts' own doors), buildable
  (`build.json`). `FactionDoorSystem` opens a door while one of its
  faction stands beside or in it and shuts it after. A derelict's dead
  door, once forced, stays open for good.

**Life support and the engine room.**

- **Only the colony ship has a life support unit** (glyph `l`, its engine
  room). The science vessel, military ship, exploration ship and
  transport have none, and no hull has a water reclaimer. Both are
  blueprints in `ship_stations.json` (department Engine room, not
  `AuxDark`, so not dark on auxiliary power), buildable aboard (`build.json`,
  4 metal and 1 machine part), described "Nobody works it yet: the drive
  keeps itself." There is also an `airlock_console`, unused. There are no
  "atmosphere stations" beyond these.
- Claimed and boarded hulls (the crashed-ship stamp by class) carry no
  life support unit; `claimed_usable` does not list one.
- The Engineer's posts (2a, `data/lives.json`) are the engine console,
  power board, damage control locker, the engine room machines, the
  engineer's bench and the FTL drive. The life support unit and the water
  reclaimer are nobody's post.
- **Power aboard** is one switch: the drive down means auxiliary power
  (`unpoweredEntity`, `opening.go`): pods in dark rooms, powered
  workstations and `AuxDark` stations stop. Ships have no other power
  model; `StationPowerSystem` is for stations' grids.

**The colony ship's engine room** (the opening's breach room, and the
tutorial's): it holds the FTL drive, the auxiliary generator, the life
support unit, the engine console and power board, **and the suit rack**
(`S` at the hull's (26, 10), beside the drive). Its doorway to the start
room is open (`/`); to the mess, rubble. On the other four hulls the rack
stands in the start room. The outfit plan places the suit locker "where
the rack is placed (the start room, or the colony ship's engine room)".

**Harm over time today.**

- A person acts about every 10 ticks (`data/wounds.json`
  `turns_per_day` 1800 of a day's 18,000), and needs and radiation work
  on those turns.
- **Radiation** (`systems/RadiationSystem.go`): 1 to 4 health a turn on a
  radiated tile unless protected. A colonist has 20 health, so a few
  seconds at default speed. Since the radiation fix an unprotected walker
  routes round radiated tiles by a step cost, and workers leave radiated
  targets to the protected (`radiation_avoidance_plan.md`).
- **Starving** (`systems/NeedsSystem.go`): 1 health a turn while
  starving.
- **Wounds** (`internal/wounds`, stages 1 and 2): `wounds.Add` gives a
  named wound of a kind and severity; kinds are data (`data/wounds.json`:
  cut, break, burn, each with `work`, `walk`, `carry` and `mood` flags);
  `SeverityFor(damage, maxHealth)` names minor at 20% of max health,
  serious 35%, grave 50%. A grave wound puts a person down; the downed
  are carried to a bed; untreated wounds can turn infected and kill. The
  vacuum kind does not exist. Hunger wakes a resting worker
  (`NeedsSystem`); nothing else does.

**The 2a posts** (`workerai/posts.go`, `game/ship_posts.go`). A post job
opens where one of its posts stands; it is taken by choice only while
`PostWanted` says so and a post is reachable without digging. Cover is a
job's `cover` group in `data/lives.json`: only the three bridge jobs have
one ("bridge"); the **Engineer has none yet**. A person covers only when
their own job's post is staffed by another of their job, or out of reach
(`choosePost`), so with one Engineer and one Life support person each
stands at their own post and nobody covers. The Engineer's upkeep is
`Ship.DriveWear` (saved) drifting a point a day under way to a floor of
50, restored 3 a day by an Engineer. The four post jobs are nobody's
dislike, which kept 2a from moving the disliked-job hash (the Medic's
arrival moved it, and every job held with it).

**Ships out of sight** step their levels every frame (`TickBackground`);
ships are never frozen (`multiple_ships_plan.md`, decision 23). A death
aboard is reported to the ship's log and stops a fast forward, as does
someone starving for 750 ticks.

**Where the plans or the brief are wrong or out of date.**

- The brief asks after "the life support and atmosphere stations stage 1
  placed and what each hull has": there is one life support unit, on the
  colony ship only, and no atmosphere station. A Life support job opened
  by its station (decision 11) would open on one hull of five.
- The game has rooms only on the five hull maps; claimed and launched
  ships have none, so "the room" of decision 6 is not defined there.
- Decision 6's "a breached room" assumes doors: hull doorways are open
  gaps. If air followed open floor, the opening's engine room breach
  would empty the colony ship's start room too, through its open
  doorway, where the crew wake.
- The real trap in the opening and the tutorial is not the drive (whose
  repair waits days for the part from the first landing, by which time
  the patch is normally done) but the **suit rack inside the breached
  engine room** on the colony ship: the only way to suit up would be to
  walk unsuited into the room without air. The outfit plan's locker would
  stand there too.
- The wounds plan's vacuum wound "for a short time": wounds heal by
  severity days (minor 3, serious 6, grave 6), the same for every kind;
  a kind cannot heal faster without new code.
- Decision 13's pairing, read with 2a's cover rule, almost never acts:
  an Engineer covers Life support only when a second Engineer holds the
  Engineer's post or the Engineer's posts are out of reach.
- `hull_breach_plan.md` stage 1's "Older defects" still says the outfit
  is "Not built"; true, and the 2b design below assumes the outfit's
  full-set rule for vacuum (and so for air).

### 1. What a room without air is

**Exists:** breaches as single space tiles; hull rooms as rectangles;
doors as entities; the yard's closed-hull check.

**Missing:** any area that shares air; any state of "no air".

**Recommendation: compartments, and air by compartment.**

- A **compartment** is the walkable floor reached from a tile without
  crossing a wall, a solid middle (rubble), a door entity (open or shut:
  a door holds its seal), or **a doorway of the hull map**. Hull doorways
  count as pressure seals that hold air and let people pass, as the
  airlock does for its faction; nothing is drawn or added on them. On a
  hull map this gives exactly the hull's rooms; on a claimed or launched
  ship it gives the spaces its walls and doors close in; stairs inside a
  hull join decks. One rule for every ship.
- A compartment that holds a breach, or any space tile (a derelict's
  forced airlock open onto its gantry), has **no air**. Every other
  compartment aboard has air while life support works (point 5).
- **It empties at once.** No gas, no spreading: a breach that opens (a
  hit later, debug now) makes its compartment airless that tick.
- **It refills an hour of the day (750 ticks) after its last breach is
  patched,** with life support working; two hours while life support is
  worn below its mark; not while it is failing. Until then the patched
  room is still without air.
- A doorway tile has air while either side has; a person standing in it
  is safe.
- Computed from the tiles (on load, when a breach opens or is patched,
  when a door or wall is built or removed), not saved; only the refill
  clocks are.

*Why:* decision 6 says "room"; the hull rooms are rooms already, and a
door rule makes the same answer on ships that have no map. Treating hull
doorways as seals keeps the opening's breach in the engine room and out
of the start room, with no new entities and no change to how anyone
walks.

**Main alternative:** air follows open floor and stops only at doors;
every hull doorway gets a pressure door (a new fixture, drawn or the
airlock standing in) so the hull's rooms still part. Closer to how the
claimed ships work, but it puts 25 to 30 doors on the hulls, changes
every route aboard by a door's opening, and moves every frame.

**Whose:** the owner's (what a room is and how fast it refills); the
compartment search and when it reruns are the build's.

### 2. The harm

**Exists:** health loss a turn (radiation, starving); named wounds with
kinds in data and `wounds.Add`; the down, carried, infected path.

**Missing:** any harm from air; the vacuum wound kind.

**Recommendation: health lost slowly while exposed, and a vacuum wound
by how much was lost.**

- A person (point 4 says who) on a tile without air, not protected
  against vacuum, loses **1 health every 4 turns** (about 40 ticks). From
  full health (20) that is about 80 turns, **some 800 ticks: an hour of
  the day, about 13 seconds at default speed.** Long enough to walk out
  of a hull room (most are about 6 by 6, a walk of three or four; the
  transport's cargo bay, 28 wide, about fourteen), short enough to be
  dangerous.
- **On getting out** (or at death) the health lost in that exposure
  names a **vacuum wound** by the wounds system's own thresholds: under a
  fifth of max health, nothing (a short dash out costs a health or two
  and no wound); a fifth, minor; 35%, serious; half, grave (down: carried
  to a bed, as any grave wound). A death in a room without air is a
  death with a cause: "Oren has died aboard the Patient Heron, without
  air."
- **The vacuum kind** in `data/wounds.json`: slows work, walking and
  carrying (the plan's "everything"), heals by the usual severity days,
  no extra mood. It can turn infected as any serious or grave wound does
  (a build choice: or mark the kind as never infecting, which is new code).
- Protection is `ResistsVacuum`: a space suit, the **full** enviro set
  once the outfit build makes vacuum need all four pieces, or a body made
  for vacuum. The same check the breach tiles use, so "with air, either
  keeps a person alive in a breached room" (the outfit plan) holds.

*Why:* the existing harm is health a turn, so this is the smallest new
thing; the wound gives the exposure a cost that lasts, through the
system built for it, and the plan already names the kind.

**Main alternative:** a breath clock (a need, or a timer on the person):
no harm until it runs out, then death or down. Easier to read ("air for
20 seconds") but all or nothing, and a third way of being harmed beside
health and wounds.

**Whose:** the owner's (the speed, wound or clock). The numbers are
DRAFT for play.

### 3. What people do by themselves

**Exists:** routing round radiation for the unprotected, by step cost;
leaving radiated work to the protected; the suit rule for vacuum work;
hunger waking a sleeper; the outfit's decision that nobody suits up
aboard unordered.

**Recommendation:**

- **Nobody unprotected walks into a compartment without air.** Its
  tiles are impassable to them, as a breach tile is; a route never
  crosses it. (A hard rule, not radiation's cost: an airless room on
  the only way somewhere should stop people, not be walked through.)
- **Work there is suited work.** `TaskInVacuum` widens to "a tile without
  air": a task in an airless room (the drive's repair, a haul to a
  machine there, the Patch from inside) is taken only by someone
  protected or able to fetch a free suit from a rack, as vacuum work is
  today. Nobody stands at a post in an airless room (the post is out of
  reach, 2a's rule), so a breached engine room stops the Engineer's and
  Life support's upkeep until it is patched.
- **Anyone caught without air walks out.** A person standing on a tile
  without air and not protected drops their task (as hunger interrupts
  one) and walks to the nearest tile with air by the shortest way (they
  may cross airless tiles to leave). A sleeper in a bed is woken by it,
  as hunger wakes one, and walks out.
- **The downed are carried out** as suited work: the carry's tile is
  without air, so only someone protected or suited goes in. With no free
  suit and nobody protected, they die there. The player sees why (point
  9).
- **No suiting up in the outfit unordered** (the outfit's decision 2
  stands) **except when no compartment with air is in reach**: when life
  support has failed (point 6), or someone is shut in with no way out, a
  person suits up by themselves from the suit locker, else takes a suit
  from a rack. Otherwise a ship out of sight with nobody watching would
  lose its crew standing still.

*Why:* every part reuses a rule that exists (the breach's impassability,
the suit rule, hunger's interrupt and waking, the carry); the one
exception to "by order only" is the case where an order cannot come in
time.

**Main alternative:** no exception: the outfit only by order, always;
with life support failed, people suffer until the player orders Suit up
or sends them to the pods. Or (for the routing) radiation's step cost,
which lets people cross a short airless stretch when it is far shorter.

**Whose:** the owner's (the exception to the outfit's "by order", and
whether an airless room is never entered). The task interrupt and the
flee route are the build's.

### 4. Sleepers, sleepers in beds, prisoners, animals and captives

**Recommendation:**

- **Sleepers in pods** are never harmed: a pod is its own seal, as it
  already pauses a wound. A pod room without air keeps its sleepers; one
  is woken only with air in the room (a woken sleeper would step out
  unprotected: the pod refuses, "no air in this room", as a dark pod
  refuses today).
- **People asleep in beds** wake and walk out (point 3).
- **Prisoners** are harmed as anyone and walk out to air as anyone; a
  prisoner held in a real brig cell walks out of a cell without air and
  is then held where they stand, as a makeshift cell (`prisoners.go`),
  until the player's people take them back to a cell with air (the
  existing work of taking a prisoner to the brig).
- **Animals aboard** (pens kept aboard) and **captives** are harmed by
  the same rule; they do not flee by reason, only as they wander. The
  player keeps pens out of breached rooms.
- **Not harmed:** robots and constructs (they do not breathe), bodies
  that resist vacuum (hive drones, anything `spacefaring`), and the dead.
  Who breathes is a list in data, as `data/wounds.json` `bodies` lists
  who takes wounds.

*Why:* pods are sealed and the wounds plan already treats them as a
pause; the rest is one rule for every living body.

**Main alternative:** prisoners in a real cell stay in it and must be
moved as suited work, never walking out of a cell by themselves.

**Whose:** the owner's (pods refusing to open, prisoners walking out);
the breathing list is the build's.

### 5. Life support: what it is and what it does

**Exists:** the life support unit (colony only) and the water reclaimer,
fixtures that do nothing; 2a's drive condition, drift, floor and the
Engineer's restoring; the header's "Drive: N" while worn.

**Recommendation:**

- **The station is the life support unit,** one in every hull's engine
  room: added to the four hull maps that lack one (decision 3, core
  stations come with the hull). The water reclaimer is its second post,
  built, not placed.
- **"Keeps the rest breathable"** means: while life support works, every
  compartment without a breach has air, and a patched room refills
  (point 1).
- **A condition, as the drive's:** `life support` 0 to 100, saved on the
  ship. It **wears with the people awake aboard**, not with travel:
  draft 1 point a day for every 4 awake (12 awake: 3 a day), docked or
  under way, so it matters wherever people live aboard. **Unstaffed it
  settles at a floor of 50** (decision 2, decision 14's spirit). Below
  **70** the air is **stale**: a small mood reason aboard ("Stale air",
  -2, DRAFT) and refilling takes twice as long. Nothing worse comes from
  wear alone.
- **It runs on auxiliary power** (it is not `AuxDark`; that is what
  auxiliary power is for), so the opening's crew breathe.
- **What recovers it:** a Life support person at the unit, 4 points a
  day staffed the whole day (holds sixteen awake); an Engineer covering,
  half.
- **The dashboard header** shows "Air: N" while it is below full, beside
  "Drive: N". Nothing on the Ships tab row, which is already cut off at
  1152 wide.

*Why:* it is the 2a shape the player has just learnt (a condition,
drift, a floor, a job that holds it up), worn by the thing life support
is for: breathing.

**Main alternative:** no floor: unstaffed, life support wears through
and fails (point 6) in a few weeks of a full crew awake, making the job
essential on any ship people live in. Stronger, against decision 2's
"mostly a bonus".

**Whose:** the owner's (one unit on every hull, wear by people, the
floor, stale air). The numbers are DRAFT.

### 6. How life support fails, and what failing does

**Recommendation:**

- **Failing comes from outside wear:** no working life support unit
  aboard (a claimed ship, which has none; a launched ship built without
  one; the unit taken apart), and later damage (ship combat: a hit on the
  unit). In 2b nothing damages the unit, so a player's own hull never
  fails unless they take its unit apart.
- **What failing does:** the ship has **a day's reserve** (draft 18,000
  ticks; a red alert counting it down); then every compartment aboard
  is without air, as a breach makes one, until a unit stands and works.
  Pods keep their sleepers. People suit up by themselves (point 3's
  exception) or go to the pods.
- **What recovers it:** building a life support unit (or the repair
  order ship combat will bring); the reserve refills over a day once
  one runs, and rooms refill as after a patch.
- **A claimed or launched ship** without a unit warns on taking it ("No
  life support aboard: the air lasts a day.") and the gantry yard's
  readout lists it as a line, not as a bar to launching.

*Why:* decision 6 says it "can fail"; failing by wear would strand the
light-upkeep ship decision 14 asked for. Failing by having no unit gives
claiming and building a ship a real step, and gives ship combat its hook.

**Main alternative:** a ship with no unit has the air its hull holds and
nothing more: stale always, a patched room never refilling, never
failing. Gentler on claimed ships; "can fail" then waits for ship
combat.

**Whose:** the owner's.

### 7. The Life support job

**Recommendation:**

- **Posts:** the life support unit and the water reclaimer. It opens
  where one stands, aboard (decision 11); with a unit on every hull it
  opens on every ship.
- **Taken by choice** (2a's rule): only while the post wants someone and
  one is in reach without digging: wanted while the condition is below
  70 or life support is failing; kept while below full. As with the
  Engineer, the tutorial and the opening never draw one (12 days at 3
  awake wears about 9 points).
- **Shift** 8 to 18; **leanings** Constitution, diligent and tireless
  (DRAFT; the Engineer is Int, hardy and diligent). Nobody's dislike, so
  the disliked-job hash does not move.
- **Cover** (decision 13; **decided, decision 29: the looser rule**).
  The Engineer and Life support share a cover group ("engine") with a
  rule of its own, beside the bridge's (which is unchanged):
  - **An idle Engineer tends the life support unit at half:** an
    Engineer on shift with nothing to do at their own posts (the drive
    and the shield at full), or whose posts are staffed by another
    Engineer or out of reach, stands at the life support unit when it is
    below full and nobody stands there: 2 points a day staffed the whole
    day, half a Life support officer's 4. No second Engineer is needed.
  - **The mirror, done the same way** (the design's reading of "each
    other", not the owner's words): a Life support officer on shift with
    nothing to do at the unit (life support at full), or whose post is
    staffed by another of their job or out of reach, stands at an engine
    room post nobody stands at when the drive or the shield is below
    full: half the Engineer's upkeep (1.5 points a day on the drive, 2.5
    on the shield). It is symmetric: each job's "idle" is its own
    condition at full, and each gives half the other's rate; so it is
    not brought back as a question.
  - **The bridge's cases still hold for the pair:** an Engineer whose own
    posts another Engineer staffs covers the unit as before. A person
    stands at one post, so one person gives one job's half or their own
    job's whole, never both.
  - **A wrinkle for the build:** 2a keeps a chosen Engineer only while
    the drive or the shield is below full, and so would let an idle one
    give the job up at the next rethink before ever tending the unit.
    The build should count "life support below full" in the Engineer's
    keep (and "the drive or the shield below full" in Life support's),
    so the cover has someone to do it. Taking the job up by choice is
    unchanged: only for the job's own condition below its mark.
- **On the ground,** as 2a: a player-set Life support person labours.

*Why:* the rest is 2a's rule with a new job in it. The bridge's rule
would almost never let a lone Engineer tend the unit, against decision
13's "each other"; the owner took the looser rule.

**Whose:** decided (decision 29). The leanings and rates are DRAFT; the
keep wrinkle is the build's.

### 8. The damaged opening and the tutorial

**Exists:** both breach the engine room (the opening one run in two, 2
to 4 corners; the tutorial one tile, top left); the colony ship's rack,
two suits, stands in that room beside the drive; the outfit build will
put the crew in uniform, so the first patch is done in a rack's suit.

**What air changes:** the colony ship's engine room has no air from the
first tick. Its rack (and the outfit's locker beside it) would be
reachable only by walking in unsuited. The start room, where the crew
wake, keeps its air (point 1's seals). The drive's repair, days later,
is suited work if the patch has not been done; it is normally done long
before.

**Recommendation:**

- **Move the colony ship's suit rack** (and so the outfit's locker) out
  of the engine room, to the crew's own pod room beside the start room
  (a tile clear of its doorways, the hull test's rule), the colony hull
  only. Then nobody need enter an airless room to suit up, on any hull.
- **The breaches stay** as built: same rooms, odds and sizes.
- **Nobody is stuck:** the Patch is suited work from the rack, as now;
  the drive's repair in an airless engine room is suited work too; the
  start room and the pod rooms keep their air. **Nobody is killed:**
  nobody unprotected walks into the engine room, and nothing in the
  first hour sends anyone there.
- **Taught in words, no new step:** the tutorial's `patch` text says the
  engine room has no air until the breach is patched and that work there
  is done suited; the first-run message, the Field Manual's `suits`
  topic and the Patch order's description say the same. The alert line
  (point 9) shows it.

*Why:* moving one fixture on one hull removes the only trap; the
outfit's decision 6 ("breaches unchanged, … only the words changed, no
new tutorial step") carries over.

**Main alternative:** leave the rack in the engine room and let a person
fetching a suit walk in unsuited for it, taking the harm (a dash of five
tiles each way costs a health or two and no wound). No hull change, but
it breaks point 3's "never walks in" for one case and the tutorial would
show a crew member gasping in its first minutes.

**Whose:** the owner's (moving the rack, the words); where on the hull
is the build's.

### 9. Where air applies

**Recommendation: on the player's own ships only,** each for itself:
the five hulls, a claimed ship once it is the player's, a launched ship,
in view or out of sight (their levels step anyway).

**Not:** a rival's deck while boarded (its humans now wake in uniform,
per the outfit's decision 5, and would die at the breaches the party
boards through), a derelict before it is claimed, stations and their
breached modules, gantry yards and a ship still being built on one, and
anything in the daily step. There the breach tiles stay what they are
today: impassable vacuum, and a suit to cross.

**Ships out of sight:** the harm, the flight from it, wear and the
reserve run as on screen. Reported to the ship's log: a death (as now,
with "without air" as its cause); "Life support failing aboard the
<ship>: air for a day." and someone caught without air stop a fast
forward, as starving does.

*Why:* air is the ship's system; elsewhere the decks belong to other
plans (ship combat will decide what air means on the other ship's deck).

**Main alternative:** air on every ship deck, rivals' included, with
their crews suiting up by director rule: a much larger change for
boarding and the soaks.

**Whose:** the owner's.

### 10. What the player sees

- **An airless room:** a cold tint over its floor (drawn in code, no
  art), the hover panel's Room line "Engine room (no air)", and a
  refilling room "(refilling)".
- **Alerts:** "NO AIR: ENGINE ROOM" (one line for all airless rooms,
  "NO AIR: 2 ROOMS"; a click centres on one), under the breach line;
  "LIFE SUPPORT FAILING - AIR FOR 14H" at the top when failing; the
  breach line as now.
- **A person:** "No air" in their hover and Who tab while exposed, the
  hurt emote, then the vacuum wound as any wound ("Vacuum, minor: the
  engine room, star date 12").
- **Life support:** "Air: 62" in the dashboard header while below full;
  the unit's description ("Life support: keeps the ship's air. Air 62.
  A Life support officer here keeps it.") and the stale-air mood.
- **News and the log:** a death without air; "The engine room has air
  again."

All text DRAFT. **Whose:** the owner's (the words, the look).

### 11. Ship combat later

Nothing built now. What 2b leaves ready: a breach anywhere empties its
compartment at once and its people walk out or are harmed, so a hit that
opens a room needs only to lay the breach tiles; life support's failing
and its day's reserve are written to be reached by damage to the unit;
the Patch order, the suit rule and the carry of the downed already work
in a room without air. What a hit does to the unit (condition lost, a
repair order) is ship combat's.

### What else is open (build details)

- **What a breach does to a room's fixtures** (this plan's "Open for the
  build"): nothing; fixtures work without air, and work at them is
  suited work.
- How often the compartments are recomputed, and the flee route's search.
- Whether the vacuum kind can turn infected.
- The suit locker's and the moved rack's exact tiles.

### What it would move

- **Go tests:**
  - `hull_breach_test.go`: vacuum work widens to airless rooms; tests
    that walk an unsuited worker beside a breach may now find the room
    without air. New tests for the compartments, the harm and the wound,
    the flight, the refill, pods refusing.
  - `hulls_test.go`: the colony rack's new spot; a life support unit on
    every hull; no seeded draw moved (stage 1's check on the colony's
    old random draws).
  - `opening_test.go`, `tutorial_walkthrough_test.go`: the engine room
    without air from the start; the patch suited; the walkthrough's
    timings.
  - `ship_posts_test.go`: the new job and the engine cover group; the
    Engineer's tests where an Engineer stood in a breached engine room.
  - `ship_claim_test.go`, `derelict_adrift_test.go`, shipyard tests: a
    claimed or launched ship with no unit (the reserve) and a forced
    airlock.
  - New: life support wear, floor, staffing, cover, failing and the
    reserve; ships out of sight's reports.
- **vmtest:** `hull_breach`, `tutorial`, `expedition_opening` (the
  airless engine room, the tint, the alert, the rack on the colony
  ship), `ship_posts` and `unit_tab_tooltips` (a fifth post job's
  button aboard), `ship_stations` (descriptions), `ship_claim`,
  `derelict_adrift`, `shipyard` (the warning line), `ships_*` (the header
  while worn). A new script `air`.
- **Soaks:** none should move. No soak has a player's ship with people
  aboard; directed colonies have no posts; rivals have no air; the new
  job is nobody's dislike. Any move is a fault to trace.
- **History dump:** nothing in the daily step changes.
- **Save version:** the ship's life support condition, the failing
  reserve and the rooms' refill clocks are saved: the next campaign
  version, **13** if the outfit build saves nothing (its note expects
  not), else 14.

### Shared with the outfit build

Files both would change: `internal/workerai/suit.go` (`ResistsVacuum`,
`TaskInVacuum`, the suit rule), `internal/skills/skills.go` (the
full-set check), `internal/game/hull_breach.go` and `data/hulls.json`
(where the rack, and the locker beside it, stand), `internal/game/
opening.go` (the first-run message), `data/tutorial.json` (the `patch`
step, the `suits` topic), `internal/gui/hud_screen.go` and
`data/build.json` (the Patch order's and `hull_patch`'s words), the
`hull_breach` and `tutorial` vmtest scripts, `docs/developer/
the_ship.md` and the player docs on suits, and `internal/campaign/
campaign.go` if either saves.

What this design depends on in how the outfit is built:

- **Protection is the outfit's vacuum check.** If vacuum needs the full
  set, a person in a partial set beamed down over other armour is not
  protected against air either; the player-facing line on partial sets
  should say so.
- **The locker stands beside the rack**, so moving the colony rack moves
  the locker; best settled in whichever build lands second.
- **Point 3's exception** uses the outfit's Suit up task, unordered.
- **Stowing on coming aboard:** a claimed ship's party is already aboard
  when it becomes a ship; whether they stow (and so lose protection
  before life support runs) depends on when the outfit's stow triggers.
- **Who wakes in uniform** (made aboard) decides who is at risk on the
  player's ships; people made on sites in the outfit are protected when
  they first come aboard until they stow.

### A proposed build

Each stage playable; each starts with a part proved to change nothing.
Built after the outfit build is merged into `dev`, from that `dev`.

1. **Air in breached rooms.**
   - *Inert first:* the compartment search and the air map, computed and
     read by nothing; the vacuum wound kind in data, given to no one; the
     colony rack (and locker) moved and a life support unit placed on
     the four hulls that lack one. Proof: `make test`, the quick soaks'
     rows identical to `dev`, vmtest frames identical but for the moved
     rack and the new units, no seeded draw moved.
   - *Then the behaviour:* airless rooms impassable to the unprotected;
     work there suited; the caught walk out, sleepers wake, the downed
     carried by the suited; the harm and the vacuum wound; pods refusing;
     the refill (life support taken as always working); the tint, the
     hover line, the alert, the words in the opening and the tutorial.
     Proof: soaks identical; the tutorial and `expedition_opening` play
     through; new tests and the `air` script.
2. **Life support and its job.**
   - *Inert first:* the condition saved on the ship (save version), at
     full and never worn; the Life support job in data with nobody able
     to take it (not wanted). Proof: as above.
   - *Then:* wear by people awake, the floor, stale air and slower refill,
     the job taken and kept, the engine cover group, "Air: N" in the
     header, the descriptions. Proof: soaks identical; posts tests.
3. **Failing.** No unit aboard (claimed, launched, taken apart): the
   reserve, its alert, every room without air after it, the emergency
   suit-up, the claim and yard warnings, ships out of sight's reports.
   Proof: soaks identical; claim and yard tests.
4. **Later, with ship combat:** hits that open breaches and damage the
   unit; the unit's repair order.

### Art

No new art is needed to build it. Would help (sessions draw none;
stand-ins named, `ship_stations_art.md`):

- **A "no air" emote** (16x16, `emotes`): stand-in the existing
  red-cross hurt emote.
- **An airless floor overlay** (optional, 32x32 on `tiles_hull`): stand-in
  a tint drawn in code.
- **A failing life support unit:** stand-in the unit's dark look
  (`ship_stations_dark`, row 96).
- **The Life support job icon** is drawn (`assets/interface/icons.png`,
  row y = 64, x = 160) and, like 2a's, unused: no job has an icon in the
  game yet.

### Questions for the owner

Answered 2026-12-20: "Approve with 7 alt" (decisions 23 to 31).


1. **What a room is:** the hull's rooms, its doorways holding air as
   seals people walk through, and on other ships the spaces walls and
   doors close in; a breach empties its room at once, and it refills an
   hour after its last breach is patched? *Recommended.* (Alternative:
   air follows open floor, with a pressure door added on every hull
   doorway.)
2. **The harm:** a health every 4 turns (death in about an hour of the
   day), and on getting out a vacuum wound by the share of health lost?
   *Recommended.* (Alternative: a breath clock, then death or down, no
   wound.)
3. **What people do:** never walk into an airless room unprotected; work
   there suited from the rack; anyone caught walks out, sleepers wake;
   nobody suits up in the outfit unordered except when no room with air
   is in reach? *Recommended.* (Alternative: no exception: the outfit by
   order only, even when the whole ship's air is gone.)
4. **Who:** pods keep their sleepers safe and will not open into a room
   without air; prisoners walk out to air and are held where they stand;
   animals are harmed; robots and vacuum-proof bodies are not?
   *Recommended.* (Alternative: prisoners in a real cell stay put until
   moved as suited work.)
5. **Life support:** a unit in every hull's engine room; a condition worn
   by people awake aboard, settling at 50 unstaffed, stale air (a small
   mood, slower refill) below 70; it runs on auxiliary power?
   *Recommended.* (Alternative: no floor, so an unstaffed ship's life
   support fails in a few weeks.)
6. **Failing:** only with no working unit aboard (a claimed or launched
   ship without one, the unit taken apart) and, later, damage; a day's
   reserve, then no air anywhere until a unit stands? *Recommended.*
   (Alternative: a ship without a unit keeps stale air and never fails;
   failing waits for ship combat.)
7. **The Life support job:** the unit and the water reclaimer as posts,
   taken when the air wears below 70, Con with diligent and tireless,
   covering with the Engineer at half by the bridge's rule?
   *Recommended.* (Alternative: a looser rule where an idle Engineer
   tends the unit at half without a second Engineer.) **Decided: the
   alternative** (decision 29).
8. **The opening and the tutorial:** move the colony ship's suit rack
   (and the outfit's locker) out of the engine room to the crew's pod
   room; breaches unchanged; taught in words, no new step?
   *Recommended.* (Alternative: leave the rack, and let the first person
   dash in unsuited for a suit.)
9. **Where:** the player's own ships only, in view or out of sight; not
   rival decks, derelicts before claiming, stations or yards; a failing
   life support and someone caught without air stop a fast forward?
   *Recommended.* (Alternative: air on every ship deck, rivals' too.)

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


## As built (stage 2b, build stage 2: life support and its job)

Built 2026-12-21 on `claude/ship-stations-2b-stage2-8b48eb` from dev
3a843d6. Commits: 85f9ca2 (the saved condition, the units, the job and the
tuning, none of it acting; save version 13), ec7ed9e (the behaviour),
b2fb7ab (the night shift), 7f112b2 (the empty shift filled first), then
this section. Developer docs: `the_ship.md` "Life support", `lives.md`
(jobs), `vmtest.md`; player docs: `colonists.md` "The ship's jobs" and "Air
aboard", `star_map.md`. Every number and line is DRAFT.

### What was built

- **A life support unit in every hull's engine room** (decision 27). Only
  the colony ship had one; the science vessel, military ship, exploration
  ship and transport gained theirs in `data/hulls.json`.
- **A condition** (`Ship.AirWear`, saved), worn by the people awake aboard,
  docked or under way and on auxiliary power, settling at 50 unstaffed. The
  dashboard's header shows "Air: N" beside "Drive: N" while a point or more
  is worn; the Ships tab's row does not.
- **Stale air** below 70: a mood of -2 on everyone awake aboard, and a
  patched room takes twice as long to refill (from the look at which the air
  is stale, so a refill under way slows or quickens with it).
- **The Life support job** (decision 29): posts the unit and the water
  reclaimer; Con, diligent and tireless; a day and a night shift as the
  bridge (6 to 18, 18 to 6); taken by choice only while
  the air is stale and a post is in reach; nobody's dislike; set by the
  player at any time, labouring on the ground.
- **The looser cover** (decision 29, the owner's by approval): an idle
  Engineer stands at the unit at half, no second Engineer needed.
- **The mirror** (the design's reading of decision 13, not the owner's
  words): an idle Life support officer stands in the engine room at half (1.5
  a day on the drive, 2.5 on the shield).
- **The keep:** life support below full counts in the Engineer's, the drive
  or the shield below full in Life support's.
- **A ship with no unit** (claimed, launched without one, the unit taken
  apart) has no condition: its air is as on dev at 3a843d6. Every room with
  no breach has air, a patched one refills in 750 ticks, no stale air, no
  "Air: N", nobody drawn to the job.
- **Save version 13:** a ship's `air_wear`. As at every version before, an
  older save (12) is refused on load, with the line that it is from an older
  version.

### Numbers (all DRAFT; `generation.json` `travel.stations.life_support` unless said)

| What | Number |
|---|---|
| Wear (`wear_per_awake`) | 0.25 a day for each person awake (1 for every 4) |
| Life support at the unit the whole day (`per_day`) | 4 a day; cover (`cover_share`) 2 |
| Floor (`floor`) | 50 |
| Stale below, and the job taken up (`mark`) | 70 |
| A refill on stale air (`stale_refill_mult`) | 2 times `refill_ticks`: 1,500 ticks |
| Stale air's mood (`data/lives.json` `stale_air`) | -2, 750 ticks, renewed while it lasts |
| An idle person goes to a post (`workPoint`, in code: the header's first point, not a tuning) | at 1 point worn, stays until full |
| Shift; stat; traits (`data/lives.json`) | 6 to 18 and a night shift 18 to 6 (half each, as the bridge); Con; diligent, tireless |

### New strings (DRAFT)

- The job "Life support" and its description; the Engineer's description
  gains "With both at full, tends life support at half a Life support
  officer's worth."
- The unit's and the water reclaimer's descriptions
  (`ship_stations.json`, `build.json`).
- "Air: N" (the header), "Stale air" (the mood).
- Player docs: `colonists.md` (the ship's jobs; Life support under Air
  aboard), `star_map.md` (a clause on "Air").

### Choices on build details

- **Who wears it:** everyone aboard not in a pod: the crew, children,
  prisoners, and sleepers in beds. Not robots, nor animals.
- **The exploration ship's engine room** (4 by 5) had no free tile that kept
  its corners in reach (the opening breaches them), so its auxiliary
  generator and power board moved down a tile and the unit took the
  generator's side. Nothing else on any hull moved, and no random draw did.
- **No walking to and fro:** the drive under way always wears a sliver, so
  an idle person is called at a whole point and stays until full. An
  Engineer on a ship under way so shares their shifts between the drive and
  the unit.
- **Someone standing in gives way** when one of the post's own job stands
  there. (The bridge's rule, unchanged, sends the officer elsewhere.)
- **The mood is timed,** renewed at each look, so it ends within the hour for
  someone who beams down.
- **A unit in a room without air** works; nobody unprotected can stand at it.
- **A reclaimer with no unit aboard** opens the job and holds up nothing.
- **A unit taken apart** freezes the condition; a new one takes it up there.

### What differs from the design, and why

- **"Holds sixteen awake" takes two officers.** The rate, 4 a day, counts a
  post staffed all day. On the design's one shift (8 to 18) one officer
  staffed it 41% of the day and a full crew always ended on stale air.
  Put to the owner as built in ec7ed9e; their answer, 2026-12-21: "Add a
  night shift". Now, over simulated days with nobody hungry: one officer
  49% (about eight awake), two on opposite shifts 98% (about sixteen), two
  on one shift 57% (about nine). Twelve awake from stale air, jobs left to
  them: a second took it up within a day on each of four seeds, and on
  three the two were on opposite shifts by the second day and the air
  recovered; on the fourth both worked days and it kept wearing.
- **The empty shift is filled first.** Asked whether people choosing these
  jobs should, the owner, 2026-12-21: "Fill the empty shift". For Life
  support and the three bridge jobs: nobody chooses the job while someone
  of their own shift holds it and the other shift has nobody; of two on one
  shift, one gives it up at the next dawn. It draws no more people to the
  job than before, and does not bind the player. The same four crews of
  twelve all had both shifts by the third day and recovered; crews of six
  still settle on one officer. This eases stage 2a's known problem of two
  Pilots on one shift, but for a pair the player sets.
- **Below 100 the job is for good.** Someone awake is always wearing it, so
  a chosen Engineer or Life support officer who keeps the job "while below
  full" seldom gives it up. Built as the design says; left for later, below.

### Left for later

The owner, 2026-12-22: "Let's add that as a todo for later." It is in
`todo.md`, "Small leftovers"; until then it stays as built.

1. **When an Engineer or Life support officer lets the job go.**
   Recommended: the Engineer's keep counts life support only while nobody
   holds the Life support job, and the reverse, so one of the two is kept and
   the other goes back to work. Main alternative: as built, both kept while
   anything is below full.

### Not built

- Failing, the reserve, its alert, the emergency suit-up, the claim and yard
  warnings, reports out of sight (build stage 3, decision 28).
- The tutorial's help page naming the ship's jobs (decision 21, a pass of
  its own). The tutorial is unchanged.

### Art needed

None. The unit's and the reclaimer's sprites are stage 1's; the Life support
job's icon is drawn (`icons.png` (160, 64)) and unused, as the other jobs'.

### Tests

- `internal/game/life_support_test.go`: the wear on auxiliary power, the
  floor, staffed and covered; 12 days at 3 awake leaves 91 and wants nobody;
  the mood and its end; the refill's time fresh and stale; no unit, no
  condition; the job taken up on stale air and worked; an idle Engineer at
  the unit at half, called back by the drive, relieved by an officer; the
  mirror; the day and the night officer each at the unit; the empty
  shift filled first; the header and the Ships row.
- Changed: `hulls_test.go` (a unit in every engine room), `ship_posts_test.go`
  (five jobs open aboard, nobody's dislike), `ships_save_test.go` (the
  condition comes back from a save).
- vmtest `life_support` (new, seed 915); state `posts` gains `air` and
  `stale`; `debug air wear <n>`.

### Checks

Logs in `.claude/checks/<commit>/` of the main checkout.

- **On ec7ed9e, once each:** `make test` passes (737 game tests, 183
  campaign tests; 7m 22s on a busy machine), `make vmtest-all` 104 of 104
  (4m 30s), `make vmtest-check` ok, `make soak` passes (8m 51s) with
  every table identical to 583329e's.
- **On b2fb7ab (the night shift):** `make test` passes (738 game tests, 183
  campaign tests; 3m 52s), vmtests `life_support` and `ship_posts` pass. No
  soak: it changes only the hours of a job worked aboard a ship, and no soak
  has a life support unit.
- **On 7f112b2 (the empty shift first):** `make test` passes (739 game
  tests, 183 campaign tests; 3m 15s), vmtests `life_support`, `ship_posts`,
  `ftl_journey` and `ships_travel` pass, `make soak-expedition` passes, its
  table identical to 583329e's (the quick soak wakes nobody, so it does not
  play the rule; the tests and simulated crews do). The other soaks not run:
  the rule asks only aboard a ship whose post wants someone.
- **On 85f9ca2 (none of it acting):** `make test` passes, `make vmtest-all`
  103 of 103. Its soak was stopped part-way: `CLAUDE.md` asks for the long
  checks once, on the final commit. That commit's rows did not move, so it
  was not needed.
- **vmtest states, 3a843d6 to 85f9ca2:** 84 scripts identical. In 18 only
  the new job's button in the Lives tab's list or the new unit among the
  stations in view. `ship_posts`'s first journey is 30 ticks longer at its
  frames, and people stand elsewhere: the script puts its helm in the
  military ship's engine room, where the unit now stands (the likely cause,
  not traced step by step).
- **vmtest states, 85f9ca2 to ec7ed9e:** 95 identical; in 8 only the `posts`
  readout (`air`, `stale`, and the drive and awake limit listed with them in
  two). `life_support` is new.
- **The tutorial and the opening** never draw a Life support person.

## As built (stage 2b, build stage 1: air in breached rooms)

Built 2026-12-20 on `claude/ship-stations-2b-note-2b0c6b` from dev d836ac9,
alongside the enviro outfit build (the owner: "I was under the impression
this can be worked on in tandem", then "Start now"). Commits: ead983b (the
compartments and the air map, read by nothing; the vacuum wound kind,
given to no one), c61408a (the behaviour), 7476d3c (finding compartments
only when something changes), 0baddbb (vmtest), df1f9bf (docs), 78cdb0f
(air asks a suit only of one who breathes). Developer
docs: `the_ship.md` "Air aboard", `vmtest.md`; player docs:
`colonists.md` "Air aboard". Every number and line is DRAFT.

### What was built

- **Compartments** (decision 23): on the player's ships only (decision
  31), the walkable floor parts by walls, rubble, door entities (open or
  shut) and the hull map's doorways (seals people walk through); stairs
  join decks. One open to space (a breach), onto a tile with nothing to
  stand on, or to the level's edge has no air, and empties at once.
  Patched, it refills after `refill_ticks`. A doorway or door has air
  while a room beside it has. `internal/game/air.go`; the map is
  `world.Level.Air`, not saved.
- **Kept out, suited work** (decision 25): one who breathes (a person or
  a kept animal) and does not resist vacuum never steps from air onto a
  tile without it (the route and the step); work on a tile without air is
  suited work (`TaskInVacuum` widened, as hull breach stage 1 foresaw);
  posts in such a room are out of reach.
- **Walking out** (decision 25): caught without air, a worker drops their
  task (a sleep ends) and walks to the nearest tile with air; a prisoner
  walks out and is held where they stand.
- **The harm** (decision 24): a health every `harm_turns` of a body's
  turns without air; getting out, a **vacuum** wound named by the share of
  health lost (the wounds system's thresholds); a death "of lack of air".
- **Pods** (decision 26): a pod without air will not open or take a
  sleeper ("no air in this room"); its sleeper is safe.
- **The colony ship's suit rack** (decision 30) stands in the crew's own
  pod room, not the engine room the opening breaches.
- **What the player sees:** a blue tint over tiles without air; the
  hover's Room line "Engine room (no air)", "(refilling)"; the alert "NO
  AIR: ENGINE ROOM" (or "NO AIR: 2 ROOMS") under the breach line.

### Numbers (all DRAFT; `generation.json` `travel.stations.air`)

| What | Number |
|---|---|
| Health lost without air (`harm_turns`) | 1 every 4 of a body's turns (a turn about 10 ticks): from 20, about 800 ticks |
| Refill after the last patch (`refill_ticks`) | 750 ticks (an hour of the day) |
| Vacuum wound | by health lost in the exposure: under a fifth none, a fifth minor, 35% serious, half grave (`data/wounds.json`); slows work, walking and carrying; its mark, weak lungs |
| Compartments looked at | every `sample_ticks` (10), found again only when a tile in the ship's bounds or a door changes, or while a room refills |

### What differs from the design, and why

- **Life support units on the four hulls** (design stage 1's inert part)
  moved to build stage 2, with the rest of life support: here a unit would
  do nothing, and stage 1's rooms refill as if life support works.
- **The opening's and the tutorial's words** (decision 30) waited for the
  outfit build and were written after `dev` (838f9bd) was merged, on top
  of its texts (DRAFT): the first-run message ("…open to space, and the
  room has no air until it is patched: nobody goes in unprotected."), the
  tutorial's `patch` step (the room shows blue, work there is suited, it
  refills within the hour), the Field Manual's `suits` topic (a paragraph
  on air), the Patch order's description and `hull_patch`'s.
- **The colony rack's tile** (the hull's (20, 6), the crew's pod room's
  bottom right, off its doorway) was agreed with the outfit session, which
  moves the rack to the same tile and puts its suit locker beside it at
  (19, 6); the two builds' edits to `data/hulls.json`,
  `internal/ship/hull.go` and `hulls_test.go` should then match or merge
  trivially.
- **Who breathes** is a rule in code (`components.Breathes`: a person or a
  kept animal), not a data list.
- **A forced airlock holds air** like any door (the design had a
  derelict's forced airlock open to its gantry): a door entity always
  seals. Simpler, and a claimed derelict is not stage 1's.
- **The refill and an exposure under way are not saved:** a load starts
  a refill again, and a person's count of health lost restarts (so a long
  exposure across a load names a smaller wound). No save version change.
- **Air asks a suit only of one who breathes** (78cdb0f): with
  `TaskInVacuum` widened alone, the grey saucer's crew (who do not
  breathe) could no longer take their own work laying hull out into
  space, and `TestGreyHull*` failed on df1f9bf. The suit rule now asks for
  a suit on a tile without air only of one who breathes and is not
  protected; a tile open to space is as before.
- **Finding compartments every look** slowed a fast-forwarded journey
  (`TestJourneyFastForward` failed on ead983b under `make test`'s load);
  7476d3c finds them only when a hash of the ship's tiles and doors
  changes.

### Not built (later stages, or open)

- Life support, its condition, the Life support job and the Engineer's
  cover (build stage 2); failing, the reserve and the emergency suit-up
  (build stage 3); reports from a ship out of sight beyond the death line
  (stage 3).
- **Carrying the downed out by someone suited:** a carry is not a queued
  task with a tile, so the suit rule does not reach it; an unprotected
  carrier cannot route into the room, and the downed person dies there.
- A person's own "No air" line in the Who tab (the hover's Room line and
  the emote stand in).

### Known problems

- **Going to the pods takes a little longer** on the colony ship: the
  rack now stands in the crew's pod room, and in `ftl_pods` and the
  tutorial the crew reach their pods 30 ticks later (two of them in the
  other order). The outfit's suit locker beside it will crowd that corner
  more.
- **The drive's repair is suited work while the breach is open** (see
  Checks), and slow; in the tutorial no longer (decision 32): the new
  `patched` step has the breach patched before the landing, and the
  repair is done in air (1,495 ticks in the vmtest, against 11,545 with
  the breach open and about 1,950 on dev before air). Outside the
  tutorial a player who repairs before patching pays the same cost.
- The order's "Waiting" line for a task on a tile without air reads the
  suit rule's reasons (no suit free, nobody can wear one) even for a
  taker that does not breathe.

### Tests

- `internal/game/air_test.go`: every hull's compartments (a sound ship
  has air; a breach empties the engine room alone, its doorways and the
  rooms beside keep air; patched, it refills after `refill_ticks`); a
  door seals, a room open onto space has none; the unprotected have no
  route in and a suited person has; work at the drive there is suited
  work; one caught walks out with no wound; held there, health is lost, a
  serious vacuum wound on getting out, a death of lack of air; a pod
  without air will not open.
- Changed: `hulls_test.go` (the rack in the start room or the crew's pod
  room, never the engine room); `internal/ship` (the built-in colony map).
- vmtest `air` (new, seed 21): frames `no_air`, `no_air_hover`, `suited`,
  `refilling`, `air_again`; state `air`. `ship_alerts` asserts the NO AIR
  line between the breach and auxiliary power lines.

### The merge of the enviro outfit (dev 838f9bd)

Merged in 737ff1b. Conflicts only in docs and `hulls_test.go`, whose two
rules for the rack were one rule (the outfit's kept: the start room or the
crew's pod room, never the engine room). The colony ship's rack and
locker were already on the same tiles. What the outfit changes for air,
checked against its "As built":
- **Crews woken aboard are in uniform,** so they are unprotected: air
  harms the player's crew from the first minute, as designed. A party
  beamed down in the outfit, and anyone ordered to Suit up, is protected.
- **Protection is the full set:** `ResistsVacuum` reads the outfit's set
  skill, so a partial set (beamed down over other armour) does not keep
  out a room without air. Air needed no change.
- **The soaks' crews are spawned aboard dressed** (the outfit's finding),
  and their ships have no breach, so air should not reach them.
- **Nothing else in the design moves.** Point 3's emergency exception
  (stage 3) can use the outfit's Suit up order as written.

### The tutorial's `patched` step (decision 32)

A step `patched` between `vat` and `beam_party` (39 steps): "Patch the
breach" (DRAFT text: the breach is patched and the suit back on its rack
before anyone goes down, the Labourer does it suited once their sleeping
hours are over, hover the breach to see why it waits, make a Labourer if
there is none). It passes on `ui.breach_patched`: no breach aboard and no
suit worn. Waiting for the suit too was found in the vmtest: without it
the patcher was beamed down at once in the ship's suit, which ended up in
the site's store, and the run's later steps went off course (the research
lab never built). `ship:breach` frames the breach when its Patch is
already ordered. Tests: `TestTutorialWalkthrough` (a Labourer patches and
hangs the suit back before the landing), `tutorial_data_test.go` (39
steps); vmtest `tutorial` (frame `s04c_patched_waits`, the breach patched
by tick 917 and the suit back before `beam_party`).
Checks on c312a52 (logs in `.claude/checks/c312a52/`): `make test` passes
(08:20 to 08:23); `make vmtest-all` 103 of 103 (08:23 to 08:27). No soak:
the tutorial is off in every soak, and nothing else changed. vmtest states
against e8f52ba: `tutorial` differs in play; `incident` (a tutorial run)
only in its state's `tutorial.count` (38 to 39); every other script is
identical.

### Airlocks, a claimed ship's breaches, and the saucer (decision 34)

Found when the owner asked if the branch was ready to merge: a claimed ship
had no air anywhere inside, with nothing listed to patch, and the grey
saucer was read by the colony hull's rooms.

- **The holes in a boarded hull** are torn by its script (`crashed_ship`,
  damage 1), as plain floor. `finishBoardedHull` (`ship_airlocks.go`) makes
  each tile of them a `hull_breach` as the deck is built, and puts one
  sealed airlock in the outer wall (aft first, as a derelict's). It draws
  nothing from the random source. At most 18 breach tiles in 240 hulls
  tried, 2 metal each to patch.
- **Claimed,** the ship has no air until patched. The claim's line says so,
  with how many breaches and who of the player's aboard has neither a full
  outfit nor a suit; the HULL BREACH and NO AIR ABOARD lines show. All words
  DRAFT.
- **Aboard before the claim** (decision 35): every loaded deck of a ship
  that is not the player's has an air map (`MainState.deckAir`,
  `stepDeckAirs`), so the holes, the tint and the hover's "(no air)" are
  there from boarding.
- **Going aboard without protection:** the outfit fills only empty slots, so
  someone in other armour lands unprotected. Anyone beaming down to, or
  moving across to, a deck without air who is not protected takes a space
  suit from the racks over what they wear; with none left they stay, and
  are told why. A suit is never taken off where there is no air.
- **A rival's crew** wear the outfit. A military ship's wear marine armour
  from the hold in place of a piece, which would have suffocated them (and,
  before decision 35, killed them as prisoners once the ship was claimed):
  they wear a space suit over it.
- **The five hulls:** one each in the engine room's outer wall
  (`airlock` in `data/hulls.json`; the built-in colony map's too). For the
  look: it is locked, nobody goes out by it, and it holds the air. No random
  draw moved; entity IDs given after it are one further along.
- **A ship from an older save** whose deck has plain gaps gets airlocks in
  them on its first tick (`fitClaimedAirlocks`, decision 33's), so nobody
  living aboard loses their air to a load.
- **A derelict's gantry** is outside the hull: without air and tinted, but
  no alert. A breach beside it is patched as wall (`workerai.OutsideHull`).
- **Breaches are listed on any deck** (a claimed ship's is not deck 0), and
  drawn lit: above the lowest deck the hole was drawn black.
- **The saucer** is read by its own walls. It loses its air while its hull
  stands open to grow; the tint and the alert show only while someone who
  breathes is aboard, since the greys do not.
- A claimed ship has few inner doors, so one breach can empty most of it;
  doors the player builds part it.
- The tint was far brighter than meant (a colour given in the wrong form);
  softened.
- **Watch in play:** two suits on a colony ship's rack is how many can
  board in other armour at once.
- Tests: `ship_airlocks_test.go` (every boarded class over 40 seeds, 420
  derelicts, a claimed ship end to end, an older one, the five hulls, the
  saucer, a party boarding dressed, bare and with the racks empty, each
  rival vessel's crew), `ship_test.go`; vmtest `ship_claim` and `derelict_adrift`.

### Checks

**On 583329e, the final code** (2026-12-21; logs in
`.claude/checks/583329e/`): `make test` passes (19:10 to 19:13; the game
package 729 tests, campaign 183); `make vmtest-all` 103 of 103 (19:13 to
19:17); `make vmtest-check` ok; `make soak` passes (19:17 to 19:25), every
row and PASS line identical to 5a0f9ef's. vmtest states against c312a52's
(before the airlocks): 62 scripts identical; the rest show the new airlock
in view, or the air of a boarded or claimed ship. The three `prisoners_*`
play slightly differently (where people stand, who is taken first: the
holes are breaches now). In `lives_ties` a grief names another ID for the
same person: IDs are given in order and the airlock takes one.

**After the merge, on e8f52ba** (2026-12-21, the machine otherwise
quiet; held the night before on the owner's word, run on "run checks"),
logs in `.claude/checks/e8f52ba/`; the baseline is the outfit's
`.claude/checks/5a0f9ef/` (dev's code) and a `vmtest-all` of dev 7fec143
(docs only after 838f9bd) in `.claude/checks/7fec143/`:

- **`make soak`** (07:28 to 07:36): passes; every table row and PASS line
  identical to 5a0f9ef's. Stage 1's behaviour moves no soak: no soak's
  ship has a breach, and nothing on a site has an air map.
- **`make vmtest-all`** (07:25 to 07:28): 103 of 103. **`make
  vmtest-check`**: ok.
- **`make test`** (07:23 to 07:25): every package passes but one test,
  `TestBeamDownInTheOutfitAndBack` (the outfit's), which panics in
  `newGame` with no map definitions loaded. It fails the same way run alone
  on dev, so it is an order dependence of that test (it passes only when a
  test before it in its shard has loaded the maps), not this build's.
  **Fixed in 36047b0** (the owner: "Fix it here"): its `beamRun` loads the
  maps and scenarios (`withSites`). On 36047b0 `make test` passes in full
  (07:51 to 07:54, the game package 720 tests, campaign 183); the change is
  a test file only, so the vmtest and soak logs of e8f52ba stand.
- **vmtest states against dev:** 90 scripts identical (`ftl_pods` among
  them now: the outfit moved the rack too). Thirteen differ: ten only by
  the `air` state and the NO AIR line, some also by the first-run message's
  new words (`derelict_adrift`, `enviro_outfit`, `expedition_setup`,
  `hull_breach`, the three `prisoners_*`, `race_greyish`, `ship_alerts`,
  `ship_claim`), `air` is new, and two play differently:
  `expedition_opening` and `tutorial`. In both the breach is still open
  when the drive's part comes aboard, so fitting it in the engine room
  without air is suited work: two people suit up from the rack.
  `expedition_opening` restores the drive 993 ticks after the order
  instead of 273. **The tutorial's `repair_drive` takes about 11,500
  ticks instead of about 1,950** (the drive restored at star tick 16,801
  for 7,201); the crew go on to sleep rough that night, and every clock
  after differs, the script still passing. Most likely the suited work
  (three quarters the rate, half the carry) ran into the end of the
  shift; not traced further.

Before the merge:

Logs in the main checkout's `.claude/checks/<commit>/`; the baseline is
dev d836ac9 (its code is ed84fea's: soak and test logs in
`.claude/checks/ed84fea/`, a `vmtest-all` run in `.claude/checks/d836ac9/`).

- **ead983b proved identical** (the air map read by nothing): `make soak`
  every table row and PASS line identical to the baseline's; `make
  vmtest-all` 101 of 101, every state of every script byte for byte the
  same as dev's. `make test` failed one test, `TestJourneyFastForward`
  (finding compartments every look slowed fast forward under load); 7476d3c
  fixed it.
- **On 78cdb0f** (the code; this section is docs only): **`make test`**
  passes (the game package 710 tests, campaign 183); **`make vmtest-all`**
  102 of 102 (the new `air` among them); **`make vmtest-check`** ok.
- **The soak was not run past ead983b,** on the owner's word ("Hold off on
  the soak portion"). No soak has a player's ship with people aboard, and
  the only change that reaches a rival's site is the suit rule's, which
  asks nothing new of anyone on a site (no level there has an air map).
- **vmtest states against dev:** 89 scripts identical. Thirteen differ:
  ten only by the new `air` state and the NO AIR alert line
  (`derelict_adrift`, `expedition_opening`, `expedition_setup`, the three
  `prisoners_*`, `race_greyish`, `ship_claim`, `ship_alerts`, which also
  looks at the moved rack, and `air` itself is new); `hull_breach` (the
  camera on the moved rack, and the Labourer's longer walk to it moving
  every clock after); `ftl_pods` and `tutorial` (the crew reach their pods
  30 ticks later past the rack; two go in the other order). **Corrected
  2026-12-21:** this said a claimed ship's tiles without air were a docking
  deck outside its hull. They were the whole inside of the ship, and the
  grey saucer's too, seen when the frames were opened; fixed (above). Every script plays through.

## As built (decision 36: rival ships start sealed)

Decision 36 replaces the part of 34 that made a boarded ship's holes hull
breaches. Everything 34 and 35 say of derelicts, the five hulls and the
player's saucer stands.

- **The hull:** its script (`crashed_ship`) is unchanged and still tears
  gaps. `finishBoardedHull` (`ship_airlocks.go`) now closes each with hull
  wall, then puts in the one sealed airlock, aft first. So a rival ship has
  air from boarding, before the claim and after it.
- **Rubble in the outer wall** (some 4 tiles a hull) becomes wall too. It
  held the air, but dug out it left floor open to space that is no breach:
  no alert, and nothing to patch. Rubble inside the ship stays.
- **Seeded generation:** no random draw and no entity ID moves (one airlock
  as before; the suits taken out were never placed on the level, so had no
  ID). The airlock itself stands elsewhere on some hulls (39 of 240 tried):
  the closed wall can offer a better place aft.
- **The claim's line** says nothing of the air on a sealed ship, and no HULL
  BREACH or NO AIR line shows. No words were changed: the same line still
  tells of a claimed derelict, or of a ship holed in an older save.
- **A military ship's crew** no longer wear a space suit over their marine
  armour. A party member in other armour, or bare, takes no suit aboard a
  ship with air, and is not refused (`protectForDeck`, unchanged).
- **The party** beams aboard at the west end as before; the airlock is no
  way in or out.
- **Older saves:** a deck already built keeps what it has. Built between
  decisions 34 and 36, it keeps its breaches (and its crew their suits) and
  is patched as before. Built before 34, its gaps are closed with airlocks
  once it is claimed. A ship boarded from now on, in any save, is sealed.
- **Tests:** `ship_airlocks_test.go`: every boarded class over 40 seeds (one
  airlock, no gap, breach or outer rubble, one closed compartment, so every
  room is reached from every other), a claimed ship with air, a party
  boarding bare and in marine armour, each rival vessel. The tests of a
  ship without air hole the hull themselves (`holeHull`). vmtest
  `ship_claim` asserts no alert, no breach and air everywhere.

Checks on 7504941 (2026-12-21; logs in `.claude/checks/7504941/`; another
session's checks running beside them): `make vmtest-all` 103 of 103 (23:11 to
23:17); `make test` passes (23:17 to 23:26; the game package 731 tests,
campaign 183). States against a run of dev 3a843d6: 99 scripts identical;
`ship_claim` and the three `prisoners_*` differ only in the air, the breaches,
the alerts and the claim's line. No soak: only `materialiseBoarding` calls
what changed, and no soak boards a ship. No `vmtest-check`: `vmhook.go` is
untouched.

**The airlock is still one locked door.** Shown it, the owner said an airlock
is the space between an outer and an inner door, and to wait for the life
support build before fixing it. Built after that: see the next section.

**The owner's answers** (2026-12-21): "keep the hangar doors, leave the crew
suits for ship combat". So a warship hull keeps the three blast doors in its
hangar's outer wall, and whether a military crew needs protection when its
hull is opened is settled when ship combat is designed.

## As built (airlocks are chambers)

The owner, 2026-12-21, shown the single door: "That's not an airlock though.
If that door opens anyone in the bed would suffocate. An airlock is the space
between the outer door and the inner ship. Like a pressurization chamber in an
underwater research station." On 2026-12-22, shown the chamber on a rival scout
and the colony ship: "Yes, finish it".

- **What it is** (`ship.SealedAirlock`): an inner door in the hull's outer
  wall, a chamber of 3 by 2 tiles built out from the hull, and an outer door
  across from the inner one. No room loses floor. The hover names it
  "Airlock" (DRAFT).
- **Where:** the five hulls, off the engine room, at the same wall tile as
  before; and every boarded ship, aft first.
- **Air:** the chamber is a compartment of its own. With the outer door gone
  the chamber alone is open to space; the ship is only with both gone.
- **Both doors are locked.** Nobody goes in or out, the party still beams
  aboard, and the air does not cycle. Using it is a later step.
- **Not changed:** derelicts (one door, with the gantry outside it: the
  party's way in) and ships already in a save, which keep their single door.
- **Seeded generation:** no random draw moves; an ID given after the airlock
  is one further along, for the second door.
- **Tests:** `ship_airlocks_test.go` (`checkChamber`: every boarded class over
  40 seeds, the five hulls), `hulls_test.go`, `ship_test.go`.
- **Checks:** on the owner's word ("Don't run the full suite of tests that
  take 25 minutes"), only the ship package's tests, the game tests on
  airlocks, hulls, air and claims, and the vmtest scripts that show a hull. No
  full `make test`, `vmtest-all` or soak.

## Using the airlock: design note

The owner's thought, 2026-12-22, in their words:

> 1. order outer door opened (or forced open)
> 2. airlock chamber depressurizes and loses air
> 3. close outer door
> 4. airlock chamber repressurizes and air is restored
> 5. open inner door and enter ship.

Everything below is the build's reading and proposals, not the owner's words.

**What each step has to build on** (checked in code at 685f3b8):

| Step | There today | Missing |
|---|---|---|
| 1. Open the outer door | A dead door is forced open by a click, as repair work (`derelict.ForceDoor`), on derelicts. A door opens by itself for its own faction unless locked. | An order to open one door; forcing a locked, working door that is another's |
| 2. The chamber loses air | A compartment open to space has no air, at once; the harm, the tint and "(no air)" follow. The chamber is a compartment of its own. | An open door does not count: `findCompartments` seals at every door, open or shut, and `airSignature` does not see one open |
| 3. Close the outer door | A door its own faction opened shuts when nobody of theirs is beside it | An order to close it; a forced door stays open for good, so could never cycle |
| 4. The chamber refills | A closed compartment refills after `refill_ticks` (750, about an hour) | A shorter time of its own for six tiles (DRAFT number) |
| 5. Open the inner door | As step 1 | The rule that one door opens only with the other shut and, for the inner one, with air in the chamber |

Leaving the ship is the same in reverse.

**The change to take care with** is an open door joining the air on its two
sides. Kept to an airlock's two doors, no other door in the game changes.
Every door would mean a breach empties the next room whenever someone walks
through.

**Forcing both doors** would open the ship to space: the danger the owner
named ("anyone in the bed would suffocate"). It falls out of the same rule
and needs nothing more built.

**Questions for the owner**

1. **Answered** (2026-12-22): "Through the airlock". Asked whether the party
   should board through the airlock or keep beaming inside. So they beam onto
   a gantry outside the outer door, as on a derelict, and come in by the
   airlock. This replaces the party beaming inside a rival ship (decision
   36's build). What follows from it: the gantry is open to space, so anyone
   boarding needs the full outfit or a space suit again (`protectForDeck`
   sees to it already), and the party can be held outside until the outer
   door is open.
2. **Answered** (2026-12-22), in the owner's words: "I think cycling an
   airlock should be automatic. If you open the outerdoor and close it the
   process of losing and air and refilling with air should happen
   automatically. Opening the inner door is an order that can be given to
   anyone. An order closes the inner door. It autocloses after awhile if no
   one is standing in or next to it."

   So there is no cycle order: the doors are ordered, and the air follows
   them. The build's reading, for the owner to correct:
   - **Orders:** Open and Close, on either door, done by anyone (no job
     needed). The owner names the inner door; the outer is taken to work the
     same way.
   - **Closing by itself:** either door, after a while (DRAFT number) with
     nobody in it or beside it.
   - **One at a time:** an Open order on one door waits until the other is
     shut, and the inner one also until the chamber has air again. Only
     forcing a door gets round this, and that can empty the ship.
   **Replaced** later on 2026-12-22, by the owner: "I'm thinking the airlock
   stuff is too automatic and we might be over engineering it. I just want a
   room with two doors. One that goes to space and one to the ship. It
   doesn't need any extra mechanic or automatic opening/closing other than
   the force commands. Ideally with the way things are designed already it
   should provide a buffer to allow things from outside the ship to enter
   safely. Closing the outer door lets the airlock refill with air, then they
   can safely open the inner door. I don't want something that makes it a one
   at a time with a command. The airlock should fit as many people as there
   are tiles in the airlock room (big or small, up to whoever builds or
   designs it) and then the player can order the door closed."

   Then, asked whether there would be inner and outer doors: "Ok, so it's one
   airlock door buildable and I use two of them to create the airlock
   itself?" (told yes) "Send it".

   So "It autocloses after awhile if no one is standing in or next to it" and
   the one-at-a-time reading above no longer hold. The air still follows the
   doors by itself.
3. **Answered** (2026-12-22): "Build, no alarm". Asked whether forcing the
   outer door should alert the rival's crew. So they notice only on sight,
   as before.

Left for the build unless the owner wants a say: whether it needs power, the
unused `airlock_console`, derelicts getting a chamber, the refill's length.

## As built (using the airlock)

2026-12-22, on the design note above and the owner's words that replaced its
answer 2.

- **One airlock door.** Opened and closed by order only; it never moves by
  itself and waits for no other door. It lets the air through while open; no
  other door does. Two of them round a room, of any size, make an airlock.
  Which one is onto space is read from what is beside it, not stored.
- **Orders.** A click on a shut one has it opened, on an open one closed,
  by anyone who can reach it, of any job. A close waits for the doorway to be
  clear. A rival's door onto space is locked against the player: the click
  has it forced (the work of a dead door, `force_work`), and after that it
  opens and closes to orders. Orders > Force a door does the same, and forces
  a dead door.
- **The player's risk.** With both doors open a boarded or claimed ship loses
  its air. Aboard the player's own hulls the doorways hold their seals, so
  only the engine room does. Nothing stops an order that does this.
- **Refill by size.** A closed room takes `refill_ticks_per_tile` (30) for
  each of its tiles, `refill_ticks` (750) at most: 180 ticks, about fifteen
  minutes of the day, for the hulls' six-tile chambers. Rooms of 25 tiles and
  up take 750 as before; the smaller rooms of the player's hulls take 600
  (20 tiles) to 720 (24), and one of 9 tiles 270.
- **Landing.** The party beams onto a gantry of 5 by 5 outside the outer door
  (`layGantry`, a derelict's), in space: anyone without the full outfit takes
  a space suit from the racks, or stays home. A hull with no room for one
  would land them inside as before; none of the hulls tried needs it.
- **No alarm**: the crew react on sight.
- **Building one.** The Airlock of the Doors menu, built aboard a ship, is
  this door. Built on the ground it opens by itself for its owners as it
  always has: bases, rival colonies and stations use it as a plain door. One
  built into a hull on a yard is a ground door too, and stays one once the
  ship is launched.
- **Going in together.** A ground click sends one person, anywhere in the
  game: it queues one order, which the first person free takes. Someone off
  shift (asleep, or in free time) takes none, so in a party with one person
  on shift that one walked to every tile clicked. Drafted people answer at
  any hour, one to a click. There is no order that sends several people at
  once, and none was invented (set aside, below). One fault was mended: a
  Move Here held up by somebody in the way counted as arrived, so whoever
  stood second at a door lost theirs; it now waits up to 40 of their turns.

**Open: not answered by the owner**

1. Refill time by the room's size, for every room: built so on the
   coordinator's recommendation. The alternative is a separate short time for
   airlocks.
2. Only airlock doors let the air through while open; ordinary doors keep
   their seal: built so on the coordinator's recommendation. The alternative
   is every door.
3. Whether a door built into a hull on a yard should become this one at the
   launch: not built. The build recommends yes, for those in the outer wall.

Set aside: an order to send a party (the build had recommended dragging a box
with Move Here). People walking themselves through replaces it, in the
coordinator's reading, not the owner's words; see the next section.

Not built: power, the `airlock_console`, a derelict's chamber. Ships already
in a save are as they were: single doors, and a deck boarded earlier keeps
its landing inside.

All new in-game text is marked DRAFT in the code. No art was needed; the
Open, Close and Force door orders have no icon of their own.

## People work the airlock themselves (not built)

The next piece after the airlock above: its own design note first, then a
build. The owner, 2026-12-22, after reading the build's report:

> This actually raises a question I hadn't thought about. In general this is
> a very indirect control style game and this is a more hands on feature. In
> general if this was being used because someone was exiting the ship to
> repair the outer hull or some structure outside the ship or station they
> should know how to navigate an airlock. For combat maybe this should be
> something similar. They know how to navigate the airlock, which itself
> functions as I described. It would be nice if they could group each other
> into the airlock if they have paths that require it but that could be a
> future feature. Think of it like people knowing how to operate an elevator
> in real life

Asked whether to merge the branch as the base first, or hold it until people
can work the airlock themselves: "Merge as base".

## People work the airlock themselves: design note

2026-12-22. Note only, nothing built. The owner's words are quoted in the
section above. Everything here is the build session's reading and proposals;
the five rules it starts from are the coordinator's proposal, which the owner
has not answered. Numbers and in-game words are DRAFT.

**In short.** The airlock stays a room with two dumb doors. A person whose
way goes through it opens a door, goes in, shuts it behind them, waits for
the air if they are coming in, and opens the next. The player orders the
work, not the doors. This pays at once when boarding a rival. **At home it
has nothing to act on yet:** nothing stands outside the player's hulls.

### What is true today (checked in code at 87b27ad)

Lines marked * were also run in a throwaway test, not kept.

- **A shut airlock door is locked, so no route goes through it**
  (`world.IsDoorPassableByFaction`); an open one is plain floor to everyone.
- **But the failure is not reported.** The planner can still return a way
  that ends at the door or cuts through the wall beside it, so the walker
  reads it as "somebody is in the way", not "no way there". A Move Here past
  a shut airlock door is marked done with the person still outside it.*
- **One function moves every worker:** `workerai.MoveTowardsTarget`, called
  by every task, meal, bed and errand. All it keeps is the planned steps.
- **The unprotected already keep out.** The planner and the step both refuse
  to go from air to no air (`path.entersAirless`, `airStepOK`). An unprotected
  person in the chamber may still open the outer door to an order.
- **There are two ways of suiting up.** By themselves: work on a tile without
  air has whoever takes it fetch a space suit from a rack and hand it back
  after (`needsSuit`, `returnSuit`). By order only: Suit up, on the Gear tab,
  for the enviro outfit from the suit locker. Decision 25 keeps them so.
- **Aboard a rival, a suit comes off for good.** Someone idle in a room with
  air, on a deck with no rack, puts it in their bag.* Nothing puts it back on
  from there, so they cannot go out again.
- **Opening the inner door early costs the ship nothing.** With the outer
  door shut, a chamber still refilling takes its air from the ship at once.*
  Only both doors open together empties the ship.
- **The air is looked at every 10 ticks**, about one turn of a person. A door
  opened and shut between two looks is not noticed: the chamber keeps its
  air.* People working doors quickly would hit this.
- **Outside the player's five hulls there is no floor.** Nobody can step out
  of the outer door, though a suited person is planned a way over the void
  and then stands still.* Hull Floor can be ordered there*, but the void
  beside the player's own ship is not counted as without air until the outer
  door opens*, so the order would not ask for a suit.
- **A rival's lock is not cleared by a claim** (`Held`); the game ignores it
  on the player's ships, but the worker code cannot tell whose ship it is.

### 1. Finding a way through

**Missing:** a planner that may go through a shut airlock door, and a record
of which doors make an airlock.

**Recommendation:** the air code already finds the rooms, so it also notes on
the level each room with two or more airlock doors, and its doors. For one of
the player's people the planner may then go through such a door at a price:
about 25 steps for the pair (DRAFT; roughly the wait), so any shorter way
round is taken. Never through:

- a rival's door not yet forced;
- a lone airlock door between a room and space, which has no chamber;
- a tile with no floor, for a walker who cannot fly.

The special case stays out of `IsDoorPassableByFaction`, which rivals and
directors share. A route that uses an airlock is searched again with the
planner's exact search, as one through a wall is now, so nobody cycles an
airlock the quick search only blundered into. A Move Here that cannot get
there says so instead of counting as done.

**Alternative:** plan in legs, a task to the door, one to the chamber, one
beyond. Every kind of task would need to know about legs.

**Whose:** the build's.

### 2. Going through

**Recommendation:** the work goes inside `MoveTowardsTarget`, so every task
gets it. When the next step is a shut airlock door, the turn goes on the door
instead of a step, and the task sees a person still on their way, as it does
for someone limping. **Nothing is remembered about where they are in the
cycle:** each turn it is read from the doors, the air and where they stand.

| Where they are | What they do |
|---|---|
| At a shut door, the other shut, the way clear | Open it |
| In the chamber, the door behind still open | Shut it, once nobody is in the doorway |
| Outside the chamber, its far door open | Wait |
| In the chamber, coming in, no air yet | Wait |
| Stepping out of the chamber, either side | Shut the door behind them in the same turn |

Somebody whose errand ends in the chamber leaves the door behind them as it
is, so the player can still gather people there by hand.

One rule covers the coordinator's 1, 2 and 4: **a person opens an airlock
door only if nothing but the chamber can lose its air by it, and nobody in
the chamber would be hurt.** Someone going out still waits if the chamber is
refilling from the last person.

**Interrupted halfway**

| What happens | What follows |
|---|---|
| Order cancelled, shift over, hungry | The next errand's way leads out of the chamber by the same rules |
| Nothing to do next | Aboard the player's own ship they walk back in, out of the chamber or from outside. A boarding party stays where it is |
| Knocked down in the chamber | Carried out by whoever carries the downed today, by the same rules |
| Dies or falls in a doorway | A body does not hold a door; someone downed does, until carried off |
| Game saved and loaded | The doors are saved; a refill starts again, as now |

**Also needed:** moving an airlock door makes the air look again at once.

**Alternative:** a stored "using the airlock" state with numbered steps. It
reads more simply, but each interruption above then needs its own mending.

**Whose:** the build's, except what a player sees: questions 1 to 3.

### 3. The coordinator's five rules, tested

1. **Never one door while the other is open: keep.** One gap: if the far door
   stands open and nobody can reach it, people inside wait. They say why, and
   an order on the near door gets past it, at the price of the air.
2. **Wait for the refill: keep, for another reason.** It does not save the
   ship's air (see above). It is what the owner described: "Closing the outer
   door lets the airlock refill with air, then they can safely open the inner
   door." It has a cost, worked out in point 6.
3. **Close the door behind them: keep, with one exception.** A door the
   *player* ordered open stays open until ordered shut; otherwise the first
   person through undoes the order. That is one saved mark on the door.
4. **The unprotected never go out: keep.** Mostly true already. New: nobody
   opens the outer door on an unprotected person in the chamber.
5. **Force and orders can still break these: keep for orders, change for
   forcing.** A forced door should not count as ordered open, or the party
   that forced it would wait for ever at the inner door. It stands open until
   someone in the chamber, going on in, shuts it.

**Whose:** the owner's: questions 1 to 3.

### 4. Who may use it

**Recommendation:** any of the player's people or robots, whatever their job.
Work outside is suited work by the existing rule: whoever takes it suits up
first and hands the suit back after. With no suit free it waits and says so
("every suit is in use"). Two mends:

- the void beside the player's own ship counts as without air, for those who
  breathe. The greys build their hull out into it and must not need suits;
- aboard a ship with no rack for it, a space suit stays on.

**Alternative** on the second: it comes off as now and goes back on from the
bag. They would work at full speed inside (a suit is 0.75 of it), but have
nothing on if the ship loses its air.

**Whose:** the owner's: question 4. The first mend is the build's.

### 5. A rival's locked door

**Exists:** Force, as an order; the crew react on sight only.

**Recommendation:** nobody goes through a locked door by themselves, and an
order beyond it waits: "the airlock is locked: force it". Once it is forced,
those with orders inside go in by themselves. **So forcing is the signal to
go:** drafted people and guards on shift go for enemies within 12 tiles of
where the party landed, and would now do it through the airlock. Until then
the party stands on the gantry.

**Alternative:** an attack or a move beyond the door forces it unasked. More
indirect, but a stray click would start the fight.

**Whose:** the owner's: question 5.

### 6. Several people at once

**What falls out of the rules, with nothing added:**

- **Following close:** the first in shuts the door on their next turn, not at
  once, so someone right behind is in the doorway by then and holds it open.
  A file of people can share one cycle, up to a full chamber. Not tried: it
  depends on whose turn falls when.
- **A queue:** anyone further back finds the door shut, waits beside it, and
  goes when the airlock is free.
- **From opposite sides:** whoever opens first goes. The other waits, and may
  change places with them in the doorway, as people do in corridors.
- **Someone suited standing in the chamber** is cycled along with. Someone
  unprotected holds the outer door shut, and the wait names them.
- **A full chamber:** nobody steps into a doorway without a free tile beyond
  it, or they would hold the door open on everyone.

**The cost.** The six-tile chamber refills in 180 ticks, 18 turns; with the
walk, about 240 ticks for a person coming in alone. At worst, five in strict
turn take 1,200 ticks, over an hour and a half of the day, arriving **one at
a time** before a crew that hunts boarders. The player can still bring
everyone in at once by hand, as today: order the door open, Move Here into
the chamber, order it shut.

**Room for grouping later:** shutting the door behind is one decision in one
place. Grouping is one more reason there not to shut it yet ("somebody beside
the door is coming my way, and there is a free tile"). It needs no other
change, so it is left out here, as the owner put it.

**Whose:** the build's; when grouping comes is question 6.

### 7. Work outside

**Exists:**

- **A breach** is patched from any tile beside it, inside or out; beside a
  gantry it becomes wall (`workerai.OutsideHull`). The breaches on the
  player's own hulls are in the engine room's corners, reached from inside.
- **A boarded ship or derelict** has a gantry of 5 by 5 outside its door, and
  nothing to do there but stand.
- **A station's gantry yard** is built in suits, through a hatch that opens
  by itself. Stations have no air rules, so nothing changes there.
- **Damage to the outside of a hull** does not exist; the plan leaves holes
  in hulls to ship combat.

**What this makes possible with no new kind of task:** boarding, and going
back out, by ordinary orders; and at home, laying Hull Floor out from the
outer door, tile by tile, then walking, building or patching from it. The
worker takes the shorter way, inside or out; the player does not choose.

**Whose:** the owner's, whether that is enough for now: question 7.

### 8. Everyone else

- **Rivals' crews: not for now.** Aboard their ships they are run by a script
  and take no tasks. They still walk through a door left open where there is
  air. So a door shut behind the party stops them. Alternative: they use it
  too, best settled with ship combat. Question 8.
- **Prisoners** never work a door.
- **The greys and other peoples as the player's crew** use it as anyone does;
  those who do not breathe need no suit. A grey saucer has no airlock unless
  one is built. A rival's saucer, boarded, has one, which its crew leave be.
- **Derelicts** have one door, dead or forced, not an airlock door. Forced, it
  stands open for good and still holds the air in, so people walk through and
  nothing changes.
- **Old saves** keep their single doors. One that opens by itself is walked
  through as now; a locked one stays shut.
- **Ships launched from a yard** have doors that open by themselves. Whether
  those in the outer wall become airlock doors at launch is still the open
  point 3 of "As built (using the airlock)"; nothing here needs it.

### 9. What the player sees

- **On the person:** "Airlock: waiting for air", "Airlock: waiting, the outer
  door is open", "Airlock: waiting for Mara, who has no suit".
- **On the order's tile**, the "Waiting:" line it has now, when nobody can go:
  "the airlock is locked: force it", "no suit on the racks".
- **On a door:** what it does now, and "Held open by your order".
- **Alerts:** none for ordinary use. An emptied ship raises NO AIR as now.
  Recommended: one line in the log when somebody gives up waiting, after
  about 60 turns (DRAFT), and their order goes back in the queue.

**Whose:** the build's, words DRAFT.

### 10. What it would move

- **Code:** `internal/path` (the way through), `internal/workerai` (the step,
  the suit), `internal/game/air.go` (the airlocks noted, the quick look),
  `internal/airlock` and its component (the mark), hover lines.
- **Soaks:** all of them run the shared planner and `MoveTowardsTarget`, but
  the new code does nothing on a level with no airlock noted, and the ground
  has none. No soak boards a ship or has the player's people aboard one, so
  every table should come out identical. One `make soak`, on each stage's
  final commit, to show it.
- **Tests:** orders on the doors reach as far as they do now, so the airlock's
  tests should mostly stand. Those saying no door moves without an order are
  to be read again, since people will now move them.

### Questions for the owner

1. **Do people keep the airlock safe by themselves:** one door at a time,
   waiting for the air to return before they open the inner door?
   *Recommended:* yes; it is the airlock as you described it.
   *Alternative:* no wait for the air. The ship would lose nothing, and
   coming in would take about 60 ticks, not 240, but the airlock would hardly
   show.
2. **Do they shut a door behind them, except one you ordered open?**
   *Recommended:* yes; your order stands until you order it shut.
   *Alternative:* they shut every door. Tidier, but your order lasts only
   until the next person passes.
3. **Can only your orders break the rules?** People never open both doors or
   open the outer one on somebody unprotected; an order still can.
   *Recommended:* yes. *Alternative:* such an order is refused, or asks first.
4. **Do boarders keep their space suits on inside a rival ship?**
   *Recommended:* yes, so they can go back out and live if the ship loses its
   air; they work more slowly. *Alternative:* off inside, and on again from
   the bag when needed.
5. **Does forcing a rival's door stay your order, and act as the signal to go
   in?** *Recommended:* yes to both. *Alternative:* an attack ordered past the
   door forces it unasked.
6. **When does grouping come?** Without it people walking close together
   share a cycle and stragglers wait their turn; at worst five people take an
   hour and a half to come in. *Recommended:* decide once you have watched a
   boarding after stage 1. *Alternative:* build it into stage 1.
7. **Is Hull Floor laid by the player enough to stand on outside your own ship
   for now?** *Recommended:* yes, until ship combat gives the outside
   something to repair. *Alternative:* each hull gets a small gantry outside
   its airlock, as a rival's has.
8. **Do only your people work airlocks for now?** *Recommended:* yes; a
   rival's crew wait for ship combat. *Alternative:* crews use them too, and
   can follow a party out.

### A proposed build

Each stage can be played and merged by itself.

1. **Through the airlock.** Finding the way, working the doors, all the rules
   for several people, the quick look at the air, suits kept on aboard a
   rival, the person's and the order's lines. *To play:* board a rival, force
   the door, order an attack or a move inside, and watch the party come in;
   order them back to the gantry.
2. **Outside at home.** The void counts as without air, nobody is sent over
   it, idle people come back in, the line when someone gives up. *To play:*
   order Hull Floor outside the airlock; someone suits up, goes out, lays it,
   comes home and hangs the suit up.
3. **Grouping,** if and when question 6 says so: its own short note first.

**Approved.** The owner, 2026-12-22, shown the eight questions with their
recommendations and alternatives, and asked "Do you approve all eight
recommendations and want stage 1 built?": "Approve, build stage 1". That
approves the recommendations; their wording is the note's, not the owner's.

## As built (people work the airlock, stage 1: through the airlock)

2026-12-22. Stage 1 of the note above, nothing of stages 2 and 3. All in-game
words and numbers are DRAFT.

**How a boarding plays.** The party lands on the gantry. Orders given inside
the ship wait, and say "the airlock is locked: force it". A click on the door
has it forced, and those with orders inside go in by themselves: into the
chamber, the door shut behind them, a wait for the air, the inner door, and
that shut behind them too. Ordered back to the gantry, they come out the same
way. The ship never loses its air by it.

**How long it takes,** from the door forced to the last one aboard, and from
the order back to the last one out (`TestPartyWalksThroughTheAirlock`):

| Party | In | Out |
|---|---|---|
| 1 | 240 ticks | 110 ticks |
| 3 | 510 | 200 |
| 5 | 560 | 220 |

The first goes in alone and the rest, by then waiting at the door, share the
second cycle. So five take little longer than three, and the note's worst
case (five in strict turn, 1,200 ticks) did not come up. Going out there is
no air to wait for.

**What was built**

- **The airlocks are noted** on the level by the air code (`world.Airlocks`):
  a whole room with two airlock doors or more, none onto a smaller room.
- **The route** (`internal/path/airlock.go`): one of the player's people may
  plan through a shut airlock door for `airlock_steps` (25) the pair, never
  through a rival's lock, a lone door, or over a void.
- **The doors** (`internal/workerai/airlock_use.go`), inside
  `MoveTowardsTarget`, read afresh each turn; nothing is saved of it.
- **A door ordered open** carries a saved mark (`ByOrder`) until ordered shut.
  A forced door does not. The save version is not raised: an old save has no
  mark, which is right.
- **A space suit stays on** aboard a deck that is not the player's and has no
  suit rack. That takes in derelicts, as the note's point 4 has it; question 4
  spoke of rivals.
- **Two faults mended.** Moving an airlock door has the air looked at again at
  once. A Move Here that ends short of its tile, aboard a ship with an
  airlock, waits in the queue and is not marked done.

**Found while building**

- People at an open door kept changing places with whoever was first, who then
  never went through. Within three steps of an airlock's door they now wait
  behind one another; those coming the other way still change places.
- Forcing the door puts orders that were waiting to be tried again back at
  once, instead of up to five seconds later.
- Someone caught without air in the chamber does not wait for the refill: they
  open the inner door, and the ship's air fills it.
- An attack that finds no way for three turns running, aboard a ship with an
  airlock, goes back in the queue. Held, it kept the whole party from the
  order to force the door.

**Words.** On a person: "Airlock: waiting for air", "waiting, the outer door
is open", "waiting, the inner door is open", "waiting, someone is using it",
"waiting, someone is ahead", "waiting, someone is in the doorway", "waiting,
there is no room in it", "waiting for Mara, who has no suit" ("someone" for
one with no name). On an order: "the airlock is locked: force it". On a door:
"Held open by your order."

**Numbers,** in `data/generation.json` `travel.stations.air`: `airlock_steps`
25, `airlock_give_up_turns` 60 (for the same reason: a new reason starts the
count again, so a queue that moves does not give up).

**Where there is no airlock** nothing changes: `Level.Airlocks` is nil on the
ground, on stations and on derelicts, and each piece of the new code asks it
first. Rivals' people and prisoners get the route they had. The exceptions are
the space suit on derelicts, above, and forcing, which only an airlock has.

**Three questions the eight answers did not cover**

The owner, 2026-12-22, asked "Is stage 1 right as built, with the
recommendation on question 1, so I can run the full set?": "Yes, run full
set". That is an approval of the build and of the recommendation on question
1, not the owner's own wording for them.

1. **Somebody left idle in the chamber** shuts its open door once somebody
   waits outside another of its doors: approved as recommended, and built
   (`shutForOthers`). Not a door the player ordered open, and not while
   somebody is within three steps of coming in by it: shut on whoever had
   just opened it, it was opened again, and the chamber never filled.
   Somebody idle in the doorway itself still holds the door open until they
   are sent on.
2. **A space suit also stays on aboard a derelict.** Left as built, on the
   coordinator's recommendation; not answered by the owner in their own words.
3. **Shots pass through shut doors and walls,** as they do everywhere in the
   game. Left for ship combat, on the coordinator's recommendation; not
   answered by the owner in their own words.

No art needed.

## Airlocks: the open questions answered (owner, 2026-12-23)

Asked by the coordinator to close the four open airlock questions, with a
recommendation on each, the owner answered:

1. **Refill time by the room's size, and only airlock doors letting the air
   through while open** (both built on the coordinator's recommendation):
   "Confirm them". They stand as built.
2. **A door built into a hull on a yard becoming an airlock door at the
   launch** (the coordinator recommended yes): "The player should build an
   airlock door for this themselves." So nothing changes at a launch: a door
   built on the yard stays the ground door it is, and a ship the player
   builds has an airlock once they build airlock doors aboard it. Not
   answered, and the coordinator's reading: whether a yard-built hull needs
   anything said to the player about it (the yard's readout, the Airlock's
   description).
3. **Grouping** (several people sharing one cycle; stage 1 measured five
   coming in little slower than three): "Drop it for now". It is not a
   planned stage; the design note's stage 3 is set aside.

Still open from this plan: airlock stage 2 (outside at home), on the owner's
word; whether a space suit stays on aboard a derelict and shots passing
through shut doors, both as built on the coordinator's recommendation.
