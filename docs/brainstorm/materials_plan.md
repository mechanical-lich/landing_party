# Materials plan

Status (corrected 2026-12-23): first decisions settled (see Decisions);
stages 1 to 4 built (see "Stage 1 (as built)" to "Stage 4 (as built)" at the
end). Not built: stage 5 (the greys' chains) and the reactor's power role.
Written 2026-11-29 against dev at 1df61ca. Follows `farming_plan.md`, which made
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

> **Note, 2026-12-23:** wired by stages 1 to 4: the five machines, the items
> (hide and meat with them), the gathered plants, the reactor and the
> material group icons. The greys' machines (stage 5) are not.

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

> **Note, 2026-12-23:** as of stage 1. Built since: fibre, resin, hide,
> cloth, plastic, leather and their machines (stage 2), the smelter and
> metal (stage 3), made parts (stage 4), and farm plots (`farming_plan.md`,
> stage 2). Save version numbers up to 21 in this plan are from before the
> numbering was restarted at 1 (04eaf21, 2026-12-13). The code's
> `CampaignVersion` is 16 today.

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

## Stage 2 (as built)

**Built.** (Developer detail: `docs/developer/materials.md`, "Stage 2";
player guide: `docs/player/materials.md`.)

- **Fibre, resin and hide** are their own raw materials (the owner's
  sprites on `items.png`; hide uses the drawing that was already there).
  Alien flora drops fibre, the lichen bloom (`resin_bloom`) resin, the
  critter a hide as well as its protein bar. No wild plant drops biomass
  now. Foraging, the gathered looks and regrowth are stage 1's, unchanged
  (alien flora is cut to stubs, the bloom left tapped; neither regrows).
- **The Refiner's machines** (decision 6, one per conversion; decision 3,
  the Refiner works them): a **loom** (fibre to cloth), a **press** (resin
  to plastic) and a **tannery** (hide to leather), on the owner's sprites
  (`colony_structures`, row y = 224). Each opens the Refiner's job, and
  only a Refiner works it. They are powered stations aboard a damaged
  ship, like the digester.
- **Cloth and leather** are made materials; **people can make plastic**
  from resin.
- **Re-priced:** a sleeping bag is 2 cloth; a medkit is 1 cloth and 1
  biomass. Nothing else.
- **The digester** takes fibre, resin and hide too.
- **The hive and the autonz** convert fibre, resin and hide into biomass in
  their stores, unit for unit (decisions 4 and 8); the hive's pools accept
  them. Their gathering rungs count these plants and animals as biomass
  sources with no code change (stage 1's `dropsAs` through `converts`).
- **What a converting settlement carries converts too.** The hive's, the
  autonz' and (for now) the greys' workers' bags turn fibre, resin and
  hide (and stage 1's wood and fruit) into biomass on the same 10-tick step
  as their stores (`convertCarried`, `internal/game/forage.go`).
- **The greys** convert fibre and resin into biomass in their stores (see
  choices).
- **Holds and kits** (decision 5) carry cloth.
- **The tutorial** beams 2 cloth for its sleeping bag in place of 3 biomass;
  step ids unchanged.
- **The HUD:** fibre (raw) and cloth (made) on the colony's bar.
- **The Star Map hint:** the Biomass bar is now a Fibre bar.
- **Saves:** campaign version 15; older saves are refused.

**The numbers** (all draft, all in data):

| What | Draft | Where |
|---|---|---|
| Alien flora drops | 1 fibre (was 1 biomass) | `flora.json` |
| Lichen bloom drops | 2 resin (was 2 biomass) | `flora.json` |
| Critter drops | 1 hide, with its protein bar | `critters.json` |
| Loom | 3 metal ore, 3 wood; build 20 | `build.json` |
| Press | 5 metal ore, 1 crystal; build 20 | `build.json` |
| Tannery | 2 metal ore, 4 wood; build 20 | `build.json` |
| Weave Cloth | 2 fibre: 1 cloth; 30 work | `crafting_recipes.json` |
| Press Plastic | 2 resin: 2 plastic; 30 work | `crafting_recipes.json` |
| Tan Hide | 1 hide: 1 leather; 40 work | `crafting_recipes.json` |
| Digester | 2 fibre, 2 resin or 2 hide: 2 biomass; 30 work | `crafting_recipes.json` |
| Sleeping bag | 2 cloth (was 3 biomass) | `crafting_recipes.json` |
| Medkit | 1 cloth, 1 biomass (was 2 biomass) | `crafting_recipes.json` |
| Hive, autonz conversion | 1 fibre, resin or hide: 1 biomass | `factions.json` `converts` |
| Greys' conversion | 1 fibre or resin: 1 biomass | `factions.json` `converts` |
| Holds: cloth | colony 10, science 6, military 6, exploration 6, transport 16; default and tutorial 100 | `expeditions.json`, `startingResources` |
| Tutorial beam | 2 cloth (with 10 metal, 4 wood) | `tutorial_bridge.go` |
| Rival and observer kit | + 6 cloth | `factions.json` |
| Stack size | 500 each (fibre, resin, hide, cloth, leather) | `resources.json` |

**Choices on open points.**

- **Meat is not built.** The plan's table lists meat and hide for animals,
  but stage 2's line names only fibre, resin and hide, and meat belongs to
  the farming plan (a Farmer slaughters, meat is cooked). The critter keeps
  its protein bar (the colony's hunt rung hunts it for food) and adds a
  hide. Only the critter drops anything among animals; worms, yetis and
  the rest drop nothing, as before.
- **A medkit's "something medicinal" is biomass.** No medicinal item
  exists. Resin was the other candidate, but lichen blooms grow only where
  the hive spreads its lichen, so a medkit of resin would be out of reach
  on most worlds. Biomass is in every hold and comes from any organic in a
  digester. A medicinal ingredient (a crop, an herb) is for the owner.
- **The press's blueprint is `resin_press`** (named Press), to keep the id
  apart from the `protein_press` recipe.
- **The greys:** the smallest thing that keeps them where they were is the
  same direct conversion the hive and the autonz have, for fibre and resin
  only (`converts: {fibre: biomass, resin: biomass}`): a plant that gave
  them N biomass still does, their `materials` rung's biomass want still
  finds flora and blooms, and `refine_plastic` is untouched. It is a
  stopgap, against decision 4's "the greys get chains like people's";
  stage 5 replaces it with their own machines (the grey loom and press are
  drawn). Hide is left out: the greys hunt for specimens, not biomass.
- **Conversion in the bag, not only in the store.** The first soak showed
  the hive worse than the base: 12 bodies starved across three hive-soak
  seeds (none on the base), and in the hive run 5 starved across three
  seeds, one of which (seed 3) built no spire. A hive body
  eats biomass from its own bag, and viners carry what they forage for
  thousands of ticks (stage 1's drop-off stall), so alien flora's fibre and
  a bloom's resin fed nobody until they reached a pool. Converting what the
  settlement's own workers carry restores dev's behaviour (one plant, the
  same biomass, at once), which is decision 8's "nothing is lost". It also
  applies to wood and fruit, which stage 1 left in the store.
- **Holds and kits get cloth only.** The machines cost metal ore, crystal
  and wood, which every hold already has, so nothing else is needed before
  a loom. Cloth covers the first sleeping bags and medkits (each hold has
  biomass for the medkits' salve).
- **The colony director learns nothing.** It crafts no sleeping bags or
  medkits (its craft rungs are the stun baton and, under food, the protein
  press), so rival colonies and observer runs make what they made. Their
  kit carries 6 cloth all the same, as the brief asked, for a colony the
  player takes over.
- **The bar shows fibre and cloth.** Resin is rare (hive worlds only), and
  hide, plastic and leather have no use on the colony's side yet, so they
  stay off the bar; the storage inspector lists them. Default groups: fibre,
  resin, hide raw; cloth, leather, plastic made (already in stage 1's
  `DefaultResourceGroup`).
- **The Star Map hint shows fibre, not resin.** The middle bar counts fibre
  (in place of biomass, which no wild plant drops now). A resin bar would
  read none on every kind of world: lichen blooms are spawned by the hive's
  `bloom`, never scattered by a map type.

**Differs from the plan.** The greys get a direct conversion for now
(above), not chains. The plan says a medkit costs "cloth and something
medicinal"; it is cloth and biomass.

**Not built.** Meat; any use for leather or for people's plastic (made
parts and clothes are stages 4 and later); a medicinal item; regrowth of
alien flora or blooms; the smelter, metal, stone and radioactive uses
(stage 3); made parts (stage 4); the greys' chains (stage 5); farm plots,
crops, seed and pens.

> **Note, 2026-12-23:** as of stage 2. Built since: farm plots, crops and
> seed (`farming_plan.md`, stage 2), pens and meat (its stage 3), the
> smelter (stage 3 here) and made parts (stage 4). Leather and people's
> plastic have a use: seals are cut from leather or moulded from plastic
> (`cut_seals`, `mould_seals`). The greys' chains are still not built.

**Known problems.**

- **Leather and people's plastic have no use yet.** The tannery and the
  press make something nothing on the colony's side asks for.
- **Resin is a hive-world material.** People can make plastic only where
  the hive's lichen grows blooms (or from resin in a hold).
- **A forager keeps the last unit it gathered** in its bag for a long time
  (seen in the vmtest: one fibre and one resin stayed in a bag). Stage 1
  saw the same with wood and fruit (an older drop-off stall).
- **The ship's crowded doorways defeat the pathfinder.** In the vmtest a
  worker who found no path to a plant or machine in the next room stopped
  the task (`task.StopDelay`, 5 s of game time, 300 updates), and the next
  try failed the same way. The materials script keeps its machines in the
  start room. (The farming doc noted the same search giving up around the
  newly woken crew.)
- **The stop delay is not wall-clock anywhere it matters** (checked after
  this report first said otherwise): the game and vmtest run the task
  clock on game time (`NewGame`, `task.SetClock`), and every soak swaps a
  worker's stop for a re-queue (`deterministicTaskStops`), so soaks do not
  depend on machine load. Only player actions (beam up, send to pod, the
  pick-up and drop cursors) call `Task.Stop` directly.

**Soaks** (`make soak`, all eight pass; compared with the same run on the
base commit eda1ee0; each table on the branch was the same in two runs, so
what moved is the change, not the machine):

- **Expedition, grey run:** identical to the base.
- **Observer:** beds, lockers, benches, labs, research, survival, techs
  (but seed 10, 2 to 1) and builds at the base's ticks. Mine orders are
  fewer on every seed (e.g. 7 to 3, 10 to 6, 5 to 0), stairs more on four
  (3 to 6), seed 10 digs no tunnel and builds no stairs down, cancelled
  orders up or down by a few. Cause, traced on seed 2: when food runs
  short the colony director's food rung wants to press protein bars and
  forages the biomass for them ("forage biomass" on alien flora). On the
  base that never reached the stores (no biomass in stock at any sample,
  no protein bar pressed); on the branch no plant drops biomass, so those
  orders are not given, and the dig rung gets the turns. Ruled out by
  experiment: the kit's cloth and the critter's hide (each reverted, the
  table unchanged).
- **Autonz (node and hub):** moved by the critter's hide alone (with the
  hide reverted the table is identical to the base). The autonz' `haul
  biomass` rung fetches loose hides (a hide is biomass through `converts`),
  which brings in more biomass and costs wire placers' time. Mixed: node
  seeds 3 and 9 print 2 more units (crew 3 to 5); node seed 6 prints 2
  fewer (crew 5 to 3) and seed 1 lays less wire (conversion at 30000 0.62
  to 0.49); hub seeds 2 and 5 print one or two more. Over the node seeds,
  crew at the end 58 to 60, mean conversion 0.655 to 0.637.
- **Hive:** with the bag conversion, the same units and pods on every seed,
  no body starved (first branch run, before the bag conversion: 3, 8, 1 on
  seeds 1, 4, 6). End biomass
  42/36/37/36/42/34/33/35/39/35 (base 41/31/32/35/46/35/30/26/45/43); hauls
  fewer on most seeds (seed 5 585 to 236: carried fibre and resin turn into
  biomass and are eaten or stored, not hauled); first graft and launch
  ticks within a few hundred of the base.
- **Greyish:** no worse. Scout seed 4 reaches hull plating (22140, never on
  the base), refines 8 alloy (base 3) and mines more (20 mine orders, base
  8); scout seed 8 mines more (12, base 0); warship seed 4 builds its array
  (20520) and refines 11 alloy (base 9). Other seeds identical. The hide is
  the likely cause (the greys hunt for specimens and haul what drops).
- **Hive run:** every seed launches and none starves or loses a body (as on
  the base). Spire / first launch later on seeds 1 (9000 to 12750), 3 (15750
  to 18000), 4, 6, 8; earlier on 7 (14250 to 12750), 9, 10; the same on 2
  and 5. End biomass lower on seeds 2 (29 to 7) and 7 (25 to 6). The second
  world comes within a few days of the base. Order of work: hides to haul
  and conversion in the bag shift when the spire is supplied.
- **Autonz run:** small shifts from the hide (seed 2's launch 16500 to
  18750, seed 10's 17250 to 18000; end biomass a few up or down).

**Sprites.** Used: fibre (0,112), cloth (16,112), resin (32,112), leather
(48,112), hide (48,96) on `items.png`; loom (160,224), press (192,224),
tannery (224,224) on `colony_structures.png`. Still needed: nothing for
stage 2.

## Stage 3 (as built)

**Built.** (Developer detail: `docs/developer/materials.md`, "Stage 3";
player guide: `docs/player/materials.md`.)

- **Metal** is a made material (the owner's sprite, (64,112) on
  `items.png`), smelted from metal ore at a **smelter** (the owner's
  sprite, (128,224) on `colony_structures`), a Refiner's machine (decisions
  3 and 6): it opens the Refiner's job and only a Refiner works it; a
  powered station aboard a damaged ship, like the stage 2 machines.
- **No raw ore in costs** (decision 7): every build, recipe and research
  cost that asked for metal ore asks for metal, count for count, the
  autonz' and the greys' too; only the smelter's recipe takes ore in
  (`TestStage3NoOreInCosts`). That covers what merged since the plan: the
  hull patch, the suit rack, the grow tray (the farm plot was already wood),
  the stage 2 machines, the shield repair and fuel. The drive repair costs
  its part, as before.
- **Ferrite stands in for metal:** the colony's stores (and its workers'
  bags) take salvaged ferrite in as metal, unit for unit, with no smelter.
- **Stone is used:** bunker and advanced walls and floors, the mineral bin,
  the hazmat vault and the smelter.
- **Holds and kits carry metal** (decision 5): every vessel, the default
  hold, the tutorial's, the rival and observer kits (with the smelter's
  stone). The opening's repairs and the worst hull breach need no smelter
  (`TestStage3HoldsCarryMetal`).
- **The settlement director** learns the chain: once its lab stands it
  builds a smelter (a new rung field, `after`) and smelts the ore its
  materials rung mines to keep 12 metal. Rival colonies' people have no
  lives, so anyone works it; observer runs and rival colonies alike.
- **No metal and no smelter:** anything that costs metal waits; the
  order's hover says why ("no metal in store, and no smelter to make it from
  ore (a smelter is built of stone)", or "a Refiner smelts it from metal
  ore at the smelter"). Nothing else (decision 7 allows the dead end).
- **The autonz** take ore in as metal in their lockers and their units'
  bags (decisions 4 and 8, as stage 2's conversion), and keep everything in
  metal: stock, costs, prints, the print materials' body, the director's
  wants. Their director finds ore deposits for a metal want (`yieldsAs`).
- **The greys** get the same conversion as a stopgap (stage 2 gave them
  fibre and resin), with their economy in metal. **The hive** has no metal
  anywhere and is unchanged.
- **Screens:** the colony's resource bar adds metal (made); the autonz' and
  greys' bars show metal, raw first; the storage inspector lists metal; the
  Star Map's third bar reads **Ore**; the Encyclopedia catalogues the
  smelter and metal as it does any blueprint (nothing to add).
- **The tutorial** adds a `smelt` step after `research` (38 steps; nothing
  before the first build): build a smelter of the stone beamed down, make
  someone the Refiner, smelt; the second world's locker is built of the
  smelted metal. Every old step id is kept.
- **Radioactive material is used: the reactor** (the owner's choice, option
  A, 2026-12-05: "Makes fuel"). A Refiner's machine behind Radiation
  Shielding with one recipe, Enrich Fuel: radioactive material and metal
  into fuel cells, more fuel per unit than the fuel refiner's biomass
  recipe. It shows its running look (32,288) while someone works a craft at
  it, its idle look (0,288) otherwise (`stepReactors`). No power rules; the
  opening and the tutorial are unchanged. A power role (option B, auxiliary
  power aboard a damaged ship) is left for the ship's power work later, on
  the same building.
- **Saves:** campaign version 18; older saves are refused.

**The numbers** (all draft, all in data):

| What | Draft | Where |
|---|---|---|
| Metal | stack 500, tags metal and made_material | `resources.json` |
| Smelter | 8 stone; build 20 | `build.json` |
| Smelt Metal | 2 metal ore: 2 metal; 30 work; smelter | `crafting_recipes.json` |
| Reactor | 6 metal, 2 crystal, 6 stone; build 40; needs Radiation Shielding | `build.json` |
| Enrich Fuel | 2 radioactive material, 1 metal: 3 fuel; 40 work; reactor (Refine Fuel Cell: 2 biomass, 1 metal: 1 fuel) | `crafting_recipes.json` |
| Bunker wall, bunker floor | 2 stone (was 2 metal ore) | `build.json` |
| Advanced wall, advanced floor | 1 metal, 1 crystal, 2 stone (was 2 ore, 1 crystal) | `build.json` |
| Mineral bin | 1 metal, 3 stone (was 3 ore) | `build.json` |
| Hazmat vault | 2 metal, 2 crystal, 4 stone (was 4 ore, 2 crystal) | `build.json` |
| Every other cost that asked for N metal ore | N metal (lists below) | `build.json`, `crafting_recipes.json`, `research.json` |
| Holds: metal / metal ore | colony 100/25, science 40/10, military 60/15, exploration 40/10, transport 150/40 (and its cargo stack 100/25); was metal ore 100, 40, 60, 40, 150 (100) | `expeditions.json` |
| Default hold | + 100 metal (ore stays 100) | `startingResources` |
| Tutorial hold | 15 metal and the patch's 2, no ore (was 10 ore and the patch's 2) | `tutorialHoldStock` |
| Tutorial beam | 15 metal, 2 cloth, 4 wood, 8 stone (was 10 ore, 2 cloth, 4 wood) | `tutorial_bridge.go`, `tutorial.json` |
| Training Ground rations | 16 (was 12) | `tutorial_setup.basic` |
| Rival and observer kit | 30 metal (was 30 ore), + 10 stone | `factions.json` |
| Colony director | smelter after the lab; smelt to 12 metal | `factions.json` |
| Colony conversion | ferrite: metal | `factions.json` `converts` |
| Autonz and greys conversion | metal ore: metal | `factions.json` `converts` |
| Autonz, greys: every metal ore number | the same number of metal (stock, start stock, kit, print costs, tiers, yields, beam, reserve, director wants) | `factions.json` |

Count for count, `build.json`: advanced_armor_bench 6, airlock 3, algae_vat 6, basic_armor_bench 5, basic_workbench 4, bio_silo 2, blast_door 4, cogitator 12, converter_node 10, defence_pylon 10, digester 5, foundry 16, fuel_refiner 5, fuel_tank 2, grey_armory 10, grey_array 6, grey_console 10, grey_emitter 3, grey_hull_floor 1, grey_hull_wall 1, grey_vat 12, grow_tray 4, gun_bench 5, hull_floor 1, hull_patch 2, hull_wall 1, loom 3, research_lab 4, resin_press 5, robot_workbench 8, signal_core 20, stairs_down 2, stairs_up 2, stasis_pod 10, storage_locker 2, stove 3, suit_rack 4, tannery 2, teleporter 4, transit_shield 20, work_light 1.

Count for count, `crafting_recipes.json`: autorifle 6, construction_robot 12, enviro_boots 1, enviro_helmet 1, enviro_legs 1, enviro_suit 2, excavator_robot 12, flag_rifle_blue 2, flag_rifle_red 2, flamethrower 3, grey_beam_rifle 2, grey_disruptor 4, grey_field_cowl 2, grey_field_harness 4, hauler_robot 10, heat_resistant_feet 2, heat_resistant_head 2, heat_resistant_legs 2, heat_resistant_torso 3, heavy_feet 3, heavy_head 5, heavy_legs 5, heavy_torso 8, knife 2, marine_feet 2, marine_head 3, marine_legs 3, marine_torso 5, pistol_shield 2, print_enforcer 8, print_greenish 14, print_greyish 8, print_harvester 4, print_lancer 12, print_pinkish 10, print_relay_drone 4, print_seeker 5, print_sentinel 6, print_skimmer 6, print_warden 10, print_whitish 6, print_wire_placer 4, radiation_feet 2, radiation_head 2, radiation_legs 2, radiation_torso 3, refine_alloy 3, refine_ferrite 4, refine_fuel 1, repair_shield 4, rifle 4, rocket_launcher 8, scout_feet 2, scout_head 2, scout_legs 2, scout_torso 2, security_robot 12, shotgun 3, stun_baton 1, super_heavy_feet 6, super_heavy_head 8, super_heavy_legs 8, super_heavy_torso 12, super_radiation_feet 2, super_radiation_head 3, super_radiation_legs 3, super_radiation_torso 4, tactical_feet 1, tactical_head 1, tactical_legs 1, tactical_torso 2.

Count for count, `research.json`: advanced_metallurgy 10, advanced_radiation_shielding 10, agronomy 2, autonz_converter_node 12, autonz_foundry_pattern 16, autonz_relay_pattern 8, autonz_seeker_pattern 10, autonz_sentinel_pattern 14, autonz_warden_pattern 18, basic_metallurgy 5, combat_armor 4, construction_robotics 8, conversion_rate_1 12, conversion_rate_2 20, excavator_robotics 8, fuel_refining 4, global_inv_all 4, global_inv_detailed 6, grey_armory_module 4, grey_beam_weapons 3, grey_cloak 4, grey_cloning 4, grey_disruptor 3, grey_field_armour 2, grey_field_emitter 3, grey_heavy_frame 4, grey_hull_lattice 4, grey_hull_plating 2, grey_hull_spine 6, grey_mothership_bulwark 5, grey_print_refinement 3, grey_research_array 4, grey_salvage_rigs 2, grey_tractor_lock 4, powered_exoskeleton 12, radiation_shielding 6, reinforced_plating 8, resource_scanner 3, robotics 8, scan_efficiency_1 5, scan_efficiency_2 10, security_robotics 8, ship_scanner_1 3, ship_scanner_2 8, ship_scanner_3 14, signal_range_1 10, signal_range_2 16, stealth_module 6, tactical_systems 6, thermal_insulation 6.

**Choices on open points.**

- **What the smelter costs:** 8 stone, no metal, so a colony that has spent
  its metal can still build one (stone from rocks or the hold; every hold
  and kit carries some).
- **The smelting ratio is one for one** (2 ore: 2 metal). Every cost kept
  its count, so a colony's ore buys what it bought before, at a Refiner's
  labour; the owner may want a loss, which would raise every metal cost
  in ore.
- **What a colony does when the metal runs out:** a warning on the order's
  hover, nothing more (the plan's open question). A Star Map hint already
  says whether a world has ore (the third bar, now labelled Ore).
- **Ferrite converts on arrival** rather than paying costs in its place:
  the colony uses ferrite for nothing else, and conversion is the
  machinery stages 1 and 2 built. Ferrite never shows in the colony's
  stores now.
- **Stone where it is heavy:** bunker (concrete) and advanced walls and
  floors, the mineral bin, the hazmat vault, the smelter. Hull walls and
  floors, stairs and everything the director builds stay metal, so rival
  colonies need no stone but the smelter's.
- **Holds keep some ore** (a quarter of what they had) for a first smelt;
  the kits carry none.
- **The director's smelter waits for the lab** (`after: research_lab`):
  placed after the lab rung alone it was ordered beside the lab, whose
  build it slowed (labs 50 to 200 ticks later on four observer seeds).
- **The autonz' and greys' Tier 1 is kept in metal**, not ore: a level's
  stores turn ore into metal, and a frozen level's stockpile is read back
  from them, so Tier 1 costs had to be in metal too. Their numbers are
  unchanged (the greys' Tier 1 pace golden differs only in the word).
- **The tutorial's smelt step comes after research**, where the Crafter
  and the Researcher are free to become the Refiner; the step counts
  smelted metal still in the Refiner's bag (a craft's output goes there
  first). The Training Ground got a fourth row of rations: the vmtest crew
  starved waiting on the longer stay (they eat only what is hauled in).

- **The reactor** is behind Radiation Shielding (the plan's "late fuel
  ingredient"), costs stone for its shielding, and is not a powered station
  aboard a damaged ship (adding it to `powered_stations` would change the
  opening). Enrich Fuel makes 3 cells of 3 units (1 a unit) against Refine
  Fuel Cell's 1 of 3. No director builds it: rival colonies refuel by their
  fleet's `fleet_refuel_per_day`, and no soak needs it; the autonz, the
  greys and the hive have no reactor.

**Differs from the plan.** Radioactive material is a fuel ingredient but
not yet a power source: the owner chose fuel first and left power to the
ship's power work. The greys convert ore into metal (a stopgap, against
decision 4's chains, as in stage 2).

**Not built.** The reactor's power role (option B); made parts (stage 4);
the greys' chains (stage 5); a smelting loss; any director rung for the
reactor.

**The reactor decision** (scope item 4, reported 2026-12-05 before
building; the owner chose A the same day). Power today is a level flag (`power:<grid>`,
`StationPowerSystem`: a station's dead grid, lit by repairing its generator
with 4 machine parts and 5 fuel) and, aboard a damaged ship, `DriveDown()`
holding the powered workstations, the dark pod rooms and the dim light
until the drive's part is fitted. Ground sites have no power. Options: (A)
a reactor as a Refiner's machine with one recipe, radioactive material and
metal into fuel (the plan's "late fuel ingredient"), idle and running
sprites by whether it works; no power rules. (B) a reactor as auxiliary
power aboard: built on a damaged ship and fed radioactive material, it
powers the workstations and research before the drive is fixed (not FTL,
the scanner or the dark pods); touches the opening and the tutorial's drive
story. (C) a reactor as the station generator's alternative (sets
`power:main` on a station level). Recommended and chosen: A now; B is left
for `expedition_setup_plan.md`'s power work, on the same building.

**Known problems.**

- **A world with no ore in reach is a dead end for metal** once the kit is
  spent: the observer soak's seed 9 re-orders Advanced Metallurgy five
  times, short of 3 metal. Decision 7 allows it; the hover says why.
- **The Training Ground's food is tight.** On the base the vmtest crew had
  eaten the three hauled rations by the end of research too; the smelt
  step's longer stay starved them. The extra row of rations and hauling
  them (the script does at the craft step) cover it; a slow player who
  hauls only three may still go hungry there, as on the base.
- **Crafted output waits in the Refiner's bag** until they are idle (the
  stage 1 and 2 drop-off stall); the tutorial counts it.
- **Late in the materials vmtest, builds aboard wait**: labourers' bags are
  too full of algae and gear to fetch materials ("Bag too full to fetch
  materials"), an older farming behaviour. The script shows smelting there
  and leaves builds paid in metal to the tutorial script.
- **`TestAutonzStarMapNotes` failed once** under `test_par` (an unseen
  autonz presence drawn) and passes alone: an order dependence older than
  this stage, not traced. `TestContentGroundStructuresBuild` failed once on
  time (104 ms against 100) and passed on rerun.

**Art.** Used: metal (64,112) on `items.png`; smelter (128,224), reactor
idle (0,288) and running (32,288) on `colony_structures`. Still needed:
nothing.

**Checks** (on the final code; base commit 9229592):

- `make test`: passes. `TestContentGroundStructuresBuild` failed once on
  time and passed on rerun; `make test-game TESTFLAGS=-test.shuffle=on`
  passes.
- `make vmtest-all`: 67 of 68 pass in the run beside the soak;
  `expedition_opening` timed out waiting on the drive repair there and
  passes alone (the reactor touches nothing in the opening). `tutorial`
  plays the smelt step; `materials` smelts and runs the reactor;
  `race_autonz`, `race_greyish`, `storage_beam` and `remote_command` are
  updated for metal. `make vmtest-check`: ok.
- `make soak`, all eight pass, after the reactor too (its tables are
  identical to the run before it: no soak builds a reactor). Compared
  table by table with the same run on the base:
  - **Expedition, autonz (node and hub), hive, greyish, hive run, autonz
    run, grey run:** identical. The autonz and greyish soaks seed their
    camps in metal now, as Tier 1 keeps them; seeded in metal ore (a first
    run), the greys' camp topped its metal up to the beam floor on top of
    the ore (hold start 25 to 37) and the autonz hub's first ticks
    shifted.
  - **Observer:** beds, lockers, labs and research at the base's ticks on
    every seed; one more build on every seed (the smelter). No seed smelts:
    none has ore in its mine rung's reach (the base mined none either).
    What moved is order of work, traced on seeds 2 and 9 with
    `LP_SOAK_DEBUG`: the kit carries metal and no ore, so the ore rung is
    short from tick 0 (on the base the kit's 30 ore covered it), and the
    smelter takes a build slot after the lab. Techs: seed 1 2 to 3, seed 5
    1 to 2, seed 9 2 to 1 (Advanced Metallurgy ordered with 7 metal free
    after the gun bench came later, re-ordered and cancelled as stuck five
    times: the no-ore dead end). Stairs (orders, counted with those
    cancelled as stuck; no seed builds one on either side): seed 2 6 to
    3, seed 4 6 to 4, seed 6 6 to 5, seed 10 3 to 2 (seed 2: the base
    re-ordered the same unsupplied stair every 3000 ticks, the branch
    stops after 9991). Mines seed 7 7 to 6; cancelled orders up or down by
    one to six. An earlier branch run with the smelter rung beside the lab
    had labs 50 to 200 ticks off on four seeds; `after` fixed that.
- All of the above was rerun on the final code (with the reactor and the
  reforge and ferrite description fixes).

## Stage 4 (as built)

**Built.** (Developer detail: `docs/developer/materials.md`, "Stage 4";
player guide: `docs/player/materials.md`, "Made parts".)

- **Three made parts**, each made by the **Crafter** at the **workbench**
  (decision 3: the Crafter keeps the benches), two a batch: **machine
  parts** (metal and crystal), **circuits** (crystal and metal) and
  **seals** (leather, or plastic). Seals are the first use of leather and of
  people's plastic.
- **Salvaged machine parts are the made item.** "Old Machine Parts" (a
  relic) is now "Machine Parts", a made material; the loot tables, station
  lockers and the station generator's repair are unchanged, so salvage
  skips the Crafter as ferrite skips the smelter.
- **Re-priced** to parts, each cost once, about cost-neutral (a part is
  about one unit of its main material and half of the other): the basic
  benches (gun bench, armour bench), the advanced armour bench, the robot
  workbench, the reactor, the four robots, the powered-exoskeleton armour,
  the drive repair, the shield repair, the stasis pod and the transit
  shield. The rule is a test (`TestStage4PartsRule`): parts only behind a
  research tech, on the basic benches, or in the ship's and stations'
  machinery; no research, nothing of the hive's, autonz' or greys', and
  none of the first builds, the lab, the Refiner's machines or what the
  tutorial builds before its drive step.
- **Holds carry parts** (decision 5): every vessel, the default and the
  tutorial hold carry machine parts, circuits and seals for the drive and
  shield repairs and the two basic benches.
- **The settlement director** makes the gun bench's machine parts at its
  workbench before ordering the bench, and no more once the bench stands or
  is ordered (a new rung field, `until`). Rival colonies and observer runs
  alike.
- **No parts in store:** the order's hover says why and who makes them.
- **The hive, the autonz and the greys** make no parts and no cost of
  theirs asks for any; the autonz and the greys take salvaged machine parts
  in as metal (their `converts`), the hive converts none.
- **Screens:** the colony's resource bar shows machine parts among the made
  materials; circuits and seals are made materials in storage and the
  inspector. The Encyclopedia catalogues the parts as it does any item.
- **The tutorial** adds no step: the Labourer fetches 2 machine parts from
  the hold with the drive part (the step's text says so).
- **Saves:** campaign version 19; older saves are refused.

**The numbers** (all draft, all in data):

| What | Draft | Where |
|---|---|---|
| Machine parts, circuits, seals | stack 500, tags part and made_material (machine parts also trade_good) | `resources.json` (machine parts moved from `relics.json`) |
| Make Machine Parts | 2 metal, 1 crystal: 2; 30 work; workbench | `crafting_recipes.json` |
| Etch Circuits | 2 crystal, 1 metal: 2; 30 work; workbench | `crafting_recipes.json` |
| Cut Seals | 1 leather: 2; 20 work; workbench | `crafting_recipes.json` |
| Mould Seals | 1 plastic: 2; 20 work; workbench | `crafting_recipes.json` |
| Gun bench | 3 metal, 1 crystal, 2 machine parts (was 5 metal, 2 crystal) | `build.json` |
| Armour bench | 3 metal, 2 machine parts (was 5 metal) | `build.json` |
| Advanced armour bench | 3 metal, 1 crystal, 2 machine parts, 2 circuits (was 6 metal, 4 crystal) | `build.json` |
| Robot workbench | 3 metal, 4 machine parts, 2 circuits (was 8 metal, 4 crystal) | `build.json` |
| Reactor | 3 metal, 6 stone, 2 machine parts, 1 circuit, 1 seal (was 6 metal, 2 crystal, 6 stone) | `build.json` |
| Stasis pod | 6 metal, 2 crystal, 2 machine parts, 2 circuits, 2 seals (was 10 metal, 6 crystal) | `build.json` |
| Transit shield | 12 metal, 4 crystal, 4 machine parts, 4 circuits, 2 seals (was 20 metal, 10 crystal) | `build.json` |
| FTL drive repair | 1 drive part, 2 machine parts (was the drive part) | `build.json` |
| Main generator repair | 4 machine parts, 5 fuel (unchanged) | `build.json` |
| Repair Shield | 2 metal, 2 machine parts, 1 circuit (was 4 metal, 2 crystal) | `crafting_recipes.json` |
| Hauler robot | 6 metal, 2 machine parts, 2 circuits, 2 seals (was 10 metal, 3 crystal) | `crafting_recipes.json` |
| Excavator, construction robot | 6 metal, 1 crystal, 4 machine parts, 2 circuits, 2 seals (was 12 metal, 4 crystal) | `crafting_recipes.json` |
| Security robot | 6 metal, 4 machine parts, 4 circuits, 2 seals (was 12 metal, 6 crystal) | `crafting_recipes.json` |
| Powered exoskeleton head, legs / torso / feet | 5 metal, 2 machine parts, 1 seal / 8 metal, 3, 1 / 4 metal, 2, 1 (was 8 / 12 / 6 metal) | `crafting_recipes.json` |
| Holds: machine parts / circuits / seals | colony 12/6/6, science, military, exploration 8/4/4, transport 16/8/8 | `expeditions.json` |
| Default and tutorial hold | 8 / 4 / 4 | `startingResourceQtyOf`, `world_manager.go` |
| Rival and observer kit | no parts (the director makes them) | `factions.json` |
| Colony director | `parts`: make_machine_parts to 2, until the gun bench stands or is ordered, before `defences` | `factions.json` |
| Autonz and greys conversion | machine parts: metal | `factions.json` `converts` |

**The owner's choices** (2026-12-05, from the proposal sent before
building):

1. **Which parts:** B, three kinds: machine parts, seals (from leather or
   plastic) and circuits, for robots, the reactor and the shield.
2. **How far parts reach:** B, the basic benches too (the gun bench and the
   armour bench) as well as the research-gated things and the ship's and
   stations' machinery, so the settlement director learns a parts rung. The
   first builds, the lab, the Refiner's machines and the tutorial's early
   steps stay in plain materials, and the tutorial adds no step before its
   first build.
3. **Salvage:** A, the same item; "Old Machine Parts" becomes "Machine
   Parts".
4. **Yield:** A, about cost-neutral: 2 metal and 1 crystal make 2 machine
   parts; circuits and seals priced in the same spirit.

The proposal's other options, for the record: a single part with leather
and plastic used directly in armour and suits; parts only behind research
and in the ship's machinery (the director untouched); salvaged parts as a
relic a Crafter strips into parts; a batch making one part (dearer).

**Choices on open points.**

- **Where parts are made:** all three at the basic workbench, so the chain
  needs no new bench and opens as soon as the colony has its first one.
- **Seals have two recipes,** one of leather and one of plastic, so a world
  with critters (hide) or with lichen blooms (resin) supplies them, and each
  material has its use. Hide is far commoner than resin.
- **Circuits** go where the owner named (robots, the reactor, the shield)
  and into the advanced benches and the stasis pod, the electronic things;
  not into the drive repair, which takes machine parts only.
- **Seals** go into what is sealed or hydraulic: robots, the reactor, the
  stasis pod, the transit shield and the powered exoskeleton; not into the
  recurring shield repair, so a colony with no hide or resin can still
  repair its shield.
- **The re-priced robots and armour stay behind their techs:** robots are
  made at the robot workbench (Robotics), and the guarding test counts a
  robot at that bench as gated.
- **The kits carry no parts,** against the proposal's "+ 4 parts, 2
  seals": with parts in the kit the director's parts rung would never run
  in a rival colony or an observer run (the gun bench would be paid from
  the kit), and the director is what the owner's choice 2 asked to learn.
  A colony the player takes over has a workbench to make them.
- **`until`, a new rung field:** a plain craft rung keeps its output
  stocked for good, so after the gun bench the colony would spend metal on
  2 spare parts it never uses. `until` ends the rung once the bench stands
  or is ordered.
- **Holds carry circuits and seals** as well as machine parts, though
  nothing early needs seals: the first stasis pod and a robot later do, and
  hide or resin may be far.
- **The autonz and the greys convert machine parts only;** circuits and
  seals come only from people and are left as they are.

**Differs from the plan.** The plan names advanced benches, the drive
repair and robots; the basic benches, the reactor, the pods, the transit
shield, the shield repair and the powered armour cost parts too (the
owner's choice 2 and the proposal). Leather and plastic are used through
seals, not in clothes.

**Not built.** Ship munitions and a shipyard (`ship_combat_plan.md`,
`multiple_ships_plan.md`) are left alone; they can take parts the same way.
A director rung for circuits or seals (no director build needs them); any
part in research; the greys' chains (stage 5).

**Known problems.**

- **Pathing aboard is still the stall it was.** In the `parts` vmtest a
  gun bench ordered in the start room's corner was never built: a Labourer
  was penned at a pod row with no path anywhere and kept taking the order
  (`[PATH] no path`), and a workbench placed in the start room's west edge
  cut off a walkway (`can't reach workbench`). The script builds in the
  open room east of the start room. Not this stage's code.
- **Crafted output waits in the Crafter's bag** until they are idle (stage
  1 to 3's drop-off stall); the parts then reach the gun bench.
- **A world with no ore in reach is a dead end for parts too,** as for
  metal: machine parts and circuits are made of metal.

**Art.** Used: machine parts (48,64) on `items.png`; stand-ins: circuits
use `tech_fragment`'s (144,64) tinted green (120,220,140), seals leather's
(48,112) tinted grey (120,120,140). Both are drawn and wired
(2026-12-17): **circuits** at (16,144) and **seals** at (32,144) on
`items.png`, 16x16, colour baked in, so each blueprint in
`data/blueprints/items/resources.json` has a white tint.

**Checks** (on the final code; base commit a1cb649):

- `make test`: passes (game 503 tests, campaign 162);
  `make test-game TESTFLAGS=-test.shuffle=on` passes. New:
  `internal/game/materials4_test.go` (`TestStage4PartsRule` guards the
  re-pricing rule) and `internal/director/parts_test.go`. Updated: the
  director's ladder test (the gun bench's parts in stock), the recipe
  snapshot (the four part recipes), and the mid-delivery cancel tests,
  which built a robot workbench of metal and crystal and now build a fuel
  refiner.
- `make vmtest-all`: 69 of 69 pass, with the new `parts` script (a gun
  bench ordered with no machine parts waits, a Crafter makes 2 at a
  workbench and cuts seals from a leather, the bench is built of the made
  parts) and `tutorial` (the drive repair takes 2 machine parts from the
  hold). No other script needed a change. `make vmtest-check`: ok.
- `make soak`, all eight pass. Compared table by table with the same run
  on the base commit (a1cb649):
  - **Expedition, autonz (node and hub), hive, greyish, hive run, autonz
    run, grey run:** identical.
  - **Observer:** beds, lockers, benches, labs and first research at the
    base's ticks on every seed, the same survival, and the same structures
    built by the end (the gun bench on every seed). What moved is order of
    work: the colony now crafts the gun bench's 2 machine parts before it
    can afford the bench (the director orders a build only when it can pay
    for it), so the bench comes later and what follows it shifts. Traced
    with `LP_SOAK_DEBUG` on seeds 2 and 9, whose single-seed runs reproduce
    the soak rows (base and branch alike):
    - seed 2: the base orders the gun bench at 3991; the branch crafts
      parts at 3991 and orders the bench at 6241, so it stands after 10k
      (built by 10k 9 to 8). The stun batons follow later (first 13021,
      base 6931), and with no build open the dig rung orders one more stair
      toward ore (12991): stairs 3 to 4, mines 6 to 8.
    - seed 9: the metal spent is the same (2 metal, 1 crystal of parts and
      3 metal, 1 crystal of bench, against 5 metal, 2 crystal), but on the
      base Advanced Metallurgy was ordered at 6331 short of metal and
      cancelled as stuck and re-ordered four times (stage 3's no-ore dead
      end); on the branch it is ordered at 6271 with 12 metal and finishes:
      techs 1 to 2, cancelled 8 to 2.
    - The other moved rows are the same shift, not traced seed by seed:
      techs seed 5 2 to 1, seed 10 1 to 2; stair orders (counted with those
      cancelled as stuck; no seed builds one on either side) seed 1 3 to 6,
      seed 4 4 to 6, seed 6 5 to 6, seed 10 2 to 6; mines seed 7 6 to 7,
      seed 10 6 to 7; cancelled orders seed 1 5 to 7, seed 4 5 to 8, seed 5
      7 to 5, seed 6 10 to 8, seed 7 3 to 5, seed 8 2 to 1, seed 10 7 to 10.
- All of the above was run on the final code (the as-built text is the
  only change after it). The other session's soaks may have shared the
  machine: timings, not tables, would show it, and no test failed.
