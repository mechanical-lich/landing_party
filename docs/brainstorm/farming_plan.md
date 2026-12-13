# Farming plan

Status: stages 1 to 3 built (see "As built"); stage 4 planned. Written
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

**Gathered looks and seed packets** (drawn 2026-12-04, not wired): each
wild crop plant after its seed is taken is 96 to the right of the plant
on the same row: wild grain (96, 96), wild tuber (128, 96), wild gourd
(160, 96). A seed packet per crop, 16x16 on `items.png`: grain (208, 128),
tuber (224, 128), gourd (240, 128). The shared packet stays at (128, 96).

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

## As built

### Stage 1 (as built)

**Built.** (Developer detail: `docs/developer/farming.md`; player guide:
`docs/player/farming.md`.)

- **The algae vat** (`algae_vat`): one tile, solid, buildable aboard and on
  a site (Structures), no research. It grows by the campaign clock while
  tended, so it grows the same live, in the background, in transit and on
  a frozen level (counted when it next steps). Untended, it holds what it
  has; ripe, it holds and waits. Three looks from the owner's sprites:
  empty, growing (from a quarter grown), ripe.
- **The Farmer**, the eighth job: open once a vat stands on the level;
  tend and harvest orders (`tend`, `harvest`), queued for each vat by the
  level's step (a tend 8 hours before the last one runs out, a harvest
  when ripe); stat Con; traits green thumb (new: farm work x1.25) and
  diligent; shift 6 to 16. Work waits for a Farmer: no robot, and nobody
  of another job, takes it. A harvest goes into the Farmer's bag and to
  the stores like any carried material.
- **Algae** is its own material (sprite on `items.png`). Eaten raw by a
  person with no food item in reach, one unit at a time, at a mood ("Ate
  raw algae", -6 for a day). Cooked at the stove into **algae mash**
  (`cook_algae`, 1 algae), a food item with a small mood ("Algae again",
  -2 for a day). The Cook's stock counts meals and mash together and
  cooks algae first. Refined into biomass at the **digester**
  (`digest_algae`, 2 algae to 2 biomass).
- **The Refiner**, a ninth job: works the digester and only it; opens once
  a digester stands; stat Int; traits sharp and diligent; shift 8 to 18.
  The fuel refiner still makes only fuel and is still the Crafter's.
- **Every human ship starts with one vat**, in the start room's bottom
  right corner. The 20 rations stay.
- **The food line**, at the foot of the dashboard: the ship's food, then
  the current site's, as meals grown against meals eaten yesterday ("today
  so far" on the first day), amber with a plain reason when a vat is not
  growing ("a vat has no Farmer", "a vat waits to be tended", "2 vats wait
  to be harvested").
- **Field Manual:** a "Farming" article.
- **Tutorial:** one step added (owner, after the first build), `vat`, after
  waking three: the ship's vat is framed and the player clicks it; its
  inspector shows how it grows and who farms it. 32 steps.
- **Saves:** campaign version 10; older saves are refused. Each level's
  food line counts (and the day they belong to) are saved with it, for the
  ship and every site, so the line reads the same after a load (owner,
  before merge).

**The numbers** (all draft, all in `data/lives.json` `farm` and the
recipes and builds):

| What | Draft |
|---|---|
| Days for a tended vat to ripen | 4 |
| Algae a harvest gives | 12 (3 a day a vat) |
| A tend keeps a vat growing | 1 day (750 ticks), the next queued 8 hours before it runs out |
| Work: a tend, a harvest | 5 and 10 steps (a person acts about every 10 ticks: about 1.5 and 3 hours) |
| Raw algae feeds | 30 a unit |
| Algae mash | 1 algae, Food 40, 20 work at the stove |
| Digester | 2 algae to 2 biomass, 30 work |
| What a person eats | about 37 food a day (hunger rises one point every 20 ticks) |
| So one tended vat feeds | about 3.2 people on mash, 2.4 eating it raw |
| Moods | raw algae -6, algae mash -2, each for a day |
| Vat cost | 6 metal ore, 2 crystal, 20 build |
| Digester cost | 5 metal ore, 2 crystal, 20 build |
| Green thumb | farm work x1.25 |

One Farmer's day, with four vats (twelve awake): four tends (about 6
hours) and a harvest a day on average (about 3 hours), so one Farmer on a
10-hour shift keeps up with four vats.

**Choices on open points.**

- **Cooked algae is its own item, algae mash,** with a small mood, not a
  meal. The plan's design says a crew living on algae "is fed and not
  happy" and that crops "cook into meals with no mood cost", which reads
  as cooked algae costing something too. The Cook cooks algae before
  biomass, since the vat is renewable and biomass is also fuel; the order
  is data (`day.meal_recipes`).
- **"Someone with nothing better"** is a person with no food item in their
  bag or the stores. Algae mash is a food item, so raw algae is eaten only
  when there is nothing cooked at all.
- **Tending:** a tend keeps a vat growing for a day; a harvest tends it
  too. The plan says only that it needs a Farmer's tending.
- **The starting vat starts empty and untended.** The crew starts asleep;
  the first people woken take the Farmer's job on their own (a vat needs
  tending and nobody holds the job), as for any job with waiting work.
- **Where the starting vat stands:** the start room, not the pod room
  above it. The pod room's only way in is the start room's top doorway,
  and the crew just woken stand in its path; the pathfinder's search gives
  up around them and the Farmer never got there (found by the vmtest).
  The start room's bottom right corner blocks no bunk, doorway or tile
  (`TestVatSpot`).
- **"Food made"** is built as food grown in vats (in meals: one algae
  cooks into one meal's worth). Meals cooked from the hold's biomass are a
  stock being used, not food made, so they are not counted.
- **The food line sits at the foot of the dashboard.** The header line is
  full (fuel, shield, date, where) and the tab bar and buttons fill the
  rest. There is **no Site panel** in the game to put it on; the line
  shows the current site's food beside the ship's instead.
- **Craft stations belong to jobs** (`stations` in a job's data): the
  digester is the Refiner's alone. This is the general form the materials
  plan's other machines (smelter, loom, press) will need.
- **A job worth keeping** (`keep`): the guard, the cook and the farmer are
  not drawn away for having nothing queued. The guard and cook were ids in
  code; they are data now.
- **Only the player's human ship gets a vat.** Observer runs' and rival
  human expeditions' ships are abstract fleets, and the plan leaves rival
  colonies' farming to stage 4.

**Differs from the plan.** Nothing in the Decisions. Stage 1's list is
built as written; "food made" and the Site panel are as above. The plan's
"The tutorial is unchanged at first" gave way to one step at the owner's
asking: the `vat` step after waking three.

**Not built.** Farm plots, trays, crops, seed, animals, pens, research
gates, wood or fruit, other factions, rival colonies farming (stages 2 to
4 and the materials plan). No HUD slot for algae (it shows in the storage
screens). The young are fed food items only, never raw algae.

**Known problems.**

- Adding the green thumb trait and two jobs moved every person's rolled
  traits and disliked job (both come from the roll and a hash over the job
  list), so seeded crews differ from before.
- The pathfinder's search gives up around a crowd standing in a doorway
  (above). It is older than farming; the vat's place avoids it, but a vat
  built behind a crowded doorway would wait the same way.
- A Farmer between tends may still change job at dawn or after standing
  idle with other work queued; the next tend then waits until someone
  takes the job again (a few hours at most, since the empty job draws).
- The food line's "grown" counts growth, not harvests, so it reads
  smoothly; the algae arrives in harvests every four days.

**Sprites.** Used: the vat's three looks (0,224), (32,224), (64,224) and
the digester (96,224) on `colony_structures.png`; algae (112,96) on
`items.png`. **Still needed:** algae mash, a 16x16 item on
`assets/items/items.png` (a free cell of the owner's choosing; it borrows
the meal's (96,96) tinted green). The Farmer (128,0) and Refiner (144,0)
icons are drawn; the interface draws no job icons yet, so they are not
wired.

### Stage 2 (as built)

**Built.** (Developer detail: `docs/developer/farming.md`, "Stage 2";
player guide: `docs/player/farming.md`, "Crops".)

- **Three crops** as species in data (`data/lives.json` `farm.crops`),
  from the owner's drawings: **grain**, **tuber** and **gourd**. Each has
  what it yields, how long it takes, the seed it gives back, and its
  needs on four axes (light, temperature, ground, air), each a list of the
  values it grows in (an axis left out is any).
- **Where a crop grows.** Each biome has a climate (`data/biomes`,
  `climate`): forest, plains and alien forest are lit, temperate, soil,
  breathable; tundra is cold; desert is hot with sand; volcanic islands
  hot with soil; shallow sea water; crystal fields cold rock; the moon's
  lands cold rock with no air; asteroids dark too. A **farm plot** has its
  biome's climate; a **grow tray** has its own (lit, temperate, soil,
  breathable). Grain needs light, temperate, soil, air: forests, plains,
  alien worlds and trays. The tuber needs cold, soil and air, in light or
  dark: tundra only (an Earth-like world's poles, a frozen world), never a
  tray: "some only on worlds like their own". The gourd needs light, a
  temperate or hot climate, soil or sand, air: deserts, islands, temperate
  lands and trays. A hot-world gourd fails on the tundra, a cold-world
  tuber in a temperate tray.
- **Seed from wild plants** (decision 3): **wild grain** (forests 6,
  plains 8), **wild tuber** (tundra 8) and **wild gourd** (deserts 6),
  placed by biome on the owner's flora sprites. The order that takes seed
  is the Labourer's **Forage** order: a wild crop plant drops 2 seed and 1
  of its crop and leaves its gathered look (the owner's sprites, drawn
  after the first build), which grows back into the plant in 4 days, like
  the picked fruit tree. Seed is an item per crop (`grain_seed` and so
  on), each on its own packet.
- **The farm plot** (site only) and **the grow tray** (aboard only), on
  the owner's `crops.png` (a row per crop; tilled, sprouting, growing,
  ripe; plot then tray). Both are the Farmer's: **sown** (a Farmer fetches
  one seed from the stores and sows it), tended and grown by the campaign
  clock exactly as the vat, harvested (the crop and 2 seed back into the
  bag, then the stores) and sown again. A plot picks the first crop held
  as seed that grows there; the player picks another in its inspector.
- **Agronomy** (decision 8), a new tech, unlocks both; the vat needs none.
- **Crops are their own items** (grain, tuber, gourd), not biomass: eaten
  raw with no mood (when nothing cooked is in reach, before algae), cooked
  at the stove into a **meal** (2 of a crop) with no mood, or digested into
  biomass (2 to 2).
- **Worlds differ, and the player sees why.** The plot's or tray's
  inspector lists what the ground (or tray) gives and, for each crop,
  "grows here (seed in the stores: N)" or "will not grow here: needs a
  cold climate (here: temperate)". Its **Crop >** and **Sow** buttons are
  the sow order; a crop that will not grow is refused with the same
  reason, in the inspector and as a message. The **Star Map** shows "Grows:
  Grain, Tuber, Gourd" under an identified world's resource bars.
- **The food line** counts plots and trays with the vats, in meals, and
  says "a plot waits to be sown", "a tray waits for seed", "a plot has
  nothing it can grow", "a vat and 2 plots have no Farmer".
- **Seed stock:** the colony ship's hold carries 8 grain seed. No other
  vessel carries seed: they find theirs.
- **Field Manual:** the "Farming" article goes on to crops, seed, plots,
  trays and needs. The tutorial's steps are unchanged.
- **Saves:** campaign version 16; older saves are refused.

**The numbers** (all draft, all in data):

| What | Draft | Where |
|---|---|---|
| Grain | 5 days, 12 a harvest, 2 seed back | `lives.json` `farm.crops` |
| Tuber | 4 days, 10 a harvest, 2 seed back | same |
| Gourd | 4 days, 8 a harvest, 2 seed back | same |
| A sowing | 1 seed; 8 work steps | `farm.crops`, `farm.sow_work` |
| Tending | as the vat: a tend keeps it growing a day | `farm.tend_ticks` |
| A wild crop plant drops | 2 seed, 1 crop | `flora.json` |
| A gathered wild crop regrows in | 4 days | `flora.json` (`RegrowDays`) |
| Wild plants per biome | grain: forest 6, plains 8; tuber: tundra 8; gourd: desert 6 | `data/biomes` |
| Raw | grain 15, tuber 20, gourd 20 food a unit, no mood | `farm.raw_food` |
| Meal | 2 grain, tuber or gourd (Food 40), 20 work | `crafting_recipes.json` |
| Digester | 2 of a crop to 2 biomass, 30 work | same |
| Farm plot | 2 wood, build 10, Agronomy, site only | `build.json` |
| Grow tray | 4 metal ore, 1 crystal, 1 wood, build 20, Agronomy, aboard only | `build.json` |
| Agronomy | 2 metal ore, 4 biomass, 100, research lab, Int 8 | `research.json` |
| Colony ship seed | 8 grain seed | `expeditions.json` |
| Plot looks | growing from 50 percent | `farm.plot_growing_at` |

**How many one plot or tray feeds** (a person eats about 37 food a day; a
meal is 40): grain 2.4 a day, 1.2 meals, **about 1.3 people**; tuber 2.5
a day, 1.25 meals, **about 1.35**; gourd 2 a day, 1 meal, **about 1.1**.
Eaten raw instead: grain about 1.0, tuber 1.35, gourd 1.1. So a plot feeds
about a third of what a vat does (3.2 people on mash), for wood alone and
with no mood; twelve awake on crops need about nine plots or trays. A
plot's work is a tend a day (about 1.5 hours) and a sowing and a harvest
every four or five days, so one Farmer keeps four or five.

**Choices on open points.**

- **Which wild plants are crops: new plants placed by biome.** The owner
  drew three wild crop plants matching the three crop items, and the
  materials plan already made fruit trees give fruit and regrow (fruit is
  food, not a crop, and is not sown). So fruit trees stay as they are and
  the wild crops are their own plants. Foraged, a wild crop is left in its
  gathered look and regrows, so a world's wild seed renews (first built
  with no gathered look, since none was drawn; wired once the owner drew
  them). Biome features are appended last, so
  every earlier feature of a biome places as before.
- **The order that takes seed is Forage,** the Labourer's: decision 3 asks
  for "an order", and a wild crop is a plant like any other. A Farmer's own
  "collect seed" order would need a new cursor and would put a site's
  first seed behind the Farmer job, which opens only once a plot stands,
  which needs seed.
- **Needs are four axes with named values**, read from the biome under a
  plot (biomes already carry a temperature and humidity range; the
  climate block says it in the plan's words) and from the farm rules for
  a tray. The axis list is fixed in code; the values are data.
- **The grower is the vat's component** (`Plot`, `Tray`, `Crop`, `Sown`
  added), so the tend and harvest machinery, the clock, the background
  and frozen catch-up and the food line serve plots and trays unchanged.
- **Sowing takes one seed from the stores** (fetched as a build fetches its
  cost); each harvest gives seed back, so a plot pays for itself after its
  first harvest and seed grows slowly.
- **A plot picks its own crop** (the first held that grows there), so a
  plot just works; the player's sow order in the inspector chooses another
  or is refused with the reason. A sown plot keeps its crop until the
  harvest.
- **Plot on a site, tray aboard.** The tray's lamp and soil make the ship's
  climate; a plot is ground and has none aboard. A new build flag,
  `site_only`, mirrors `ship_only`.
- **Trays are not powered.** The vat is not a powered station (decision 2:
  it needs only a Farmer), and a tray dark until the drive is repaired
  would lock farming aboard behind the damaged opening's repair. The lamp
  is taken to run on the ship's own lighting, like the bunks'.
- **The Cook's order:** meals from fruit, then from grain, tuber and gourd
  (in that order), then algae mash. Fruit stays first so a run with no
  crops cooks exactly as before; crops come before mash because a meal has
  no mood.
- **No medicinal crop.** No art is drawn for a fourth species (a wild
  plant, an item, eight plot and tray looks), and the three drawn crops
  are food; the medkit stays cloth and biomass. A medicinal crop is a row
  on `crops.png`, a flora cell and an item away, all data.
- **Seed and harvests convert for the other factions.** The hive, the
  autonz and the greys turn the three seeds and three crops into biomass
  (their `converts`), so a wild crop plant is a biomass source for their
  gathering rungs like any plant (materials decision 8).
- **Agronomy is last in the colony's research list,** so an observer run
  or a rival researching in order reaches it after all it researched
  before.

**Differs from the plan.** Nothing in the Decisions. The plan's design
says a crop's needs decide where it grows "aboard, in a tray, if the ship
can give it what it needs": the ship gives one climate (a tray's); there is
no heated or cold room. The order that takes seed is the existing Forage
order, not a new one.

**Not built.** Animals, pens, troughs, meat (stage 3); rival colonies and
other factions farming (stage 4); soil quality, seasons, weather; crops
dying of neglect, cold or a breach; a HUD slot for crops or seed (the
storage screens list them); a medicinal crop; trays on a site or plots
aboard.

**Known problems.**

- **A harvest can ride in a Farmer's bag a long time** (the forager
  drop-off stall the materials stages saw): in the vmtest the tray's 12
  grain stayed in a bag, and went down to the site with its Farmer when
  they beamed down. Older than this stage.
- **A sowing beside a crowded corner** (the pathfinder giving up around a
  crowd, older): with the tray first placed in a corner of the start room
  whose one free neighbour a colonist stood on, the sowing was taken,
  its seed fetched, and released again by three Farmers in turn, so three
  seeds sat in bags. The seed is not lost (it goes to the stores with the
  bag), and the script now places the tray in the open.
- **Everything stage 1 listed** still holds (a Farmer may change job at
  dawn between tends; the food line counts growth, not harvests).

**Soaks** (`make soak`, all eight pass on the branch and on the base
72088db; compared table by table).

*First run.* The wild crops were scattered from the build's shared random
stream, so every later placement moved and a seed generated another world:
rows moved in six of the eight soaks, and hive run seed 10 had 5 bodies
starve (base none). With the scatter removed, every moved row was
identical to the base, so it was world drift, not anything the factions
did with the crops.

*Since: the wild crops have a random stream of their own* (owner, after
the first report). A biome feature can name a `stream`; it is placed after
every other feature from a source seeded by the build's seed and the name
(`generation.PlaceStreamFeatures`; `TestStreamFeaturesLeaveTheRestAlone`
checks that a world with them is the world without them plus the plants).
The gathered looks (the plants regrow) were wired before this run. Now:

- **Observer, expedition, autonz run, grey run:** identical to the base.
- **Autonz** node 7 (conversion 0.69 to 0.66) and **node 10** (0.69 to 0.60;
  **5 units die**, crew 8 to 5). Every other autonz row is the same.
- **Hive** seeds 2, 5, 10: the same units, pods and launches; hauls and
  the first graft move a little (seed 2's first graft 6930 to 8340).
- **Greyish** scout 2 (**2 of 3 crew lost**; hull plating at 12060, base
  12660), scout 4 (hull plating 21360, base 22140), scout 7 (**loses its
  technician**), warship 2 (shifted research), warship 4 (no research array,
  base 20520).
- **Hive run** seed 2 (first launch 13500, base 15750), seed 5 (14250, base
  12000), seed 7 (**1 body starves**).

**Cause: the factions forage the wild crops.** The hive, the autonz and
the greys convert the crops and seeds to biomass (`converts`), so their
gathering rungs count a wild crop plant as a biomass source and send
workers to it. With those six conversions removed (and the plants still on
the map), every moved row tried (autonz node 7 and 10, grey scouts 2 and
7, hive run 5 and 7) is identical to the base. The losses are units sent
on longer gathering trips. Whether the factions should gather wild crops
at all was the owner's call: without the conversion they ignore them and
play as on dev. **Decided (owner, 2026-12-05): keep as built**, the
factions forage wild crops for biomass, with the losses above.

**Sprites.** Used: `crops.png` (all twelve plot and tray looks), the wild
grain, tuber and gourd on `flora.png` (y = 96) and their gathered looks
(96,96), (128,96), (160,96), grain (144,96), tuber (160,96), gourd (176,96)
and a seed packet per crop (208,128), (224,128), (240,128) on `items.png`.
Not used: the shared seed packet (128,96), and the plot (32 to 128, 192)
and tray (0 to 96, 256) on `colony_structures.png` (`crops.png` row 0 is
the same grain look). **Still needed:** nothing.

**After the first report** (owner, 2026-12-04: the missing sprites drawn
on dev, merged here): the gathered looks and seed packets wired. The soaks
were not run for that alone; the run above, after the random stream, has
both.

### Stage 3 (as built)

**Built.** (Developer detail: `docs/developer/farming.md`, "Stage 3";
player guide: `docs/player/farming.md`, "Animals".)

- **Kept animals** as species in data (`data/lives.json` `farm.animals`),
  from creatures the game already spawns and whose young are drawn: the
  **critter** (small) and the **yeti** (large). Each says what it is caught
  from, whether it lives aboard, the pen room it needs, what it eats, how
  long it starves, breeds and grows, what it gives, and what a slaughter
  gives.
- **Husbandry** (decision 8), a new tech after Agronomy, unlocks the
  **trough**, the **pen gate** and the **pen fence**.
- **A pen** is the ground round a trough closed in by a pen fence, walls or
  doors, at most 150 tiles, never open to the map's edge, with **at least
  one pen gate** in its edge. Its room is its tiles. Aboard, a room with a
  pen gate in its open doorway is a pen (the ship's doorways are gaps). The
  trough's inspector says whether it makes a pen, and if not, why.
- **Catching** (decision 4): a new **Catch** order (the colony's Orders,
  cursor mode `catch`, its own task look). Click an animal: the hover says
  "Catch: Critter" or "Cannot catch" and why. A Farmer walks to it,
  catches it alive and carries it into a pen with room (it goes where they
  go), where it is let go. Kept, it loses its wild AI, is nobody's enemy and
  is not solid; guards leave an animal ordered caught alone.
- **Feed:** a Farmer fills the trough from the stores (biomass, then grain,
  tuber, gourd) with three days of the pen's eating, eight hours before it
  runs out. An unfed pen loses an animal each starve period.
- **Breeding:** fed pairs breed while the pen has room; the young wear the
  owner's young sheets (`critters_young`, `yetis_young`) and grow up into
  their parents' look.
- **Produce and slaughter:** fed adults give eggs (critter) or milk (yeti),
  which a Farmer collects once four wait. A kept animal's inspector has a
  **Slaughter** button; a Farmer slaughters it for meat and hide (a young
  one half). **Meat, eggs and milk** are their own items, cooked at the
  stove into a **meal** (two to a meal) as crops are, digested into biomass,
  and milk drunk raw.
- **Aboard or not:** a small animal (critter) lives in a pen aboard or on a
  site; a large one (yeti) only in a pen on a site's open ground (half its
  tiles natural ground), never aboard or on a built floor.
- **Moods:** "Animals about the place" (+3, a day) for everyone on a level
  with animals penned; "Saw an animal slaughtered" (-8, two days) for a
  soft-hearted person within 8 tiles of a slaughter.
- **The Farmer** opens once a trough stands, and gains catch, feed,
  collect and slaughter.
- **What the player sees:** the trough's inspector (the pen, room used, open
  ground, animals and young, feed and how long it lasts, fed or how long
  until one starves, produce waiting, breeding, Farmers); a kept animal's
  inspector (young or grown, in a pen or being carried, what it eats and
  gives); both in brief on the hover panel; the food line counts produce
  as it grows and meat at a slaughter, in meals, and says when a pen is
  hungry ("a pen waits to be fed", "a pen is hungry: no feed in the
  stores", "a pen is hungry with no Farmer").
- **Field Manual:** the "Farming" article goes on to animals and pens (and
  its stale "one vat feeds about three people" now says ten).
- **Saves:** campaign version stays 21 (below).

**The kept animals** (all draft):

| Animal | Size, where | Room | Eats a day | Starves | Breeds | Grows up | Gives | Slaughter |
|---|---|---|---|---|---|---|---|---|
| Critter | small: aboard or a site | 4 tiles | 1 feed | 2 days | 3 days a pair | 3 days | 2 eggs a day | 3 meat, 1 hide |
| Yeti | large: a site's open ground | 12 tiles | 3 feed | 3 days | 8 days a pair | 8 days | 4 milk a day | 10 meat, 3 hide |

**The numbers** (all draft, all in data; a day is 18,000 ticks, five minutes
at speed 1; a person acts about every 10 ticks):

| What | Draft | Real time at speed 1 | Where |
|---|---|---|---|
| Catch | 8 work steps (about 80 ticks), and the walks | about 1.5 s of work | `farm.pens.catch_work` |
| Fill, collect | 5 steps each (50 ticks) | about 1 s | `feed_work`, `collect_work` |
| Slaughter | 10 steps (100 ticks) | about 2 s | `slaughter_work` |
| A fill | 3 days of the pen's eating, queued 8 hours (6,000 ticks) before it runs out | 15 min; queued 1 min 40 s ahead | `fill_days`, `feed_lead` |
| Collecting | queued at 4 units waiting; a pen holds 3 days' worth | | `collect_at`, `produce_cap_days` |
| Starving | critter 2 days, yeti 3; another each as long again | 10 min, 15 min | `farm.animals` |
| Breeding | critter 3 days, yeti 8, per pair | 15 min, 40 min | same |
| Growing up | critter 3 days, yeti 8 | 15 min, 40 min | same |
| Pen | at most 150 tiles; a large animal's half open ground | | `max_tiles`, `open_ground` |
| Feed | biomass, grain, tuber, gourd, a unit one feed | | `farm.pens.feed` |
| Meals | 2 meat, eggs or milk: a meal (Food 40), 20 work; digester 2 to 2 biomass, 30; milk raw 20 | | `crafting_recipes.json`, `raw_food` |
| Trough | 2 wood, 1 metal, build 10, Husbandry, aboard or a site | | `build.json` |
| Pen gate | 2 wood, build 8, Husbandry | | same |
| Pen fence | 1 wood a tile, build 2, Husbandry, site only | | same |
| Husbandry | 2 metal, 6 biomass, 120, research lab, Int 8, after Agronomy | | `research.json` |
| Moods | kept +3 a day (given hourly while penned); slaughter seen -8 for two days, within 8 tiles | | `lives.json` |

**What one pen feeds** (a person eats about 90 food a day, 2.25 meals; a
meal is 40):

- **A critter pen of 40 tiles** holds nine critters (36 tiles of room).
  Eight adults lay 16 eggs a day, 8 meals: **about 3.6 people**. Their four
  pairs breed a young one every 3 days each, 1.3 a day; kept at nine by
  slaughtering the grown surplus, that is 4 meat a day, 2 meals, about 0.9
  people. **About 4.5 people in all**, for 9 feed a day.
- **A yeti pen of 100 tiles** holds eight yetis. Eight adults give 32 milk
  a day, 16 meals: about 7 people; four pairs breed one every 8 days each,
  0.5 a day, 5 meat, about 1.1 people. **About 8 people**, for 24 feed a
  day.
- A pen room aboard the size of the colony ship's engine room (29 tiles)
  holds seven critters: about 3 people.
- **Against a vat** (about five people since the owner's answers, ten
  before, for a Farmer's tending alone) and a plot (about four): a pen feeds
  about as many as a vat or more, but eats feed. Fed on
  biomass (not food) all it gives is gained; fed on grain, a critter pen's
  9 grain a day is 4.5 meals, about 2 people, so it gains about 2.5 people
  over eating the grain, and a yeti pen's 24 grain (12 meals) is a gain of
  about 2.7. The owner should judge: animals are better food (no mood
  cost, meat a second yield) but not more of it.

**Choices on open points.**

- **The kept animals: the critter and the yeti.** The game spawns the
  critter (forest, plains, alien forest, tundra, crystal fields), worms and
  the yetis of the yeti territory scenario; all three have drawn young
  (`critters_young`, `yetis_young`). The critter is the small one (it lives
  aboard), the plain yeti the large one. Worms burrow and the elder and
  ancient yetis are a scenario's fierce ones, so they are not kept. The
  wildlife sheet the plan names (`wildlife_32x48.png` and its young) is not
  wired to any creature in the game, so none of its animals can be caught
  yet: that is stage 4's "more species per biome".
- **What each gives:** the critter eggs (the drawn egg), the yeti milk (the
  drawn milk); meat (the drawn meat) and hide (already an item) from a
  slaughter. Hide goes to the tannery as before.
- **How a pen is recognised:** an enclosed area round a trough, with a pen
  gate in its edge (the task's "most likely"). A pen gate is required, not
  any door, so a ship of open doorways is never one pen by accident, and a
  fenced area with a door but no gate is not a pen. Walls, fences, doors,
  rubble and solid structures bound it; people and animals standing in it
  do not.
- **Who catches: the Farmer.** A catch needs a pen to carry to, and a pen
  needs a trough, which opens the Farmer's job, so unlike seed (stage 2's
  Forage, a Labourer's) the first catch is never behind the job.
- **Carrying:** the animal is "led": placed on its carrier's tile each step
  and drawn there, rather than put in the bag (a bag holds items; the drop-
  off would store a critter). A carry broken off sets it down, still kept,
  and the pen step queues the carry again.
- **A kept animal is not solid**, so a crowded pen never blocks the
  Farmer's path to the trough; it is no attack target and is not counted as
  wildlife by the biomes' spawns or the game master.
- **Animals live by the clock,** as the vat does: the trough's account (eaten,
  hunger, breeding, produce) is brought up to the campaign clock, so a pen
  lives the same in the background, in transit and on a frozen level.
  Animals out of a pen (being carried, or set down) neither eat nor breed.
- **Young eat as adults** and give half at a slaughter; they neither breed
  nor give produce.
- **Feed** is biomass first (it is not food), then the crops. Algae is not
  feed: the plan says "biomass or a crop".
- **Meat into a hearty meal, eggs and milk into a meal** (first built as an
  ordinary meal for all three; the owner asked for the better meal: see
  "After the owner's answers"). The meal recipes come after the crops' and
  before algae, so a run with no animals cooks as before.
- **Soft-hearted** was first the `warm` trait, to keep the seeded crews'
  rolls; the owner asked for a trait of its own (see "After the owner's
  answers").
- **The kept mood** is given hourly to everyone on a level with animals
  penned, so it holds while they are there and fades a day after.
- **Husbandry is last in the colony's research list,** after Agronomy, so a
  director researching in order reaches it after all it researched before.
  The settlement director has no rung that builds a trough, so rivals and
  the observer colony never keep animals (the soaks below).
- **Catch is the colony's order only:** the hive's, the autonz' and the
  greys' orders lists are their own.

**Differs from the plan.** Nothing in the Decisions. "Some wildlife can be
kept": two species, both from the critter and yeti sheets, not the wildlife
sheet.

**Not built.** More species per biome, special yields, rivals keeping
animals (stage 4); selective breeding; trade in animals; wounds and
sickness on animals (the wounds plan's stage 4); an animal's own hunger shown per animal (the pen's is shown); kept animals
following their pen when its fence is moved (they are carried back); a HUD
slot for meat or produce (the storage screens list them).

**Known problems.**

- **A click on a kept animal under a person opens the person.** Animals are
  not solid, so they share tiles; the click takes the person. Clicking the
  trough shows the pen.
- **The catch marker lags its animal** by up to 10 ticks while it wanders
  (the square follows it each pen step).
- **The pen fence blocks sight like a wall.** The plan drew it see-through,
  like the ruins' iron fence; tiles have no see-through flag in this game.
- **The yeti is rare outside the yeti territory scenario** (one in ten
  tundra sites after a day: below), so a large animal is seldom to hand.
- **A wild animal hunted by a hostile creature or a rival** is not spared
  by a catch order; only the player's guards stand down.
- Everything stages 1 and 2 listed still holds.

**Art.** Used: the pen fence (`tiles_farm.png`, the 16 pieces), the trough
empty (128,256) and full (160,256), the pen gate closed (192,256) and open
(224,256) on `colony_structures.png`; meat (32,96), egg (192,96), milk
(208,96) on `items.png`; the young sheets `critters_young_32x48.png` and
`yetis_young_32x48.png`. Not used: `wildlife_young_32x48.png` (no wildlife
sheet creature is in the game). **Still needed:** see the art spec under "After the owner's
answers" (the Catch icon, the hearty meal, the straw floor).

**Saves.** The campaign version stays **21**. The saved shape gains only
new things: two components (`Kept` on a kept animal, `Trough` on a trough),
saved with their entities as every component is, and four task actions in
the queue (a catch and a slaughter saved by the animal's stable id and the
work done; a fill and a collecting as a `FarmRequest`). No existing field
changed. A version 21 save has none of them, and each reads as zero: an
empty trough block is an empty pen, and nothing is kept
(`TestPenOldSaveShape` decodes the bare blocks and loads a run saved with
no pens; `TestPenSurvivesSaveAndLoad` round-trips a pen with an adult, a
young one, feed, breeding, produce and a half-done catch).

**Checks** (on b551208 unless said).

- `make test`: passes, 1 min 46 s (564 tests in the game package). New:
  `internal/game/farm3_test.go` (nine tests; the doctrine snapshot tests take
  the trough, gate, fence, Husbandry, the recipes and the Catch order).
- `make vmtest-all`: 77 of 77 pass, 2 min 58 s. New script
  `farming_pens` (frames in `vmtest/out/farming_pens/b551208/`:
  `0001_pen_built`, `0002_catch_cursor`, `0003_catch_marker`,
  `0004_pen_animals`, `0005_pen_young`, `0006_pen_hover`,
  `0007_pen_inspector`, `0008_kept_inspector`, `0009_slaughtered`,
  `0010_dash_food_line`). `make vmtest-check`: ok (`vmhook.go` changed).
- `make soak`: all eight pass on the branch (11fbcf7, and again on
  b551208 after the last pen-only fixes) and on dev f4c91ea (run from a
  `git worktree` of each); every one of the 87 table rows is identical in
  both branch runs. **Nothing moved.** No
  soak keeps animals: nothing builds a trough, and the pen step does
  nothing on a level with no trough and no kept animal. Husbandry, last in
  the colony's research list, is not reached within a soak's day. Times:
  dev 5 min 36 s, branch 6 min 53 s and 7 min 47 s (run beside other
  work).

#### After the owner's answers (2026-12-13)

The owner's answers to the first report's five questions, built on the
branch:

1. "Both should have their ups and downs. While vats can feed people, most
   of the food is a little gross for most people, so it does not maintain a
   happy mood over long periods of time. We can probably reduce how many
   people a single vat feeds as well if it's currently OP."
2. Yetis outside the yeti territory: "Rarely".
3. A better meal from meat: "Yes".
4. Soft-hearted: "Have it be soft hearted" (a trait of its own).
5. The art is drawn by the owner's art session, from the spec below.

**What eating gave before.** Raw algae "Ate raw algae" -6 for a day; algae
mash "Algae again" -2 for a day; a meal (from fruit, a crop, eggs or milk),
a ration pack and a protein bar nothing. Each meal's mood was the same on
the hundredth day of algae as on the first, so a crew on vat food held a
mood only a few points down.

**Vat food wears on mood** (`farm.vat_weariness`, all draft). Each meal of
vat food (raw algae or algae mash) counts one in a row (`LifeComponent
.VatMeals`); past **4** in a row (about two days of eating), "Sick of vat
food" is **-2 for each more**, down to **-20**, lasting two days from the
last. A meal of anything better clears it and the count: a meal, a hearty
meal, eggs, milk, meat, grain, tuber, gourd, fruit. Rations and protein bars
neither add nor clear. With the old eat moods on top, someone living on mash
for a week sits about 22 below where they were. A new trait **Not fussy**
(`plain_eater`, others group) minds none of it: no weariness and no raw
algae or mash moods ("most people", not all).

**A smaller vat.** A vat gave 90 algae in 4 days: 22.5 a day, as mash 900
food, **about ten people**: two and a half plots (about four each), more
than a 40-tile critter pen (about 4.5) for a Farmer's tending alone, with no
seed, no feed and nothing to build but the vat, aboard as well as on a site.
That is overpowered. **Now 45** (`farm.yield`): 11.25 a day, 450 food,
**about five people**: still the best food for the work, as the survival
food should be, but one vat no longer feeds a crew. The colony ship's crew
of twelve awake needs two or three vats, or a vat and plots or a pen. The
observer colony builds a vat per four colonists, which still covers them.
The quick soaks end before a vat's first harvest (4 days), so no soak sees
it.

**Rare yetis.** The tundra's spawnables add a yeti, at most one, a tenth of
one a day while there is none (`data/biomes/tundra.json`): checked hourly,
about one tundra site in ten has one after a day, about two in three after
ten days. No other biome is cold with soil and air (crystal fields are
rock).

**The hearty meal** (`hearty_meal`): cooked at the stove from **2 meat**
(`cook_meat`), Food **60** (a meal is 40: half again as filling) and a mood,
"A hearty meal" **+4 for a day**; it clears vat weariness. Eggs and milk
stay ordinary meals (two to a meal): the hearty meal is meat's. The food
line counts 1.33 meat to a meal (60 food from 2). The Cook keeps hearty
meals in the stock with meals and mash.

**Soft-hearted** (`soft_hearted`, others group, no other effect) is now the
slaughter mood's trait, in place of `warm`.

**Two traits moved the seeded crews,** as warned. Tests and scripts pinned
to a crew were fixed by setting what they need, as earlier stages did:
`TestLivesGriefAndMoment` clears the pair's traits before they talk; the
`day_length` script sets the guard to labour (the guard drew the night
shift); the `gate` script kills the vault's four guards as the party comes
in (the party now lost the fight; the owner's own commit 30622aa had
removed a kill there once the party won it). The `farming_pens` script
waits for a kept critter alone on its tile (`kept_alone`).

**The art spec** (for the owner's art session; wired now):

| Piece | Sheet | Cell (x, y), size | Sheet grows? | Match | Until drawn |
|---|---|---|---|---|---|
| Catch icon (task square and cursor) | `assets/interface/icons.png` (256x96) | (160, 0), 16x16 | no (the cell is empty) | the Farmer icon (128, 0) and the Forage icon (32, 32) | the catch square and cursor show the icon's dark backing, empty |
| Hearty meal (item) | `assets/items/items.png` (256x144, full) | (0, 144), 16x16 | **yes: to 256x160**, a new row at y = 144 | the meal (96, 96) and algae mash (160, 128) | it borrows the meal's sprite tinted brown (200, 140, 90); once drawn, `data/blueprints/items/consumables.json` `hearty_meal` takes SpriteX 0, SpriteY 144 and R, G, B 255 |
| Straw floor, two variants (a pen room's floor) | `assets/structures/colony_structures.png` (256x352) | (192, 320) and (224, 320), 32x32 each | no (both cells are empty) | the farm plot tilled (32, 192) and the trough (128, 256) | a straw floor built before the art draws nothing there (a dark tile) |

The straw floor (`straw_floor`) is a floor tile: Floors, Husbandry, 1
biomass a tile, aboard or on a site. It is the plan's "pen room's own
floor"; on a site it is built ground, so a large animal's pen should stay on
the open ground.

**The art is drawn** (dev 7f272a0, "Farming and food art", merged into the
branch): the Catch icon at (160, 0) on `icons.png`, the hearty meal at
(0, 144) on `items.png` (grown to 256x160), the straw floor at (192, 320)
and (224, 320) on `colony_structures.png`. The hearty meal now uses its
own cell, untinted; the stand-in notes are gone. The straw floor is a plain
floor tile (no autotile, a variant by place), and its two drawn cells wrap,
so a floor of it reads as one surface. The `farming_pens` script shows the
Catch icon on the cursor and the task square (`0002_catch_cursor`,
`0003_catch_marker`), a pen floored with straw (`pen straw`;
`0010_pen_straw`) and a hearty meal on the ground (`0011_hearty_meal_ground`).
Logs of the final checks are in the main checkout's `.claude/checks/`.

**Checks** (on ee904c6).

- `make test`: passes, 1 min 44 s. New: `TestVatFoodWears` (the grace,
  each more meal, the floor, rations neutral, a hearty meal clearing it and
  its mood, Not fussy), `TestYetiRareOnTundra`; `TestPenOldSaveShape` also
  decodes a life with no `vat_meals`. The save version stays **21**: the
  one new field (`vat_meals`) reads as zero, a person who has eaten no vat
  meal in a row.
- `make vmtest-all`: 77 of 77, 2 min 31 s (after the three scripts above);
  `make vmtest-check` ok.
- `make soak`: **all eight pass**, against dev f4c91ea. Rows moved in four
  soaks; each was traced by switching the changes off one at a time in a
  worktree and rerunning:
  - **The tundra yeti** (with it removed these rows are dev's): **hive run
    seed 10** (biomass 58 to 51, first launch 21510 to 21360; the same
    starved and died), **greyish scout 4** (stairs, tunnels, mines 6/0/21 to
    6/2/10, alloy refines 8 to 7, hull plating 21600 to 15750, hold end 27
    to 29, cancelled 5 to 6), **greyish warship 4** (alloy refines 9 to 8,
    cancelled 5 to 4). A yeti turned up on those runs' tundra. No crew lost.
  - **The two new traits** (with them removed, and the yeti, every row is
    dev's): **observer seeds 1, 2, 3, 4, 6, 7, 9, 10** (locker, lab and
    research ticks, tunnels, mines, stairs, builds and cancels move; seed 9's
    lab 1800 to 1250, seed 1's tunnel 67 to 35 and techs 2 to 1; all four
    alive throughout in every seed), **hive seed 2** (hauls 505 to 506),
    **greyish scout 2** (hull plating 14610 to 16710, cancelled 6 to 5),
    **scout 7** (no technician printed; stairs, tunnels, mines 8/1/5 to
    4/21/6; hull plating researched at 15390; hold end 34 to 38; cancelled
    10 to 6), **warship 2** (3 workers printed, not 1; refines 10 to 11; one
    field harness, not 2; field armour 9900 to 8580, skimmer pattern 13740 to
    16530; specimens 7 to 4; cancelled 1 to 4). The hive and the greys have
    no lives of their own, and the toggle shows the traits move them; how
    (most likely the human crews' rolls shifting a draw the whole run
    shares) is not traced further.
  - **Vat weariness and the smaller vat moved nothing** (with only the
    traits and the yeti removed, every row is dev's): no quick soak lasts to
    a vat's first harvest, and the weariness changed no row. The full soaks, which run for days, will show both.

