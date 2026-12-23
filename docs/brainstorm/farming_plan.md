# Farming plan

Status: stages 1 to 4 built and on `dev` (see "As built"; checked
2026-12-23). Written 2026-11-29 against dev at 1df61ca.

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

> **Note, 2026-12-23:** this section is as it was before stage 1. The
> Farmer, plots, trays, crops, pens and kept animals are all built, and
> there are sixteen jobs.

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

> **Note, 2026-12-23:** wired by stages 1 to 4: the vat, digester, trays,
> trough, pen gate and fence, the items and seed packets, the wild plants
> with their gathered looks, the crop looks, stage 4's six crops, and the
> young animals' sheets. "Not wired" below is as of the day each was drawn.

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

**Stage 4's six crops** (drawn 2026-12-20, art only, not wired; generator
`scripts/art/crops4.py`). The crop's order i is flax 0, gumweed 1, bean 2,
bloompod 3, lichen 4, sedge 5. Every cell that was there before is
unchanged.

| Piece | Sheet | Cells |
|---|---|---|
| Plot and tray looks | `assets/structures/crops.png`, grown from 256x96 to 256x288 | row 3 + i, so SpriteY = (3 + i) * 32: flax 96, gumweed 128, bean 160, bloompod 192, lichen 224, sedge 256. Columns as rows 0 to 2 (plot at x = 0 to 96, tray at 128 to 224) |
| Wild plant | `assets/structures/flora.png`, grown from 256x160 to 256x224 | (i * 32, 160) |
| Wild plant, picked | the same sheet | (i * 32, 192), under its plant |
| Items | `assets/items/items.png`, row y = 144 (size unchanged) | bean (48, 144), bloompod (64, 144), lichen (80, 144) |
| Seed packets | the same row | flax (96, 144), gumweed (112, 144), bean (128, 144), bloompod (144, 144), lichen spores (160, 144), sedge (176, 144) |

The wild plants are at y = 160 and 192, not the y = 128 the stage 4 spec
asked for: that row already holds the stumps and cut looks.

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

> **Note, 2026-12-23:** each stage's "Not built" list is as of that stage.
> Plots, crops and seed came with stage 2, animals, pens and meat with stage
> 3, more species and rival colonies farming with stage 4. Save version
> numbers up to 21 in this plan are from before the numbering was restarted
> at 1 (04eaf21, 2026-12-13). The code's `CampaignVersion` is 16 today.
> Stage 4's version 8 is in the new numbering.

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


### Farmers by choice (as built, 2026-12-13)

**The cause.** Farmer is the only job whose stat is Con (`data/lives.json`),
and the colonist blueprint (`data/blueprints/entities/colonists.json`) gave
Str, Dex and Int 10 but no Con, so Con was 0. `aptitude`
(`internal/workerai/life.go`, (stat - 10) / 2) gave every colonist -5 for
Farmer, which exactly cancelled the +5 `ChooseJob` gives a job with work
waiting and nobody in it. Confirmed in code and by the job-score trace on
dev c8b7b7a (Farmer scored 1.0 in 231 of 244 choices). Nobody chose
Farmer unless the player set it, and `farmStep` (`workRate` on Con) ran at
its floor for anyone who did.

**What changed.**

- The colonist has `"Con": 10` beside its other stats. It is the only
  blueprint that is a person: teens become `colonist` (`becomeTeen`), and
  pod survivors, mission people and rival human colonies (`crew` in
  `data/factions.json`) are made from it too. Babies and youngsters have no
  Stats (no job, no work rate) and were left alone. The robots never take
  farm work (`states.go`) and were left alone.
- What else reads Con: `ChooseJob` and `LeanJob` (the pod inspector's "Would
  lean to"), `workRate` for farm and pen work, `progression` (farm and pen
  work raise Con levels, now from 10, not from 0), the lean draws in
  `data/expeditions.json` (a vessel's or mission's Con points now sit on
  10), and the entity inspector's "Con" line (now 10 or more, not 0). No
  trait changes Con, and nothing in use in ml-rogue-lib reads it
  (`rlbodycombat`'s Con save is not used). The pod inspector's stat preview
  lists Str, Dex, Int and Health and does not show Con.
- A person saved before then (save version 21: Con 0, or lean points) loads
  with the blueprint's Con added (`world.addMissingCon`, in `RebuildEntity`).
  Nothing lowers Con, so a person saved since has at least 10 and is left
  alone. The save's shape and version (21) do not change.
- **Free time passes over a seat behind a wall.** When the first step of
  the only route to a seat is a wall beside the person, `MoveTowardsTarget`
  dropped the route with the refused step, so the `SeatsOut` check
  (`path.CrossesSolid` on the route) saw nothing and the seat was tried
  every turn all evening. `spendFreeTime` now plans the route again
  (`pathTo`) when that happens. Test `TestFreeTimePassesOverSeatBehindAWall`
  fails without it.
- **Single-file walkers stop trading places.** `tryStepAside` and
  `tryColonistSwap`: someone just moved aside or swapped back
  (`WorkerComponent.Displaced`, 3 turns, `json:"-"` so not saved) moves
  nobody in turn. Test `TestCrowd_SingleFileWalkersDoNotTradePlaces` fails
  without it.
- **Hunger with no food keeps a worker working** (`NeedsSystem`). With the
  walking rule, the quick hive soak moved in every seed and hives 2 and 10
  starved (17 and 9 starved, 6 and 1 bodies at the end). Traced in seed 2:
  the rule refused a move only 22 times, all before tick 9,700 of 30,000,
  but it set the run on another course, one where the food lying near the
  nest (a forage at 36,410, prey to retrieve at 38,405 and round it) ran out
  by tick 8,000, leaving only forage tasks 20 to 30 tiles out. Both runs
  live hand to mouth (biomass near 0 throughout). From then the viners and
  slashers, the hive's only gatherers, were hungry: each turn `NeedsSystem`
  put a hungry idle worker in `findfood` without asking whether there was
  food (waking and dropping a carry did ask), `HandleFindFood` found no
  biomass and set them idle, and the next turn sent them looking again; the
  idle state that would have taken a forage task never ran, and the hunger
  interrupt dropped any forage they held. The queue stood at 6 forage and 3
  retrieves, none taken, from tick 8,000 until the hive starved. So the
  walking rule did not starve the hive: any small change could send it down
  that course, and a colony of people with empty stores would do the same.
  Hunger now sends a worker for food, or off an interruptible task, only
  when `FoodAvailable` (their diet, in the bag or the stores). Test
  `TestHungerWithNoFoodKeepsWorking` fails without it. With it and the
  walking rule for every worker, hive seeds 2 and 10 end with 22 bodies
  each, launch, and starve 0 and 1.
- **Nobody gets off a bed into a closed corner** (`stepTo`, used by
  `dismountSleeper` and `stepOffBed`). The `materials` vmtest script's
  Refiner, Corda, had climbed into the bed at 49,51 from the corner at 48,50
  before the script placed the resin press at 47,51. Corda woke back onto
  that corner, where the press, the teleporter at 48,51, a bed and the hull
  wall leave no way out on four sides, and stood there with the tannery's
  hide for the rest of the script. A player who builds beside a sleeper can
  do the same. A corner is now taken only when one of the two tiles it is
  reached past holds nothing solid but a person. Test
  `TestOffBedNotIntoAClosedCorner` fails without it. With the rule switched
  off this failure stays, so the job reshuffle from Con moved it (Corda had
  not slept there before), not the walking rule.
- The observer soak prints a second table, the colony's food
  (`soakFoodTable`): Farmer from, vat tended %, ripe unharvested ticks,
  harvests, first harvest (tick and day), mash cooked, food eaten, algae and
  mash at the end.

**The stall.** With Con 10, `TestLivesCookSeatTable` and
`TestFreeTimeSkipsUnreachableSeat` failed every time. Two separate game
faults, both traced on a map dump:

- *TestLivesCookSeatTable.* The test's stove (52,54) and dining table
  (51,55), with the bunks and the hull walls, close in the ship's vat
  (52,55) on every side. crew[1], now the Farmer by choice, could not reach
  it and stood at 54,55, on the far side of the start room's hull wall,
  taking and dropping the tend. At free time the nearest seat was the
  table, 3 tiles off. The only route found ran through the hull wall at
  53,55, its first step, so the route was dropped before the solid-tile
  check: the seat was never passed over and they never moved. A player can
  hit this. Anyone in free time standing against a wall whose nearest seat
  lies behind it and is reachable only the long way round would stall the
  same way. Fixed in the game, as above.
- *TestFreeTimeSkipsUnreachableSeat.* Sable (crew[0], now the Farmer) and
  Oren (crew[1]) both went to the bench through the start room's one-wide
  gap at 50,52, Sable behind and taking its turn first. Sable moved Oren
  aside into the nook at 50,51 and stepped up; then Oren, his route now
  through Sable, moved Sable aside into 51,52 and stepped up, every turn.
  Neither ever reached the bench. A player can hit this wherever two of the
  crew walk the same way in single file. Fixed in the game, as above.

No test was changed to pass. `TestFarmTrayAboard` no longer sets its
Farmer by hand: someone now takes the job once the tray needs sowing, and
the test passes that way (only a Farmer sows, so the choice is checked).
New: `TestFarmFarmerByChoiceKeepsVatTended` (aboard, nobody set: someone
holds Farmer and the vat is tended in at least 95% of samples over two
days; on dev someone held Farmer in only 373 of 700 samples) and
`TestOldSavePersonGetsCon`.

Known, not changed: in `TestLivesCookSeatTable` the stove and table the
test places close the ship's vat in, so it cannot be tended there; the
test is about the cook and the seats and passes. A player who boxes a vat
in gets a Farmer taking and dropping its tend all shift; see the questions.

**The observer colony's food** (full observer soak, 108,000 ticks, six
days). Dev c8b7b7a: seed 1 died out (first death at tick 104,400, none
alive at the end), the other nine kept four alive; nobody held Farmer
unless the job happened to win at 1.0, and in the traced seeds the vat was
never tended (seed 2) or ripened and was never harvested (seed 1). This
branch (3a7a37d): four alive at the end in all ten seeds. From the new food
table:

| Seed | Farmer from | Vat tended % | First harvest (day) | Mash cooked | Eaten |
|---|---|---|---|---|---|
| 1 | 650 | 99 | 4.0 | 13 | 1900 |
| 2 | 650 | 96 | 4.2 | 14 | 1970 |
| 3 | 650 | 99 | 4.1 | 1 | 1980 |
| 4 | 650 | 96 | 4.2 | 42 | 1930 |
| 5 | 5800 | 83 | 5.0 | 20 | 1960 |
| 6 | 650 | 97 | 4.2 | 28 | 1910 |
| 7 | 650 | 98 | 4.1 | 28 | 1945 |
| 8 | 650 | 99 | 4.1 | 13 | 1940 |
| 9 | 650 | 97 | 4.2 | 4 | 1940 |
| 10 | 650 | 98 | 4.0 | 16 | 2090 |

One harvest each in six days (the vat ripens in about four tended days).
Seed 5's vat stood from tick 1,000 but nobody took Farmer until 5,800:
people rethink their job at dawn or after standing idle
(`lifeIdleReconsider`), and all four were building; the tended share
counts the samples before. Algae at the end (38 to 54) is near the kit's
48, so the colony is not yet living off the vat alone in six days.

**Tests and scripts that moved.**

- `TestLivesCookSeatTable`, `TestFreeTimeSkipsUnreachableSeat`: failed
  with Con 10; fixed in the game (the stall, above). Unchanged.
- `TestFarmTrayAboard`: its hand-set Farmer is gone (above).
- `TestBackgroundStepKeepsWorkerChatterOutOfTheLog`: it used the hunger
  interrupt only to make a worker post chatter; with hunger putting work
  down only for food there is, its worker now carries a ration. What it
  checks (background chatter stays out of the live log) is unchanged.
- vmtest `materials`: the click on the loom (line 105) and on the reactor
  (line 192) landed on a person standing on the machine's tile (the
  script's debug `place` puts a machine under whoever stands there, and
  with jobs chosen anew different crew stood there). Both now use
  `debug station`, made for exactly this. Its tannery step then failed on
  the closed-corner fault, fixed in the game (above).
- The tutorial sets jobs by hand where it teaches them (Miner, Crafter) and
  says someone takes the Farmer's work once the vat needs it, which is now
  true; nothing in it or the other vmtest scripts relied on nobody farming.

**Quick soak rows that moved**, against dev c8b7b7a's `soak.log` (the
baseline for cd2cdee too: derelicts stage 1 matched it row for row). Each
moved row was attributed by rerunning the quick soaks on 3a7a37d with the
walking rule off (`soak-toggle-walkrule-off.log`) and with the hunger fix
off (`soak-toggle-hungerfix-off.log`, `-rest.log`):

- **Expedition, grey run**: nothing moved.
- **Autonz (all 15 rows), greyish (scout 4, 6, 10; warship 1 to 5),
  autonz run (seeds 1, 2, 5, 6, 7, 10)**: the walking rule alone; with it
  off every one of these rows is dev's. Timing only: all pass.
- **Hive (all 10), hive run (all 10)**: both the walking rule and the
  hunger fix move them. On the quick hive soak: dev starved 4 and launched
  9 of 10; the hunger fix alone starved 0 and launched 10; the walking rule
  alone starved 30 and launched 8 (seeds 2 and 10 collapse, the fault
  traced above); the branch, both, starved 1 and launched 10. The hunger
  trap was already costing the hive on dev (seed 6's four starved, seed 2's
  missing launch). Hive run: nobody starved (dev 3 in seed 10).
- **Observer**: seeds 5 and 8 the walking rule alone; seed 2 the walking
  rule and more; seeds 1, 3, 6, 10 neither, so the job reshuffle from Con 10
  (or the bed-corner fix; not separated further). All four alive
  throughout in every seed.
- **Full soaks**: observer as in the table above; expedition landings,
  survivors and builds as dev's, director `orders` moved in five seeds (74
  to 83 against 75 to 79), traced on seed 10 to the walking rule (with Con
  removed and the rule kept the row is the branch's): repeat food-chain
  orders (protein press, a haul, a smelt, one research), timing only.

**Save version.** Unchanged at 21; nothing saved changes shape
(`WorkerComponent.Displaced` is `json:"-"`). A version 21 save's people
load with their saved Con plus the blueprint's 10 (`addMissingCon`).

**Checks** (logs in the main checkout's `.claude/checks/`):

- `make test`: passes on **3a7a37d** (`3a7a37d/make-test.log`, 1 min 48 s).
  Its first run (`make-test-run1-timing.log`) failed
  `TestContentPresetsBuild` on a build of 100.08 ms against its 100 ms
  limit under the parallel run; rerun alone, it passed.
- `make soak`: all eight pass, on **67543ea**; 3a7a37d differs from it only
  in `bg_chatter_test.go`, so the logs stand for it.
- `make soak-full-observer`, `make soak-full-expedition`: pass, on 67543ea.
- `make vmtest-all`: 78 of 78, on 67543ea.

**Questions for the owner.**

1. A vat the player boxes in (as `TestLivesCookSeatTable`'s stove and table
   do the ship's) gets a Farmer who takes and drops its tend all shift.
   Should an unreachable vat's work be passed over (as free time passes
   over a seat), or flagged on the vat ("cannot be reached")? Not built.
2. A colony with nobody idle takes Farmer only at the next dawn (seed 5:
   tick 5,800). Should a vat that needs tending prompt a rethink sooner, as
   a wounded person prompts one for Medic? Not built.
3. In six days the observer colony harvests once and ends near its starting
   algae: the vat feeds about three, the party is four. Is that the intended
   margin? No threshold was changed.

### Stage 4 (as built)

**Built.** (Developer detail: `docs/developer/farming.md`, "Stage 4"; player
guide: `docs/player/farming.md`.) Commits on `claude/farming-4-8f927d`:
c3ce974 (species, special yields), 8556a77 (derelict goldens), 026d7dc
(merge of dev), 4df9efd (wild grazers out of the hive's play), 7d7dae7 (the
director farms), 5c74578 (the owner's answers), d16b7d4 (rival kit algae),
20e43d3 (Agronomy's metal held from when the digester can go up).

**Species by biome** (found wild there and growing there; every biome a
colony settles with air; the moon's, the asteroids' and the shallow sea
grow nothing outdoors):

| Biome | Crops before → after | Animals before → after |
|---|---|---|
| Forest | grain → grain, beans | critter → critter, fowl, scurrier |
| Plains | grain → grain, flax | critter → critter, fowl, scurrier |
| Tundra | tuber → tuber, flax | critter, yeti → + snowbird |
| Desert | gourd → gourd, gumweed | none → gum beetle, sand lizard |
| Volcanic island | none → gumweed, beans | none → gum beetle, sand lizard |
| Alien forest | none → beans, bloompod | critter → critter, bulb walker |
| Crystal field | none → lichen, sedge | critter → critter, crystal mote |

**New crops** (all DRAFT; `data/lives.json` `farm.crops`):

| Crop | Needs | Days | Harvest | Special |
|---|---|---|---|---|
| Flax | light, temperate or cold, soil, air | 5 | 40 fibre | the loom (cloth); not food |
| Gumweed | light, hot, sand or soil, air | 4 | 30 resin | the resin press (plastic); not food |
| Beans | light, temperate or hot, soil, air | 4 | 80 | raw 10; 2 a meal |
| Bloompod | light, temperate, soil, air | 6 | 45 | 2 a hearty meal; raw 20 |
| Lichen | cold, rock or soil, air (any light) | 3 | 36 | 3 a meal; raw 10 |
| Sedge | light, cold, rock, air | 4 | 30 fibre | the loom; not food |

Each gives 2 seed back; a wild plant drops 2 seed and 1 of its harvest and
regrows in 4 days. Wild counts: beans forest 5, volcanic 5, alien 4; flax
plains 6, tundra 4; gumweed desert 6, volcanic 5; bloompod alien 6; lichen
crystal 6; sedge crystal 5 (spawnables a tenth of that a day).

**New animals** (all DRAFT; `farm.animals`; wild as grazers on the owner's
wildlife sheet, young drawn):

| Animal | Size, room | Feed a day | Starve / breed / grow (days) | Gives | Slaughter |
|---|---|---|---|---|---|
| Fowl | small, 3 | 1 | 2 / 3 / 2 | 3 eggs a day | 2 meat |
| Scurrier | small, 3 | 1 | 2 / 2 / 2 | — | 2 meat, 2 hide |
| Snowbird | small, 4 | 1 | 3 / 4 / 3 | 2 fibre a day | 2 meat |
| Gum beetle | small, 2 | 0.5 | 4 / 3 / 2 | 1.5 resin a day | 2 biomass |
| Bulb walker | small, 4 | 1 | 3 / 4 / 3 | 3 biomass a day | 3 biomass |
| Crystal mote | small, 2 | 1 | 3 / 6 / 4 | 0.5 crystal a day | 1 crystal |
| Sand lizard | large, 10 | 2 | 4 / 6 / 6 | — | 8 meat, 4 hide |

Spawnables: fowl and scurrier 5 (3 a day) in forest and plains; snowbird 5
(3) tundra; beetle 6 (4) and lizard 2 (0.3) desert and volcanic; bulb
walker 5 (3) alien forest; mote 6 (4) crystal field.

**Special yields:** fibre (flax, sedge, snowbird) to the loom; resin
(gumweed, beetle) to the resin press; hide (scurrier, lizard) to the
tannery; biomass (bulb walker, beetle) to the fuel refiner and the feed
trough; crystal (mote) a build material; bloompods to hearty meals. No
medicine: a crop may name any item, so the wounds plan's stage 3 can add a
medicinal one as data.

**The director farms.** A crops rung in the colony's ladder, after the lab
and the kitchen (moved up to just after the lab) and before the research
walk. Where a food crop grows at the centre and is found wild within 80
tiles (or its seed is held): Agronomy (its 4 biomass made from algae at a
digester the rung builds; the biomass, and from when the digester stands or
is ordered Agronomy's metal too, held back from the other rungs), seed
foraged (2 orders at a time), plots built where a held crop grows, one per
colonist (at least 2). Then, where a kept species is wild within reach:
Husbandry, a 4 x 3 pen (trough, fence, gate) on open ground near the camp,
one animal caught at a time while the stores hold 3 feed for each penned and
one more; a full pen's surplus slaughtered one grown animal at a time, of
the kind most kept, never below a pair (the owner). A catch waits a day for
a Farmer's shift before it is called off. A crew with no lives (a rival
colony's, the observer run's expedition) now counts as people: it builds the
vat and stove and takes farm work as any work; robots never.

**The owner's answers (2026-12-20).** 1. The hive, the autonz and the greys
forage the new wild plants (they convert the new seeds and crops to
biomass). 2. A directed colony may slaughter its surplus. Also: a rival's
kit carries 48 algae, as the expedition's, eaten raw until its vat's first
harvest.

**Choices on open points.**

- **New wild animals are grazers**: no AI, not solid, no kill drop, Inanimate
  (no system steps them), ambling by a hash of the clock. As live entities
  they moved the hive soak though no system read them (traced to the tick,
  not to the reader); as Inanimate they do not. A caught one joins the live
  list.
- **A non-food crop is `per_meal` 0**, off the food line; a crop may have
  its own name (flax: its harvest is fibre) and a tint (its row borrowed).
- **Every pick is deterministic**: nearest first, ties by place and
  blueprint; the director's own seeded source only where the build rung
  already used it.

**Differs from the plan.** Nothing in the Decisions. "More species per biome"
is two crops and two or three animals a biome.

**Not built.** Farming for the hive, the autonz and the greys (out of scope);
trays aboard for a director (directors run sites); a medicinal crop; a
rival's farming off screen (the daily step is untouched: a rival farms only
while its planet is loaded).

**Known problems.**

- **A site with no food crop wild within 80 tiles builds no plot** (observer
  seeds 1, 5, 6, 10 in six days). Wild crops are few per biome (5 to 8) on
  large maps; a far plant's forage often goes untaken.
- **Metal decides when Agronomy comes**: a colony short of metal makes its
  biomass and waits (seeds 3 and 8).
- **Grain takes 5 days**: plots sown on day 1 ripen just past the full
  soak's six days; only seed 4 harvested (twice) within it.
- **Agronomy's biomass** makes a new colony build a digester and make
  biomass of algae first (the owner's question 3).
- Everything stages 1 to 3 listed still holds.

**Soaks** (quick against dev 7eb7bf6; full against dev 3ae0bfc, the same
code; logs in `.claude/checks/<commit>/`).

- *Commit 1* (4df9efd): every row as dev but hive seed 1 (biomass 58 to 57:
  a new wild plant on a tile the hive builds on). History dump identical.
- *Now* (20e43d3): the grey run unchanged; the expedition quick soak and the
  history dump identical.
  - **Hive** seeds 1, 2, 5, 6, 7, 8, 9, **hive run** 2, 5, 6, 7, 9, **autonz
    run** 2, 5, 7, **greyish** 7 rows, **autonz** 7 rows moved: they forage
    the new wild plants (the owner's answer 1; with the conversions out,
    7d7dae7, they were as at commit 1). Timings, biomass, hauls; no hive
    starved, no grey crew lost. **Autonz node 10 lost 7 units** (crew end 8
    to 3), as stage 2's node 10 lost 5 by the same change.
  - **Observer** (quick): research later in seeds 2, 4, 5, 6, 7, 9, 10 (the
    farm tech first), digesters in 8 seeds, plots in seeds 2 (3, 1 sown), 4
    (2, 2 sown), 7 (4, 2 sown); all four alive in every seed.
  - **Observer** (full, six days): all four alive in every seed (dev: all);
    plots in 2, 4, 7, 9; crop harvests 2 in seed 4 (38 crops in store);
    eaten 1910 to 2080 (dev 1900 to 2090). An earlier build lost three of
    seed 3 to a worm the game master put in its camp at tick 78,300 (dev met
    none); that run is gone with the later changes.
  - **Expedition** (full): every landing and survivor as dev (six of six in
    eight seeds); its colony (a crew with no lives) builds 34 to 40 things
    (dev 12): vat, stove, digester, plots, pen.

**Art.** The animals use the owner's wildlife sheet and its young (no art
needed). The six new crops' art is drawn (the art session, on dev ea87552)
and wired: crops.png rows 3 to 8 (`row` in `farm.crops`; the tints are gone),
flora.png (i x 32, 160) and their picked looks (i x 32, 192), items.png row
y = 144 (vmtest `farming_species`, `new_crop_art`). What was asked for:

| Piece | Sheet | Cells | Stand-in now | Match |
|---|---|---|---|---|
| Wild plant and its picked look, per crop (flax, gumweed, beans, bloompod, lichen, sedge) | `assets/structures/flora.png` (256x160 on dev) | 12 cells, 32x32: the plants at y = 160, their picked looks at y = 192 (the sheet grows to 256x224; y = 128 holds the stumps and cut looks) | wild grain/tuber/gourd (0 to 160, 96), tinted | the wild grain, tuber and gourd row |
| Plot and tray looks, per crop: tilled, sprouting, growing, ripe; plot then tray | `assets/structures/crops.png` (256x96) | 6 new rows at y = 96 to 256 (grows to 256x288); `row` 3 to 8 in `farm.crops`, tint removed | the grain, tuber or gourd row, tinted | the existing three rows |
| Items: beans, bloompod, lichen | `assets/items/items.png` | 3 cells, 16x16 | gourd and tuber, tinted | grain (144,96), tuber, gourd |
| Seed packets: flax, gumweed, beans, bloompod, lichen spores, sedge | `assets/items/items.png` | 6 cells, 16x16 | the grain, tuber, gourd packets, tinted | the packets at (208 to 240, 128) |

**Saves.** CampaignVersion stays **8**: new blueprints, items and data only;
no saved field changes (a crop's `name` and `tint` are data).

**Checks** (on 20e43d3; logs in `.claude/checks/20e43d3/`): `make test` 230 s;
`make soak` 509 s, all eight pass; history dump identical to dev; `make
vmtest-all` 97 of 97, 227 s; `make vmtest-check` ok; `soak-full-observer`
215 s, `soak-full-expedition` 76 s, both pass. On 4df9efd (commit 1's
content): all pass, as above. New tests: `farm_species_test.go`,
`director_farm_test.go`; vmtest `farming_species`, `director_farming`.

**Questions for the owner.**

(Answered 2026-12-20, both: "Let's leave both as is for now and see how it
goes during play testing." So Agronomy and Husbandry keep their biomass
cost, and directed colonies get no starting seed and no more wild crops,
until play says otherwise. Also noted for play: grain takes five days.)

1. Agronomy costs 4 biomass (Husbandry 6), and since the materials plan no
   wild plant drops biomass: a colony must build a digester and have a
   Refiner make it from algae. Keep, or cost them in something a new colony
   has (wood)? Not changed.
2. Wild crops are few per biome on big maps, so some sites never farm.
   More wild crops (a draft number), or a seed stock in directed colonies'
   kits (the player's ship carries 8 grain seed)? Not changed.
