# Colonist lives plan

Status: stages 0 to 4 and the after-play changes built and merged to dev
(fcbf74f, 2026-11-29); see each stage's "As built" and "After play". Not
built: found humans, and the known problems listed in the stage notes. Other
plans have added jobs since (corrected 2026-12-23; see the note under
"Jobs"). Written 2026-11-27 against dev 206f99e.

## Why

The game has no ending, so what keeps a player defending a colony has to be
attachment: something they care about that grows and can be lost. Today a
colonist is a "blank" who can be printed again. They do tasks, eat when hungry
and sleep when exhausted. Nobody is anyone, so nobody is a loss.

This plan makes the humans into people: each one someone in particular, with a
day, with ties to the others, with friction, and in time with families. Colony
growth then comes from an established colony, which is the thing a ship alone
cannot give.

## What exists today

- **Needs:** hunger and exhaustion (`NeedsComponent`, `NeedsSystem`). Sleep is
  a roll that starts once exhaustion passes 60%; a bed recovers four times
  faster than passing out.
- **Work:** the worker states and the settlement task queue
  (`internal/workerai`, `docs/developer/ai.md`); per-worker task filters.
- **Growth of a person:** Str, Int and Dex gain XP from tasks; a skills list.
- **Identity:** a generated name, a layered appearance
  (`docs/developer/colonist_layers.md`), a stable id (`StableIDComponent`).
- **Expression:** emote bubbles (heart, anger, happy and sad faces and more
  exist in `internal/emotes`), and the message log's chatter.
- **Places:** beds, rooms, a day and night cycle. A day is 750 ticks.
- **Making people:** the bio printer (`bio_printer_test.go`, `data/build.json`).

Nothing gives a colonist an age, a past, a mood, an opinion of anyone, or a
timetable.

## Principles

1. **Humans only.** The hive, autonz and greys keep their own rules. Every
   other power replaces its bodies; humans cannot. That contrast is the point.
2. **It must cost little off screen.** Colonies step in the background on a
   shared tick budget. Relations change on events (a meal shared, a fight, a
   death), never by comparing every pair every tick.
3. **The player must be able to read it.** Every mood and opinion has listed
   reasons. Important moments go to the message log and to Legends.
4. **It must matter to the work.** Mood and ties change work speed, who will
   work with whom, and what a death costs. Flavour alone is not enough.
5. **Each stage ships alone** and leaves the game playable.

## Stages

### Stage 0. Someone, not a blank

Each human gets an age, an origin, two or three traits and a few lines of
generated past.

- **Origin** comes from the lore: which arrival they belong to (this
  expedition, an earlier one, a world that forgot), so the scattered crossing
  shows up in the crew list.
- **Traits** are few and each does something: one changes a work rate or a
  need, one changes how they get on with others (see stage 2).
- **Sleepers replace printing.** The ship carries a set number of real people
  in stasis, generated at the start. Each is a stasis pod aboard the ship
  that the player can inspect; waking one empties its pod and the bio printer
  goes. When the pods are empty the only new people are born or found.
- **Death is recorded:** a grave or marker, a Legends line naming them.

### Stage 1. A job and a day

Each colonist holds **one named job** (cook, miner, builder, guard, medic and
so on). The job replaces today's per-worker task toggles: it says what they do
and when they start and stop.

- **The day is per person, and they work it out themselves.** Work hours come
  from the job; meals, free time and sleep fit around it, bent by personality
  (an early riser, a night owl) and by ties (avoiding someone they feud with,
  eating when a friend eats).
- **The player's control is the job.** There is no timetable editor. Changing
  someone's job changes their day.
- **Meals** are taken together at a table when one exists.
- **Free time** is spent at places: a table, a bench, a fire, later more.
- **Mood** is a single number with listed reasons: slept in a bed, ate at a
  table, had free time, saw a death, is hungry. Mood changes work speed and
  feeds stage 3.
- **Emergencies override the day:** a draft, a raid, starvation.
- New furniture is small: somewhere to eat and somewhere to sit.

**Jobs**

- **The starting seven:** Labourer (haul, build), Miner (dig, mine), Crafter
  (craft), Cook (meals), Researcher, Guard (combat), Minder (children).
- **Labourer is the default:** anyone without a job is a labourer.
- **More jobs come with buildings.** A job can be taken once its workplace
  exists (a kitchen for Cook, later an infirmary for Medic, a farm for
  Farmer).
- **Colonists choose their own job** from their skills, traits and what the
  colony lacks. The player can override, and sets the most people each job
  may have. A job someone dislikes costs some mood.
- **Work waits for its worker.** Nobody covers another job. So a job must be
  able to work ahead: a cook serves people while awake and also builds a
  stock of meals for those who eat while the cook sleeps. Other jobs need the
  same thought (a crafter's queue, a researcher's bench).
- **Fighting:** guards patrol and respond by themselves. Anyone can still be
  drafted in an emergency; a non-guard fights worse and takes a mood hit.

> **Note, 2026-12-23:** there are sixteen jobs now (`data/lives.json`).
> Added to the starting seven: Farmer and Refiner (`farming_plan.md`), Medic
> (`wounds_sickness_plan.md`), Pilot, Navigator, Sensors, Engineer and Life
> support (`ship_stations_plan.md`), and Gunner (`ship_combat_plan.md`).

### Stage 2. Ties

Each pair that has spent time together has an opinion of each other, stored
only for pairs that have met.

- **It grows from shared time:** eating together, working the same task,
  sleeping in the same room, fighting side by side. It falls from fights,
  being passed over, clashing traits.
- **Names for the levels:** stranger, acquaintance, friend, close friend,
  rival, enemy.
- **Talk happens** in meals and free time, as an emote and sometimes a log
  line.
- **Effects:** a mood lift near friends; a mood fall near enemies; a lasting
  grief when a friend dies, scaled by how close they were. Grief is where the
  attachment argument pays off, so it should be visible and should cost
  something.

### Stage 3. Friction

Low opinion and low mood together produce trouble.

- **Arguments** (a mood hit for both), then **brawls** (injury, not death),
  then a **feud**: the two refuse to share a room or a task.
- **Player tools:** housing and timetable assignments, and moving one of them
  to another colony or the ship. Remote command and several colonies make that
  a real answer.
- **Breaking point:** at very low mood a colonist stops working for a while
  (keeps to their room, wanders), or acts out: binges on food, picks a fight,
  breaks something. Nobody kills and nobody leaves for good.

### Stage 4. Families

- **Pairing** comes from a high opinion over time between compatible adults.
  A couple shares a bed and takes a mood lift from it.
- **Children** are born to a couple in a colony that is fed and housed. A
  child is on the map from birth: it eats, needs a bed and someone minding it,
  and can be hurt. Minding children is a job. Child sprites are drawn
  (see Art).
- **Growing up** takes a set childhood of 40 to 60 days (see Time).
- **Kin ties** (parent, child, sibling, partner) are stronger than friendship
  and make grief heavier.
- A child takes some traits from each parent.

## Time

A day is 750 ticks and a run lasts a few hundred days, so real ages cannot
work. Decided: **a set childhood of 40 to 60 days**, after which the child is
a working adult. Adult ages do not advance; age is part of who someone is, not
a clock.

## Off screen and rivals

- **Background colonies** run lives at the background tick rate. Events are
  rare, so this is cheap.
- **Frozen colonies** (past the loaded cap) stand still as they do today.
- **Rival human expeditions** do not simulate lives. They grow by a simple
  daily rule once established, tuned to roughly match a player colony.

## Interface

- **The inspector gets a Life page:** who they are, traits, mood with its
  reasons, ties sorted by strength, family.
- **A colony page** listing moods, feuds, couples and children at a glance.
- **The crew list** shows origin and age.
- All new text is draft for the owner.

## Save data

New data on each human: identity (age, origin, traits, past), mood with its
recent reasons, ties keyed by the other person's stable id, kin. Each person's job and day are
on the person. The sleepers are pods on the ship's level. Saves may
break.

## Suggested build order

1. Stage 0, with sleepers. Small, and it makes people finite before the rest.
2. Stage 1. The timetable and mood; needed by everything after.
3. Stage 2. Ties and grief. This is the stage that delivers attachment.
4. Stage 3. Friction.
5. Stage 4. Families and growth.

Stages 0 to 2 are the core. The game is better after each one even if 3 and 4
wait.

## Art

Drawn 2026-11-27 for this plan. It is **art only**: no blueprint, build
entry, tile or `data/assets.json` line was added, so none of it appears in
the game until it is wired. Colour is in the art; tints stay 255. The
generators are in `scripts/art/` (`lives_builds.py`, `lives_extras.py`),
which `.gitignore` excludes; wiring does not need them.

> **Note, 2026-12-23:** wired since: the babies and the child and teen
> builds, the crib, pods, grave marker, table, bench, stove and toy chest,
> and the meal.

### Children (stage 4)

Three looks cover a childhood, in order: baby, child, teen, then the
existing adult builds.

**Baby.** `assets/entities/babies_32x48.png` (320x48), a crawling infant
in a onesie. It is a plain entity sprite, not a layered colonist:
`SpriteWidth` 32, `SpriteHeight` 48, `Bounces` true, like
`data/blueprints/entities/yetis.json`. One per skin tone, in the manifest's
`Bodies` order, each with its second frame to its right:

| Skin tone | (SpriteX, SpriteY) |
|---|---|
| pale | (0, 0) |
| tan | (64, 0) |
| brown | (128, 0) |
| dark | (192, 0) |
| olive | (256, 0) |

Hair colour is fixed per tone, so a baby does not show the hair it will
roll as a child.

**Child and teen builds.** Two full sets of layer sheets for the paper
doll (`docs/developer/colonist_layers.md`), beside `mid` and `slim`:

- `assets/entities/child/`: about three fifths of adult height, with a
  proportionally larger head.
- `assets/entities/teen/`: about four fifths.

Each has all thirteen sheets (`Body`, `Hair`, `Headwear`, `Shirt`, `Pants`,
`Shoes`, the four `Armor_*`, `Back`, `BackFront`, `Weapons`) with **the
same columns as `mid`**, so every name in `data/colonist_layers.json`
(`Bodies`, `Hair`, `Shirts`, `Outfits`, `Armour`, `Backs`, `Weapons`)
means the same piece. A person keeps their rolled `Body`, `Hair` and
`Outfit` and only their `Build` changes as they grow. Wiring a build is
thirteen `people_<build>_<sheet>` lines in `data/assets.json` and one
entry under `Builds`.

Notes:

- The sheets were made by resampling the `mid` sheets, not drawn by hand,
  so small details (eyes, badges, buttons) are coarser than on adults.
- Armour and weapons exist for both builds only so a build is complete
  and the paper doll's "every piece in every build" test passes. Whether
  a child can wear or carry them is a rule, not art.
- There is one child and one teen build, from `mid`; `slim` adults have
  no smaller counterpart. A child's adult build can be rolled when they
  grow up.
- `RollLook` (`EquipmentAppearanceComponent.go`) picks a build at random
  from every entry under `Builds`, so the new builds must be kept out of
  that roll for adults. `SampleLook` takes the first build by name for a
  blueprint's icon, and `child` sorts before `mid`, so it needs the same
  care.

### Furniture and markers

On `assets/structures/colony_structures.png` (texture `colony_structures`;
the sheet was 256x192 with this row), a new row of 32x32 sprites:

| Sprite | (SpriteX, SpriteY) | For |
|---|---|---|
| crib | (0, 160) | stage 4: a child's bed |
| stasis pod, occupied | (32, 160) | stage 0: a sleeper |
| stasis pod, empty | (64, 160) | stage 0: after waking |
| grave marker | (96, 160) | stage 0: "a grave or marker" |
| dining table | (128, 160) | stage 1: somewhere to eat |
| bench | (160, 160) | stage 1: somewhere to sit |
| stove | (192, 160) | stage 1: the Cook's workplace |
| toy chest | (224, 160) | stage 4: where a Minder keeps children |

A fire to sit by already exists as `campfire` on
`assets/structures/ruin_props.png` (see `content_variety_plan.md`).

### Items

| Item | Sheet | (SpriteX, SpriteY) |
|---|---|---|
| meal | `assets/items/items.png`, `SpriteSize` 16 | (96, 96) |

For open question 2, if the Cook makes a meal item.

### Later workplaces

Art only, not wired. On `colony_structures.png`, a further row of 32x32
sprites (the sheet is now 256x224):

| Sprite | (SpriteX, SpriteY) | For |
|---|---|---|
| infirmary bed | (0, 192) | the Medic's workplace |
| farm plot, tilled | (32, 192) | the Farmer's workplace, nothing sown |
| farm plot, sprouting | (64, 192) | growth stage 1 |
| farm plot, growing | (96, 192) | growth stage 2 |
| farm plot, ripe | (128, 192) | ready to harvest |

The farm plot is drawn as one structure with four looks, to be swapped as
the crop grows. The three cells after it on that row are the transit
shield (see `ftl_travel_plan.md`).

> **Note, 2026-12-23:** built since: the infirmary bed is the Medic's
> `treatment_bed` (`wounds_sickness_plan.md`, stage 1) and the farm plot is
> the Farmer's (`farming_plan.md`, stage 2), which takes its looks from
> `assets/structures/crops.png`.

### Job icons

Art only, not wired. `assets/interface/icons.png` is a new sheet of 16x16
icons, not yet in `data/assets.json`. Row 0 is one icon per job, at
x = 16 * its place in this list, y = 0: labourer (crate), miner (pick),
crafter (hammer), cook (pot), researcher (flask), guard (shield), minder
(toy bear), medic (red cross), farmer (seedling). Row 1 is the travel
icons (see `ftl_travel_plan.md`). The interface draws no icons today; it
is text.

> **Note, 2026-12-23:** the sheet is registered as `icons`, and the task
> squares and orders draw from it (`data/task_looks.json`). Nothing draws a
> person's job icon yet.

### Not drawn

- Emotes for the new moods and talk: the plan uses the existing ones.

## Decisions (owner, 2026-11-27)

1. **Sleepers are finite and printing goes.** A set number of real people in
   stasis; after that, people are only born or found.
2. **Set childhood of 40 to 60 days.** Adults do not age.
3. **Days are per person and self-organised,** driven by the job, personality
   and ties. The player's control is which job a colonist has.
4. **One named job per person,** replacing the task toggles.
5. **Friction reaches brawls with injuries.** No killing, no leaving for good.
6. **Rock bottom:** stop working for a while, or act out.
7. **Pairing:** any compatible adults; the player has no direct say.
8. **Children are on the map from birth** and need minding.
9. **Traits** may change work, needs and ties. Two or three each.
10. **Grief scales with closeness:** days of low mood for a friend; a partner,
    child or parent can stop someone working and lingers for weeks.
11. **Found humans come later,** with outposts. A person's origin already
    allows "earlier arrival" so recruits will fit.
12. **Robots are equipment.** No ties, no grief.

13. **Jobs:** the starting seven above; Labourer is the default for anyone
    without a job.
14. **Assigning:** colonists choose, the player may override and caps how many
    may hold each job.
15. **Off hours:** work waits, always. Jobs stock ahead (the cook's meals).
16. **Fighting:** guards by job; anyone when drafted.
17. **New jobs unlock with buildings.**
18. **About 24 sleepers** at the start, set in data.
19. **Growth stages:** baby, child and teen in even thirds of the childhood,
    about 15 to 20 days each.
20. **Teens** need no minding and do labourer work at a reduced rate. They
    take a real job on becoming an adult.
21. **Sleepers are physical stasis pods aboard the ship.** Each can be
    inspected (who they are, their traits); waking one empties the pod. Pods
    cannot be destroyed with a sleeper inside.

## Open questions

1. **Other races.** The hive, autonz and greys use types, not task toggles, so
   they should be unaffected; player robots keep their chassis limits. To
   confirm when building.
2. **Meals as stock.** Cooking today is a craft recipe. Whether the Cook job
   needs a new meal item and a serving point, or reuses crafting, is a design
   detail for stage 1.
3. **Rival human expeditions** use the same worker code. They need jobs
   assigned automatically with no player, or to keep the old rules.

## Out of scope

- Human outposts and recruiting from them.
- Lives for any other faction.
- Simulating frozen colonies.
- Building ships.

## Stage 0 design

Written 2026-11-27 before building stage 0. Only stage 0 is built; the
shapes leave room for stages 1 to 4.

**Who gets a life.** A human of the player's: a worker of the `colony`
doctrine's own crew, made by the ship's seeding or by waking a sleeper.
Robots, the hive, the autonz, the greys, rival human expeditions and
observer runs get none. A rival expedition gains people today only by its
abstract daily growth (`growth.per_day` in the colony doctrine, stepped by
`campaign.StepFactions` while its world is unloaded) and by its expedition
director beaming crew down; a live rival camp has no grow rung and never
used the bio-printer. So printing's removal does not touch it, and nothing
about rivals changes.

**Data: `data/lives.json`.** One file, read by `internal/lives`:

- `sleepers`: how many pods the ship starts with (24).
- `age`: `{min, max}` for an adult (20 to 60).
- `traits_per_person`: `{min, max}` (2 to 3).
- `origins`: `{id, name, short, weight, description, past}`; the three
  arrivals (`expedition`, `earlier`, `forgotten`). `weight` is how often a
  sleeper rolls it; the starting crew are always `expedition`.
- `traits`: `{id, name, description, group, effect, excludes}`. `group` is
  `work` (changes a work rate, a need or a stat) or `others` (changes ties
  or mood). A person gets one of each, and a third from either.
- `effect`: `{kind, target, add, mult}`. Kinds built now: `stat` (`Str`,
  `Dex`, `Int`, `Con`, `MaxHealth`: add), `need` (`hunger_rate`,
  `max_exhaustion`: mult), `work` (`all`, `mine`, `dig`: mult, the worker's
  `WorkMult`, `MineMult`, `DigMult`). Kinds recorded and unused: `tie`
  (stage 2) and `mood` (stage 1). Effects are applied once, when the person
  becomes an entity.
- `past`: line templates per origin and shared pools filling them
  (`{work}`, `{place}`, `{detail}`), a person's two or three lines rolled
  from them.

**Components.**

- `Life` on a person: `Age`, `Origin` (an origin id), `Traits` (trait ids),
  `Past` (rolled lines, stored as text so a later edit of the templates does
  not rewrite anyone's past). Stage 1 adds the job and mood here, stage 2
  the ties (keyed by stable id), stage 4 the kin and birth.
- `StasisPod` on a pod: `Sleeper` (a `Person`: name, look (build, body,
  hair) and `Life`), nil when empty.
- `Grave` on a marker: the dead person (`Person`), the date and where and
  how they died.

**Generation is seeded.** `lives.Roll(rng, origin)` draws a `Person` from
one `*rand.Rand`. The ship's people come from a source seeded by the
campaign seed: the starting crew first, then the sleepers in pod order, so
a campaign seed gives the same people. The global source the simulation
draws from is left alone (the crew are still made by `factory.Create`,
which draws their throwaway name and look from it as before).

**The starting crew are generated awake,** origin `expedition`: they flew
the ship, so they were never in its pods. The pods are the 24 who were not
woken.

**Sleepers on the ship.** `stasis_pod` is a structure blueprint (not
buildable, no Health so nothing can damage it, solid like a bed). The colony's ship places the pods in the hull's rooms
other than the start room, eight to a room in two rows of four with aisles
round them, in a fixed room order; more than five rooms' worth is capped.
The saucer (greys) gets none. An occupied pod draws (32,160), an empty one
(64,160) on `colony_structures`. A pod never dies while it holds a
sleeper: it has no Health, and the clean-up refuses an occupied pod.

**Waking.** Clicking a pod opens the entity inspector with the sleeper's
Life page. An occupied pod on the ship, in a run the player commands,
offers Wake: it makes a `colonist` from the `Person` (name, look, Life,
trait effects), puts them on a free tile beside the pod as a ship-crew
worker, and empties the pod. Waking respects the ship's roster cap as
beaming up does.

**Printing goes for humans.** `bio_printer` (build entry, blueprint) and
`print_colonist` (recipe) are removed, and with them the colony's build
list and units entries, the bio-printer test, the tests that used
`print_colonist` as a sample recipe (moved to another recipe) and the docs.
The greys' vat, the autonz fabricator and the hive's pods are untouched.

**Death.** A person with a Life who dies leaves a `grave_marker`
((96,160), not solid, no Health) holding who they were, inspectable. It
goes on the tile they died on if that tile can hold it (a floor, not
water, not space, no solid wall, no other structure); otherwise on the
nearest tile within 8 on the same level that can; otherwise none, and the
Legends line still names them. The Legends line is `colonist_died` with a
new `{who}` fill (", 34, of the expedition"), empty for a robot so its
line reads as before.

**Interface.** The unit modal gets a `life` section (after `identity`,
in the colony's `unit_modal`): the game supplies its lines as it does the
`mature` section's. The lines come from `lives.Page`, a list of titled
sections (Who, Traits, Past) that stages 1 to 4 extend with Mood, Ties
and Family. The entity inspector shows the same page for a pod and a
grave. The crew list shows each person's age and origin.

## As built: stage 0

Built 2026-11-27 on branch `claude/lives-stage0-e581f9`, as the design above
says, with these differences and additions. Reference:
[docs/developer/lives.md](../developer/lives.md).

- **Rivals unchanged.** Human expeditions grow by their abstract daily rule
  and their expedition director; no live rival ever printed. The
  history-dump faction tables (`HFACTIONS=0,1,2,3,4`, seeds 1 to 5, 100 days,
  `-fdetail`) are identical to dev.
- **The starting crew are generated awake,** of this expedition; the 24
  pods are everyone else.
- **Origins of sleepers** roll 70 / 20 / 10 (expedition, earlier arrival,
  forgotten world). A sleeper of an earlier crossing or a forgotten world
  aboard a new ship needs a premise; the draft says they were "taken aboard
  at the rim". The owner decides; setting their weights to 0 makes every
  sleeper of this expedition.
- **Twenty traits,** eleven `work` (stats, hunger rate, exhaustion, work,
  mine and dig rates) applied now, nine `others` (tie: warm, prickly,
  loyal, hothead, easygoing; mood: sociable, loner, cheerful, gloomy)
  recorded for stages 1 to 3.
- **The ship is drawn revealed** in a human run (`Level.RevealAll`), or the
  pods behind the undug rubble would not show.
- **Waking puts the person beside their pod,** inside a room the crew may
  not have dug into yet: they dig out as anyone would, or the player
  digs to them. Waking respects the roster cap (12).
- **The total wipe waits for the sleepers:** the run is not lost while a
  pod is occupied.
- **Legends:** a new live event `person_died` (`{colonist}{who}`), so old
  saves' `colonist_died` lines still read; robots keep `colonist_died`.
- **Grave placement:** the tile they died on, else the nearest within 8 on
  that level that has a floor, no wall, no water or space and no structure
  or item; else no marker (logged), the Legends line still written.
- **Printing:** the bio-printer's build entry and blueprint and
  `print_colonist` are deleted (nothing else used them); the gather tests
  that used it have a test recipe. The greys' vat, the autonz' fabricator
  and the hive's pods are untouched.

Not built: anything of stages 1 to 4. The tie and mood trait effects do
nothing yet.

## Stage 1 design

Written 2026-11-28 before building stage 1 (a job and a day). Only people
with a `Life` (stage 0) live by it; robots keep their chassis toggles, other
races their types, and rival human expeditions keep the old rules (open
question 3: no lives there, so no jobs to assign).

**The clock.** A person's day is the campaign's star-date day: 750 ticks,
24 "hours" of 31.25 ticks (`lives.HourOf(StarTick)`), the same everywhere
(ship, planet, background). The planets' light cycle is not this clock and
is left alone. With no campaign (tests, the sandbox) there is no day and
people work as before.

**Jobs (`data/lives.json` `jobs`).** `{id, name, description, actions,
workplace, stat, traits, shift}`. The starting seven:

| Job | Takes | Workplace (to be held) | Shift |
|---|---|---|---|
| Labourer | build, pickup, retrieve, relocate, forage | none (default) | 8 to 18 |
| Miner | dig, mine | none | 8 to 18 |
| Crafter | craft, except food | a workbench of any kind | 8 to 18 |
| Cook | craft of food; stocks meals | a stove | 6 to 16 |
| Researcher | research | a research lab | 9 to 19 |
| Guard | attack; patrols and answers hostiles near home | none | 6 to 18 or 18 to 6 |
| Minder | children (stage 4) | a toy chest | 8 to 18 |

Always taken, whatever the job: equip, unequip, sleep, the player's own
"move here" clicks. A job is open on a level when its workplace stands
there (or it needs none). `Life` gains `Job`, `JobSetBy` ("" chosen by
them, "player" overridden) and the day's state.

**Choosing.** At dawn (hour 5), and when someone has no job or their job's
workplace is gone, each person not overridden scores every open job:
aptitude (the job's `stat`), their traits (`traits` the job likes), the
colony's need (open queue tasks the job takes, so a pile of dig orders
draws a miner), minus how many already hold it; a job at its cap scores
nothing. Labourer always scores a small floor so someone does it. Caps are
per job on the campaign (`Campaign.JobCaps`, 0 = no cap); the player sets
them in the colonist modal. Each person dislikes one job (from a hash of
their name, so no draw from any random source); holding it is a mood
reason.

**The day.** From the job's shift, bent by `Life.Chrono` (an early riser
starts and stops 2 hours earlier, a night owl 3 later; set by the same
hash; shown on the Life page): work hours, then free time until bedtime
(4 hours after work ends), then sleep until the next shift.
- *Work:* the person takes queue tasks their job takes. Out of hours they
  take none: work waits, always. A shift's end puts down interruptible
  work (back to the queue).
- *Sleep:* at bedtime they go to bed (the existing rest task) if they are
  at all tired; a shift's start wakes them if they are half rested.
  Exhaustion and hunger still interrupt anything, as today.
- *Meals:* hunger as today; a hungry person carries their food to a free
  tile beside a dining table if one stands within reach and eats there
  ("ate at a table").
- *Free time:* they walk to a bench or table and sit there ("had free
  time" after 40 ticks of it, once a day); with none, they idle where
  they are.
- *Emergencies:* a drafted person ignores the day and takes only attack
  orders and moves; hunger and exhaustion override as today.

**Cook stocks ahead.** A cook on shift queues `cook_meal` at a stove while
the colony's meals in storage are fewer than its people; meals are a food
item (`meal`, Food 40, the drawn (96,96)), so anyone eats from the stock
whenever they are hungry, including at night.

**Guards** on shift queue an attack on any hostile within 12 tiles of the
colony's centre every 30 ticks (the director's guard rung, for the
player). A drafted non-guard fights at -2 to hit and takes a mood hit.

**Mood** (`Life.Mood`, 0 to 100 from a base of 50) is the base plus its
listed reasons (`Life.Moods`: id, value, until which star date). Reasons
come from events, not polling: slept in a bed, ate at a table, had free
time, saw a death (a person died within 10 tiles), is hungry (refreshed
while hungry), holds a disliked job, drafted, and the mood traits
(cheerful, gloomy as a base shift; sociable, loner when free time is
spent near others or alone). Mood scales work speed from 0.8 at 0 to 1.1
at 100 (on `workStep`), and stage 3 reads it.

**New furniture (buildable, structures menu):** dining table (128,160),
bench (160,160), stove (192,160), each 1x1. The stove is a crafting
station with `cook_meal` (2 biomass: a meal).

**Interface.** The colonist modal's life section shows the job, the day
(working, free, asleep and the hours) and mood with its reasons; a job
section replaces the task filters for a person: the open jobs as buttons
with how many hold each and its cap ([-] [+]), and a Draft toggle. The
crew list shows the job.

**Cost.** One hour check per person per turn and a dawn choice once a day;
the guard scan and the cook's stock check every 30 ticks per colony.

## As built: stage 1

Built 2026-11-28 on the same branch, as the stage 1 design says, with these
choices and changes:

- **The clock is the star-date day** (750 ticks), not the planets' light
  cycle (an hour of light is 750 ticks there, so a lit day is 18,000). A
  person acts about every 10 ticks, so a day is about 75 of their turns;
  free time is counted in turns (`free_turns` 6).
- **People stay in bed through their sleeping hours** even when rested
  (`keepSleeping`); the shift's start gets them up. With no bed or bag they
  sleep on the floor at bedtime ("slept on the floor", a mood) rather than
  stand all night. Exhaustion barely builds in a 75-turn day, so the night
  is set by the clock, not by tiredness.
- **Reconsidering:** besides dawn, someone not set by the player rethinks
  their job after 60 idle turns on shift while work they do not take is
  queued, so new dig orders find a miner the same day.
- **Chrono and the disliked job come from a hash of name and age,** not a
  random draw, so the stage 0 people (and the vmtests' Tam) are unchanged.
- **Caps** are campaign-wide per job, set from the colonist modal (fewer or
  more places for that person's job). The first "fewer" caps the job at
  its current holders.
- **Guard:** two shifts (6 to 18, 18 to 6), half the guards each by name
  hash. Player attack clicks are taken only by guards and the drafted.
- **Meals:** Food 40 (a ration pack is 40, a protein bar 20); the cook
  stocks one a person on the level. Tables count within two tiles (the
  tiles round a table fill up).
- **Traits now working:** cheerful, gloomy (the mood's base), sociable and
  loner (company or too much of it after free time with others within 3).
  The tie traits (warm, prickly, loyal, hothead, easygoing) wait for
  stages 2 and 3.
- **Rival human expeditions keep the old rules** (no lives, no jobs). The
  history-dump tables are identical to dev.
- **The guided first landing sets the day aside** (`lives.Paused` is the
  tutorial running): its steps ask the crew for work at once, whatever the
  hour; the day starts when the tutorial ends.
- **Campaign version 7** (stage 0 and 1 together): older saves are refused.
- **Cost:** 30 people aboard, 1500 ticks: 260.6 µs a tick with the day,
  259.4 without (`TestLivesDayCost`).

> **Note, 2026-12-23:** Save version numbers up to 21 in this plan are from
> before the numbering was restarted at 1 (04eaf21, 2026-12-13). The code's
> `CampaignVersion` is 16 today.

Not built in stage 1: the Minder's work (stage 4; the job is listed but
never open, its workplace is the toy chest); a separate jobs panel (the
caps live in the colonist modal).

## Stage 2 design

Written 2026-11-28 before building stage 2 (ties). People only, as before.

**Storage.** `Life.Ties`: a list of `{ID, Name, Opinion, Met}` keyed by
the other person's stable id, one entry per person they have met, their
own view (A's opinion of B need not equal B's of A). Opinion runs -100 to
100. The name is kept so a tie still reads after the other has died or is
on another world. A dead person's tie is dropped after the grief it
causes.

**Levels** (`data/lives.json` `ties.levels`, highest first): close friend
70, friend 40, acquaintance 10, stranger above -30, rival -30, enemy -60.

**Events, not polling** (`ties.events`): each moves A's opinion of B and
B's of A by its amount, scaled by each one's warmth traits (warm 1.5 times
a gain, prickly half of one; a loss is not scaled):
- *Talk* (meals and free time): two people within 2 tiles, both in free
  time or both eating, may talk; a pair at most once a talk cooldown (a
  quarter day). Each talk is warm (+3) or, between clashing traits, sour
  (-3); an emote (heart or anger) and sometimes a chatter line.
- *Worked together:* finishing a task with another person of the same job
  within 3 tiles (+1).
- *Ate together:* eating within 2 tiles of another person at a table (+2).
- *Slept near:* finishing a rest within 4 tiles of another (+1).
- *Fought side by side:* attacking a hostile with another person within 4
  (+2).
- *Clashing traits:* a talk between a pair whose traits clash (hothead and
  prickly, cheerful and gloomy, sociable and loner) is sour, not warm.

Stage 3 adds arguments and brawls that lower it.

**Effects.**
- *Near a friend:* free time with a friend or close friend within 3 is a
  mood (+5, "time with a friend"); an enemy within 3 at any time is a mood
  (-5, "an enemy nearby"), checked once a turn of free time.
- *Grief:* when someone dies, every person with a tie of friend or better
  takes grief: a friend -10 for 3 days, a close friend -20 for 7 days,
  doubled by loyal (stage 4 adds kin and the stop-working grief). An enemy's
  death is not grief.
- *Moments:* becoming close friends or enemies posts a message line and a
  Legends line (new live events `became_close_friends`,
  `became_enemies`); grief posts a message line.

**Interface.** The Life page gains a Ties section, strongest first (by
opinion's size), "Asha: close friend (72)". The crew list detail shows
the closest friend and any enemy.

**Cost.** Talk is checked in a person's own free-time turn against the
people within 2 (already found for company); the others hook events that
already happen. No pass over all pairs.

**Rivals.** No lives, no ties; the off-screen history is untouched.

## As built: stage 2

Built 2026-11-28 as the stage 2 design says, with these choices:

- **Shared work and fighting are checked every third turn on shift** (the
  person's neighbours of the same job, or attacking), not from task
  completion: completion has no level to look at, and every third turn of
  one person is as cheap.
- **Talk rolls come from a hash of the pair and the tick,** not the
  simulation's random source, which the soaks pin.
- **A person resting in free time is woken once half rested** (stage 1
  woke only at the shift's start, so someone asleep when free time began
  slept through it).
- **Grief reaches the ship and every loaded world;** a frozen world's
  people learn nothing (they are not simulated). The tie to the dead is
  dropped after grief; the grave and Legends keep them.
- **Moments are pair-wide and once each** (`Tie.Moment`): both must see the
  other as close friends (or enemies).
- **Traits now working:** warm and prickly (opinion gains), loyal (grief).
  Hothead and easygoing wait for stage 3; the clashes (hothead with
  prickly, cheerful with gloomy, sociable with loner, two hotheads) sour
  talks now.
- History dump identical to dev (ties are on-screen and background only).

## Stage 3 design

Written 2026-11-28 before building stage 3 (friction). People only.

**Trouble comes from low opinion and low mood together** (plan stage 3,
decisions 5 and 6). Rules in `data/lives.json` `friction`:

- **Arguments.** When two people would talk (stage 2's talk) and either's
  opinion of the other is below `argue_below` (-10) and either's mood is
  below `argue_mood` (40), the talk is an argument instead: both lose
  `argue_opinion` (-6, hothead 1.5 times, easygoing 0.6 by the friction
  trait mult) and take the `argued` mood (-5). An anger emote; a message
  line.
- **Brawls.** An argument between two whose opinions are both at or below
  `brawl_below` (-40) and one of whose moods is below `brawl_mood` (30)
  becomes a brawl: each hits the other for `brawl_damage` (3) a blow, two
  blows, never below 1 health (injury, not death); both take `brawled`
  (-10) and lose `brawl_opinion` (-10). A message line.
- **Feuds.** Two enemies (both views at enemy) are feuding: they will not
  take a task within `feud_reach` (4) of the other's, and in free time
  each avoids a seat the other is at (the next nearest, or none). Shown on
  both Life pages ("feuding with Dax").
- **Breaking point.** At mood below `break_mood` (15) a person, once a
  day at most, breaks: by a hash of the day and the person, either stops
  working for `break_ticks` (a quarter day: they stand idle or wander,
  "keeping to themselves") or acts out: binges (eats a food item from
  storage at once even if not hungry), picks a fight (an argument with the
  nearest person, a brawl if it qualifies), or breaks something (knocks
  `break_damage` off a structure with health within 5, if any). A message
  line. Nobody kills, nobody leaves for good.

**Player tools** are what exists: jobs (and so shifts), moving one of them
to the ship or another world (beaming), and drafting. A feud's two never
share a task; nothing else is added.

**Cost.** Arguments ride on talk; feuds add a check of the other's task
position when picking a task (the feuding list is short); the breaking
point is checked every third turn.

Trait effects now applied: hothead, easygoing (friction mult on argument
and brawl opinion losses and on the chance an argument becomes a brawl).

## As built: stage 3

Built 2026-11-28 as the stage 3 design says, with these choices:

- **A breaking point falls back to withdrawing** when its act cannot
  happen (no food to binge, nobody near to fight, nothing near to break).
  A binge eats from the bag or straight from the nearest store, without a
  walk (a simplification).
- **Breaking something never destroys it** (health stays at 1 or more),
  as a brawl never kills.
- **Letting it out is a mood** (+10 for a day), so a breaking point is not
  a spiral.
- **The vmtest triggers the argument** (`debug argue`): a natural argument
  needs the pair side by side at leisure, which a script cannot steer;
  `TestLivesTalkBecomesArgument` covers the natural path.
- **Traits now working:** hothead and easygoing (opinion losses). Every
  trait in `data/lives.json` now does something.
- History dump identical to dev.

## Stage 4 design

Written 2026-11-28 before building stage 4 (families). Humans of the
player's only; rival expeditions keep their growth rule; frozen worlds
stand still.

**Data** (`data/lives.json` `family`): `pair_days` (3), `childhood` (40 to
60 days, plan decision 2; rolled per child by a hash), `birth_gap_days`
(10), `birth_chance` (percent a dawn, 30), `kin_grief` (partner, child,
parent: -30 for 14 days and keeping to themselves for a day; sibling: as a
close friend), `teen_work` (0.6), `adult_age` (18), `mind_reach` (6),
`crib`, `toy_chest`.

**Pairing** (decision 7). Two adults who both see the other as a close
friend, neither already partnered and not kin, become partners after
`pair_days` of it (`Tie.CloseSince`). No player say. A partnership is a
Legends line and a message. A couple who rest within 2 tiles of each other
take "slept beside their partner" (+5); a bed is single, so "sharing a bed"
is sleeping side by side.

**Children** (decision 8). At dawn a couple on one level is checked: both
there, the colony fed (stored food items at least its people) and housed
(beds at least its adults, and a free crib), at least `birth_gap_days`
since their last child, and the roll (a hash of the couple and the day).
A baby is born by the crib: a `baby` entity (the drawn baby sprite for the first
parent's skin tone; `assets/entities/babies_32x48.png`),
with a Life: a name (a seeded roll), `Born`, `Childhood`, `Parents`, one
trait from each parent where it can (plan stage 4), plus kin ties both
ways (parent, child, sibling with the couple's other children). A birth is
a Legends line.

**Growing up** (decision 19: even thirds). Age in days decides the stage:
baby (a plain sprite, does not move), child (a layered person of the
`child` build: walks about the crib or toy chest), teen (the `teen` build,
a worker: Labourer only, at `teen_work`, no minding; decision 20), adult
(an adult build rolled from the person's hash, `Age` 18, chooses a job).
A stage change keeps name, look (body, hair, outfit) and life.

**Minding** (decision 8). A baby or child is minded when someone holding
Minder (open once a toy chest stands on the level), on shift, is within
`mind_reach`; failing a minder, a parent within reach. A hungry minded
child is fed from the colony's store by whoever minds it; unminded, it goes
hungry (and can starve, like anyone) and its parents take "worried
about their child" (-10). A minder on shift with children to mind walks to
the nearest one's crib or toy chest.

**Kin** (decision 10). `Life.Kin`: `{ID, Name, Rel}` with rel partner,
parent, child, sibling. A kin's death: partner, child or parent: -30 for 14
days and keeping to themselves for a day (stops working); sibling: a close
friend's grief. Kin ties are shown on the Life page's Family section.

**The art.** `child` and `teen` builds are wired into
`data/colonist_layers.json` and `data/assets.json` (13 sheets each) and
listed in the manifest's new `YoungBuilds`, which `RollLook` and
`SampleLook` skip, so no adult rolls a child build. `crib` (0,160) and
`toy_chest` (224,160) become buildable structures.

**Interface.** Life page: Family (partner, children with their stage and
age in days, parents, siblings) and, for the young, "a child, 12 days old,
grown at 50". The crew list lists children and teens too, and a line at the
top: couples, children, feuds and the average mood (the plan's "colony page
at a glance", folded into the crew list).

**Cost.** Pairing and births are checked once a day per pair or couple;
growth once a day per young person; minding every third turn of a minder
and once a few turns per child.

## As built: stage 4

Built 2026-11-28 as the stage 4 design says, with these choices:

- **Births are seeded by the parents' names and the day** (stable ids are
  random, so a seed would not replay a family otherwise), and a child never
  gets a name someone on the level already has.
- **Born is an epoch-offset tick** (`lives.BornAt`), so 0 still means an
  adult who arrived grown and a script can age a child past the campaign's
  start.
- **The young are fed by whoever minds them,** straight from the nearest
  store, without a walk (a simplification); a baby does not move; a child
  walks to its minder, else the toy chest, else a crib.
- **"Worried about their child"** holds while the child is unminded,
  including at night when the minder is off shift and the parents asleep
  elsewhere: a colony with children wants a minder, a crib near the beds,
  or both.
- **Minder is chosen only when there are young on the level**, drawn by
  how many.
- **A couple "shares a bed"** by resting within 2 tiles (beds are single).
- **A grown child keeps their look** (body, hair) and rolls an adult build
  from their name; Age 18; they choose a job.
- **The child build's pack straps** (back front columns 12 and 13) came out
  of the resampling empty; the owner drew them (dev ec56a91), and the sheet
  test again wants every piece on every build.
- **The colony page** is the crew list's summary line (average mood,
  couples, young, feuds), not a page of its own.
- **Rivals** keep their growth rule; frozen worlds stand still. History
  dump identical to dev.
- **Campaign version** stays 7: stages 2 to 4 only add fields a version 7
  save reads as empty.
- **Cost:** 30 people aboard with all four stages: 265 µs a tick against
  255 with the day set aside (`TestLivesDayCost`).

## After play

The owner's first play (2026-11-28) found the crew passing out the moment
the ship opened: the clock began at midnight, ten hours of sleep fell on
everyone at once, and the ship had no beds. Changed on the branch:

- **The day starts at 08:00** (`day.start_hour`), applied only where the
  hour is derived; star dates and history untouched.
- **Six hours of sleep** (`day.sleep_hours`): bedtime six hours before the
  shift; the four hours freed went to free time, not longer shifts (work
  hours stay the jobs'; free time carries meals, ties and the free-time
  mood). Early risers, night owls and night guards move as a whole.
- **Seven bunks** in the start room, all that fit without blocking a
  doorway or shutting in a tile (twelve did not); beds others hold are
  passed over. Floor sleep and passing out look the same on screen (no
  new art).
- **Everyone starts asleep:** 30 pods (`sleepers` is the total; the first
  `expedition_sleepers`, six, are the ship's crew of this expedition, the
  same people as before). A non-tutorial human run opens aboard with a
  first-run message; the pod inspector shows stats and the job they would
  lean to; woken people step into the start room. The tutorial gained a
  `wake_crew` step before `beam_party` (wake three), to be absorbed by the
  tutorial rework.
