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
starts with one, stocked. Anyone sent to work in vacuum without enviro
gear suits up from a rack by themselves; see [Colonists → Space suits](colonists.md#space-suits).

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

A rest station for colonists. When exhaustion is high enough, a colonist will seek out a bed, sleep until exhaustion clears, then return to work. Colonists remember the last bed they slept in and will return to it. Without a bed, colonists eventually pass out on the spot and recover much more slowly — build one per colonist early.

### Work Light

Provides illumination at night. Place these throughout your colony to maintain visibility and worker productivity during the dark cycle.

### Airlock

A two-stage door that cycles air between sections. The airlock system recognizes faction membership — your colonists pass through freely; hostile entities are blocked. Useful for maintaining a secure perimeter with controlled access.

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
