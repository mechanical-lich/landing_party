# Civilizations and settlements plan

Status: plan, first decisions settled (see Decisions), not built. Written
2026-12-01 against dev at 4870f27. It gives a plan to steps 3, 4, 5, 8
and 10 of `simulation_direction.md` ("minor factions", "relations by
nature", "powers with an age", "motivations"), as the owner now describes
them.

## Goal

(Owner, 2026-12-01.)

- **Civilizations and small settlements are generated and run
  themselves.**
- They look their **tech level**, from the sprites already drawn.
- They have **relationships with each other**, good or bad, which shape
  how they deal with each other.
- Each has a **default temperament**. The player's colonies and colonists
  count toward its relationship with the player.
- A good relationship can mean **trade**, or even **taking the
  civilization over**. Taking one over **by force** may be possible with
  the resources.
- They **grow and harvest** resources, **trade** with each other and go
  to **war** with each other.

## What exists today

- **Factions as instances** in the campaign: each has a doctrine, a home,
  presences on worlds and a daily step that makes it grow, research,
  spread and leave ruins while the player is away. A presence is built on
  its level when the player lands.
- **Rival human colonies** run by the settlement director: one colony
  that builds, mines, crafts and researches. Its only aim was to leave.
- **Relations are a group number:** same group friendly, otherwise
  hostile, with a stance toward the player. Nothing is pairwise, and
  nothing moves with what is done. Rivals ignore each other off screen.
- **No trade.** The Star Map draws "trade route" lines for the ship's own
  repeated trips; nothing is exchanged with anyone.
- **Every other people is dead.** The history generator gives worlds a
  past, a tech level (`data/history/tech.json`: primitive, medieval,
  industrial, atomic, spacefaring) and ruins.
- **Art drawn and not wired** (`simulation_direction.md`, "Art for steps
  3 and 10"):
  - five native bodies (two lizard, azure, furred, chitin) on the paper
    doll, and outfits for all five tech levels that fit any body;
  - eight dwellings from rib shelter to dome habitat, three trade stalls,
    a well, banners and racks (`native_props.png`);
  - twelve weapons from stone spear to revolver;
  - native tiles (`tiles_native.png`).
- **Things a living people can stand on:** village and house scripts,
  colonist lives (jobs, the day, mood, ties), farming stage 1, the
  planned materials chains, and background simulation of staffed worlds.
- **The direction already says** a minor people has trust, temper,
  memory and wealth, a keeper that feeds and guards it, a stance, barter
  and a fate.

## Design

### 1. Two sizes of the same thing

| | Settlement | Civilization |
|---|---|---|
| Size | one place on one world | several settlements, one or more worlds |
| Runs by | a keeper: feeds itself, keeps its numbers, guards its ground | the keeper in each place, plus a ruler's step that decides growth, trade and war |
| Spreads | no | founds new settlements; a spacefaring one reaches other worlds |
| Examples | a village of lizard people; a human town that forgot its ship | a medieval kingdom on one world; a star-age human power |

A settlement belongs to a civilization or stands alone. A civilization
that loses all but one settlement is a settlement again.

### 2. Generated

Rolled per galaxy from the seed, in number by galaxy size. Each gets:

- **A people:** humans, or one of the five native bodies (decision 1).
- **A tech level,** which sets its look: outfits, dwellings, weapons and
  stall, from the drawn sets. It also sets what it can make, how it
  fights and whether it leaves its world. It is fixed for the run
  (decision 2); its past can say it rose or fell.
- **A way of living** (archetype): farmers, herders, miners, traders,
  raiders, and so on. It sets what the settlement grows or harvests and
  what its sites are.
- **A temperament:** trust (how it takes a stranger) and temper (how
  readily it fights). These set its default relationship with everyone.
- **Wealth:** what it has in plenty and what it wants.
- **A past,** written into Legends: founding, growth, old friendships and
  grudges with its neighbours.
- Names for itself, its places and its leaders.

### 3. Living on their own

- **Off screen,** each settlement steps once a day in the campaign, as
  faction presences do: people are born and die, food and goods are
  grown, harvested and used, stock rises and falls. A bad year shrinks
  it.
- **On screen,** it is built on its level when the player arrives and
  runs by the keeper: people farm, harvest, haul, guard and keep a day.
- **Grow and harvest:** what it produces follows its way of living and
  its world. Farming (`farming_plan.md`) and materials
  (`materials_plan.md`) give it real things to produce.
- **A civilization's ruler step,** also daily: found a settlement when
  there is room and surplus, send trade, raise fighters, start or end a
  war. Weighted by temperament and by a motivation (`simulation_direction.md`,
  "Motivations": settle, hold, feud, harvest).
- **Limits,** so an old civilization has not filled the galaxy before the
  player lands.

### 4. Relationships

- **Pairwise and numbered:** every pair of peoples (and the player with
  each) has a relationship from hostile to allied, shown as a band:
  hostile, wary, neutral, friendly, allied.
- **Defaults from temperament:** a trusting people starts friendly to
  strangers, a wary one neutral, a fierce one hostile. The hive, the
  autonz and the greys keep their fixed natures and cannot be befriended.
- **It moves with what happens,** and Legends records the turning points:
  - trade and gifts raise it;
  - trespass, theft, harvesting their ground and killing lower it;
  - help against an enemy raises it; friendship with their enemy lowers
    it.
- **The player's colonies and colonists count.** What any of the
  player's people do is done by the player: a colonist who kills one of
  theirs, a colony founded on their world, a debt paid. A colony's
  nearness, size and behaviour weigh on it every day.
- **Relationships between peoples matter to the player:** two friendly
  neighbours trade and defend each other; two enemies raid, and each asks
  the player to choose.

### 5. Between themselves

- **Trade:** friendly peoples in reach exchange what each has in plenty
  for what each lacks. It raises both stocks and their relationship. On a
  world it is caravans between settlements; between worlds it needs a
  spacefaring partner.
- **War:** hostile peoples in reach fight. Off screen a war is a series
  of raids and battles resolved from each side's fighters, tech level and
  stock, with outcomes: plunder, tribute, a settlement taken, a
  settlement razed (which leaves a ruin and a Legends line).
- **Peace:** wars end by exhaustion, tribute or a common enemy.
- **Seen by the player:** a battle on the world the player is on is
  fought on the level. Elsewhere it is news.

### 6. The player and a people

- **Trade:** barter at their stall when the relationship allows, for
  goods and for what they know (places, lore, where a resource lies).
- **Favour:** gifts, help against raiders, work done for them.
- **Trespass:** landing uninvited, digging and harvesting on their
  ground.
- **Taking over, by good relations:** an allied people can join the
  player (decision 3).
- **Taking over, by force:** a people can be conquered, either by landing
  and fighting it, or by committing fighters and supplies and having it
  resolved off screen as the peoples' own wars are (decision 4). Force
  costs relationship with their friends and gains it with their enemies.
- **What a taken-over settlement is:** one of the player's places that
  keeps running itself, as an outpost would (`simulation_direction.md`,
  "The player's footprint"). The player sets its priorities, takes a
  share of what it makes and can draw on its people. Its people keep
  their tech level and look.

### 7. What else changes

- **The Star Map** shows who lives where and the relationship with each.
  A new screen lists peoples, their temperament and how they stand with
  the player and with each other.
- **Legends** gains living history: wars, treaties, foundings and falls.
- **The hive, the autonz and the greys** meet these peoples too: a hive
  consumes a village; the greys take specimens. The direction's "a fate"
  for each people.
- **The history generator's dead peoples** stay. Some worlds are alive,
  others are ruins of the same kinds of people.
- **Saves** break.

## Stages

1. **One living settlement:** generated with a people, a tech level and a
   look; built on its world; a keeper that feeds and guards it; a
   relationship with the player from its temperament; barter at its
   stall. (Direction step 3.)
2. **Relationships:** pairwise numbers, defaults, the player's deeds and
   colonies counting, the peoples screen. (Direction step 4.)
3. **Growing and harvesting, off screen and on:** the daily step, stock,
   ways of living, good and bad years.
4. **Civilizations:** several settlements, the ruler step, founding new
   ones, motivations.
5. **Trade and war between peoples,** and Legends for them.
6. **Taking over:** by good relations, then by force.
7. **A generated past and more kinds of people.** (Direction steps 5
   and 10.)

## Decisions (owner, 2026-12-01)

1. **Peoples are humans and natives:** human worlds and the five native
   bodies. Mutants and the risen dead come later as their own stage.
2. **A people's tech level is fixed in a run.**
3. **A people that joins the player becomes the player's, and keeps
   running itself:** the player sets priorities, takes a share and can
   draw on its people.
4. **A takeover by force can be fought either way:** on the ground by the
   player's people, or off screen from fighters and supplies committed.
5. **Every member of a people has a full life,** as colonists do:
   traits, mood, ties and family. This is the heaviest choice in the plan
   to simulate; see "Open for the build".
6. **Spacefaring civilizations have ships,** on the fleet rules rivals
   already use: they travel, found settlements, trade and fight, and can
   be met in space.
7. **A galaxy holds a few peoples and most worlds are empty:** roughly
   one world in six to eight is lived on, by galaxy size.
8. **The player's own places trade only by the player's order:** the
   player sets each route, what goes from where to where.

## Open for the build

- **Full lives off screen** (decision 5): a galaxy's peoples are far more
  individuals than one crew. Lives today run on a loaded level; a people
  nobody is visiting needs a cheap daily form (births, deaths, pairings
  and a few remembered ties) that turns back into full lives when the
  player lands, without the people changing identity between visits.
- How big a settlement is in people, at each tech level.
- What each tech level can make and how it fights against the player's
  weapons.
- The relationship numbers: how much each deed moves it and where the
  bands sit.
- Art beyond what was drawn: see "Art".

## Art

Drawn 2026-12-01, art only (none of it registered or named in data).

> **Note, 2026-12-23:** the ship hulls under "Ships for star-age peoples"
> are wired since, for wrecks and derelicts (`derelicts_corruption_plan.md`,
> stage 1). The leaders' clothes and the caravans are not.

**Leaders:** one robe and one headpiece per tech level, on the paper
doll's sheets for all four builds, after the native pieces
(`simulation_direction.md`, "Art for steps 3 and 10"):

| Level | `Shirt.png` column | `Headwear.png` column |
|---|---|---|
| primitive | 27 elder mantle | 25 antler crown |
| medieval | 28 royal robe | 26 royal crown |
| industrial | 29 dress coat | 27 cocked hat |
| atomic | 30 dress uniform | 28 peaked cap |
| spacefaring | 31 regent shell | 29 tall halo |

The royal robe and regent shell hang to the ankle and cover the pants.

**Caravans:**
- A pack beast, `assets/entities/caravan_32x48.png` (128x48): laden at
  (0, 0), bare at (64, 0), each 32x48 with its second frame beside it.
- On `assets/structures/native_props.png`, row y = 288, 32x32, x = 0 to
  224: handcart, wagon, goods bundle, caravan awning, pack saddle, trade
  chest, water skins, signal horn.

**Ships for star-age peoples:** seven hull styles, each with walls and
floors, on `assets/tilesets/tiles_ships.png` and
`tiles_ship_floors.png` (`content_variety_plan.md`, "Ship hulls, clean
and corrupted"). A people's ship can take a style: liner, warship,
freighter, science, scrap.

**Not drawn:** a ship as one sprite for the Star Map (the map is drawn
procedurally); a throne or seat of rule.

## Out of scope

- Diplomacy screens with treaties and terms beyond the relationship
  bands.
- Religion, ideology and internal politics of a people.
- The hive, the autonz and the greys becoming negotiable.
