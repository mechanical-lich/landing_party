# Day length plan

Status: stages 1 to 4 built (see "As built (stages 1 to 4)" at the end), and the owner's review of the open points (see "After the owner's review (2026-12-06)"). Written 2026-12-05 against dev at ce276e0. The figures in "What exists today" come
from searching the code and from one headless run of the tutorial.

## Goal

A star-date day lasts 5 minutes at default speed, not 12.5 seconds. People
keep a day long enough to watch, and the speed keys make days pass faster.

Owner, 2026-12-05: "a 'starday' of only 12 seconds is too fast as the
default speed. That feels more like something for speed 3."

## What exists today

- **A day is 750 ticks.** The game runs 60 ticks a second, so a star-date
  day is 12.5 seconds. It is one constant in two places
  (`history.TicksPerDay`, `lives.TicksPerDay`), used in 14 files, plus a
  bare 750 in a few more (the lighting clock, the long-hop check, a hive
  and a grey timing) and in the mood data.
- **People live by that day** (`colonist_lives_plan.md`): about 10 hours of
  work, 8 of free time and 6 asleep, so each person goes to bed every 12.5
  seconds. In a headless run on the tutorial planet, three people each
  slept 8 times in 6,000 ticks.
- **The sun runs on another clock.** On a world with day and night, one
  hour of light is 750 ticks, so a lit day is 18,000 ticks (5 minutes):
  people live 24 days for each turn of the sun. Some places (the ship, the
  tutorial planet) have fixed light and no cycle.
- **The speed keys do not move the clock.** Keys 1, 2 and 3 let people act
  1, 2 or 4 times as often per tick. The clock runs 60 ticks a second at
  every speed, so at speed 3 people get four times as much done in a day.
- **Travel has its own fast forward** (40 ticks a frame by choice, 3,000 a
  frame when nobody is awake).
- **Two kinds of number:**
  - counted in days: crop growth, regrowth, travel, families, the rival
    factions' rates between visits;
  - counted in ticks, tuned to a 750-tick day: work, hunger, tiredness,
    mood durations, cooldowns, the factions' timings on a site.

## Design

### 1. The day

- **A day is 18,000 ticks:** 5 minutes at default speed. An hour is 750
  ticks.
- **One constant.** Every bare 750 that means "a day" reads it.
- **People's hours are as they are:** the shifts, free time and sleep
  hours in the data do not change. A night's sleep is 75 seconds at
  default speed.

### 2. Speed

- **The speed keys speed up the clock** (decision 2): at speed 2 the world
  runs two ticks for each one at speed 1, clock included. What people get
  done in a day is the same at every speed.
- **A fourth, faster speed** (decision 6). Draft: 1, 2, 4 and 12 times, so
  a day takes 5 minutes, 2.5 minutes, 75 seconds or 25 seconds.
- **Travel's fast forward stays** for skipping days of a journey.

### 3. The sun

- **Each planet has its own day and night** (decision 3), by its own
  settings, independent of the day people keep. People follow the ship's
  day wherever they are.
- Nothing changes here in this plan. With the default cycle a planet's
  day now happens to be as long as a person's.
- Later, not planned: people adapting to a planet's cycle.

### 4. What follows the new day

Rescaled so each keeps its place in a person's day (decision 4):

| Item | Today | Becomes |
|---|---|---|
| Mood reasons | most 750 ticks (a day); up to 14 days | the same number of days |
| Tiredness from work | sized to a 750-tick day | sized to a full shift |
| Free time for the mood | 6 turns at a seat | the same share of free time |
| Talk and friction cooldowns | a quarter of a day | a quarter of a day |
| Tending the vat | once a day | once a day |
| FTL exposure checks awake | twice a day | twice a day |
| Wound days (`wounds_sickness_plan.md`) | a day is 75 of the person's turns | the real day |

### 5. What stays in ticks

Unchanged in real time, so a day holds 24 times as much (decision 4):

- **Work:** building, crafting, mining, research, hauling.
- **Hunger:** about 3.75 a day today becomes a few meals a day.
- **The factions' timings on a site:** hive larvae, grey doors, raids.

### 6. What keeps its count of days

24 times longer to watch than today (decisions 5 and 7):

| Item | Days | At default speed |
|---|---|---|
| Crops (vat, plots, trays) | 4 to 5 | 20 to 25 minutes |
| Wild plants and fruit regrowing | 4 | 20 minutes |
| A journey | by distance | 5 minutes a day, before fast forward |
| Pairing, births | 3, 10 | 15 and 50 minutes |
| Children growing up | by days old | 24 times slower |

### 7. Rivals

- **Rivals keep pace with the player's people** (decision 8). A colony the
  player is not watching is stepped once a day from per-day rates, while a
  colony on screen works in ticks. With a longer day, a watched colony
  does 24 times as much per day, so the per-day rates rise to match:
  research, growth, starving, refuelling.
- Their timers counted in days (how long a fleet stays, the gap between
  raids, when a sleeping faction wakes) keep their day counts, and so do
  their journeys (decision 12, which replaces the draft reading that
  shrank them).

### 8. What else changes

- **Farming must be rebalanced.** A crop takes 24 times longer to watch
  (decision 5) while people eat at the same real-time rate, so a plot
  yields 24 times less food for the time played. Yields, or how many
  plots a person needs, have to change or farms cannot feed anyone.
- **The soaks:** their lengths and thresholds are in ticks. The same run
  now covers a day or two, not thirty or forty. Every table will move,
  and the thresholds need the owner's review.
- **The tutorial:** its text about the day, the held hour, and any step
  that waits on a day passing.
- **What the player reads:** the date line, the title bar, "N days"
  wherever a duration is shown.
- **Saves** break.

## Stages

1. **The clock and the speeds:** one constant at 18,000; every bare 750
   that means a day; the speed keys stepping the clock; the fourth speed.
2. **A person's day:** moods, tiredness, free time, cooldowns, tending,
   exposure, wound days.
3. **Rivals in pace:** the per-day rates and day timers of every faction's
   step between visits.
4. **Food and the soaks:** farm yields against the longer crop; hunger
   checked over real days; the soaks compared and their thresholds
   reviewed with the owner.

Stages 1 and 2 cannot be played apart: a 5-minute day with tiredness
sized for 12 seconds has people passing out. They are built together.

## Decisions (owner, 2026-12-05)

1. **A day is 5 minutes** at default speed.
2. **The speed keys speed up the clock.** "How it works now is wrong and
   technically cheating."
3. **Each planet has its own day and night settings,** independent of the
   day people keep. People adapting to a planet's cycle is for a future
   update.
4. **The defaults for what follows the day and what stays in ticks:** a
   person's day (moods, tiredness, free time, cooldowns, tending,
   exposure, wound days) is rescaled to the new day; work and the
   factions' site timings stay in ticks; hunger is left as it is.
5. **Crops keep their count of days:** they take about 20 minutes at
   default speed.
6. **A faster speed is added** to the three there are.
7. **Journeys and families keep their counts of days.**
8. **Rivals are scaled to keep pace with the humans.**

Owner, 2026-12-06 (after reading stages 1 and 2 as built):

9. **Soaks cover a few days each:** each soak is lengthened to the days
   what it checks needs (a landing, a launch, a stay ending: about 5 to 8
   days) and its thresholds re-based to that length; about five times the
   run time in all (around 45 minutes) is acceptable. Only the length and
   the thresholds change, for the longer day; nothing else about what a
   soak checks.
10. **Bigger harvests:** each harvest (vat, plots, trays) yields about 24
    times what it did, so a vat or a plot feeds the people a day of play it
    was designed to; the number of plots and Farmers a colony needs stays.
    Crop and regrowth day counts stay.
11. **Wounds heal in about a third of the days:** draft minor 1, serious 2,
    grave 2.
12. **Rivals' per-day rates rise to keep pace (decision 8), but their day
    timers keep their day counts** (how long a fleet stays, the gap between
    raids, when a sleeping faction wakes), and so do their journeys.

## Open for the build

- **How the world runs several ticks a frame** at the higher speeds, and
  what that costs with several worlds stepping in the background.
- **The fourth speed's factor** (draft 12), and whether fast forward in
  travel is still a separate thing.
- **Farm yields** (section 8): the numbers.
- **Regrowth** follows crops here (4 days); the owner named crops only.
- **Rivals' day timers** (section 7): the draft shrinks them with the
  rates; the owner said only "in pace".
- **Wound healing** in real days: a minor wound would take 15 minutes of
  play and an untreated grave one two hours. The day counts may need
  lowering.
- **Mood durations** in days: a one-day mood lasts 5 minutes.
- **The soaks' thresholds** (section 8): which to re-base, by the owner.
- **Children:** growing up 24 times slower may mean no child grows up in
  a run.

## Out of scope

- People adapting to a planet's day and night.
- Changing a planet's own cycle or adding seasons.
- Dropping the daily routine for needs-driven sleep.

## As built (stages 1 to 4)

Stages 1 and 2 were built and checked first (2026-12-05, the sections up to
"Points for the owner" below, kept as they were, with their numbers of
then); stages 3 and 4 followed on the same branch (2026-12-06, "Stages 3
and 4" at the end), with the owner's decisions 9 to 12. Where the two
disagree, the later section stands.

Built 2026-12-05 on branch `claude/day-length-004e41` from dev at 5b72431.
Every number and every player-facing line here is a DRAFT for the owner.

### What was built

**One day.** `internal/clock` holds `TicksPerDay` (18,000) and
`TicksPerHour` (750); `history.TicksPerDay` and `lives.TicksPerDay` both
read it (`clock` imports nothing). Every use of the day (the campaign clock,
journeys, crops, regrowth, families, wounds' day through their data, the
long-hop check, the default exposure spacing) follows. A level's lighting
hour stays 750 ticks, named `lightHourTicks` in `main_state.go` (decision 3);
with the default cycle a lit day is now as long as a person's.

**The speed keys run the clock** (decision 2). Keys 1 to 4 set
`speedFactors` (`internal/game/speed.go`): 1, 2, 4 and 12 ticks a frame.
`MainState.stepFrame` runs the whole tick body N times a frame (the live
level, `TickBackground`: the campaign clock, the ship, the background
worlds, a journey; the level's light clock and the quests' 30-tick check),
stopping early when the clock stops, then a fast-forwarded journey's extra
ticks. The Star Map runs the same factor (`WorldManager.stepDashboardFrame`).
The speed lives on the `WorldManager` (one clock everywhere; not saved: a
loaded game starts at 1) or, with no campaign, the level. The old meaning is
gone: `initiativeSystem.Speed` stays 1, so people act once every 10 ticks at
every speed, and Rogue mode's turn is the controlled body's whole period at
any speed. The marker by the message log (the pause marker's place) reads
"SPEED x12" above speed 1 and is hidden at 1 (so no existing frame moved);
the window title ends "Speed:x1". The planet generator tool gets an x12
button and key 4 (`PlanetLab.StepFrame`).

**What runs per frame, not per tick.** The HUD refresh, the task purge and
the lore upkeep run every 30 frames (they ran on `tick%30`, which a frame of
12 ticks steps over); the quests' periodic check and the light clock stay
per tick.

**A person's day** (decision 4, section 4): mood reasons, mission moods,
grief and kin grief last the same number of days (ticks times 24); the talk
and friction cooldowns are a quarter of a day again; a vat's tend lasts a
day; the free time for the mood is the same share of the free hours; FTL
exposure moments are half a day apart; a wound's day is the real day.
Tiredness: a person who lives by the day (a Life and the campaign clock)
gains a point of exhaustion every 7 working turns (`dayTireTurns`,
`NeedsComponent.TickTire`) instead of every turn; a body without a day
(robots, rival camps, the sandbox) tires as before, so the rivals' and the
observer soak's work rates are untouched by it.

**Left in ticks** (section 5): work, building, research, crafting, hunger
(`HungerRate`, `child_hunger_ticks`), the hive's, autonz's and greys' site
timings (`greyDoorDelay` 750, now an hour; `HuntTicks` 750; larva and pod
timers), the carry retry (750).

**vmtest.** New debug commands `dayend` (the day turns on the next tick),
`speed <1-4>`, `station <blueprint>` (opens a station's crafting modal, as a
click would, when a person stands on it), `hold <blueprint> <n>`; new state
`speed`, `speed_text`, `star_tick`, `crew_phases`. New script `day_length`:
four land on the start site; key 4; at x12 the six awake work, take free
time, all rest for the night (on the floor on the site, in bunks aboard) and
are at work again the next morning, a day on (1,500 frames); key 1 back.
Nine scripts changed for the longer day (below, "Checks").

**Tests.** `TestDayLengthIsOneConstant`, `TestSpeedRunsTheClock` (a day is
18,000 frames at speed 1 and 1,500 at x12, each person's turns in the day
the same within 2%, initiative speed 1), `TestPersonWorksTheShiftAndSleepsOnce`
(two days at x12 aboard, everyone given a 12-hour shift's tiredness at free
time: nobody lies down outside their sleeping hours, everyone sleeps each
night, starts the next shift at 0), `TestTiredBodyLastsAShift` (systems: a
12-hour shift without collapsing and under the nap roll for any trait; a
body without a day as before), `TestHungerOverARealDay` (logs meals a day).
Tests that counted days by 750 use the constant or, for a site waiting on a
day's event, `stepDays`/`flyDays` (the clock put at the day's last tick,
then 750 ticks of site play), so the game package still runs in about 60 s.

### Every number

| What | File | Old | New |
|---|---|---|---|
| Ticks in a star-date day | `internal/clock/clock.go` (`history`, `lives` read it) | 750 (in two places) | 18,000 |
| Ticks in an hour of a person's day | derived | 31.25 | 750 |
| A level's lighting hour | `internal/game/main_state.go` `lightHourTicks` | 750 (bare) | 750 (named) |
| Speed keys | `internal/game/speed.go` `speedFactors` | keys 1-3: initiative x1, x2, x4 | keys 1-4: ticks a frame 1, 2, 4, 12 |
| Fast forward, player's choice | `data/generation.json` `ff_ticks_per_frame` (and the default in `transit.go`) | 40 | 960 |
| Fast forward, nobody to play | `auto_ticks_per_frame` (same) | 3,000 | 72,000 |
| FTL exposure moment spacing | `exposure_every` (default `history.TicksPerDay / 2`) | 375 | 9,000 |
| Long-hop check | `internal/game/strange.go` | `LongHopDays*750` | `LongHopDays*history.TicksPerDay` |
| Save version | `internal/campaign/campaign.go` `CampaignVersion` | 20 | 21 (older refused) |
| Mood reasons with a length (21 of 27) | `data/lives.json` `mood.reasons.*.ticks` | 375 to 10,500 | times 24: 9,000 to 252,000 (same days) |
| Mission moods (12) | `data/expeditions.json` `*.mood.ticks` | 2,250 and 3,000 | 54,000 and 72,000 |
| Grief by tie | `data/lives.json` `ties.grief` | 2,250 / 5,250 | 54,000 / 126,000 |
| Kin grief | `family.kin_grief` | 10,500, withdrawn 750 | 252,000, withdrawn 18,000 |
| Talk cooldown | `ties.talk_cooldown` | 187 | 4,500 |
| Withdrawn after a break | `friction.break_ticks` | 187 | 4,500 |
| A tend keeps a vat growing | `farm.tend_ticks` | 750 | 18,000 |
| Next tend queued before that runs out | `farm.tend_lead` | 250 | 6,000 |
| Turns at a seat for the free-time mood | `day.free_turns` | 6 | 144 |
| Working turns a point of exhaustion (a person with a day) | `internal/systems/NeedsSystem.go` `dayTireTurns` | 1 | 7 |
| A wound's day in a body's turns | `data/wounds.json` `turns_per_day` | 75 | 1,800 |
| Hive larvae a day between visits | `internal/campaign/faction_hive.go` `stepDayTicks` | 750 (bare) | 750 (named; stage 3) |
| Grey cockpit door delay | `faction_greyish_settle.go` `greyDoorDelay` | 750 (a day) | 750 (an hour; site timing) |

> **Note, 2026-12-23:** Save version numbers up to 21 in this plan are from
> before the numbering was restarted at 1 (04eaf21, 2026-12-13). The code's
> `CampaignVersion` is 16 today.

Unchanged on purpose: `MaxExhaustion` (300), `sleepRecoveryPerCycle` (10),
the nap roll (60%), `HungerRate` (20 turns), `child_hunger_ticks` (200),
every crop, regrowth, travel and family day count, every faction per-day
rate.

### Choices on the open points

- **Several ticks a frame:** the whole tick body N times (above). Cost,
  measured headless (no drawing) on this machine with three staffed worlds
  loaded (the cap; the live one and two in the background, the observer
  director playing each) and the ship: speed 1 0.6 ms a frame, x2 1.3, x4
  2.6, x12 8.8 ms (worst frame 35 ms); with twelve awake aboard too, x12
  10.5 ms (worst 32). The frame budget at 60 frames a second is 16.7 ms, so
  12 holds on average with drawing; a pathfinding spike drops a frame or two
  (the clock then runs a little under x12). The background budget is per
  `TickBackground` call (2), so at xN the background worlds share 2N ticks
  a frame: with more than two staffed away worlds they fall behind the clock
  by the same share as at speed 1 (the owed cap still drops the excess).
- **The fourth speed:** 12, the draft.
- **Fast forward stays** separate from the speed keys, its caps scaled 24
  times so a day of a journey would take as many frames as before; in
  practice both run into the 14 ms frame budget first. Measured: with three
  awake aboard about 300 ticks a frame (vmtest guest), a day in about 60
  frames, a second, where it was about 19 frames; with nobody to play about
  3,500 ticks a frame (3.9 µs a tick), a day in about 5 frames, where a
  frame ran four days. A 24-day regular journey asleep takes about 2
  seconds, not a fraction of one.
- **Tiredness:** the plan said "sized to a full shift". Built by slowing how
  fast a person with a day tires (1 point per 7 working turns) rather than
  raising `MaxExhaustion`, so bodies without a day (rival camps, robots,
  the sandbox) keep their work and rest rhythm exactly. 7 is the smallest
  whole number that keeps a 12-hour shift (the guard's) under the nap roll
  for the lowest max a trait gives (`fears_the_dark`, 0.8: 240, roll at
  144: 900/7 = 128). The night's sleep (450 points) clears a day's work.
- **Free time:** 144 turns, about a quarter of eight hours' 600 turns, as 6
  turns were of the old 25.
- **Wound days** point at the real day; the day counts are unchanged, so
  healing takes 24 times longer to watch. Real times at speed 1 (a day is 5
  minutes; divide by 12 at x12), healing from the severity to gone:

  | Wound | Untreated | Untreated, in bed | Treated daily by a Medic | Treated daily, in bed |
  |---|---|---|---|---|
  | Minor (3 days) | 15 min | 10 min | 12 min | 8 min |
  | Serious (6 days, then minor) | 75 min | 50 min | 27 min | 18 min |
  | Grave (6 days, then serious, minor) | 195 min | 130 min | 42 min | 28 min |

  Rates from `data/wounds.json`: untreated 1, 0.5 and 0.25 a day by
  severity; a Medic's treatment uses a medkit on a serious or grave wound
  (2 a day) and treats a minor one plain (1.25); a bed multiplies by 1.5.

  Before, the same counts took 12.5 seconds a day (a grave wound left in bed
  untreated: 5.4 minutes). A grave wound puts the body down, so it is in a
  bed whenever someone could carry it.
- **Hunger** over a real day (`TestHungerOverARealDay`, aboard at x12): 69
  to 89 hunger points a person, 2.1 meals of 40 a person a day (1.7 to 2.2).
  With the 750-tick day it was about 3.75 points, under a tenth of a meal.
  Not retuned.

### What differs from the plan and why

- Tiredness is a slower rate for people with a day, not a bigger budget
  (above), so no rival or observer soak moves by it.
- The tutorial's text said the clock "held at mid-morning"; the held hour
  is 12, so it now says midday (`data/tutorial.json`, `docs/player/tutorial.md`).
- A per-frame cadence for the HUD refresh, task purge and lore upkeep (the
  tick cadence skips at x12).
- The speed is not saved.

### Knowingly out of balance until stages 3 and 4 (resolved below)

- **Rivals between visits** (stage 3): a colony on screen does 24 times as
  much in a day as a rival stepped once a day from per-day rates. The
  factions' daily step is unchanged: the history-dump comparison is
  identical to dev. The hive's larvae a day keep the old 750 ticks
  (`stepDayTicks`) for the same reason.
- **Farm yields** (stage 4): a crop takes 24 times longer to watch (20 to 25
  minutes at speed 1) while people eat 2.1 meals a day.
- **Food on an awake journey** (stage 4, the same cause): a journey keeps
  its days and hunger its ticks, so three awake on the opening's 12-day trip
  eat about 86 rations against the hold's 20 (the hold takes only 16 more)
  and starve. `TestOpeningFirstTripFood` logs the awake case instead of
  failing; `TestTutorialWalkthroughAwakeHop` is skipped (three awake arrive
  having eaten the pad's food, and the haul-food step has none);
  `expedition_opening` and `ftl_journey` end their awake regular journeys
  with `debug arrive`.
- **The soaks** count ticks, so the same run covers about one day, not
  twenty-six (below).

### Known problems

- **The start room's idle crowd.** People on shift with no work now stand
  still for hours (they once went to bed within a minute), and the
  pathfinder's known crowd limit leaves a Farmer, a Medic or a Crafter unable
  to reach a tray, a patient's bed or a bench until the crowd leaves. Seen
  in `TestFarmTrayAboard` (now runs up to a day), `wounds` (the Medic waited
  hours two tiles from the patient), `materials` and `farming`. Not fixed
  here: a follow-up for the pathfinding or an idle wander.
- **Tutorial metal.** The hull breach's Patch, worked by a Labourer on shift
  aboard, can take the 2 metal the player packed; the `land_cargo` step then
  has nothing to send and the last step's locker needs 2 metal. More likely
  now the crew are on shift aboard for hours. The script adds 2 metal to the
  hold. Owner's decision: a separate metal for the Patch, or the step's text.
- **A click on a station** with a person standing on it opens the person.
  Scripts use `debug station`; in play the player waits or clicks elsewhere.
- **The `tireless` trait** (max exhaustion x1.25) now matters only for long
  drafted or no-clock work: nobody nears 300 in a day.
- A frame at x12 can run long on a pathfinding spike (above).

### Checks

All on the final code of the branch, against dev at 5b72431 run the same
way from a worktree of it.

- `make test`: passes (game package 521 tests, about 61 s; campaign 162).
  `TestTutorialWalkthroughAwakeHop` is skipped (food, above).
- `make vmtest-all`: 71 scripts pass (70 on dev plus `day_length`), 127 s
  and 149 s in two runs against dev's 119 s (one run). Scripts changed for the longer day: `lives_day` (the
  hour check waits an hour), `factions_greyish_warship` and `observer`
  (`debug dayend` for each day they wait on), `farming` (`debug hour 9`
  before the Farmer is sent to labour, `debug speed 4` while the tray is
  sown and the plot harvested, the harvest checked by the plot no longer
  ripe), `materials` (`debug station` for the workbench and smelter),
  `wounds` (`debug hour 5` once Ryn is in bed, `debug hour 9` before Dax's
  cut), `tutorial` (2 metal into the hold before `land_cargo`, `debug speed
  4` for the last build), `expedition_opening` and `ftl_journey` (`debug
  arrive` for the awake regular journey).
- `make vmtest-check`: ok.
- History dump (`HFACTIONS=0,1,2,3 HFSEEDS=1-5 HFDAYS=100`): identical to
  dev, as it must be: the factions' daily step is unchanged.
- `make soak`: six pass, two fail their thresholds; run with `make -k` on
  the eight targets, 595 s and 615 s in two runs (identical tables) against
  dev's 500 s. The same 20,000 to 30,000
  ticks are now one to one and two thirds days, not 26 to 40. By soak:

  | Soak | Dev | This branch | Why it moved | Threshold |
  |---|---|---|---|---|
  | observer | lab and first research at 2,350 to 3,900 ticks; 8 to 9 builds | lab and research at 1,100 to 1,600; 9 to 12 builds (stairs down, a tunnel); all alive | the director's crew (a Life each) now work most of the run in one long shift instead of going to bed every 750 ticks; work itself is in ticks | passes |
  | expedition | every seed lands (tick 2,999 for 8, 8,999 and 11,249), 6 alive, 12 builds, day 26 | no seed lands, day 1 at the end | the expedition's jump lands on day 4: one day passes in 20,000 ticks | **fails**: 10 of 10 never landed (at most 2 may); 10 of 10 ended with fewer than 3 alive (at most 2 may: the count is of the landed colony) |
  | autonz | prints by type 1 to 7 a node seed; shares 0.49 to 0.96 | prints 0 to 2 a node seed; shares 0.52 to 0.98, converts similar | conversion is in ticks (unchanged); prints and the stage wait on daily steps, of which one runs | passes (misses node 1, hub 1, as dev) |
  | hive | 0 starved; great nest at 1,500 to 3,750, first launch 3,750 to 7,500, 0 or 1 launches | 3 to 8 starved a seed; great nest at 18,000 (the day's turn), no launch; lichen and population as dev | the stage (great nest, spire) moves on the daily step, one in the run; the bodies eat by the tick while the plants they chop regrow in days (4 days, now 72,000 ticks) and the hunts fall from 441 to 775 to 120 to 482 | **fails**: 10 of 10 missed, on "at most one starved" (at most 2 seeds may miss) |
  | greyish | stay ends at 22,500 (30 days); techs to hull_plating; 7 to 12 alloy refines | stays never end in the run; salvage_rigs only; 0 to 4 refines | the stay and the research and refining run on daily steps; a day passes once | passes |
  | hive run | 0 or 1 starved; spire at 9,600 to 17,400, first launch soon after | 4 to 8 starved; spire at 19,020 to 21,900, no launch in the live run; Tier 1 to day 150 as before | as the hive soak | passes (its threshold is a loss in the live run) |
  | autonz run | spire at 750, first launch 1,500 to 21,750 on half the seeds | spire at 18,000, no launch | the spire on the daily step | passes |
  | grey run | 3 of 3 alive on every seed | identical | | passes |

  Recommendation for the owner (stage 4, with the rivals' pace of stage 3):
  measure the soaks in days, not ticks (`SOAKTICKS` and the rest times 24,
  or a days count), since a soak exists to see days of play; and re-base
  the hive's starvation threshold only once stage 3 has put the hive's
  daily steps and regrowth in pace with its hunger. No threshold was
  changed here.

### Points for the owner

1. The two failing soak thresholds (expedition, hive): soak length in days,
   or re-based thresholds, after stages 3 and 4.
2. The tutorial's metal: the breach's Patch can take the packed metal
   (Known problems).
3. Awake journeys starve their crew until food is rebalanced (stage 4); the
   awake-hop tutorial test is skipped until then.
4. The start room's idle crowd blocking work (a follow-up, not this plan).
5. Wound healing in real time (the table above): keep the day counts, or
   lower them.
6. The fourth speed at 12 (frame cost above) and fast forward's real time
   (a day of an awake journey takes a second, a 24-day sleeping journey two).
7. Draft text: "SPEED x12", the controls page's Time section, the window
   title's "Speed:x1".

## Stages 3 and 4 (as built, 2026-12-06)

### What was built

**Stage 3, rivals in pace** (decisions 8 and 12). A rival's rates between
visits were tuned against 750 ticks of live play (the day before this plan;
Tier 1 pace goldens and the soaks' Tier 1 columns compare them with a live
site). So rather than multiply each rate, a star-date day now runs 24 work
steps of 750 ticks (`campaign.workStepTicks`, `workSteps`; `faction_hive.go`):
in `stepPresence` growth and starving, the convert economy's work, the
hive's larvae, biomass and resin tally, stage-up, research and assimilation
and the Tier 1 rebuild; in `stepShip` a landed ship's growth, digging,
refuelling, research and assimilation. The factor is 24 for every rate, by
derivation (18,000 / 750), not measured rate by rate: each rate keeps its
meaning per 750 ticks of work, and the work step reproduces the old daily
step exactly (growth compounds step by step, several techs can be learned
in a day). The day's timers run once a day and keep their day counts
(decision 12): the spread and its cooldown, a lost launcher's regrowth, a
landed ship's stay, a dormant presence's wake day, flights and journeys, a
mothership's one ship a day. A loaded site's presences reconcile (stage,
conversion) and try their launch at each work step too
(`WorldManager.TickBackground`, `campaign.WorkStepTicks`), not only when the
day turns: a live hive's great nest and launch came at the day's turn
(18,000 ticks) after stage 1 and come at their old ticks again.

Measured against the live sites in the full soaks: a live hive fills its
capacity in about 20,000 ticks, Tier 1 in about a day (both about a day,
as before); a live grey camp fills its hold in 10,500 to 82,500 ticks (0.6
to 4.6 days), Tier 1 in a day or two. Neither was matched closer.

**Stage 4, food.** Harvest yields 24 times (decision 10): a vat 288 algae
(12), grain 288 (12), tuber 240 (10), gourd 192 (8); seed back unchanged.
Every vessel's hold carries 120 algae more (`data/expeditions.json`; the
tutorial uses the colony vessel, the opening too): raw, about what three
awake eat on a 12-day journey. Wound days a third (decision 11): minor 1,
serious 2, grave 2 (3, 6, 6).

**Soaks in two sizes** (decision 9 as changed 2026-12-06): quick per change,
full before dev goes to main. Makefile `soak-full` and
`soak-full-<doctrine>` (`LP_SOAK_FULL=1`); docs/developer/factions.md "The
soaks". The rivals' trip to the soak's site is no longer stepped by Tier 1
in the hive, autonz and greyish soaks' set-up (`travelUnstepped`): with a
day of 24 work steps the trip's days would grow the placed presence to its
capacity before the level is built, which is not the start those soaks
describe.

### Every number (stages 3 and 4)

| What | File | Old | New |
|---|---|---|---|
| Work steps in a rival's day | `internal/campaign/faction_hive.go` `workSteps` | 1 (the 750-tick day) | 24 (750 ticks each) |
| Hive larvae a step | `faction_hive.go` | `750/every` a day | `750/every` a step (24 a day) |
| A loaded site's live reconcile | `internal/game/world_manager.go` | once a day | every 750 ticks |
| Vat yield | `data/lives.json` `farm.yield` | 12 | 288 |
| Grain, tuber, gourd yields | `farm.crops[].yield` | 12, 10, 8 | 288, 240, 192 |
| Algae in every vessel's hold | `data/expeditions.json` `hold.stock.algae` | none | 120 |
| Wound days: minor, serious, grave | `data/wounds.json` `severities[].days` | 3, 6, 6 | 1, 2, 2 |
| Quick soak lengths | `Makefile`, the tests' defaults | 20,000 / 30,000 / 30,000 / 22,500 / 30,000 | unchanged |
| Full soak lengths | `Makefile` `FULL_*` | (none) | observer and expedition 108,000; hive 90,000; autonz 90,000; greyish 144,000; run soaks 90,000 live |

**How many a farm feeds**, at the measured 2.1 to 2.2 meals a person a day
(`TestHungerOverARealDay`): a vat 288 algae in 4 days, 72 mash a day, about
32 people; a grain plot or tray 28.8 meals a day, about 13; tuber 30, about
13.6; gourd 24, about 11. In real time this is what they fed with the
750-tick day. The farming plan's own figures (a vat about 3.2 people, a
plot about 1.3) assumed a person eats 37 food a day, a point of hunger
every 20 ticks; the code adds one every 20 turns (200 ticks), so people ate
a tenth of that, and still do per tick. Matching the plan's figures at 2.2
meals a day would take about 2.4 times the old yields, not 24.

**Wound healing at speed 1** (a day 5 minutes; divide by 12 at x12):

| Wound | Untreated | Untreated, in bed | Treated daily by a Medic | Treated daily, in bed |
|---|---|---|---|---|
| Minor (1 day) | 5 min | 3.3 min | 4 min | 2.7 min |
| Serious (2 days, then minor) | 25 min | 16.7 min | 9 min | 6 min |
| Grave (2 days, then serious, minor) | 65 min | 43.3 min | 14 min | 9.3 min |

### History dump against dev

Moved, as it must: a day is 24 work steps. Rival factions 1 to 3, seeds 1
to 5, 100 days: a hive fills its capacity in about a day (22 to 24 by day
10, where it was 5); its first shot comes 1 to 2 days after arrival (28 to
37 before), still waiting on the cooldown between shots; 2 to 4 presences by
day 100 (2 to 3), and populations to 90 (46). Some broods die on hazard
sites within a day where they lingered. `TestFactionPaceRivalOne` re-pinned
(day 40: 1 to 2, was 1; day 100: 1 to 4, was 1 to 3; day 300: 3 to 21, was
8 to 15; five of six seeds with two at day 100, as before); the greyish
pace golden rewritten (landings by day 300: 45 to 83, were 16 to 32: holds
fill in a day, so stays are short and ships land more often).

### Hive starvation

After stage 3, within the quick hive soak (30,000 ticks) and a 2-day run:
gone (0 starved on every seed; it was 3 to 8 after stage 1). Over five
days (the full soak) a live hive of 22 to 24 starves to 2 to 4 (17 to 23
starved a seed), and the hive run soak's live hive the same (19 to 22). This
is not the day length: dev at 5b72431, the 750-tick day, run the same
90,000 ticks, starves 14 to 23 a seed, and with plants regrowing on the old
clock (a test run) this branch starves the same. A live hive of that size
cannot feed itself on a site for days; the old soak ended at 30,000 ticks,
before it showed. It needs the owner (the hive's food economy), so the full
hive soak fails on it.

The observer soak's colony is the same: over six days (108,000 ticks) all
four starve between ticks 26,000 and 38,000 on every seed; dev the same
run, 24,000 to 30,000. The settlement director does not secure food for a
party of four beyond its first day.

### The soaks: lengths and thresholds

Every threshold, both sets. No threshold value changed: the quick set keeps
today's lengths, so its thresholds hold; the full set's thresholds are the
same values, now applied over days. The one change is where a check lives.

| Soak | Threshold | Old | Quick | Full | Why |
|---|---|---|---|---|---|
| observer | a director bed by tick | 5,000 | 5,000 | 5,000 | work, in ticks |
| observer | a storage container by tick | 8,000 | 8,000 | 8,000 | work, in ticks |
| observer | a research order by tick | 15,000 | 15,000 | 15,000 | work, in ticks |
| observer | seeds missing a milestone, at most | 2 | 2 | 2 | unchanged |
| observer | alive at the end, at least (at most 2 seeds under) | 3 | 3 | 3 | survival; over six days the full set fails on it (above) |
| expedition | seeds never landed, at most | 2 | not checked | 2 | the landing is on day 4: days, so the full set's alone |
| expedition | the expedition alive at the end, at least (at most 2 seeds under) | 3 | not checked | 3 | the landed colony: the full set's alone |
| expedition | fuel never under the reserve after a jump | any fails | any fails | any fails | unchanged |
| autonz | a node's population at least, a hub's | 4, 9 | 4, 9 | 4, 9 | unchanged |
| autonz | converted share rise at least | 0.05 | 0.05 | 0.05 | unchanged |
| autonz | a cogitator by tick, an assimilation entry by tick | 15,000, 10,000 | same | same | work, in ticks |
| autonz | misses of one start, at most; any raid or wipe | 2; fails | same | same | unchanged |
| hive | lichen rise at least; population held; a pod opened; starved at most | 0.05; yes; yes; 1 | same | same | "starved at most 1" is "nobody starving over days" in the full set, which fails on it (above) |
| hive | seeds missing, at most | 2 | 2 | 2 | unchanged |
| greyish | an armory by tick | 3,000 | 3,000 | 3,000 | work, in ticks |
| greyish | misses of one start, at most | 2 | 2 | 2 | unchanged |
| hive run, autonz run | a loss inside the live run fails | yes | yes | yes | unchanged |
| grey run | a wiped crew fails | yes | yes | yes | unchanged |

Results, on the final code: quick set all eight pass, 519 s (dev, the
same lengths: 500 s); full set six pass, observer and hive fail as above,
2,672 s (44.5 minutes). The full tables: expedition every seed lands by
day 4 and lives (where 20,000 ticks no longer reach a landing); autonz,
greyish and the run soaks pass with their usual misses (autonz: node 1,
hub 1); greyish rows end at lift-off on a full hold at 10,500 to 82,500
ticks; the hive run's live hive launches at its old ticks and then starves
(19 to 22), which its threshold (a loss) does not count.

### Checks (stages 1 to 4, final code)

- `make test`: passes (see the report for the run's time). 
  `TestTutorialWalkthroughAwakeHop` un-skipped and passing;
  `TestOpeningFirstTripFood` asserts again and passes (three awake reach the
  landfall alive on seeds 1 to 3).
- `make vmtest-all`: 71 scripts pass. Changed for stages 3 and 4:
  `expedition_opening` and `ftl_journey` (the `debug arrive` workaround
  gone, the awake journeys played; the opening stocks the site with rations
  on landing, the crew arriving hungry to a site with no food),
  `factions_autonz_hub`, `factions_autonz_observer` (the hub further on at
  day 120: sentinels, no wire placer), `factions_mirror` (its camp grew on
  the way), `factions_hive_observer` (the inspector on a guard: the first
  viner found stood on a tapped bloom), `factions_greyish` and
  `factions_greyish_warship` (the ship sent to the meeting with `debug ship
  <id> arrive <loc>`: stays are short now; the warship's research array is
  gone, below), `farming` (the harvest checked at 288, the Cook's stock by
  `algae_mash`).
- `make vmtest-check`: ok.
- History dump: moved, above.
- Soaks: above. The quick and full soaks ran on 428bd53; after it only the
  guest-only `vmhook.go` (not in the soak builds), vmtest scripts and docs
  changed, so their tables stand for the final code.

### Known problems (stages 3 and 4)

- **The full soaks fail on observer and hive** (above): long-run
  starvation dev shares. For the owner.
- **The grey research array is never started**: a ship counts as leaving
  once its hold is full, and the director builds the array only with stay
  left; the hold now fills within a day. Tier 1's `ShipBuilt` is unaffected
  (by days down). For the owner: gate the array on days down, or the hold.
- **Grey ships' stays are short** (a day or two): a player meets a landed
  scout far less often.
- **A full hive or colony starves over days** (above).

### Points for the owner (stages 3 and 4)

1. The farm yields: 24 times keeps what a vat fed in real time (about 32
   people); the farming plan's "about 3 people a vat" would be about 2.4
   times. Which is meant?
2. The full soaks' observer and hive failures (long-run starvation, as on
   dev): the colony director's food, the hive's food economy.
3. The grey array's stay-left gate, and short grey stays.
4. The re-pinned Tier 1 pace (`TestFactionPaceRivalOne`, the greyish
   golden) and the history dump's faster spread.
5. 120 algae in every hold (DRAFT), and wound days 1, 2, 2 with the table
   above.
6. Still open from stages 1 and 2: the start room's idle crowd, the
   tutorial's patch metal, children's ages (decided and built: "After the
   owner's review" below).

## After the owner's review (2026-12-06)

Three owner decisions on the points left open from stages 1 and 2, built
on this branch before it merges.

### 1. The start room's idle crowd

Owner: someone idle should be displaceable by a friendly mover, as
roguelikes switch places; for V1, they can be told to step out of the way.

**The cause** was not that the pathfinder refuses people. It prices a step
onto a solid entity at +1,000 whatever it is: a person, a bed, a grow tray,
a vat. The checks after the search (`path.getPossiblePath`) let a route
through a person and refuse one through anything else solid. In the start
room (beds in rows, the crew standing between them) a route through a bed
cost the same as one through a person, the search took whichever came
first, and every candidate was refused: "no path", the task stopped, the
worker idle until the crowd moved. A swap was never reached, since there
was no route to walk. Measured on the colony ship (6 awake, a tray beside
the start room, each person in turn the Farmer): 4 of 6 took 14,391 to
15,891 ticks to sow, waiting for a shift change; 1 of 12 awake likewise (17,891).
The swap itself was sound.

**Built** (`docs/developer/ai.md`, "People in the way"):

- Planning costs (`world.PathCostFunctionForEntity`, the hook
  `world.PersonPathCost`): an idle person of the mover's faction +2, any
  other of the faction +12, a person of another faction +1,000 (as
  before), anything else solid +5,000 (a wall's cost; was 1,000).
- Step aside (`workerai.tryStepAside`): an idle person of the mover's
  settlement on the mover's next tile steps to a free tile on one of their
  four sides that is not on the mover's remaining route; the mover steps
  in. Idle: no task (the asleep hold one), state `idle`, not rooted, down
  or player-steered. Someone working at a station holds a task: not moved.
  Four sides only: a diagonal could cross a bed's corner into a pocket
  they cannot walk out of.
- With no free tile (a one-wide corridor), the swap as before (3-turn
  cooldown).
- Free time (`workerai.leisureKeeps`): nobody steps aside or swaps someone
  in their free time beside a seat; someone out for their own free time
  moves nobody within two of a seat, nor anyone once within two of one
  themselves (where free time already counted when they could not get
  nearer). Found by `TestLivesCookSeatTable`: with routes to the bench
  open, every newcomer moved its sitter on and nobody had their free time.

After: on the same measure every Farmer sows within 121 to 301 ticks (6
and 12 awake), except two of the 12 who start in a pocket the test's tray
closes off (the tray stands on the start room's only middle row between a
column of bunks and the vat): no route exists, and before this they got
through only because a person stood on the tray tile and the lookup found
the person first.

**Tests** (`internal/workerai/crowd_test.go`): a worker crosses a room and
a doorway full of idle people (31 of them, beds by the walls) in at most
30 ticks for 14 tiles (fails before: no crossing in 60); an idle person
steps to the side and the mover takes the tile; the busy, rooted, down and
people of another settlement do not step aside; a one-wide corridor swaps;
a route goes past two people rather than one bed (fails before: no path).

**Workarounds removed and kept:**

| Script | Workaround | Now |
|---|---|---|
| `farming` | `speed 4` around the tray's sow | removed: sown at tick 1,492, 150 ticks after the tray took its crop |
| `parts` | Corda as Crafter in place of Cress | removed: Cress again; the seals at tick 1,283, 870 ticks after the order |
| `farming` | `speed 4` around the plot's harvest | kept: it waits on the Farmer's next shift, not the crowd |
| `tutorial` | `speed 4` before the last build | kept: the crew may land in their sleeping hours |
| `materials` | machines placed in the start room; `debug station` for the workbench and smelter | kept: the placements predate this branch and are not a crowd workaround; `debug station` is for a click on a station a person stands on, which opens the person (a known problem above) |

`TestFarmTrayAboard` still picks the Farmer nearest its tray: its tray
(2, -1) stands in the same row and can close off the far side as above.

### 2. The tutorial's patch metal

Owner: give the Patch its own metal.

The hold already carried the Patch's 2 metal on top of the 15
(`tutorialHoldStock`), but a Patch draws on the hold like any build, so it
could take the 2 the player packed (and, losing the order part way, draw
twice). Now the campaign holds `PatchKits` (1 on a guided first landing,
set where its breach is made, `opening.go`); the Patch order that takes a
kit starts with its cost delivered (`orderPatch`) and never draws on the
hold. The hold drops the 2 it carried for it: 15 metal, all of it the
`beam_metal` step's, which the step's text already says. A Patch with no
kit left pays from the hold as before.

The `patch` step's text: "with 2 metal from the hold" is now "with the 2
metal set by for it" (DRAFT).

`tutorial` script: the `stock metal 2` before `land_cargo` is gone; the
`crew_up` hold check is 2 to 4 metal (was 2 to 6: the breach's 2 are no
longer in the hold).

Two new script workarounds in `tutorial`, found when the run's early
changes (a 15-metal hold, the crowd's moves) shifted its timing: the
eleven rations hauled on the Training Ground run out about tick 22,500 in
every run (dev and before this change too: a day and a half on the ground
for three under the 18,000-tick day); a run whose smelts end late then
starved the Refiner, the second smelt's metal in her bag. The script
stocks 6 rations after queuing the smelts. And a Refiner whose smelts end
as her free time begins (hour 23) keeps the metal in her bag until her
next shift (off shift nobody puts away what they carry): the script waits
for it at speed 4. Both are points for the owner below.

**Test** `TestPatchKitLeavesThePackedMetal`: the hold down to the 2
packed, a kit, the Patch done: the hold still holds 2 and the Labourer
carries none; a second breach's Patch, no kit left, starts with nothing
delivered. Fails without the kit. The walkthrough test checks the packed
metal is all still aboard at `land_again`.

### 3. Families

Owner: half the speed of the process, 25 minutes instead of 50.

`family.birth_gap_days` 5 (was 10): 25 minutes at speed 1. `pair_days`
(3) and `childhood` unchanged.

What the ages mean under the 18,000-tick day (a day is 5 minutes at
speed 1):

| Value | Days | Speed 1 | Speed 4 (x12) |
|---|---|---|---|
| `childhood` 40 to 60, rolled per child | 40 to 60 | 200 to 300 minutes (3 h 20 to 5 h) | 17 to 25 minutes |
| a baby, a child, a teen (even thirds) | 13 to 20 each | 67 to 100 minutes each | 6 to 8 minutes each |
| `adult_age` 18 | none | none | none |

`adult_age` is not a time: it is the age in years a grown child is given
when their childhood ends (`game/family.go`). Nobody's age counts up with
the clock afterwards; the starting crew's ages are rolled once.

### Checks

All on the final code (4717d35).

- `make test`: passes, 88 s (73 s before).
- `make vmtest-all`: 71 of 71 pass, 148 s; `make vmtest-check` ok. The
  first run failed `wounds`: its `hour 5` (for the crowd to leave the
  treatment bed's open side) now found the Medic asleep. Removed: on
  shift the Medic treats 120 ticks after the patient is in bed.
- `make soak` (the quick set): all eight pass, 417 s (519 s on 428bd53).
  Against those tables, nothing near a threshold moved; what did:
  - observer: every seed alive 4 of 4 at 5k, 10k and 20k as before;
    first research order 1,100 to 2,100 ticks (was 1,100 to 1,600; seed
    2 later, 1,500 to 2,100, seed 3 earlier, 1,600 to 1,250); built at
    the end 9 to 13 (was 9 to 12).
  - hive: lichen, population (22 or 24), launches (one each) and starved
    (0 every seed) as before; first-launch ticks moved within 7,500 to
    16,500 (was 8,250 to 21,750).
  - hive run: seed 10's live hive lost 3 to starvation (was 0) and
    launched at 23,250 (was 13,500); the soak counts a loss of the whole
    hive, which did not happen. The others within a few hundred ticks.
  - greyish: the warship seed 4 built its research array (tick 19,230),
    the first time a quick soak has; seed 3 no longer left on a full hold
    by 20,000 (was 10,500). Armory ticks within 30 to 9,900 as before.
  - autonz, expedition, the autonz and grey run soaks: within their usual
    spread (autonz misses: node 1, hub 1, as before).

  Why: people now reach what they could not (a route through a crowd
  beside furniture), so work and wandering shift by some ticks and the
  runs part ways; no rule of the factions changed.
- Not run: `make soak-full` (as asked).

### Points for the owner

1. Free time and the crowd: a person in their free time beside a seat is
   not moved on, and someone heading for their free time moves nobody
   near a seat (above). Is that the wanted rule, or should free time give
   way to anyone?
2. The swap still moves anyone of the settlement who is not rooted,
   including someone working at a station (as before); only the new step
   aside is limited to the idle. Should a worker at a station never be
   swapped either? (A one-wide corridor could then be held for the length
   of the work.)
3. The Training Ground's food: eleven rations for three people over a day
   and a half. More rations on the ground, or a shorter stay?
4. Carried output kept through free time and sleep: a crafter off shift
   does not store what they made until their next shift, so a player
   waiting to beam it up waits until morning.
5. Growing up: a childhood of 40 to 60 days is 3 h 20 to 5 h at speed 1
   (17 to 25 minutes at the fastest speed); `adult_age` (18) is only the
   age a grown child is given.

### The owner's answers (2026-12-06)

1. **Free time at a seat:** kept as built. Owner: someone sitting at a
   bench and eating who blocks a path is the player's space management.
2. **A worker displaced from a station:** asked how hard a return would
   be. It already happens: a swap leaves the worker their task, and the
   task state walks anyone out of reach of their work back to it.
   `TestCrowd_SwappedWorkerReturnsToTheirWork` shows it (a builder swapped
   off its spot in a one-wide hall returns and the work goes on).
3. **The Training Ground's food:** 20 rations on the ground, four rows of
   five (was 16, four of four; DRAFT), all inside the `tut_rations`
   highlight (5 by 5) and above the tutorial panel (a 4 by 6 layout ran
   under it). A ration (40 food) feeds one person about 8,000 ticks
   (hunger a point every 200), so twenty feed three for about three days;
   the eleven the script hauled ran out about tick 22,500. The `tutorial`
   script hauls all twenty; its six stocked rations are gone.
4. **Carried things off shift:** before free time and before sleep a
   person puts away the materials they carry (`lifeIdle` calls
   `startReturningMaterials`, as the idle state does on shift; gear and
   one food item stay with them). `TestLivesStoreCarriedOffShift` (fails
   before). The `tutorial` script's wait for the morning is gone.
5. **Growing up, shorter:** `childhood` 20 to 30 days (was 40 to 60),
   halved as the birth gap was: 100 to 150 minutes at speed 1, 8 to 13
   minutes at speed 4; each stage 7 to 10 days (33 to 50 minutes at speed
   1). `docs/player/colonists.md` says twenty to thirty days (DRAFT).

Checks, on the final code (624700d): `make test` passes (85 s); `make
vmtest-all` 71 of 71 (163 s), `make vmtest-check` ok, after one fix:
`lives_family` aged its baby 20 days a stage, which a 20 to 30 day
childhood carries past the child stage; it ages 10 a stage now. `make
soak` (quick): all eight pass, 440 s, every table row as in the run
before (4717d35): none of these changes reaches the soaks. `make
soak-full` not run.

### The owner on the stages 3 and 4 points (2026-12-06)

- Grey ships' short stays and the unbuilt research array: ok.
- The faster rival spread (the re-pinned pace test, the greyish golden):
  ok for now.
- 120 algae in every hold, wound days 1, 2, 2: ok.
- Farm yields: a vat feeds about ten people (built, below).
- Open: the full soaks' long-run starvation (diagnosed below).

### Farm yields for about ten people a vat (2026-12-06)

Owner: make the vat feed about ten people. A person's hunger rises a point
every 200 ticks (a turn every 10 ticks, `HungerRate` 20): 90 a day of
18,000 ticks; a meal, a ration or algae mash restores 40, so a person eats
about 2.25 a day, one every 8,000 ticks (10.7 hours; 133 seconds at speed
1). Vat `yield` 90 (was 288): 90 algae in 4 days is 22.5 a day, as mash
900 food, ten people (raw, 30 a unit, seven or eight). The crops by the
same factor, 7.5 times the 750-tick day's: grain 90, tuber 75, gourd 60,
a plot or tray feeding about 4, 4 and 3 people (DRAFT). Player and
developer docs say so; `farming` checks the hold's 120 algae plus the
harvest (200 or more). Checks on 7cd3e88: `make test` passes (83 s),
`make vmtest-all` 71 of 71 (138 s), `make soak` all eight pass (431 s, run
beside a debug soak, so the time is high), every table row as before: the
soaks' colonies do not farm.

### Why the full soaks starve (2026-12-06)

Neither is the day length: hunger counts by the tick, not the day, and the
quick soaks end (20,000 and 30,000 ticks) before the food does. Dev at
5b72431 starves the same way run as long.

**Observer** (seed 1, 40,000 ticks, `LP_SOAK_DEBUG`): the colony has no
food it can renew. Its director's food is a haul of food lying about, a
hunt of creatures that drop food, a forage of fruit (low on the ladder,
after dig), and a food recipe (the protein press, of biomass the colony
never gets). It builds no vat, plot, tray or stove. Critters do respawn (the
game master, `gm.go`, tops a site's creatures up to its scenario's
`hostile_max` from the scenario's `spawn_rules`, every tick, the soaks
too), but each drops one protein bar (20, under a quarter of a person's
day) and most hunts are called off when the critter wanders out of reach
(`hunt_ticks` 1,500; 8 of the last 10 in seed 1's log); four people need
about 360 food a day, eighteen critters. On seed 1 the food ran out by
tick 15,000, 47 hunts were ordered for 15 bars hauled, no fruit was ever
ordered (no fruit tree in reach, it seems), and the last of the four died
before 39,000.

**Hive** (seed 1, 90,000 ticks): its bodies are `xeno_crew`, hunger a
point every 80 ticks (`HungerRate` 8): 225 a day each, 2.5 times a
person's; 24 bodies eat about 5,400 a day, 180 biomass (30 a unit). It
feeds on chopped plants and hunted critters. Chop orders climbed steadily
to 512 by tick 69,000 and stopped: nothing left in reach. Felled trees,
cut alien flora and tapped resin blooms never regrow (only fruit trees and
wild grain, tuber and gourd do, after 4 days); critters respawn within the
scenario's cap but cannot keep up.
Bodies 24 at 69,000, 13 at 75,000, 5 from 81,000 on.

What would fix them is a design choice, not a tuning: a renewable food
source each can use (the colony director farming, as the player can; the
hive's plants regrowing, or a hive food it grows), or more creatures. Until then the full soaks' observer and hive starvation stay a
known failure.

### Spawnables (branch `claude/spawnables-004e41`, 2026-12-06)

Owner: each site has a list of random spawnables by its biomes; trees
regrow where the ground is not built; seeded as the wild crops' stream.
Built as `docs/developer/world_generation.md`, "Spawnables and regrowth"
says (owner's choices: the biomes own wildlife, plants and wildlife both,
a branch of its own).

Checks: `make test` passes; `make vmtest-all` 71 of 71 (`gate` lost its
debug kill of the vault's brute: the party now kills it); `make soak` all
eight pass, 59 rows moved, none near a threshold. The full observer and
hive soaks still fail, as before:

- observer: every seed loses all four, first deaths at ticks 24,400 to
  30,400 (as without spawnables). The director's food is unchanged: its
  fruit forage sits low on its ladder, most hunts are called off, it does
  not farm.
- hive: 19 to 23 starved a seed, chops 421 to 560 (about as before). One
  chop is one wood, one biomass, 30 food; 24 bodies eat 5,400 a day, 180
  chops' worth. A forest's spawnables bring back about 11 plants a day,
  the start's plants in reach last about 3 days, and a stump regrows in 8
  days, past the full soak's 5.

So the spawnables at these DRAFT rates are an order of magnitude or two
short of a full hive's appetite, and the colony director does not go for
what they bring. Choices for the owner: the hive's appetite (`xeno_crew`
`HungerRate` 8, 2.5 times a person's) or its biomass per plant, the
spawn rates, the hive's population cap; and the colony director's food
(fruit higher on its ladder, hunting, farming).

### The colony director farms (2026-12-06)

Owner: fix the colony director's food. The colony ladder builds an algae
vat right after its food rungs (one per four colonists) and a stove once
it stands, for a crew of people only (`people`: farm work is a Farmer's;
a rival crew with no lives skips both); the expedition kit and the
observer soak's carry 48 algae (DRAFT) to the first harvest. A vat works
for the settlement that built it (`VatComponent.Owner`): a rival's vat had
queued its tends on the player's queue.

Checks on 44486fc: `make test` passes; `make vmtest-all` 71 of 71; `make
soak` all eight pass (observer: every seed builds its vat, all four alive
at 20,000; its first locker now at 600 to 1,950 and research at 1,350 to
2,250, the vat first). `make soak-full-observer` passes: nine seeds keep
all four alive to tick 108,000, seed 10 loses one at 88,400 (3 alive, the
threshold). On seed 1 the first harvest came at about 85,000 to 91,000,
the kit's algae down to 12: the margin is thin, and seed 10's death falls
in the same window. The full hive soak still starves (not changed here).

### The hive's food: Photosynthesis Pools and Pool Tenders (2026-12-06)

Owner: a Pool Tender the hive spawns, and a Photosynthesis Pool on the
lichen that slowly gathers biomass, carried by the tender to the Biomass
Pools. Built (DRAFT numbers): the pool costs 6 biomass, gathers 30 a day
up to 60 (four bodies' food), and orders a collecting once it holds 10
(`game/photo_pool.go`, `components.PhotoPoolComponent`); the Pool Tender is
a Crawler's maturing, its one task `collect` (`workerai/collect.go`), drawn
in the Viner's cell until it has art. The hive director grows a pool per
four bodies after its Slashers, and tenders (one plus a twelfth of the
bodies) once a pool stands. The director now orders no build while none of
its workers builds: a pool ordered before the first Slasher held its slot
and its biomass for good, and the hive stayed at 10 bodies.

Art (the owner's, 2026-12-06), wired: the Pool Tender's walk frames at x
512 and 544 of `hive_creatures_32x48.png` (now 640 wide; `sprite_dx` 512),
its evolved look at 576 and 608 (unused while nothing evolves it); the
Photosynthesis Pool at (224, 128) on `colony_structures`, its colour in the
art (no tint). The hive types test takes cells up to 576.

Checks on a3375dd: `make test` passes (a ship-generation timing check
failed once under load, then passed); `make vmtest-all` 71 of 71 (the
`tutorial` failed once on a click at a moving colonist, then passed); `make
soak` all eight pass (the hive: seed 2 no launch inside 30,000 ticks, seed
6 starved 4: a miss, within the two allowed). `make soak-full-hive`
passes: every seed holds its full 22 or 24 bodies to tick 90,000 and
launches; starved 0 but seed 6's 4 (was 19 to 23 a seed). With the full
observer soak passing (above), both long-run starvations are gone.

### The full soaks on `claude/spawnables-004e41` (2026-12-06)

All eight full soaks pass on c50c1ac (about 46 minutes in all): observer
(137 s; 9 seeds keep all four, seed 10 three), hive (221 s; starved 0
but seed 6's 4), expedition (25 s), autonz (782 s; misses node 1, hub 1,
as usual), greyish (1,139 s), hive run (260 s; the live hive ends at 22 or
24, starved 0 but seed 10's 3, was 19 to 22 after its launch), autonz run
(153 s), grey run (31 s).

The expedition passes at its limit: seeds 8 and 9 never land in 108,000
ticks (still flying, to sys_10 and sys_40), two seeds never landed being
the most allowed. Dev at 264b2bd does the same, so it is no change of this
branch; the full soaks before the owner's review (428bd53) landed every
seed by day 4, so one of the changes since (all on dev) moved it. Not yet
looked into.

