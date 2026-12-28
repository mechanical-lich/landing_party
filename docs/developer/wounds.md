# Wounds and the Medic

A body that takes a hard enough hit holds a named wound: a kind, a
severity, what made it and the day. Health stays the measure of how close
to death a body is; a wound is what slows it, heals or worsens over days,
and what a Medic treats. This page is stage 1 of
[wounds_sickness_plan.md](../brainstorm/wounds_sickness_plan.md) as built
(its "Stage 1 (as built)" section lists every number and choice) and stage 2,
infection, death of a wound, lasting marks, the Legends and the worry (its
"Stage 2 (as built)"). Stage 3's first two pieces are here too: feeding the
downed, and sickness. The other races' wounds are a later stage.

Code: `internal/wounds` (data and the rules that need no world),
`internal/components/WoundsComponent.go`, `internal/workerai/wounds.go`
(a body's turn, being down, carrying, treating, the Medic),
`internal/game/wounds.go` (news, the person's page, the crew list's
summary). Data: `data/wounds.json`, the Medic's job and two mood reasons in
`data/lives.json`, the treatment bed in
`data/blueprints/structures/furniture.json` and `data/build.json`.

## Who takes wounds

`wounds.Takes(blueprint)`: the blueprints in `bodies` (`colonist` only:
the player's people, teens, rival human expeditions and an observer run's
expedition). Robots, the hive, the autonz, the greys and wildlife take
damage only, as before (stage 4).

## Data: `data/wounds.json`

Loaded once by `wounds.Get` from `wounds.Path` (the game package's
`TestMain` makes it absolute; `wounds.Set` for tests). A missing file
leaves an empty set and nothing takes wounds, so a package's tests that do
not point at it run as before. `Data.Check` validates it. Every number and
text is DRAFT.

| Field | Meaning |
|---|---|
| `bodies` | blueprints that take wounds |
| `wound_at`, `serious_at`, `grave_at` | share of max health one hit must take for a minor, serious, grave wound (a colonist's 20: 4, 7, 10) |
| `kinds` | `{id, name, work, walk, carry, mood}`: what the kind slows, an extra mood value |
| `damage_kinds` | damage type to kind (`bludgeoning` is a creature's natural attack: a cut) |
| `unarmed_kind`, `brawl_kind` | a person's bare hands, a brawl: a break |
| `severities` | mildest first: `slow` (multiplier on what the kind slows), `days` (to step down: minor 1, serious 2, grave 2; 3, 6 and 6 before the day length plan, decision 11), `untreated` (healing rate), `worsen` (daily chance untreated), `infect` (stage 2: daily chance untreated of turning infected), `down`, `mood` |
| `turning` | stage 2: `hungry`, `tired` (exhaustion at `tired_at` of their most), `old` (age `old_age` or more): each multiplies an untreated day's `worsen` and `infect` |
| `infection` | stage 2: `damage` (health an untreated infected day takes), `clear_untreated` (daily chance it clears by itself), `cure_days` (days of curing at the treatment's rate that clear it), `mood` (the hurt mood's extra) |
| `marks` | stage 2: `chance` by the worst severity reached (`serious`, `grave`) plus `infected` if it ever was; `care` multiplies it by the best treatment it had (`none`, `camp`, `plain`, `self`, `medkit`, `medicine`); `by_kind` the marks (lives trait ids) a kind can leave, with weights |
| `min_mult`, `mood_floor` | the floor of the slowing product and of the hurt mood |
| `rates` | healing rate multipliers: `bed`, and a treatment's `medkit`, `plain`, `self`, `camp`, `medicine` (Blood fever's, see Sickness) |
| `turns_per_day` | a body's turns in a day (1,800: the 18,000-tick day at a turn every 10 ticks; 75 before the day length plan) |
| `medkit`, `treat_turns`, `medkit_carry`, `reach` | the Medic's item, work, how many kits fetched at once, how far they look |

## Components

`Wounds` (`components.WoundsComponent`, registered in the factory, saved by
the generic component path): `List []Wound`, `WalkDebt` (a limp's banked
lost steps), `Down`; live only, `CarriedAt` (the level tick a carrier last
held them) and `NoCarryUntil` (after a failed carry). A `Wound` is `Kind`,
`Severity`, `Cause`, `Day` (star date, 0 with no campaign clock), `Age` (the
wearer's turns since it was made), `Heal` (days of healing toward the next
step down), `TreatedUntil` (the `Age` a treatment lasts to: a day),
`Treatment` (`medkit`, `plain`, `self`, `camp`, `medicine`), `Worsened`; stage 2:
`Infected`, `Cure` (days of curing done), `WasInfected`, `Peak` (the worst
severity it reached), `Care` (the best treatment it had). The component
gains `Worry` (the worst it has been since they were last whole: 1 down, 2
infected; 0 once healed) and `Worried` (who has felt the worry, and at
which step), and, live only, `DiedOf` ("an infected cut", set as an infection
kills them).

The clocks count the wearer's own turns, not the star date: a body nobody
steps (in a stasis pod, on a frozen world) is paused, which is the pod's
pause (decision 7) with no code of its own. The pod keeps the component in
its `Body`, so a sleeper wakes with the wounds they had.

`Bed` gains `Treatment` (a treatment bed). `WorkerComponent` gains `MedicDay`
(live only, see the Medic).

## A wound is made

- **A hit:** `combat.Hit`, when health was lost, calls `wounds.FromHit`
  (attacker, target, damage, the star date): no wound for a body that takes
  none, for a killing hit (health 0 or less: the body is dead), or for a
  graze. The kind is `KindOfAttack`: the right hand's weapon's damage type,
  else the attacker's `BaseDamageType`, else `bludgeoning`; a body of
  `bodies` with no weapon is bare hands. The cause is the attacker's name
  (`CauseName`). Several wounds are held at once; a new hit never upgrades
  an old one.
- **A brawl** (`workerai.Argue`) leaves each a minor `brawl_kind` wound,
  their cause the other's name.
- `wounds.Inflict` makes the component if needed, adds the wound, recomputes
  `Down` and calls `wounds.OnWound` (the game: the hurt emote, and for the
  player's people the news of a grave wound).

## A wounded body's turn

`workerai.TickWounds` runs in `WorkerSystem` before everything else a worker
does (before the player's direct control and self-defence):

1. A body with no `Life` (a rival's, an observer run's) has every untreated
   wound treated by its camp (`camp`): it never worsens. A person with a
   life, every tenth turn of their first wound, dresses their own untreated
   serious or grave wounds with a medkit from their bag when no Medic is at
   work on the level (`self`).
2. `wounds.Step`: each wound ages a turn and heals `Rate`/`turns_per_day`
   days: its severity's `untreated` rate, or its treatment's while treated,
   times `bed` while resting on a bed. One that has healed its severity's
   `days` steps down (grave to serious to minor to gone, `Heal` back to 0).
   On each day's turn (`Age` a multiple of `turns_per_day`) a wound not
   treated as that turn began rolls its severity's `worsen` (the global
   random source) and steps up one (serious to grave), then its `infect`
   and turns infected (stage 2); both chances times `StepOpts.Turn`
   (`wounds.TurnMult`: hungry, tired, old). An infected wound does not
   heal: a treated turn cures it (`Cure` grows at the treatment's rate,
   clearing at `cure_days`); an untreated day's turn rolls
   `clear_untreated`, else takes `damage` health (`StepResult.Damage`,
   `Killer`). An infected serious wound can still worsen.
3. Stage 2: `infectionTakes` takes the damage from health; at 0 the body
   is dead (`Dead` added, `DiedOf` named). For a person, each healed wound
   rolls `wounds.MarkChance` and, by `wounds.PickMark`, gains a mark
   (`lives.Mark`: a trait of group `wound`, its effect applied once); and
   `worryOver` gives their friends (`lives.IsFriend`) and kin on the level
   `friend_hurt` or `kin_hurt` once a step (down, infected): when it rises,
   and every tenth turn for one who has come to the level since, while a
   wound is held (`Worried`). Healed, both reset.
4. `workerai.OnWoundChange` (the game: news of a wound turned worse, of
   going down, of being back up; stage 2: turned infected, cleared, a mark,
   a death), and for a person the `hurt` mood at the wounds' value
   (`wounds.MoodValue`, an infection adding its `mood`), dropped once
   healed. A death ends the turn.
5. Down: `lieDown`. A body that is no longer down and still in the `down`
   state goes back to `idle`.

**Slowing.** `wounds.WorkMult` (the cuts' and burns' `slow`, multiplied,
floored at `min_mult`) joins the mood and the suit in `moodMult`, so every
`workStep` slows. `wounds.WalkMult` (breaks): `MoveTowardsTarget` loses a
step when `WalkSlowed` (the lost share is 1 - the multiplier, banked in
`WalkDebt`); the flood step and swaps are not slowed. `wounds.CarryMult`
(breaks) cuts `CarryCapacity`. A limp (stage 2, a `walk` trait:
`lives.WalkMult`) joins the breaks in `WalkSlowed`, wounded or not.

**An infection and sleep.** The sleep cycle gives no health back while
`wounds.Infected` (`handleSleepTask`), and an infected sleeper gets up
once rested though short of health.

## Being down

A grave wound puts a body down (`Down`). `lieDown`, each turn:

- hungry, they eat a food item from their own bag (they cannot fetch any);
  with none, another brings it (see "Feeding the downed");
- resting on a bed (a sleep task on the bed), the sleep task runs there: a
  cycle gives health and rest as any sleep, and `handleSleepTask` does not
  let them off the bed while down;
- otherwise the state is `down`: a task is dropped (put back in the queue
  if interruptible), except a walk to a stasis pod (kept as the wish their
  carrier fulfils); they lie where they are, slowly rested, with the hurt
  emote now and then.

The needs system does not wake a downed person for food. The player's
direct control is refused for someone down, and ends at the next move if
they go down under it (`MainState.rogueDown`). A killing hit still kills
(the open point is recorded in the plan's as-built).

## Carrying

`CarryAction` with a `*task_requests.CarryRequest`, assigned directly (not
queued, not interruptible): `handleCarryTask` walks to the downed person
(the pathfinder, else the flood step), and beside them picks the
destination: the pod of their walk to stasis, else `bedFor` (the nearest
free treatment bed on the level, else the nearest free bed; a bed someone
sleeps in, walks to, or is carried to is taken: `bedClaims`, which the needs
system's bed search now uses too). Each step the carrier takes, the carried
person is put on the tile the carrier left (or a free tile beside them:
`drag`), and `CarriedAt` is stamped. Beside the bed they are laid on it with
a sleep task (`layDown`); beside the pod `workerai.EnterPod` takes them in.
A stair taken brings them to a free tile beside the carrier on the new
level. The carry ends when they get up, die, are already in a bed, the walk
fails to advance for 30 turns, or after 600 turns in all (then nobody tries
to carry them for 750 ticks).

Who carries: the Medic on shift first (`medicRounds`); with no Medic at work
on the level, anyone with a life, awake (work or free time), not down and
idle (`carryWithoutMedic`, from `lifeIdle`). A rival's downed lie where they
are: their camp tends them there.

## Feeding the downed (stage 3, piece 1)

`internal/workerai/feed_downed.go`; data `feeding` in `data/wounds.json`:
`hunger` (past it a meal is brought; 0 turns the whole thing off), `urgent`,
`turns`. It is driven from the downed person's own turn: `lieDown` calls
`feedDowned`, so nothing runs on a level with nobody down.

Past `hunger`, with no food in their own bag (`eatsOwn`; raw food by
`eatsRaw`), and nobody already on the way (`feederOf`), `bringerFor` picks
who goes: not urgent, the Medic if one is at work (`medicOn`), else the
nearest idle, awake person of the settlement within `reach`; urgent, the
best of `bringReady`'s order (free, at interruptible work, asleep, called or
hungry). `canBring` leaves out robots, the drafted, the withdrawn and the
player-controlled. `sendWithFood` puts down what they are at (requeued, or
woken) and assigns `FeedDownedAction` (`bring_food`) with a
`*task_requests.FeedDownedRequest`: not queued, not interruptible, as a carry.

`handleFeedDownedTask`: a meal from the bringer's bag (`mealInBag`) or the
nearest store (`mealStore`, `takeMeal`), the walk, `turns` of work, then
`feedFromHand` (`NeedsComponent.Eat`, `NoteAte`). A failure sets
`NoFoodUntil` (`carryRetry` ticks); what was fetched stays in the bag and is
put away as any surplus.

`WoundsComponent.Food` (`workerai.Food...`) and `FoodBy` say where the next
meal stands, for the page (`downedFoodLine`, `heldWoundLines`). Urgent with
none, nobody or no way: `workerai.OnDownedUnfed`, once a bout
(`FoodAlerted`), which `WorldManager.downedUnfed` posts through `reportOn`.
All of these fields are live only.

People with no life (rival camps, an observer run's) go through the same
code; the alert is for people with one.

## Sickness (stage 3, pieces 2 to 5)

`internal/sickness` (data and the rules that need no world), `data/sickness.json`,
`internal/components/SicknessComponent.go`, `internal/workerai/sickness.go` (a
person's turn of it, the bed), `internal/game/sickness.go` (news, the page).

**Who.** `sickness.Catches`: a blueprint of `bodies` (`colonist`) with a `Life`,
or a prisoner the player holds. Rival camps and an observer run's people have
neither; babies and children are other blueprints.

**The component.** `Sickness`: `List []Sick` (one of a kind: `Kind`, `Severity` by
the wounds' ids, `Cause`, `Day`, `Age`, `Heal`, `TreatedUntil`, `Treatment`,
`Worsened`, `Cared`, `Bad`), `Down`, `Had`, `Dose` and `Clear` (the crossing under
way), `Caught`, `Near` and `NearDay` (below); live only,
`BedFails` and `NoBedUntil`. Made when first needed, so nobody well has one, and
a save from before it loads. Anyone sick is given an (empty) `Wounds` component:
being carried and fed, the worry and `DiedOf` are kept there. Clocks are the
person's own turns: a pod pauses it with no code.

**Its turn.** `TickWounds` runs `tickSickness` after the wounds' step:

1. `RadiationSystem` calls `workerai.Dose` with the health it takes. Off radiated
   ground for `crossing_turns` (the last of their health instead sets `DiedOf` to
   `RadiationDeath`, and on a site `recordDeath` posts the news), the dose gives Radiation sickness by
   `wounds.SeverityFor`, the shares a hit is judged by. Held already, the worse of
   the two stands (`sickness.Give`).
2. An infected wound's untreated day (`StepResult.Damage`) starts Blood fever if
   the person lives. A kind `from` `infection` runs by its wound (`ByWound`): as
   severe as the worst infected wound, never under serious; no roll, no damage of
   its own; over when no wound is infected; treated as the wounds are.
3. `sickness.Step`: a sickness heals its severity's `rate` (its treatment's while
   treated), times `bed_rate` in a bed, and eases a step each `days`. On each
   day's turn it may `climb` (times hungry, tired and old, `wounds.TurnMult`;
   times the treatment's `harm`), and a grave one untreated breaks (`clear`) or
   takes `damage`; treated, it takes the treatment's.
4. The rolls come from `sickRoll`: a source of their own, by the person's stable
   id, the kind, its day and age. Nobody's sickness moves the shared source.

**Sick worlds (piece 4).** `campaign.AirSickness(loc)` works out the kind in a
site's air each time it is asked, and saves nothing: `sickness.WorldAir`, by the
map type (`worlds`), the event its history ends in (`stories`: `toxic_bloom`) and
the location's seed. None within the safe start radius of a landfall
(`firstLanding`), on the Training Ground or on a mission's own world. (The world
with a gate's controls is no exception, though `safeStart` keeps threats off it.)
`WorldManager.addLoaded` sets `Level.Sick` from it, which is not saved either.

**Catching it** (`internal/workerai/catching.go`, `internal/sickness/catching.go`).
`TickWounds` runs `tickCatching` first:

- *From the air* (`AirRisk`: `Level.Sick`, someone who `Catches`, who `CanCatch`
  it, and not `KeepsOutSickness`, which is `ResistsVacuum`): the day's
  `air_chance` spread over the day's turns, so part of a day is part of the chance
  and nothing is counted.
- *From someone near:* anyone with a kind that `passes` and shows marks the level
  (`Level.CatchingUntil`), so a level with nobody catching looks for nobody. Then
  each person's turn within `near.tiles` of one, no wall or shut door between
  (`openBetween`), adds to their `Near` of the day (the star date). The turn that
  makes `near.hours` is that day's one chance, however many are sick.
- *From a burst:* `attack_at` calls `Burst` when a scripted body's blow lands; the
  data's `bursts` name the blueprints.
- *From a raw meal* (piece 5): `NoteAte`, the after of every meal, calls `ateRaw`;
  the data's `raw` names the foods. Each unit eaten is a meal. Someone who
  `Catches` takes a raw food that is not in `raw` first (`riskyRaw`: `firstRaw` in
  a bag, `takeRaw` in a store, `closestStorageWithRaw` for which store); then, and
  for everyone else, one with no eat mood first. A bag still goes before a store.

What is caught goes on `Caught` and does nothing until its kind's `shows` days are
up (`sickness.Showing`); then it begins, minor. Every roll is `sickness.Chance`, a
hash of who, where and when, never the shared source. `once`: nobody in `Had`
catches it again.

**The first case.** `Campaign.NoteAirSickness` records the live event
`first_sickness`, which the Legends tell and `AirSicknessKnown` reads back, so
that the Star Map's line (`airLine`) names it. The event is the only record.

**What it does.** `sickness.WorkMult` (the worst held) joins `moodMult`; the
`sick` mood is held at `MoodValue`; `sleepHeals` is false from serious up. `IsDown`
is a grave wound or a grave sickness, so the carry, the bed, the feeding and the
worry need nothing else. `tires` divides the working turns a point of exhaustion
takes (`tireEvery`: 7 becomes 5). `hungers` divides the turns a point of hunger
takes (`TickHungerBy`: 20 becomes 13). `mark`: a case that was `Bad` (serious) and never
`Cared` for may leave it when it is over.

**Keeping to bed.** `KeepsToBed`: serious, not down, drafted or called, and not
hungry with nothing to eat (they get up and work for food). `TickLife` puts their
work down and leaves them asleep at any hour; `lifeIdle` sends them to `sickIdle`:
a Medic treats themself, what they carry is put away, then `Rest`. `findBed`
offers `SickBed` first, the nearest free treatment bed; then their own as at
night; then the floor. `seekBed` gets someone already asleep up for a treatment
bed as they turn serious, and every hundredth turn while on the floor. Hunger
wakes them as it wakes anyone.

**Radiated ground.** `radiatedWay` (unprotected, and the route crosses it) keeps
the sick from a bed beyond it, and the Medic from a patient on their feet beyond
it (`NoTreatUntil`, 750 ticks). Someone down is gone to.

**Treatment.** `needsTreating` is a wound or a sickness not treated today; the
Medic's rounds, `MedicWanted` and `woundedOn` ask it. `Treat` gives each
sickness a medicine from the Medic's bag, then the patient's (`medicine`), else
treats it without (`plain`). One that runs by a wound takes none itself:
medicine stands in for a medkit on the infected wound of someone with Blood
fever (`medicineStandsIn`), when there is no medkit, as well as one does (the
wounds' own `medicine` treatment; `feverShortOfMedkits` sends for it)
(`sickness.takesMedicine`). A kind with `medicine_from` (Gut rot: serious) is
treated without medicine while it is milder. `handleTreatTask` fetches it
as it does medkits: `fetchSupply`, up to `medicine_carry`, from the nearest store
of the settlement on the level. Nobody treats themself with medicine but a
Medic. Medicine is an item that does not stack, as the medkit is.

**Where medicine comes from.** The recipe `medicine` (2 `feverwort`, workbench,
no tech); the crop `feverwort` (docs/developer/farming.md); 4 in each vessel's
hold (`data/expeditions.json`) and in the default and tutorial holds
(`crewHoldStock`; an observer run's fleet has none); the `medical` loot table
(`data/history/loot.json`), used by old stations
and by the cryo bays of crashed colony ships: an `each` entry with a `stream` of
its own.

| Field of `data/sickness.json` | Meaning |
|---|---|
| `severities` | `work`, `mood`, `rate`, `bed` (keeps to bed), `no_rest`, `down`, `damage`, `clear` |
| `kinds` | `name`, `from` (`radiation`, `infection`, `air`, `food`), `days`, `climb` by severity, `line`, `shows`, `once`, `passes`, `tires`, `mark`, `mark_chance`, `hungers`, `medicine_from` |
| `worlds`, `stories` | the kind and `chance` by map type; the kind by story |
| `air_chance`, `near`, `bursts`, `raw` | the chances of catching it |
| `underfed` | `fed_turns`, `most`, `steps` (below) |
| `treatments` | `words`, `rate`, `harm`, `damage` |
| `medicine`, `medicine_carry` | the item, and how many a Medic takes from the stores at once |
| `bed_rate`, `crossing_turns` | above |

## Underfed (stage 3, piece 5)

`internal/sickness/underfed.go` (the rules), `internal/workerai/underfed.go` (what
it does). A condition, not a sickness: nothing for the Medic to treat.

`NeedsComponent.Unfed` counts hungry turns: up one a turn while `IsHungry`, down one
every `fed_turns` turns fed, never past `most` days' worth. `NeedsSystem` ticks it
beside hunger (`TickUnderfed`), so it stands still wherever hunger does: in a pod, on
a frozen world, under the player's direct control. Only for someone with a life who
`Catches`: not babies or children, prisoners, rivals, an observer run's people or the
other races, whose count stays 0. `UnderfedStep` is how bad it is: its `work` joins
`moodMult`, its `mood` is held as `underfed`, `no_rest` stops `sleepHeals`, and
`worsens` counts as hungry in `turnMult`. `HungerWords` and `UnderfedNote` say it
beside Hunger, `underfedTag` on the crew row.

**The warning before starving** (`warnUnfed`, `internal/game/ship_reports.go`), aboard
the player's ships only, as the "is starving" alert it comes before. From
`feeding.urgent` (80) on, `workerai.NoFoodFor` says why someone has nothing to eat:
`FoodNone`, or `FoodNoWay` when no route goes to the store they would eat from (after
`noWayLooks` looks in a row, since a route may be refused for a moment). Told once
until they have eaten, and it stops a fast forward. Someone down is left to
`downedUnfed`; someone in that state at a load counts as told.

## The Medic and the treatment bed

`treatment_bed` (colony_structures (0, 192), the drawn infirmary bed; 1x1,
solid; `Bed.Treatment`): buildable aboard or on the ground (no `ship_only`
or `site_only`), in the colony doctrine's buildables. `findBed` passes over
a treatment bed for anyone unhurt.

The `medic` job (`data/lives.json`): workplace `treatment_bed`, stat Int,
traits sharp and warm, day shift 8 to 18, `keep`, no queue actions. In
`ChooseJob` it scores +2 a hurt or downed person on the level (up to 6), +5
more with no holder. While the job is open, nobody holds it and someone on
the level is hurt and untreated or down (`MedicWanted`), each idle person
with no player-set job rethinks their job once that day (`MedicDay`).

On shift, idle, a Medic does their rounds (`medicRounds`): carry the nearest
downed person who needs it, else treat the nearest person of the settlement
with a wound not treated today (themself included). `TreatAction` with a
`*task_requests.TreatRequest`: when the patient has an untreated serious or
grave wound and the Medic's bag has no medkit, first to the nearest
container of the settlement holding one, taking up to `medkit_carry`; then
to the patient; `treat_turns` of work (the Medic's Int scales it); then
`workerai.Treat`: every untreated wound is treated for a day, a serious or
grave one with a medkit (the Medic's bag, then the patient's) while there
are any (`medkit`), the rest without (`plain`). The patient takes the
`treated` mood and the heart emote.

## Death, marks and the Legends (stage 2)

- **A death of a wound:** the cleanup's death hook runs as for any death
  (`loreRecorder.recordDeath`): `DiedOf` replaces the last hit as the
  cause, so the grave and the `person_died` Legends line say ", of an
  infected cut". Friends and kin grieve as for any death; the news says
  "Ryn has died of an infected cut".
- **A mark** (`noteMark`): the news, a line appended to the person's
  `Past` ("Star date 12: a cut from a stalker healed and left its mark:
  limp."), and the Legends event `marked_by_wound` (colonist, wound,
  mark; `data/history/events.json`).
- **Rivals** have no life, so no marks, no worry, no Legends; their camp's
  daily care treats every wound, so none turns infected.

## What the player sees

- The unit modal's Who tab and the entity inspector: a Wounds section
  (`wounds.Lines`: "Down: cannot work or walk", then each wound worst first,
  "Burn, grave: a xeno, star date 3301, treated with a medkit").
- The crew list: a row's `[hurt]`, `[down]`, `[down, treated]` after the
  name; the selected person's wounds under their health; a footer of who is
  hurt, down and treated today and the medkits and medicine held aboard and on the site
  in view (`woundSummary`).
- News (`Crew`): a grave wound and the person down, a wound worsened, back
  on their feet; stage 2: a wound turned infected, an infection cleared, a
  mark left, a death of a wound.
- Stage 2: the wound's line says ", infected"; the crew row's tag
  `[hurt, infected]`; the footer counts the infected. A mark is an old
  wound, shown apart: an "Old wounds" section (`oldWoundLines`: the trait's
  name and description) in the Who tab and the inspector, "Old wounds:
  Limp" in the crew list's detail, the row tag `[old wound]`; and among
  their traits.
- Emotes: the red drop (`emotes.Hurt`) for hurt, the green germ
  (`emotes.Infected`) when a wound turns and over the downed while one is
  infected, the heart when treated.
- Mood: `hurt` (the wounds' value while held), `treated` (+5 for a day).
- Stage 3: a Sickness section above Wounds (`sickPage`: "Radiation sickness,
  serious: radiated ground, star date 12, untreated", that they keep to bed, the
  kind's line); "Has had:" under Old wounds; the tag `[sick]`, `[down, sick]`,
  `[hurt, sick]`; "sick n" in the footer; news of falling sick, getting worse,
  going down and getting over it (`sicknessNews`); the green germ as it starts
  and over the downed; a death "of Radiation sickness" where a wound's would be.

## vmtest

Script `wounds`. State `hurt` (name to `wounds`, `down`, `carried`,
`in_bed`), `medkits`, crew rows' `wounds`, `down`, `carried`; target
`row:crew:<n>`; `debug wound <name> <kind> <severity>`. Stage 2: script
`wounds_infection`; `hurt`'s and crew rows' `infected`, crew rows' `marks`;
`debug infect <name>`, `debug mark <name> <mark>`. Stage 3: scripts
`sickness_radiation` and `sickness_blood_fever`; state `ill` (name to `sick`,
`down`, `in_bed`, `keeps_to_bed`, `page`, `health`); `debug sick <name> <kind>
<severity>`, `debug sick <name> day`; script `medicine`, state `medicine` (the
number held, as `medkits`). Piece 4: script `sick_worlds`; state `caught` (name to
kind and how, not showing yet), `selected_location.air`, `map_status`; `debug
sickworld <kind>`, `debug sick chance <air> <near>`, `debug sick <name> show`.
Piece 5: script `food_sickness`; state `underfed` (name to how bad); `debug sick raw
<chance>`, `debug hunger <name> <n> <unfed>`; script `hungry_warning`.

## Tests

`internal/wounds/wounds_test.go` (the rules on a bare component) and
`internal/game/wounds_test.go` (hits, slowing, a downed person carried to a
bed and to a pod, the Medic's carry, fetch and treatment, treatment without
a medkit, self-treatment, the camp's care, the pod's pause, the treatment
bed kept for the hurt, a brawl's wounds, getting up). Each sets up its own
ship and people. Stage 2: `internal/wounds/wounds_test.go` (turning
infected, treatment curing, the odds' multiplier, a mark's chance and
pick, `TestNoMedicResolves`: an untreated grave wound always ends, healed
or dead, with the odds in its log) and `internal/game/wounds_infection_test.go`
(infected with its news and page, treatment stopping it, an infection
killing with the Legends, grave and grief, a mark and its effects, the
worry, the pod's pause, the save). Sickness:
`internal/sickness/sickness_test.go` (the rules, and `TestRadiationSicknessOdds`:
how long it runs and how often it kills, in its log) and
`internal/game/sickness_test.go` (the dose, who catches it, the bed, the carry,
care and feeding, a death, Blood fever, the pod, the saves, and
`TestNobodySickRunsTheSame`). Medicine: `internal/game/medicine_test.go` (the
Medic's fetch and use, what takes none, a tray to a medicine, the wild plant
moving no other, the holds) and `internal/sitescript/loot_medical_test.go`. Sick worlds:
`internal/sickness/catching_test.go` (the rules, and `TestWorldSicknessOdds`),
`internal/campaign/sickness_test.go` (which worlds) and
`internal/game/sick_worlds_test.go` (catching it, passing it on, the pod, the
warnings, the save, the soaks' sites). Food:
`internal/sickness/food_test.go` (Gut rot, the count, the design note's two lives)
and `internal/game/underfed_test.go` (raw meals, what being underfed does and to
whom, the save, `TestRawFoodCrewRunsTheSame`), `internal/workerai/raw_food_test.go`
(which raw food is taken, and by whom) and `internal/game/unfed_warning_test.go`.
