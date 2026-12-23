# Tutorial update for colonist lives

Status: built 2026-11-28 on the colonist lives branch and merged to dev with
it (fcbf74f); see "As built" at the end. The step counts here are of that
time: later plans added steps, and `data/tutorial.json` has 39 today
(2026-12-23). Written 2026-11-28 against
`claude/lives-stage0-e581f9` at 1e36258.

## Goal

A player who finishes the guided first landing understands the four things
colonist lives changed about ordinary play:

1. People are finite: the whole expedition starts asleep in pods, the player
   chooses who to wake, and nobody is printed.
2. Everyone has one job, and work waits for someone in that job.
3. People keep a day: work, free time, sleep.
4. People have a mood, and it has reasons the player can read.

Ties, feuds, partners and children are not taught by doing. They take days to
appear and the Training Ground visit is short. They get Field Manual articles.

## What exists today

- **The tutorial** is 24 data-driven steps in `data/tutorial.json`, each
  finished by something the player does (`docs/developer/tutorial.md`). Two
  colonists land on the Training Ground and haul, build, dig, mine, craft and
  research; then the crew packs up and builds a locker on a second world.
- **Lives are switched off while it runs.** `lives.Paused` is true during the
  tutorial, and `lives.Active()` then puts everyone back on the old rules:
  any work at any hour, no jobs, no day. The lives build did this so the
  tutorial's steps kept working; the day starts when the tutorial ends.
- **So the tutorial teaches the old game.** The player's first sight of jobs,
  bedtime and pods is the moment the tutorial ends, with no explanation.
- **Stale text:** the `select` step and the `colonists` Field Manual article
  still describe "the kinds of work they will take" and "work filters". For
  a person, a job section has replaced those toggles.

## Design

### 1. Jobs on, clock held

Split the tutorial's switch in two:

- **Jobs apply during the tutorial.** People hold a job and take only its
  work, as in normal play.
- **The clock is held at a working hour** while the tutorial runs, so nobody
  goes off shift or to bed in the middle of a step. It is released by a late
  step (see 5), not silently at the end.

Without the held clock, any step can stall for a third of a day while both
colonists sleep, and the prompt has no way to explain that.

### 2. New first steps: the sleepers (aboard, before anything else)

A run starts with nobody awake (decision 6), so these are the tutorial's
first steps, before `choose_planet`. The tutorial opens aboard the ship, not
on the Star Map.

- **`sleepers`** (context: ship). "Nobody is awake. Your whole expedition is
  in these pods, and there will be no more of them. Click a pod to see who
  is inside." Done when a pod's inspector has been opened.
- **`wake_crew`** (context: ship). "Choose three to wake. Look at their
  traits and stats: these three make your first landing. The rest are safe
  asleep until you need them." Done when three people are awake.
- **`to_bridge`** (context: ship). Points at the dashboard button; done when
  the Star Map is open. `choose_planet` follows as today.

The three woken are real crew and stay. They are the three who land
(decision 2), so `beam_party` no longer says "the rest can stay aboard".

### 3. Changed step: meet a colonist

`select` keeps its rule (open the colonist panel) with new text pointing at
the Life section: who they are, their traits, their job, their mood and its
reasons.

### 4. New step: give someone a job (before mining)

Jobs are open only once their building stands, and Miner is open from the
start, so mining is where the lesson fits.

- `dig` stays as it is (the player drags a box). With jobs on, the order
  now sits untaken, which the next step uses.
- **`set_job`** (context: site), between `dig` and `mine_cargo`. "Nobody is
  digging: work waits for someone whose job it is. Open a colonist and make
  them a Miner. Left alone, people choose for themselves, but it takes them
  a while to notice." Done when someone on the site holds the Miner job by
  the player's choice.
- `craft` and `research` gain a line each: building the workbench or lab
  opens the Crafter or Researcher job, and someone will take it up (or the
  player can set it). No new step; the rule is unchanged.

Three people land (decision 2): one stays a Labourer (hauling and
building), one mines, and the third is free for Crafter, then Researcher.

### 5. New step: the day (after the bed)

- `needs` keeps its rule (build a bed); its text gains mood: a bed, a meal
  at a table and free time lift it, and mood changes how fast people work.
- **`the_day`** (context: site), after `needs`. "From now on your people
  keep a day: they work their shift, take free time, then sleep. Work waits
  while they rest." This step releases the clock. It
  completes when the workbench is placed (decision 3).
- **`meal`** (context: site), between `needs` and `the_day`: build a dining
  table (decision 5).

After this step the rest of the tutorial (craft, research, pack, travel,
second world) runs under the real day. Those steps are slower but no longer
unexplained.

### 6. Field Manual

- **Rewrite** `colonists` (job section, Life section; no work filters) and
  `needs` (the day, mood).
- **New articles:** `sleepers` (pods, waking, the limit of 12 awake aboard,
  graves), `jobs` (the seven jobs, what opens each, choosing, caps,
  drafting), `people` (ties, grief, arguments and feuds, partners and
  children, minders).

### 7. Not in the tutorial

The stove and the Cook job; guards and drafting; ties, friction and
families; cribs and toy chests. All are in the Field Manual and the player
guide.

## What the build needs

- **The split switch:** `lives.Paused` becomes two facts (jobs apply; clock
  held at an hour). Saved with the tutorial's progress so a reload mid-step
  holds the same hour.
- **New `ui.*` flags** in `tutorial_bridge.go`: a pod inspector was opened
  (latched); awake crew above the step's baseline; someone on site holds a
  named job set by the player (`ui.job_set:miner`).
- **New highlight targets:** the Wake button in the pod inspector, and a job
  button in the colonist panel. `entity:stasis_pod` should already resolve.
- **Step IDs stay stable** for the existing 24; the new ones are added
  between them, so saves mid-tutorial catch up.
- **The walkthrough test** (`tutorial_walkthrough_test.go`) and
  `vmtest/scripts/tutorial.jsonl` extended for the new steps, and timed
  under jobs and the real day for the later steps.
- **Docs:** `docs/player/tutorial.md` (step count and phases),
  `docs/developer/tutorial.md` (flags and targets).
- All step and article text is draft for the owner.

## Decisions (owner, 2026-11-28)

1. **Wake one sleeper.** The player inspects a pod, then wakes the person.
2. **Three land on the Training Ground.** `beam_party` asks for three (and
   `land_again` on the second world should be checked against the crew
   count). One stays Labourer, one mines, one is free for Crafter then
   Researcher.
3. **The day step finishes on the next build.** The clock is released when
   the step starts; the step completes when the workbench is placed. No
   waiting to watch someone sleep.
4. **The clock is not held on the second world.** It runs under the real
   day, as the bridge to normal play.
5. **A meal step is added.** New step **`meal`** (context: site), after
   `needs` and before `the_day`: the player builds a dining table, and the
   text says a meal eaten at a table lifts mood. The stove and the Cook job
   stay text only.

6. **Everyone starts asleep** (owner, after play, 2026-11-28): a human run
   begins with all crew in pods and the player chooses who to wake. So the
   tutorial's wake step is not "wake one more" but **wake three**, the three
   who then land. The lives branch adds a minimal version of that step so
   the tutorial keeps working; this plan's `sleepers` and `wake_one` steps
   replace or absorb it. "People are finite" in the Goal now reads: 30
   asleep, nobody awake, nobody printed.

## Open for the build

- **What finishes `meal`:** the table being built (simple, never stalls),
  or someone eating at it (shows the mood line, but waits on hunger). The
  plan assumes the table being built, with the prompt telling the player to
  watch for the mood reason on a Life page.
- **The Training Ground's rations and the hold's metal** must cover a third
  mouth and the table's cost; adjust the setup script and the tutorial's
  starting metal if not.

## Out of scope

- Rewriting the tutorial's existing steps beyond the text changes above.
- Teaching ties, friction or families by doing.
- Any change to the Training Ground map.

## As built (2026-11-28)

Built on the colonist lives branch and merged with it. The full notes,
with the flags and highlight targets, are in `docs/developer/tutorial.md`
("Colonist lives (as built)"). In short:

- **30 steps** (29 since `the_day` was folded into `workbench`; see
  "After play" below). `sleepers`, `wake_crew` and `to_bridge` come first,
  aboard; three land (`beam_party`, `land_again`); `set_job` sits between
  `dig` and `mine_cargo`; `meal` and `the_day` follow `needs`. The original
  24 step ids are kept, so a save mid-tutorial catches up.
- **Jobs on, clock held.** Jobs apply throughout. The day is held at 10:00
  from the start (saved with the tutorial's progress) and released when
  `the_day` begins (now: when `workbench` begins). The second world runs under the real day.
- **`meal`** finishes when the dining table is built. **`the_day`**
  finished when the workbench was placed (since folded into `workbench`).
- **Supplies.** The Training Ground's 12 rations cover three people and the
  hold's metal stays at 10. On the second world the crew starved under the
  real day, so 9 ration packs are landed there once on arrival, and
  `land_cargo` says so.
- **Field Manual:** `colonists` and `needs` rewritten; `sleepers`, `jobs`
  and `people` added.
- **A job with work waiting and nobody in it** now draws people harder when
  they choose, and nobody changes job in the middle of a task.

Where a step can stall:

- `craft` and `research`, if the labourers are busy and the player's Miner
  keeps the job the player gave: nobody takes the new job until the player
  sets it. The step text says so.
- `pack_cargo`, if the only Miner was moved to another job.

Both now say so on the panel (see "After play").

Not built from this plan: nothing. Since the plan was written, a human run
also starts with nobody awake (decision 6), which the first three steps
cover.

## After play (2026-11-29)

Changes from a play test of the guided landing. Details are in
`docs/developer/tutorial.md`.

- **One placement closes build mode.** Lockers can be placed many at a
  time, so build mode stayed open after the first, and the click meant for
  Dig laid another locker. On a step that asks for one structure (its
  highlight names `hud:build_<kind>`), one placement now leaves build mode.
  Outside the tutorial nothing changes.
- **`mine_cargo` says what ends it**: 1 more metal ore and 3 crystal.
  "Keep mining while you learn the rest" read as an instruction with no
  end; the text now says to leave the orders running for the cargo.
- **A status line** on the panel's button row: a live count on
  `haul_food`, `beam_metal`, `mine_cargo`, `research` and `pack_cargo`, or,
  in amber, what the step is waiting on: no Miner or no Mine/Chop orders, no
  Crafter or Researcher once the work is queued, short of metal with no
  Miner.
- **Keep the Miner a Miner.** With three people, the `craft` and `research`
  steps made it easy to move the Miner, which stopped mining without a
  word and stalled `pack_cargo`. Both steps now say to pick someone else,
  and `pack_cargo` says to check for a Miner if metal runs short.
- **`the_day` folded into `workbench`** (29 steps). Placing the workbench
  ended one step and building it ended the next, for one action. The day
  text is now the workbench step's, and the clock is released when that
  step begins, or when a catch-up passes it (before, a workbench built early
  could leave the clock held). A save on `the_day` resumes at `workbench`.
  This revises decision 3: the day starts at the same point, but it is no
  longer a step of its own.
- **Biomass with the metal.** `beam_metal` ("Beam supplies down") asks for
  10 metal and 3 biomass, so `craft` needs no second trip to the ship.
- **Mine/Chop**, the HUD's name, in the step text.
