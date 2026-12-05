# Farming

Stage 1 of [farming_plan.md](../brainstorm/farming_plan.md): the algae vat,
the Farmer, algae as its own item, the digester and the Refiner, the ship's
starting vat and the food line. Plots, trays, crops, seed and animals are
later stages and are not built. All numbers and text are DRAFT for the
owner.

Code: `internal/lives/farm.go` (the rules and the vat's growth),
`internal/workerai/farm.go` (the Farmer's work, raw food, the meal hook),
`internal/game/farm.go` (the per-level step, the starting vat, the food
line), `internal/world/food_ledger.go`, `components.VatComponent`.

## Data

- `data/lives.json` `farm`: `vat` (`algae_vat`), `crop` (`algae`),
  `grow_days` (4), `yield` (12), `tend_ticks` (750: a tend keeps a vat
  growing a day), `tend_lead` (250: the next tend is queued 8 hours before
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
  buildables): `algae_vat` (component `Vat`, solid, 6 metal ore and 2
  crystal, allow_multiple, aboard or on a site, no research) and
  `digester` (crafting station `digester`, 5 metal ore and 2 crystal).
- Recipes: `cook_algae` (1 algae: an algae mash, stove, 20) and
  `digest_algae` (2 algae: 2 biomass, digester, 30), in the colony
  doctrine's recipes.

## The vat

`VatComponent{Grown, Last, TendedUntil}`. `lives.VatGrow(v, now)` brings the
account up to the campaign clock: it grows for the part of the time since
`Last` before `TendedUntil`, up to `GrowTicks` (grow_days * 750), and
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
