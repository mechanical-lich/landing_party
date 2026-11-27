# Faction Rules: a first draft

Drafted 2026-11-17 for the owner to rewrite. Nothing here is canon until
the owner says so, and nothing is built from it.

## What this is

The Dwarf Fortress model: **fixed nature, generated history.** A race has
hand-written rules that hold in every world (what it is, what it needs,
what it values, how it treats others, how it names things). Which of them
existed in a given world and what they did is generated. Conflict comes
from the rules colliding, not from a written plot.

This sheet writes those rules down for Landing Party's factions. Each rule
is marked:

- **Game:** already true in the game today (data or code). Changing it
  means changing the game.
- **Idea:** the owner's own idea from the lore notes of 2026-11-17, not yet
  decided.
- **Gap:** nothing says; the owner needs to decide.
- **Suggest:** a suggestion to fill a gap, offered for rewriting.

It deliberately does not answer "what killed this galaxy" or "why is each
faction here this time". Under this model those are history: generated per
galaxy, or chosen per run as an objective. See "What stays generated".

## Constants: true in every galaxy

| Rule | Status |
|---|---|
| The galaxy is finished. Peoples lived here, rose as far as the star age, and are gone. What is left is ruins, graves, wrecks and things that outlived their makers. | Game (the history generator makes 1 to 10 dead peoples per galaxy, with wars, collapses and cataclysms; a quarter of sites are lifeless) |
| There is one gate. It leads out. It is switched off, and its controls are locked in a vault on the world beside it, guarded by wardens that attack anyone. | Game |
| Once switched on, the gate is on for everyone, for good. | Game |
| Everyone alive in the galaxy now arrived at its rim. | Game (landfalls) |
| Nobody arrives knowing where the gate is. | Game |
| Who built the gate, and why it is off. | **Gap.** The mechanics read as a seal: shut on purpose, guarded, at the centre. Suggest: it was closed deliberately, and every galaxy's history gives its own reason why. |
| Whether what is beyond the gate is the same for everyone. | **Gap.** Idea: home (the Milky Way) for the colonists; a fresh galaxy to consume or convert for the hive and autonz. |

## The colonists

| | Rule | Status |
|---|---|---|
| Nature | People. Individuals with names, stats, moods and needs, who die one at a time and are missed. | Game |
| Needs | Food, sleep, air and shelter. They cannot live on a world's surface without building. | Game |
| How they continue | A ship. New colonists are printed at a bio-printer from biomass (25, the dearest body of any faction per head). | Game |
| What they make | Industry: mine, refine, build, research, craft. They change a world only where they build. | Game |
| Values | Each other, and getting out. A rival colony's default aim is the gate. | Game |
| Toward others | Neutral until someone lands on their world; then hostile to that faction everywhere, at once. | Game |
| Toward the dead | They read what the dead left (datapads, archives), dig up their relics, and record what they learn. They are the only faction that wants to know what happened here. | Game (quests, Legends, the Encyclopedia), stated as a value: Suggest |
| What they leave | A ruined camp and a datapad saying where they went. | Game |
| How they name things | Expedition names, colonist names, plain words. | Game |
| Where they are from | **Gap.** Idea: Earth, the Milky Way. |
| Why they are here | Not a rule: an objective, chosen per run. Ideas: stranded and going home; sent to stop what killed this galaxy before it reaches home; home is dead too and they want a new world; here to destroy the gate. |
| What they do not know | What killed the galaxy, where the gate is, and that the xenos and troids are one thing. | Game |

## The hive (seen as xenos and troids)

| | Rule | Status |
|---|---|---|
| Nature | One organism in many bodies. Crawlers and fliers are two body plans of the same thing and never fight each other. No body is an individual; none has a name. | Game |
| Needs | Biomass: living matter. It eats a world's life and, when short, hunts. It needs no shelter and no sleep. | Game |
| How it continues | Eggs. Drones lay eggs on larvae; a type is chosen at laying. A great nest fires eggs at other worlds from its Spire. One egg is enough to start a brood. | Game |
| What it makes | Resin. Its ground grows outward, speeds it and slows everything else. It builds only on resin. | Game |
| What it becomes | It evolves: new body types are grown, not invented, at an evolution chamber. | Game |
| Values | To spread and to continue. It does not hoard, trade, parley or surrender. | Game |
| Toward others | Hostile from the first sight, to everyone. It raids once it knows where you are. It never negotiates. | Game |
| Toward worlds | It uses a world up. A world that cannot feed it shrinks it; one it has finished is a husk. | Game (the `hive_world` history arc: "A hive consumed this world.") |
| What it leaves | A husk: an empty nest and cracked eggs. | Game |
| How it names things | It does not. Everything it is called is someone else's word: "xenos", "troids", "nest", "brood". Nothing in the game calls it "the hive" to the player. | Game (hidden identity) |
| Where it is from | **Owner, 2026-11-19:** generated with its starting site's lore: an experiment gone wrong, an escaped larva from a smuggling run, a crashed ship's specimen, a stowaway. It is always something that got loose. | Owner |
| What it does not know | Its own origin. | Idea (the "find origin" objective) |
| Is it one hive or many | Two hives in one galaxy are separate factions and can be hostile to each other. | Game. **Gap:** whether in the fiction they are kin, rivals, or one thing that split. |

## The autonz

| | Rule | Status |
|---|---|---|
| Nature | Machines that are not the point. One living electricity puppeteers them. | Owner, confirmed 2026-11-19 |
| | It can branch across distance by signal booster, becoming copies that work independently and sync when needed. Branching and driving bodies both cost it energy, which it must generate first. | Owner |
| | Bodies are interchangeable prints of metal, flesh, or both (the owner, 2026-11-25): they start as flesh and upgrade to metal as they find ore. A destroyed body is ferrite, or biomass for its flesh. | Game |
| Needs | Wire and ore. It needs no food, air or sleep. | Game |
| How it continues | It prints bodies from ore at a fabricator. It reaches other worlds by signal, not by travel: a signal arrives at once and lies dormant as a sleeper node, then wakes. | Game |
| What it makes | Wire. It threads a world's ground, and the more is wired the more of itself the world holds. Everything it builds stands on wire. | Game |
| What it becomes | It assimilates: it learns patterns, and what it has learned changes every print after. | Game (the assimilation tree) |
| Values | To extend itself: more ground wired, more worlds reached, itself in contact with itself. | Game (range research, relay pylons), stated as a value: Suggest |
| Toward others | Hostile on contact. It does not negotiate. Sleepers left in old hulls and stations wake as part of it. | Game |
| Toward worlds | It converts them. A fully wired world stops growing. | Game |
| What it leaves | Dormant nodes and enforcers in the wrecks and stations of the dead. | Game (the `autonz_sleeper` hazard, the drone-station arc) |
| How it names things | Functions, not names: Enforcer, Wire Placer, Seeker, Cogitator, Signal Core. | Game |
| Death | It is not dead while one node sleeps. Its end is "signal lost". | Game |
| Where it is from | **Gap.** The history generator already lets a dead people of this galaxy be autonz in kind, and builds drone stations "never crewed". Suggest: it was made here, or first woke here, and outlived its makers. |
| One mind or many | **Owner:** one entity; its branches are copies that keep in step by signal. Two autonz factions are branches that no longer do. | Owner |

## The greys

| | Rule | Status |
|---|---|---|
| Nature | People, of a kind: few, each strong, each expensive. Bodies are printed in a vat to a type (worker, technician, soldier, heavy) and they also print constructs that are not greys (the fliers). | Game |
| Needs | Metal, crystal and their own alloy. Not food: they need nothing a world grows. | Game |
| How they continue | The mothership. Ships land, dig, take samples and carry everything home; the mothership banks it, builds ships and makes them larger. Lose the mothership and they stop growing. | Game |
| What they make | Little that stays. A camp is a ship with its modules unpacked; when it lifts off it takes the hull and leaves a scar. | Game |
| What they know | More than anyone. They research at consoles and arrays, carry beam weapons, cloak, and keep everything in a storage pocket nobody else can open. | Game |
| Values | To collect and to take away. They hunt wildlife for specimens, not for food. | Game |
| Toward others | Hostile from the start. They intercept ships and can be boarded. They do not settle and do not stay. | Game |
| Toward worlds | They sample them. They do not consume or convert a world; they leave it much as it was, minus what they took. | Game |
| What they leave | A landing scar and wrecked equipment. | Game |
| How they name things | **Owner, 2026-11-19:** they have lost their names for themselves. They speak of themselves as detached researchers speak of a subject. "Grey" is the humans' word. | Owner |
| Toward other species | **Owner:** they do not perceive others as more than animals. | Owner |
| What is wrong with them | **Owner, 2026-11-17:** they are a dying race. Eons of printing and reprinting themselves have degraded their genome. | Owner |
| Values (the want) | **Owner:** a continuous search for a possible solution. This is why they collect: every specimen, sample and wreck is a lead. It is also why they are few and each body is dear, and why they take nothing a world grows except to study it. | Owner |
| Where they are from | **Gap.** Idea: also from the Milky Way, or from somewhere else again. Under the owner's reading below, greyish ruins in a galaxy are earlier grey expeditions that failed. |
| Why they are here | The search. Each run's objective is one form of it (samples, black boxes from lost ships, a way onward). |
| What they do not know | **Gap.** |

## How the rules collide

This is where conflict comes from without a plot.

| | Colonists | Hive | Autonz | Greys |
|---|---|---|---|---|
| **Wants from a world** | room to build, ore, living things to eat | its living things, all of them | its ground and its ore | samples, ore, then to leave |
| **Leaves a world** | built on | dead | wired | scarred |
| **Can share a world with** | greys, briefly; other colonists | nothing that lives | nothing that needs the ground | anyone, briefly |
| **Sees the others as** | people or threats | food | material, or itself | specimens |
| **Will talk** | yes, until landed on | never | never | never (today) |
| **Wants the gate for** | home | more to eat | more to wire | **Gap** |

The hive and the autonz cannot share a world with each other either: one
eats what the other paves. That is a rule, and it is not yet in the game
(rivals treat each other by group number, not by nature).

## Lesser things, also fixed

The game already has kinds that are not factions. Each needs one line of
nature, most of which exists only as behaviour:

| Kind | Game today | Gap |
|---|---|---|
| The dead peoples | Generated per galaxy: a name, a tech level from stone age to star age, wars, a way they ended. Some were greyish, autonz or mutant in kind. | Settled by the owner: natives of their world, or failed expeditions of a known race. Natives get archetypes (see "Native peoples") |
| Wardens of the gate | Guards in the vault, hostile to all. | Who set them, and what they are |
| Mutants | Bands in the ruins of a collapse or a station experiment. | What they were |
| Zombies | Rise where a people died badly (collapse, crash, war, impact). | Why the dead rise here |
| Yetis | Native, stone or iron age at most, territorial. | A people, or animals |
| Worms, critters, wildlife | Native life. | None needed |

## Native peoples: generated from archetypes

**Owner, 2026-11-17:** there should be rules for generic non-playable
races too, so they can be generated as needed: "the warlike race", "the
farmers", "nomad herders".

This is the same model one level down. A playable race has one fixed
sheet. A native people is **rolled from an archetype**: a fixed sheet with
a few slots left open (name, world, tech level, how they ended), filled per
galaxy. The generator has most of the machinery already: it rolls a pool of
peoples with made-up names, gives natives a stone or iron age tech level,
builds their sites from roles (dwelling, seat, fort, shrine, works, grave,
battlefield), and picks a story for how each world ended. What it lacks is
any difference of character between one people and the next.

**What an archetype fixes** (a first cut):

| Field | What it decides | In the generator today |
|---|---|---|
| Livelihood | how they lived: farm, herd, raid, mine, trade, fish, worship | none; every people builds the same roles |
| What they build most | which site roles are common and which are missing | every role, by tech level only |
| Tech ceiling | how far they could climb | natives stop at iron age; one species cap exists |
| Temper | how readily they fought, and whom | one global war chance |
| How they tend to end | which world stories suit them | rolled without regard to the people |
| What they valued | what relics and grave goods they leave | one relic per tech level |
| How they name | syllables for people and places | one shared syllable set |
| What survives of them | nothing, a remnant band, restless dead, a guardian | hazards rolled by story, not by people |
| How a remnant treats visitors | hostile, wary, or indifferent | yetis only: territorial |

**A starter set**, to show the range. Names and details are placeholders.

| Archetype | Lives by | Builds | Temper | Tends to end by | Leaves |
|---|---|---|---|---|---|
| The warlike | raiding and tribute | forts, battlefields, few shrines | fights anyone | war, mutual ruin | weapons, mass graves |
| The farmers | fields and stores | villages, granaries, few forts | fights only when pushed | famine, climate, being conquered | tools, stores, small shrines |
| Nomad herders | herds on the move | camps and standing stones, no seat | raids when hungry | their herds dying, a hard winter | little: cairns, bone, tack |
| The builders | quarry and masonry | a great seat, roads, works | proud, not warlike | overreach, collapse | monuments, an unfinished thing |
| The devout | their shrines | shrines and graves above all | turns on itself | schism, a prophecy acted on | idols, relics, tended graves |
| The miners | what is underground | works, deep halls | defensive | digging into something | ore, sealed doors |
| The traders | exchange between worlds or coasts | harbours, markets, archives | avoids war | plague, a route failing | coin, records, foreign goods |
| The uplifted | what visitors gave them | things beyond their means | dependent | the visitors leaving | tech they could not mend |

Two existing stories already imply archetypes without naming them: "two
peoples shared this world and destroyed each other" (a warlike pair) and
"visitors once lifted them out of their age; it did not end well" (the
uplifted, which also ties natives to an earlier expedition).

**What this would let the generator do:** make a galaxy's peoples
recognisably different; pick endings that follow from character; let a
ruin's layout tell the player who built it before any datapad does (this
is also what the content plan's ruin styles by civilisation are for); and
write datapads in a people's own voice.

**Gaps:**
- Whether a native people can still be alive when the player arrives (the
  yetis are, today), and if so whether any can be dealt with.
- Whether natives ever left their world (the generator allows a star age,
  but only non-native peoples reach it now).
- How many archetypes are worth having before they blur.

## What stays generated

Not rules, and not written here:

- Which dead peoples a galaxy had, what they built, and how each ended.
- Why the gate is off in this galaxy.
- Which factions arrived, where, and in what groups.
- Each faction's aim this time (the objectives plan).
- What each faction does once here: every nest, node, landing and
  departure is recorded in Legends as it happens.

## Owner's answers and direction (2026-11-17)

Recorded as given. The first is stated as open to change; the second block
is a direction being considered, not a decision.

**The dead are failed expeditions.** We are not the first here. The peoples
whose ruins fill the galaxy came from outside too and did not make it. The
factions operating now (the ones a director runs) are the latest arrivals.

- This resolves the first disagreement below without changing the history
  data: a "greyish" or "autonz" dead people is an earlier expedition of
  that kind, and a world a hive consumed was consumed by an earlier hive.

**Natives are a second kind of dead (owner, same day).** What the generator
makes with villages, castles and standing stones are peoples who
**originated on that world** and died of whatever led up to their world's
scenario. They are not expeditions. So a galaxy holds two kinds of past:

| | Natives | Failed expeditions |
|---|---|---|
| From | the world itself | outside the galaxy |
| Kind | a generated people (see "Native peoples" below) | a known race: colonists, greys, autonz, a hive |
| Reach | one world, or a few | wherever they got to |
| Ended by | their own world's story | failing at what they came for |
| Leave | settlements, forts, shrines, graves | camps, wrecks, sleepers, husks, datapads |

**The greys** are a dying race searching for a cure (see their sheet). This
fills the third disagreement below.

**A direction being considered:**

- **Several factions of one race, with relations that follow from what they
  are.** One colonist faction can be the rival of another while both are
  enemies of the autonz. (Several factions of a race, and group numbers,
  are built. Relations that follow from nature are not: see the second
  disagreement below.)
- **Each faction has a motivation that changes how its director behaves.**
  (A first one is built: a rival colony's `leave`.)
- **Each faction has its own resource pool.** (The greys have a hoard at
  their mothership. Other factions hold stock per world.)
- **Gates become travel inside the galaxy**, not the way out: a network
  for crossing it easily. Holding one could let a faction strike a rival
  from nowhere. Ordinary travel becomes more expensive so that a gate is
  worth holding.
- **The player's goal becomes surviving and thriving**, as in Dwarf
  Fortress, with no fixed ending.
- **Later: individuals with personality and simulated lives** (colonists,
  and each race's equivalent).

If gates stop leading out, these rules above change: the constants "there
is one gate, it leads out" and "what is beyond the gate"; the colonists'
"getting out"; and every faction's "wants the gate for" row.

## A second direction being considered: a living galaxy (owner, 2026-11-17)

Possibly as a fork of the project. Recorded as given; not decided.

- The faction rules stay. What changes is the idea of a faction.
- Colonists become **humans**.
- **Major factions** have a director and travel from world to world. The
  player is one; the number of others is configurable. They compete.
- **Minor factions** fill the space between: mutants, small groups of
  humans who have not reached space, and peoples generated from the
  archetypes above.
- The galaxy is no longer dead as a whole. Majors spread because some
  resources exist only on certain worlds; some build outposts, some gather
  and leave and keep mostly to space.
- **Some places are still dead.** Dead worlds, ruins and what was left
  behind are not cut.
- **"The future is bleak" stays the tone**, and scenarios are still rolled
  for each site.

So a world is in one of several states, and a galaxy mixes them: dead
(ruins and whatever outlived their makers), held by a minor people, held or
worked by a major faction, or empty. The dead-galaxy game is the case where
every world is in the first state.

## The humans in the living galaxy (owner, 2026-11-19)

For the simulation direction (`dev`; the dead-galaxy game is kept on the
`legacy` branch). Recorded as given.

- **All humans are colonists who came from another galaxy.** None is native
  here.
- **Travel between galaxies is imperfect.** Ships get lost, and at that
  scale any variance in speed means arriving centuries apart. So humans
  have been arriving here for a long time, scattered, with no way of
  arriving together.
- **Human worlds are at different stages of success.** Some have been
  settled for hundreds of years and have cultures of their own. Some had
  to rebuild from scratch and have lost the history that they were ever
  colonists.
- **The tone is a mix of Star Wars and Stargate:** a lived-in galaxy, with
  human cultures scattered across worlds that share an origin most of them
  have forgotten.
- **A human player starts as a newly arrived colony.**

What follows from this:

| | |
|---|---|
| Human major factions | arrivals that are in space now: the player, and others (newly arrived, or old colonies that reached space again) |
| Human minor factions | settled worlds that are not: some remember, some do not. These are where the archetypes of "Native peoples" apply (the warlike, the farmers, nomad herders are kinds of lost human world) |
| Why they differ | time since arrival, and what their world did to them |
| What a new arrival does not know | who is already here, how long ago they came, and that some of the "natives" are their own people |
| Going home | not possible; the crossing is one way in practice. The humans' aim is to last, not to leave |

**Gaps:**
- Whether there are true natives too (peoples who did originate here), or
  every settled people is a lost colony of some race. The owner's earlier
  note said the castle-builders originated on their world; this note says
  some human worlds forgot they were colonists. Both can hold if natives
  and lost colonies both exist.
- Whether the other races arrive the same way (greys by the same imperfect
  crossing would explain grey ruins of many ages).
- What the humans left, and whether anything followed them.
- Whether an old human world recognises a new arrival as kin.

## Owner's answers to the open questions (2026-11-19)

Recorded as given, for the simulation direction.

| Question | Answer |
|---|---|
| Are there true natives as well as lost human colonies? | **Yes.** There are sprites for lizard people and some other kinds, which will become minor races. |
| Do the other races arrive by the same imperfect crossing? | **Some do, some don't.** The greys are better at it. Some use the gates. |
| Two factions of one race (two hives)? | They are **rivals**. The campaign setup changes: instead of the RTS-like rival setup, the player enables which races are in the campaign (greys, hive, autonz, humans). If the player plays a hive or the autonz and that same race is enabled, the two compete. The player's is a **new** hive; the existing one has a **history generated for it**. |
| Who built the gates? | **A mystery.** Lore pieces will be added about them. Whoever they were, they are not around now, or have devolved into something more primitive. |
| Does an old human world see a new arrival as kin or invaders? | **It depends on how that world was generated.** Some colonies are more trusting than others. A colony that is a minor faction has **no director**, but has enough AI to keep it alive and interesting, and is hostile or peaceful according to its culture's traits. |
| What did the humans leave? | **They consumed Earth**, more or less, and left because nothing viable remained in the Milky Way. This galaxy has a surprising number of habitable worlds, which made it the prime target centuries ago. |
| What are the mutants and the restless dead? | **Usually humans** to whom something bad happened: a reactor meltdown, a virus from an alien ship, and so on. |

What these add to the rules:

- **Humans, nature:** a people who used up their home. It sits beside the
  hive (uses worlds up), the autonz (paves them) and the greys (wore
  themselves out): every race here is the result of consuming something.
- **Humans, why this galaxy:** it is unusually habitable, and was chosen
  for that centuries ago. The arrivals are a migration, not an accident,
  even though each arrival is one.
- **Minor peoples are of three kinds:** true natives (lizard people and
  others), lost or settled human colonies, and what humans became after a
  disaster (mutants, the risen dead). Each is generated from archetype and
  culture traits; trust and hostility are traits.
- **An established faction has a past.** A race enabled in the campaign and
  already present gets generated history: what it holds, what it has done,
  who it has fought. The player always arrives new.
- **The gate builders are a constant mystery:** gone, or reduced to
  something primitive that no longer knows what it built. That second
  possibility means a minor people on some world could be them.
- **Crossing well is itself a trait:** the greys arrive where and when
  they mean to. Humans do not.

The three that were still open, answered the same day:

**The hive's origin is generated.** When a director controls a hive, where
it came from is part of its starting site's lore, and differs each time: an
experiment gone wrong, a larva that escaped a smuggling run gone sideways,
a ship that crashed and released a specimen in transit, a stowaway, and so
on. So the hive has no single origin. It is something that gets loose.

- Rule: the hive is never somewhere on purpose. Someone was carrying it,
  keeping it or making it, and lost control.
- It makes the hive's first site a story the player can dig up: who had it,
  and what went wrong.
- It fits "what it does not know": a hive knows nothing of the accident
  that started it.

**The autonz are puppeteered by a living electricity** (confirmed; in the
vein of Dark Horse's Virus and its film).

- **It is one entity.** The machines are its hands, not its people.
- **It reaches across distance through signal boosters.** When it does, it
  is in effect two copies of itself working independently and talking when
  they need to, to stay in step.
- **Branching costs energy.** Each time it sends itself somewhere it must
  split its energy to form the new instance, like a complex single-celled
  organism dividing.
- **Bodies cost energy too.** Driving its machines spreads its essence
  out. To control many bodies it must first generate the energy mass to do
  so.

How closely the game already follows this: wired ground is what lets a
world hold more machines (energy mass); a signal spends machines that a
full world does not replace (the split); a relay pylon extends the signal's
reach (a booster); a sleeper node is a branch that has not yet gathered
itself. Two autonz factions are two branches that have stopped keeping in
step. What the game calls ore and wire, the fiction calls energy.

**The greys have lost their names for themselves.**

- They do not perceive other species as anything more than animals.
- When they speak of themselves it is as detached researchers describing
  whatever they are studying.
- This is part of what led to their genetic collapse: they stopped caring
  about the integrity of their own form and cared only about function.

What that gives the rules: their voice in any text is a field note, about
others and about themselves alike; they do not negotiate because there is
no one to negotiate with; a body is a tool built to a task (worker,
technician, soldier, heavy), which is the same indifference that ruined
them; and "grey" stays the humans' word because the greys have none.

## The hive after its rework (owner, 2026-11-27)

The hive was rebuilt round new plant sprites (hive_rework_plan.md): Viners,
Slashers, Hive Guards, Scythes, Crawlers, Spitters, Lobbers and Mother
Plants; lichen in place of resin; seeds in place of eggs.

**Owner:** it is now less about finding out that different but similar
species are the same hive. They are a literally aggressive weed that
spreads from planet to planet by launching its seeds.

What that changes in the sheet above:

- **Nature:** an invasive plant. Still one organism in many bodies, still
  consuming a world's life, still never negotiating.
- **How it continues:** a Mother Plant where a seed landed; Crawlers that
  mature in pods; seeds launched at other worlds.
- **What it makes:** lichen.
- **The hidden identity is no longer the point.** There are no longer two
  look-alike species to connect, so there is nothing to reveal. What it is
  can be plain from the first sighting.
- **What it does not know** and **where it is from** still stand: each
  hive's origin is generated with its starting site (an experiment, a
  smuggled seedling, a crashed ship's specimen, a stowaway spore).
- **What stays unknown to a new arrival** is not what it is but how far it
  has got: which worlds it holds, and where the next seed is going.

## Where this sheet disagrees with the game or with itself

1. **"Every faction comes from outside the galaxy" against the history
   data.** The generator already makes some of a galaxy's dead peoples
   greyish or autonz in kind, has a `hive_world` arc for a world a hive
   consumed long ago, and leaves autonz sleepers in old wrecks. So today
   the autonz and the hive read as things that were here before anyone
   arrived. Either they are native remnants and only the colonists and
   greys come from outside, or the history data changes.
2. **Groups against natures.** The owner's group numbers let a hive and an
   autonz faction be friendly. By the rules above they could not be. Either
   groups are a game setting that overrides nature, or some pairs should
   refuse to share a group.
3. **The greys have no stated want.** Every other faction's use for the
   gate follows from its nature. The greys' does not yet.
4. **The colonists are the only faction with a neutral stance.** If the
   greys are people too, "never talks" may be a gap and not a rule.

## If this is adopted

Nothing needs building at once. Later, the parts that are data could live
in each doctrine (a `lore` block: nature, words, what it leaves, how it
regards each other kind), and the history generator could use it to write
what each faction did in a galaxy before the player arrived. That is its
own plan.
