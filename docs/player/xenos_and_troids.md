# Xenos

Xenos look like plants that walk. They grow out of seed pods, carpet the
ground round their nest in lichen, and fling seeds at other worlds. This
page starts with what your expedition can see of them. The second half is a
spoiler.

(Older nests were insects, the crawling xenos and the flying troids. A
troid outbreak still names its world for them, but what lives there now is
the same plant brood: see "Wild xenos" below.)

See [Factions](factions.md) for how factions in general spread, show on the
Star Map and turn hostile.

---

## What you see

### On the Star Map

A world with a nest gets a diamond badge in the nest's colour, one pip per
stage. Its info panel is tagged by what lives there and how big it has
grown, and the Destinations list notes it in brackets:

| Stage | Tag | Destinations note |
|---|---|---|
| A brood: a few bodies round one great plant | `XENO BROOD` | `[xeno brood]` |
| A nest: a lichen clearing walled in green | `XENO NEST` | `[xeno nest]` |
| A great nest: a wide lichen hall with a crystal spire | `XENO GREAT NEST` | `[xeno great nest]` |

The first time your ship is in orbit of the world you get an alert:
"Xenos presence detected on Rust Tangle."

### Seeds between worlds

A great nest fires **seeds** at other worlds. A seed in flight is drawn on
the Star Map with a dashed line to its target, and the target's info panel
says `XENO SEED INBOUND · 12 DAYS`. Seeds are slow: about two days for
every point of fuel the jump would cost your ship. When one lands it roots
a new brood there, or joins a nest already on that world.

You see a seed when the nest that fired it is one you know, when a scan
covers it, or when it comes within your scanner's range.

A nest fires only when it is big for its world, and at most every 50 days
(less with more rival factions). A nest on a small or crowded world fires
far less often. A nest whose Seed Spire has been destroyed cannot fire
until it regrows, 50 days later.

### On the ground

A nest sits well away from your landing zone. Expect:

- **Lichen**, a floor that spreads out from the nest. Xenos move faster on
  it; everyone else, your colonists included, moves slower.
- **The Mother Plant** at the centre: a tall glowing plant that never
  moves, spits at anything that comes near, and keeps budding new
  **Crawlers** beside it.
- **Pods**: green seed pods on the lichen. Something inside is changing
  shape; a cracked pod is close to opening.
- **Biomass Pools**, a **Grafting Bed**, **Xeno Nodes** (knots of roots),
  and in a great nest a pink crystal **Seed Spire**.
- **Thornwalls**: walls of thorny stems in a ring round the Mother Plant.
  They heal, and a cut-down wall grows back from its stump.
- **Lichen Blooms**, soft growths that drop biomass when cut down.
- Its bodies, each with its own shape: **Crawlers** (small, low), **Viners**
  and **Slashers** (workers), **Scythes** (tall and quick), **Xeno Guards**
  (many-armed fighters), **Spitters** and **Lobbers** (slow, rooted to a
  spot, shooting from range).

### When they come for you

A nest is hostile from the start. Its Scythes patrol a wide ring round the
nest. Once one comes within 8 tiles of a colonist or a storage container of
yours, the nest knows where you are and starts **raiding** with its Scythes
and Guards. Guards round the centre attack anything hostile that comes
within about 12 tiles; the Spitters, Lobbers and the Mother Plant shoot
whatever comes within their reach.

When food runs short, the nest hunts other creatures for it.

### Fighting a nest

- **Kill all of its bodies** and the nest is wiped out. Legends records it.
- **Kill the Mother Plant** and no more Crawlers come. The nest lives on
  while it has bodies, and in time may grow a new one.
- **Break its pods**: whatever was growing inside dies with it.
- **Destroy the Seed Spire** to stop it firing seeds. It regrows 50 days
  later.
- **Cut off its food.** A nest eats biomass, and a nest on a world that
  cannot feed it shrinks. Radiation and plague worlds are hard on it.

A nest that dies out on its own leaves a **husk**: an empty nest with split
pods. See [Dangers, Ruins and Relics](dangers_and_ruins.md#what-factions-leave-behind).

### Wild xenos

Some worlds' own stories (a xeno infestation, a troid outbreak) spawn
**wild** xenos: pods that open on Crawlers, which grow into **Wild
Scythes** and **Wild Xeno Guards**, or on a troid world into **Wild
Spitters** and **Wild Lobbers** that shoot from range. Wild ones grow and
hunt on their own; a nest's bodies work, guard and raid.

---

> ## Spoilers below
>
> The rest of this page says what the xenos really are, and names every
> body by its true name. The game does not tell you this. Stop here if you
> would rather find out by playing.

---

## The hive

Xenos are one organism, the **hive**, in many bodies. It got loose
somewhere, is carried from world to world as seed, and eats each world's
life. It never talks.

A hive grows through three stages:

| Stage | Shown as | Reached at | Stands on its world |
|---|---|---|---|
| Brood | brood | the start | its Mother Plant on a patch of lichen |
| Nest | nest | 6 bodies, or 30% of what its world can feed | the Grafting Bed, 8 Thornwalls |
| Hive | great nest | 12 bodies, or 60% of what its world can feed | the bed, the Seed Spire, 16 Thornwalls |

A world feeds more of them when it is rich in biomass or already
infested, and fewer on moons, asteroid fields and radioactive worlds.

### How a hive works

- **Biomass** is its only resource: its bodies eat it, pods are fed it,
  and the Mother Plant spends it on Crawlers. Viners forage flora and
  blooms, hunt, and carry biomass to the pools; every kill feeds it too.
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

### Units

| Unit | What it does | Matures into | Pod's feed | Unlocked by |
|---|---|---|---|---|
| Crawler | the Mother Plant's buds; defends itself | Viner, Spitter | — | start |
| Viner | lays lichen, forages, hauls, feeds pods, grafts | Slasher, Scythe | 2 | start |
| Slasher | everything a Viner does, a tenth better, and builds | Hive Guard | 4 | start |
| Hive Guard | a durable fighter; guards and raids | — | 6 | Guard Graft |
| Scythe | fast, hard-hitting and fragile; patrols and raids | — | 5 | Scythe Graft |
| Spitter | slow, shoots from range 6 | Lobber | 4 | Spitter Graft |
| Lobber | slower, shoots harder from range 9 | Mother Plant | 8 | Lobber Graft |
| Mother Plant | buds Crawlers; never moves; shoots from range 9 | — | 20 | a first one any time; a second needs Mother Graft |

### Structures

| Structure | What it is for | Biomass |
|---|---|---|
| Biomass Pool | holds the hive's biomass | 2 |
| Hive Node (seen as a Xeno Node) | +10 to the cap | 10 |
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

### The Spire's reach

The Seed Spire's range starts at 25, in the same units as the Star Map's
fuel cost, and grows to 40 with Seed Reach I and 60 with Seed Reach II.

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

The HUD shows your **biomass**, your **brood** (bodies on this world) and
its **cap**. Your people are the **Brood**; the research screen is
**Evolve**; the crew panel groups them by type.

**Maturing a body:** click it. The unit panel lists what it can mature
into, with each pod's biomass (one it cannot grow into yet says what it
needs). Pick one, then click lichen where the pod should root. Workers feed
the pod on their own. A Mother Plant's panel shows its brood against the
cap, its nodes, and whether it is budding, at the cap, or waiting for
biomass. The **Cancel** order on a pod lets the body back out as it was,
and drops any biomass it had been fed.

The Orders menu has:

| Order | What it does |
|---|---|
| Dig | as for the colony |
| Forage | drag to forage flora and break deposits |
| Store, Drop, Cancel | as for the colony (Cancel also opens a pod) |
| Attack | order your brood to attack a target |
| Lay Lichen | click ground to have a Viner lay lichen there |
| Post Guard | click ground to post the nearest idle guard, Spitter or Lobber there |
| Take Over | open the This World panel: choose what you run on this world yourself |

The Hive build menu has the Biomass Pool, Xeno Node, Grafting Bed, Seed
Spire and Thornwall. Click the Grafting Bed to graft.

### The director, and taking over

On every world you hold, the director runs the hive as a rival's nest is
run, and your orders join its queue. To take work off it, choose **Take
Over** in the Orders menu on any world you hold (or click a Xeno Node). It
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

Holding **six worlds** at once is a milestone ("The Swarm Spreads"): an
alert and a Legends entry, and the run goes on. You lose when
no nest and no seed in flight is left anywhere ("The Brood Is Gone"). If a
world loses five or more of its brood in a day, Legends records it.

When a rival colony first sees your brood, you get the alert "Your brood
have been seen on Ember Pit. They are hostile now."

Wild xenos are not part of your brood; they hunt your Viners and your
guards fight them. A rival hive is hostile to yours.
