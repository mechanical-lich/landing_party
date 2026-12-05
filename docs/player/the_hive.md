# The Hive

The hive is a weed: an aggressive plant that spreads from world to world by
flinging its seeds. Its bodies look like plants that walk. They grow out of
seed pods, carpet the ground round their Mother Plant in lichen, and eat
whatever lives on the world. It never talks.

See [Factions](factions.md) for how factions in general spread, show on the
Star Map and turn hostile.

---

## On the Star Map

A world the hive holds gets a diamond badge in its colour, one pip per
stage. Its info panel is tagged with the hive and its stage, and the
Destinations list notes it in brackets:

| Stage | Reached at | Tag | Destinations note | Stands on its world |
|---|---|---|---|---|
| Seedling | the start | `HIVE SEEDLING` | `[hive seedling]` | its Mother Plant on a patch of lichen |
| Thicket | 6 bodies, or 30% of what its world can feed | `HIVE THICKET` | `[hive thicket]` | the Grafting Bed, 8 Thornwalls |
| Overgrowth | 12 bodies, or 60% of what its world can feed | `HIVE OVERGROWTH` | `[hive overgrowth]` | the bed, the Seed Spire, 16 Thornwalls |

(Stage names are drafts.) A world feeds more of them when it is rich in
biomass or already overgrown, and fewer on moons, asteroid fields and
radioactive worlds. A second or third hive in one campaign is numbered
("Hive 2").

The first time your ship is in orbit of the world you get an alert: "Hive
presence detected on Rust Tangle."

### Seeds between worlds

A full-grown hive fires **seeds** at other worlds from its Seed Spire. A
seed in flight is drawn on the Star Map with a dashed line to its target,
and the target's info panel says `HIVE SEED INBOUND · 12 DAYS`. Seeds are
slow: about two days for every point of fuel the jump would cost your ship.
When one lands it roots a new hive there, or joins one already on that
world.

You see a seed when the hive that fired it is one you know, when a scan
covers it, or when it comes within your scanner's range.

A hive fires only when it is big for its world, and at most every 50 days
(less with more rival factions). A hive on a small or crowded world fires
far less often. One whose Seed Spire has been destroyed cannot fire until it
regrows, 50 days later. The Spire's range starts at 25, in the same units as
the Star Map's fuel cost, and grows to 40 with Seed Reach I and 60 with Seed
Reach II.

## On the ground

A hive sits well away from your landing zone. Expect:

- **Lichen**, a floor that spreads out from the centre. The hive's bodies
  move faster on it; everyone else, your colonists included, moves slower.
- **The Mother Plant** at the centre: a tall glowing plant that never
  moves, spits at anything that comes near, and keeps budding new
  **Crawlers** beside it.
- **Pods**: green seed pods on the lichen. A body inside is changing
  shape; a cracked pod is close to opening.
- **Biomass Pools**, a **Grafting Bed**, **Hive Nodes** (knots of roots),
  and in a full-grown hive a pink crystal **Seed Spire**.
- **Thornwalls**: walls of thorny stems in a ring round the Mother Plant.
  They heal, and a cut-down wall grows back from its stump.
- **Lichen Blooms**, soft growths that drop biomass when cut down.
- Its bodies (below).

### Units

| Unit | What it does | Matures into | Pod's feed | Unlocked by |
|---|---|---|---|---|
| Crawler | the Mother Plant's buds; small and low; defends itself | Viner, Spitter | — | start |
| Viner | lays lichen, forages, hauls, feeds pods, grafts | Slasher, Scythe | 2 | start |
| Slasher | everything a Viner does, a tenth better, and builds | Hive Guard | 4 | start |
| Hive Guard | a durable many-armed fighter; guards and raids | — | 6 | Guard Graft |
| Scythe | tall, fast, hard-hitting and fragile; patrols and raids | — | 5 | Scythe Graft |
| Spitter | slow, shoots from range 6 | Lobber | 4 | Spitter Graft |
| Lobber | slower, shoots harder from range 9 | Mother Plant | 8 | Lobber Graft |
| Mother Plant | buds Crawlers; never moves; shoots from range 9 | — | 20 | a first one any time; a second needs Mother Graft |

### How a hive works

- **Biomass** is its only resource: its bodies eat it, pods are fed it,
  and the Mother Plant spends it on Crawlers. Viners forage flora, trees
  and blooms, hunt, and carry what they gather to the pools, which take
  wood, fruit, fibre, resin and hide in as biomass, unit for unit; every
  kill feeds it too.
- **The Mother Plant** buds a Crawler every 250 ticks for 1 biomass while
  the hive is under its **cap**: 10 bodies, plus 10 for every Hive Node,
  never more than its world can feed.
- **Maturing.** A body grows into something else by going into a pod: it
  walks to a spot on the lichen and roots there, workers carry the pod its
  biomass, and after a while it opens on the new body. That is how the
  slow ones (Spitters, Lobbers) get placed where they are wanted, and how
  a new Mother Plant is grown.
- **Lichen** is laid by Viners and Slashers outward from the centre; every
  structure and every pod stands on it.

### Structures

| Structure | What it is for | Biomass |
|---|---|---|
| Biomass Pool | holds the hive's biomass | 2 |
| Hive Node | +10 to the cap | 10 |
| Grafting Bed | where grafts are researched | 12 |
| Seed Spire | fires seeds at other worlds | 20 |
| Thornwall | a wall that heals and grows back (Thornwalls graft) | 3 |

All of them stand only on lichen.

### The graft tree

Twenty grafts, researched at the Grafting Bed for biomass: the unit
grafts (Guard, Scythe, Spitter, Lobber, Mother), Seed Reach I and II,
Lichen Flow and Surge, Thornwalls, and upgrades for each body (Viner
Vigour, Guard Bark, Scythe Thorns, Slasher Sinew, Spitter Acid, Lobber
Sap). All names are drafts.

### When they come for you

A hive is hostile from the start. Its Scythes patrol a wide ring round the
centre. Once one comes within 8 tiles of a colonist or a storage container
of yours, the hive knows where you are and starts **raiding** with its
Scythes and Guards ("The hive on Rust Tangle is sending its creatures at
your colony."). Guards round the centre attack anything hostile that comes
within about 12 tiles; the Spitters, Lobbers and the Mother Plant shoot
whatever comes within their reach.

When food runs short, the hive hunts other creatures for it.

### Fighting a hive

- **Kill all of its bodies** and the hive is cleared from that world.
  Legends records it.
- **Kill the Mother Plant** and no more Crawlers come. The hive lives on
  while it has bodies, and in time may grow a new one.
- **Break its pods**: whatever was growing inside dies with it.
- **Destroy the Seed Spire** to stop it firing seeds. It regrows 50 days
  later.
- **Cut off its food.** A hive eats biomass, and one on a world that
  cannot feed it shrinks. Radiation and plague worlds are hard on it.

A hive that dies out on its own leaves **dead growth**: grey ground, dry
stems and dead pods. So does a world a hive overgrew long ago. See
[Dangers, Ruins and Relics](dangers_and_ruins.md#what-factions-leave-behind).

## Wild hives

Two kinds of world story put a **wild** hive on a world: a wild Mother
Plant on its own patch of lichen, well away from your landing. It has no
mind behind it: it does not graft, build, raid on purpose, fire seeds or
spread its lichen. It buds a Crawler every so often while fewer than eight
of its creatures are alive, and its Crawlers grow up on their own. Kill the
Mother Plant to win the fight: nothing more grows after that, though what
is already out there stays to be mopped up.

- **Wild Hive: Hunters** (names are drafts). The Crawlers grow into **Wild
  Scythes** and then **Wild Hive Guards** that roam the land round the
  plant. After a few minutes the Guards start coming for your landing.
- **Wild Hive: Thicket.** The Crawlers stay by the plant and grow into
  **Wild Spitters** and **Wild Lobbers** that never leave it and shoot
  whatever comes in range. It will not come to you: you have to go in.

A wild hive's creatures belong to no hive's director; a hive that
shares their world counts as one organism with them, and you clear the
world when its bodies and the wild Mother Plant are dead.

---

## Playing the hive

Pick **Hive** in the Race row of New Expedition. A hive run has **no ship**:
no hold, no fuel, no beaming, no quests and no tutorial.

### The start

You begin with a Mother Plant on your landing point, four Viners, two
Crawlers and 30 biomass. The game opens viewing them.

### Viewing and ordering

Use **View** on the Star Map to open a world. On a world you hold you have
the cursor; on a world within your Spire's reach you can only look, as from
orbit.

The HUD shows your **biomass**, your bodies on this world and their
**cap**. Your people are your **Plants**; the research screen is
**Evolve**; the crew panel groups them by type.

**Maturing a body:** click it. The unit panel lists what it can mature
into, with each pod's biomass (one it cannot grow into yet says what it
needs). Pick one, then click lichen where the pod should root. Workers feed
the pod on their own. A Mother Plant's panel shows your plants against the
cap, its nodes, and whether it is budding, at the cap, or waiting for
biomass. The **Cancel** order on a pod lets the body back out as it was,
and drops any biomass it had been fed.

The Orders menu has:

| Order | What it does |
|---|---|
| Dig | as for the colony |
| Forage | drag to forage flora and break deposits |
| Store, Drop, Cancel | as for the colony (Cancel also opens a pod) |
| Attack | order your plants to attack a target |
| Lay Lichen | click ground to have a Viner lay lichen there |
| Post Guard | click ground to post the nearest idle guard, Spitter or Lobber there |
| Take Over | open the This World panel: choose what you run on this world yourself |

The Hive build menu has the Biomass Pool, Hive Node, Grafting Bed, Seed
Spire and Thornwall. Click the Grafting Bed to graft.

### The director, and taking over

On every world you hold, the director runs the hive as a rival hive is
run, and your orders join its queue. To take work off it, choose **Take
Over** in the Orders menu on any world you hold (or click a Hive Node). It
opens the **This World** panel:

- **I run this world** takes everything over.
- Or tick only the parts you want: **I choose what matures**, **I send the
  foragers**, **I lay the lichen**, **I place the structures**, **I choose
  the grafts**, **I post the guards and the spitters**, **I send the
  scythes**, **I dig for the lichen**, **I order the raids**, **I load the
  Spire**.

Pods are fed whatever you take over. Leaving a world hands everything back
to the director.

Worlds you are not viewing grow, mature and graft on their own. Each world
has its own grafts; a seed carries its parent world's.

### Spreading

Click the **Seed Spire** to open its panel. It shows whether the Spire is
ready and the worlds in reach.

1. Pick a world from the list and click **Aim at this world**.
2. When the Spire is ready, three of your bodies (Crawlers first) walk to
   it and are fired off as a seed. With **I load the Spire** ticked, click
   **Load the Spire** to send them yourself.

The Spire never fires unaimed, and the director never picks a world for
you. A shot uses up the aim. A seed that lands roots a new Mother Plant.

### Milestone and losing

Holding **six worlds** at once is a milestone ("The Hive Spreads"): an
alert and a Legends entry, and the run goes on. You lose when no plant is
left rooted and no seed is in flight anywhere ("The Hive Is Gone"). If a
world loses five or more of your plants in a day, Legends records it.

When a human expedition first sees your plants, you get the alert "Your plants
have been seen on Ember Pit. They are hostile now."

A wild hive is not part of yours; its creatures hunt your Viners and your
guards fight them. A rival hive is hostile to yours.
