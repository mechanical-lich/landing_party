# Materials

Stage 1 of [materials_plan.md](../brainstorm/materials_plan.md): wood and
fruit, the forage order, furniture of wood, meals from food, the digester's
wood and fruit recipes, and the hive's and the autonz' direct conversion.
Fibre, resin, hide, metal and made parts are later stages and are not
built. All numbers and text are DRAFT for the owner. Player guide:
`docs/player/materials.md`.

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
  `resin_bloom` (2) still drop biomass until stage 2 gives them fibre and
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
  - the rival human kit and the observer expedition kit add 12 wood;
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

## Saves

Campaign version 14. Older saves are refused.

## vmtest

Script `materials`. State `materials`: `ship` and `site` each with `wood`,
`fruit`, `biomass` (stores), `wood_held`, `fruit_held` (stores and bags),
`forage_tasks`, `plants` (forageable, alive), `gathered` (stumps and
picked trees standing), `beds`, `tables`, `raw_algae` (people with that
mood). Debug `hungry` (every food item on
the level gone and every person nearly starving), `strip <blueprint>`
(that item gone from the level's stores).

## Tests

`internal/game/forage_test.go` (a tree foraged for wood and its stump,
the picked fruit tree's regrowth, the cursor and the Dig sweep, the stores' conversion, the Labourer's order, fruit before
algae), `internal/director/forage_test.go` (the hive forages fruit as
biomass, the colony forages wood), `internal/workerai/gathered_test.go`
(building over a stump clears it).
