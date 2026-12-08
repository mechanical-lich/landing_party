# Materials

Stages 1 to 3 of [materials_plan.md](../brainstorm/materials_plan.md).
Stage 1: wood and fruit, the forage order, furniture of wood, meals from
food, the digester's wood and fruit recipes, and the hive's and the autonz'
direct conversion. Stage 2 (see "Stage 2" below): fibre, resin and hide,
the loom, press and tannery, cloth for sleeping bags and medkits. Stage 3
(see "Stage 3"): metal and the smelter, costs in metal, stone in heavy
builds. Made parts are a later stage and are not built. All numbers and text are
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
  marquee and reticle in the gathering colour, `docs/developer/task_looks.md`), the Dig sweep (`mine || forage ||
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

## Stage 3: metal, the smelter, stone

**Items.** `metal` (`resources.json`: tags metal, made_material; sprite
(64,112) on `items`; stack 500); the mineral bin takes it (tag metal).
Metal ore stays the raw item mined from deposits and rubble.

**The smelter** (`furniture.json`, `build.json` order 30, the colony's
buildables, `generation.json` `opening.powered_stations`): station
`smelter`, (128,224) on `colony_structures`, 8 stone, build 20, no metal
(a colony that has run out can build one). The Refiner lists it in
`stations` and `workplaces`. Recipe `smelt_metal`: 2 metal ore into 2 metal,
30 work, in the colony's recipes.

**Costs (decision 7).** Every `metal_ore` in a `build.json`,
`crafting_recipes.json` or `research.json` cost is now `metal`, count for
count (the autonz' and the greys' entries too). Stone: `bunker_wall`,
`bunker_floor` 2 stone (was 2 ore); `advanced_wall`, `advanced_floor` 1
metal, 1 crystal, 2 stone (was 2 ore, 1 crystal); `mineral_bin` 1 metal, 3
stone (was 3 ore); `hazmat_vault` 2 metal, 2 crystal, 4 stone (was 4 ore, 2
crystal). Only `smelt_metal` takes ore in (`TestStage3NoOreInCosts`).

**Ferrite stands in for metal.** The colony's `converts` is `{ferrite:
metal}`: salvaged ferrite reaching its stores (or carried by its workers)
becomes metal at once, with no smelter. The colony converts nothing else,
so its ore waits for the smelter.

**Holds and kits (decision 5).** Each vessel's hold carries `metal` (the
ore it had: colony 100, science 40, military 60, exploration 40, transport
150) and a quarter of that as `metal_ore` (25, 10, 15, 10, 40); the
transport's cargo stack holds 100 metal and 25 ore. `startingResources`
(the default hold) adds `metal` at 100. The tutorial's hold
(`tutorialHoldStock`) is 15 metal plus the patch's 2, and no ore. The rival
human kit and the observer expedition kit are 30 metal (was 30 ore) and add
10 stone (the smelter's 8); the observer soak's `soakKit` mirrors it.

**The settlement director.** After `research`: `{ "id": "smelter",
"build": "smelter", "min": 1, "after": "research_lab" }` and `{ "id":
"smelt", "craft": "smelt_metal", "min": 12 }`. `after` (a new rung field,
`DirectorPriority.After`) holds a rung until a structure of that blueprint
stands: ordered beside the lab, the smelter took the labourers from it.
The materials rung still mines `metal_ore` (12), which the smelt rung turns
into metal. A rival colony's people have no lives, so any of them works the
smelter; a player's colony needs a Refiner. With no metal and no smelter
(no stone, or no ore in reach) the colony builds nothing that costs metal:
decision 7 allows the dead end. The player sees it on the order's hover
(`metalWaiting`, `internal/game/metal.go`: "no metal in store, and no
smelter to make it from ore", or "a Refiner smelts it from metal ore at the
smelter").

**Deposits through `converts`.** `yieldsAs` (`internal/director`) is what a
deposit's ore becomes in the settlement's stores: the mine rung's nearest
source and the dig rung's ore below use it, so a `metal` want finds ore
deposits for the autonz and the greys.

**The autonz** (decisions 4 and 8): `converts` adds `metal_ore: metal`, in
the lockers and in a unit's bag (stage 2's step). Everything they keep is
metal: `race.start` and `start_stock` stockpiles, print costs and the
`print_*` recipes, `materials.body`, `print_materials.reserve`, the
materials rung (`mine: {metal: 40}`), their builds, research and
`refine_ferrite` (4 metal, 1 crystal). Ferrite stays ferrite.

**The greys** (stopgap until stage 5): `converts` adds `metal_ore: metal`.
Their stockpile, kit, print costs, ship tier and mothership costs, yields,
beam stock and floor, materials rung (`mine: {metal: 200, ...}`), builds,
research and `refine_alloy` (3 metal, 2 crystal) are in metal.

**The hive** has no metal anywhere and converts none: unchanged.

**The HUD.** The colony's bar adds `metal` (made) after biomass; the autonz'
bar is crystal, biomass, metal, ferrite, conversion; the greys' crystal,
metal, grey alloy, plastic, specimens (raw before made). The Star Map's
third bar is labelled **Ore** (it counts ore veins, `worldYield.Metal`).

**The tutorial.** See `docs/developer/tutorial.md`, "Materials stage 3": a
`smelt` step after `research` (38 steps); `beam_metal` beams 15 metal, 2
cloth, 4 wood and 8 stone; the Training Ground has 16 rations (four rows,
`tutorial_setup.basic`).

**The reactor** (the owner's option A, 2026-12-05): `reactor` (station
`reactor`, (0,288) idle on `colony_structures`; `build.json` order 31, 6
metal, 2 crystal, 6 stone, build 40, `required_tech`
`radiation_shielding`; the colony's buildables). Recipe `enrich_fuel`: 2
radioactive material and 1 metal into 3 fuel, 40 work, the colony's
recipes. The Refiner lists it in `stations` and `workplaces`.
`MainState.stepReactors` (`internal/game/metal.go`, live and background,
every 10 ticks) sets each reactor's `SpriteX`: 32 (running) while a worker
beside it holds a craft task there with progress, else 0. No power role
(option B, auxiliary power aboard, is for the ship's power work, on the
same building); not a powered station; no director rung.

**Not built.** The reactor's power role; made parts (stage 4, below); the
greys' chains (stage 5).

## Stage 4: made parts

**Items** (`resources.json`, tags `part` and `made_material`, stack 500):
`machine_parts` (moved from `relics.json`: the salvaged relic is the made
item, the owner's choice; sprite (48,64), name "Machine Parts", also tag
`trade_good`), `circuits` (stand-in: `tech_fragment`'s sprite (144,64)
tinted green) and `seals` (stand-in: leather's sprite (48,112) tinted grey).
Loot tables, station lockers and `holds_or("machine_parts")` are unchanged,
so salvage is a shortcut past the Crafter, as ferrite is past the smelter.

**Recipes** (`crafting_recipes.json`, station `basic_workbench`, so the
Crafter's; in the colony's recipes): `make_machine_parts` 2 metal, 1
crystal: 2 (30 work); `etch_circuits` 2 crystal, 1 metal: 2 (30);
`cut_seals` 1 leather: 2 (20); `mould_seals` 1 plastic: 2 (20). A part is
about one unit of its main material and half of the other, so re-pricing
swapped materials for parts at about that rate (cost-neutral, the owner's
choice).

**The rule** (`TestStage4PartsRule`): a cost asks for parts only behind a
research tech (a build's `required_tech`, a recipe's `requires_tech`, or a
robot at the robot workbench), or as a basic bench (`gun_bench`,
`basic_armor_bench`) or the ship's and stations' machinery (`ftl_drive`,
`station_generator`, `stasis_pod`, `transit_shield`, `repair_shield`). No
research asks for parts; nothing of the hive's, the autonz' or the greys'
does; the first builds, the lab, the Refiner's machines and the tutorial's
builds before its drive step stay in plain materials. Re-priced (`build.json`):
`gun_bench` 3 metal, 1 crystal, 2 machine parts; `basic_armor_bench` 3
metal, 2 machine parts; `advanced_armor_bench` 3 metal, 1 crystal, 2
machine parts, 2 circuits; `robot_workbench` 3 metal, 4 machine parts, 2
circuits; `reactor` 3 metal, 6 stone, 2 machine parts, 1 circuit, 1 seal;
`stasis_pod` 6 metal, 2 crystal, 2 machine parts, 2 circuits, 2 seals;
`transit_shield` 12 metal, 4 crystal, 4 machine parts, 4 circuits, 2 seals;
`ftl_drive` 1 drive part, 2 machine parts. (`crafting_recipes.json`):
`hauler_robot` 6 metal, 2 machine parts, 2 circuits, 2 seals;
`excavator_robot`, `construction_robot` 6 metal, 1 crystal, 4 machine
parts, 2 circuits, 2 seals; `security_robot` 6 metal, 4 machine parts, 4
circuits, 2 seals; `super_heavy_head` and `_legs` 5 metal, 2 machine parts,
1 seal, `_torso` 8 metal, 3, 1, `_feet` 4 metal, 2, 1; `repair_shield` 2
metal, 2 machine parts, 1 circuit. `station_generator` keeps 4 machine
parts, 5 fuel.

**Holds and kits.** Each vessel's hold (`expeditions.json`) carries
machine parts, circuits and seals: colony 12, 6, 6; science, military and
exploration 8, 4, 4; transport 16, 8, 8 (`TestStage4HoldsCarryParts`: the
drive and shield repairs and the two basic benches). `startingResources`
adds the three at `startingResourceQtyOf` (8, 4, 4), so the default and
tutorial holds carry them (the tutorial's drive repair takes 2). The rival
and observer kits carry none: the director makes its own.

**The settlement director.** Before `defences`: `{ "id": "parts",
"craft": "make_machine_parts", "min": 2, "until": "gun_bench" }`. `until`
(a new rung field, `DirectorPriority.Until`) ends a rung once a structure
of that blueprint stands or is ordered, so the colony makes the gun bench's
2 parts and then no more (without it the rung would keep 2 in stock for
good). The director orders a build only when it can afford it, so the gun
bench waits for the parts. Rival colonies and observer runs alike.

**Waiting.** An order short of a part with none in store says why on
hover (`partWaiting`, `internal/game/parts.go`, after `metalWaiting`): "no
machine parts in store: a Crafter makes them of metal and crystal at a
workbench", and the like for circuits and seals.

**The other factions** have no intermediate materials and no cost asks for
parts. The autonz' and the greys' `converts` add `machine_parts: metal`, so
salvaged parts they pick up are metal in their lockers and bags. The hive
converts none. Circuits and seals come only from people and convert for
nobody.

**The HUD.** The colony's bar adds `machine_parts` (made) after metal;
circuits and seals are made materials in `DefaultResourceGroup` and listed
by the storage inspector, not on the bar.

**The tutorial.** No new step: the `repair_drive` text says the Labourer
fetches two machine parts with the part; the hold carries 8.

## Saves

Campaign version 15 (stage 2: a saved plant or animal carries its old
drops). Campaign version 18 (stage 3: holds, kits and the autonz' and the
greys' stockpiles in metal). Campaign version 19 (stage 4: made parts, holds
carry them, salvaged machine parts are the made item). Older saves are
refused.

## vmtest

Scripts `materials` and `parts` (stage 4). State `materials`: `ship` and `site` each with, for
each of wood, fruit, biomass, fibre, resin, hide, cloth, plastic,
leather, sleeping_bag, medkit, metal, metal_ore, stone, ferrite, fuel,
radioactive_material, crystal, machine_parts, circuits and seals, `<id>` (stores) and `<id>_held` (stores
and workers' bags); `forage_tasks`, `plants` (forageable, alive),
`gathered` (stumps and picked trees standing), `beds`, `tables`,
`machines` (digester, loom, resin_press, tannery, smelter standing),
`lockers` (storage lockers standing), `reactors_running` (reactors
showing their running look), `benches` (each of the workbench, gun bench,
armour benches and robot workbench, standing; listed at 0), `jobs` (people
per job), `raw_algae` (people with that mood). Debug `hungry` (every food
item on the level gone and every person nearly starving), `strip
<blueprint>` (that item gone from the level's stores), `stock <blueprint>
<n>` (n of it into the settlement's stores; stage 3's script stocks metal
ore for the smelter, stage 4's leather for the seals).

## Tests

`internal/game/forage_test.go` (a tree foraged for wood and its stump,
the picked fruit tree's regrowth, the cursor and the Dig sweep, the stores' conversion, the Labourer's order, fruit before
algae), `internal/director/forage_test.go` (the hive forages fruit as
biomass, the colony forages wood), `internal/workerai/gathered_test.go`
(building over a stump clears it), `internal/game/materials2_test.go`
(stage 2: alien flora gives fibre and a bloom resin, the three machines
open the Refiner's job and are the Refiner's alone, the re-priced and digester
recipes, the hive's, autonz' and greys' conversion of fibre, resin and
hide), `internal/game/materials3_test.go` (stage 3: no ore in any cost, the
smelter's cost and recipe and the Refiner's alone, a smelter opens the job,
a Refiner smelts, the autonz' and greys' ore and the colony's ferrite taken
in as metal, the holds and kits carry metal, the hover warning, the
reactor's recipe and its running look), `internal/game/materials4_test.go`
(stage 4: the re-pricing rule, the part recipes the Crafter's at the
workbench, salvaged parts the made item, the holds carry parts, the
autonz' and greys' parts taken in as metal, the director makes the parts
its builds cost, a Crafter makes parts and a gun bench is built of them,
the hover), `internal/director/smelt_test.go` (the smelter after the lab,
smelting to the want, the autonz mine ore for their metal) and
`internal/director/parts_test.go` (parts made for the gun bench, the bench
ordered of them, none made once it stands or is ordered).
