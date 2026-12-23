# Buildings

Structures are placed via the build menu and constructed by colonists. Most require materials and some require research to unlock.

---

## Structure Reference

### Hull Wall

Solid wall tile. Blocks movement and line of sight. Use to define rooms and perimeter defenses.

### Hull Floor

Passable floor tile. Required as a foundation for interior structures in most layouts.

<!-- DRAFT: materials stage 3. -->
Walls and floors come in three kinds: **hull** (1 metal a tile), **bunker**
(2 stone, concrete) and **advanced** (1 metal, 1 crystal, 2 stone).

### Storage containers

Five flavours of storage. The generic **Storage Locker** accepts anything; the four specialised containers only accept materials whose tags match — see [Storage & Materials](storage.md) for the full tag system.

| Container | Accepts | Slots | Cost |
|---|---|---|---|
| Storage Locker | anything | 20 | 2 metal |
| Mineral Bin | metal / crystal / stone / mineral | 32 | 1 metal, 3 stone |
| Fuel Tank | fuel / energy | 16 | 2 metal, 1 crystal |
| Bio Silo | biomass / organic / food | 24 | 2 metal, 5 biomass |
| Hazmat Vault | radioactive | 12 | 2 metal, 2 crystal, 4 stone |

A *slot* holds one stack of a stackable material (e.g. all your Metal Ore — up to 500) or one non-stackable item (e.g. a single weapon). Specialists hold more of their category than the generalist; pick them when you know what kind of stockpile you're building.

Colonists haul gathered materials into whichever container will accept them and pull from any container that has what they need. Click any container in-game to open its **Storage Inspector** (contents, beam-up, relocate, and player filter tags). Place at least one container of each category you'll use early on.

### Research Lab

Allows colonists to perform research tasks. A colonist assigned to research must be adjacent to (or inside) a research lab for the task to progress. Multiple labs allow multiple colonists to research simultaneously — progress accumulates faster.

See [Research](research.md) for the full tech tree.

### Workbenches

Crafting stations. Each variant produces a different category of items:

- **Workbench** — general items (medkits and similar).
- **Gun Bench** — ranged weapons (3 metal, 1 crystal, 2 machine parts).
- **Armor Bench** — light armor (3 metal, 2 machine parts).
- **Advanced Armor Bench** — heavy armor (requires Advanced Metallurgy research; 3 metal, 1 crystal, 2 machine parts, 2 circuits).
- **Robot Workbench** — autonomous robot workers (requires Robotics research; 3 metal, 4 machine parts, 2 circuits).

Colonists work at whichever bench matches the queued recipe. See [Crafting](crafting.md) for the full workflow.

### Dining Table, Bench, Stove

<!-- DRAFT: materials stage 1. -->
Furniture (bed, dining table, bench, crib, toy chest) is built of wood:
see [Materials and Foraging](materials.md).

- **Dining Table** — meals eaten here lift a colonist's mood; people also spend free time at it.
- **Bench** — somewhere to spend free time.
- **Stove** — the Cook's workplace: meals from fruit or crops, and algae mash from algae, kept in stock.

### Algae Vat, Farm Plot, Grow Tray, Digester, Loom, Press, Tannery, Smelter, Reactor

<!-- DRAFT: farming, stages 1 and 2; materials, stages 2 and 3. -->
- **Algae Vat** — grows algae while a Farmer tends it, aboard or on a site. The ship starts with one. See [Farming](farming.md).
- **Farm Plot** — tilled ground on a site, sown with a crop that grows there (2 wood; needs Agronomy). See [Farming](farming.md).
- **Grow Tray** — a lit bed of soil aboard the ship, for crops that live in light, warmth and soil (4 metal, 1 crystal, 1 wood; needs Agronomy).
- **Digester** — the Refiner's machine: algae, crops, wood, fruit, fibre, resin or hide into biomass (5 metal, 2 crystal).
- **Loom** — the Refiner's machine: fibre into cloth (3 metal, 3 wood).
- **Press** — the Refiner's machine: resin into plastic (5 metal, 1 crystal).
- **Tannery** — the Refiner's machine: hide into leather (2 metal, 4 wood).
- **Smelter** — the Refiner's machine: metal ore into metal (8 stone, so a colony with no metal can build one).
- **Reactor** — the Refiner's machine: radioactive material and metal into fuel cells (3 metal, 6 stone, 2 machine parts, 1 circuit, 1 seal; needs Radiation Shielding). See [Materials](materials.md).

### Suit Rack

<!-- DRAFT: hull breach stage 1. -->
Holds up to 4 space suits and nothing else (4 metal). Every ship
starts with one, stocked. Anyone sent to work in vacuum without the whole
enviro outfit suits up from a rack by themselves; see [Colonists → Space suits](colonists.md#space-suits).

### Suit Locker

<!-- DRAFT: enviro_outfit_plan.md. -->
Holds enviro outfits and nothing else, as many as are put in (4 metal).
Every new ship has one beside its suit rack, holding the crew's outfits;
see [Colonists → The enviro outfit](colonists.md#the-enviro-outfit).

### Crib, Toy Chest

- **Crib** — a child's bed; a couple has a child only where a crib is free.
- **Toy Chest** — the Minder's workplace.

### Treatment Bed

<!-- DRAFT: wounds_sickness_plan.md, stage 1. -->
A bed for the wounded, aboard or on the ground (2 wood and 2 cloth). While
one stands, someone can be the **Medic**, who carries the downed to it and
treats wounds. Only the wounded sleep in it. See
[Colonists](colonists.md#wounds-and-the-medic).

### Bed

A rest station for colonists. When exhaustion is high enough, a colonist will seek out a bed, sleep until exhaustion clears, then return to work. Colonists remember the last bed they slept in and will return to it. A bed becomes someone's the first time they sleep in it without one of their own; others use it only when no free bed is left, and it passes on once its owner is gone (dead, back in a pod or off the ship). The inspector says whose it is. Without a bed, colonists eventually pass out on the spot and recover much more slowly — build one per colonist early.

### Ship stations

<!-- DRAFT: ship stations stage 1, for the owner. -->
Aboard the ship only, the Build menu has a category per department:
Bridge, Computing & Transport, Cryo & Sick Bay, Engineering, Science Bay,
Shuttle Bay, Hydroponics, Cargo Hold, Armoury & Brig, Crew Quarters, Mess
Hall and Rec Room. A room is a department by what stands in it; the hover
panel names it. Working stations (the helm, the consoles, the engine
room's machines) do nothing yet. On auxiliary power the powered ones go
dark. Consoles and machines cost metal with crystal, circuits or machine
parts; furniture metal; beds and seats metal and cloth. People spending
free time pass over a seat they cannot reach.

The living fixtures work now:

- **Mess hall:** a meal at a mess table or long table with a galley fixture
  (galley unit, counter, range...) within 6 tiles is *Ate in the mess* on
  top of *Ate at a table*.
- **Rec room:** free time at a rec fixture (pool table, card table,
  arcade, couch...) is *Free time in the rec room* on top of *Had free
  time*. People walk a little further for one than for a bench.
- **Crew quarters:** waking in one's own bed with a locker and a keepsake
  shelf (or photo board) within 2 tiles is *A place of their own*.
- **Small comforts:** a wash unit by the bed, free time in a lounge chair
  or by a view port.

### Work Light

Provides illumination at night. Place these throughout your colony to maintain visibility and worker productivity during the dark cycle.

### Airlock

On the ground, a door that opens by itself for your people. Aboard a ship, one you open and close by order: see [Airlocks](colonists.md#airlocks). On the ground it recognizes faction membership — your colonists pass through freely; hostile entities are blocked. Useful for maintaining a secure perimeter with controlled access.

### Blast Door

Heavy reinforced door. Significantly more durable than a standard airlock. Use on outer perimeter entrances where hostile pressure is highest.

### Stairs

Connects adjacent Z-levels. Required for colonists to move between underground, surface, and upper levels.

---

## Construction

When you place a structure:

1. The build site appears on the map as a blueprint overlay.
2. Colonists with available capacity claim a haul task to deliver required materials.
3. Once materials arrive, a colonist claims the construction task and works until the structure is complete.
4. Progress on construction is shared — multiple colonists speed up completion.

When materials are delivered, a colonist claims the construction task and works until the structure is complete. Progress is shared — multiple colonists speed up completion.

Most structures require **metal** (smelted from metal ore at a smelter, or salvaged ferrite) and some require **crystal**; heavy walls, floors and containers take **stone**; benches, robots and the ship's machinery take **made parts** (machine parts, circuits, seals: see [Materials](materials.md)). Check the build menu tooltip to see the cost before placing. An order short of metal with none in store says why when you hover over it.

---

## Taking apart

*DRAFT.* Choose **Orders, then Take apart**, and click one of your fixtures,
or drag a box over several. Hovering one says what it would give ("Take
apart: Storage Locker, up to 2 metal"), or why it cannot be taken apart. A
Labourer takes it apart in half the time it took to build. Each unit of what
it cost comes back by chance, made parts whole, and lands on its tile, from
where it is hauled to storage like anything loose. To start with each unit
comes back half the time (so a fixture that took one circuit may give none);
the research **Careful Dismantling** raises it to three times in four, and
**Full Recovery** gives back everything. It never gives back more than it
cost.

- **A store** sets down everything in it on its tile first.
- **Something in use** (a bed someone sleeps in, a pod with someone in it, a
  bench being worked at, a store being hauled to) waits until it is free;
  hovering its tile says why.
- **Something growing or penned** (a vat or plot with a crop, a pen's trough
  or gate with animals in the pen) warns you first, on hover and in the
  messages: click it a second time to take it apart, and the crop is lost or the animals get loose. A drag box skips
  these.
- **Found things** in wrecks, stations and ruins can be taken apart too, for
  less: the hover says how worn the place is and what comes back. A clean
  wreck gives as much as your own; a station's fittings give less; a
  derelict one very little, though sometimes a metal ore. Research helps
  here too.
- **Not someone else's.** Anything of a living settlement's cannot be taken
  apart. A sentry turret must be beaten first (it leaves Fallen Plating you
  can take apart or mine), and a dead door forced open. Some things will
  not come away at all.
- **Never:** the FTL drive, the transit shield, the ship's hold (the
  teleporter), its fuel tanks or a store holding its fuel, a gate's controls, a station's generator, a quest's or mission's
  things, and the tutorial's while it runs.
- Any door of yours can go, even one holding the air in: that is your call.
- Walls and floors are not taken apart: Dig clears walls.
