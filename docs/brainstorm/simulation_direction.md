# The Living Galaxy: Direction

Drafted 2026-11-19 against `dev` at 43cccb1. A direction document, not an
implementation plan: it says where the game is going and in what order,
so that each piece can get its own plan. The lore it rests on is in
[faction_rules.md](faction_rules.md). The game as it was before this change
is kept on the `legacy` branch.

Status (corrected 2026-12-23): of the steps in "Order of work", built are
step 1 (the reframe; see "As built"), step 7 (the gate network,
`gate_network_plan.md`) and "later: Lives" (`colonist_lives_plan.md`).
Steps 0, 2 to 6, 8, 9 and 10 are not, though small parts of 0 and 8 came
with other plans (some harmless animals, `farming_plan.md` stage 4; a rival
expedition's mission, `expedition_setup_plan.md` stage 4).

## Decision

The owner's direction (2026-11-17 to 2026-11-19):

- **The game shifts from an indirect-control RTS toward a simulation.** The
  galaxy is no longer wholly dead. Major factions compete across it and
  minor peoples live in between. Some worlds are still dead. The tone
  stays "the future is bleak", and every site still rolls its own scenario.
- **Colonists become humans.** All humans came from another galaxy, by a
  crossing so imperfect that they arrive centuries apart. Human worlds are
  at every stage from thriving culture to forgotten colony. A human player
  is a new arrival.
- **Major factions** have a director and travel between worlds. The player
  is one. **Minor factions** do not have a director, only enough AI to
  stay alive and interesting; they are hostile or peaceful by their
  culture's traits.
- **The player decides their own footprint.** Living on the ship and
  expanding it must be a comfortable way to play. So must a home world
  with a handful of outposts. Exploring means visiting worlds; most
  visited worlds do not get an outpost.
- **With minor factions the player can trade, befriend and fight.**
- **Gates are travel inside the galaxy.** A galaxy has several. Each is
  dark until someone fights through its vault. Lit gates connect to each
  other.
- **Resources: a few strategic ones, found only on certain kinds of
  world**, needed for the higher tiers. Ordinary ore, crystal and biomass
  stay common.
- **Setup keeps the system we have and adds a power scale.** Each rival
  still picks its race, so a campaign can hold several powers of one race.
  Each rival also gets an age (new, established, ancient) that scales its
  holdings and its generated history. The player always arrives new.
- **No fixed ending.** Play is surviving and thriving. Optional goals are
  offered that the player may take or ignore. The run is lost when the
  player's people are gone.
- **Play on the ground stays as it is for now.** Individuals with
  personalities and lives of their own are a later plan.

## What carries over, what changes

| | Today (`dev`) | Living galaxy |
|---|---|---|
| The galaxy | pregenerated, 40 to 150 systems, six shapes | the same |
| Knowing it | hidden until seen, identified by scan | the same |
| Major factions | doctrines, a director each, several per race, groups | the same, plus an age, a motivation and relations by nature |
| Where rivals start | each at a landfall on the rim, small | new ones at the rim; established and ancient ones already inside |
| The player's race | colony, hive, autonz or greys | the same; "colony" is called humans |
| The player's footprint | one ship, one landing party (hive and autonz: many worlds) | the ship, or a home world with outposts |
| Dead worlds | every world's past is a dead people | some worlds; others are alive |
| Natives | dead; what remains is a hazard | minor factions, living |
| Resources | ore, crystal, biomass everywhere in different amounts | those, plus a few found only on certain worlds |
| Gates | one, the way out | several, a travel network |
| Winning | leave through the gate | none; optional goals |
| A rival colony's aim | find the gate and leave | a motivation from data |
| History | the past of the dead | that, plus the past of living powers and peoples |

Most of the machinery stays. The new systems are five: living minor
factions, established powers with a generated past, resource geography,
the gate network, and relations that follow from nature.

## The pieces

### 1. Setup: rivals with an age

The rival rows stay (race or Random, per rival). Each gains an **age**:

| Age | Holdings at the start | Generated past |
|---|---|---|
| New | arrives as the player does: one landfall, small | none |
| Established | a home and a few other worlds or camps, some research | decades: founding, spread, first conflicts |
| Ancient | a wide hold, most of its tree, old grudges | centuries: wars, losses, worlds used up and left |

- A race picked in two rows is two powers of that race, rivals to each
  other (two hives; two human powers). The player's faction is always new.
- A hive's origin is generated with its starting site (something that got
  loose: an experiment, a smuggled larva, a crashed ship's specimen, a
  stowaway).
- Group numbers: see "Relations".

**The cheapest way to give a power a past** is to let the abstract daily
step run before day one. That step already makes a faction grow, research,
spread and leave ruins, and already writes Legends events. A new power
steps zero days; an established one a few hundred; an ancient one more,
with its events recorded as history and its datapads placed. What that
needs which does not exist: an abstract way for two powers to fight over a
world (today rivals ignore each other off-screen), and limits so that an
ancient hive has not eaten the galaxy before the player lands.

### 2. Minor factions

Three kinds, all generated per galaxy:

| Kind | Who | Examples |
|---|---|---|
| True natives | peoples who originated on their world | lizard people and other kinds from existing sprites |
| Human worlds | earlier arrivals that are not in space | a centuries-old culture; a colony that forgot it was one |
| What humans became | people something happened to | mutants (a meltdown), the risen dead (a virus from an alien ship) |

Each is rolled from an **archetype** (how they live: the warlike, the
farmers, nomad herders, and so on; see faction_rules.md) plus **culture
traits**, of which the ones that matter to the player are:

- **Trust:** how they take a stranger. Sets the starting stance.
- **Temper:** how readily they fight, and whether they raid.
- **Memory:** whether they know where they came from. A human world with
  memory knows the player as kin; one without may not.
- **Wealth:** what they have to trade and what they want.

What a minor faction is in play:

- **A settlement on its world** with a population that persists while the
  player is away, as a faction presence does today.
- **A keeper, not a director:** it feeds itself, keeps its numbers,
  guards its ground and patrols. It does not research, expand to other
  worlds or build beyond its archetype's sites.
- **A stance** toward the player and toward each major power: friendly,
  wary, hostile. It moves with what is done to them.
- **Trade** when friendly or wary: a barter exchange at their settlement,
  for goods and for what they know (systems they can name, lore about the
  gate builders, where a strategic resource lies).
- **Raids** when hostile, on their own world only.
- **A fate.** A major power arriving can ignore them, trade with them,
  drive them out or consume them. A world a hive finishes loses its
  people, and Legends says so.

The gate builders may be one of these: a primitive people that no longer
knows what it built.

### 3. Resource geography

- Three or four **strategic resources**, each found only on certain world
  types, each finite, each needed for something in the higher tiers
  (building, research, units, fuel). Per race where it helps the fiction:
  the autonz' energy, the greys' leads toward a cure, the hive's rich
  biomass.
- Which world types carry which resource is where this meets the content
  variety plan: its new worlds become reasons to go somewhere, not only
  new looks.
- Ordinary resources stay common, so a new colony is never locked out of
  starting.
- This is what makes powers spread, makes an outpost worth its cost, and
  makes two powers want the same world.

### 4. The player's footprint

Two ways to live, both first-class:

- **On the ship.** The ship already has decks to build out. Living aboard
  must not be a holding pattern: enough room, production and defence to
  stay, with landings as expeditions for what the ship cannot make.
- **A home world and outposts.** A settlement the player plays closely,
  and a handful of outposts elsewhere for a strategic resource or a gate.

What makes outposts workable already exists in pieces. A hive or autonz
player holds many worlds today: each is a presence that runs in the
abstract step when not viewed and by its director, in assist, when viewed.
The human colony's director exists too (observer runs and rival colonies
use it). An outpost is the same thing for a human player: leave people on
a world and it becomes a presence of yours; it is not kept loaded.

Exploration stays what it is: visit, scan, land, take what is useful,
leave.

### 5. Relations

Group numbers are all-or-nothing and cannot say "two human powers are
rivals but both are enemies of the autonz". Relations become **pairwise,
with defaults from what each faction is**:

| | Default toward others |
|---|---|
| Hive | hostile to everything; cannot be talked to |
| Autonz | hostile to everything, including a branch of itself it has lost step with |
| Greys | treats every other kind as a subject of study; no negotiation |
| Human powers | by culture: trust and temper, like a minor people, but they can change their mind |
| Minor factions | by culture traits |

- Setup can still override the defaults (the group number becomes one way
  of saying "these start friendly").
- Relations move in play: landing on someone's world, trading, raiding,
  helping against a common enemy.
- A hive and an autonz power cannot be friendly, whatever is set.

### 6. Motivations

Each major power has a motivation that weights its director's choices.
One exists today (`leave`, for a rival colony). The set this direction
needs:

| Motivation | Behaviour | Natural for |
|---|---|---|
| Settle | builds a home, then outposts on resource worlds | human powers |
| Harvest | lands, takes, leaves; holds little | greys, some human powers |
| Spread | takes every world it can reach | hive, autonz |
| Search | goes where a lead points (specimens, wrecks, lore) | greys |
| Hold | fortifies what it has, expands little | old human powers, an ancient hive |
| Feud | puts one rival before everything else | any power with a grudge from its past |

A power's past can set its motivation: an ancient human power that lost a
war holds; one that was driven off a world feuds.

### 7. The gate network

- A galaxy has several gates (more on larger maps), each a site in space
  beside the world that holds its controls in a guarded vault. All start
  dark. This is today's gate, repeated.
- A lit gate connects to every other lit gate. A jump between gates costs
  little.
- Ordinary travel costs more than it does now, so a gate is worth
  fighting for.
- Major powers use lit gates too. A power that lights a gate near the
  player can arrive from across the galaxy.
- Who may pass through a gate someone else lit is open (see open
  questions): anyone, as today, or only who holds the controls world.
- "Leave the galaxy" and its ending go. So does a rival colony leaving.
- The builders are a mystery told in pieces: at vaults, in archives, and
  perhaps by a people who are what is left of them.

### 8. Aims

- A short list of **optional goals**, offered in play, taken or ignored:
  light a gate; befriend a people; outlast a rival; learn who built the
  gates; find a strategic resource of each kind; found an outpost.
- Completing one is recorded in Legends and play goes on.
- The run ends only when the player's people are gone.
- Much of the campaign objectives plan carries over as content for this
  list (the finds, conquest of one rival, outposts); its endings and its
  per-race win conditions do not.

### 9. History

The generator gains:

- **Living outcomes.** A people's story can end in "still here", which is
  what creates a minor faction.
- **Archetypes and culture traits** for the peoples it rolls.
- **A hive's origin** at its starting site.
- **A living power's past**, written from the pre-run step.
- **The gate builders**, as fragments.
- A share of worlds stays dead, as a setting (a quarter of sites are
  lifeless today).

## What is removed or repurposed

- The single exit gate, the Leave action, its end screen and the
  "Through the Gate" win: the gate becomes one of several; leaving goes.
- A rival colony's `leave` motivation: replaced by the set above.
- "Everyone arrives at the rim": true for new arrivals only.
- The campaign objectives plan as written: superseded by "Aims".
- The word "colonist" for the race (individuals may still be called
  colonists where they are).

Nothing in the pregenerated galaxy, the faction instances, the directors,
the playable races or the Star Map's sight and scanning is thrown away.

## Order of work

Each line is its own plan when its turn comes. Sizes are guesses.

| Step | What | Depends on | Size |
|---|---|---|---|
| 0 | **Content variety**, as already planned: biomes, worlds, wildlife, ruin styles. Add the native sprites (lizard people and others) to its survey. | nothing | as planned |
| 1 | **Reframe:** humans; the readme, guide and data names; major and minor defined; remove the exit ending (runs are simply endless). **Done** (see "As built"). | nothing | small |
| 2 | **Resource geography:** strategic resources, which worlds carry them, what needs them, finite deposits. | 0 for the world types | medium |
| 3 | **Minor factions, first kind:** one living people on its world with a keeper, a stance and trade. Archetypes and culture traits in the generator. | 0 for sprites | large |
| 4 | **Relations by nature:** pairwise stance, defaults per race, setup override, moves in play. | 3 for minors' stances | medium |
| 5 | **Powers with an age:** the abstract step run before day one, abstract conflict between powers, limits, the generated past, hive origins. | 4 | large |
| 6 | **Human outposts and living aboard:** a human player's presences on worlds they leave people on; the ship as a place to stay. | 2 | large |
| 7 | **The gate network:** several gates, lit gates linked, travel re-priced, powers using gates. **Done** 2026-11-29 without the re-pricing or step 5 (see [gate_network_plan.md](gate_network_plan.md)). | 5 | medium |
| 8 | **Motivations:** the director weighted by a power's aim; aims set by its past. | 5 | medium |
| 9 | **Aims:** the optional goals list. | 2, 3, 7 | small to medium |
| 10 | **More minor kinds:** human worlds with and without memory, mutants and the risen dead as peoples, the gate builders. | 3 | medium |
| later | **Lives:** individuals with personalities and wants of their own. **Done** 2026-11-29 for the player's humans (see [colonist_lives_plan.md](colonist_lives_plan.md)). | its own direction | large |

**Art for steps 3 and 10: native peoples** (drawn 2026-11-29, art only;
owner's direction: natives are outfits on the paper doll's bodies, with
new bodies for other species, so any people can wear any outfit). The
pieces are on the layer sheets of all four builds (`mid`, `slim`, `teen`,
`child` under `assets/entities/`), in columns the manifest
(`data/colonist_layers.json`) does not name yet:

| Sheet | Columns | Pieces, in order |
|---|---|---|
| `Body.png` | 5 to 9 | lizard green, lizard ochre, azure, furred, chitin |
| `Shirt.png` | 8 to 26 | hide tunic, scale mantle, robe, tooth harness, fur vest, quilted tabard, leaf mantle, shell plate, mail shirt, merchant coat, smock and apron, shirt and braces, waistcoat, greatcoat, jumpsuit top, hazard coat, flak vest, shimmer suit, shell cuirass |
| `Pants.png` | 6 to 17 | hide wrap, hide leggings, woven kilt, wrapped trousers, woven breeches, hose, long skirt, striped trousers, canvas trousers, jumpsuit legs, denim, shimmer leggings |
| `Shoes.png` | 6 to 15 | foot wraps, sandals, fur boots, hide boots, buckle shoes, hobnail boots, spats, rubber boots, trainers, mag boots |
| `Headwear.png` | 7 to 24 | crystal crown, bone mask, spore cap, hood, headwrap, circlet, horn crest, leaf cowl, iron cap, veil, flat cap, goggles, stovepipe, gas mask, steel helmet, headset, halo visor, bubble helm |

By tech level (`data/history/tech.json`), as a draft for outfit tables;
a piece can serve more than one level:

| Level | Shirts | Pants | Shoes | Headwear |
|---|---|---|---|---|
| primitive | hide tunic, tooth harness, fur vest, leaf mantle, shell plate, scale mantle | hide wrap, hide leggings, woven breeches | foot wraps, sandals, fur boots | crystal crown, bone mask, horn crest, leaf cowl, spore cap |
| medieval | robe, quilted tabard, mail shirt, merchant coat, smock and apron | woven kilt, wrapped trousers, hose, long skirt | hide boots, buckle shoes, sandals | hood, headwrap, circlet, iron cap, veil |
| industrial | shirt and braces, waistcoat, greatcoat, smock and apron | striped trousers, canvas trousers, long skirt | hobnail boots, spats | flat cap, goggles, stovepipe |
| atomic | jumpsuit top, hazard coat, flak vest | jumpsuit legs, denim | rubber boots, trainers | gas mask, steel helmet, headset |
| spacefaring | shimmer suit, shell cuirass, and the crew's clothes | shimmer leggings | mag boots | halo visor, bubble helm |

Notes for wiring:

- Every piece is generated from each build's own body outline
  (`scripts/art/natives.py`, then `scripts/art/lives_builds.py` for the
  young builds), so every outfit fits every body, human or not, and the
  existing crew clothes fit the new bodies too.
- **Adding the bodies to `Bodies` makes colonists roll them:** `RollLook`
  picks a body from the whole table. A species needs its own list of
  bodies (and no hair) before the manifest names these.
- The new bodies have no hair; give them `Hair` "". Crests, ears and
  antennae are part of the body and show above or through a hat.
- The hood, headwrap, veil, leaf cowl, iron cap and steel helmet cover
  the head and should set `HidesHair`.
- The robe, merchant coat, greatcoat and hazard coat are shirts that
  hang below the hips and cover the pants there.
- The tooth harness, sandals, circlet, goggles, halo visor and bubble
  helm are drawn over what is under them with no outline of their own.
- Body columns 5 to 9 held unused copies of a human body.
- The sheets are wider: `Shirt.png` 27 columns, `Pants.png` 18,
  `Shoes.png` 16, `Headwear.png` 25.
- The young builds are shrunk from `mid`, so their detail is coarse.

**Native dwellings, stalls and weapons** (drawn 2026-11-29, art only;
generator `scripts/art/native_gear.py`).

A new sheet, `assets/structures/native_props.png` (256x64, not in
`data/assets.json`), 32x32 sprites with colour baked in:

| Row | x = 0, 32, 64, 96, 128, 160, 192, 224 |
|---|---|
| y = 0, dwellings | rib shelter, reed dome, grown pod, stone roundhouse, timber cottage, brick house, prefab cabin, dome habitat |
| y = 32 | trade stall (mat and awning), trade stall (canopy), trade kiosk, standard, baskets, drying rack, well, banner |

The dwellings run from primitive to spacefaring left to right; the
three stalls are primitive, medieval, and industrial or atomic. Each
dwelling is one tile, so it is a marker for a home and not a building a
person walks into. The walk-in kind is the village and house scripts
with the wall styles of `content_variety_plan.md`.

Twelve weapons, each as a worn piece and an item icon in the same order:
stone spear, stone axe, bone club, short bow, iron sword, mace, crossbow,
halberd, musket, sabre, revolver, crystal staff.

- Worn: `Weapons.png` columns 17 to 28 on all four builds (the sheet is
  now 29 columns). One-handed and pole weapons are in the left hand, as
  the knife is; the crossbow and musket lie across the body, as the
  rifle does.
- Icons, 16x16 on `assets/items/items.png`: the first eight at
  (128 to 240, 112), the last four at (0 to 48, 128).
- A weapon is wired as the knife is: an item blueprint with a `Weapon`
  whose `Display` is a name under `Weapons` in the layer manifest.

**Tiles to build dwellings from** (drawn 2026-11-29, art only; generator
`scripts/art/native_tiles.py`). Dwellings are generated structures, so
this is the kit for them. A new sheet,
`assets/tilesets/tiles_native.png` (512x384, not in `data/assets.json`):

- **Walls,** six styles, each a 16-piece bitmask set (`autoTile` 2: N=1,
  S=2, W=4, E=8) like the rows of `tiles_ruins.png`. Style k is on row
  y = k * 32, piece m at x = m * 32:

  | k | Style | Look | Level |
  |---|---|---|---|
  | 0 | hide | hide over ribs, laced panels | primitive |
  | 1 | reed | bundled reeds, bound twice | primitive |
  | 2 | daub | plaster in a timber frame | medieval |
  | 3 | adobe | sun-dried mud brick | primitive, medieval |
  | 4 | grown | a violet cap on a pale stalk, lit spots | any; the alien one |
  | 5 | habitat | pale shell with a light line | spacefaring |

  Four later styles sit below the first floor row, same piece order:

  | y | Style | Look | Level |
  |---|---|---|---|
  | 224 | concrete | poured, board marks, tie holes | atomic |
  | 256 | prefab | green pressed panels on a frame | atomic |
  | 320 | brick | red running bond, stone coping, soot | industrial |
  | 352 | clapboard | pale lapped boards, shingle top | industrial |

- **Floors,** three variants each, floor k at x = k * 96 + v * 32,
  y = 192: 0 packed earth, 1 reed mat, 2 grown floor, 3 habitat floor,
  4 rushes strewn on earth. Four more at y = 288, three
  variants each: chequered lino at x = 0, concrete slab at x = 96
  (atomic), waxed floorboards at x = 192, red and black quarry tile at
  x = 288 (industrial).

On `assets/structures/native_props.png` (now 256x288), seven more rows
of 32x32 sprites:

| Row | x = 0, 32, 64, 96, 128, 160, 192, 224 |
|---|---|
| y = 64, doors (closed, open) | hide flap, hide flap open, reed screen, reed screen open, grown membrane, membrane open, habitat iris, iris open |
| y = 96 | sleeping furs, straw bed, cot, clay pots, chest, stool, low table, hearth |
| y = 128 | shelf, glow lamp, rug (flat, no outline), shrine, water jar, grown seat, cook pot, cradle |
| y = 160, habitat | sleep pod, float seat, console table, storage cell, dispenser, light column, plant bubble, display |
| y = 192, industrial | iron bed, cast stove, cupboard, table and lamp, chair, wardrobe, washstand, clock |
| y = 224, atomic | steel bed, fridge, television, sofa, kitchen table, cooker, floor lamp, radio set |
| y = 256, later doors (closed, open) | panel door, steel door (atomic), panelled door, shop door (industrial); each closed then open |

Doors wire like the others: the closed look in `Appearance`, the open
one in `Door.OpenedSpriteX/Y`. The eight one-tile dwelling sprites on row
y = 0 of this sheet are now spare; they could mark a settlement on a map
or be dropped.

**Native armour** (generator `scripts/art/native_armour.py`): six sets,
each a head, torso, legs and feet piece, in columns 11 to 16 of
`Armor_Head.png`, `Armor_Torso.png`, `Armor_Legs.png` and
`Armor_Feet.png` on all four builds (each sheet is now 17 columns):
bone, shell, studded leather, iron plate, cuirassier, crystal. One item
icon per set, 16x16 on `assets/items/items.png` at (64 to 144, 128), in
that order. An armour set is wired as the others are: a name under
`Armour` in the layer manifest and an item per slot.


**Art for step 9** (drawn 2026-11-29, art only, in no blueprint). The
finds carried over from `campaign_objectives_plan.md`: `black_box` at
(96, 112) and `specimen_sample` at (112, 112) on `assets/items/items.png`
(`SpriteSize` 16, white tint); the relic is the `carved_idol` already in
the game. The Outpost Beacon, 32x32 on
`assets/structures/colony_structures.png`: lit (128, 320), dark
(160, 320). Generator: `scripts/art/aims.py` (local).

Steps 0 to 2 change little structurally and can start now. Step 3 is the
first that makes the galaxy feel alive and is the best early test of the
whole direction: if one living people on one world is interesting to
meet, the rest follows.

## Open questions

1. **Who may use a lit gate:** anyone (as today), or only whoever holds
   its controls world?
2. **How many gates** per size, and how many strategic resources (three or
   four)?
3. **Can a minor faction be wiped out for good**, and does the player
   doing it carry a cost with other peoples?
4. **Do human powers recognise the player as kin**, and does that change
   anything by default?
5. **What an outpost needs to count**, and how many is "a handful".
6. **Whether the player can lose a home world and carry on** from the ship
   or an outpost.
7. **How much of an ancient power's past the player can read** on day one,
   and how much must be found.
8. **Whether the hive and autonz remain playable as they are**, spreading
   over many worlds, in a galaxy that now has peoples to consume.
9. **What trade is made of:** barter of goods only, or a currency.
10. **Whether groups stay on the setup screen** once relations follow from
    nature.

## Riskiest assumptions

- **The colony on the ground stays the heart of the game.** Major powers,
  minor peoples, strategic resources and a travel network are the outline
  of a 4X. Each piece should create reasons to land somewhere and live
  there, not move play up to the map.
- **A keeper is enough to make a people interesting.** Minor factions
  without a director must still feel alive when visited. This is why step
  3 comes early.
- **The abstract step can write a believable past.** It was built to pace
  rivals, not to tell history, and it has no conflict between powers yet.
- **Outposts do not need to stay loaded.** The whole footprint choice
  rests on a human presence running abstractly as a hive player's worlds
  do.
- **Bleak survives company.** A galaxy with people in it is less lonely.
  The tone has to come from scarcity, from peoples in decline, and from
  the fact that every race here got here by using something up.
- **Endless play has enough to aim at** before individuals have lives of
  their own. The optional goals carry that until then.

## As built

### Step 1: the reframe (built 2026-11-27, branch `claude/reframe-ab924a`)

- **Humans.** The `colony` doctrine is named "Humans" (singular "human")
  and its rival view "Human Expedition" (singular "human expedition"), so
  the Race row, the rival rows, the Factions tab, Star Map tags and ship
  panels, alerts and Legends lines read so. The inspector's and the
  Encyclopedia's faction line say "humans" and "human expedition"
  (`factionWord`). The colony gained a `race` block holding only a blurb for
  the Race row, and a human run opens with a line of premise (draft). Keys,
  ids, save fields, file names and Go identifiers are unchanged; no save
  version bump. Individuals are still colonists, a settlement a colony.
- **No exit ending.** Leave the Galaxy, `gate.leave_fuel`, `CanLeave`,
  `LeaveGalaxy`, `Campaign.Won`, the "Through the Gate" end screen and its
  `gate_left` Legends event are gone; `CampaignEndState` is a loss screen
  only. The rival colony's `leave` objective and everything that flew it
  (`gateMove`, `routeHop`, `exploreTarget`, `stepGateShip`,
  `leaveThroughGate`, `orderGateRepairs`, `Faction.GateKnown`,
  `Fleet.GateWork`, `Fleet.ExploreTo`, `DoctrineGate`) are gone: a human
  expedition flies by its expedition table again. `Doctrine.Objective`
  stays, unread, as the hook for step 8.
- **The gate stays** as a place with its controls world and vault, and the
  vault can still be fought through and the gate lit (`GateOn`, the alert,
  the `gate_switched_on` line). A lit gate does nothing: its text says it
  "leads nowhere the ship can follow yet" (draft). The vault's guards and
  loot are as they were.
- **Major and minor** are defined in `docs/developer/factions.md` and the
  player guide's `factions.md`; docs only.
- **What moved.** `history-dump -factions N` for N = 2, 3 and 4 (the human
  expedition is seeded from the second rival on): the human ship stays in
  the galaxy instead of leaving through the gate (before, it was gone by
  about day 50 to 90 on some seeds), lands less often (fewer faction
  events) and so is listed at day 100 where it was not; and once, for N = 4
  seed 1, a grey freighter picked a different site because the human ship
  held one of its candidates. No hive, autonz or grey population moved, and
  N = 0 and 1 did not change at all. No golden test moved.
