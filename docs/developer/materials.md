# Materials

Stages 1 and 2 of [materials_plan.md](../brainstorm/materials_plan.md).
Stage 1: wood and fruit, the forage order, furniture of wood, meals from
food, the digester's wood and fruit recipes, and the hive's and the autonz'
direct conversion. Stage 2 (see "Stage 2" below): fibre, resin and hide,
the loom, press and tannery, cloth for sleeping bags and medkits. Metal and
made parts are later stages and are not built. All numbers and text are
DRAFT for the owner. Player guide: `docs/player/materials.md`.

Code: `internal/game/forage.go` (the conversion step, the forage hint),
`orderForage` in `internal/game/settlement_orders.go`, the forage cursor in
`main_state.go`, `components.IsForageable`, the director's `plantAt`,
`dropsAs`, `rawFood` (`internal/director/director.go`),
`DoctrineSettlement.Converts` / `ConvertsTo`
(`internal/campaign/doctrine_settlement.go`).

## Data

- Items (`data/blueprints/items/resources.json`): `wood` (tags wood,
  organic, raw_material; sprite (224,96) on `items`) and `fruit` (tags
  fruit, organic, raw_material; (240,96)). Both are materials, stacking to
  500. The organic tag puts them in a Bio Silo.
- Flora (`data/blueprints/entities/flora.json`): every plant's
  `Choppable` has `"Forage": true`. Drops: the four plain trees 1 `wood`,
  `fruit_tree` and `orange_tree` 1 `fruit`; `alien_flora` (1) and
  `resin_bloom` (2) dropped biomass until stage 2 gave them fibre and
  resin.
- Builds (`data/build.json`): `bed` 2, `dining_table` 2, `bench` 1,
  `crib` 2, `toy_chest` 2 wood (was the same counts of metal ore).
- Recipes (`data/crafting_recipes.json`): `cook_meal` is 2 fruit (was 2
  biomass); new `digest_wood` and `digest_fruit` (2 to 2 biomass, digester,
  30 work), in the colony doctrine's recipes.
- `data/lives.json`: `farm.raw_food.fruit` 20 (no `eat_moods` entry: no
  mood); `day.meal_recipes` is now `cook_meal` then `cook_algae`.
- Holds: every vessel in `data/expeditions.json` has `wood` and `fruit`
  (colony 80/30, science 30/16, military 24/16, exploration 30/20,
  transport 100/40); `startingResources` (`world_manager.go`, the default
  and the tutorial's hold) has both at 100.
- `data/factions.json`:
  - the hive and the autonz `converts: {wood: biomass, fruit: biomass}`;
    the hive's `biomass_pool` also accepts the wood and fruit tags;
  - the forage task in unit types: the hive's `chop` now maps to the
    forage action (`factory.TaskActions`), the autonz wire placer and
    harvester and the grey worker list `forage`;
  - the `forage` order in the colony's, the autonz' and the greys'
    `interface.orders`; the hive's Mine is relabelled Break, and its own
    Forage order added;
  - the colony's HUD `resources` add `wood` and `fruit` (storage counts);
  - the rival human kit and the observer expedition kit add 12 wood (and 6
    cloth since stage 2);
  - the colony director's `forage` rung, `mine: {wood: 6, fruit: 4}`,
    placed after `dig` so a world with no trees never sends the dig rung
    down for wood (`snap.short`).

## The forage order

`task_requests.ForageAction` ("forage", the Labourer's in
`data/lives.json`, already listed) with a `MineRequest` (Target: the
plant), saved like a mine order (`settlement/persist.go`) and worked by
`handleMineTask`'s entity branch (plain Str work, no `MineMult`). The plant
dies and `CleanUpSystem` drops its items with a Retrieve order, as a chop
did. `isExtractionAction` includes it (momentum).

- `orderForage(st, level, x, y, z)` queues it on a living
  `components.IsForageable` entity, once; `orderMine` now refuses plants.
- The cursor: `gui.CursorModeForage` (`forage` in the Orders registry,
  marquee and reticle in leaf green), the Dig sweep (`mine || forage ||
  dig`), a default click on a plant, and its hint ("Forage: Fruit Tree",
  "Order a Labourer to gather this: Fruit.", `forageHint`).
- `FilterableActions` has Forage (the unit modal's task filters).
- The tutorial bridge counts forage orders with mine orders, and sets
  `ui.forage_queued`.

## Gathered plants and regrowth

Each plant's `Choppable.Gathered` names the blueprint it leaves where it
stood when it dies (`leaveGathered`, from the clean-up's death handler):
`alien_flora_cut`, `frosted_pointed_tree_stump`, `fruit_tree_picked`,
`orange_tree_stump`, `pointed_tree_stump`, `round_tree_stump`,
`spikey_tree_cut`, `resin_bloom_tapped` (flora.png row y = 128, the owner's
drawings; inanimate, not solid, not choppable). They carry
`components.GatheredComponent`. `fruit_tree_picked` has `RegrowInto:
fruit_tree`, `RegrowDays: 4`: `ReadyAt` is set when it is left, by the
campaign clock (`lives.Now`, else the level's tick), and
`MainState.stepRegrowth` (live and background, every 150 ticks) puts a
fruit tree back once the clock passes it. Building a structure over a
gathered plant removes it (`workerai.clearGathered`, where a build is
placed). Saved like any component.

## The resource bar

`gui.groupedResourceBar` wraps minui's bar: where a group starts it draws
the group's icon (raw (0,32), made (16,32), food (32,32) on `icons.png`),
then each slot's own icon (`gui.ResourceIcon`, set by the game: the item's
sprite; the food slot shows a meal's) and its count; `Layout` sizes it to
that. A slot's group is the doctrine's `interface.resources[].group`, else
`gui.DefaultResourceGroup` (food and fruit: food; fuel, plastic, alloy,
ferrite and the like: made; brood, cap, larvae, conversion: none; the
rest: raw). The colony's slots are ordered by group.

## The director

`Orders.Forage(x, y, z)` (the game's `queueForage` and the settlement
orders' `orderForage`). The mine rung asks `plantAt` and gives a forage
order on a plant, a mine order otherwise (`d.note` says which). A source
counts for resource `res` when one of its drops becomes `res` in the
doctrine's stores (`dropsAs`, `ConvertsTo`): the hive's forage rung
(`mine: {biomass: 40}`) finds fruit and plain trees. Stock, carried items,
open orders and loose items for a haul rung are all counted through
`ConvertsTo`, so the hive's wood is its biomass. The `food` haul fetches
raw food (`farm.raw_food`) as well as food items.

## Direct conversion

`MainState.stepConversions` (live and background step, every 10 ticks):
each storage's owner's `converts` (the player's doctrine for the player's
settlement, `settlementBlock` for "<faction>:<loc>") turns its items into
what they become, unit for unit (`convertStored`, via `addToStorage`); what
a full store refuses stays as it was. The colony has no `converts`.

**Why the stores, not the converter node:** the autonz converter node is a
wire pylon with no store, standing only from stage 1 behind research, so
the autonz would gather no biomass at stage 0. Their lockers (and the
hive's pools, its only store) are where what they gather arrives.

## Eating

`eatsRaw` no longer needs a life: anyone with no diet and no food item in
reach eats raw food, so an observer run's or a rival colony's people eat
fruit. `takeRaw` takes raw food with no eat mood (fruit) before raw food
with one (algae).

## Stage 2: fibre, resin and hide

**Raw.** Items in `resources.json`, each a material stacking to 500 with
the `organic` and `raw_material` tags (so a Bio Silo takes them): `fibre`
(tag fibre; sprite (0,112) on `items`), `resin` (tag resin; (32,112)),
`hide` (tag hide; (48,96), the drawing that was already there). Drops:
`alien_flora` 1 fibre (was 1 biomass), `resin_bloom` 2 resin (was 2
biomass; its description no longer says it is water and sugar), `critter`
a hide after its protein bar. No wild plant drops biomass now.

**Made.** `cloth` ((16,112)) and `leather` ((48,112)), tags cloth or
leather and `made_material`; `plastic` (already an item) has a new
description. The resource bar's default groups already had cloth, leather
and plastic as made; fibre, resin and hide fall to raw.

**Machines** (`furniture.json`, `build.json`, the colony's buildables,
`generation.json` `opening.powered_stations`): `loom` (station `loom`,
(160,224) on `colony_structures`, 3 metal ore and 3 wood), `resin_press`
(station `resin_press`, named Press, (192,224), 5 metal ore and 1 crystal),
`tannery` ((224,224), 2 metal ore and 4 wood). The blueprint is
`resin_press`, not `press`, to keep the id apart from the protein press
recipe. The Refiner (`data/lives.json`) lists all four machines as
`stations` and `workplaces`: any one opens the job, and only a Refiner
works them.

**Recipes** (`crafting_recipes.json`, the colony's recipes):
`weave_cloth` (2 fibre: 1 cloth, loom, 30), `press_plastic` (2 resin: 2
plastic, press, 30), `tan_hide` (1 hide: 1 leather, tannery, 40),
`digest_fibre`, `digest_resin`, `digest_hide` (2 to 2 biomass, digester,
30). Re-priced: `sleeping_bag` 2 cloth (was 3 biomass), `medkit` 1 cloth
and 1 biomass (was 2 biomass; the biomass stands for "something
medicinal", of which there is none yet).

**Conversion** (`factions.json` `converts`): the hive and the autonz add
`fibre`, `resin`, `hide` → biomass; the hive's `biomass_pool` accepts the
three tags. The greys get `converts: {fibre: biomass, resin: biomass}`, a
stopgap until their own chains (stage 5): alien flora and lichen blooms
were the only biomass their `materials` rung found for `refine_plastic`,
and this keeps it unit for unit. Their director counts a plant that drops
fibre or resin as a biomass source (`dropsAs` through `ConvertsTo`, as
stage 1 built), so no director code changed. A grey player's settlement
converts the same way. Since stage 2 the step also converts the material
stacks in the bags of a converting settlement's own workers
(`convertCarried`, in place, a drop-off following its stack): a hive body
eats biomass from its bag, and viners carry what they forage a long time,
so carried fibre starved hive bodies in the soaks.

**Holds and kits.** Every vessel's hold has `cloth` (colony 10, science 6,
military 6, exploration 6, transport 16); `startingResources` adds cloth
(100 in the default and the tutorial's hold). The rival human kit and the
observer expedition kit add 6 cloth (the soak's `soakKit` mirrors it).
Nothing a new run builds before a loom needs a stage-2 material: the
machines cost metal ore, crystal and wood, which every hold has.

**The tutorial.** `beam_metal` beams 2 cloth in place of 3 biomass
(`tutorialSupplyCloth`; `ui.supplies_landed` and the status line count
cloth); the `beam_metal` and `craft` texts say cloth, the jobs topic names
the Refiner. Step ids are unchanged.

**The HUD.** The colony's bar (`interface.resources`, and the fallback
lists in `gui.defaultResources` and `resourceValues`) is metal ore,
crystal, wood, fibre, biomass (raw), cloth (made), fruit, food (food).
Resin, hide, plastic and leather are left off the bar to keep it short;
the storage inspector lists them.

**The Star Map hint.** `worldYield.Fibre` replaces `Biomass`: the middle
bar counts the fibre a map type's scattered plants drop. Biomass has no
bar (nothing wild drops it), and resin none (lichen blooms are spawned by
the hive's `bloom`, never scattered by a map type, so every world would
read none).

**The settlement director** crafts no sleeping bags or medkits (its only
craft rung is `stun_baton`), so rival colonies and observer runs make
what they made; its forage rung still asks for wood and fruit only.

## Farming stage 2

The wild crop plants (`wild_grain`, `wild_tuber`, `wild_gourd`) are
foraged like any plant and drop their seed and crop; the hive, the autonz
and the greys convert all six items to biomass (`converts`), and the hive's
pool accepts the `crop` and `seed` tags, so a wild crop is a biomass source
for their gathering rungs as any plant is. See `farming.md`.

## Saves

Campaign version 15 (stage 2: a saved plant or animal carries its old
drops). Older saves are refused.

## vmtest

Script `materials`. State `materials`: `ship` and `site` each with, for
each of wood, fruit, biomass, fibre, resin, hide, cloth, plastic,
leather, sleeping_bag and medkit, `<id>` (stores) and `<id>_held` (stores
and workers' bags); `forage_tasks`, `plants` (forageable, alive),
`gathered` (stumps and picked trees standing), `beds`, `tables`,
`machines` (digester, loom, resin_press, tannery standing), `jobs` (people
per job), `raw_algae` (people with that mood). Debug `hungry` (every food
item on the level gone and every person nearly starving), `strip
<blueprint>` (that item gone from the level's stores), `stock <blueprint>
<n>` (n of it into the settlement's stores).

## Tests

`internal/game/forage_test.go` (a tree foraged for wood and its stump,
the picked fruit tree's regrowth, the cursor and the Dig sweep, the stores' conversion, the Labourer's order, fruit before
algae), `internal/director/forage_test.go` (the hive forages fruit as
biomass, the colony forages wood), `internal/workerai/gathered_test.go`
(building over a stump clears it), `internal/game/materials2_test.go`
(stage 2: alien flora gives fibre and a bloom resin, the three machines
open the Refiner's job and are the Refiner's alone, the re-priced and digester
recipes, the hive's, autonz' and greys' conversion of fibre, resin and
hide).
