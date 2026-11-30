# Materials plan

Status: plan, first decisions settled (see Decisions), not built. Written
2026-11-29 against dev at 1df61ca. Follows `farming_plan.md`, which made
algae its own item and added the digester.

## Goal

**Not everything is biomass.** Different things become different items,
and machinery converts one into another. The aim is more reason for the
different jobs, more depth and more realism (owner, 2026-11-29).

## What exists today

- **Ten raw materials:** biomass, crystal, metal ore, stone, radioactive
  material, ferrite, grey alloy, specimen, plastic, and fuel.
- **Almost everything costs metal ore and crystal.** Of 50 build costs, 42
  ask for metal ore and 22 for crystal. Of 91 recipes, 70 ask for metal
  ore and 54 for crystal. Research is the same.
- **Every plant is biomass.** All seven trees, alien flora and the resin
  bloom drop biomass and nothing else.
- **What people do with biomass:** meals (stove), protein bars, medkits
  and sleeping bags (workbench), and fuel cells with metal ore (fuel
  refiner). A bed made of the same stuff as a medkit and a fuel cell.
- **Two materials are mined and used for nothing:** stone and radioactive
  material appear in no build, recipe or research cost.
- **One conversion exists for people:** `refine_fuel`. The greys have a
  second, `refine_plastic` (2 biomass: plastic), and people cannot make
  plastic at all.
- **Other factions live on biomass:** every hive body and structure costs
  it, the hive eats it, and the autonz print flesh bodies from it. Their
  directors gather it with a mine order on anything choppable.
- **Chopping is a mine order,** done by the Miner. A `forage` action is in
  the Labourer's list but nothing queues it.
- **`machine_parts`** is asked for by one repair (the main generator) and
  is not a material anyone can make.
- **Carrying is physical:** inputs are hauled to the bench or build site
  one material a trip (`physical_storage_plan.md`), so more kinds of
  material mean more hauling.

## Design

### 1. The rule

- **A thing drops what it is.** A tree gives wood, a fruit tree gives
  fruit, a rock gives stone.
- **A raw item has its own uses,** and some are useful as they are (fruit
  is eaten, wood is built with).
- **A machine turns one thing into another.** Each machine is a workplace
  with recipes, like the benches today, and someone's job works it.
- **Biomass stays, as the common organic.** Anything organic can be
  reduced to biomass in the digester (`farming_plan.md`, decision 5),
  never the other way. Recipes that mean "organic matter" keep asking for
  biomass. Recipes that mean something particular ask for that thing.

### 2. Organics

Draft table, every name and number for the owner:

| Source | Drops | Used as it is | Converted |
|---|---|---|---|
| Trees | wood | furniture, beds, fences, early building | digester: biomass |
| Fruit trees and edible plants | fruit | eaten, no mood cost; seed for farming | stove: meals; digester: biomass |
| Fibrous plants (alien flora) | fibre | | loom: cloth, for sleeping bags, bandages, clothes |
| Resin bloom | resin | | press: plastic |
| Animals | meat, hide | | stove: meals; hide to leather |
| Algae vat | algae | eaten, mood cost | stove: food; digester: biomass |

What that changes for people:

- A bed and a table cost wood. A sleeping bag costs cloth. A medkit costs
  cloth and something medicinal. A meal costs food, not biomass.
- Fuel still costs biomass and metal ore, so fuel now needs a digester
  and something to put in it.
- People can make plastic, from resin.
- What a world grows matters: a world with no trees has no wood.

### 3. Minerals

- **Metal ore is smelted into metal** at a smelter, and metal is what
  structures, weapons and armour cost. Ore is no longer a finished
  material.
- **Stone is used:** walls, floors and heavy structures. It is cheap,
  plentiful and heavy to haul.
- **Crystal** stays as it is at first: the electronics material.
- **Radioactive material is used:** a power source and a late fuel
  ingredient. This ties to the drive and auxiliary power in
  `expedition_setup_plan.md`.
- **Ferrite** stays what it is: salvaged metal, usable in place of smelted
  metal without the smelter.

### 4. Made parts

A second layer, in this plan (decision 1): things made from materials and used in other
things. `machine_parts` already has a name. Metal and crystal make parts;
advanced benches, the drive repair and robots cost parts. This is where a
Crafter's work chains: ore, metal, parts, machine.

### 5. Jobs

- **Chopping and picking stop being mining.** Wild plants are gathered by
  an order of their own (the unused `forage` action), by the Labourer
  (decision 2).
- **A new job, the Refiner,** works every machine that turns a raw thing
  into a material: digester, smelter, loom, press (decision 3). It opens
  once one of those machines stands.
- **The Crafter** keeps the benches: finished goods and made parts.
- So a made thing passes through hands: a Miner digs ore, a Labourer
  hauls it, a Refiner smelts it, a Crafter makes the part.
- More kinds of material mean more hauling, which is the Labourer's work
  and already the busiest job.

### 6. Other factions

Everyone gets chains (decision 4), in two kinds:

- **The hive and the autonz convert directly.** Each has a structure that
  turns most things into what it needs, as needed: biomass for the hive,
  biomass and metal for the autonz. They gather the same wood, fruit, ore
  and stone as anyone, and the structure takes it. No intermediate
  materials and nobody to staff a machine. This is their character: the
  hive digests, the autonz reprocess.
  - The hive's biomass pool and the autonz converter node already exist
    and are the likely homes for this.
- **The greys get real chains,** as people do, with their own machines
  (they already have `refine_plastic`).
- **Rival human colonies** follow the people's chains, so the settlement
  director must learn them.
- **Every faction's soaks are at risk** from this, and the plan stages it
  so each faction changes in its own stage with its own soaks.

### 7. What else changes

- **Costs are re-priced** for people: builds, recipes and research that
  ask for biomass or metal ore are each looked at once. Draft numbers for
  the owner.
- **The tutorial** builds a bed, a table, a workbench and a lab, and
  mines. Its costs and its Training Ground must still work: wood has to be
  there, and whatever the smelter changes must not add steps before the
  first build.
- **The hold and start kits** carry made materials (metal, cloth), so a
  new run does not start by building a smelter.
- **The HUD's material slots** and the storage screens grow. Some
  grouping is needed (raw, made, food).
- **Farming** (`farming_plan.md`) is the first user of this: algae,
  crops, meat and the digester. Whichever is built first brings the
  digester.
- **Saves** break.

## Stages

1. **Wood and fruit, and the Refiner:** trees drop wood, fruit trees drop
   fruit, the forage order for the Labourer, the digester (if farming has
   not brought it) and the Refiner job, furniture re-priced in wood, meals
   from food. The hive's and the autonz's direct conversion, since they
   gather the same plants. The tutorial kept working.
2. **Fibre, resin, hide:** cloth, plastic and leather, their machines, the
   recipes that use them.
3. **Minerals:** the smelter and metal, stone in building, radioactive
   material as power. The widest re-pricing; the settlement director; the
   autonz's direct conversion of ore.
4. **Made parts:** `machine_parts` and the like, and the recipes that
   take them.
5. **The greys' chains.**

## Decisions (owner, 2026-11-29)

1. **All of it, with made parts:** organics, minerals, and a second layer
   of made parts.
2. **The Labourer gathers wild plants,** by the forage order. Chopping is
   no longer a Miner's work.
3. **A new Refiner job works the machines** that turn raw things into
   materials. The Crafter keeps finished goods. This moves the digester
   from the Crafter to the Refiner (`farming_plan.md`, decision 5,
   amended).
4. **Every faction gets chains.** The hive and the autonz have structures
   that convert most things into biomass and metals directly, as needed.
   The greys get chains like people's.
5. **The hold starts with made materials** (metal, cloth and the like),
   so the first landing builds straight away.
6. **One machine per conversion:** digester, smelter, loom, press,
   tannery and so on, each its own building.
7. **No raw ore in costs.** Costs ask for metal. Ferrite from salvage
   stands in for metal, and the hold's stock covers the first builds.
8. **The hive's and the autonz's direct conversion loses nothing:** what
   they bring in counts at full worth.

## Art

Drawn 2026-11-29. **Art only: none of it is in `data/assets.json` or any
blueprint.** Positions are (SpriteX, SpriteY). See `farming_plan.md`,
"Art", for the generator and for the digester's neighbours.

**Machines,** 32x32 on `assets/structures/colony_structures.png` (texture
`colony_structures`):

| Machine | Position | Turns |
|---|---|---|
| digester | (96, 224) | organics into biomass |
| smelter | (128, 224) | metal ore into metal |
| loom | (160, 224) | fibre into cloth |
| press | (192, 224) | resin into plastic |
| tannery | (224, 224) | hide into leather |

**Items,** 16x16 on `assets/items/items.png` (`SpriteSize` 16, white
tint):

| Item | Position | | Item | Position |
|---|---|---|---|---|
| wood | (224, 96) | | resin | (32, 112) |
| fruit | (240, 96) | | leather | (48, 112) |
| fibre | (0, 112) | | metal | (64, 112) |
| cloth | (16, 112) | | | |

Already in the game: `machine_parts` (48, 64), `plastic` (192, 64),
`stone` (240, 48), `metal_ore` (16, 64). Already drawn, not wired: hide
(48, 96) and meat (32, 96).

**Icon:** Refiner (144, 0) on `assets/interface/icons.png`, a funnel over
molten metal.

**Gathered plants,** 32x32 on `assets/structures/flora.png` (texture
`flora`, now 256x160), row y = 128. Each is the look of the plant in the
same column of row y = 0 after it is gathered, so a gathered plant keeps
its SpriteX and takes SpriteY 128:

| Plant | Gathered look | Position |
|---|---|---|
| `alien_flora` | cut to stubs | (0, 128) |
| `frosted_pointed_tree` | tall snapped stump in a snow drift, one frosted twig | (32, 128) |
| `fruit_tree` | the tree standing, no fruit | (64, 128) |
| `orange_tree` | slant-cut stump, orange leaves heaped beside it | (96, 128) |
| `pointed_tree` | low stump with a live branch, resin and a cone | (128, 128) |
| `round_tree` | wide old stump: roots, rings, moss, shoots | (160, 128) |
| `spikey_tree` | cut cactus | (192, 128) |
| `resin_bloom` | tapped stalks, a fallen cap | (224, 128) |

This assumes a gathered plant stays where it is, which the plan does not
say. If plants vanish as they do today, only the fruit tree's look is
needed, and only if fruit regrows.

**Forage order marker:** no art. Orders draw `task_reticle` with a tint
per action (`drawTasks`, `main_state.go`), so forage needs a colour.

**Reactor** (radioactive material as power), 32x32 on
`colony_structures`: idle (0, 288), running (32, 288). The sheet is now
256x320. What it is and does belongs to `expedition_setup_plan.md`.

**The greys' machines** (stage 5), 32x32 on
`assets/structures/grey_structures.png` (texture `grey_structures`, now
256x64), row y = 32, drawn in neutral grey with white lights so the
blueprint's tint colours them, like the rest of that sheet:

| Machine | Position |
|---|---|
| grey digester | (0, 32) |
| grey smelter | (32, 32) |
| grey loom | (64, 32) |
| grey press | (96, 32) |
| grey tannery | (128, 32) |

The plan does not yet say which machines the greys have; these mirror
people's five.

**Material group icons** for the HUD's slots, 16x16 on
`assets/interface/icons.png`, row y = 32: raw (0, 32), made (16, 32),
food (32, 32).

**Not drawn:** new structures for the hive's and the autonz's direct
conversion, which use the biomass pool and converter node they have.

## Open questions

- The full list of machines and what each costs, given that a smelter
  cannot cost metal a colony has no way to make (the hold's stock, or
  stone and wood).
- What a colony does when the hold's metal runs out before a smelter
  stands (decision 7 allows a dead end; a warning may be enough).
- The re-priced numbers for every build, recipe and research cost.

## Out of scope

- Item quality, wear and decay.
- Trade prices for the new items.
- Power as a system (`expedition_setup_plan.md` owns auxiliary power).
