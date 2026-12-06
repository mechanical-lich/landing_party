# Wounds and the Medic

A body that takes a hard enough hit holds a named wound: a kind, a
severity, what made it and the day. Health stays the measure of how close
to death a body is; a wound is what slows it, heals or worsens over days,
and what a Medic treats. This page is stage 1 of
[wounds_sickness_plan.md](../brainstorm/wounds_sickness_plan.md) as built
(its "Stage 1 (as built)" section lists every number and choice). Sickness,
infection, lasting marks and the other races' wounds are later stages.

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
| `severities` | mildest first: `slow` (multiplier on what the kind slows), `days` (to step down: minor 1, serious 2, grave 2; 3, 6 and 6 before the day length plan, decision 11), `untreated` (healing rate), `worsen` (daily chance untreated), `down`, `mood` |
| `min_mult`, `mood_floor` | the floor of the slowing product and of the hurt mood |
| `rates` | healing rate multipliers: `bed`, and a treatment's `medkit`, `plain`, `self`, `camp` |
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
`Treatment` (`medkit`, `plain`, `self`, `camp`), `Worsened`.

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
   random source) and steps up one (serious to grave; a grave wound does
   not worsen in stage 1).
3. `workerai.OnWoundChange` (the game: news of a wound turned worse, of
   going down, of being back up), and for a person the `hurt` mood at the
   wounds' value (`wounds.MoodValue`), dropped once healed.
4. Down: `lieDown`. A body that is no longer down and still in the `down`
   state goes back to `idle`.

**Slowing.** `wounds.WorkMult` (the cuts' and burns' `slow`, multiplied,
floored at `min_mult`) joins the mood and the suit in `moodMult`, so every
`workStep` slows. `wounds.WalkMult` (breaks): `MoveTowardsTarget` loses a
step when `WalkSlowed` (the lost share is 1 - the multiplier, banked in
`WalkDebt`); the flood step and swaps are not slowed. `wounds.CarryMult`
(breaks) cuts `CarryCapacity`.

## Being down

A grave wound puts a body down (`Down`). `lieDown`, each turn:

- hungry, they eat a food item from their own bag (they cannot fetch any);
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

## What the player sees

- The unit modal's Who tab and the entity inspector: a Wounds section
  (`wounds.Lines`: "Down: cannot work or walk", then each wound worst first,
  "Burn, grave: a xeno, star date 3301, treated with a medkit").
- The crew list: a row's `[hurt]`, `[down]`, `[down, treated]` after the
  name; the selected person's wounds under their health; a footer of who is
  hurt, down and treated today and the medkits held aboard and on the site
  in view (`woundSummary`).
- News (`Crew`): a grave wound and the person down, a wound worsened, back
  on their feet.
- Emotes: the red cross (`emotes.Cross`) for hurt, the heart when treated.
- Mood: `hurt` (the wounds' value while held), `treated` (+5 for a day).

## vmtest

Script `wounds`. State `hurt` (name to `wounds`, `down`, `carried`,
`in_bed`), `medkits`, crew rows' `wounds`, `down`, `carried`; target
`row:crew:<n>`; `debug wound <name> <kind> <severity>`.

## Tests

`internal/wounds/wounds_test.go` (the rules on a bare component) and
`internal/game/wounds_test.go` (hits, slowing, a downed person carried to a
bed and to a pod, the Medic's carry, fetch and treatment, treatment without
a medkit, self-treatment, the camp's care, the pod's pause, the treatment
bed kept for the hurt, a brawl's wounds, getting up). Each sets up its own
ship and people.
