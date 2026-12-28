# The Ship & the Star Map

Landing Party is a campaign of expeditions. Your colonists begin aboard a
space life-raft that has just arrived at the edge of a galaxy. They are
humans, come from another galaxy by a crossing so imperfect that arrivals
reach this one centuries apart: others are already here, and you are the
newest. You do not
start on a planet — you start **adrift** at the **Wreck Site**, the empty
point just outside the galaxy's rim where the damaged raft came to rest.
There is nothing there to orbit or land on, so the first thing every
expedition does is choose a destination on the Star Map and spend a little
fuel to reach it. The nearest system, your landfall, is a short, cheap jump
away, and it is always a safe first landing.

<!-- DRAFT: the expedition's setup (expedition_setup_plan.md, stages 1 and 2), for the owner. -->
### Your vessel, mission and crew

A human expedition sets three things on the New Expedition screen, under
Race: the **Vessel**, the **Mission** and the **Crew**. Each starts on
**Random**, rolled from the seed when you launch; use **<** and **>** to
choose instead. The line under each row says what the choice changes. The
same seed with the same choices gives the same run, and your choices never
change the galaxy itself.

- **Vessel:** a colony ship, science vessel, military ship, exploration
  ship or transport. Each has its own hull, hold, crew sizes, a few things
  its crew already knows how to do, and a crew that leans its own way (a
  science vessel's people run sharper, a military ship's stronger and
  hardier). People stay individuals.
- **Mission:** what the crew was sent to do. It colours who they are and
  what their pasts say. Any vessel can take any mission. It also has a
  place out in the galaxy (below).
- **Crew:** small, standard or large, with the number shown once a vessel
  is chosen. It is how many pods are full; everyone still starts asleep. A
  small crew is a harder run with fewer mouths; a large one is safer and
  hungrier.

The guided first landing always sails a colony ship with a standard crew,
and the rows are locked while it is on. Other races have no rows.

| Vessel | Crew (small / standard / large) | The ship | Hold | Already known |
|---|---|---|---|---|
| Colony ship | 18 / 30 / 32 | a grid of six rooms, 32 pods, 7 bunks | 200 fuel, 20 rations, 100 of each material | nothing |
| Science vessel | 10 / 16 / 20 | a cross, a research lab up front, 20 pods, 5 bunks | 160 fuel, 16 rations, little material | Ship Scanner, Geological Survey |
| Military ship | 12 / 20 / 24 | two wings and an armoury (4 laser pistols, 2 marine torsos), 24 pods, 8 bunks | 240 fuel, 30 rations, some metal | Combat Armor, Tactical Systems |
| Exploration ship | 9 / 12 / 14 | a long narrow dart, 14 pods, 4 bunks | 400 fuel, 16 rations, 40 of each material | Ship Scanner, Fuel Refining |
| Transport | 8 / 10 / 12 | a tower over a cargo bay of crates, 12 pods, 4 bunks | 200 fuel, 24 rations, a large hold, and more in the bay's crates | Basic Metallurgy |

Every ship has the same essentials, laid out its own way: the room you
wake in, with the hold, the bunks and the algae vat; the crew's own pod
room beside it, through an open doorway, with the transit shield; the
engine room with the drive and the auxiliary generator, also open; and
more pod rooms behind rubble. The armoury's racks and the bay's crates are
storage like any locker, already full.

<!-- DRAFT: ship stations stage 1, for the owner. -->
Each ship also comes with the rooms its make would have, their main
stations already standing: a room is a department (bridge, mess hall,
sick bay...) by what stands in it, and the hover panel names it. The
new rooms start behind rubble, to be dug out. The
stations do nothing yet; the mess hall, a rec room and crew quarters make
people happier (see [Buildings](buildings.md#ship-stations)).

| Vessel | Starts with |
|---|---|
| Colony ship | bridge, engine room, cryo (the crew's pod room), sick bay, hydroponics, a mess with its galley (no tables yet), all but the engine room and cryo behind rubble |
| Science vessel | science bay (with the lab), bridge, computing, sick bay, engine room, a mess hall |
| Military ship | bridge (with the tactical console), armoury, crew quarters (the bunk room's lockers and keepsake shelves), engine room, a mess hall through the armoury |
| Exploration ship | bridge, science bay, sick bay, engine room, a mess hall |
| Transport | bridge, cargo hold (the bay, with a teleporter console and pad), engine room, a mess hall |

<!-- DRAFT: the mission's place (expedition_setup_plan.md, stage 3), for the owner. -->
### Where the mission was

The crew remember where they were sent. The Star Map draws it as the old
charts had it: a dashed circle, labelled ("where the colony should be"),
somewhere inward of where the ship came out, and the dashboard's bottom
line says what they were sent to do. The place itself shows when the ship's
sight or a scan reaches it, like any system, and the list tags it.

The ship arrived far later than anyone planned, so what is there now is
rarely what the crew expected: a colony long dead or long gone, a derelict,
the thing that made a ship call for help, a lost expedition's wreck, a
promised world taken or overgrown, a gate's vault that proves the stories
true. Going there is never required and never "completes" anything.
When the ship first arrives, the dashboard line becomes what they found,
Legends records it, and everyone of this expedition who is awake feels it
and remembers it (those still asleep feel it when they wake). Some places
change your odds: a derelict may still have a few people asleep in its
pods, who wake to join you once one of your people is there to open them.

<!-- DRAFT: the damaged opening (expedition_setup_plan.md, stage 0), for the owner. -->
### The damaged opening

A human expedition comes out of the crossing late and hurt. The ship is
dark, an alarm pulses round the screen, and nobody is awake. The ship's
clocks disagree. Then:

- **The FTL drive is down,** and the ship runs on **auxiliary power**. The
  Star Map's header reads "Drive: down (auxiliary power)". Travel Here still
  offers both modes, but the FTL button reads **Drive down** and only
  **regular speed** goes, so the ship is never stranded.
- **Some systems are dark** until the drive runs: the long scanner (Scan
  reads "no power"), two pod rooms (their doors are shut, their pods show a
  struck-out bolt and cannot be opened), and the workstations aboard
  (benches, the digester, the shield's repair and research wait; the galley
  stove works).
- **Some damage is different every run:** fallen plating to clear with
  Mine (it gives metal ore), one run in two a few corners of the engine room
  open to space (patch them with Orders → Patch: a Labourer suited from
  the ship's suit rack; the first message says when
  there is a breach), and
  the transit shield worn.
- **One to three sleepers died in the crossing.** Their pods failed; graves
  stand beside them, and Legends records them.
- **The drive wants a part** the hold does not carry. Before the long
  scanner died it caught an older human ship wrecked on your landfall
  system, the nearest world, marked "[the drive's part]" in the destination
  list. Fly there at regular speed (asleep, nobody eats on the way), land,
  and click the **Old Wreckage** near the landing to have it cleared: a
  Miner frees the part and carries it. Bring it aboard (beam it up from a
  container, or beam up whoever carries it). If its carrier dies, the part
  lies where they fell: click it and someone else picks it up.
- **Repair is ordinary work.** Click the drive (in the engine room, right
  of the start room) to order its repair; the order waits until the part is
  aboard, then a Labourer aboard fits it. The lights come up, the sealed
  rooms open, and FTL and the scanner come back.

While adrift, Beam Down, To Site and Beam Resources are unavailable and say
so; the crew stays aboard and eats from the hold; Travel Here is the live
action. The Wreck Site stays on the map as a dim cross, but you cannot
travel back to it.

## The Ship (your hub)

The ship is an abstract hub — there is no walkable ship deck. It holds:

- **The hold** — a single, campaign-wide stockpile. Fuel and any other
  materials you've **beamed up** from a site live here. Fuel for travel is
  spent from the hold.
- **The roster** — colonists currently aboard, not deployed anywhere.

A new expedition starts with a fuel reserve, 100 of each starting material in
the hold, and a small crew already aboard.

> **Ship and site storage are separate.** What your colonists mine, harvest,
> or craft on a planet stays in that planet's storage containers when you
> leave. To move materials between the ship hold and a site, use the
> [Beam Resources](#beaming-resources) flow.

## The Star Map

Open it from the title screen ("New Expedition" / "Load Expedition") or, while
playing, with the **Star Map** button (top-right, next to Follow) or the **O**
key.

The Star Map shows:

- **The galaxy** — every one of its systems is on the map from the first
  day, as a point. Its header names the galaxy's shape (spiral, ring,
  irregular and so on), how many systems it has and how many you have
  identified. See [What you know](#what-you-know).
- **Locations** — planets, moons, asteroid fields, stations. Each lists its
  travel fuel cost. One you have not identified lists as an
  **Unidentified system** with its fuel cost and nothing else.
- **On Ship** — the colonists in the roster.
- **On `<location>`** — the colonists currently on the loaded location.
- **Fuel** — what's in the hold.

### Travel vs. Resume

These are deliberately separate:

- **Travel Here** — moves the ship to the selected location, by FTL or at
  regular speed (see below). On arrival it loads (or generates) that
  location and marks it current; the fuel is spent on leaving. It does **not** drop you into the level — you stay on the
  Star Map so you can organize your landing party first.
- **Resume / Land** — actually enters the loaded location and starts playing
  it. (`Esc` on the Star Map does the same once a location is loaded.)

A location you have already established is **paused**, not reset: travel back
and you resume it exactly as you left it — your base, mined tiles, dropped
items, and the colonists you left behind are all still there.

### Two ways to travel

Travel Here opens a choice of two ways to go, each with its fuel and its
days:

- **FTL** costs the distance in fuel and takes a day for every 3 of it,
  give or take a tenth, and now and then noticeably longer: the Star Map
  shows a range. It is only safe for those **asleep** in a stasis pod. The
  choice lists who is awake aboard; with anyone awake the FTL button reads
  as a warning ("FTL (3 awake)") and asks you to click once more. It never
  forbids the hop.
- **Regular speed** costs half the fuel and takes four times as long, and
  is safe with people awake. With a **Pilot** at the helm it takes three
  times as long, for the share of the journey they are there; the travel
  window says how long with a Pilot aboard. A **Navigator** at the
  navigation table saves some fuel: on an FTL hop when they have been at
  the table within the day before it leaves (they plot it, then go to their
  pod with the others), at regular speed by the share of the way they are there (given
  back on arrival). (DRAFT)
- A jump between two lit gates is still instant and safe either way.

**In transit.** A journey that takes days is played: the ship leaves its
orbit and is under way until it arrives. The people awake aboard keep
working, eating from the hold and sleeping, so provision a long slow
journey. Your colonies on planets live through every day of it, and you
can still command them from the Colonies tab. Nothing reaches the ship
meanwhile: no beaming, no landing, no scanning. The Star Map draws the ship
between its two ends and the header counts the days to go.

**Fast forward.** With nobody awake aboard and nobody on a planet there is
nothing to play, so the days run by themselves in a moment. Otherwise
you choose: **Fast forward** (the Travel button while under way, or the
button beside Dashboard aboard or on a site) runs the days quickly; the
same button then reads **Normal speed**, which slows them back down. Fast
forward runs every day, it does
not skip them; an incident on a colony stops it.

**The transit shield.** The ship carries a shield, shown beside fuel. Each
FTL hop wears it by its distance; regular speed and the gates do not.
While it is **sound** an asleep crew is safe (almost always); **worn**, it
lets more through to anyone awake; **failing** (or destroyed), the pods
start to fail: a sleeper's pod can open mid-hop, and they ride the rest
awake. Wear alone never takes it below a quarter: worn at its worst, not
failing. An **Engineer** at the engine room mends it slowly, unasked; for a
quicker repair click the shield aboard (in the crew's pod room) and queue
**Repair Shield** (2 metal, 2 machine parts, 1 circuit), which the Engineer
does. Another can be built aboard (Structures).

**The drive** wears too, a little each day under way, and once worn enough
journeys run slower (up to a fifth). An Engineer at the engine room keeps
it up; with none it settles there and goes no worse. Its condition shows
beside fuel while it is worn, and life support's beside it as "Air" (see
[Air aboard](colonists.md#air-aboard)). (DRAFT)

**Other ships take the risk too.** A rival's ship that crosses by FTL can
come out wrong: it is lost with its crew, Legends records that it came out
of its jump late and silent, and its wreck lies on the world it was bound
for, for you to find. Some still have sleepers in their cryo bay. Ships
that use the gates are safe.

### Fuel cost is distance-based

Every location has a position on the star map. The fuel cost shown is the
distance from **where the ship currently is** to that destination:

- The location you are currently at costs **0**.
- Travelling elsewhere costs roughly the straight-line distance.
- Once you arrive, costs recompute relative to the new position — the place you
  just left now costs fuel to return to.

Make fuel by refining it: the **Refine Fuel Cell** recipe (basic workbench)
turns biomass + ore into fuel. Refined fuel stays at the site by default — to
spend it on travel, **beam it up** to the ship hold first (see below).

## What you know

The whole galaxy exists from the start: nothing new appears during a run.
What changes is what you know of it. The map always shows the galaxy's
**shape** as a faint haze of distant stars, but the systems in it are hidden
until you have seen them. Every system is in one of four states:

| State | On the Star Map | How |
|---|---|---|
| **Unseen** | nothing: only the haze | |
| **Seen** | a dim point, no name, only its fuel cost | coming within the ship's sight range of it, a scan, a contract or quest that names it, your race's worlds |
| **Identified** | its name, type, danger tag, story, who holds it (once seen) and its [resources](#what-a-world-holds) | a scan in range, arriving there, a contract or star chart that names it |
| **Visited** | as identified, and its level is yours | landing |

Once seen, a system stays on the map.

**Sight.** The ship sees every system within **60 units** of wherever it
arrives (**40** in a small galaxy; the faint ring round the ship shows how
far). Each Ship Scanner
upgrade adds 10 to that. You can only jump to systems you have seen, so
exploring means jumping to the edge of what you can see and looking again.

At the start you can see what lies near your landfall, and you have
identified only your landfall system. The header above the map counts the
systems in the galaxy, how many you have found, and how many you have
identified.

<!-- DRAFT: the resource hint, for the owner. -->
### What a world holds

An identified world shows three small bars under its name: **Wood**,
**Fibre** and **Ore**. They are a hint of what that *kind* of world
holds, not a count of one site: every temperate world reads alike, every
moon alike. A full bar is as much as any kind of world has; an empty bar
with a dim label means none at all. An unidentified system shows no bars.

- **Wood** comes from trees (see [Materials](materials.md)). A world with no
  trees, such as an ocean world, a moon, an asteroid field or a station,
  shows no wood: anything built of wood there needs wood brought in.
- **Fibre** comes from alien flora (woven into cloth at a loom). Fruit is
  food and is not counted. Biomass has no bar: no wild plant drops it, a
  digester makes it. Resin has none either: lichen blooms grow only where
  the hive spreads its lichen, which the kind of world does not say.
- **Ore** is metal ore, in deposits under the ground; a smelter makes it
  into the metal most things are built of (see [Materials](materials.md)).

| World | Wood | Fibre | Ore |
|---|---|---|---|
| Temperate (earth-like) | rich | scarce | rich |
| Alien | some | rich | rich |
| Frozen | scarce | none | rich |
| Scorched desert | scarce | none | rich |
| Ocean | none | none | rich |
| Moon | none | none | rich |
| Asteroid belt | none | none | rich |
| Derelict station | none | none | none |

A derelict's salvage and a ruin's stores are not counted.

Under the bars, a line says what that kind of world **grows** in a farm
plot (see [Farming](farming.md)), from the climate of its lands:

| World | Grows |
|---|---|
| Temperate (earth-like) | Grain, Tuber, Gourd |
| Alien | Grain, Gourd |
| Frozen | Tuber |
| Scorched desert | Gourd |
| Ocean | Gourd (on its islands) |
| Moon, asteroid belt | nothing we know |
| Derelict station | (no line: no ground) |

<!-- DRAFT: wounds_sickness_plan.md, stage 3, piece 4. -->
A world with a sickness in its air says so above that line: "Air: carries a
sickness. Enviro gear advised." Once someone has fallen sick from it, the line
names it. See [Colonists](colonists.md), "Sick worlds".

### Scanning

Once you research a **Ship Scanner**, the **Scan** button works. A scan
**identifies every system within the scanner's range** of the ship, and shows
who holds the worlds there. There is no chance roll: it costs fuel and always
tells you everything in range. Hover over Scan to see its range drawn round
the ship. A scan that covers a gate names it as a gate.

Research improves it two ways:

- **Scanner tier** (`Ship Scanner` → `Enhanced Scanner Array` → `Deep-Space
  Scanner`) reaches farther: 40, then 70, then 110 fuel from the ship.
- **Scan efficiency** (`Scan Optimization`, `Scan Calibration`) cuts the fuel
  each scan burns (40 → 25 → 15).

The button shows the current fuel cost and greys out if you can't afford it or
have no scanner yet.

### Jumping blind

You may jump to a system you have not identified. The distance and the fuel
are known; what is there is not until you arrive. The Travel button reads
**Jump Blind** for such a system. Arriving identifies it. A scan is what buys
off the risk.

## Beaming colonists

Colonists move between the ship and the loaded location on the Star Map:

- Select a colonist in **On Ship** and click **Beam Down >** to send them to
  the location's landing zone. They go in enviro gear from the suit locker
  unless **Beam down in enviro gear**, under the list, is off; a piece goes
  on only where nothing is worn (see
  [Colonists → The enviro outfit](colonists.md#the-enviro-outfit)). Beamed
  back up, the outfit goes back into the locker by itself. On a world with a
  sickness in its air, the line warns of anyone down without the whole outfit.
  <!-- DRAFT -->
- Select a colonist in **On `<location>`** and click **< Beam Up** to bring
  them back to the roster. Someone with a sickness that passes on is warned of
  as you select them and as they arrive; they are taken all the same. <!-- DRAFT -->
- While playing on a planet, select a colonist and press **B** to beam them up
  directly.

The whole landing party beams down to the same plaza (they spread out so they
never stack). Beam-up has one rule: a colonist must be **open to the sky** —
solid rock or wall directly overhead blocks it. A floor built above them does
not.

## Commanding your colonies from afar

The ship does not have to be over a colony for you to run it. Any world with
at least one of your colonists on it can be opened from anywhere, for free:

- **Star Map:** select the world and click **View** (next to Travel Here).
  View is greyed on a world with nobody of yours on it: scouting still needs
  the ship.
- **Colonies tab:** the dashboard lists every world you have people on, with
  its type, headcount, a **[ship here]** mark and a **[frozen]** mark (see
  below). Click a row to open that world.
- **Tab** on a planet or aboard the ship cycles: the ship first, then each
  colony in the Colonies tab's order, then back to the ship.
- **Ships tab:** the dashboard's last tab lists your ship by its name, with
  its make, where it is, its fuel and shield, and how many are awake (out of
  how many may be) and asleep. Click it to go aboard. Type a new name in the field beside the list and click
  **Rename** to rename it.
- **Incidents:** when colonists come under attack on another world, the
  popup offers **View** beside Pause, Travel and Ignore. View opens that world
  without moving the ship or spending fuel.

On a world the ship is not over, the HUD reads
`VIEWING <world> · SHIP AT <site>`, and everything the colony does by itself
works as usual: build, dig, mine, zone, craft, research, priorities,
drafting and combat orders, the inspector. What needs the ship does not:
beaming colonists or cargo up or down, the ship's hold, and landing a party.
Those controls are greyed and say **The ship is at `<site>`.** To beam,
travel the ship there.

Leaving a colony (the Dashboard button, Tab, the Colonies tab) does not stop
it: a world with your people on it keeps running in the background.

**At most three worlds stay loaded** besides the ship. With more colonies than
that, the one you left longest ago is **frozen**: it stands still, nothing
happens there, and the Colonies tab marks it **[frozen]**. Opening a frozen
colony wakes it, and freezes the next one in line.

## The tutorial's Travel lock

While the [guided first landing](tutorial.md) runs, Travel is limited to the
Training Ground, and later to the system you started in. Every other
destination stays listed and selectable, with its fuel cost and summary, but
the button reads **Travel locked**, the status line names the one place you can
go, and the same reason sits under the fuel line. The destination the tutorial
wants is marked in magenta on the canvas and in the list, selected and centred
for you. The lock lifts when the tutorial ends or you skip it. Answering an incident on a
planet you have crew on always works.

## Beaming resources

Resources do **not** move automatically. Board the ship with **To Ship** and click
its supply pad to open the hold in the
[Storage Inspector](storage.md#the-storage-inspector). Once you have researched
Inventory Survey, **Beam Down** on the dashboard's **Global Inventory** tab opens
it too. From here:

- Pick a material, set an amount, click **Beam Down v** to send it from the
  ship hold to the first colony-owned storage container at the loaded site
  that accepts it. Requires a loaded location.
- To **beam up** instead, Resume / Land into the location and click a storage
  container on the planet — its inspector has a **Beam Up ^** action that
  sends the selected amount into the ship hold.

Rations, gear and other single items list and beam the same way, by count; they
have no tags, so only an unfiltered container such as a Storage Locker takes
them, and Beam Down says so if the site has none. Beam Up keeps whatever a full
hold can't take in the container it came from.

The ship hold accepts any material (no tag filters). Beam Down can fail in
two ways:

- **No storage container on site at all.** Beam Down lands materials in the
  first colony-owned container it can find. Build at least one Storage
  Locker (or a typed container that accepts what you're sending) before your
  first beam-down.
- **No container accepts the tag.** Even with containers on site, a fuel
  tank won't take metal ore. Build a generalist Storage Locker, or a typed
  container that matches the material's tags.

The status line under the Star Map will tell you which case you've hit. See
[Storage & Materials](storage.md) for the full picture of containers, tags,
and filters.

## A typical loop

1. Adrift at the Wreck Site: Star Map → pick a destination → **Travel Here**
   (spends fuel if moving).
2. Beam down a landing party.
3. **Resume / Land** and play: gather, build, research, refine fuel.
4. **O** / Star Map button → beam survivors up (or leave a colony behind).
5. **Travel Here** to the next world, or back to a paused one. A colony you
   left behind can still be run from wherever the ship is (**View**, the
   **Colonies** tab or **Tab**; see
   [Commanding your colonies from afar](#commanding-your-colonies-from-afar)).
6. **Save Expedition** any time from the Star Map.

Worlds other factions hold carry a badge and a tag, and their eggs and ships
are drawn in flight; see [Factions](factions.md#on-the-star-map). A jump can
also meet a faction ship on the way (see
[Meeting ships in space](factions.md#meeting-ships-in-space)).

Each world's summary on the Star Map comes from its history, after a
**Calm**, **Hazard** or **Threat** tag that says how dangerous it is (see
[Dangers, Ruins and Relics](dangers_and_ruins.md)); the
[Legends](legends.md) tab of the dashboard collects everything you have learned
about it.

## Quests

Quests are work and leads the galaxy turns up: contracts, requests, and
threads from a world's past. Take them up or leave them; no world is won or
lost by them. They are on the dashboard's
**Quests** tab (**O**, or the Dashboard button):

- **Offered** quests can be **accepted** with **Accept Quest** (some
  auto-accept).
- An **active** quest asks for something: gather or stockpile a resource,
  research a tech, build a structure, clear out a hostile, survive some
  days, and so on. Resources count the campaign-wide ship hold, not just
  on-planet crates.
- Completing a quest grants its **reward** (fuel and/or resources into the ship
  hold) and some pay in **star charts**, identifying the nearest systems you
  do not know yet. Some quests unlock follow-up quests.
- A system's own quests are offered once you have identified it. Contracts
  and the quests a jump turns up are news: they are offered at once, name
  their system, and accepting one identifies it.

Active quests and a completed count also show in the in-game **Goals** tab.
Quests are checked continuously while you play a location, so one
completes within moments of you meeting it. Completing one also tells you
the history behind it in [Legends](legends.md).

## The galaxy and the end of a run

Every expedition arrives in a **galaxy generated whole** from its seed, of the
size chosen on New Expedition (**Small** about 40 systems, **Medium** about
80, **Large** about 150). Its shape is rolled. Rival factions arrive from
outside it too, each at its own point on the rim, so you may start beside one
or far from all of them.

There is no fixed ending and no win: the run goes on as long as your people
do, and ends only when they are gone. **Every jump has a chance to turn up fresh contracts** on
systems already there, so keeping on the move keeps work flowing.

### The gates

Spread across the galaxy are **gates**: rings of old machinery, each with
its own name. A **Small** galaxy has 3, a **Medium** 5 and a **Large** 7.
None is near where anyone arrives. Every gate starts dark. A scan that
covers one, a star chart or arriving beside it identifies it, and with it
the world beside it that holds its **controls**: the Star Map names both.

**Lighting a gate:**

1. Land on its controls world. The controls are in a **vault** some way
   from the landing: a stair shaft two or three levels down to a buried
   dungeon, guarded. Expect a fight. Each vault is guarded differently
   (mutants, zombies, wild hive, robots or sentry turrets), and in every
   one a **Keeper**, a machine nobody can place, stands by the controls.
   Each vault also holds a datapad.
2. In the vault's far room, click the dark **Gate Controls** to order them
   repaired, as you would any broken machine. Your people work them and the
   gate lights, for good and for everyone.

**The first gate shows you the rest.** The moment any gate lights, every
other gate appears on the Star Map as a dim point (seen, not identified),
so you know where to go next.

**Jumping through the gates.** Once two or more gates are lit:

- Fly the ship to a lit gate as you would anywhere else.
- Select another lit gate. The **Travel** button reads **Gate Jump**, and
  the info line shows the cost: **10 fuel and no days**, however far away
  it is.
- Press Gate Jump. The ship arrives beside the far gate. From there,
  travel on as usual.

The Star Map joins every two lit gates with a **solid gold line**, so the
network reads at a glance. The ship must be at a lit gate to jump: the Star
Map never plans a route through the gates for you, and travel anywhere else
costs what it always did.

**Other ships use the gates too.** Human expeditions and grey ships fly
through lit gates whenever that is cheaper than flying straight, so a gate
you light near home is also a way in for a rival from across the galaxy.
Nobody but you lights a gate, and nobody can switch one off.

Lose condition: a **total wipe** — no colonists left anywhere (none planetside,
none in the ship roster, none on any established system, and no sleeper left
in the ship's stasis pods). The only way to grow
the crew is to wake the sleepers in the ship's stasis pods, and there are
only so many of them (see [Colonists: who they are](colonists.md#who-they-are)),
so every loss counts.

This is the humans' run. A greys run flies it too; a hive or autonz run
has no ship, and holding six worlds at once is a milestone (an alert and a
Legends entry), not the end (see
[Playing another race](factions.md#playing-another-race)).

