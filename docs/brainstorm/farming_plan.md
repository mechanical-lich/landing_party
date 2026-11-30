# Farming plan

Status: plan, first decisions settled (see Decisions), not built. Written
2026-11-29 against dev at 1df61ca.

## Goal

People can grow their own food, so a crew is not fed only by what the
player orders chopped.

- **First: algae, aboard the ship.** A vat that grows food on its own and
  keeps a crew alive on a long journey.
- **Then: native crops and animals,** found on the worlds the player
  visits and farmed aboard or on a site, wherever each one's needs can be
  met.

(Owner, 2026-11-29.)

## What exists today

- **Food items:** ration pack (Food 40), protein bar (20), meal (40).
- **Meals:** a Cook on shift queues `cook_meal` at a stove (2 biomass: one
  meal) while the colony holds fewer meals than people.
- **Biomass** comes only from the player's Mine/Chop orders on wild plants
  (trees, alien flora, resin bloom). It is also a fuel ingredient
  (`refine_fuel`: 2 biomass and 1 metal ore). Nothing regrows it.
- **The ship** starts with 20 ration packs, and crew aboard eat from the
  hold. Nothing aboard makes food.
- **No Farmer job.** The seven jobs are labourer, miner, crafter, cook,
  researcher, guard and minder. A job opens once its workplace stands, and
  the lives plan already names "a farm for Farmer".
- **A `forage` action** is in the Labourer's list and the task priorities,
  but nothing queues it.
- **Wild animals:** the critter (wanders, drops a protein bar when
  killed), worms and yetis, all of the `wildlife` faction. None can be
  caught or kept.
- **Wild plants** all drop biomass and nothing else; a "fruit tree" is a
  tree by another name.
- **Time away is simulated:** the ship and every staffed site tick in the
  background, so something that grows over time keeps growing while the
  player is elsewhere. Under `ftl_travel_plan.md`, journeys are played day
  by day, and the people awake aboard must eat through them.
- **Art already drawn, not wired** (`colonist_lives_plan.md`, "Later
  workplaces"): a farm plot with four looks (tilled, sprouting, growing,
  ripe) on `colony_structures.png`, and a Farmer icon (seedling). The
  rest is drawn too and listed under "Art".

## Design

### 1. The algae vat

- **A structure, buildable aboard** (and on a site). One tile, like the
  stove.
- **It grows by the clock.** A vat fills over a number of days, by star
  date, so it grows the same whether the ship is watched, in the
  background or in transit.
- **A Farmer tends and harvests it.** A ripe vat waits for a Farmer; the
  harvest is a stack of algae, and the vat starts again. An untended vat
  holds its crop but grows no more.
- **Algae is its own item** (decision 1), not biomass. It can be:
  - eaten raw by someone with nothing better, at a cost to mood;
  - cooked into food at the stove (a recipe that takes algae);
  - refined into biomass by a machine, for fuel and anything else that
    asks for biomass.
- **It is survival food.** A crew living on algae is fed and not happy.
  That is the reason to go looking for crops and animals.
- **Sized against the crew:** the draft is one vat feeding about three
  people awake, so the 12 awake aboard need four vats and a Farmer. The
  number is for the owner.

### 2. The Farmer job

- An eighth job, **open once a vat, plot or pen stands** on that level.
- **Work:** tend, sow, harvest; later feed, and slaughter on order.
- **Stat and traits** for choosing it, as the other jobs have. A new trait
  ("green thumb") is draft.
- Shift 6 to 16, like the Cook. The crop does not need night work.
- As with every job, work waits for a Farmer. A ship with vats and no
  Farmer awake goes hungry, and the dashboard should say why.

### 3. Native crops

- **A crop is a species** in data: what it yields, how long it takes, and
  its **needs**. A need is a short list: light or dark, warm or cold, soil
  or water, the air it breathes.
- **Needs decide where it grows:**
  - on a site whose world matches (outdoors, in a farm plot);
  - aboard, in a tray, if the ship can give it what it needs;
  - some only on worlds like their own.
- **Found on worlds.** Some wild plants are marked as crops. The player
  gets seed from them by an order on the plant (decision 3). Once a species is
  held as seed, it can be sown wherever its needs are met.
- **The farm plot** (already drawn) is the site workplace: sown, three
  stages of growth, harvested. Aboard, the same thing is a tray.
- **Crops are better than algae.** They cook into meals with no mood cost,
  and some give more: a better meal, a trade good, a fuel or medicine
  ingredient. The first crop a player finds changes what the crew eats.
- **Worlds differ.** A crop from a hot world fails on a cold one, so what
  a colony grows depends on where it is, and the ship carries only what
  can live in trays.

### 4. Animals

- **Some wildlife can be kept.** A species says whether it can be caught,
  what it eats, how much room it needs, what it gives (meat, eggs or
  milk, hide) and whether it can live aboard.
- **Caught alive** by an order (decision 4), then held in a
  **pen**: a fenced area or a room with a trough.
- **They eat.** Animals take feed (biomass or a crop) from the trough. An
  unfed pen dies off.
- **They breed** when fed and penned in pairs, up to the pen's room.
- **A Farmer feeds, collects and slaughters** on order. Meat is cooked
  like biomass, into a better meal.
- **Aboard or not, by their needs:** small animals in a pen room on the
  ship; large ones only on a site with open ground.
- People notice: a mood reason for keeping animals, and one for a
  slaughter seen by someone soft-hearted, are cheap to add and draft.

### 5. What else changes

- **The dashboard and Site panel** show food made per day against food
  eaten, since "are we feeding ourselves" is now a question with an
  answer.
- **The fuel refiner** still takes biomass. Algae reaches it only through
  the machine that refines algae into biomass, so a vat is a slow fuel
  source that costs a second step and someone to work it.
- **Other races:** humans only at first. The hive and the autonz have
  their own economies; the greys could take trays later.
- **Rival human colonies** (the settlement director) would build vats and
  plots as a rung on their ladder. Not in the first stage.
- **The tutorial** is unchanged at first. The Field Manual gains a
  "Farming" article.
- **Expedition setup:** a colony ship's "seed stock" in that plan's draft
  table becomes real: starting seed for one crop. Every human ship
  starts with one vat (decision 7).
- **Saves** break: new components for growth and pens.

## Stages

1. **Algae and the Farmer:** the vat, growth by star date, the Farmer job,
   algae as its own item (eaten raw, cooked), the digester, the ship's
   starting vat, the food line on the dashboard. Playable on its own, and
   what long journeys need.
2. **Farm plots and native crops:** the research, species and needs in data, seed from
   wild plants, plots on a site and trays aboard, crops into meals.
3. **Animals:** the research, catching, pens, feed, breeding, produce and slaughter.
4. **Variety and rivals:** more species per biome, special yields, the
   settlement director farming.

## Materials direction (owner, 2026-11-29)

Farming is the first step of a wider change: **not everything is going to
be biomass.** Different things become different items, and machinery
converts one into another. The aim is more reason for the different jobs,
more depth and more realism.

For this plan that means:

- Algae, each crop's harvest, meat and other animal produce are their own
  items.
- Each has its own uses (eaten, cooked, crafted with), and each can be
  refined into biomass by a machine where something asks for biomass.
- Recipes that mean "food" should ask for food items, and recipes that
  mean "organic matter" keep asking for biomass.

## Decisions (owner, 2026-11-29)

1. **Algae is its own item.** It can be eaten raw, converted into food,
   or refined into biomass for fuel and other uses. See "Materials
   direction".
2. **A vat needs only a Farmer.** No power and no input.
3. **Crops are found as seed from wild plants,** taken by an order. A
   species held as seed can be sown wherever its needs are met.
4. **Animals are caught alive by an order** and carried to a pen.
5. **A new machine refines things into biomass.** A digester (name
   draft) with refining recipes, like any bench. The fuel refiner keeps
   making only fuel. First decided as the Crafter's work; amended the same
   day by `materials_plan.md` (decision 3): a new **Refiner** job works
   it. If farming is built before the materials plan, the Refiner job
   comes with the digester.
6. **The wider materials split is its own plan.** This plan adds only its
   own items (algae, crop harvests, seed, meat and other animal produce).
   Wood, fruit from wild trees and the wider conversion chains wait for a
   materials plan.
7. **Every human ship starts with one vat,** enough for about three
   people awake. More must be built. The 20 rations stay.
8. **The vat needs no research; the rest does.** Plots and trays, then
   pens, are each unlocked by research.

## Art

Drawn 2026-11-29, in the game's style. **Art only: none of it is in
`data/assets.json` or any blueprint.** Positions are (SpriteX, SpriteY).
The generator is `scripts/art/farm_materials.py` (local, not in the repo);
its positions are also in `scripts/art/farm_materials.layout.json`.

**Structures,** 32x32 on `assets/structures/colony_structures.png`
(texture `colony_structures`, now 256x288):

| Sprite | Position | For |
|---|---|---|
| algae vat, empty | (0, 224) | just harvested |
| algae vat, growing | (32, 224) | part grown |
| algae vat, ripe | (64, 224) | waiting for a Farmer |
| digester | (96, 224) | refines organics into biomass |
| grow tray: tilled, sprouting, growing, ripe | (0, 256) (32, 256) (64, 256) (96, 256) | a plot aboard, under a lamp |
| trough, empty | (128, 256) | an unfed pen |
| trough, full | (160, 256) | |
| pen gate, closed | (192, 256) | wire like a door (`Door.OpenedSpriteX`) |
| pen gate, open | (224, 256) | |

The farm plot and its four looks are at (32 to 128, 192), from
`colonist_lives_plan.md`.

**Pen fence:** a new sheet, `assets/tilesets/tiles_farm.png` (512x32), a
wooden post-and-rail fence in the 16-piece bitmask form (`autoTile` 2:
N=1, S=2, W=4, E=8, piece m at x = m * 32). It is see-through, like the
iron fence on `tiles_ruins.png`.

**Items,** 16x16 on `assets/items/items.png` (`SpriteSize` 16, white
tint), row y = 96:

| Item | Position | | Item | Position |
|---|---|---|---|---|
| algae | (112, 96) | | gourd (crop) | (176, 96) |
| seeds (a packet, any species) | (128, 96) | | egg | (192, 96) |
| grain (crop) | (144, 96) | | milk | (208, 96) |
| tuber (crop) | (160, 96) | | | |

Meat (32, 96) and hide (48, 96) were already drawn for
`content_variety_plan.md`.

**Wild crop plants,** 32x32 on `assets/structures/flora.png` (texture
`flora`, now 256x128), row y = 96: wild grain (0, 96), wild tuber
(32, 96), wild gourd (64, 96). They match the three crop items, as a
draft answer to the first open question (new crop plants placed by
biome). 
**A look per crop species:** a new sheet, `assets/structures/crops.png`
(256x96), 32x32 cells. One row per species (grain y = 0, tuber y = 32,
gourd y = 64). Columns are the farm plot tilled, sprouting, growing and
ripe at x = 0, 32, 64, 96, then the grow tray the same at x = 128 to
224. So SpriteX = stage * 32 (+128 for a tray) and SpriteY = species *
32. The plot and tray on `colony_structures.png` are the grain looks and
can stand in before a species is known. Generator: `scripts/art/crops.py`.

**Kept animals' young:** `assets/entities/wildlife_young_32x48.png` is
the wildlife sheet (`content_variety_plan.md`) with every animal at about
two thirds size, in the same cells with the same two frames. A young
animal keeps its parent's SpriteX and SpriteY and swaps texture. It was
made by shrinking, so details are coarse. The same was done for
the animals in the game today: `assets/entities/critters_young_32x48.png`
(ancient worm, critter, worm) and `assets/entities/yetis_young_32x48.png`
(ancient, elder and plain yeti), each matching its adult sheet cell for
cell. Generator: `scripts/art/young.py`.

**Icons:** Farmer (128, 0) and Refiner (144, 0) on
`assets/interface/icons.png`.

**Not drawn:** a pen room's own floor.

## Open questions

- Which wild plants are crops, given that wild trees keep dropping
  biomass until the materials plan (decision 6): new crop plants placed
  by biome, or existing flora marked as crops.
- How many people one vat feeds, and how long a crop takes.
- Whether crops and animals can die of neglect, cold or a breach.

## Out of scope

- Farming for the hive, the autonz and the greys.
- Soil quality, seasons and weather.
- Selective breeding or engineered crops.
- Trade in crops and animals beyond what the item system already allows.
