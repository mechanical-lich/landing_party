# Colonist Lives

The player's humans are people: each has an age, an origin, traits and a
past; the ship carries the rest of the expedition asleep in stasis pods; a
death leaves a grave marker and a Legends line. This page is stage 0 of
[colonist_lives_plan.md](../brainstorm/colonist_lives_plan.md) as built.
Stages 1 to 4 (jobs and a day, ties, friction, families) are not built;
where they will hook in is noted below.

## Who gets a life

Only the humans of a human run (the `colony` doctrine, `livesRun` in
`internal/game/lives.go`): the ship's starting crew and anyone woken from a
pod. Robots, the hive, the autonz, the greys, rival human expeditions and an
observer run's expedition get none, and nothing about them changed.

Rival human expeditions gain people only by their abstract daily growth
(`growth.per_day`, stepped by `campaign.StepFactions` while their world is
unloaded) and by their expedition director's reinforcing; a live rival camp
has no grow rung and never used the bio-printer. Removing printing did not
touch them.

## Data: `data/lives.json`

Loaded by `internal/lives` (`lives.Get`, lazily; `lives.Path` for tests) and
checked by `Data.Check`. Every text field is DRAFT (`_draft` at the top).

| Field | Meaning |
|---|---|
| `sleepers` | pods the ship starts with (24) |
| `age` | `{min, max}` of an adult's age, rolled once |
| `traits_per_person` | `{min, max}`, at least 2 |
| `origins` | `{id, name, short, description, weight, past}`; `expedition` must exist |
| `traits` | `{id, name, description, group, effect, excludes}` |
| `past` | shared line templates |
| `fills` | the pools a template's `{key}` draws from |

**Origins.** `expedition` (this ship), `earlier` (an earlier crossing),
`forgotten` (a world that forgot). `weight` is a sleeper's roll; the
starting crew are always `expedition`. `short` is the crew list's word.

**Traits.** A person gets one `work` trait and one `others` trait, then
more from either up to the rolled count, never two that exclude each other
(`excludes` is checked both ways). `effect` is `{kind, target, add, mult}`:

| Kind | Targets | Applied |
|---|---|---|
| `stat` | `Str`, `Dex`, `Int`, `Con` (add to `Stats`), `MaxHealth` (add to max and current health) | now |
| `need` | `hunger_rate` (mult on `Needs.HungerRate`: turns per hunger tick, so above 1 is slower hunger), `max_exhaustion` (mult) | now |
| `work` | `all`, `mine`, `dig` (mult on the worker's `WorkMult`, `MineMult`, `DigMult`) | now |
| `tie` | `warmth`, `grief`, `friction` | recorded; stage 2 and 3 read them |
| `mood` | `base`, `company` | recorded; stage 1 reads them |

Effects are applied once, when the person becomes an entity
(`lives.ApplyTraits` from `lives.Apply`), and live on in the entity's own
stats and needs, so a save keeps them. Editing a trait's numbers does not
change people already made.

**Past.** One line from the origin's templates, then one or two shared
ones, each `{key}` filled from `fills`. The rolled lines are stored as text.

## Components

All in `internal/components/LifeComponent.go`, registered in the factory,
saved by the generic component path.

- `Life` on a person: `Age`, `Origin`, `Traits` (ids), `Past` (lines).
  Stage 1 adds the job and mood here, stage 2 the ties keyed by the other
  person's stable id, stage 4 kin and birth. (The name `Kin` is taken by the
  hive's component; stage 4 needs another.)
- `StasisPod` on a pod: `Sleeper *Person`, nil once woken.
- `Grave` on a marker: `Person`, `Died` (the star date), `Place`, `Cause`.
- `Person` is a human as data (name, the layered look's build, body and hair,
  and a `Life`): a sleeper, or the dead.

## Seeded generation

`lives.Roll(rng, origin)` draws a `Person` (name from `names.json`'s
`colonist` pool, look from the paper doll manifest, age, origin, traits,
past) from one `*rand.Rand`. `seedShipLives` (called by `SeedShipCrew`)
seeds that source from the campaign seed alone (`livesRNG`) and draws the
starting crew first, then the sleepers in pod order: a campaign seed gives
the same people. The crew are still made by `factory.Create`, which draws a
throwaway name and look from the global source as before, so the
simulation's global source sees the same draws as it did before lives.

## The crew's lean (expedition plan, stage 1)

A human run's starting sleepers number the vessel's crew size, not
`sleepers` (which is now the count for a campaign with no setup), and are
all of this expedition (decision 8: `earlier` and `forgotten` are kept for
people found later). Each is `lives.RollWith` the vessel's and mission's
`lives.Lean` (stat points, trait and job weights), the mission's `past` as
the first line, `{vessel}` filled: [expedition.md](expedition.md).
`Person.StatBonus` holds the stat points; `lives.Apply` adds them.

## Sleepers

`stasis_pod` (`data/blueprints/structures/furniture.json`) is a static,
solid structure with no Health: nothing can damage or destroy it, so a pod
with a sleeper inside is safe. `ship.PodSpots(n)` places pods in the hull's
rooms other than the start room (the top row, then the bottom row's sides),
eight to a room in two rows of four with an aisle round each; the hull has
room for `ship.MaxPods()` (40). The colony ship's level is drawn revealed
(`Level.RevealAll`), so the pods in rooms nobody has dug into yet show.

An occupied pod draws (32,160) and an empty one (64,160) on
`colony_structures` (`setPodSprite`).

**Waking.** A click on a pod opens the entity inspector: the sleeper's Life
page and, when `WorldManager.wakeReason` allows it, a Wake button.
`WakeSleeper` makes a `colonist`, tags it with the ship's settlement, applies
the `Person` (`lives.Apply`), puts it on the free tile nearest the tile below
the pod, and empties the pod. Waking is refused for an empty pod, a pod not
on the ship, an observer run, and a ship at its roster cap (as beaming up
is).

The starting crew are not from pods: they are generated awake, of this
expedition.

## Death

In the clean-up's death hook, `loreRecorder.recordDeath` records a person's
death as `person_died` (`data/history/events.json`: `{colonist}{who}`, with
`{who}` from `lifeWho`, ", 34, of this expedition,") instead of
`colonist_died` (which robots keep), and calls `leaveGrave`.

`leaveGrave` puts a `grave_marker` (96,160, static, not solid, no Health)
holding the person on the tile they died on if `canHoldGrave` (a floor, not
water, not space, no solid wall, no structure or item there); otherwise on
the nearest tile within `graveReach` (8) on the same level, ring by ring;
otherwise none (logged), and the Legends line still names them.

**What they carried** (the owner's rule, 2026-11-30): a dead body of the
player's own (`MainState.ownBody`: a worker of the level's player
settlement, the colony on a site or the ship's aboard, person or robot, in
a run that is not an observer run) leaves everything it carried on the
ground where it fell (`dropCarried`, `internal/game/gear_drop.go`): its
bag, both hands and its worn gear, as loose items on the death tile, or the
nearest tile within `graveReach` that holds things (`dropSpot`: a floor,
not solid, water or space). Nothing is ordered: the player gathers them by
the ordinary rules (a click on an item, a Store order), so nobody walks to
a body by themself, into whatever killed it (an automatic order did that
in the gate vault and was dropped). The rule runs in the clean-up's death
hook, so it is the same live, aboard and on a background level; a frozen
level runs no deaths. Rivals', the other factions' and wild bodies keep the
old rule: what they carried goes with them, except a worn `GearDrop` item
that survives its roll (greyish_plan.md); changing them would move every
faction soak and was not asked. Tests: `death_drop_test.go`.

## Interface

- `lives.Page(life)` is the Life page as titled sections (Who, Traits,
  Past); `lives.Lines` flattens it. Later stages append sections (Mood,
  Ties, Family) and every view picks them up.
- The unit modal has a `life` section kind (`gui.SectionLife`), after
  `identity` in the colony's `unit_modal`; the game supplies its lines
  (`SetUnitLife`, `unitLifeLines`, wrapped to the column).
- The entity inspector shows a Life section for a pod (who sleeps there) and
  a grave (who lies there), and the Wake button.
- The crew list shows "(34 · Expedition)" on each row and the age, origin
  and traits in the detail.

## Stage 1: a job and a day

**The clock.** `lives.Now` (set by `setLivesClock` in `NewWorldManager`)
is the campaign clock as one count (star date * `lives.TicksPerDay` + the
day's tick); `lives.HourOf` gives the hour (0 to 23, 750 ticks each). A day
is 18,000 ticks, five minutes at speed 1 (`clock.TicksPerDay`, the one
constant `history.TicksPerDay` and `lives.TicksPerDay` read; 750 before the
day length plan, `docs/brainstorm/day_length_plan.md`). A person's day is
the star-date day everywhere (ship, planets, background); a planet's own
light keeps its own hour (750 ticks, `MainState.advanceClock`). With no
campaign `lives.Now` is nil and nobody has a day. The tutorial holds
everyone's day at 12:00 (`lives.HeldHour`, `TutorialProgress.ClockHeld`)
until its `workbench` step; jobs apply throughout (see tutorial.md). A person acts about every
10 ticks (initiative), so about 1,800 turns a day.

**Jobs** (`data/lives.json` `jobs`; `lives.Job`): `actions` (queue task
actions), `food` / `no_food` (which crafts), `workplaces` (a job is open on
a level when one stands there: `workerai.OpenJobs`), `stat`, `traits`,
`shift`, `night_shift` (the guard: half its people by name hash),
`default` (the labourer). `Life.Job`, `Life.JobSetBy` ("player" when the
player chose), `Life.JobDay`.

- `workerai.ChooseJob` scores the open jobs under their caps
  (`Campaign.JobCaps` through `lives.JobCap`): aptitude (half a point a
  point of the job's stat above 10; the colonist blueprint has Str, Dex,
  Int and Con 10, so a job starts level and a vessel's or mission's lean
  points tip it; Con was missing, 0, until farmers by choice, 2026-12-13,
  and no one chose Farmer), +3 a liked trait, the queued tasks it
  takes (up to 6), -2 a holder already, +1 the default, -2 a job with
  nothing queued (not guard or cook), -4 the disliked job
  (`lives.Disliked`, a name hash). It runs when someone has no job, their
  job closed, at dawn (`day.dawn`) unless the player set it, and after 60
  idle turns on shift with work queued that is not theirs.
- **Post jobs** (ship stations stages 2a and 2b): the Pilot, Navigator,
  Sensors, Engineer and Life support stand at stations (`posts`, `cover`,
  `cover_idle`); taken by choice only
  while the game says their post wants someone, scored then as six queued
  tasks plus five with nobody in the job; never disliked. See the_ship.md,
  "The bridge and the Engineer" and "Life support".
- `workerai.SetJob` is the player's choice ("" gives it back).
- `pickAffordableTask` takes a filter (`lifeTaskFilter`): a person takes
  only tasks their job takes (`Job.Takes`), plus the player's own move
  clicks; drafted, only attacks. Equip, unequip and rest are assigned
  directly and are never filtered.

**The day.** `lives.PhaseAt` gives work (the shift, moved by `Life.Chrono`:
-1 early riser, 1 night owl, from a name hash, `day.early_shift`,
`day.late_shift`), free (`day.bed_after_work` hours after it) or sleep.
`workerai.TickLife` (from `WorkerSystem` before the state runs) keeps the
job, the hungry mood, wakes a resting person at their shift's start once
half rested, puts interruptible work back in the queue at its end, and on
shift runs a guard's patrol (`guardPatrol`: attacks queued on hostiles
within `day.guard_radius` of the colony centre) or a cook's stock
(`stockMeals`: `cook_meal` at a stove while the settlement's stored meals
are fewer than its people). `lifeIdle` (from the idle state) keeps an off
shift person from queue work: in free time they walk to a seat
(`day.seats`) and count turns there (`day.free_turns`, 144, about a
quarter of the eight hours, earn the mood); in sleeping hours they rest
(the needs system's `assignRestTask`, or the floor), and `keepSleeping`
holds a rested person down until the shift.

**Tiredness.** A person who lives by the day gains a point of exhaustion
every `dayTireTurns` (7) working turns of exhausting work
(`systems.NeedsSystem`, `NeedsComponent.TickTire`), not every turn: a
12-hour shift (900 turns) comes to 128 of 300, under the idle nap roll's
60% even for the lowest max a trait gives (0.8: 144), and a night's six
hours in a bed (45 cycles of 10 points) clears it. A body without a day
(robots, rival camps) tires every turn as before.

**Meals.** A hungry person with food in reach of a dining table
(`day.tables`, `day.table_reach`) walks to it (`eat_table` state,
`HandleEatAtTable`, six blocked turns then eats where they stand) and eats
there (`ate_at_table`). From a locker they take the food into the bag
first, then walk.

**Mood** (`Life.Mood`, `Life.Moods`; `lives.AddMood`, `RecomputeMood`) is
`mood.base` plus the mood traits' `base` shifts plus the reasons
(`mood.reasons`: label, value, ticks; 0 lasts while its condition holds).
Set by: rest ending (`NoteRest`: in a bed or bag, or the floor), a meal at a
table, free time (with `company` or `solitude` from the sociable and loner
traits when others are within 3), no free time (weighed at bedtime),
hunger (while hungry), the disliked job, being drafted (non-guards), a
death within `day.death_radius` (`sawDeath`). `lives.WorkMult` scales
`workStep` (0.8 at 0, 1 at the base, 1.1 at 100).

**Draft.** `Life.Drafted` (the colonist modal): the day is set aside, only
attacks and moves are taken, a guard's patrol runs, a non-guard loses
`day.drafted_to_hit` to hit (`combat.DraftedAim`, two Dex a step) and takes
the `drafted` mood.

**Furniture.** `dining_table` (128,160), `bench` (160,160), `stove`
(192,160, crafting station `stove`, recipe `cook_meal`: 2 biomass, a
`meal`, Food 40, item sprite (96,96)); all buildable in Structures.

**Interface.** The life page gains Day (job, who chose it, hours, now) and
Mood (value, word, reasons). The unit modal's `job` section (`SetUnitJob`,
`MainState.unitJob`, `onJobAction`) lists the open jobs with holders and
caps, "let them choose", fewer or more places for their job, and Draft; for
a person it replaces the task filters. The crew list shows job and mood.

**Rivals and others.** No Life, no day: robots keep chassis toggles, other
races their types, rival human expeditions the old rules.

**Cost.** `TestLivesDayCost`: 30 people aboard, 1500 ticks: 260.6 µs a tick
with the day, 259.4 without.

## Stage 2: ties

**Data** (`data/lives.json` `ties`; `lives.TieRules`): `levels` (highest
first: close friend 70, friend 40, acquaintance 10, stranger, rival -30,
enemy -60), `events` (talk +3, sour_talk -3, worked +1, ate +2, slept +1,
fought +2), `talk_cooldown` (4,500 ticks a pair: a quarter of a day), `talk_reach` (2),
`talk_chance` (34 percent a turn), `clashes` (trait pairs whose talks go
sour), `grief` (friend -10 for 2250 ticks, close friend -20 for 5250),
`near_reach` (3).

**Storage.** `Life.Ties`: `{ID (the other's stable id), Name, Opinion,
LastTalk, Moment}`, one per person met, each side's own view.

**Rules** (`internal/lives/ties.go`). `lives.Event(a, b, event)` moves
both views by the event's amount; `ShiftOpinion` scales a gain by the
person's warmth traits (warm 1.5 times, prickly half). When both views
reach close friend (or enemy) the pair's moment is returned once
(`Tie.Moment`). `GriefFor` is the grief for a tie (loyal multiplies value
and length by its `mult`).

**Where the events come from** (`internal/workerai/life.go`): `talk` in a
person's free-time turn with someone within `talk_reach` who is also at
leisure (free time or eating), the roll from a hash of the pair and the
tick (no draw from the simulation's random source); `ateHere` (others
within 2 at a table); `NoteRest` (others within 4); `sharedWork` every
third turn on shift (same job and action within 3: worked; attacks within
4: fought). `TieEvent` posts the moment through `lives.OnMoment`, which the
game points at the message log and the live Legends events
`became_close_friends` and `became_enemies`.

**Effects.** `friend_near` (+5) with the free-time mood when a friend is
within 3; `enemy_near` (-5) every third turn an enemy is within 3; grief
(`WorldManager.grieve`, from the death hook): every person on the ship and
the loaded worlds with a friend's tie to the dead takes `grief:<id>`
labelled "Grieving <name>", and the tie is dropped.

**Interface.** The life page's Ties section (strongest first, "Asha:
close friend (72)"); the crew list's line of the closest friend and worst
foe (`lives.TieSummary`).

**Cost.** Talk looks at the people within 2 in the person's own turn; the
rest ride on events that already happen or every third turn's neighbours.
No pass over all pairs.

## Stage 3: friction

**Data** (`data/lives.json` `friction`; `lives.FrictionRules`): argue below
opinion -10 with a mood below 40 (-6 opinion each way, `argued` -5); brawl
when both opinions are at or below -40 and a mood is below 30 (2 blows of 3
each, never below 1 health, -10 opinion, `brawled` -10); feud reach 4;
break below mood 15, withdrawn 4,500 ticks (a quarter of a day), break damage 5 within 5.

**Rules** (`internal/lives/friction.go`): `Argues`, `Brawls`,
`FrictionMult` (hothead 1.5, easygoing 0.6, on opinion losses through
`Sour`), `Feuding` (an enemy), `BreakKind`.

**Where** (`internal/workerai/life.go`): a talk (stage 2) that `Argues` is
`Argue` instead (a brawl if `Brawls`; `blow` keeps health at 1 or more;
`noteFoes` posts the enemies moment). A feud: `lifeTaskFilter` passes over
a task within `feud_reach` of a feud enemy's task or tile, and
`nearestSeat` skips a seat one sits by. The breaking point
(`breakingPoint`, every third turn, once a star date: `Life.BrokeDay`):
withdraw (`Life.Withdrawn`: no work until then), binge (a food item from
the bag or the nearest store, eaten at once), pick a fight (`Argue` with
the nearest person within 6), or smash (5 off the nearest structure with
health within 5, never below 1); each falls back to withdrawing when it
cannot happen; `broke_down` (+10) after. `lives.OnTrouble` posts message
lines; a brawl is also the live Legends event `brawl`.

**Player tools** are the existing ones: jobs (and so shifts), beaming one
of them elsewhere, drafting.

## Stage 4: families

**Data** (`data/lives.json` `family`; `lives.FamilyRules`): `pair_days`
3, `childhood` 20 to 30 days (was 40 to 60: 100 to 150 minutes at
speed 1, the owner's review), `birth_gap_days` 5 (was 10: 25 minutes at
speed 1, the owner's review of the day length plan), `birth_chance` 30,
`kin_grief` (-30 for 252,000 ticks, 14 days; withdrawn 18,000, a day), `teen_work` 0.6,
`adult_age` 18, `mind_reach` 6, `child_hunger_ticks` 200, and the
blueprints (`crib`, `toy_chest`, `baby`, `youngster`). Origin `born`
(weight 0).

**The art.** `data/colonist_layers.json` has `child` and `teen` builds (13
sheets each, `people_child_*`, `people_teen_*` in `data/assets.json`) and
`YoungBuilds`; `Manifest.AdultBuilds` (used by `RollLook`) leaves them out.
`babies` (`assets/entities/babies_32x48.png`) draws a baby by skin tone
(`setBabySprite`: the manifest's Bodies order, two frames each). Every
piece is drawn on the young builds too (`TestManifestFitsSheets`; the
child's pack straps were drawn by hand). `crib` (0,160, not
solid) and `toy_chest` (224,160) are buildable.

**Components.** `Life.Born` (`lives.BornAt`: the star tick plus an epoch, 0
for an adult who arrived grown), `Childhood`, `LastChild`, `Kin`
(`components.Family`: id, name, rel, dead), `LookBody`, `LookHair` (a
baby's look until it is layered); `Tie.CloseSince`.

**Rules** (`internal/lives/family.go`): `StageOf` (baby, child, teen by
thirds, then adult), `DaysOld`, `Partner`, `AddKin`, `Inherit` (a trait from
each parent, a third maybe, never an excluded pair), `RollChildhood`.

**Where** (`internal/game/family.go`, `MainState.stepFamily` from both the
live and the background step): once a star date, `pairUp` (both close
friends for `pair_days`, adults, unpartnered, not kin: partners, a Legends
line), `births` (a couple both on the level, the colony fed and housed, a
free crib, the gap, the roll: `bear` makes a `baby` by the crib, named from
a roll seeded by the parents' names and the day, never a name already
aboard; kin both ways, siblings too; a Legends line), `growUp` (`swapBody`
keeps the stable id, name, life, settlement: baby to `youngster`, child to
a `colonist` of the `teen` build and a worker, teen to an adult: Age 18, an
adult build, their own job; `came_of_age` in Legends). Every 10 ticks
`tendYoung`: a young one's hunger, starving like anyone; minded
(`minderOf`: a Minder on shift within reach, else a parent) and hungry, it
is fed from the store; unminded, its parents are `worried`; a child walks
to its minder or the toy chest (`childWander`).

**Elsewhere.** A teen holds Labourer only (`ChooseJob`, `SetJob`) at
`teen_work` (`moodMult`). A Minder on shift walks to the nearest young one
(`mindYoung`) and is chosen only when there are young on the level. A
couple resting within 2 of each other: `partner_near`. A kin's death
(`grieve`): partner, child or parent: `kin_grief` and withdrawn; sibling: a
close friend's grief. A young one's death is a person's death (grave,
Legends). A click on a tile with a person on it picks the person (a baby on
its crib). The crew list lists the young and a summary line (average mood,
couples, young, feuds).

## After play (2026-11-28)

The owner's first play found the crew asleep on the floor the moment the
ship opened. Four changes:

1. **The day starts at 08:00.** `day.start_hour` (8) is added where the
   hour is derived (`lives.HourOf`; `lives.TickOfHour` inverts it). Star
   dates and the off-screen history are not moved.
2. **Six hours of sleep.** `day.sleep_hours` (6) replaces
   `bed_after_work`: bedtime is six hours before the shift starts
   (`lives.Bedtime`), free time runs from the shift's end to bedtime. The
   four hours gone from sleep went to free time, not the shift: work hours
   stay each job's, and free time is where meals, ties and the free-time
   mood happen. A labourer works 8 to 18, is free until 02:00, sleeps
   until 08:00; a cook 6 to 16, free until midnight; a night guard 18 to 6,
   free until noon, asleep until 18:00. Early risers and night owls move the
   whole day.
3. **Bunks.** `ship.BunkSpots`: seven beds in the start room (the only room
   open without digging): three in the back rows (columns 2, 4, 5) and four
   in rows 3 and 4 (columns 1 to 4), each entered from a free tile below,
   clear of the hold, the three doorways and every path (no floor tile is
   shut in; `TestBunkSpots`). Twelve did not fit without blocking doorways.
   `findBed` now passes over beds another worker is sleeping in or walking
   to (`claimedBeds`), and a person awake on a bed's tile steps off it
   (`stepOffBed`: a walker swapped onto it past a sleeper).
   Sleeping on the floor and passing out look the same on screen (both a
   passout task and the sleeping emote); no art was added.
4. **Everyone starts asleep.** `sleepers` is the single total (30);
   `expedition_sleepers` (6): the first six pods hold the ship's own crew,
   of this expedition (the same people stage 0 generated awake, from the
   same seeded draws). `SeedShipCrew` places no one awake for a human run.
   A human run without the tutorial opens aboard (`StartNewExpeditionSized`
   enters the ship) with the message `livesFirstRun`; the tutorial opens on
   the Star Map and has a `wake_crew` step. A woken person steps into the
   start room by the hold and the bunks (not beside their pod, which may be
   sealed). The pod inspector adds Str, Dex, Int and Health with the traits
   applied (`sleeperPreview`, from the raw blueprint: no random draw) and
   "Would lean to" (`workerai.LeanJob`: aptitude and traits among the jobs
   open aboard). The 12-awake cap applies. The total wipe already waits for
   the sleepers. The entity inspector sits high on the screen so its
   buttons clear the tutorial panel.

Tests: the game package's `TestMain` sets `testWakeOnSeed`, a test-only hook
that wakes the first six pods in `SeedShipCrew`, for the tests written when
six started awake; the zero-awake tests clear it (`noWakeOnSeed`).
vmtest: the human-run scripts wait for the ship, `debug wake 6`, and go to
the Star Map.

## Reusable pods (FTL plan, stage 1)

[ftl_travel_plan.md](../brainstorm/ftl_travel_plan.md) stage 1: waking is
no longer permanent. Code: `internal/game/stasis.go`,
`internal/workerai/stasis.go`, `internal/lives/stasis.go`.

**The pod keeps the whole person.** `StasisPodComponent` gains `Body` (the
person's `world.SaveEntity` as JSON, made by `world.EntityToSaveEntity`
when they go in) and `Since` (`lives.Now` then); `Sleeper` is their
`Person` (name, look, life) for the inspector and the wake list. A pod
from the start has no `Body`, and waking makes a `colonist` from
`Sleeper` as before. `WakeSleeper` rebuilds a `Body` (`wakeBody`: stats,
gear, skills, stable id, job, ties, kin, mood as they were), moves their
clocks on by the time asleep (`lives.Slept`: mood reasons' `Until`, `Born`,
`LastChild`, `Withdrawn`, a tie's `LastTalk` and `CloseSince`), and puts
them in the start room as before. A sleeper is on no level, so they eat
nothing, age nothing and run no day.

**Going in.** `WorldManager.SendToStasis(e)` (nearest free pod by steps)
or `SendToPod(e, pod)` gives a person a directly assigned
`task_requests.StasisAction` (`StasisRequest`: the pod's tile and the open
tile beside it, `AX`, `AY`), not interruptible; a resting person is woken,
other work goes back to the queue, a drafted one stands down.
`handleStasisTask` walks them (the pathfinder, else `floodStep`: a flood
over open floor through people, since the pathfinder plans through a bed
and then refuses the plan), gives up after `stasisGiveUp` turns that do not
advance, and beside the pod calls `workerai.EnterPod` (the world manager's
`enterPodHook`), which queues them (`podQueue`); `settlePods` (at the top
of `TickBackground`) puts them in (`PutInPod`). One with no worker (a baby,
a youngster) goes in at once. A pod is claimed while someone walks to it
or waits beside it (`podClaimed`), so two people never pick the same one.
Reach is a flood of the ship's deck (`reachTiles`): a pod behind rubble is
not offered.

**The hull.** The doorway from the start room up to the room above it is
open from the start (`ship.isOpenDoor`) and that room fills first
(`podRooms`), so the crew's own pods can be walked to without digging.
The other doorways are rubble as before.

**More pods.** `stasis_pod` is buildable (`data/build.json`, ship only,
10 metal and 6 crystal, Structures; in the colony doctrine's
buildables). The blueprint now draws the empty look (64,160); a seeded pod
is drawn full by `setPodSprite`. `ship.MaxPods` is only how many the
starting hull places, not a cap.

**Interface.** The entity inspector on an empty pod lists who aboard
could go in (`MainState.podCandidates`): **Who:** cycles them (`ei_pick`),
**Put to sleep** sends one (`ei_sleep`). The unit modal's Work tab has
`[ Return to stasis ]` (action `stasis`, disabled with the reason when no
pod is free or reachable). The Star Map has **All to pods** (`sm_pods`,
above the planetside list; `WorldManager.AllToPods` returns who went and
who was left over) and the ship column's title counts awake and asleep.

**vmtest.** Script `ftl_pods`. State `pods`, `free_pods`, `to_pods`
(names walking to a pod), `entity_inspector.pick`. Targets `inspect:sleep`,
`inspect:pick`, `dash:podsBtn`. `debug stasis <name|all>` sends people
walking; `debug stasis now <name|all>` puts them in at once.

**Not done.** A sleeper's kin are not told of a death while they sleep
(`grieve` walks the levels): they wake not knowing. The pod inspector's
stat preview for a re-slept person is read from the blueprint and their
traits, as for a sleeper from the start, not from their kept stats.

## Exposure (FTL plan, stage 3)

[ftl_travel_plan.md](../brainstorm/ftl_travel_plan.md) stage 3. Code:
`internal/game/exposure.go`; data in `data/lives.json` and
`data/generation.json` `travel`.

**Moments.** `BeginJourney` schedules an FTL hop's exposure moments
(`scheduleExposure`): one every `exposure_every` ticks (9,000, half a day),
never on the last tick, as `TransitEvent`s of kind `exposure` (`Arg` the
moment's number). Regular speed and gates schedule none. At each moment
(`exposure`) everyone with a life awake aboard then (`exposedPeople`, by
name) rolls `exposure_chance` (0.18, times `shieldExposure`: 1 until stage
4) from the journey's own source (`Campaign.JourneyRNG`, salted by the
moment), so a save mid-hop replays the same rolls. A hit draws an outcome
by weight (`outcomes`: shaken 85, marked 15; `rollOutcome`). Someone sent
to a pod before a moment is not exposed at it. Robots are not exposed yet
(stage 5).

**Outcomes** (`exposeOutcome`): **shaken** is the mood `ftl_shaken`
("Slept badly since the hop", -12 for 5 days) and a message line;
**marked** is a mark the person does not have yet, drawn from the
`marked` group (`lives.Mark`: added to `Life.Traits`, its effect applied
now), a message line and the live Legends event `marked_by_hop`. Someone
with every mark is shaken instead. The stage 2 mood `ftl_awake` still comes
to everyone awake at the hop's middle.

**Marks** (`data/lives.json` traits, `group: "marked"`; DRAFT text in the
crew's words): `hears_things` (mood base -6), `fears_the_dark` ("Won't
sleep in the dark": max exhaustion x0.8), `pod_dread` ("Can't bear the
pods": the new effect kind `behaviour`, target `no_pods`: they will not go
into a pod; `canSleep` refuses, `stasisReason` says so, All to pods names
them left over). A mark is never rolled at birth (`rollTraits` skips the
group), never inherited (`Inherit`), never lost. `lives.HasTrait`,
`lives.Behaves`, `Data.Marks`.

**vmtest.** Script `ftl_exposure`. `debug expose <name> shaken|marked|<mark
id>`.

## Farming (farming plan, stage 1)

Two more jobs (see [farming.md](farming.md)): **Farmer** (`tend`,
`harvest` at an `algae_vat`) and **Refiner** (`craft` at the `digester`
only). Jobs gain `stations` (of craft, only recipes at those stations; a
named station is that job's alone: `Job.Takes(action, food, station)`) and
`keep` (no "nothing queued" penalty in `ChooseJob`: the guard, the cook and
the farmer, in place of the guard and cook ids in code). A new work trait
`green_thumb` (work target `farm`) joins the roll, so who rolls which
traits, and the disliked job (a hash over the non-default jobs), moved for
everyone. The cook's stock is `day.meal_recipes` and `day.meal_items`
(algae mash first, then meals). Raw algae and algae mash carry moods
(`ate_raw_algae`, `ate_algae_mash`).

## Wounds (wounds plan, stage 1)

One more job, **Medic** (open while a `treatment_bed` stands, no queued
work: carries the downed and treats wounds on shift), and two mood reasons,
`hurt` (held while wounded, at the wounds' value) and `treated`. Adding the
job moved the disliked-job hash for everyone, as the Farmer and Refiner did.
A downed person runs no day: `TickWounds` spends their turn before
`TickLife`. A wound rides in a pod's `Body` with the rest of the person and
its clocks are the person's turns, so asleep it is paused. See
[wounds.md](wounds.md).

Stage 2 adds a trait group, `wound` (`lives.GroupWound`): the lasting
marks a healed wound leaves (`limp`, `weak_arm`, `scar`, `weak_lungs`).
Like a hop's `marked` group (`lives.Lasting` names both) they are never
rolled at birth nor inherited. Two effect kinds come with them: `walk`
(a mult on walking: `lives.WalkMult`, read by `workerai.WalkSlowed`) and
`none` (a scar). Two mood reasons: `friend_hurt` and `kin_hurt`, labelled
per person as grief is (`id:<stable id>`). Stage 3 adds `sick`, held while
sick at the worst sickness's value.

## The ship's living fixtures (ship stations plan, stage 1)

[ship_stations_plan.md](../brainstorm/ship_stations_plan.md), section 5.
Code: `internal/workerai/places.go`; data `data/lives.json` `places` (and
the new seats and tables in `day`). Every number and label DRAFT. No new
job: the fixtures are the day's seats and tables and the needs' beds,
found and used as those are, with moods of their own on top.

- **Seats and tables.** `day.seats` gains the mess's tables and bench
  seat, the rec room's nine fixtures and the lounge chair; `day.tables`
  the mess table and long table. The step-aside rule (`leisureKeeps`)
  covers them as it does a bench.
- **Mess hall** (`noteMess`, from `ateHere`): a meal beside a
  `places.mess_tables` table with a `places.galley` fixture within
  `galley_reach` (6) of it is `ate_in_mess` (+3, a day) on top of
  `ate_at_table` (+5).
- **Rec room** (`noteSeat`, when free time is earned): at a
  `places.rec_seats` seat, `rec_room` (+3, a day) on top of
  `had_free_time` (+5). `nearestSeat` takes a rec seat before a nearer
  seat fewer than `rec_prefer` (10) tiles nearer.
- **Crew quarters.** A bed (`BedComponent.Owner`, `OwnerName`) is the
  first person's to sleep a cycle in it (`ClaimBed`, from the sleep
  handler) who has no other bed on that level; nobody owns a treatment
  bed, and robots and rival camps never own one. `workerai.BedClass`:
  their own, free (no owner, or the owner not on the level: dead, in a
  pod or away), or another's. `findBed` takes the best class first, then
  the nearest, so a person never sleeps on the floor where they did not
  before; a known bed that is now another's is passed over. Waking in
  one's own bed with a `places.lockers` and a `places.keepsakes` fixture
  within `quarters_reach` (2) is `own_quarters` (+6, a day:
  `noteQuarters`). The inspector says whose a bed is.
- **Small comforts** (`small_comforts`, +2, a day, one reason): waking in
  any bed with a wash unit within `comfort_reach` (4), or earning free time
  in a lounge chair or with a view port within it.

- **Seats out of reach** (the owner, 2026-12-12): a seat with no path, or
  whose path crosses a solid tile (the path search lets a route run
  through rubble at a cost: `path.CrossesSolid`), goes on the person's
  `Life.SeatsOut` until bedtime, and `nearestSeat` passes it over, so
  they try the next seat, or stand where they are. When the first step of the
  only route is the wall beside them, `MoveTowardsTarget` drops the route
  with the refused step; `spendFreeTime` then plans it again (`pathTo`) to
  see where it ran. Before farmers by choice (2026-12-13) it did not, and
  a Farmer left on the far side of the start room's hull wall from the
  nearest table stood the whole evening facing the wall.

Known: a starving person still carries food
to a table first: after `debug hungry` (nearly starving) on the military
ship the crew was gone from the crew list within 250 ticks, as far as the
frames show starved on the way to the mess (the script uses `hungry
soft`; not looked into further).

## The unit modal's tabs

The unit modal's left column is the unit's name (fixed, full width) above a
`minui.TabPanel` (`HUDScreen.colonistTabs`), one scrolling page per tab:
**Who** (identity: Take Control; type and tier; the hive's maturing; the
Life page), **Work** (the job section, or the task filters for robots and
other races), **Status** (stats, needs), **Gear** (equipment). The doctrine's
`unit_modal` sections still decide what is drawn; a tab shows only when its
page has content (a hive body has no Gear), and the tab the player chose
stays chosen across units while it shows (`refreshUnitTabs`). The right
column (Carrying, Available in Storage) is unchanged. The tutorial's
`job:<id>` highlight frames the Work tab until it is open. A row's tooltip
shows only while its tab is chosen (minui v1.16.1: a Tooltip's hidden target
is never hovered). vmtest: state `hud.unit_tabs`, `hud.unit_tab`,
`hud.unit_tooltip` (the shown row tooltip's title); targets
`unittab:who|work|status|gear`; script `unit_tab_tooltips`.

## vmtest

Scripts `lives` (stage 0), `lives_day` (stage 1), `lives_ties`
(stage 2), `lives_friction` (stage 3) and `lives_family` (stage 4). State: `sleepers`
(pods still occupied), crew rows' `age`, `origin`, `traits`, `job`, `mood`,
`drafted`, `phase`, `life_hour`, `hud.unit_jobs` (the job buttons drawn),
`entity_inspector.wake`. Targets `inspect:wake`,
`modal:colonistModal:unitJob_<action id>` (`job:cook`, `job:auto`,
`cap+:miner`, `draft`). `debug wake <n|name>` wakes the first n sleepers (or one by name);
`debug hour <h>` moves the campaign clock to hour h; `debug tie <name>
<name> <n>` runs n talks between two people (negative: sour talks);
`debug mood <name> <v>` gives a person a reason worth v for a day; `debug
argue <name> <name>` has two people argue now; `debug pair <name>
<name>` makes them partners now; `debug birth <name>` has a person and
their partner have a child by a free crib; `debug age <name> <days>` ages a
child and grows them. State `young` (name, stage, days, blueprint). Crew rows carry `ties` (name
to opinion).
`debug focus` specs `sleeper`, `empty_pod`, `person`, `grave`,
`name:<name>`; `debug kill <spec>`.

## The damaged opening (expedition plan, stage 0)

A human run opens with one to three sleepers dead in the crossing
(`killInCrossing`, `internal/game/opening.go`): the pod is replaced by a
`stasis_pod_failed` (not a pod), the sleeper's `Person` goes into a grave
marker beside it (`graveSpot`; place "the ship", cause "in the crossing,
asleep in stasis"), and Legends records `died_in_crossing`. Nobody grieves
them (no one is awake). Pods in the dark rooms carry
`StasisPodComponent.Unpowered` until the drive is repaired: `wakeReason`,
`SendToPod`, `PutInPod`, `FreePods` and the free-pod search refuse them, the
inspector says why, and `ship:pod` passes them over. See
[the_ship.md](the_ship.md), "The damaged opening".
