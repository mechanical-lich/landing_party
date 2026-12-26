# Farming

Stages 1 and 2 of [farming_plan.md](../brainstorm/farming_plan.md). Stage 1:
the algae vat, the Farmer, algae as its own item, the digester and the
Refiner, the ship's starting vat and the food line. Stage 2 (see "Stage 2"
below): native crops, seed from wild plants, farm plots on a site and grow
trays aboard, the Agronomy research. Stage 3 (see "Stage 3" below):
animals caught alive, pens, feed, breeding, produce and slaughter, the
Husbandry research. Stage 4 (see "Stage 4" below): more crops and animals
per biome, yields that are not plain food, the settlement director
farming. All numbers and text are DRAFT for the owner.

Code: `internal/lives/farm.go` (the rules and the vat's growth),
`internal/workerai/farm.go` (the Farmer's work, raw food, the meal hook),
`internal/game/farm.go` (the per-level step, the starting vat, the food
line), `internal/game/farm_plots.go` (stage 2: climates, the crop pick,
the sow order, the plot's inspector, the Star Map line),
`internal/world/food_ledger.go`, `components.VatComponent`.

## Data

- `data/lives.json` `farm`: `vat` (`algae_vat`), `crop` (`algae`),
  `grow_days` (4), `yield` (45: about five people on algae mash, halved in farming stage 3; 90 (about ten, the owner's choice) after the day length plan; 12 before the day length plan, 288 for a while after it), `tend_ticks` (18,000: a tend keeps a vat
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

**Who farms (farmers by choice, 2026-12-13).** Farmer is the only job whose
stat is Con. The colonist blueprint had no Con until then (0), so
`aptitude` gave every colonist -5 for Farmer, which cancelled the +5
`ChooseJob` gives a job with work waiting and nobody in it: nobody chose
Farmer, and `farmStep` (`workRate` on Con) ran at its floor for anyone set
to it. The colonist now has Con 10 like its other stats (aptitude 0, farm
work at the normal rate), and someone takes Farmer once a vat needs tending:
at the next dawn, or sooner once someone stands idle (`lifeIdleReconsider`).
The observer soak's second table (`soakFoodTable`)
shows the colony's food: the first tick someone held Farmer, the share of
samples the vat was growing, ticks a ripe vat stood unharvested, harvests
and the first one's tick and day, algae mash cooked, food eaten, algae and
mash left.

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

Saved: the vat's component, the farm orders in the queue, the worker's
`FarmMult`, the starting vat, each level's food ledger.

## vmtest

Script `farming`. State `farm`: `line` (the dashboard's), and `ship` and
`site` each with `vats` (`grown` percent, `look`, `tended`, `ripe`),
`farmers`, `farm_tasks`, `algae` (in the stores), `line`. Debug `vat
ripe|empty|tend|untend` (every vat on the level on screen), `setjob <name|@job>
<job|auto>`.

## Tests

`internal/game/farm_vat_test.go`: the starting vat, growth by the clock, the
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

Saved: the grower's crop and sowing, the sow order in the queue (its seed
cost and delivery), the wild plants.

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

`internal/game/farm_crops_test.go`: each crop's needs against trays and biomes
(and the Star Map's lists), the wild plants' drops and the hive's,
autonz' and greys' conversion of them, Agronomy and the site-only and
ship-only builds, a tray aboard picked, sown from the hold, harvested
with seed back and a tuber refused, a plot's climate and its "waits for
seed", the food line counting a tray, the Cook's meal from crops before
algae, a tray and a queued sowing across a save and a load.

## Stage 3: animals and pens

Code: `internal/lives/pens.go` (the rules, the kept species, the pen's
account by the clock), `internal/workerai/pens.go` (the Farmer's catch,
fill, collecting and slaughter; `KeepAnimal`), `internal/game/pens.go`
(recognising a pen, the per-level pen step, the orders, the inspector,
hover and food line lines), `internal/game/cursor_tool_catch.go` (the
Catch cursor), `components.KeptComponent` and `components.TroughComponent`
(`PenComponents.go`).

### Data

- `data/lives.json` `farm.animals`: the kept species. `id`, `blueprint`
  (the wild creature caught and born), `aboard` (small: a pen aboard or on
  a site; large: only a pen on a site's open ground), `room` (pen tiles one
  needs), `feed_per_day`, `starve_days`, `breed_days`, `grow_days`,
  `produce` and `produce_per_day`, `slaughter` (items by count; a young one
  half, rounded up), `young_sheet` (the young's texture: the adult cell on
  it). Drafted: `critter` (small; 4 tiles, 1 feed, starves in 2 days,
  breeds in 3, grows in 3, 2 eggs a day, 3 meat and 1 hide) and `yeti`
  (large; 12 tiles, 3 feed, 3, 8, 8, 4 milk a day, 10 meat and 3 hide).
  `lives.validate` checks each.
- `data/lives.json` `farm.pens`: `trough`, `gate`, `fence` (the
  blueprints and the fence tile), `max_tiles` (150), `open_ground` (50
  percent: a large animal's pen), `feed` (biomass, grain, tuber, gourd: in
  the order a fill reaches for them), `fill_days` (3), `feed_lead` (6,000
  ticks), `feed_work` (5), `catch_work` (8), `collect_work` (5),
  `slaughter_work` (10), `collect_at` (4 units), `produce_cap_days` (3),
  `looks` (the trough empty (128,256) and full (160,256) on
  `colony_structures`), `meal_units` (meat, egg, milk: 2 to a meal, for the
  food line), `wander` (20 percent a pen step), `kept_mood`, `slaughter_mood`,
  `soft_hearted` (`warm`: no new trait, see the plan's as-built),
  `witness_range` (8).
- The farmer job: actions `catch`, `feed`, `collect_produce`, `slaughter`
  added; workplace `trough` added. Moods `kept_animals` (+3, a day) and
  `saw_slaughter` (-8, two days). `day.meal_recipes` adds `cook_meat`,
  `cook_eggs`, `cook_milk` after the crops' and before algae; `raw_food`
  adds milk (20).
- Items (`resources.json`): `meat` (32,96; tags meat, organic,
  raw_material), `egg` (192,96) and `milk` (208,96) (tags produce, organic,
  raw_material). Hide was already an item.
- Structures: `trough` (`furniture.json`: `Trough`, solid; build 2 wood, 1
  metal, Husbandry, aboard or on a site), `pen_gate` (`doors.json`: a
  `Door` with the closed and open gate (192,256), (224,256); 2 wood,
  Husbandry), the `pen_fence` tile (`tiledefinitions/zzz_farm.json`, solid,
  `autoTile` 2 on `tiles_farm`; 1 wood a tile, Husbandry, `site_only`; the
  file sorts last so every earlier tile keeps its index).
  `data/assets.json` adds `tiles_farm`, `critters_young`, `yetis_young`.
- Research `husbandry` (2 metal, 6 biomass, 120, research lab, Int 8,
  after `agronomy`), last in the colony doctrine's list.
- Recipes `cook_meat`, `cook_eggs`, `cook_milk` (2 of it: a meal, stove,
  20) and `digest_meat`, `digest_egg`, `digest_milk` (2 to 2 biomass,
  digester, 30), in the colony doctrine's recipes. The colony's orders gain
  `catch`; the other doctrines' orders lists are their own and do not.
- `data/task_looks.json`: tasks `catch`, `feed`, `collect_produce`,
  `slaughter` (gathering family) and the `catch` mode.

### What a pen is

`findPen` (from a trough) fills over the four-neighbour ground it can
walk: it stops at a solid or watery tile, a tile with no floor, a solid
structure, or a door (a pen gate is a door; one in the edge is counted).
People and animals standing there do not bound it. A pen is that ground
(the trough's tile left out) when the fill stays inside `max_tiles`, never
reaches the map's edge with open ground, and found at least one pen gate;
otherwise `why` says what is wrong ("it is not closed in", "it has no pen
gate"). Its room is its tiles. `takes(species)`: a large animal needs
`open_ground` percent of the pen to be open ground (`openGround`: a biome's
column whose floor is the biome's own, `naturalGround`), so never aboard or
on a station, nor on a built floor. `levelPens` caches the level's pens for
the tick (`forgetPens` drops them, for a test).

Aboard, the ship's doorways are open gaps, so a pen room is a room with a
pen gate in each open doorway (a rubble-shut doorway is a wall). A gate
somewhere on a ship with every room open would make one pen of all of it,
if it were under `max_tiles` (none of the hulls is).

### The kept animal

`workerai.KeepAnimal` makes a creature kept: its `FactionAI`, `ScriptedAI`,
`HostileAI`, `WanderAI`, `DefensiveAI` and `Solid` go, its faction is
cleared (so it is no attack target, no hostile for the game master and no
wild spawnable: `standingByBiome` skips it), and it gains `Kept{Species,
Owner}`. A young one (`Young`, `GrowsAt`) wears `young_sheet`; grown, it
takes its blueprint's texture back (`growUp`). Penned animals walk a step
now and then within their pen (`wanderPen`: a hash of the tick, no shared
random draw).

### The pen's account

`TroughComponent{Feed, Last, UnfedSince, Breed, Produce, Owner}`.
`lives.PenStep(trough, animals, room, now)` brings it up to the clock, as
`VatGrow` does for a vat: the animals eat `feed_per_day` each from `Feed`;
the fed time grows the adults' produce (capped at `produce_cap_days`, at
least `collect_at`) and each species' breeding (fed ticks times its pairs)
while there is room for another; a young one is born at each `breed_days`
of it; from when the feed ran out (`UnfedSince`), one animal starves at
each starve period of the quickest-starving kind present. It returns what
was born, starved and produced. `FeedLeftTicks` and `FillWanted` serve the
fill.

`MainState.stepPens` (both steps, every 10 ticks; nothing on a level with
no trough and no kept animal, so the soaks' sites never run it): for each
pen, its account (`PenStep`), the starved removed (young first), the young
born on free pen ground (`bornInPen`), the produce counted on the food line,
the trough's look, the Farmer's work queued in the owner's queue
(`queuePenWork`: a fill when the feed lasts under `feed_lead`, of the first
feed the stores hold up to `FillWanted`; a collecting at `collect_at`), the
walk. Then each kept animal: grown up at `GrowsAt`; out of every pen and not
carried, a carry back queued (`queueCarry`) when a pen takes it. Catch and
slaughter squares follow their animal (`followAnimalTasks`). The kept mood
is given to everyone on a level with animals penned, once a clock hour.

### The Farmer's work

Task actions (`task_requests`): `CatchAction` and `SlaughterAction` (Data
`*AnimalRequest{Animal, Progress, Required}`, saved as the animal's stable
id with the work done), `FeedAction` and `CollectProduceAction` (Data
`FarmRequest`; a fill's `Cost` is its feed, fetched from the stores by
`deliverMaterials` as a sowing's seed is). `IsFarmAction` includes them
(`IsPenAction`), so only a Farmer takes them.

- **Catch** (`handleCatchTask`): refused, with the reason, when no pen
  takes it (`PenDest`); walk beside the animal (following it), work
  `catch_work`, `KeepAnimal`, then carry it: the animal is placed on its
  carrier's tile each step (`Led`), and let go on the first tile of a pen
  that takes it and has room (`PenTakes`) or the pen's first tile
  (`PenDest`). A carry with no way there sets it down (`Led` off), and the
  pen step queues the carry again. An animal already kept is picked up with
  no more work.
- **Fill** and **collect** (`handlePenTask`): beside the trough, the work,
  then `Feed` plus what was delivered, or the whole units of produce into
  the bag (to the stores like any harvest).
- **Slaughter** (`handleSlaughterTask`): beside it, the work, the
  slaughter's items into the bag (counted on the food line,
  `OnPenFood`), the animal removed, and `SawSlaughter`: the slaughter mood
  for every person with a `soft_hearted` trait within `witness_range`.

The guard patrol leaves an animal with a queued catch alone, and a catch
order calls off a queued attack on it not yet started.

### The orders, inspector, hover and food line

- **Catch cursor** (`gui.CursorModeCatch`, the colony's orders, `catchTool`):
  the hover says "Catch: Critter" or "Cannot catch: Yeti" with why
  (`catchWhy`); a click is `orderCatch`.
- **Inspector**: a trough's Pen section (`penLines`: the pen or why it is
  none, room used, open ground or not, its animals, its feed and how long
  it lasts, fed or how long until one starves, produce waiting, breeding
  pairs, Farmers); a kept animal's Kept section (`keptLines`) and a
  **Slaughter** button (`slaughterFromInspector` → `orderSlaughter`, refused
  for an animal being carried). A click on a trough or a kept animal opens
  the inspector.
- **Hover**: `gui.EntityHoverLines` (set to `penHover`) adds a trough's pen
  in brief, or a kept animal's state, to the hover panel.
- **Food line**: produce counts as grown as it grows, meat at a slaughter
  (`meal_units`); a level with a trough always shows its line; `penTrouble`
  adds "a pen waits to be fed", "a pen is hungry: no feed in the stores",
  "a pen is hungry with no Farmer".

### Saves

The new components (`Kept`, `Trough`) are saved with their entities like
any other, and the new tasks in the queue (the catch and slaughter by the
animal's stable id).

### vmtest

Script `farming_pens`: three beam down to the start system's world;
Husbandry; `debug pen 6 5 7 -2` lays a fenced pen with a gate and trough; the
Catch cursor over a critter and its marker; two critters caught and
penned; `pen fill`, `pen breed` (a young one born); the hover and the
inspector on the trough; a kept critter's inspector and Slaughter; meat in
the stores; the food line. State `farm.<ship|site>`: `pens` (`why`, `room`,
`used`, `animals`, `young`, `feed`, `unfed`, `look`, `produce`), `kept`,
`catch_tasks`, `feed_tasks`, `slaughter_tasks`, `animal_food` (meat, egg,
milk, hide in stores and bags); `hover_pen`; `entity_inspector.slaughter`;
target `inspect:slaughter`. Debug `pen <w> <h> <dx> <dy>`, `pen
fill|breed|grow`; focus specs `kept` (an adult alone on its tile) and
`young`.

### Tests

`internal/game/farm_pens_test.go`: a pen recognised (room, the gate, a gap in
the fence, open ground for a yeti), the pen's account (feed eaten, produce,
breeding up to the room, starving), a pen aboard end to end (a critter
caught and carried into the engine room, a yeti refused aboard, the kept
mood, the trough filled from the hold, eggs collected, a slaughter on order
with meat and the slaughter mood, meat cooked into a meal), breeding, the
young sheet and growing up, a pen dying off and the food line, the Farmer
opening on a trough, a pen and a catch across a save and a load, the Catch
cursor's label, hover and click, and a carry
called off (the animal set down and a carry queued again).

### After the owner's answers

- **Vat weariness** (`lives.FarmRules.VatWeariness`, data
  `farm.vat_weariness`): `workerai.NoteAte` calls `lives.NoteVatMeal`,
  which counts `LifeComponent.VatMeals` for a vat food (`foods`) and, past
  `grace`, sets the `mood` reason (`vat_weary`) to `per_meal` times the
  meals over, floored at `max`, for the reason's ticks; a `relief` food
  clears the count and the reason; any other leaves both. A person with an
  `unbothered` trait (`plain_eater`, "Not fussy") is skipped, and their vat
  foods' eat moods too. `TestVatFoodWears`.
- **The vat** yields 45 (was 90): about five people.
- **Hearty meal** (`hearty_meal`, `consumables.json`: Food 60, the meal's
  sprite tinted until its own is drawn at (0,144) on a grown `items.png`),
  cooked by `cook_meat` (2 meat); eat mood `ate_hearty_meal` (+4, a day);
  in `day.meal_items`. `pens.meal_units` is a float now (meat 1.33).
- **Traits** `soft_hearted` (the slaughter mood's, in place of `warm`) and
  `plain_eater`, group others, effect none.
- **Rare yetis**: `data/biomes/tundra.json` spawnables add `yeti` (max 1,
  0.1 a day).
- **Art cells wired**: the Catch task and mode icon (160,0) on `icons`
  (`task_looks.json`); the `straw_floor` tile (`zzz_farm.json`, floor
  layer, `colony_structures` (192,320) and (224,320); build Floors, 1
  biomass, Husbandry). Both cells are empty until drawn.
- **The art** (dev 7f272a0): all three pieces drawn; `hearty_meal` uses
  (0,144) untinted. vmtest debug `pen straw` lays the straw floor over every
  pen's ground.
- vmtest: `farm.<level>.kept_alone` (grown kept animals alone on their
  tile); the `day_length` and `gate` scripts pinned against the new rolls.


## Stage 4: more species, special yields, the director farms

Plan: `docs/brainstorm/farming_plan.md`, "Stage 4 (as built)".

### Species (data only)

- `data/lives.json` `farm.crops` adds `flax` (harvest fibre), `gumweed`
  (resin), `bean`, `bloompod`, `lichen`, `sedge` (fibre). A crop may now have
  a `name` (its player name when its harvest's is not: flax, whose harvest
  is fibre; `cropName`), a `tint` (R, G, B; `lives.PlotTint`, drawn by
  `setVatLook`: a crop borrowing another's row on `crops.png`), and
  `per_meal` 0: not food (`lives.IsFood`), which the food line does not
  count (`stepFarms`). `raw_food` adds bean 10, lichen 10, bloompod 20;
  `vat_weariness.relief` adds bean and bloompod; `pens.feed` adds lichen and
  bean; `day.meal_recipes` adds `cook_bean`, `cook_lichen`, `cook_bloompod`
  after the gourd's.
- `farm.animals` adds `fowl`, `scurrier` (`brown_scurrier`), `snowbird`
  (`white_bird`), `beetle` (`black_beetle`), `bulb_walker`, `mote`
  (`grey_mote`), `lizard` (`orange_lizard`, large). `produce` may be any item
  (fibre, resin, biomass, crystal); a produce with no `pens.meal_units` is
  not food (the food line skips it, as before).
- Items (`resources.json`): six seeds (`flax_seed`, `gumweed_seed`,
  `bean_seed`, `bloompod_seed`, `lichen_spores`, `sedge_seed`) and three
  crops (`bean`, `bloompod`, `lichen`), on `items.png` row y = 144 (the art
  session's cells). Recipes `cook_bean` (2: a meal), `cook_lichen` (3: a meal),
  `cook_bloompod` (2: a hearty meal), `digest_bean`, `digest_lichen`,
  `digest_bloompod` (2 to 2 biomass), in the colony doctrine's recipes.
- Wild plants (`flora.json`): `wild_flax`, `wild_gumweed`, `wild_bean`,
  `wild_bloompod`, `wild_lichen`, `wild_sedge` and their `_picked` looks,
  their own cells on `flora.png` (y = 160 and 192). A non-food crop's wild plant drops only its seed:
  fibre and resin convert to biomass for the hive, the autonz and the greys,
  so a plant dropping them would be foraged by them. No faction converts the
  new seeds or crops (`TestFarmWildCropsAndConversion`), so they forage none
  of the new plants (a question for the owner).
- Biomes: each new plant is a feature with a `stream` of its own and a
  spawnable; volcanic island and crystal field gain `features` and
  `spawnables`. Animals: `spawnables` only.
- Creatures: `data/blueprints/entities/wildlife.json`, on the wildlife sheet
  `wildlife` and its young `wildlife_young` (both now in `assets.json`).

### Wild grazers

`game/grazers.go`. A creature of a kept species with no AI of its own
(`isGrazer`: no FactionAI or ScriptedAI, not kept) is a grazer: `Inanimate`
in its blueprint (so it sits in the level's static list and no system steps
it), not solid, no `Drops` (no faction hunts it), `Description.Faction`
wildlife (the game master's `isWildlife`). `stepGrazers` (both steps, every
10 ticks) walks each a step now and then onto free natural ground by a hash
of its kind, tile and the tick. `workerai.KeepAnimal` removes `Inanimate`
too; `keptAnimals` reads both lists. A spawnable does not count a grazer as
crowding its tile (`spawnOne`'s `crowded`). The Catch cursor's
`creatureAt` takes a grazer, or a kept animal with no `Initiative`.

Why Inanimate: with the grazers in the live list the quick hive soak moved
(seeds 4, 5, 6, 10) though no system acted on them; the first difference was
traced to the tick (17,820 on seed 4: a critter's wander draw out of step),
not to its reader. As Inanimate entities every hive and hive run row is as
on dev. The crowding rule moved hive seed 7.

### The director farms

- **The rung** (`director/farm.go`, `campaign.DirectorFarm`; the colony
  ladder's `crops` rung, after `lab` and `kitchen` and before `research`):
  `crop_tech`, `plot`, `plots_per_colonist`, `min_plots`, `forage` (open seed
  forages), `reach`, `animal_tech`, `trough`, `fence`, `gate`, `pen` (w, h of
  ground), `catch` (open catches), `catch_feed` (feed held for each animal
  penned and one more), `make` (an item a tech costs: the recipe that makes
  it).
- **What it asks the game** (`director.FarmSite`, set by
  `game/director_farm.go` on the player colony's site and on every faction
  settlement's): `Grows` (a crop in a plot at a tile: `climateOf`),
  `Ground` (`naturalGround`), `Pen` (room left and why not, `levelPens`),
  `CatchWhy`, `Catch` (`orderCatch`).
- **Order:** the food crops (`per_meal` above 0) that grow at the centre and
  have seed held or a wild plant within `reach` (nearest first); with none,
  the rung goes on to animals. Then the crop tech (`farmResearch`, when no
  research is open; a cost short of something `make` makes is made, and the
  whole cost held back from the other rungs, `Director.hold`, so the food
  rung's protein press does not take the biomass; what nothing here makes,
  metal, comes in by the other rungs meanwhile); seed foraged from the
  nearest wild plants (`forageSeed`); plots built where a held crop grows
  (`plotSite`: the build rung's rings at spacing 2) until
  `plots_per_colonist` stand. Then, when a kept species is wild within
  reach: the animal tech (and its prerequisite); a pen site (`penSite`: the
  nearest w x h natural ground, ring by ring from half the radius, ground and
  ring open, reachable, nothing but grazers on it, its fence cutting nobody
  off), the trough in its middle, the fence round it and a gate in its top
  side, a tile at a time as the stores cover them; once the game says it is
  a pen with room, a catch of the nearest catchable animal while the stores
  hold `catch_feed` feed for each penned and one more. A catch waits for a
  Farmer's shift, so it is not watched as other orders are (`stuck_ticks` is
  shorter than a night): one not done in a day is called off (`catchSince`).
- **People** (`components.IsPerson`): a life, or a human of a crew with none
  (`Description.Species` colonist: a rival colony's, the observer run's
  expedition). `snapshot.people` (the vat and kitchen rungs) and the farm
  work rule (`pickAffordableTask`, `WouldTake`) use it: such a person takes
  farm work as any work. A robot never does.
- **The inspector:** a faction settlement's plot counts its owner's seed and
  says any of its crew farms.

### Soak table

The observer soak's food table adds `Plots / sown` (at the end), `Crop
harvests`, `Crops / seed at end` (food crops and every seed in the stores)
and `Kept` (kept animals at the end); `Harvests` and `First harvest` are now
the vat's alone.

### vmtest

- `farming_species`: the tundra's crops in a plot's inspector, a snowbird
  caught, flax sown, ripened and harvested and its fibre woven at the loom;
  then `debug biome desert 40`, the desert's crops and a gum beetle caught.
- `director_farming`: an observer run's expedition (a crew with no lives)
  knowing Agronomy (`debug tech sys_55 expedition agronomy`, which now finds
  a landed ship's presence) builds and tends a vat, builds plots, sows one.
- Debug `biome <id> <r>`: the columns within r of the settlement's first
  person become biome id (climate and spawns; the ground is not repainted).
  State `rival.farm` (`vats`, `vats_tended`, `plots`, `plots_sown`, `kept`).

### Tests

`internal/game/farm_species_test.go` (the species by biome, each grows and
yields, special yields reach their recipes and a flax harvest is woven, the
Cook's bloompods, the grazers), `internal/game/director_farm_test.go` (the
director farms where crops grow and the same seed farms the same, not where
nothing grows, lays a pen and catches; a person with no life takes farm
work, a robot does not), `internal/director/director_test.go` (a crew with
no lives, and one of robots).

## Feverwort (wounds stage 3, piece 3)

The tenth crop, all data (`wounds_sickness_plan.md`, "As built (stage 3, piece
3: medicine)"): `feverwort` in `farm.crops`, last, so a plot picks any other seed
it holds first; `per_meal` 0, so it is not food, not on the food line, and the
settlement director does not farm it. Items `feverwort` and `feverwort_seed`;
`wild_feverwort` (2 seed, 2 leaves) and `wild_feverwort_picked`; a feature with a
stream of its own and a spawnable in forest and alien forest (4, 0.4 a day). The
hive, the autonz and the greys do not convert it, so they do not forage it (decided, 2026-12-25).
Stand-in art: tinted cells of `flora`, `items` and sedge's row of `crops`. The
Star Map's "Grows:" lines are set closer (14 pixels), so that an earth-like
world's nine crops fit.
