# Tutorial (Guided First Landing)

The tutorial is a data-driven list of steps evaluated against polled game
state. Nothing is hidden and no event types were added: a director reads a
snapshot each frame and advances when a step's rule holds. The whole feature is
meant to be easy to delete.

## Pieces

| Piece | Where |
|---|---|
| Step and topic data | `data/tutorial.json` |
| Definition, validation, Director | `internal/tutorial` (imports only `internal/objective`) |
| Saved progress, Travel lock, the extra location | `internal/campaign/tutorial.go` |
| Game bridge: flags, snapshot, progress sync, pad | `internal/game/tutorial_bridge.go` |
| Prompt panel | `internal/game/tutorial_panel.go` |
| Highlights | `internal/game/tutorial_highlight.go` |
| Training Ground | `data/maps/tutorial.json`, `data/biomes/tutorial_plain.json`, `data/scenarios/tutorial.json`, `data/scripts/scenarios/tutorial_setup.basic` |
| Toggle and start | `StartNewExpedition` in `internal/game/title_state.go` |
| Field Manual | `encyclopediaPanel` in `internal/game/dashboard_panels.go` |
| "Don't show again" | `config.SaveTutorialDefault`, `Config.TutorialOffDefault` |

Hooks into existing code: `tutorialFrameSite` at the top of `MainState.Update`,
`tutorialFrameDash` at the top of `DashboardState.Update`, `tutorialDraw` in
both `Draw` methods before the incident popup, `tutorialBlocksClick` in
`handleMouseClick` and `starMapPanel.inCanvas`, the Travel lock in
`starmap_panel.go`, `startTutorial` in `StartNewExpedition` and `confirmLoad`.
`activeTutorial` is nil whenever no tutorial runs, and every hook returns at
once then.

## Step schema

```json
{
  "id": "build_locker",
  "at": "tutorial",
  "context": "site",
  "target": "",
  "unlock_next": false,
  "title": "Build a storage locker",
  "text": "Build > Structures > Storage Locker, then click open ground...",
  "highlight": ["hud:cat_structures", "hud:build_storage_locker"],
  "topic": "building",
  "done": { "trigger": "structure_built", "structure": "storage_locker" }
}
```

| Field | Meaning |
|---|---|
| `id` | Stable key; saved in `TutorialProgress.StepID`, so editing the list keeps saves valid. An unknown ID restarts at the first step and catches up. |
| `at` | `tutorial`, `next` or empty. The rule is only evaluated while orbiting that location; `Observe` stops at a step whose `at` does not match. |
| `context` | Where the prompt is live: `site`, `ship`, `dash:<tab id>` or `any`. Elsewhere the panel shows a "go to..." nudge. Rules still evaluate everywhere, so out-of-order play passes steps silently. |
| `target` | `tutorial` or `next`: what `ui.dest_selected` and the `star:` highlight refer to. |
| `unlock_next` | The step from which the second destination is on the Travel lock's allow list. |
| `highlight` | Targets; every visible one is drawn, except that `region:` and `entity:` targets stand down while a storage inspector is open. |
| `topic` | Field Manual article the Manual button opens. |
| `done` | An `objective.Rule`. Every step completes on what the player does; there is no "Got it". |

`resource_gathered` rules must state an `op`: a blank op means equal, and the
loader rejects it. `internal/tutorial`'s data test also checks that every
structure, tech, blueprint and highlight the file names exists in `data/`.

### Highlight targets

| Target | Resolves through |
|---|---|
| `hud:<element id>` | `GUIManager.ElementBounds`: sidebar items such as `cat_orders`, `order_dig`, `build_storage_locker`; hidden when their menu or the sidebar is |
| `dash:<widget>` | Dashboard widgets: `locList`, `locateBtn`, `travelBtn`, `shipList`, `planList`, `beamDownBtn`, `beamUpBtn`, `scanBtn`, `returnSiteBtn`, `returnShipBtn`, `saveBtn` |
| `star:<tutorial or next>` | A ring around the planet on the Star Map canvas |
| `ship:hold` | The ship's supply pad, while aboard with its inspector closed |
| `inspector:beam` / `inspector:list` | The open storage inspector's Beam button or inventory list |
| `region:<tag>` | `level.Regions[tag]`, a 5x5 tile frame when the camera shows it |
| `entity:<blueprint>` | The first such entity in view (on the planet in orbit) |
| `ship:pod` | The first occupied stasis pod on screen aboard, while no inspector is open (colonist lives) |
| `ship:vat` | The first algae vat on screen aboard, while no inspector is open (farming) |
| `ship:breach` | The first hull breach on screen aboard with no Patch ordered, while no inspector is open (hull breach stage 1) |
| `inspect:wake` | The entity inspector's Wake button, when it shows |
| `job:<job id>` | That job's button in the open colonist panel; drawn over the panel (the one target a covering modal does not hide) |
| `btn:dashboard` | The site or ship's Dashboard button |

### ui.* flags

The bridge supplies these in a copy of the eval context's `Flags`; they are
never written to `level.Flags`. Latched flags hold for the rest of the step and
clear when it changes; the rest are computed each frame.

| Flag | Source |
|---|---|
| `ui.dest_selected` | Star Map selection is the step's `target` |
| `ui.at_tutorial`, `ui.at_next`, `ui.at_site` | Location in orbit; context is `site` |
| `ui.camera_panned`, `ui.camera_zoomed` | Camera differs from the step-start baseline (latched) |
| `ui.z_changed`, `ui.z_returned` | Camera Z left the baseline, then came back (latched) |
| `ui.paused` | `clockStopped()` seen true (latched) |
| `ui.colonist_panel_open`, `ui.colonist_panel_closed` | The site's colonist modal is up, or not |
| `ui.marquee_committed` | A Dig or Mine marquee was active, then released (latched) |
| `ui.inspector_opened` | A site storage inspector was open (latched) |
| `ui.dig_queued`, `ui.mine_queued`, `ui.forage_queued` | Such a task is in the site's queue |
| `ui.cargo_mined` | Site metal ore (stored plus loose on the ground) above baseline and site crystal at least 3 |
| `ui.metal_smelted` | Site metal (stored plus loose) at least a locker's cost above baseline (`smelt`, materials stage 3) |
| `ui.cargo_packed` | Hold metal (smelted, since materials stage 3) above baseline and at least a locker's cost, hold crystal above baseline |
| `ui.crew_aboard` | Nobody planetside, someone aboard |
| `ui.cargo_landed` | Site metal above baseline |
| `ui.locker_added` | Site `storage_locker` count above baseline |
| `ui.carrying:<blueprint>` | In any colonist's bag (craft output, which the eval context misses) |
| `ui.pod_inspected` | The entity inspector was open on a stasis pod aboard (latched) |
| `ui.vat_inspected` | The entity inspector was open on an algae vat aboard (latched; farming) |
| `ui.patch_ordered` | Every hull breach aboard has a Patch ordered, or none is left (hull breach stage 1) |
| `ui.awake_3` | Three or more people awake (ship and planet) |
| `ui.at_starmap` | Context is `dash:starmap` |
| `ui.job_set:<job>` | Someone on the site holds that job by the player's choice |
| `ui.supplies_landed` | Site storage holds the hold's 15 metal, 2 cloth, 4 wood and 8 stone (`beam_metal`; the wood since materials stage 1, the cloth, in place of 3 biomass, since stage 2, metal in place of 10 metal ore and the stone since stage 3) |

Baselines (`TutorialProgress.Baselines`) are captured when a step starts and
saved, so a reload mid-step does not move the goalposts. The entity scan runs
every 30 real frames; flags and the director run every frame, paused or not.

## Saved state

`Campaign.Tutorial *TutorialProgress` (`omitempty`, nil with the toggle off): `StepID`, `Done`, `Skipped`, `NextLocationID`, `Unlocked`,
`Baselines`, `PadPlaced`, `ClockHeld` (colonist lives: everyone's day held at
10:00 until the `workbench` step), `RationsLanded` (the second world's pad was given
rations). `Location.Tutorial` marks the Training Ground so
`MaybeTravelQuests` never posts contracts to it.

## The Training Ground

`data/maps/tutorial.json` is `internal: true` (so `mapdef.Random` never rolls
it), 64x64x10, flat (`mountain_frequency: 0`), with `center_start: true` so the
planet primer tags the centre as `starting_floor` and the plaza lands there on
every seed. Its biome `tutorial_plain` is plains without the trees. The scenario
has `hostile_max: 0`, no spawn rules, fixed lighting, and is in no
`location_templates.json` pool. The setup script places a colony-owned
`teleporter` pad, a rock outcrop with five ore and five crystal tiles on its
west face, twelve rations on the ground, and tags `tut_pad`, `tut_outcrop` and
`tut_rations`.

`campaign.AddTutorialLocation` adds the location 5-7 units from the Wreck Site
(where every expedition starts adrift, at its landfall outside the rim) on the
side away from the galaxy's centre, drawing from its own RNG so the generated
galaxy and `GenSeq` are unchanged. It is nearer than every system (its radius
shrinks when the landfall system is nearer than 8), so the landfall system
(`Campaign.StartID`) becomes the tutorial's second destination
(`NextLocationID`); the ship stays adrift until the player jumps.

## Adding or changing a step

1. Edit `data/tutorial.json`. Keep IDs stable for existing steps.
2. If the rule needs a new fact, add a `ui.*` flag in `tutorial_bridge.go`
   (`evalWithFlags` or `updateLatches`) rather than a new event.
3. Run `go test ./internal/tutorial/ ./internal/game/ -run Tutorial`. The
   headless walkthrough (`tutorial_walkthrough_test.go`) drives every step
   through the real game methods and worker AI; extend it for a new step.

## FTL travel (as built)

`docs/brainstorm/ftl_travel_plan.md` design 7, revised by the owner
(2026-11-29): the tutorial travels asleep, then wakes the crew, and says
why travel is done asleep (in the crew's words: setting_lore.md decision 8).
Ignoring the warning is the player's choice, under the ordinary rules: no
roll is special-cased.

**The order (31 steps).** `sleepers` (inspect a pod; they stay asleep),
`to_bridge` (the Star Map), `choose_planet` (Travel Here, then FTL jump;
highlights `dash:travelBtn`, `dash:tmFTL`, `star:tutorial`; done on
arrival), `wake_crew` (`at: tutorial`, aboard: wake three; highlights
`dash:returnShipBtn`, `ship:pod`, `inspect:wake`), `beam_party` and the
rest as before, then after `crew_up`: `all_to_pods` (highlights
`dash:podsBtn`), `next_jump` (FTL jump, asleep runs by itself),
`wake_again` (aboard: wake three), `land_again` and on.

**Nothing stalls on a hop made awake.** `ui.all_asleep` is someone in a pod,
nobody planetside, and nobody aboard who could still go
(`WorldManager.couldSleep`: a person walking to a pod or with a free pod
they can reach). One marked "Can't bear the pods", one with no pod to
reach, or a robot does not hold the step up. `wake_crew` and `wake_again`
are done on three awake anywhere (`ui.awake_3`), so whoever stayed awake
counts and none need be the same three. A found thing aboard is never in
the start room (where the hold is), and nothing in the tutorial works
aboard; a turned robot counts toward the awake but holds nothing up. The
next destination stays locked until `next_jump`, so the player cannot
leave the Training Ground with `all_to_pods` unmet.

**The travel modal and the tutorial.** It opens below the tutorial's
panel; while it is up the tutorial's highlights stand down except the
modal's own (`dash:tm*`), and the Star Map marker is hidden
(`modalCovering`).

**Tests.** `TestTutorialWalkthrough` walks it asleep;
`TestTutorialWalkthroughAwakeHop` wakes three before the first jump, takes
them through it awake (the warning, the second click), then marks one
"Can't bear the pods", leaves a found thing aboard and a turned robot, and
still reaches the end. vmtest `tutorial` turns played journeys on and
makes both jumps through the modal.

## Colonist lives (as built, 2026-11-28)

Built from `docs/brainstorm/tutorial_lives_plan.md` (decisions 1 to 6) on the
lives branch. The owner folds these notes into the plan.

**The step list (29).** `sleepers`, `wake_crew`, `to_bridge` (aboard, first:
the tutorial opens on the ship), `choose_planet`, `beam_party` (three),
`to_site`, `camera`, `z_levels`, `pause`, `select` (text: the Who tab),
`close_colonist`, `haul_food`, `beam_metal`, `build_locker`, `dig`,
`set_job`, `mine_cargo`, `storage`, `needs` (text: mood), `meal`,
`workbench` (text: the day begins), `craft` and `research` (a line each on the job they
open), `pack_cargo`, `crew_up`, `next_jump`, `land_again` (three),
`land_cargo` (text: rations too), `first_build`. The existing 24 ids are
kept. `the_day` was later folded into `workbench`.

**Jobs on, clock held.** `lives.Paused` no longer covers the tutorial: jobs
apply throughout. `lives.HeldHour` holds everyone's day at 10:00 while
`TutorialProgress.ClockHeld` is set (new tutorials start held; saved);
reaching the `workbench` step clears it (`releaseClock` in `onStepChanged`,
also when a catch-up passes it). The second world runs under
the real day (decision 4). `lives.HourNow` is the hour the rules read.

**Choices on the open items.**
- `meal` finishes when the dining table is built (never stalls); its text
  tells the player to look for the mood reason later.
- `the_day` was its own step, done on the workbench's order, followed by
  `workbench`; it is now `workbench`'s text, and the clock is released as
  that step starts.
- `beam_metal` also lands 2 cloth (`ui.supplies_landed`; 3 biomass before
  materials stage 2 made a sleeping bag of cloth), so `craft` needs no trip
  back to the ship, and (materials stage 1) 4 wood for the `needs` step's
  bed and the `meal` step's table, which are built of wood. The hold
  (`startingResources`) carries 100 cloth since stage 2.
- Supplies: the Training Ground's 12 rations cover three; the hold's metal
  stays 10 (the walkthrough mines 17 more before the bed, table, bench and
  lab). The rations on the second world were not covered: under the real
  day the crew starved there. The bridge now puts 9 ration packs in the
  second world's pad once on arrival (`landRations`,
  `TutorialProgress.RationsLanded`, saved), and `land_cargo` says so.
- `wake_crew` asks for three (decision 6), done on three awake; the Wake
  button is framed in the inspector, which sits high so the tutorial panel
  does not cover it.
- `to_bridge` is done on the Star Map (the Dashboard button is framed).
- A job with work queued and nobody in it now draws +5 in a person's own
  choice (`ChooseJob`), and nobody changes job mid-task.

**Where a step can stall.**
- `haul_food`, `build_locker`: until someone is a Labourer (people choose at
  once; Labourer has the default draw).
- `craft`, `research`: if the labourers are busy hauling mined ore and the
  player's Miner keeps the job the player gave, nobody takes the new job
  until the player sets it (the step text says so, and to pick someone
  other than the Miner). The walkthrough and the vmtest set it.
- `pack_cargo`: if the only Miner was moved to Crafter or Researcher, mining
  stops; the vmtest makes someone a Miner again before packing.

**Status line.** `statusText` draws one line on the panel's button row:
a live count (`haul_food`, `beam_metal`, `mine_cargo`, `research`,
`pack_cargo`) or, in amber, what the step waits on (no Miner or no Mine
orders while mining, no Crafter or Researcher once the work is queued,
short of metal with no Miner while packing). Jobs and orders come from the
throttled scan (`scanTasks`).

**Build cursor.** On a step whose highlight names `hud:build_<kind>`, one
placement of that kind closes build mode (`placesOne`), so a click meant for
the next order does not lay a second.
- `first_build`: the second world runs under the real day. Starvation was
  the killer and the pad's rations answer it. Hostiles at landing are rare
  (a probe of seeds 1 to 15: worms on one, static spore pods on two, none on
  the rest) and the step is short (about 150 to 650 ticks); neither test
  clears them now.

**Tests.** `TestTutorialWalkthrough` drives all 29 steps (the campaign clock
now runs in its tick helper, so the later steps run under the real day);
`vmtest/scripts/tutorial.jsonl` the same with real input. The older bridge
tests start past the steps aboard (`newTutorialWorld` with the crew-waking
test hook on).

## Farming (as built)

Farming stage 1 adds one step, `vat` (`at: tutorial`, `context: ship`),
after `wake_crew`: the ship's algae vat is framed (`ship:vat`), and clicking
it opens the entity inspector with its Vat section (grown, tended or not,
Farmers aboard), which latches `ui.vat_inspected` and passes the step.
Topic `farming`. 32 steps. A click on a vat now opens the entity inspector
anywhere. `TestTutorialWalkthrough` and `TestTutorialWalkthroughAwakeHop`
open the vat's inspector aboard (the awake run reaches the step on the
Star Map, `wake_crew` passed silently); vmtest `tutorial` clicks `ship:vat`
(frame `s04b_vat`).

## The damaged opening (as built)

[expedition_setup_plan.md](../brainstorm/expedition_setup_plan.md) stage 0
(developer detail: [the_ship.md](the_ship.md), "The damaged opening"). The
tutorial opens damaged like every human run; the part lies on the Training
Ground (`Opening.PartAt`), placed by the fixture code at
`tutorial_part_offset` (-1, -7) from the landing, north of the plaza and
clear of the pad, rations and outcrop. 36 steps then (37 since hull breach stage 1, below); every existing id kept.

**The order.** `sleepers` (text: out of the crossing, failed pods, sealed
rooms), **`drive`** (aboard: the drive framed, `ship:drive`; a click orders
its repair; done on `ui.drive_ordered`), `to_bridge`, `choose_planet`
(regular speed: highlights `dash:travelBtn`, `dash:tmRegular`,
`star:tutorial`; the crew's reason for travelling asleep at regular speed is
food and age, never the hop), `wake_crew` ... `mine_cargo`, **`salvage`**
(site: `entity:drive_wreck`; a click orders it cleared, the Miner frees the
part; done on `ui.part_found`; the status line waits on a Miner),
`storage` ... `pack_cargo`, **`part_up`** (beam the part up from the
container holding it, or beam up its carrier: `ui.part_aboard`),
`crew_up`, **`repair_drive`** (aboard: `ship:drive`, `job:labourer`; done on
`ui.drive_restored`; the status line says what it waits on: no order, the
part not aboard, nobody aboard a Labourer), `all_to_pods`, `next_jump` (now
the first FTL jump, carrying the crew's words on why crews jump asleep),
`wake_again` and on. Topic `drive` in the Field Manual.

**Flags.** `ui.drive_ordered` (a repair order at the drive in the ship's
queue), `ui.part_found` (the part aboard, or on the site: storage, the
ground, a bag), `ui.part_aboard` (in the hold or carried aboard),
`ui.drive_restored`. Each is also true on a run that opened sound, so a
sound tutorial passes the four steps silently.

**Nothing stalls on a choice.** The first trip is regular speed, safe
awake: whoever is woken early only eats (measured: three awake for the 8 to
12 days reach peak hunger 45 of the 70 that sends them to eat; no ration is
used). No haunt or mark can exist before the repair, since no FTL hop can be
made before it. A pod-dreading or marked person, a found thing and a turned
robot (the awake walkthrough injects them after the repair) hold nothing
up as before. The repair needs a Labourer aboard: if the player gave all
three other jobs, the step's text and status line say so.

**Tests.** `TestTutorialWalkthrough` and `TestTutorialWalkthroughAwakeHop`
open damaged (`openingOn`): FTL refused, regular speed, the wreck cleared,
the part beamed up, a Labourer fitting it; the awake run takes three awake
through the regular-speed trip. vmtest `tutorial` does the same with real
input.

## Hull breach (hull breach plan, stage 1)

[hull_breach_plan.md](../brainstorm/hull_breach_plan.md), decision 5. The
tutorial ship (the colony hull) always opens with one breach tile, the
engine room's top left corner (the right-hand corners lie under the hover
panel at the screen's edge), and a step, **`patch`**, between `drive` and
`to_bridge`: aboard, `hud:cat_orders`, `hud:order_patch` and `ship:breach`
framed (the hud targets resolve on the ship's own sidebar while the step's
context is `ship`); Orders → Patch and a click on the breach pass it on
`ui.patch_ordered`. Nobody is awake yet, so the order waits; a Labourer
aboard patches it later (in the walkthrough, when the crew is back for the
repair), suited from the rack. The hold carries the patch's metal on top
of the 10 the beam step asks for (`tutorialPatchMetal`, from `hull_patch`'s
cost), so `pack_cargo` and `crew_up` see 2 more aboard until it is patched.
37 steps; every existing id kept. Topic `suits` in the Field Manual.

**Ship stations 2b (air)** adds a step, **`patched`**, between `vat` and
`beam_party` (39 steps; the owner, 2026-12-21: "Before beaming down"): the
engine room has no air until the breach is patched, so the landing waits
for it. It passes on `ui.breach_patched`: no breach left aboard and no
space suit worn (else the patcher beamed down in the ship's suit).
`ship:breach` frames the breach even with its Patch ordered. The crew wake
in their sleeping hours, so the step lasts about 1,600 ticks in the vmtest;
the drive's repair later is done in air, at full speed.

## Materials stage 3 (as built)

Costs ask for metal, which a Refiner smelts from metal ore
(`materials_plan.md`, stage 3). Nothing is added before the first build.

- **The hold** (`tutorialHoldStock`) carries 15 metal (`tutorialHoldMetal`:
  the locker 2, workbench 4, lab 4 and Basic Metallurgy 5), plus the patch's
  2 (`tutorialPatchMetal`, the hull patch's metal), and no metal ore.
- **`beam_metal`** beams 15 metal, 2 cloth, 4 wood and 8 stone
  (`tutorialSupplyStone`, the smelter's cost); the status line counts all
  four. The workbench text no longer says mined ore counts.
- **`smelt`**, a new step after `research` and before `pack_cargo` (38
  steps): build a smelter (`hud:build_smelter`, `entity:smelter`), make
  someone the Refiner, queue Smelt Metal; done on `ui.metal_smelted`. The
  status line counts the metal smelted, or warns that nobody is the Refiner
  once a smelt is queued.
- **`mine_cargo`** counts metal ore (`siteOre`, baseline `site.metal_ore`);
  `pack_cargo` and `land_cargo` count metal (`site.metal`, `hold.metal`).
  `pack_cargo`'s warning names the Refiner when the site is short of metal.
- The walkthrough (`TestTutorialWalkthrough`) mines a locker's worth of ore
  twice over, then builds the smelter, sets the Refiner and queues two
  smelts; the vmtest `tutorial` script does the same.

## Materials stage 4 (as built)

Made parts (`materials_plan.md`, stage 4). No step is added. The drive
repair (`ftl_drive`) costs the drive part and 2 machine parts; the hold
(`tutorialHoldStock`, from `defaultHoldStock`) carries 8 machine parts, 4
circuits and 4 seals, so the Labourer fetches the parts from it with the
drive part. The `repair_drive` text says so. Nothing the tutorial builds
before then (locker, workbench, lab, smelter, bed, table) costs parts.
