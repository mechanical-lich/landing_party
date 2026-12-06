# Farming

Stages 1 and 2 of [farming_plan.md](../brainstorm/farming_plan.md). Stage 1:
the algae vat, the Farmer, algae as its own item, the digester and the
Refiner, the ship's starting vat and the food line. Stage 2 (see "Stage 2"
below): native crops, seed from wild plants, farm plots on a site and grow
trays aboard, the Agronomy research. Animals and pens (stage 3) and rivals
farming (stage 4) are not built. All numbers and text are DRAFT for the
owner.

Code: `internal/lives/farm.go` (the rules and the vat's growth),
`internal/workerai/farm.go` (the Farmer's work, raw food, the meal hook),
`internal/game/farm.go` (the per-level step, the starting vat, the food
line), `internal/game/farm_plots.go` (stage 2: climates, the crop pick,
the sow order, the plot's inspector, the Star Map line),
`internal/world/food_ledger.go`, `components.VatComponent`.

## Data

- `data/lives.json` `farm`: `vat` (`algae_vat`), `crop` (`algae`),
  `grow_days` (4), `yield` (90: about ten people on algae mash, the owner's choice; 12 before the day length plan, 288 for a while after it), `tend_ticks` (18,000: a tend keeps a vat
  growing a day), `tend_lead` (6,000: the next tend is queued 8 hours before
  that runs out), `tend_work` (5) and `harvest_work` (10) work steps,
  `looks` (the vat's sprites: empty (0,224), growing (32,224), ripe
  (64,224) on `colony_structures`), `growing_at` (25 percent),
  `raw_food` (`algae`: 30 food a unit), `eat_moods` (`algae`:
  `ate_raw_algae`, `algae_mash`: `ate_algae_mash`), `meal_worth` (40: the
  food line's unit).
- `data/lives.json` jobs: `farmer` (actions `tend`, `harvest`; workplace
  `algae_vat`; stat Con; traits `green_thumb`, `diligent`; shift 6 to 16;
  `keep`) and `refiner` (action `craft`, `stations: ["digester"]`, and since
  materials stage 2 the loom, the press and the tannery too;
  workplace `digester`; stat Int; traits `sharp`, `diligent`; shift 8 to
  18). Trait `green_thumb` (work target `farm`, x1.25: `WorkerComponent.FarmMult`).
  Mood reasons `ate_raw_algae` (-6, a day) and `ate_algae_mash` (-2, a day).
- `data/lives.json` `day`: `meal_recipes` (`cook_algae`, `cook_meal`) and
  `meal_items` (`meal`, `algae_mash`) replace `meal_recipe` and `meal_item`.
- Items: `algae` (a material, tags algae, organic, raw_material; sprite
  (112,96) on `items`), `algae_mash` (Food 40; the meal's sprite tinted
  green, a placeholder).
- Structures (`furniture.json`, `build.json`, the colony doctrine's
  buildables): `algae_vat` (component `Vat`, solid, 6 metal and 2
  crystal, allow_multiple, aboard or on a site, no research) and
  `digester` (crafting station `digester`, 5 metal and 2 crystal).
- Recipes: `cook_algae` (1 algae: an algae mash, stove, 20) and
  `digest_algae` (2 algae: 2 biomass, digester, 30), in the colony
  doctrine's recipes.

## The vat

`VatComponent{Grown, Last, TendedUntil}`. `lives.VatGrow(v, now)` brings the
account up to the campaign clock: it grows for the part of the time since
`Last` before `TendedUntil`, up to `GrowTicks` (grow_days * `lives.TicksPerDay`, 18,000), and
returns the ticks grown. Growth is by the clock, not by ticks run, so a vat
grows the same live, in the background (throttled), in transit and frozen
(counted once on the next step); `TestFarmVatGrowsByTheClock`. A ripe vat
holds; an untended vat holds what it has.

`MainState.stepFarms` (from `stepWorld` and `stepBackground`, every 10
ticks) brings each vat up to date, adds its growth to the level's food
ledger, sets its look (`setVatLook`), and queues its work in the level's
`MainSettlement` (`workerai.QueueVatWork`): a harvest when ripe, a tend when
`TendedUntil - now <= tend_lead`, never twice for one vat (a tend not yet
started gives way to a harvest).

## The Farmer

Task actions `tend` and `harvest` (`task_requests.TendAction`,
`HarvestAction`, data `FarmRequest{Progress, Required}`, saved with the
queue). `handleFarmTask` walks beside the vat, works `farmStep` (Con, mood,
`WorkMult`, `FarmMult`), then `lives.TendVat` (grows until now + tend_ticks)
or `lives.HarvestVat` (the crop, `yield` of it, into the Farmer's bag, the
vat empty and tended). The harvest goes to storage by the usual return of
carried materials.

Only a person whose job takes the action does the work: `pickAffordableTask`
lets no worker without a life (a robot) take a farm action, so the work
waits for a Farmer. The job opens with a vat on the level (`workplaces`).
`keep` spares it the "nothing queued" penalty in `ChooseJob` (the guard and
the cook now say so in data too, in place of the ids in code), so a Farmer
between tends stays a Farmer.

## Craft stations and jobs

`Job.Stations`: of craft, a job with stations takes only recipes at them,
and a station a job names is worked by that job alone
(`Data.StationClaimed`; `Job.Takes(action, food, station)`;
`workerai.taskStation`). So the Refiner works the digester and the Crafter
does not; the Crafter keeps the fuel refiner and every other bench. Two
jobs naming one station is a data error.

## Eating algae

A person with no food item in their bag or the stores eats raw food (since
materials stage 1 anyone without a diet, not only a life, and fruit before
algae: docs/developer/materials.md) (`farm.raw_food`): `eatsRaw`, `rawAvailable` (in `FoodAvailable`),
`closestStorageWithRaw`, `takeRaw` in `HandleFindFood`. One unit of the
stack is eaten at a time, like the hive's diet. Every meal ends in
`workerai.NoteAte`: the item's eat mood (`farm.eat_moods`) and the food
ledger (`workerai.OnAte`, also from a binge and a young one fed from the
store). The young are fed food items only.

**The cook** (`stockMeals`) counts every meal item together against the
people and queues the first meal recipe the stores can pay for (since
materials stage 1: meals from fruit, then algae mash), else the first; a queued meal recipe the stores can
no longer pay for, not yet started, gives way to one they can.

## The starting vat

`seedVat` in `seedShipLives` (a human run's ship) at `ship.VatSpot()`: the
start room's bottom right corner (interior 5,5), clear of the bunks, the
hold and the doorways. The room above was tried first, but the one doorway
to it runs through the start room, where the newly woken crew stand, and
the pathfinder's search gives up around them.

## The food line

`world.Level.Food` (a `FoodLedger`) counts crop units grown and food points
eaten today and on the last whole day, with the day they belong to. It is
saved with its level (`SaveData.Food`, absent when nothing was counted), for
the ship and for every site, so the line reads the same after a load, and a
load mid-day carries on counting the same day rather than rolling it
(`TestFarmFoodLineSurvivesSaveAndLoad`). `foodLine` writes it in
meals (a unit of algae cooks into one meal; eaten points over
`meal_worth`): "Ship food yesterday: 3.0 meals grown, 2.4 eaten", with
`vatTrouble`'s reason in brackets when a vat is ripe or untended ("a vat has
no Farmer", "a vat waits to be tended", "2 vats wait to be harvested").
`WorldManager.dashFoodLine` is the ship's line and the current site's; the
dashboard draws it at its foot, amber with a reason.

## The tutorial and the inspector

A click on a vat opens the entity inspector with a Vat section (`vatLines`:
grown, tended or untended or ripe, Farmers on the level). The tutorial's
`vat` step, after `wake_crew`, frames the ship's vat (`ship:vat`) and is
done once its inspector opens (`ui.vat_inspected`); see tutorial.md.

## Saves

Campaign version 10: the vat's component, the farm orders in the queue, the
worker's `FarmMult`, the starting vat, each level's food ledger. Older saves are refused.

## vmtest

Script `farming`. State `farm`: `line` (the dashboard's), and `ship` and
`site` each with `vats` (`grown` percent, `look`, `tended`, `ripe`),
`farmers`, `farm_tasks`, `algae` (in the stores), `line`. Debug `vat
ripe|empty|tend|untend` (every vat on the level on screen), `setjob <name|@job>
<job|auto>`.

## Tests

`internal/game/farm_test.go`: the starting vat, growth by the clock, the
Farmer tends and harvests, no robot takes the work, eating raw algae, the
cook's choice, the jobs that open, the food line across a save and load.

## Stage 2: plots, trays and crops

### Data

- `data/lives.json` `farm` (stage 2 keys): `crops` (the species, in order:
  the order a plot picks one and the inspector lists them), `tray_climate`,
  `sow_work` (8), `plot_sheet` (`crops`, texture of
  `assets/structures/crops.png`), `tray_column` (128), `plot_growing_at`
  (50 percent). A crop: `id`, `item` (its harvest), `seed` (the seed item),
  `wild` (the wild plant), `grow_days`, `yield`, `seed_back` (seed a harvest
  gives back), `per_meal` (units in a meal, for the food line), `row` (its
  row on the plot sheet), `needs` (by axis, `light`, `temp`, `ground`,
  `air`, a list of the values it grows in; an axis left out is any).
  `lives.validate` checks each crop. `raw_food` adds grain 15, tuber 20,
  gourd 20 (no eat mood). `day.meal_recipes` is `cook_meal`, `cook_grain`,
  `cook_tuber`, `cook_gourd`, `cook_algae`.
- The farmer job: actions `tend`, `harvest`, `sow`; workplaces
  `algae_vat`, `farm_plot`, `grow_tray`.
- Biomes (`data/biomes/*.json`): `climate` (`generation.Biome.Climate`), the
  four axes. Forest, plains, alien forest, tutorial plain: light,
  temperate, soil, breathable. Tundra: cold. Desert: hot, sand. Volcanic
  island: hot, soil. Shallow sea: water. Crystal field: cold, rock. Crater
  and regolith: cold, rock, no air. Asteroid rock: dark, cold, rock, no
  air. The wild crops are scattered by biome (`features`, appended last):
  `wild_grain` in forest (6) and plains (8), `wild_tuber` in tundra (8),
  `wild_gourd` in desert (6). Each has a `stream` of its own (e.g.
  `wild_grain:forest`): placed after every other feature, from its own
  random source, so every other placement of a seed is as it was before
  farming stage 2.
- Items (`resources.json`): `grain_seed`, `tuber_seed`, `gourd_seed` (tags
  seed, organic, raw_material; a packet each, (208,128), (224,128),
  (240,128)), `grain` (144,96),
  `tuber` (160,96), `gourd` (176,96) (tags crop, organic, raw_material).
- Flora (`flora.json`): `wild_grain`, `wild_tuber`, `wild_gourd` (flora.png
  row y = 96), forageable, each dropping 2 of its seed and 1 of its crop.
  Foraged, each leaves its gathered look (`wild_grain_picked`,
  `wild_tuber_picked`, `wild_gourd_picked`: flora.png (96,96), (128,96),
  (160,96)), which grows back into the plant in 4 days (`Gathered.RegrowDays`,
  materials stage 1's regrowth, as the picked fruit tree).
- Structures: `farm_plot` (`Vat: {plot}`, Inanimate, not solid, sprite
  (0,0) on `crops`; build 2 wood, `required_tech` agronomy, `site_only`)
  and `grow_tray` (`Vat: {plot, tray}`, solid, (128,0); 4 metal, 1
  crystal, 1 wood, agronomy, `ship_only`). `construction.Buildable.SiteOnly`
  is new: `MainState.queueBuild` refuses it aboard.
- Research: `agronomy` (2 metal, 4 biomass, 100, research lab, Int 8),
  last in the colony doctrine's `research` list so a director researching
  in order reaches it after everything it researched before.
- Recipes: `cook_grain`, `cook_tuber`, `cook_gourd` (2 of the crop: a
  meal, stove, 20) and `digest_grain`, `digest_tuber`, `digest_gourd` (2 to
  2 biomass, digester, 30), in the colony doctrine's recipes.
- `data/factions.json`: the hive, the autonz and the greys convert the
  three crops and three seeds to biomass (`converts`); the hive's biomass
  pool accepts the `crop` and `seed` tags.
- `data/expeditions.json`: the colony vessel's hold has 8 `grain_seed`.

### The grower

A plot or tray is a `VatComponent` with `Plot` (and `Tray`) set from the
blueprint, plus `Crop` (the species chosen) and `Sown`. Everything in
`lives/farm.go` takes it: `GrowTicksOf`, `YieldOf`, `MealUnits`, `CropOf`
read the crop; a plot not sown grows nothing (`growing`), is never ripe or
in need of a tend; `VatNeedsSowing` is a plot with a crop and not sown;
`SowVat` puts it in the ground tended; `HarvestVat` leaves a plot unsown
(`TendedUntil` now); `VatLook` is tilled, sprouting, growing (from
`plot_growing_at`) or ripe; `PlotSprite` is that look's column (plus the
tray column) on the crop's row. A vat behaves as in stage 1.

**Climate.** `climateOf`: a tray's is `tray_climate`; a plot's is the
biome's under its column (`Level.GetBiome`, saved with the level); off
any biome (the ship, a station) none, so nothing grows. `CropSpecies.Unmet`
lists the axes a climate fails; `whyNot` says them ("needs a cold climate
(here: temperate)").

**The step.** `stepFarms` (both steps, every 10 ticks) picks a crop for a
plot with none (`pickCrop`: the first crop held as seed in the level's
settlement's stores that grows there), grows it, counts the food line
(growth times yield over grow ticks over `per_meal`, in meals), sets the
look, and `workerai.QueueVatWork(level, ...)` queues a harvest, a tend, or
a sowing. A sowing is queued only when the seed is in the stores (else the
plot waits and the line says "waits for seed").

**Sowing.** `task_requests.SowAction` ("sow", a farm action: people only),
data `FarmRequest` with `Cost` (one of the crop's seed) and `Delivered`,
saved with the queue. `taskCost` gives it a cost, so `canAffordTask`, the
gather trip and `deliverMaterials` fetch the seed from the stores as for a
build; then the Farmer works `sow_work` beside the plot and `SowVat`. A
sowing that no longer fits the plot (crop changed, already sown) drops
what was delivered and completes (`sowMatches`). A harvest puts the crop
and `seed_back` seed in the Farmer's bag (`giveFarmItem`).

**The sow order.** The plot's inspector (`entityInspector`: `cropBtn`
cycles every crop, starting on the plot's own; `sowBtn`) calls
`MainState.sowFromInspector` → `sowPlot`: refused, with the reason, for a
crop that will not grow there, or for a plot already sown (its crop grows
until the harvest); otherwise the crop is chosen, and a queued sowing for
another crop not yet started is dropped (`workerai.CancelSowing`). The
refusal shows in the inspector ("Cannot sow: ...") and as a message.
`plotLines` is the inspector's Crop section: the crop and its state, what
the ground or tray gives, each crop's verdict there with the seed held,
the Farmers.

**The food line.** `vatTrouble` counts vats, plots and trays by kind
(`growerPhrase`: "a vat and 2 plots"): no Farmer, waiting to be harvested,
sown or tended, waiting for seed, nothing it can grow.

**The Star Map.** `cropsHint(mapID)` under the resource bars: the crops
any biome of the map type grows (`mapCrops`); no line for a map with no
biomes. `trayCrops` is the tray's list.

**Power.** A tray is not a powered station (not in `generation.json`
`opening.powered_stations`): the vat needs none (decision 2), and a tray
behind the drive repair would put farming aboard out of reach on a
damaged opening.

### Saves

Campaign version 16: the grower's crop and sowing, the sow order in the
queue (its seed cost and delivery), the wild plants. Older saves are
refused.

### vmtest

The `farming` script continues: Agronomy unlocked, a tray placed aboard,
it picks grain and is sown from the hold's seed, its inspector refuses a
tuber with the reason, it ripens (`debug vat ripe`) and is harvested; then
on the start system's world (its tundra) three beam down, a wild grain
and a wild tuber are placed (`debug placeby`) and foraged, a plot picks
tuber, refuses gourd, is sown, ripened and harvested; the dashboard shows
both food lines. State `farm.<ship|site>`: `plots` (`kind`, `crop`,
`sown`, `look`, `grown`, `tended`, `ripe`, `grows`, `climate`), `seed`,
`crops` (stores), `seed_held`, `crops_held` (stores and bags), `meals`,
`sow_tasks`; `selected_location.crops` (the Star Map line);
`entity_inspector.crop`; targets `inspect:crop`, `inspect:sow`.

### Tests

`internal/game/farm2_test.go`: each crop's needs against trays and biomes
(and the Star Map's lists), the wild plants' drops and the hive's,
autonz' and greys' conversion of them, Agronomy and the site-only and
ship-only builds, a tray aboard picked, sown from the hold, harvested
with seed back and a tuber refused, a plot's climate and its "waits for
seed", the food line counting a tray, the Cook's meal from crops before
algae, a tray and a queued sowing across a save and a load.
