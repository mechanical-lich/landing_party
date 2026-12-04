# Materials plan

Status: plan, first decisions settled (see Decisions); stage 1 built (see
"Stage 1 (as built)" at the end). Written
2026-11-29 against dev at 1df61ca. Follows `farming_plan.md`, which made
algae its own item and added the digester.

## Goal

**Not everything is biomass.** Different things become different items,
and machinery converts one into another. The aim is more reason for the
different jobs, more depth and more realism (owner, 2026-11-29).

## What exists today

- **Ten raw materials:** biomass, crystal, metal ore, stone, radioactive
  material, ferrite, grey alloy, specimen, plastic, and fuel.
- **Almost everything costs metal ore and crystal.** Of 50 build costs, 42
  ask for metal ore and 22 for crystal. Of 91 recipes, 70 ask for metal
  ore and 54 for crystal. Research is the same.
- **Every plant is biomass.** All seven trees, alien flora and the resin
  bloom drop biomass and nothing else.
- **What people do with biomass:** meals (stove), protein bars, medkits
  and sleeping bags (workbench), and fuel cells with metal ore (fuel
  refiner). A bed made of the same stuff as a medkit and a fuel cell.
- **Two materials are mined and used for nothing:** stone and radioactive
  material appear in no build, recipe or research cost.
- **One conversion exists for people:** `refine_fuel`. The greys have a
  second, `refine_plastic` (2 biomass: plastic), and people cannot make
  plastic at all.
- **Other factions live on biomass:** every hive body and structure costs
  it, the hive eats it, and the autonz print flesh bodies from it. Their
  directors gather it with a mine order on anything choppable.
- **Chopping is a mine order,** done by the Miner. A `forage` action is in
  the Labourer's list but nothing queues it.
- **`machine_parts`** is asked for by one repair (the main generator) and
  is not a material anyone can make.
- **Carrying is physical:** inputs are hauled to the bench or build site
  one material a trip (`physical_storage_plan.md`), so more kinds of
  material mean more hauling.

## Design

### 1. The rule

- **A thing drops what it is.** A tree gives wood, a fruit tree gives
  fruit, a rock gives stone.
- **A raw item has its own uses,** and some are useful as they are (fruit
  is eaten, wood is built with).
- **A machine turns one thing into another.** Each machine is a workplace
  with recipes, like the benches today, and someone's job works it.
- **Biomass stays, as the common organic.** Anything organic can be
  reduced to biomass in the digester (`farming_plan.md`, decision 5),
  never the other way. Recipes that mean "organic matter" keep asking for
  biomass. Recipes that mean something particular ask for that thing.

### 2. Organics

Draft table, every name and number for the owner:

| Source | Drops | Used as it is | Converted |
|---|---|---|---|
| Trees | wood | furniture, beds, fences, early building | digester: biomass |
| Fruit trees and edible plants | fruit | eaten, no mood cost; seed for farming | stove: meals; digester: biomass |
| Fibrous plants (alien flora) | fibre | | loom: cloth, for sleeping bags, bandages, clothes |
| Resin bloom | resin | | press: plastic |
| Animals | meat, hide | | stove: meals; hide to leather |
| Algae vat | algae | eaten, mood cost | stove: food; digester: biomass |

What that changes for people:

- A bed and a table cost wood. A sleeping bag costs cloth. A medkit costs
  cloth and something medicinal. A meal costs food, not biomass.
- Fuel still costs biomass and metal ore, so fuel now needs a digester
  and something to put in it.
- People can make plastic, from resin.
- What a world grows matters: a world with no trees has no wood.

### 3. Minerals

- **Metal ore is smelted into metal** at a smelter, and metal is what
  structures, weapons and armour cost. Ore is no longer a finished
  material.
- **Stone is used:** walls, floors and heavy structures. It is cheap,
  plentiful and heavy to haul.
- **Crystal** stays as it is at first: the electronics material.
- **Radioactive material is used:** a power source and a late fuel
  ingredient. This ties to the drive and auxiliary power in
  `expedition_setup_plan.md`.
- **Ferrite** stays what it is: salvaged metal, usable in place of smelted
  metal without the smelter.

### 4. Made parts

A second layer, in this plan (decision 1): things made from materials and used in other
things. `machine_parts` already has a name. Metal and crystal make parts;
advanced benches, the drive repair and robots cost parts. This is where a
Crafter's work chains: ore, metal, parts, machine.

### 5. Jobs

- **Chopping and picking stop being mining.** Wild plants are gathered by
  an order of their own (the unused `forage` action), by the Labourer
  (decision 2).
- **A new job, the Refiner,** works every machine that turns a raw thing
  into a material: digester, smelter, loom, press (decision 3). It opens
  once one of those machines stands.
- **The Crafter** keeps the benches: finished goods and made parts.
- So a made thing passes through hands: a Miner digs ore, a Labourer
  hauls it, a Refiner smelts it, a Crafter makes the part.
- More kinds of material mean more hauling, which is the Labourer's work
  and already the busiest job.

### 6. Other factions

Everyone gets chains (decision 4), in two kinds:

- **The hive and the autonz convert directly.** Each has a structure that
  turns most things into what it needs, as needed: biomass for the hive,
  biomass and metal for the autonz. They gather the same wood, fruit, ore
  and stone as anyone, and the structure takes it. No intermediate
  materials and nobody to staff a machine. This is their character: the
  hive digests, the autonz reprocess.
  - The hive's biomass pool and the autonz converter node already exist
    and are the likely homes for this.
- **The greys get real chains,** as people do, with their own machines
  (they already have `refine_plastic`).
- **Rival human colonies** follow the people's chains, so the settlement
  director must learn them.
- **Every faction's soaks are at risk** from this, and the plan stages it
  so each faction changes in its own stage with its own soaks.

### 7. What else changes

- **Costs are re-priced** for people: builds, recipes and research that
  ask for biomass or metal ore are each looked at once. Draft numbers for
  the owner.
- **The tutorial** builds a bed, a table, a workbench and a lab, and
  mines. Its costs and its Training Ground must still work: wood has to be
  there, and whatever the smelter changes must not add steps before the
  first build.
- **The hold and start kits** carry made materials (metal, cloth), so a
  new run does not start by building a smelter.
- **The HUD's material slots** and the storage screens grow. Some
  grouping is needed (raw, made, food).
- **Farming** (`farming_plan.md`) is the first user of this: algae,
  crops, meat and the digester. Whichever is built first brings the
  digester.
- **Saves** break.

## Stages

1. **Wood and fruit, and the Refiner:** trees drop wood, fruit trees drop
   fruit, the forage order for the Labourer, the digester (if farming has
   not brought it) and the Refiner job, furniture re-priced in wood, meals
   from food. The hive's and the autonz's direct conversion, since they
   gather the same plants. The tutorial kept working.
2. **Fibre, resin, hide:** cloth, plastic and leather, their machines, the
   recipes that use them.
3. **Minerals:** the smelter and metal, stone in building, radioactive
   material as power. The widest re-pricing; the settlement director; the
   autonz's direct conversion of ore.
4. **Made parts:** `machine_parts` and the like, and the recipes that
   take them.
5. **The greys' chains.**

## Decisions (owner, 2026-11-29)

1. **All of it, with made parts:** organics, minerals, and a second layer
   of made parts.
2. **The Labourer gathers wild plants,** by the forage order. Chopping is
   no longer a Miner's work.
3. **A new Refiner job works the machines** that turn raw things into
   materials. The Crafter keeps finished goods. This moves the digester
   from the Crafter to the Refiner (`farming_plan.md`, decision 5,
   amended).
4. **Every faction gets chains.** The hive and the autonz have structures
   that convert most things into biomass and metals directly, as needed.
   The greys get chains like people's.
5. **The hold starts with made materials** (metal, cloth and the like),
   so the first landing builds straight away.
6. **One machine per conversion:** digester, smelter, loom, press,
   tannery and so on, each its own building.
7. **No raw ore in costs.** Costs ask for metal. Ferrite from salvage
   stands in for metal, and the hold's stock covers the first builds.
8. **The hive's and the autonz's direct conversion loses nothing:** what
   they bring in counts at full worth.

## Art

Drawn 2026-11-29. **Art only: none of it is in `data/assets.json` or any
blueprint.** Positions are (SpriteX, SpriteY). See `farming_plan.md`,
"Art", for the generator and for the digester's neighbours.

**Machines,** 32x32 on `assets/structures/colony_structures.png` (texture
`colony_structures`):

| Machine | Position | Turns |
|---|---|---|
| digester | (96, 224) | organics into biomass |
| smelter | (128, 224) | metal ore into metal |
| loom | (160, 224) | fibre into cloth |
| press | (192, 224) | resin into plastic |
| tannery | (224, 224) | hide into leather |

**Items,** 16x16 on `assets/items/items.png` (`SpriteSize` 16, white
tint):

| Item | Position | | Item | Position |
|---|---|---|---|---|
| wood | (224, 96) | | resin | (32, 112) |
| fruit | (240, 96) | | leather | (48, 112) |
| fibre | (0, 112) | | metal | (64, 112) |
| cloth | (16, 112) | | | |

Already in the game: `machine_parts` (48, 64), `plastic` (192, 64),
`stone` (240, 48), `metal_ore` (16, 64). Already drawn, not wired: hide
(48, 96) and meat (32, 96).

**Icon:** Refiner (144, 0) on `assets/interface/icons.png`, a funnel over
molten metal.

**Gathered plants,** 32x32 on `assets/structures/flora.png` (texture
`flora`, now 256x160), row y = 128. Each is the look of the plant in the
same column of row y = 0 after it is gathered, so a gathered plant keeps
its SpriteX and takes SpriteY 128:

| Plant | Gathered look | Position |
|---|---|---|
| `alien_flora` | cut to stubs | (0, 128) |
| `frosted_pointed_tree` | tall snapped stump in a snow drift, one frosted twig | (32, 128) |
| `fruit_tree` | the tree standing, no fruit | (64, 128) |
| `orange_tree` | slant-cut stump, orange leaves heaped beside it | (96, 128) |
| `pointed_tree` | low stump with a live branch, resin and a cone | (128, 128) |
| `round_tree` | wide old stump: roots, rings, moss, shoots | (160, 128) |
| `spikey_tree` | cut cactus | (192, 128) |
| `resin_bloom` | tapped stalks, a fallen cap | (224, 128) |

This assumes a gathered plant stays where it is, which the plan does not
say. If plants vanish as they do today, only the fruit tree's look is
needed, and only if fruit regrows.

**Forage order marker:** no art. Orders draw `task_reticle` with a tint
per action (`drawTasks`, `main_state.go`), so forage needs a colour.

**Reactor** (radioactive material as power), 32x32 on
`colony_structures`: idle (0, 288), running (32, 288). The sheet is now
256x320. What it is and does belongs to `expedition_setup_plan.md`.

**The greys' machines** (stage 5), 32x32 on
`assets/structures/grey_structures.png` (texture `grey_structures`, now
256x64), row y = 32, drawn in neutral grey with white lights so the
blueprint's tint colours them, like the rest of that sheet:

| Machine | Position |
|---|---|
| grey digester | (0, 32) |
| grey smelter | (32, 32) |
| grey loom | (64, 32) |
| grey press | (96, 32) |
| grey tannery | (128, 32) |

The plan does not yet say which machines the greys have; these mirror
people's five.

**Material group icons** for the HUD's slots, 16x16 on
`assets/interface/icons.png`, row y = 32: raw (0, 32), made (16, 32),
food (32, 32).

**Not drawn:** new structures for the hive's and the autonz's direct
conversion, which use the biomass pool and converter node they have.

## Open questions

- The full list of machines and what each costs, given that a smelter
  cannot cost metal a colony has no way to make (the hold's stock, or
  stone and wood).
- What a colony does when the hold's metal runs out before a smelter
  stands (decision 7 allows a dead end; a warning may be enough).
- The re-priced numbers for every build, recipe and research cost.

## Out of scope

- Item quality, wear and decay.
- Trade prices for the new items.
- Power as a system (`expedition_setup_plan.md` owns auxiliary power).

## Stage 1 (as built)

**Built.** (Developer detail: `docs/developer/materials.md`; player guide:
`docs/player/materials.md`.)

- **Wood and fruit** are their own materials (the owner's sprites on
  `items.png`). Trees drop wood, fruit and orange trees drop fruit.
- **The forage order** (decision 2): a Forage order in Build > Orders
  (drag a box, or click a plant), done by the Labourer, using the `forage`
  action the Labourer already listed. Mine no longer takes plants; Dig
  forages any plant in its box. The order shows as a leaf-green marker,
  and hovering over a plant says who gathers it and what it gives. Mine's
  label lost "/Chop", and its description says plants are foraged.
- **Furniture is built of wood:** bed, dining table, bench, crib and toy
  chest. Nothing else is re-priced.
- **Meals from food:** `cook_meal` is 2 fruit. The Cook makes meals from
  fruit first, then algae mash (`cook_algae`, unchanged) from algae.
- **Fruit is eaten as it is,** with no mood, by anyone with nothing cooked
  in reach, before raw algae.
- **The digester** takes wood and fruit too (`digest_wood`,
  `digest_fruit`). The fuel refiner still takes biomass.
- **The hive and the autonz convert directly** (decisions 4 and 8): their
  stores turn wood and fruit into biomass, unit for unit, every 10 ticks,
  with nobody to staff it. Their directors count a plant that drops wood
  or fruit as a biomass source, and carried or stored wood and fruit as
  biomass. The hive's units' `chop` is now the forage action; the autonz
  wire placer and harvester forage.
- **Other humans:** the settlement director forages wood (and fruit) with
  a forage rung, and its people eat fruit. The rival human kit and the
  observer expedition kit carry 12 wood.
- **Holds** (decision 5): every vessel's hold and the default (tutorial)
  hold carry wood and fruit.
- **The tutorial:** `beam_metal` also beams down 4 wood for the bed and
  the table (`ui.supplies_landed` waits for it). Step ids are unchanged.
  The texts that named Mine/Chop say Mine, and the orders topic names
  Forage.
- **The HUD:** two slots, wood and fruit, between crystal and food.
- **Saves:** campaign version 14; older saves are refused.

**The numbers** (all draft, all in data):

| What | Draft | Where |
|---|---|---|
| A plain tree drops | 1 wood | `flora.json` |
| A fruit or orange tree drops | 1 fruit | `flora.json` |
| Alien flora, resin bloom | 1, 2 biomass (unchanged) | `flora.json` |
| Bed, dining table, bench, crib, toy chest | 2, 2, 1, 2, 2 wood | `build.json` |
| A meal | 2 fruit (Food 40) | `crafting_recipes.json` |
| Fruit eaten raw | 20 food, no mood | `lives.json` `farm.raw_food` |
| Digester | 2 wood to 2 biomass; 2 fruit to 2 biomass; 30 work | `crafting_recipes.json` |
| Hive and autonz conversion | 1 wood or fruit to 1 biomass | `factions.json` `converts` |
| Holds: wood / fruit | colony 80/30, science 30/16, military 24/16, exploration 30/20, transport 100/40; default and tutorial 100/100 | `expeditions.json`, `startingResources` |
| Tutorial beam | 4 wood (with 10 metal, 3 biomass) | `tutorial_bridge.go` |
| Rival and observer kit | + 12 wood | `factions.json` |
| Colony director forage rung | wood 6, fruit 4 | `factions.json` |

**Choices on open points.**

- **Gathered plants stay, in their gathered look** (the owner, 2026-12-03:
  use the drawn sprites, with regrowth). A foraged plant leaves its
  gathered blueprint where it stood (the Choppable's `Gathered`: a stump,
  a cut cactus, a picked fruit tree, a tapped bloom), not solid, never
  foraged again, and cleared when a structure is built over it. Only the
  picked fruit tree regrows (its drawing is the tree with no fruit, the
  others are stumps): a fruit tree again 4 days after it was picked
  (draft, `RegrowDays` on `fruit_tree_picked`), by the campaign clock, so
  a frozen or background level catches up when it steps.
- **One unit a plant.** Keeping one unit keeps the hive's and the autonz'
  foraging worth what it was (one plant, one biomass), as decision 8 and
  "economies close to today's" need. Furniture keeps the counts it had in
  metal ore.
- **Alien flora and the resin bloom still drop biomass** until stage 2
  gives them fibre and resin. They are foraged like every plant.
- **Where the conversion happens:** in the hive's and the autonz' stores.
  The hive's stores are its biomass pools (they now accept wood and fruit
  as they arrive). The autonz converter node is a wire pylon with no store,
  standing only from stage 1 behind research, so the autonz would have
  gathered nothing at stage 0; their lockers convert. A doctrine field,
  `converts`, says what becomes what.
- **The Cook makes meals from fruit before algae mash,** since a meal has
  no mood cost and mash does (farming's order was algae first, before fruit
  existed). The protein press (biomass to a protein bar, the workbench) is
  unchanged; it turns biomass into food, an exception to the plan's rule
  the owner accepts ("a valid break of the rule", 2026-12-03).
- **Raw food for everyone:** an observer run's and a rival colony's people
  have no lives, so `eatsRaw` no longer asks for one; the hive, with a
  diet, never asks.
- **The colony director's forage rung sits after `dig`,** so a world with
  no trees never sends the dig rung down a shaft for wood.
- **HUD grouping** (the owner, 2026-12-03: yes): the resource bar draws
  each group's icon (raw, made, food: icons.png row y = 32) where the group
  starts, then each slot's item sprite and its count (it drew bare numbers
  before). A slot's group is its doctrine's `group` or the HUD's default
  for the id; the hive's brood and cap counts have none. The colony's bar
  is raw (metal ore, crystal, wood, biomass), then food (fruit, food). The
  storage inspector lists wood and fruit like any material.
- **The protein press** turns biomass into food: an exception the owner
  accepts (2026-12-03).
- **The greys** get the forage task (so their biomass rung still finds
  flora and blooms) but no conversion: their chains are stage 5.

**Differs from the plan.** The Refiner and the digester came with farming
stage 1. The settlement director learns foraging here, not in stage 3 (the
brief asked for it now).

**Not built.** Fibre, resin, hide, cloth, plastic, leather and their
machines; the smelter, metal, stone, radioactive uses; made parts; the
greys' chains; regrowth of anything but the fruit tree; farm plots.

**Known problems.**

- Foraging is slower than chopping was where the Labourer is also the
  builder: a forage order can wait while the only Labourer builds. The
  observer soak's kit had to carry wood (it now mirrors the doctrine's
  kit) for its beds to come on time.
- A world with no trees has no wood: beds there wait for wood beamed down
  from the hold. That is the plan's design ("a world with no trees has no
  wood") and may want a warning. Answered (2026-12-03): the Star Map's
  resource hint (Wood, Biomass, Metal bars for an identified world, from
  its map type; `docs/developer/campaign.md`).

**Soaks** (`make soak`, all eight pass; compared with the same run on the
base commit 45ea2d4):

- **Observer:** failed at first (6 of 10 seeds missed "bed by 5000": beds
  now need wood, foraged one unit a tree by a Labourer who also builds).
  The soak's kit (`soakKit`) mirrors the doctrine's expedition kit, which
  now has 12 wood; with it, beds and lockers come at the base's ticks on
  every seed. Labs come up to ~750 ticks later on 3 seeds (2, 3, 7) and a
  little earlier on 3; more mine-rung orders (the forage rung's), more
  techs on most seeds, and every seed builds the gun bench (base: 7 of 10).
- **Expedition:** the same landings, builds, fuel and days; a few fewer
  orders on 3 seeds.
- **Autonz** (node and hub): identical to the base.
- **Hive:** nearly identical; small shifts on 5 of 10 seeds (seed 5: one
  hive guard, not four, and its first graft at 24780, not 16800; seed 10's
  graft earlier, 7260 against 16680; end biomass up or down a few).
- **Greyish:** passes. Fewer mine orders on most seeds (plain trees no
  longer drop biomass, so the biomass rung's tree chops are gone), and
  `hull_plating` later or not reached on several scouts (seeds 1, 4, 5,
  7): their plastic comes from biomass, now only from flora and blooms.
  Expected until the greys' chains (stage 5).
- **Hive run:** passes, but three seeds (2, 7, 10) that launched late in
  the base (23250, 23250, 25500) do not launch before the end; seed 7 has
  3 starved. **Cause: an older defect, which this stage's timing shifts
  expose, not a loss in the conversion.** In a hive run the director's hunt
  rung and guard rung take the player's own Seed Spire for prey: the prey
  rule (`internal/director/raid.go`, `hunt`) counts any creature with a
  ScriptedAI whose faction is not the settlement's, and for the player's
  settlement (no "faction:" prefix) "own" is empty, while the spire's
  faction is `hive` (the player's bodies are `player`). The hunt runs
  whenever biomass stored and carried is under the rung's want, and the
  spire stands by the centre, so it is the nearest prey. Traced (a debug
  run per seed on the base and the branch, logging the director, the
  spire's health and what stood beside it):
  - On the base too: seed 10's first spire is killed by its own guards at
    21271, 120 ticks after it stands; seed 2's spire is attacked from
    23191 and fires at 23250 just before it falls; seed 7's spire stood
    while biomass was high, fired at 23250, then was hunted from 24437.
    A launch is a race between the shot reaching the spire and the hive's
    own bodies killing it.
  - On the branch: seed 7's spire stands earlier (21276, base 22627) while
    biomass is low, is hunted at 21301 and dies at 21437; seed 10's dies at
    21205 and its rebuild at 25080; seed 2 reaches its spawn cap sooner (22
    bodies by 21750, base 17), so the Hive Node rung ("a Hive Node at the
    cap") and a pool take the biomass first and the spire is ordered at
    24661 (base 19501), too late to be supplied.
  - Not the conversion: stored plus carried biomass is close to the base's
    at each sample (the director counts carried wood and fruit as biomass,
    which holds). The wood and fruit seen riding in viners' bags for
    thousands of ticks are an older drop-off stall: the base's same viners
    hold one biomass each over the same ticks, with pools that accept the
    item and have room.
  **Fixed** (the owner: "Fix it first"): the hunt rung's prey and the
  guard rung's hostile skip anything the site owns (`Site.Owns`: a worker
  of its settlement, a Kin body or structure naming its settlement or its
  presence, one of its stores). By settlement, not faction name: two hives
  share the blueprint faction `hive`, and a player of any race runs a
  `player:<loc>` settlement, so a faction rule could not tell its own from
  a rival's. The only other scripted structure, the greys' emitter, is
  placed only by a boarding onto another ship and belongs to nobody.
  Tests: `internal/director/own_test.go`. After the fix (`make soak`, all
  eight pass), the hive run's spire and first launch ticks, base /
  branch before the fix / fixed:

  | Seed | Base | Before the fix | Fixed |
  |---|---|---|---|
  | 1 | 18000 / - | 18000 / - | 18000 / 18750 |
  | 2 | 23190 / 23250 | - / - | - / - |
  | 3 | 18390 / 18750 | same | same |
  | 4 | 17970 / 18000 | same | same |
  | 5 | 17880 / 18000 | same | same |
  | 6 | 18780 / - | 18780 / - | 18780 / 19500 |
  | 7 | 22650 / 23250 | 21300 / - | 21300 / 21750 |
  | 8 | 20070 / 20250 | same | same |
  | 9 | 7170 / 7500 | same | same |
  | 10 | 21150 / 25500 | 21090 / - | 21090 / 21750 |

  Nine of ten launch (the base: eight; seeds 1 and 6 never fired on the
  base either, their spires hunted). No body starves or dies now (the base
  had 5 on seed 6 and 3 on seed 10), and the second world comes earlier on
  seeds 1, 6, 7 and 10. Seed 2 still builds no spire: it reaches its spawn
  cap sooner, the Hive Node rung and a pool spend the biomass first, and
  the spire ordered at 24661 is not supplied before the end (order of
  work, no rule). Every other soak is identical to the branch before the
  fix (the rival hive, the greys, the autonz, the colony). The hive run's
  only threshold (no run lost in the live forty days) passes and was never
  near failing, so it means what it meant. The drop-off stall is
  unchanged by the fix: the same viners hold one item beside pools with
  room through the same ticks (a follow-up for the owner).
- **Autonz run, grey run:** identical to the base.
- **Gathered plants** (stumps left where plants were foraged, after the
  owner's go-ahead): all eight soaks pass. Stumps first held tiles that
  had come free when a tree vanished: the director's build, deploy, pod,
  stair and dig site checks and the drop placer refused any tile with
  anything on it. They now ignore a gathered plant, and a build, deploy
  (a pod) or tile build clears the stump it covers. What stays moved is
  order of work in the hive run: the runs drift apart by a few ticks from
  tick ~1600, the hive reaches its spawn cap sooner on some seeds, and the
  "Hive Node at the cap" rung then takes the biomass before the spire
  (seed 9's first launch 7500 -> 18750, seed 3's 18750 -> 24000; others a
  little earlier). No rule refuses the spire. The hive night fix (hive
  bodies never sleep, merged next) reshapes the hive run in any case.

**Sprites.** Used: wood (224,96) and fruit (240,96) on `items.png`.
Used since the owner's go-ahead: the eight gathered plant looks
(flora.png, y = 128) and the raw, made and food group icons (icons.png,
y = 32). Still needed: nothing for
stage 1. The forage marker is a tint of `task_reticle` (leaf green), as
the plan's art section expected.
