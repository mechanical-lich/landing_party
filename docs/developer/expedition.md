# The Expedition's Setup

A human run's **vessel**, **mission** and **crew size**, chosen on New
Expedition's three rows, shape the ship, its hold, what the crew already
knows and who sleeps in the pods; the mission also has a place in the
galaxy. This page is stages 1 to 3 of
[expedition_setup_plan.md](../brainstorm/expedition_setup_plan.md) as built.
Stage 0, the damaged opening, and stage 2's hulls are in
[the_ship.md](the_ship.md); stage 4 (rivals with vessels) is not built.

All text and numbers are DRAFT for the owner.

## Data: `data/expeditions.json`

Loaded by `internal/expedition` (`expedition.Get`, lazily;
`expedition.Path` for tests, on the game package's `TestMain` absolute-path
list) and checked by `Data.Check` (unique ids; each vessel's three sizes
rising; a hull named; the tutorial's picks exist). What it cannot check
alone (hull ids, techs, blueprints, jobs and traits) the tests check
(`internal/expedition/expedition_test.go`, `internal/game/expedition_setup_test.go`).

| Field | Meaning |
|---|---|
| `vessels` | `{id, name, short, blurb, hull, crew, hold, knowledge, lean, stowed}` |
| `missions` | `{id, name, blurb, premise, past, lean}` |
| `crew_sizes` | `small`, `standard`, `large` in that order: `{id, name, blurb}` |
| `tutorial` | the guided first landing's fixed picks (decision 10) |
| `random_blurb` | the line under a row left on Random |

A **vessel**: `short` is its name in a sentence ("science vessel"); `hull`
is a `data/hulls.json` id (stage 2: its rooms, pods, beds and fixtures; see
[the_ship.md](the_ship.md), "Hulls"); `crew` its own three sizes (how many
pods are full, decision 7; the large must fit the hull's pods); `hold` is
`{fuel, rations, stock}` (stock by blueprint); `knowledge` is techs unlocked
at the start; `stowed` is `{fixture blueprint: {item: count}}`, shared
across the hull's fixtures of that blueprint at the start (`seedStowed`).
Since farming stage 2 the colony vessel's stock has 8 `grain_seed` (the
plan's "seed stock"); no other vessel carries seed.

A **mission**: `premise` is its words in the first-run message ("sent to
carry supplies to a young colony"); `past` the templates for the first line
of every starting sleeper's past, replacing the expedition origin's own
(`{vessel}` is the vessel's `short`). Stage 3 adds its place in the galaxy
("The mission's place", below): `line`, `chart`, `tag`, `gate` and
`outcomes`.

**The lean** (`lives.Lean`, a vessel's plus its mission's, `Lean.Plus`):

| Field | Effect on the roll |
|---|---|
| `stat_points` | each person draws this many +1 stat points (`Person.StatBonus`, added to the stats on waking by `lives.Apply`) |
| `stats` | the weight of Str, Dex, Int, Con in those draws |
| `traits` | extra weight on a trait (every trait weighs 1 without) |
| `jobs` | extra weight on a job's liked traits (`lives.json` `jobs[].traits`) and on its stat in the point draws |

Jobs are not assigned: people still choose them from stats and traits
(`workerai.ChooseJob`), so a job's lean works through those. With no lean,
past or fills `lives.RollWith` draws exactly as `lives.Roll`
(`TestRollWithNoLeanIsRoll`); the weighted pick draws as `rng.Intn(n)` when
every weight is 1.

## Resolving the rows

`expedition.Data.Resolve(seed, Picks)` rolls a vessel, a mission and a crew
size from the seed's own stream (`expedition.rng`, nothing else draws from
it), always all three, then keeps each row that was picked: the same seed
with the same picks gives the same choices, and a pick on one row never
moves another row's Random. The galaxy is generated before and never reads
the picks (`GenOptions.Expedition` is carried, not read, by generation).

`newExpeditionOpts` (title_state.go) resolves them for a human run
(`livesRun`: not an observer run, not another race) into `Campaign.Setup`
(`expedition.Chosen{Vessel, Mission, Crew, Sleepers, Picked}`, saved;
version 12). The guided first landing uses `tutorial` whatever was picked.
`resolveSetup` also honours `randomIsColony`: the game package's `TestMain`
and the vmtest guest set it so a row left on Random is the colony ship with
a standard crew for the tests and scripts written before the rows (`debug
expedition random` turns it off; `rollRows(t)` in tests).

Then, from `Campaign.Setup` (`internal/game/expedition_setup.go`):

- **The crew:** `seedShipLives` fills `Sleepers` pods, each person
  `lives.RollWith` the lean, the mission's past, `{vessel}` filled, origin
  `expedition` (decision 8: the other origins are for people found later).
  The order and source are as before (`livesRNG`, pod order). A campaign
  with no setup (built by hand in tests) rolls as before the rows.
- **The hold:** `setupHold` (fuel, rations, stock) through
  `stockShipLockerRations`; the guided first landing keeps
  `tutorialHoldStock`.
- **Knowledge:** `applySetupKnowledge` unlocks the vessel's techs.
- **The hull** (stage 2): `hullOf(c)` is the vessel's; the level, the pods,
  beds, shield, drive, generator and vat, the opening's rooms and every
  "centre of the ship" come from it, and `seedStowed` fills its racks and
  stacks. The guided first landing's colony ship has the old grid, tile
  for tile.
- **The premise:** `setupPremise` opens the first-run message (the
  opening's Alert, or the sound ship's Mission line): the vessel and the
  expedition's name, the mission's premise, the FTL estimates wrong, never
  a number for how late.

The damaged opening runs after all of it, so its floors (`min_survivors`,
`min_wakeable`) bind on the smallest crews: a crew of 8 loses at most 2.

## New Expedition's rows

`title_expedition.go`: Vessel, Mission, Crew under Race, shown only for a
human run (`setupShown`: not another race, not observer mode). Each starts
on Random (pick 0) and steps through its choices and back to Random. The
line under each is the choice's `blurb` (or `random_blurb`). The Crew row
shows the number once a vessel is picked ("Small (10)"). While the guided
first landing is on the rows are locked (`setupLocked`): they show the
tutorial's picks, greyed, without buttons, and one line says why.
`setupPicks` is what Launch passes (`StartNewExpeditionSetup`).

vmtest: targets `title:vessel_prev`/`_next`, `title:mission_*`,
`title:crew_*`; state `title_fields.setup` (the three shown names) and
`title_fields.setup_locked`; after launch `setup` (`vessel`, `mission`,
`crew`, `sleepers`, `asleep`, `pods`). Script `expedition_setup`.

## The mission's place (stage 3)

The owner's direction (2026-12-01): **a story, never an objective.** The
game is survival and the story that comes out of it, so the mission is a
memory the crew carry, and the galaxy answers it with what happened while
they slept. Nothing completes, nothing is paid, nothing nags, and it never
ends a run. Code: `internal/campaign/mission.go` (placing, the saved state,
finding), `internal/game/mission.go` (the site, the crew, the Star Map and
dashboard). Save version 13.

**Data** (`data/expeditions.json`): per mission `line` (the dashboard's
sentence before anyone goes), `chart` (the old charts' label), `tag` (the
Star Map list's tag once seen), `gate` (the place is a gate's controls
world) and `outcomes`; `mission_target` places the worlds (distance from the
arrival, the old charts' radius and offset, how many years late). An
outcome: `weight`; a new world's `map`, `scenario`, `summary`; `fixtures`
(structure scripts with `w`, `h`, `params`, built out from the landing);
`survivors` (`[min, max]` people still asleep in pods there); and on finding
`line`, `tag`, `legends` (`{place}`, `{vessel}`), `mood` (`label`, `value`,
`ticks`) and `memory`. `Data.Check` refuses a mission without outcomes, an
outcome without its id, weight, line or Legends text, or a new world without
a map and scenario.

**Placed.** `campaign.AddMission`, from `newExpeditionOpts` after the setup
and before the quests, for a human run without the guided first landing
(which keeps its galaxy). Its own stream (`missionRNG`, the seed alone:
nothing else draws from it) rolls the outcome by weight, how late
(`Mission.Years`, never shown: decision 9), the place and the old charts:

- **A new world** (`MissionLocationID`, "mission", `Location.Mission`):
  60 to 140 from the arrival, within 60 degrees of inward, clear of every
  system (`placeSeparated`), named like any system (`uniqueName`), the
  outcome's map, scenario, summary and fixtures (kind `MissionKind`), seen
  if within sight of the arrival. Like the Training Ground it is kept out of
  `Systems()`, the galaxy's systems count, faction sites, fleets and history
  binding; unlike it, it is seen and identified as any system is (sight,
  scans). The galaxy's own systems, gates, factions and generation counters
  are the same with any mission (tested).
- **A gate mission:** the controls world of the gate nearest the arrival;
  its vault is the one the gate network already places.
- **The old charts:** a circle of `chart_radius` round a point up to
  `chart_offset` from the place (`Mission.ChartX/Y/R`).

**Shown.** The Star Map draws the old charts (`drawOldCharts`: a dashed
circle, its label above) until the place is found; the place itself shows
only once seen. The list adds the mission's tag (`missionTag`, after the
usual tag), the outcome's once found; the info panel a THE MISSION tag. The
dashboard's bottom right carries `missionLine`: the mission's sentence, the
outcome's once found. Not in an observer or spreading run.

**Found** (`WorldManager.missionLanded`, from `buildParked`): the first
arrival there builds the site (the fixtures in a row a walk from the
landing, `missionOffset`; the survivors' pods outside the first,
`placeSurvivors`) and `Campaign.FindMission` marks it found once and
records the Legends line (live event `mission_found`). Everyone of this
expedition awake, aboard or on the site, takes the outcome's mood
(`mission_found`, its label and value) and its memory as a new line of
their past; a sleeper of this expedition woken later takes the mood
(`missionOnWake`). The message log gets the found line.

**Survivors** (the derelict): pods with `StasisPodComponent.Found`, each
sleeper rolled from the place's seed, origin `earlier` (decision 8 keeps it
for people found later). A found pod is woken where it stands
(`wakeFoundPod`), into the landing party, once someone of the player's is on
the site to open it; the person has no mission mood (it was not theirs).

**Outcomes** (DRAFT, every word and weight for the owner):

| Mission | Outcome (weight) | What is there |
|---|---|---|
| Deliver goods | dead (3) | an earth-like world, a ruined village and a graveyard |
| | left (2) | the village whole and empty, a landing pad |
| | changed (2) | the village damaged, a zombie plague |
| Answer a distress signal | derelict (3) | a moon, a crashed freighter, 2 to 4 survivors asleep in pods |
| | cause (2) | an alien world, the freighter torn open, a wild hive hunting |
| Discover the gates | vault (1) | the nearest gate's vault |
| Find something | wreck (3) | a frozen world, a crashed colony ship and a graveyard |
| | dug_in (2) | a desert world, a sealed bunker and a burial mound |
| | marker (2) | a moon, a ring of standing stones |
| Survey and settle | taken (2) | an earth-like world, an autonz incursion |
| | overgrown (2) | an alien world, the crystalline blight |
| | settled (2) | an earth-like world, an empty outpost and a landing pad |

**Tests:** `internal/game/mission_test.go`: every mission placed, the same
for a seed, in the band, kept out of systems and faction sites, unknown at
the start, none with the guided first landing; the galaxy unchanged by the
mission; every outcome of every mission found on the first arrival (once),
its line, tag, Legends, the crew's mood and memory, the later sleeper's
mood, the structures built, the survivors asleep and woken on the site
(not alone); the texts filled. vmtest: state `mission` (`id`, `outcome`,
`location`, `found`, `line`, `seen`, `identified`, `survivors`,
`found_pods`), `debug mission <outcome>`, `debug reveal map`; script
`expedition_mission`.
