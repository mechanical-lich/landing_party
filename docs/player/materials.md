# Materials and Foraging

<!-- DRAFT: materials stages 1 to 3 (docs/brainstorm/materials_plan.md).
Every name, number and line here is a placeholder for the owner. -->

Not everything is biomass. A thing drops what it is:

| Source | Drops |
|---|---|
| Pointed, round, spikey and frosted trees | 1 **wood** |
| Fruit and orange trees | 1 **fruit** |
| Alien flora | 1 **fibre** |
| Lichen bloom (where the hive's lichen spreads) | 2 **resin** |
| Critter (hunted) | 1 **hide**, and a protein bar as before |

## Foraging

Wild plants are gathered with the **Forage** order (Build > Orders >
Forage): drag a box over them, or click a plant in the default mode. A
green marker shows each order. Foraging is a **Labourer's** work; Miners
no longer chop. The cut wood, fibre or resin, or the picked fruit, drops where the plant stood
and is carried to storage. The plant stays where it was, as a stump (or a
cut cactus, a tapped bloom); building over a stump clears it. A **picked
fruit tree** grows its fruit back after 4 days and can be foraged again,
and a felled tree's stump grows back into its tree after 8 days, unless
its ground has been built over. New plants and wild creatures also turn
up now and then on a world's open ground, each kind up to what its land
holds. DRAFT

- **Mine** takes ore deposits, crystals, rocks and wrecks, and leaves
  plants alone.
- **Dig** clears rock, mines anything with a yield in its box, and
  forages any plant in it.

Hovering over a plant says who gathers it and what it gives.

## The resource bar

The bar at the bottom of the screen groups what you hold under three
icons: raw materials (metal ore, crystal, wood, fibre, biomass), made
materials (metal, machine parts, cloth), then food (fruit, and the food items: meals, rations).
Resin, hide, plastic, leather, circuits and seals are not on the bar; storage lists them. Each count has its item's picture
beside it.

## Wood

Furniture is built of wood:

| Structure | Cost |
|---|---|
| Bed | 2 wood |
| Dining Table | 2 wood |
| Bench | 1 wood |
| Crib | 2 wood |
| Toy Chest | 2 wood |

Every vessel's hold carries wood for its first beds and tables (colony
ship 80, science vessel 30, military ship 24, exploration ship 30,
transport 100). A world with no trees has no wood of its own: the Star Map's
Wood bar shows it before you land (see
[What a world holds](star_map.md#what-a-world-holds)).

## Fruit

Fruit is food:

- **Eaten as it is** when nothing cooked is in reach, with no mood cost
  (raw algae costs mood; fruit is eaten first). One fruit feeds 20.
- **Cooked into meals** at the stove: 2 fruit make a meal (40). The Cook
  makes meals from fruit first, then algae mash from algae.

Every hold carries some fruit (colony ship 30, science 16, military 16,
exploration 20, transport 40).

## Fibre, resin and hide: the Refiner's machines

Each raw thing has its own machine, worked by the **Refiner** (a job that
opens once one of these stands; Crafters do not work them):

| Machine | Turns | Recipe | Cost to build |
|---|---|---|---|
| **Loom** | fibre into **cloth** | 2 fibre: 1 cloth | 3 metal, 3 wood |
| **Press** | resin into **plastic** | 2 resin: 2 plastic | 5 metal, 1 crystal |
| **Tannery** | hide into **leather** | 1 hide: 1 leather | 2 metal, 4 wood |

Cloth is what sleeping bags and medkits are made of:

| Item | Cost (workbench) |
|---|---|
| Sleeping Bag | 2 cloth |
| Medkit | 1 cloth, 1 biomass |

Leather and plastic are made into seals (see Made parts below).

Every vessel's hold carries cloth, so the first sleeping bags and medkits
need no loom (colony ship 10, science vessel 6, military ship 6,
exploration ship 6, transport 16).

## Metal: the smelter

Ore is raw. Structures, weapons, armour, machines, research and fuel cost
**metal**, smelted from metal ore at a **smelter**, the Refiner's machine:

| Machine | Turns | Recipe | Cost to build |
|---|---|---|---|
| **Smelter** | metal ore into **metal** | 2 metal ore: 2 metal | 8 stone |

The smelter is built of stone, so a colony whose metal has run out can
still build one. Every vessel's hold carries metal for its first builds,
repairs and hull patches (colony ship 100, science vessel 40, military
ship 60, exploration ship 40, transport 150), and a little ore (25, 10,
15, 10, 40). **Ferrite** salvaged from autonz machines stands in for
metal: your stores take it in as metal, unit for unit, with no smelter.

If the metal runs out before a smelter stands, anything that costs metal
waits. Hovering over such an order says so ("no metal in store, and no
smelter to make it from ore").

## Made parts

A second layer of made things: **parts**, made by a **Crafter** at the
**workbench** and built into other things. Each batch makes two:

| Part | Recipe (workbench) |
|---|---|
| **Machine Parts** | 2 metal, 1 crystal: 2 machine parts |
| **Circuits** | 2 crystal, 1 metal: 2 circuits |
| **Seals** | 1 leather: 2 seals, or 1 plastic: 2 seals |

So a made thing passes through hands: a Miner digs ore, a Refiner smelts
it, a Crafter makes the part, and the part goes into a machine. Machine
parts salvaged from old ruins and stations are the same item, ready to use.

What costs parts:

| Structure or item | Cost |
|---|---|
| Gun Bench | 3 metal, 1 crystal, 2 machine parts |
| Armor Bench | 3 metal, 2 machine parts |
| Advanced Armor Bench | 3 metal, 1 crystal, 2 machine parts, 2 circuits |
| Robot Workbench | 3 metal, 4 machine parts, 2 circuits |
| Reactor | 3 metal, 6 stone, 2 machine parts, 1 circuit, 1 seal |
| Stasis Pod | 6 metal, 2 crystal, 2 machine parts, 2 circuits, 2 seals |
| Transit Shield | 12 metal, 4 crystal, 4 machine parts, 4 circuits, 2 seals |
| FTL drive repair | the drive part, 2 machine parts |
| Repair Shield | 2 metal, 2 machine parts, 1 circuit |
| Hauler Robot | 6 metal, 2 machine parts, 2 circuits, 2 seals |
| Excavator, Construction Robot | 6 metal, 1 crystal, 4 machine parts, 2 circuits, 2 seals |
| Security Robot | 6 metal, 4 machine parts, 4 circuits, 2 seals |
| Powered exoskeleton armour | 4 to 8 metal, 2 or 3 machine parts, 1 seal |
| Main Generator repair (stations) | 4 machine parts, 5 fuel |

Everything else, including the first beds, lockers, the workbench, the
lab, every Refiner's machine and all research, costs plain materials.
Every vessel's hold carries parts for the drive and shield repairs and the
first benches (colony ship 12 machine parts, 6 circuits, 6 seals; science,
military and exploration ships 8, 4, 4; transport 16, 8, 8). An order
waiting on a part with none in store says so on hover.

## Fuel: the reactor

Once you know **Radiation Shielding**, a **reactor** (3 metal, 6 stone, 2
machine parts, 1 circuit, 1 seal) lets a Refiner enrich radioactive material into fuel cells: 2
radioactive material and 1 metal make 3 fuel, where the fuel refiner makes
1 from 2 biomass and 1 metal. It glows while someone works it.

## Stone

Stone is mined from rocks. Heavy building takes it:

| Structure | Cost |
|---|---|
| Bunker Wall, Bunker Floor | 2 stone |
| Advanced Wall, Advanced Floor | 1 metal, 1 crystal, 2 stone |
| Mineral Bin | 1 metal, 3 stone |
| Hazmat Vault | 2 metal, 2 crystal, 4 stone |
| Smelter | 8 stone |

## The digester

Anything organic can be broken down into biomass at the digester, never
the other way: 2 wood, 2 fruit, 2 fibre, 2 resin or 2 hide make 2 biomass
(and 2 algae, 2 biomass, as before). The Refiner works it. Fuel and the
medkit's salve still cost biomass. No wild plant drops biomass any more.

## The other factions

The **hive** and the **autonz** forage the same plants: their stores take
wood, fruit, fibre, resin and hide in as biomass at once, unit for unit,
with nobody to work a machine; the autonz' stores take metal ore in as
metal the same way, so they need no smelter. **Rival human expeditions**
forage wood for their beds and eat fruit, land with some cloth, metal and
stone, build a smelter after their lab to smelt the ore they mine, and
have machine parts made for their gun bench.
The **greys** forage alien flora and lichen blooms: for now their stores
take the fibre and resin in as biomass, which they press into plastic, and
metal ore in as metal, until they get machines of their own. The hive, the
autonz and the greys make no parts and nothing of theirs costs any; the
autonz and the greys take machine parts they pick up in as metal.

See also [Crafting](crafting.md), [Farming](farming.md) and
[Storage](storage.md).
