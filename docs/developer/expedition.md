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
(`expedition.Chosen{Vessel, Mission, Crew, Sleepers, Picked}`, saved). The guided first landing uses `tutorial` whatever was picked.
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
dashboard).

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

## Rival expeditions (stage 4)

Every human rival (the colony doctrine's rival view, `colony!rival`,
faction key `mirror`, `mirror.2`, …) flies a vessel and carries a mission
of its own. Code: `internal/campaign/rival_expedition.go`; plan:
`docs/brainstorm/expedition_setup_plan.md`, "Stage 4".

**Rolled at seeding.** `seedArrival` calls `rollRivalExpedition` for a
human rival before its ship is made (the count path, the rival boxes and a
spreading race's rivals all come through it). The vessel and mission are
uniform over `expeditions.json`'s; the target is a site a presence may be
on, `rival.target.distance_min`..`_max` from its arrival, never its arrival
or the player's landfall system (Discover the gates: the nearest gate's
controls world it may land on; with no site in the band, the nearest
beyond it). The stream is the rival's own (`rivalExpeditionRNG`: the
campaign seed and the faction key), so the galaxy, the seeding streams and
the daily step draw nothing different. Saved on the faction row as
`Faction.Expedition` (`RivalExpedition`: `vessel`, `mission`, `target`,
`since`, `reached_day`, `gave_up_day`, `known`; `lost_day` since save version
18, when the player took or destroyed its ship). Save version 11.

**Data.** Each vessel's `rival` block (`expedition.RivalVessel`) and each
mission's (`expedition.RivalMission`), and the top-level `rival.target`
(`expedition.RivalTarget`); `Data.Check` refuses a make that is a hull or
vessel id (a claimed ship whose make is a hull id would be taken for the
player's own hull: `claimedShip`).

| Vessel | Class (deck) | Make | Crew | Kit added | Fuel | Knowledge | Evade index | Fight back | Arms |
|---|---|---|---|---|---|---|---|---|---|
| Colony ship | colony (31 x 17) | colony ship | 6 | 20 metal, 10 stone, 24 algae | 80 | none | 1 | 0.75 | no |
| Science vessel | scout (15 x 11, quarters named Laboratory) | science vessel | 4 | 10 crystal | 80 | none | 0 | 1 | no |
| Military ship | warship (29 x 15) | warship | 5 | 1 marine torso | 80 | combat_armor, tactical_systems | 2 | 1.5 | yes |
| Exploration ship | scout (15 x 11) | scout | 4 | none | 120 | none | 0 | 1 | no |
| Transport | freighter (27 x 15) | freighter | 4 | 60 metal, 30 crystal, 30 stone | 80 | basic_metallurgy | 1 | 0.75 | no |

| Mission | Settles on its target | What it found (Legends) |
|---|---|---|
| Deliver goods | yes | found no trace of the colony it had come to supply |
| Answer a distress signal | no | found nothing left of whoever had called for help |
| Discover the gates | no | found the gate world, and nobody waiting there |
| Find something | no | found nothing of what it had been sent to find |
| Survey and settle | yes | found the world was not the one the old surveys described |

**What the vessel changes.**

- Seeding: `seed_population` becomes the vessel's crew; `fitRivalVessel`
  adds its kit to the rival block's, sets its fuel, and teaches the
  knowledge that is in the rival's research walk.
- The ship's make (`RefreshShipMake`) and class (`shipClass`): the boarded
  deck (`newBoarding`, `materialiseBoarding` at `derelictHull`'s size), a
  derelict left by a hop gone wrong, the Star Map tags (`shipTag`: "HUMAN
  EXPEDITION WARSHIP", landed "EXPEDITION WARSHIP · NEUTRAL"), the Factions
  tab's fleet row.
- Meeting: `EncounterTier` is the evade index (the intercept rules' fuel and
  catch chance); the Contact line names the vessel ("A human expedition's
  military ship …"); the popup is 680 wide for the longest line.
- Boarding: the hold goes into the locker item by item; a vessel that
  `arms` its crew has each boarder put on armour from the hold it is not
  wearing and a weapon into an empty hand (`armFromHold`; every colonist
  already carries a pistol); the claim's surrender chance is divided by
  `fight_back` (`vesselFightBack`).

**What the mission does** (`missionPull`, read into `ExpeditionSite.Pull`
by `fleetView` and added by `SiteScore`; zero for every other ship, the
observer's expedition included). While open: `per_unit` for each unit a site
is nearer the target than where the ship stands, `bonus` on the target,
and `-stay_penalty` on staying, but only while a site nearer it, worth a
landing, is in reach; its range is its fuel, not `base_range`
(`shipCandidates`). Landing on the target (`LandShip` →
`noteRivalLanding`) reaches it (`faction_mission_reached`); `give_up_days`
after `since` unreached it gives up (`stepRivalMission`, from `stepShip`;
`faction_mission_given_up`). Once reached, a settling mission keeps
`settle_bonus` on staying there.

**What the player learns.** The class from afar (tags, Factions tab); the
vessel at Contact; the mission (`LearnRivalMission`, `Known`) by Parley (a
Star Map message), the ship's log on a boarded bridge (`crashed_ship`'s
`clue`, its event id `rival_mission:<faction>`, read by picking it up), or
a prisoner taken (a Crew message; the prisoner's page carries the line; one
who joins takes the mission's first Past line with the vessel). Known, the
Factions tab shows a line under the faction's header (`rivalMissionLine`):
what it was sent to do and how it stands (bound for, reached and what it
found, gave up). An observer run shows it from the start.

**Tests:** `internal/campaign/rival_expedition_test.go` (rolled for every
human rival by the count and the boxes, the same every time, none for
another faction, saved; each vessel fitted at seeding; reached or given up
on the day, with its Legends line, and no pull on any other ship);
`internal/game/rival_expedition_test.go` (met: the vessel named, the evade
index; boarded: the warship deck, the log on the bridge, the armour worn;
Parley tells the mission and the Factions tab shows it; no rival make is a
player hull; surrender by vessel). vmtest: state
`campaign.factions.<key>.expedition` (`vessel`, `mission`, `target`,
`reached_day`, `gave_up_day`, `known`, `line`), `debug rival_expedition
<faction> <vessel> <mission>`; script `rival_expedition`.
