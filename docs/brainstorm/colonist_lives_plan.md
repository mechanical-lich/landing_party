# Colonist lives plan

Status: plan, decisions settled (see Decisions), not built. Written
2026-11-27 against dev 206f99e.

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

### Job icons

Art only, not wired. `assets/interface/icons.png` is a new sheet of 16x16
icons, not yet in `data/assets.json`. Row 0 is one icon per job, at
x = 16 * its place in this list, y = 0: labourer (crate), miner (pick),
crafter (hammer), cook (pot), researcher (flask), guard (shield), minder
(toy bear), medic (red cross), farmer (seedling). Row 1 is the travel
icons (see `ftl_travel_plan.md`). The interface draws no icons today; it
is text.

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
