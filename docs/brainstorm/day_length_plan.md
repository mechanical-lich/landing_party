# Day length plan

Status: plan, first decisions settled (see Decisions), not built. Written
2026-12-05 against dev at ce276e0. The figures in "What exists today" come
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
- Draft reading of the decision: their timers counted in days (how long a
  fleet stays, the gap between raids, when a sleeper faction wakes) shrink
  by the same factor, so a rival is as active in an hour of play as today.
  Their journeys keep their day counts, as the player's do.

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
