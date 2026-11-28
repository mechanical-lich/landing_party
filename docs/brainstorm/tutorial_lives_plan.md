# Tutorial update for colonist lives

Status: plan, decisions settled (see Decisions), not built. Written 2026-11-28
against `claude/lives-stage0-e581f9` at 1e36258 (colonist lives stages 0 to 4,
not yet on dev). Build it after that branch is merged.

## Goal

A player who finishes the guided first landing understands the four things
colonist lives changed about ordinary play:

1. People are finite: the crew is six awake and 24 asleep in pods, and nobody
   is printed.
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

### 2. New step: the sleepers (aboard, before landing)

After arriving at the Training Ground and before `beam_party`:

- **`sleepers`** (context: ship). "These pods hold the rest of your
  expedition. There are 24 and there will be no more. Click one to see who is
  inside." Done when a pod's inspector has been opened.
- **`wake_one`** (context: ship). "Wake them. They join the crew for good."
  Done when the awake crew is one more than at the step's start.

The woken person is real crew and stays. It costs the player one of 24, which
is the point being taught.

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
