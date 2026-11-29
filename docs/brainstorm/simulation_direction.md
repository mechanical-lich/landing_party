# The Living Galaxy: Direction

Drafted 2026-11-19 against `dev` at 43cccb1. A direction document, not an
implementation plan: it says where the game is going and in what order,
so that each piece can get its own plan. Nothing here is built. The lore it
rests on is in [faction_rules.md](faction_rules.md). The game as it was
before this change is kept on the `legacy` branch.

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
