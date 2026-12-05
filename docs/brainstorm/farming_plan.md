# Farming plan

Status: stages 1 and 2 built (see "As built"); the rest planned. Written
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
