# VM Play-Testing (`go tool vmtest`)

The game runs as an Ebitengine VM guest, plays a JSON-lines script with
injected mouse and keyboard input, and writes numbered PNG frames, a state JSON
per frame, and a log. Use it to see a change on screen, and to check it with
asserts, without a window and without touching your desktop.

The framework is mlge's: the host is `github.com/mechanical-lich/mlge/cmd/vmtest`,
a `tool` in `go.mod` (so it is built against this module's Ebiten), and the
game side is `mlge/vmtest/guest`. **The engine reference is mlge's
[`docs/vmtest.md`](https://github.com/mechanical-lich/mlge/blob/main/docs/vmtest.md)**:
script ops and comparisons, keys and paths, output layout, `diff`, the hook
interface, `vmtest.json` and the release check. This page covers what is
Landing Party's: how to run it here, the state summary, the target names, the
debug commands and the starter scripts.

macOS only for now. History: `docs/brainstorm/vmtest_plan.md` (the original
design) and `docs/brainstorm/vmtest_mlge_plan.md` (the move into mlge).

## Run a script

```bash
make vmtest SCRIPT=new_expedition LABEL=before
```

`SCRIPT` is a name under `vmtest/scripts/` or a path to a `.jsonl` file.
`LABEL` defaults to the short git hash. `make vmtest-all` runs every starter
script, `VMJOBS` (4) at once (`scripts/vmtest_par.sh`), and fails if any
fails. Asserts and state are the same side by side, but frames pick up a
little more wall-clock animation noise under load, so a `make vmtest-diff`
should compare two runs made the same way (both alone, or both in
`vmtest-all`). Without make:

```bash
go tool vmtest run -label before new_expedition
```

Frames land in `vmtest/out/<script>/<label>/` at the logical 1152x800, so
pixel (x, y) is click coordinate (x, y). Compare two runs:

```bash
make vmtest-diff SCRIPT=new_expedition A=before B=after
```

To compare against a committed revision, run the same script from a
`git worktree` of that revision. Do not use `git stash`: the stash is shared by
every session.

Expected noise between identical runs: up to about 0.2% of pixels from
wall-clock tile animation (the tutorial's later frames sit closest to that
line), and more on a frame where a wall-clock effect covers much of the
screen (the radiation overlay's shimmer, emote bubbles' bob). State should
match exactly. Known game-side noise: the research and crafting lists print
multi-resource costs in map order, so those rows can swap between runs.

A script runs many times faster than real time, so nothing in the
simulation may read the wall clock: mlge's stopped-task delay runs on game
time (`task.SetClock`, set in `NewGame`), and the same script plays the same
way every run. Two things the game does by the wall clock or at random are
pinned in the guest (`vmHook` in `internal/game/vmhook.go`):

- A fast-forwarded journey runs its ticks a frame by count
  (`fastForwardWallBudget` off), not until the frame's wall-clock budget is
  spent. With the budget, how many ticks a frame ran depended on how busy
  the host was, so a journey arrived on a different tick each run and every
  later step shifted (the tutorial's drive down, `ftl_journey`).
- Entities' stable IDs come from a seeded sequence
  (`components.SeedStableIDs`), not the global random source. IDs decide
  who a pairing names first and key a grief mood, so they showed up in
  state (`lives_family`, `lives_ties`).

To check a script for a leak, run it twice the same way and diff the runs:
any state difference is one.

## Configuration

`vmtest.json` at the repository root: the guest is `./cmd/game`; the sandbox
links `assets/` and `data/` except `data/config.local.json`, which is written
from the script header's `config` (your own local config is never used); saves
go to an empty `sandbox/saves/`. The screen size comes from the game's
`Layout`, i.e. `data/config.json`. `stable_id` is ignored by `diff` on top of
the engine's defaults.

## The hook

`internal/game/vmhook.go` (build tag `ebitenginevmguest`) is `lpHook`, the
game's `guest.Hook`. `Game.Run` wraps the game with `guest.Wrap`, which in
release builds returns the game unchanged. The current screen is
`StateMachine.Current()`. Its test runs with
`go test -tags ebitenginevmguest ./internal/game`.

### State summary

`transit` (null, or the journey under way: `from`, `to`, `mode`, `ticks`,
`done`, `days_left`, `fast_forward`, `auto`), `posts` (ship stations stage
2a, absent until someone holds a post job or the drive or life support has
worn a point: `holders`
and `staff` by job, `drive`, `air`, `stale`, `awake_limit`, and under way `gained`, `lost`,
`elapsed`, `nav`), `awake` (who a hop would
expose), `travel_modal` (`to`, `ftl`, `regular`, `awake`, `ftl_button`,
`armed`; `modal` lists `travel` while it is open), `pods`, `free_pods`,
`to_pods` (FTL plan, stages 1 and 2), `shield` (`condition`, `band`: stage 4);
`state` (`title`, `dashboard`, `site`, `ship`, `settings`, `end`),
`title_screen`, `title_fields`, `dash_tab`, `status`, `selected_location`
(`id`, `name`, `fuel_cost`, `summary`, `history_summary`: the summary is the
site history's line; `tier`: the Star Map tag, `threat`, `hazard` or `quiet`), `legends` and `legends_text` (the Legends tab's
chronicle, when it is open), `legends_visible` (the chronicle lines on
screen), `legends_at_top`, `legends_at_bottom`,
`tick`, `hour`, `day`, `campaign` (`name`, `seed`, `location_id`,
`location_name`, `scenario`, `chapter` (the site history's chapter event, `""`
when quiet), `tier`, `known_events`, `adrift`, `in_orbit`, `lost`,
`known_techs`, `faction_count`, `presences` (location id → population),
`fleets`, `known_fleets`, `ships` (faction ship id → the site it is landed
on, `""` in flight), `diplomacy` (settlement faction → `neutral` /
`hostile`), `ship_fleets` (phase D: ship id → `doctrine`, `tier`, `landed`,
`to`, `mothership`, `returning`, `boarded`, `known`, `crew`) and `encounter`
(the pending or last interception: `fleet`, `doctrine`, `at`, `pending`,
`answer`, `outcome`, `fuel_cost`, `boarding`; null for none)), `faction` (on a site: its first faction presence
as built, `id`, `stage`, `population`, `bodies`, `morphs` (morph → count),
`types` (type → count), `launcher`; for the hive (phase E2) also `units`
(type → bodies, eggs and young as their type), `eggs` (type → eggs),
`larvae`, `resin` (its creep share), `biomass` (in its pools), `built`
(`hive_heart`, `biomass_pool`, `egg_cluster`, `evolution_chamber`,
`egg_launcher`, `resin_bloom` within its radius) and `ordered` (its
director's orders by kind)), `autonz` (on a site with an autonz settlement
built, phase E3: `id`, `stage`, `units` (type → workers), `tiers` ("enforcer
bronze" → workers; no doctrine has tiers now), `materials` ("enforcer flesh" → workers: print
materials, a body with none counted as metal), `built` (structure → standing within its radius),
`centre`, `conversion`, `techs` (its settlement's) and `ordered`), `rival` (on a site: its first faction settlement,
`name`, `faction`, `stance`, `workers`, `stage` and `level_stage` (the
presence's stage and the stage stamped on the level), `conversion` (phase E:
the converted share of its patch, read live, for a doctrine with a
conversion tile), `built` (what stands within 12 of its camp's centre, by
blueprint) and `ordered` (its director's orders by kind)),
`fuel`,
`hold`, `site_storage`, `site_structures`, `crew` (name, where, x, y, z, task; a human's `age`, `origin`, `traits`, `job`, `mood`, `moods` (the reasons' ids), `drafted`, `phase`, `ties`; a wounded body's `wounds` ("burn grave medkit": kind, severity, treatment or `untreated`), `down`, `carried`, `infected` (stage 2); a person marked by old wounds, `marks` ("Limp, Scarred")), `hurt` (wounds stage 1: name to `wounds`, `down`, `carried`, `in_bed`; stage 2 `infected`), `ill` (wounds stage 3: name to `sick` ("radiation_sickness serious untreated"), `down`, `in_bed`, `keeps_to_bed`, `page`, `health`), `underfed` (piece 5: name to "underfed" or "badly underfed"), `caught` (piece 4: name to what they have caught that does not show yet, "landing_fever air"), `medkits`, `medicine` (held aboard and on the site in view, stores and bags), `sleepers` (the ship's stasis pods still occupied), `life_hour` (the hour of a person's day), `crew_moods` (ship stations stage 1: the crew's mood reasons counted by id), `stations` (on a level: `looks`, the ship stations by look; `dark_now`, how many are drawn dark on auxiliary power; aboard, `rooms`, the hull's rooms counted by department), `crew_phases` (day length plan: the crew everywhere counted `working`, `free`, `sleeping` by the phase of their day, and `in_bed`, `lying_down`, `resting`), `star_tick` (the day's tick, of 18,000), `speed` (the speed keys' factor: 1, 2, 4 or 12), `young` (babies, children and teens: name, stage, days, blueprint),
`crew_at`, `crew_on_site`, `loaded`, `owed`, `tutorial` (`step`, `index`,
`count`, `done`, `skipped`, `ended`, `panel_covered`), `modal` (open modals, `incident` and `encounter` among them), `incident`, `notifications`,
`context` (the HUD's hover hint: `title`, `body`), `entity_inspector` (the open entity inspector: `title`, `blueprint`, `lines`, `text` (the lines joined), `wake` (its Wake button shows); absent when closed, `entity_inspector` then not in `modal`),
`paused`, `pause_text`, `speed_text` (the HUD marker: "SPEED x12" above speed 1, the pause text while paused), `cursor_mode`, `build_mode`, `cursor_label` (the label drawn by the cursor: "Mine", "Build: Bed"; "" in the default mode), `hover_task` (the tasks the hovered tile's panel names, "" for none), `hover_waiting` (the hovered order's "Waiting:" reason, `task_waiting.go`, "" for none), `take_apart_tasks` (open take-apart orders), `alerts` (the ship alerts on screen, `ship_alerts.go`: `key` and `text` each, most urgent first; `[]` off the ship's level), `camera`, `selected`,
`settlement`, `view_room` and `view_module` (the named room and station
module at the view's centre; aboard, a hull room is named by its
department, ship stations stage 1), `in_view` (blueprint → count on screen),
`messages` (last 10), `observer_run` (an observer run), `spread_run` (a race run, phase F), `race` (the player's doctrine), `player_sites` and `player_site_count` (the worlds the player holds in a race run), `hud` on a site (phase F step 2: the doctrine's interface as drawn: `slots`, `resources` (slot → value), `orders`, `unit_modal` (the sections the unit modal drew last), `unit_jobs` (its job buttons' ids), `unit_tabs` and `unit_tab` (its tabs as drawn and the chosen one), `unit_tooltip` (the title of the panel row tooltip that shows, or empty), `unit_title`, `research_title`, `research_hull` (the research modal's Hull section: a grey run's saucer, phase F step 6)), `panel` (the open structure panel's `title` and row kinds), `prints` (the player's bodies with a print material by "type material tier"), `craft_recipes` (the crafting modal's rows' recipe keys, "" for a locked row; kept after it closes), `taken_over` and `launch_target` (the player's presence on the site: the rung groups taken over, the armed aim), `shown_presences`
and `shown_fleets` (what the Star Map shows of the factions: everything in
an observer run, the seen ones otherwise), `expedition` (the
run's expedition fleet: `landed`, `site` (the site it is landed on, "" in
flight or at the Wreck Site), `to`, `crew`, `fuel`, `last_move`), `viewing`
(the planet the viewer is on, "" on the ship or the dashboard), `loaded`
(the planet IDs in memory) and, only with two or more ships of the
player's (multiple ships stage 2), `player_ships` (each: `id`, `name`,
`make`, `location_id`, `orbit`, `in_transit`, `in_view`, `fuel`, `awake`,
`asleep`, and for a claimed or launched ship `deck`, its level's size,
"100x100x4" since getting a ship stage 4), `shipyard` on a level with a
shipyard (getting a ship, stage 4: `yards`, each `id`, `size`, `x`, `y`,
`z`, `w`, `h`, `unlaid` (plates still to lay), `pieces` (the hull's tiles),
`inside` (the floors it closes in), `open` (how many of those are open),
`helms`, `problems` (the console's lines of what keeps it from launching,
empty when it may); since stage 5 `decks` (the decks with hull),
`unjoined`, `column` (the column's decks), `gantry`, `view_deck` (the
camera's deck counted from the yard's)), `entity_inspector.launch` (true on a shipyard
console with the Launch button), and on a site `location` (its ID), `view_label`
(the HUD's `VIEWING …` line; `ABOARD <ship>` on a deck with two or more
ships), `observer` (observer mode: a run or the lock),
`rival` (the faction settlement on the level, an observer run's expedition
included; since farming stage 4 its `farm`: `vats`, `vats_tended`, `plots`,
`plots_sown`, `kept`) and
`opening` (the damaged opening, null on a run that opened sound:
`drive_down`, `drive` (its blueprint), `part_at`, `part_aboard`,
`part_carried` (someone carries it), `part_fitted`, `repair_ordered`, `dead`
(names), `dark_pods`, `sealed_doors`, `failed_pods`, `graves`, `debris`,
`breaches`, `ambient` (the ship's light), `restored_day`), `scan_button`
(the Star Map's Scan text), and
`settlement_stats`: `alive` and `dead` (colonists alive on the level, and
who died on it), `beds`, `lockers` (storage the colony owns), `food` (food
items stored or carried), `build_queue` and `tasks` (open build orders, all
open orders), `research` (a research order open), `techs`, `day`, `tick`,
`built` (structures the colony finished on this level, by type), `ordered`
(the director's orders by kind, `build:bed`, `research:<tech>`,
`mine:<resource>`, `haul:<blueprint>`, `craft:<recipe>`) and `cancelled`
(its orders given up as stuck). Fields that do not apply to the current
screen are absent or null.

### Targets

Names resolve to the element's centre on the current screen. A name that does
not resolve fails the step and the log lists every name that does. To list
them at the end of a script:

```bash
make vmtest-targets SCRIPT=new_expedition
```

| Kind | Names |
|---|---|
| `title:` | `new`, `load`, `settings`, `quit`, `name`, `seed`, `tutorial`, `factions_minus`, `factions_plus`, `race_prev`, `race_next` (the Race row, phase F), `max_derelicts` (the Max derelicts box, getting a ship stage 3), `launch`, `cancel`, `load_confirm`, `load_cancel`, `save:<campaign dir>` |
| `tab:` | `starmap`, `crew`, `inventory`, `quests`, `encyclopedia`, `legends`, `factions`, `colonies` (remote command) |
| `dash:` | the tutorial's names: `nextShipBtn` (the Star Map's Next ship, two or more ships), `shipName` and `renameBtn` (the Ships tab's rename), `xferSendPerson`, `xferAmount`, `xferSendCargo`, `xferOther` (its transfer section), `travelBtn`, `locateBtn`, `scanBtn`, `shipList`, `planList`, `beamDownBtn`, `beamUpBtn`, `returnSiteBtn`, `returnShipBtn`, `saveBtn`, `locList`, `podsBtn` (All to pods); while the travel modal is open `enviroToggle` (Beam down in enviro gear, under the On Ship list, on a ship with a suit locker), `tmFTL`, `tmRegular`, `tmCancel`; while the scan report is open `scanOk` |
| `row:` | `colonies:<n>` or `colonies:<location id>` (the Colonies tab), `ships:<n>` or `ships:<ship id>` (the Ships tab), `xferPeople:<n>` and `xferCargo:<n|blueprint>` (its transfer lists), `locList:<location id>`, `shipList:<n>`, `planList:<n>` (Star Map lists; a row scrolled out of view does not resolve); `locList:yours:<n>`: the nth world the player holds in a race run, scrolled into view; `crew:<n>`: the Crew tab's nth row (wounds stage 1) |
| `star:` | `tutorial`, `next` (planet on the Star Map canvas) |
| `legends:` | `chronicle` (the Legends tab's scrolling chronicle), `datapads` (its "Datapads read" filter row, once a datapad was read) |
| `gi:` | `beam_down`, `beam_up` (Global Inventory tab) |
| `inspector:` | `beam`, `list`, `amount`, `all`, `close`, `item:<blueprint>` |
| `ship:` | `hold` (the supply pad, aboard the ship), `drive` (the FTL drive: the damaged opening) |
| `hud:` | any HUD element ID: `cat_orders`, `cat_structures`, `order_dig`, `order_mine`, `order_default`, `build_<type>`, `sub_back` |
| `menu:` | the Esc menu: `save`, `load`, `newgame`, `quit` |
| `modal:` | `<modal>:close`, `<modal>:<element id>`, `<modal>:row:<list id>:<n>`, `<modal>:item:<list id>:<text>` for `colonistModal`, `craftingModal`, `researchModal`, `mainMenu`, `saveModal`, `loadModal` (mlge's `minuitarget.Modal` grammar) |
| `entity:` | `<blueprint>` (first on screen) or `<blueprint>:<n>` (nth on screen); `<blueprint>` also resolves aboard the ship (a grey run's vat and console) |
| `region:` | a level region tag, e.g. `tut_rations` |
| `tile:` | `x,y,z` (on screen, camera level) |
| `alert:` | `n`: the nth ship alert's line on screen, 0 the top one (`ship_alerts.go`) |
| `focused` | the tile the entity the last `debug focus` found stands on now (pause first so it holds still) |
| `inspect:` | `close` (the entity inspector's Close button), `wake` (its Wake button, on an occupied stasis pod), `pick` and `sleep` (Who and Put to sleep, on an empty pod), `launch` (Launch, on a shipyard console) |
| `airlock:` | `0` and up: the floor between the airlock's two doors, in reading order (the hulls' chambers have six tiles); `in<n>` and `out<n>`: the free floor on the ship's side of it and outside it, nearest first; `waiting`: the first person waiting at it |
| `yard:` | `gap` and `helm`: the tile the last `debug yard hull` left out of the hull's wall, and a free floor inside it (getting a ship, stage 4) |
| `ship:pod` | the first occupied stasis pod on screen aboard that can be opened (the tutorial's wake step; a dark pod of the damaged opening is passed over) |
| `holding:` | `<blueprint>`: the first storage container on the site on screen holding some (the damaged opening: wherever the drive part was put) |
| `unittab:` | `who`, `work`, `status`, `gear`: the unit modal's tabs, when shown |
| `job:` | `<job id>`: that job's button in the unit modal, or the Work tab while another tab is open |
| `settle:` | `dx,dy` from the colony centre |
| `tutorial:` | `skip`, `manual`, `close`, `collapse` |
| `popup:` | `pause`, `travel`, `view`, `ignore` (incident popup); `evade`, `board`, `parley` (the Contact popup while an encounter is pending, phase D) |
| `btn:` | `dashboard`, `ff` (a journey's Fast forward, aboard or on a site, while in transit) |
| `factions:` | `site:<location id>`: the Factions tab's first row that selects that site (a site it holds, or where a fleet is or is bound) |

`dash:`, `star:`, `ship:`, `inspector:`, `region:`, `entity:`, `tutorial:` and
`popup:` reuse the tutorial's highlight resolvers, so they work with the
tutorial off.

### The pregenerated galaxy

Every system is listed on the Star Map, so a row target scrolls its row into
view first. `row:locList:start` is the landfall system's row and
`row:locList:unidentified:<n>` the nth nearest seen system nobody has identified
(the galaxy's ids move with the seed); the location id `start` in any debug
command also names the landfall system, `controls` (and
`row:locList:controls`) the first gate's controls world, `controls<n>` gate
n's and `gate<n>` gate n itself (1-based, in `campaign.gates` order); the
first gate's id is `gate`. State: `campaign.start_id`,
`campaign.galaxy_size`, `campaign.galaxy_shape`, `campaign.systems` (the
systems and the gate), `campaign.identified`, `campaign.seen` (systems and
the gate on the map), `campaign.sight_range`, `campaign.gate_identified`,
`campaign.location_identified`, `campaign.gate_on`, `campaign.gate_on_by`,
`campaign.controls_id` (those four the first gate's), `campaign.gates` (each
gate's `id`, `controls_id`, `on`, `on_by`, `seen`, `identified`,
`guardians`), `campaign.gate_count`, `campaign.gates_lit`,
`selected_location.gate_jump` and `.travel_days`, `.map_id` and `.yield`
(the resource hint's `wood`, `biomass`, `metal` words, identified only), `travel_button` (the Star
Map's Travel button text), `vault_guards` (on a controls world: the living
keeper and guardian set on the vault's floor), and `title_fields.size` on New Expedition
(targets `title:size_prev`, `title:size_next`) with `title_fields.max_derelicts`, the Max
derelicts box's text. A site a script needs is
found with `make history-dump HFIND=<terms>` (every system of the galaxy is
searched) and reached with `debug travel <id>` when it lies beyond the
starting fuel (200).

### Debug commands

| `debug` cmd | Does |
|---|---|
| `gate` | On a controls world's level, frames the gate's controls (dark or lit) down in their vault; click target `entity:gate_controls_dormant` orders them repaired |
| `fuel <n>` | n more fuel in the ship's hold (a script travelling without refining it first) |
| `light_gate <n>` | Lights gate n (1-based) by the player, as its controls' repair would: the reveal, the Legends line, the Star Map list rebuilt |
| `travel <location id>` | Jumps the ship there for no fuel, as Travel Here does (a script reaching a site of the pregenerated galaxy beyond the starting fuel) |
| `chart <map id>` | Sees, identifies and selects on the Star Map the system of that map type (`earth_like`, `ocean_planet`, ...) nearest the ship; returns its id |
| `see <id>` | Puts that system on the Star Map (seen), so a script can click its row beyond the ship's sight |
| `unlock <tech>` | The player knows the tech (a script scanning without researching the scanner) |
| `adrift list`, `adrift count`, `adrift find <id>` | Derelicts adrift (getting a ship, stage 3): `list` returns each, found or not, with its place, make, decay and the fuel to it (for writing a script); `count` puts how many there are, found or not, in the state as `adrift_count` from then on; `find` finds one as a scan would. State `campaign.derelicts` lists the found ones (absent with none): `place`, `class`, `make`, `decay`, `helm`, `civ`, `faction`, and once its deck location exists `built`, `listed` (its deck a row of the Star Map's list) |
| `cheat <console command>` | Runs a cheat-console command on the live level (site or ship on screen) and returns the new message-log lines |
| `incident <location id or ship>` | Raises the away-damage popup for that loaded level |
| `reveal all` | Marks every history event known (a long Legends chronicle) |
| `focus <spec>` | Centres the camera on the first living entity on the level matching spec (a blueprint, `kin:<unit type>`, `datapad`, `storage`, `structure`: a static entity with health or storage, `sleeper`: an occupied stasis pod, `empty_pod`, `person`: a human with a life, `grave`, `kept`: a grown kept animal alone on its tile, `young`: a kept animal's young, `dead_door`: a door decay left dead, `name:<name>`, or `near:<blueprint>`: the one nearest the view's centre) and returns its blueprint and tile; click target `focused` to open the inspector on it |
| `kill <spec>` | Kills the first living entity on the level on screen that `focus` would find (a death with no fight: the grave and Legends line of colonist lives); the level must be unpaused for the clean-up to run |
| `hour <h>` | Moves the campaign clock to hour h (0 to 23) of the day, the next day if h has passed: a person's day (colonist lives) without waiting |
| `station <blueprint>` | Opens the crafting modal of the first such station on the level on screen, as a click on it does: for a station a person stands on, whose click opens the person (day length plan: the crew are up and about through a script's hours) |
| `hold <blueprint> <n>` | n of that item into the ship's hold (day length plan: rations for an awake journey, whose hunger runs in ticks while the journey keeps its days) |
| `dayend` | Puts the campaign clock at the last tick of today, so the day turns on the next tick: what waits for a new day (a fleet's lift-off, a rival's daily step, the expedition's launch) without stepping the day's 18,000 ticks (day length plan) |
| `speed <1-4>` | The speed key: the world runs 1, 2, 4 or 12 ticks a frame (day length plan); the state's `speed` is the factor and a site's `speed_text` the HUD marker ("SPEED x12", empty at 1) |
| `messages on\|off` | Shows or hides the site's message log (the trailer shots hide it) |
| `vat ripe\|empty\|tend\|untend` | Every algae vat on the level on screen ripens, is emptied, is tended for a day, or loses its tending (farming) |
| `biome <id> <r>` | The columns within r of the player settlement's first person on the level become biome id: their climate and wild spawns (the ground is not repainted); a second world's crops on one site (farming stage 4) |
| `pen <w> <h> <dx> <dy>` | A pen beside the player settlement's first person on the level (as `placeby`): a ring of pen fence round w x h ground whose corner is (dx, dy) from them, a pen gate in its top, a trough in the middle, focused (farming stage 3) |
| `pen fill\|breed\|grow\|straw` | Every trough on the level filled to its fill days; every pen's breeding a tick from a young one; every young one grown up; every pen's ground laid with the straw floor (farming stage 3) |
| `hungry [soft]` | Every food item on the level on screen gone (stores and bags) and every person nearly starving, so they eat raw food (materials). `soft`: the food left where it is and everyone just over their hunger threshold, so they fetch a meal and carry it to a table (ship_stations) |
| `look <normal\|dark\|derelict\|corrupt> [blueprint]` | Every ship station on the level on screen (or every one of that blueprint) given that look, its sheet swapped (ship stations stage 1: derelict and corrupt ships do not appear in play yet) |
| `derelict ship <make> <decay> <corruption> [class] [docked]`, `derelict station <shell> <decay> <corruption>`, `derelict growths` | Builds a wreck (`crashed_ship`, freighter unless named; `docked` is frame station, the one wreck with doors), a station module (`station_lab`, 13x9) the eight growths in a row, or (`pool`) the photosynthesis pool on three pads clean, derelict and corrupt, on bare ground at a fixed spot (the camera centre at the first call), in that look, its growths laid, and centres on it (derelicts stage 1); a wreck's decay is laid with it, `woken` (last word) wakes its defences as on a site that is not quiet. `doors` (last words, with `woken`) gives this wreck doors in its keel doorways. `derelict force <0-3\|off>` forces the decay of every place built after it (a station a script then travels to; stage 2); `derelict grid <on\|off\|rolled>` decides whether a clean station built after it has its grid live. State `derelict.last` (the look), `derelict.growths` (growths on the level), and of the level (stage 2) `derelict.dead_doors`, `forced_doors`, `turrets`, `dead_lights`, `breached` (rooms "Breached Section"), `decay` (a station's), `power` (`power:main`); `selected_location.condition` is the Star Map's condition line |
| `placeby <blueprint> <dx> <dy>` | As `place`, beside the player settlement's first person on the level, and focused (a click on `focused` is a click on it; `focus` finds the first match, and a world has its own wild crops: farming stage 2's script) |
| `strip <blueprint> [bags]` | Every unit of that item gone from the stores on the level on screen (materials; the farming script strips fruit so its Cook stocks algae mash; the parts script strips the hold's machine parts so a gun bench waits for made ones); with `bags`, from everyone's bag too (the materials script strips algae before its hunger check) |
| `shiphit gun\|drive\|air\|shield\|land` | damages the first such station of the ship in view as a hit in its room does; `land`: a whole hit lands on her now (ship combat stage 1, piece 2b). `focus hit` centres on where the last landed |
| `apart [ticks]` | the hull of the ship in view is gone and she comes apart, as when she is beaten; with ticks, so many are left (ship combat stage 3, piece 3). State `lost_ship`: `apart`, `podless`, `wrecks`, `notice`, `lines`; `player_hull` is her hull while any is lost. Targets `popup:go`, `popup:pause`, `popup:view` |
| `stock <blueprint> <n>` | n of that item put into the player settlement's stores on the level on screen, the first that takes it (materials stage 2: fibre, resin and hide for the machines without a forage or a hunt; stage 3: metal ore for the smelter; stage 4: leather for the seals) |
| `setjob <name\|@job\|@all> <job\|auto>` | The player's choice of job for a person on the level on screen, for everyone holding `@job`, or for everyone (`@all`) (`auto` gives the choice back) |
| `wake <n\|name>` | Wakes the first n sleepers aboard in pod order, or the one by name (colonist lives: a human run starts with nobody awake; the human-run scripts wake six) |
| `stasis [now] <name\|all>` | Sends a person aboard (or everyone, as All to pods) walking to a free stasis pod; with `now`, puts them in at once (FTL plan, stage 1) |
| `journeys played\|instant` | The guest starts with `instant`: the Star Map's Travel is the old instant jump, so the scripts written before journeys keep their timing. `played` turns on the travel modal, transit and fast forward (FTL plan, stage 2) |
| `arrive` | Ends the journey under way now: the ship arrives |
| `opening damaged\|sound` | The guest starts with `sound`: a new human run opens with the drive running and nothing broken, so the scripts written before the damaged opening keep their start. `damaged`, before New Expedition, makes the next run open damaged (expedition plan, stage 0) |
| `breach <1-4>\|strip <name\|all>` | Opens that many corners of the ship's engine room to space now, top left first (hull breach stage 1); `strip` takes a person's (or everyone's aboard) enviro gear off and discards it (since the enviro outfit stowed, people woken aboard wake out of it anyway); state `breach`: `tiles`, `count`, `patch_tasks`, `racks`, `suits_racked`, `suits_worn`, and the enviro outfit's `enviro_stowed` (pieces in the suit locker, -1 with none), `outfits_whole` and `outfits_partial` (people aboard in all four pieces, or one to three) |
| `air wear <n>` | Puts life support's condition at 100 - n on the ship in view (ship stations stage 2b) |
| `drive restore\|part\|wear <n>` | Repairs the drive now, or puts its part in the ship's hold (the damaged opening); `wear <n>` puts the drive's condition at 100 - n (ship stations stage 2a) |
| `journey regular\|ftl [location id]` | The ship in view sets off as the travel window's button would, for the place given or the nearest the journey takes days to (ship stations stage 2a) |
| `expose <name> shaken\|marked\|<mark id>` | Gives a person aboard an exposure outcome now (FTL plan, stage 3) |
| `shield <0-100>` | Puts the ship's transit shield at that condition (FTL plan, stage 4) |
| `outcome haunt\|incursion\|corrupt <name>\|turned <name>` | Plays a rare outcome now: the ship's, or a robot's (FTL plan, stage 5); focus specs `found` and `transit` find what it left |
| `tie <name> <name> <n>` | Runs n talks between two people on the level on screen (colonist lives, stage 2: close friends at about 30, more for the prickly) |
| `mood <name> <v>` | Gives a person a mood reason worth v for a day (colonist lives) |
| `wound <name> <cut\|break\|burn> <minor\|serious\|grave>` | Gives a person on the level on screen a wound now, as a hit would ("a debug blow"); grave puts them down (wounds stage 1) |
| `infect <name>` | Turns a person's worst serious or grave wound infected now, as an untreated day's roll would, with its news (wounds stage 2) |
| `sick <name> <kind> <minor\|serious\|grave>` | Makes a person sick now with a kind of `data/sickness.json`, with its news (wounds stage 3) |
| `sick <name> day` | Brings a person's wounds and sicknesses to the last turn of their day, untreated, so the day's rolls come next |
| `mark <name> <limp\|weak_arm\|scar\|weak_lungs>` | Gives a person the lasting mark their first wound (else a debug cut) would leave as it heals: the trait and its effect, the news, a Past line and the Legends entry (wounds stage 2) |
| `argue <name> <name>` | Has two people argue now, a brawl if their ties and moods make it one (colonist lives, stage 3) |
| `pair <name> <name>` | Makes two adults partners now (colonist lives, stage 4) |
| `birth <name>` | A person and their partner have a child now by a free crib |
| `age <name> <days>` | Ages a child that many days and grows them into their stage |
| `datapad` | Puts the first colonist on the nearest lore datapad (the next update picks it up) |
| `module [walk] <id>` | Frames a station module (`Level.Modules`: `dock`, `generator`, `lab`, `cargo:2`, `wreck`); `walk` puts the first colonist inside |
| `deck <z>` | Frames deck z of a station on its main stair column (`station_deck:<z>`) |
| `days <n>` | Moves the star date on n days and steps the rival factions through them (a hive grows before the player arrives) |
| `unit <type> <material> <dx> <dy> [tech]` | Prints a unit of the player's doctrine (a race run) of that material at the free tile nearest the settlement's centre plus (dx, dy), the settlement first learning tech when given: the autonz' material variants side by side; sidecar `prints` ("enforcer flesh bronze" → the player's bodies with a material) |
| `bounce` | Flips every body's animation frame on the site on screen: the second frame of every sprite at once |
| `place <blueprint> <dx> <dy>` | Puts a structure at the player settlement's centre plus (dx, dy), as built (a race run's structure panel without waiting days; phase F); a container is owned by that settlement, as a build gives it (a grey run's locker aboard is a door onto the ship's pocket) |
| `presence <location id> <doctrine> <pop>` | Puts a planet-carried presence of that doctrine on a frozen location, built when the level is (a race run meeting a rival on its world; phase F) |
| `aim <location id>` | Aims the player's launcher or signal on that world at the nearest world in its reach (a race run's spread fires only where the player aims it; phase F) |
| `freeze <location id>` | Freezes a loaded planet the viewer is not on, so `days` steps it by Tier 1 (a race run's world stays loaded while its brood lives there; phase F) |
| `faction [walk]` | Frames the camera on the first faction presence of the site on screen (its centre: the nest, the launcher); `walk` also puts the first colonist beside it |
| `stance <faction> <neutral\|hostile>` | Sets a faction's stance toward the player (a script watching a hive build without its guards on the landing party) |
| `tech <location id> <faction> <tech>` | The faction's presence there (or its ship's landed there, farming stage 4) knows the tech in its record, from the dashboard (phase E3: its next spawns take it, so a script can show a bronze autonz without waiting on the day; the cheat console's `faction tech` does the same on a live site) |
| `ship <fleet id> tier <n>\|pop <n>\|hold <n>\|tech <tech>\|arrive <location id>\|leave` | `arrive`: it flies to arrive there today with an empty hold (on a loaded level it lands live at the next work step; day length plan: stays are short now holds fill in pace, so a script sets the meeting). A faction ship's hull tier, crew (units from the stage mix), hold (emptied to n metal, so a trip's digging does not send it home) or a tech, or `leave`: its stay over, so it lifts off at the next day (phase E4: a grey warship to look at without waiting on the hoard; set before the jump, since the site's level is built on arrival) |
| `autonz [dx dy]` | Frames the camera on the autonz settlement of the site on screen (its centre, offset by dx, dy) |
| `rival_expedition <faction> <vessel> <mission>` | Expedition setup stage 4: the human rival faction (a row made when missing) flies that vessel on that mission; its ships' make and a pending encounter's evade index follow. `rival_expedition <faction> reached` marks its rolled mission reached today, so it flies by the table as before missions (`factions_mirror`). State: `campaign.factions.<key>.expedition` (`vessel`, `mission`, `target`, `reached_day`, `gave_up_day`, `known`, `line`) |
| `rival [walk]` | Frames the camera on the first faction settlement of the site on screen (its camp; a race run's own brood is no rival); `walk` also puts the first colonist south of it |
| `yard <small\|medium\|large> <dx> <dy>`, `yard hull <id>`, `yard deck\|finish <id>`, `yard spot\|gantry <size>` | A shipyard (getting a ship, stage 4): laid out at the colony's centre plus (dx, dy), or the first clear ground from there ring by ring, its plates laid at once, its console under its bottom-left corner and a welding arm beside its top-right one, as built; the camera on it. `hull <id>` stamps a hull on that yard, as built: hull floor 9 by 7 from the yard's (2, 1), hull walls round it, an airlock (the colony's) in its south wall, a window in its north, its east wall a tile short (target `yard:gap`) and no helm (target `yard:helm`). Stage 5: `deck <id>` stamps a second deck over that hull (same box, walls complete, stairs at its (2, 2), target `yard:stairs`; target `yard:helm_up` a floor on it); `finish <id>` walls the gap and stands the helm; `spot <size>` finds where a yard of that size may be laid (target `yard:spot`, its top-left; nothing laid); `gantry <size>` lays a gantry yard at a station (the spot nearest the colony), its plates laid in vacuum, its hatch cut (an airlock) and its console on the station's floor beside it |
| `boarding [walk]`, `boarding aboard`, `boarding draft` | On a boarded ship's deck: `aboard` puts the party inside, past the airlock; `draft` drafts them all (off shift they answer no order); else frames the camera on the hull; `walk` also puts the first colonist inside it, so its view shows the hull and the crew (phase D) |
| `origin [walk [event type [n]]]` | Frames the camera on the site history's resolved chapter origin (the `region:lore_origin` tag), or on the origin of the site's event of that type; `walk` also puts the first colonist on the nearest free tile there, so its field of view reveals it; `n` picks the nth event of that type (the two sides of a per-side event) |

### The rival boxes

New Expedition's rival boxes (rival_selection_plan.md step 3) default to
Random, a real roll from the seed, so a run started from the title screen
does not seed the Rival factions count's lineup. A script that wants that
lineup (every script written before the boxes) sets `"rivalsByCount": true`
in its header's `config`: the title screen then ignores the boxes. Targets:
`title:rival_prev_N`, `title:rival_next_N`, `title:rival_group_minus_N`,
`title:rival_group_plus_N` (N from 0), `title:player_group_minus`,
`title:player_group_plus`; the sidecar's `title_fields.rivals` (each shown
choice), `title_fields.rival_groups`, `title_fields.player_group`, and
`campaign.factions` (every faction instance by key: `doctrine`, `group`,
`slot`, `name`; a key with a dot, `hive.2`, cannot be a path segment).

### Determinism

The runner sets `GODEBUG=randautoseed=0` on the guest and scripts type their
seed, so two runs of a starter script produce the same state at every frame.
Generated planets used to vary in enemy types and ore between same-seed runs:
the GameMaster's spawn pick and the asteroid primer's region order both
followed Go's map order. Both now iterate in a fixed order
(`TestSameSiteBuiltTwicePlaysTheSame` builds lore_ufo's site twice and
compares every body for 60 ticks). Anything that picks by walking a map must
sort its keys first, and new tiles go in a tile file that sorts last (tile
variants follow catalogue indices).

## Starter scripts

| Script | Covers |
|---|---|
| `galaxy` | The pregenerated galaxy: New Expedition at each size and three shapes (seed 1 small irregular, seed 2 medium ring, seed 5 large spiral) through `title:size_prev`/`size_next` and `relaunch`, only the landfall system identified and only the systems (and gates) within sight of the landfall seen (`campaign.seen` 10 / 14 / 9; `campaign.systems` 43 / 85 / 157 counts every gate); each map zoomed out (`scroll`) to show the galaxy haze; on the medium run two blind jumps (`row:locList:unidentified:0`, Travel reads Jump Blind) each identify their system and see round it, then `debug unlock ship_scanner_1`, Scan hovered (the range circle) and clicked (the report). Frames: each map and its `_whole` zoom-out, the blind jump selected and arrived, the second jump, the scan hovered and its report |
| `gate` | The first gate, seed 3 (its vault holds the mutants set and the keeper), no rivals: `debug travel gate` identifies the gate and its controls world and frames the dark gate's panel; `debug travel controls`, four colonists down, `debug gate` frames the dark controls, a click orders them repaired; the party walks down the vault, fights its guards (since wounds stage 1 the mutant brute outlives the party's first two, so `debug kill mutant_brute` ends it), works the controls and the gate comes on (`campaign.gate_on`, by `player`), revealing the other four; the Star Map's lit gate, the jump there, the ship holding beside it (one lit gate reaches nothing) and the run going on (`state` dashboard, `campaign.lost` false). Frames: the dark gate, the controls world, the vault, the order, the party in the vault, the controls lit, the lit gate, the ship beside the lit gate |
| `gate_network` | The gate network, seed 3 (medium: five gates), no rivals: `light_gate 1` at the first gate reveals the other four (seen, not identified); a dark gate is ordinary travel; `light_gate 2`, and with the second selected the Star Map offers a Gate Jump (`travel_button`, `selected_location.gate_jump`, fuel 10, `travel_days` 0); the jump spends 10 fuel (300 to 290) and no day; the far gate's controls world is ordinary travel; then each of the five vaults with one colonist down: the keeper and its guardian set (`vault_guards` 4) stand together for 400 ticks. Frames: the reveal, the jump offered, the ship beside the far gate, each vault |
| `new_expedition` | Title, seed, tutorial off, Rival factions stepper walked 1→4→0→1 (clamped at both ends), Star Map (the landfall system `sys_55` clean, fuel 200), travel (fuel charged), beam two down, To Site, 600 ticks |
| `factions_starmap` | Seed 777, Rival factions 3: presences seeded but unseen (the hive on its landfall, Ashen Basin `sys_25`, 207 fuel away), `debug travel sys_25` (a 69-day jump): the badge, the HIVE OVERGROWTH tag and the hive seed in Legends |
| `factions_mirror` | Seed 19, Rival factions 2 (its mission marked reached, so it stays: expedition setup stage 4): the rival colony's ship is landed on its landfall, Rust Flats (`sys_57`, 28 fuel); from orbit the dart beside the site and the `RIVAL COLONY · NEUTRAL` tag; beam one down (it turns hostile, asserted) and land; its camp, four colonists and first beds after 600 ticks, framed with `debug rival walk` |
| `factions_greyish` | Seed 55, Rival factions 3: the greyish scout (`fl1`) and the mothership (`fl2`) over its landfall Scorch Reach (`sys_26`); `debug days 4`, then jump to Saffron Fold (`sys_13`, 51 fuel), where the scout, made a scout of three again, is sent (`debug ship fl1 arrive sys_13`, `debug dayend`: since the day length plan's stage 3 its stays are short, its hold filling in a day or so) (a jump to the landfall itself would meet the mothership): the saucer beside the site and the `GREY SCOUT · HOSTILE` tag; beam one down and land: the landed saucer, three typed grey crew and (phase E4) the scout's modules, a grey vat and a console (`rival.built.grey_vat`, `grey_console` asserted), framed after 900 ticks with `debug rival walk` |
| `factions_greyish_warship` | Phase E4, seed 118: the scout (landfall `sys_80`) met at its second site, Murk Basin (`sys_5`): a jump to Quiet Canyon (`sys_56`), `debug days 7`, the scout made a warship of eight there, a 3-day hop (`debug ship fl1 tier 2`, its techs, `pop 8`, `hold 0`), then sent to Murk Basin (`debug ship fl1 arrive sys_5`, `debug dayend`: its stays are short since the day length plan's stage 3): it lands with its vat, console, armory and two emitters (`rival.built.*` asserted; no research array since stage 3: the hold fills within a day and a full hold counts as leaving, so the stay-left gate never opens, an open point for the owner), soldiers with beam rifles and a heavy; the greys set neutral. Frames: the camp, a day on, the landing scar after `debug ship fl1 leave` and `debug dayend` (no hull, no modules, the datapad) |
| `factions_autonz` | Seed 65, Rival factions 4 (the count path's default lineup, which brings the autonz in): an autonz node seeded on its landfall, Gaunt Cradle (`sys_46`); `debug days 81` grows it into a hub at about 29% converted; jump there: the blue square chip with a stage pip and the `AUTONZ HUB` tag; beam one down and land: the hub stamp (a round wired hall, red-wired core), blue wire laid by its share, the fabricator and its locker, wire placers (the claw walker) and enforcers (the red-bar tripod), and since phase E3 the Signal Core, the cogitator and a relay pylon; framed after 900 ticks with `debug rival walk` |
| `factions_intercept` | Seed 55, Rival factions 3: jump to the greys' landfall Scorch Reach (`sys_26`, 83 fuel) under the greyish mothership: the Contact popup (Evade 8 fuel, Board, no Parley: hostile) stops the clock; Board: the mothership's deck as an encounter location, the Star Map with the mothership marker and `GREY MOTHERSHIP IN ORBIT · HOSTILE`; beam aboard and `debug boarding walk`: the hull, its crew and hoard |
| `factions_hive` | Seed 777, Rival factions 3 (as `factions_site`): `debug travel sys_25` to the hive's landfall, Ashen Basin (the 69-day jump grows it), and land; `debug stance hive neutral` keeps its guards off the landing party. The hive as a settlement (phase E2): the hive_core chamber laid with resin, the heart with grey eggs round it, coloured eggs by type, magenta egg clusters, violet biomass pools, the evolution chamber and the Resin Spire, olive drones, blue scouts, red warriors; `faction.units`, `faction.larvae`, `faction.built.*` asserted. Frames: the Star Map tag, the hive on its heart (`debug faction walk`), three days on (`wait 2250`: resin laid outward, blooms, eggs hatched), the Factions tab (morph names) |
| `factions_autonz_hub` | Seed 65, Rival factions 4, `debug days 120`: Gaunt Cradle's (`sys_46`) autonz hub as a settlement (phase E3), landed with the autonz set neutral: the Signal Core on the red core, the cogitator, the foundry, a relay pylon at the wire's edge, two defence pylons, wire placers, enforcers, a harvester, a relay drone, a seeker and a sentinel, all flesh (a first materialise: the start material); `autonz.built.*` and `autonz.units.*` asserted. Frames: the hub (`debug rival walk`, `debug autonz 0 -2`), a day on, the Factions tab (units by type, the structures) |
| `factions_autonz_observer` | The same hub in an observer run, `debug days 120`, then viewed: its bodies materialise for the first time with no print mix remembered, so as the autonz' start material, flesh (`autonz.materials` asserted). Frames: the Factions tab, the hub viewed, a day on |
| `factions_hive_observer` | The same hive in an observer run (header `config` `observerMode`), Rival factions 3, `debug days 36`: the Factions tab names the hive and lists its units by type and larvae (`factions:site:sys_25`); View opens Ashen Basin at work. Then, paused, the entity inspector (`debug focus` and click `focused`): a drone (`kin:drone`, `entity_inspector.text` asserted), a structure (the Brood Heart) and a storage container. Frames: the Factions tab, the hive viewed, a day on, `inspect_drone`, `inspect_structure`, `inspect_storage` |
| `encyclopedia_hive` | The hive in the Encyclopedia: as `factions_hive`, a colony lands beside the grown hive on Ashen Basin; the cursor rests on the Grafting Bed (`debug focus`, `move` to `focused`: catalogued on hover) and its Encyclopedia card is opened (its row clicked by position): it names the hive plainly, "Faction: hive" and `id: evolution_chamber`. Frames: the bed hovered, the card |
| `wild_hunters`, `wild_thicket` | A hive scenario's wild Mother Plant (`exterminate_xenos` on seed 13 sys_23, `troid_outbreak` on seed 199 sys_61): the landing, the plant on its lichen with its first creatures (`debug origin walk wild_patch`), and 2,000 ticks on (the Hunters' Guards roaming, the Thicket's Spitters and Lobbers round the plant). `debug wild` reports the plants, the living kin and the cap |
| `factions_site` | Seed 777, Rival factions 3: `debug travel sys_25` (the hive's landfall, Ashen Basin; 69 days), the HIVE OVERGROWTH tag and the seed it fired drawn in flight; land and `debug faction walk`: the hive_core chamber, the hive's drones, scouts and warriors by type (a settlement since phase E2), eggs and the Resin Spire launcher |
| `tutorial` | All 38 tutorial steps with real input from the damaged opening (`debug opening damaged`), a frame per step, ends on the end panel and closes it. Materials stage 3: 15 metal and 8 stone beamed with the cloth and wood; the rest of the rations hauled in at the craft step (the smelt step keeps the crew on the Training Ground longer); the `smelt` step builds the smelter, makes someone the Refiner and queues Smelt Metal twice (frames `s18b_smelt`, `s18b_smelt_modal`); `pack_cargo` beams the smelted metal up from the container holding it (`holding:metal`) and the second world's locker is built of it. Day length plan: the breach's Patch, worked by a Labourer on shift aboard, may take the packed metal, so 2 more go into the hold (`debug stock metal 2`) before `land_cargo`, and the last build runs under `debug speed 4` (the crew may land in their sleeping hours) |
| `incident` | Away-damage popup on the ship: clock stops, Travel goes to the planet; again, Ignore resumes the clock |
| `save_load` | Land, save from the dashboard, relaunch, load (it opens on the site, the last place played): day, location, fuel, hold, storage and crew match; back to title via the Esc menu; Q exits with status 0 |
| `storage_beam` | Ship hold inspector beams metal down, site locker inspector beams some back; totals conserved |
| `lives` | Colonist lives, stage 0 (seed 777): 24 sleepers; inspect a pod (who is inside), Wake (the pod empties, `sleepers` 23, Tam aboard with the same life: the unit modal's life section), the empty pod reads empty, the crew list's age and origin; `debug kill` Tam: a grave marker (inspected) and the Legends line naming Tam, 51, of this expedition. Frames: pods, pod inspector, empty pod, woken aboard, the life section, crew list, grave, legends |
| `lives_day` | Colonist lives, stage 1 (seed 777): a bench, a table and a stove placed aboard (`debug place`); the clock moved (`debug hour`); a colonist's modal shows the job section, making them the Cook (`job:auto` then offered); free time by the bench (happy emotes), bedtime (sleep emotes), the crew list's jobs and moods. Frames: job section, made cook, free time, bedtime, crew jobs |
| `lives_ties` | Colonist lives, stage 2 (seed 777): a bench and a table aboard, the evening (`debug hour 19`): people talk (crew rows' `ties`); Idris and Dax made close friends (`debug tie`, a Legends line); Dax dies and Idris grieves (the life page). Frames: evening talk, close friends, grief, legends |
| `lives_friction` | Colonist lives, stage 3 (seed 777): Asha and Ysel set against each other (`debug tie -15`) and given a hard day (`debug mood`), made to argue (`debug argue`): they come to blows (message, health down, never dead); the life page shows the brawl and the rivalry; Legends records the brawl; Sera, miserable, breaks. Frames: brawl, feud page, legends |
| `unit_tab_tooltips` | The colonist panel's tabs (seed 777, aboard): with the cursor on Idris's Right Hand row, the Gear tab shows its tooltip (`hud.unit_tooltip` Laser Pistol; the crew wake in uniform since the enviro outfit stowed); on the Who tab, the cursor on the same spot shows none. The state is the check: minui keeps a tooltip inside `ebiten.WindowSize()`, which the guest sets to 320x240, so the tooltip is not drawn by its row in the frames. Frames: the Gear tab, the row hovered, the Who tab hovered |
| `lives_family` | Colonist lives, stage 4 (seed 777): a crib and a toy chest aboard; Idris and Dax made partners (`debug pair`) and have a child, Brix (`debug birth`); the baby's inspector (life, family); aged (`debug age`) into a child of the child build, then a teen labourer of the teen build; the crew list's young and summary; the birth in Legends. Frames: baby, baby inspector, child, teen, crew family, legends |
| `farming` | Farming, stage 1 (seed 777; since the day length plan a harvest is 288 algae and the hold carries 120, so the harvest is checked at 288 and the Cook's stock by `farm.ship.algae_mash`): the ship's vat empty and untended at the start; six woken, one takes the Farmer's job and tends it; ripened (`debug vat ripe`), harvested into the hold; with the fruit stripped (meals from fruit come first) a stove and a Cook stock algae mash; the Farmers sent to labour (`debug setjob @farmer labourer`, after `debug hour 9`: the next working morning, when someone takes the Farmer's job again), the dashboard's food line says why; a digester opens the Refiner's job. State `farm`. Frames: vat tended, vat ripe, harvested, dashboard food line, jobs with the Refiner. Stage 2: Agronomy unlocked, a grow tray placed aboard picks grain from the hold's seed, is sown (under `debug speed 4`: the start room's crowd may block the Farmer for hours), refuses a tuber in its inspector (`inspect:crop`, `inspect:sow`), ripens and is harvested; on the start world's tundra three beam down, a wild grain and a wild tuber are placed (`placeby`) and foraged for seed, a farm plot picks tuber, refuses gourd, is sown, ripened and harvested (under `debug speed 4`; checked by the plot no longer ripe, since the hungry crew eat the tubers: day length plan, food is its stage 4); the dashboard shows the ship's and the site's food lines. Frames add: tray sown, tray refused, tray ripe, tray harvested, Star Map crops, wild crops ordered, seed taken, plot refused, plot sown, plot ripe, plot harvested, both food lines |
| `farming_pens` | Farming, stage 3 (seed 777): on the start world three beam down, Husbandry unlocked, `debug pen 6 5 7 -2` lays a fenced pen (29 tiles, a gate, a trough); a critter placed (`placeby`) and the Catch order chosen: its cursor label and hover (`context.title`), then its marker (`hover_task` Catch); a second critter ordered caught; both caught and carried in by a Farmer; `pen fill` and `pen breed`: the trough full, a young one born (the young sheet); the hover panel on the trough (`hover_pen`) and its inspector (Pen section); a kept critter (`focus kept`) inspected and slaughtered (`inspect:slaughter`), meat in the stores; `pen straw` and a hearty meal placed (the art); the site's food line. State `farm.site.pens`, `animal_food`. Frames: pen built, catch cursor, catch marker, pen animals, pen young, pen hover, pen inspector, kept inspector, slaughtered, pen straw, hearty meal ground, dashboard food line |
| `parts` | Materials stage 4, made parts (seed 778): the colony ship's hold holds 12 machine parts, 6 circuits and 6 seals; its machine parts stripped (`debug strip`), a gun bench ordered (Build > Structures, `settle:5,0`) waits; a workbench placed (`6 -2`, the open room east of the start room), a leather stocked, Corda made a Crafter (Cress until wounds stage 1 moved the jobs: Cress then could not get the made parts past the start room's crowd to the store), Make Machine Parts and Cut Seals queued in the workbench's modal: 2 seals more, the leather spent, and the gun bench built of the 2 made machine parts (none left). State `materials` (stage 4 adds machine parts, circuits, seals and crystal, and `benches`: the workbench, gun bench, armour benches and robot workbench standing, each listed). Frames: the hold's parts, the gun bench waiting, the workbench's modal, the gun bench built |
| `materials` | Materials, stage 1 (seed 778): a pointed tree and a fruit tree placed aboard and clicked (a click forages a plant): two forage orders in leaf green, the Orders menu with Mine and Forage apart; both foraged, one wood and one fruit more held; a dining table built of wood. Stage 2: alien flora and a lichen bloom placed and given the Forage order (Build > Orders > Forage): fibre and resin held, biomass unchanged; a loom, a press and a tannery placed, fibre, resin and a hide stocked (`debug stock`), two people made Refiners, Weave Cloth twice, Press Plastic and Tan Hide queued in each machine's crafting modal: cloth, plastic and leather held; one of them made a Crafter, a workbench placed and opened by `debug station` (a person may stand on it: day length plan), a Sleeping Bag and a Medkit queued and made from cloth (cloth down to 9). Then, with every food item gone (`debug hungry`, after `debug strip algae bags`: a harvester's bag held algae once the Medic moved who farms) the crew eats fruit and nobody gets the raw algae mood. Since wounds stage 1, Cael and Corda go back into stasis (`debug stasis now`) before the smelter and the reactor are placed: each stood or slept where the machine's click lands. Last (stage 3): the hold's 100 metal; a smelter placed (`-3 0`, the start room's only free spot reached from the room), 4 metal ore stocked, Cress made a Refiner, Smelt Metal queued twice (the smelter opened by `debug station`): 4 metal more held, the ore back to the hold's 25. Then fruit stocked (the crew is still hungry from the check above), a reactor placed (`0 -1`), Enrich Fuel queued: the reactor shows its running look (`reactors_running` 1), 2 radioactive material spent, then idle again. Machines go in the start room: the pathfinder gives up through the crowded doorways to the next room, and each failed try stops the task for `task.StopDelay` (5 s of game time, 300 updates). State `materials` (stage 3 adds metal, metal ore, stone, ferrite, fuel and radioactive material, the smelter and reactor among `machines`, `lockers` and `reactors_running`). Frames: plants placed, forage ordered, orders menu, foraged, wood table, fibre and resin, the loom's and the tannery's modals, refiners at work, cloth plastic leather, the workbench's modal, bag and medkit, ate fruit, the smelter's modal, smelted, the reactor's modal, reactor running, reactor idle |
| `wounds` | Wounds and the Medic, stage 1 (seed 777): a treatment bed placed aboard and two medkits stocked (`medkits` 2); Asha made the Medic; Ryn, at work, takes a grave burn (`debug wound`): down, the news line; the Medic carries Ryn (`hurt.Ryn.carried`) to the treatment bed (`in_bed`), fetches the medkits and treats the burn with one (`burn grave medkit`, `medkits` 1; `debug hour 5` first, so the crew idle at the bed's one open side leave for the night: day length plan); Dax's serious cut (after `debug hour 9`: the Medic on shift) treated with the second (`medkits` 0); Ryn's panel (the Wounds section) and the crew list with Ryn selected (`row:crew:3`: the row tags, the wounds under health, the footer). Frames: down, carried, treated, ryn_panel, crew_wounds |
| `wounds_infection` | Wounds stage 2 (seed 777): Ryn's serious cut turned infected (`debug infect`: `hurt.Ryn.infected`, the news line); Dax marked with a limp (`debug mark`: the news line). Frames: infected (Ryn on the level), ryn_infected_panel (the Who tab's infected wound), dax_mark_panel (the Old wounds section: Limp), crew_infected (the `[hurt, infected]` tag and the footer's count), legends_mark (the mark's Legends line) |
| `feed_downed` | Wounds stage 3, piece 1 (seed 777): Ryn, down with a grave cut and hungry with an empty bag (`debug hunger <name> <n>`), is brought a meal from the hold by whoever is free (`hurt.Ryn.food`: `coming`, then `fed`; `focus task:bring_food` finds the bringer). Then no food aboard (`debug hungry`): the alert. Frames: the bringer's task, Ryn's page with the food on its way and once fed, the alert. |
| `sickness_radiation` | Wounds stage 3, piece 2 (seed 777): Idris, out of the enviro outfit, is ordered over eight tiles of radiated ground with no way round; across, Radiation sickness, serious, and to the treatment bed by day (`ill.Idris`). Dax, unprotected, does not cross to treat them. Frames: on the radiated ground, across and sick, in bed by day, the page, the crew list. Then Dax is ordered over far worse ground and dies "of radiation": the death on the site, its Legends line |
| `sickness_blood_fever` | Wounds stage 3, piece 2 (seed 777): Ryn's infected cut left a day (`debug sick Ryn day`) becomes Blood fever and Ryn goes to bed; then a treatment bed, a Medic and medkits, and both are over. Frames: in bed with it, the page untreated, the crew list, the page once over it |
| `medicine` | Wounds stage 3, piece 3 (seed 777): Ryn, gravely sick (`debug sick`), is carried to the treatment bed and treated with one of the hold's 4 medicine (`medicine` 3); Ysel's Blood fever, with no medkit, treated with another through the wound (2); a grow tray sown with feverwort, ripe and harvested; medicine made of it at the workbench (`medicine` 3); on the start system's world a wild feverwort foraged for leaf and seed; the Field Manual's Sickness page. Frames: in the bed, the page, the crew list's count, Ysel's treatment, the tray's inspector, the tray ripe, the workbench, the medicine made, the Star Map's crops, the wild plant and what is left of it, the manual |
| `sick_worlds` | Wounds stage 3, piece 4 (seed 777): the nearest world with Landing fever charted (`debug sickworld`), its line on the Star Map; Asha beamed down in the outfit and Idris in uniform, warned of; Idris catches it (`debug sick chance 1 0`) and is the first case; the line names it; picked to beam up and beamed up, warned of; aboard, Ryn catches it from Idris (`debug sick chance 0 1`). Frames: the scan's line, the beam-down notice, the first case, the page, picked, beamed up, passed on, the Legends |
| `food_sickness` | Wounds stage 3, piece 5 (seed 777): with only raw algae left aboard, Ryn eats some and has Gut rot (`debug sick raw 1`); minor, Asha treats it without medicine (`medicine` 4), serious, with one (3). Ysel, hungry half a day in all (`debug hunger Ysel 40 905`), is underfed beside Hunger and on the crew row, then badly. Frames: the news, the page, the Status tab, the crew list, the Status tab once badly underfed |
| `hungry_warning` | Wounds stage 3, piece 5 (seed 777): Ryn, late to eat with food in the hold, is not warned of; with nothing left aboard, the warning at hunger 80, once, then "Ryn is starving." some 2,200 ticks later. Frames: fed with no warning, the warning, starving |
| `day_length` | The day length plan, stages 1 and 2 (seed 777): four of the crew land on the start site; at midday (`debug hour 12`) speed 1 has no marker; key 4 sets the fastest speed (`speed` 12, `speed_text` "SPEED x12", 12 ticks a frame); the six awake work, take their free time, all rest for the night (on the floor on the site, in bunks aboard: `crew_phases`) and are at work again the next morning, a day on; key 1 puts speed 1 back. A day here is 1,500 frames |
| `starmap_yield` | The Star Map's resource hint (seed 2, medium ring): an unidentified system shows no bars (`selected_location.yield` null); `debug chart earth_like` (the landfall on this seed), then the nearest alien, ocean and moon worlds, each asserting its `selected_location.yield` words (temperate wood rich, alien fibre rich, ocean and moon wood none). Frames: unidentified, landfall_wooded, alien, treeless ocean, treeless moon |
| `remote_command` | Seed 777: found a colony on the start world (two crew, 20 metal beamed down), jump blind away, View it from the Star Map (`VIEWING … · SHIP AT …`), order a locker and see it built, the locker inspector's Beam Up greyed with "The ship is at …" and the hold unchanged, Tab back to the ship (the colony stays loaded), the Colonies tab opens it again, an incident there answered View (no jump, fuel unchanged). Frames: the Star Map's View, the viewed colony, the build, the greyed beam, the ship, the dashboard tabs, the Colonies tab, the popup, the viewed incident |
| `ships_two` | Multiple ships stage 2 (seed 4343): one person down on the start world, then `debug cheat ship science` aboard makes a second ship in the same orbit (`player_ships`: make, 2 awake, 4 asleep, 20 fuel); Tab goes to the second ship (`view_label` "ABOARD …"), the colony, back to the first; the dashboard's header names the ship in view, the Ships tab lists both and a row goes aboard its ship; the Global Inventory's hold per ship; saved from the dashboard after being aboard the second ship, relaunched, loaded: it opens aboard the second ship, both ships as saved. Frames: aboard each ship, the colony, the dashboard, the Colonies tab, the holds, the load |
| `ships_travel` | Multiple ships stage 3 (seed 4343): a second ship made in orbit of the start world; the first sets off at regular speed for the nearest unidentified system, **Next ship** selects the second, which sets off for another (`player_ships`: both `in_transit`); `debug arrive` brings each in, the ship in view, each at its own world; the Ships tab renames the ship in view ("Long Errand"). Frames: both journeys on the Star Map, one arrived, both arrived, the rename |
| `ships_transfer` | Multiple ships stage 4 (seed 4343): a second ship made in orbit of the start world; on the Ships tab a person awake (`row:xferPeople:0`), a sleeper (the first "(asleep)" row) and 10 fuel (`row:xferCargo:fuel`) move across from the first ship to the second (`player_ships` awake, asleep, fuel). Frames: the Ships tab, after the moves |
| `esc_menu` | Land on the start site, open the Esc menu (title, button labels), close it with Esc |
| `colonist_layers` | Colonists drawn from stacked pieces (`internal/paperdoll`): land two colonists (seed 777), open one's Colonist modal (Legs: Enviro Pants, Feet: Enviro Boots) and unequip the helmet, then the suit. The Unequip rows have no target name, so they are clicked `at` coordinates; unequipping closes the modal. Frames: both in full enviro gear, the modal, the bare head on the suit, the modal again, the default uniform shirt over the enviro pants and boots |
| `lore_site` | Seed 777: the landfall system's (`sys_55`, hazard) Star Map summary is its history's line and its tier tag matches, travel, beam one down, land on the site |
| `lore_xenos` | Seed 13: a blind jump to a `wreck_eggs_hatch` site (`sys_23`), land, walk to the origin: the old wreck's hull with the hive's eggs |
| `lore_ufo` | Seed 1372: a blind jump to a `ship_shot_down` site (`sys_10`), land, walk to the origin: the hull and its crew |
| `lore_autonz` | Seed 22: jump to a `wreck_nanites_wake` site (`sys_3`), land, walk to the origin: the wreck with wires spreading from it |
| `lore_legends` | Seed 13: land on the wreck site (`sys_23`), pick up a lore datapad, open Legends: the datapad's event is in the chronicle; the "Datapads read" filter (`legends:datapads`) lists what it said |
| `observer_datapad` | Seed 1512 as an observer run, lighting off: View the xeno wreck site (`sys_10`), `debug focus datapad` and click it: the inspector shows the datapad's text; `campaign.known_events` stays 0. Frames: the site, the datapad read |
| `lore_legends_long` | Seed 746: every event of the galaxy known (`debug reveal all`, 761), Legends opens on the newest events, the wheel scrolls back to the oldest |
| `lore_quiet` | Seed 75: the quiet landfall system's (`sys_25`) collapsed-civilization castle stands empty (`debug origin walk civ_collapses`); then the native people's dwelling |
| `lore_hazard` | Seed 44: a scan from the Wreck Site (`debug unlock ship_scanner_1`) identifies it, then the Star Map's amber Hazard tag on a `dormant_nest` earth_like site (`sys_4`), then the eggs by the wreck at its origin |
| `lore_war` | Seed 56: the landfall system (`sys_62`) is a `sundered_world` earth site; walk to each side's fort (`debug origin walk fortify 1` and `2`), the battlefield and a side's dwelling |
| `lore_ship` | Seed 11: the landfall system's (`sys_1`, alien) old warship wreck (`crashed_ship`, purpose warship), lighting off, walked to: hull, sections, rooms |
| `observer` | An observer run (`observerMode` in the header config at New Expedition), seed 777: no player ship; the expedition fleet launches off the Wreck Site on day 1 and lands on its landfall system Gleaming Cradle (`sys_55`) on day 4 (`debug dayend` turns each day); the viewer sees every faction from day 0 (the Factions tab; its hive row, `factions:site:sys_4`, selects Quiet Expanse on the Star Map, tagged `HIVE SEEDLING 3`); View opens the expedition's planet (six crew, the settlement director building), leaving unloads it, then View opens Wether Narrows (`sys_43`), a planet nothing is on. Frames: the Star Map adrift, the Factions tab, the hive at day 0, the Star Map after the landing, the expedition's colony at once and a day on, Wether Narrows, the Star Map after, and the hive on Quiet Expanse viewed from its Factions row (the camera on the brood, `faction.bodies` at least 1, unloaded again on leaving) |
| `race_hive` | Phase F step 1: New Expedition seed 777, the Race row stepped to the hive: no ship, the run opens viewing the brood on its landfall system (`sys_55`) (`spread_run`, `race`, `player_site_count` 1, `faction.units`); the larva's crafting modal (drone and scout eggs, the locked types named) queues a drone egg; the evolution chamber opens the research modal over the evolve tree; the Star Map (`Your worlds`, no Travel, Beam or Scan); `debug freeze start` and `debug days 60`: an egg has founded a second world (`player_site_count` 2), which `row:locList:yours:1` and View open. Frames: the race row, the brood, the larva modal, the evolve modal, the brood later, the Star Map at day 0 and 60, the second world |
| `race_hive_ui` | Phase F step 2: a hive run's own interface from the doctrine's interface block: the resource bar is biomass and larvae (`hud.slots`, `hud.resources`), Orders has Forage and Lay Resin and no Sleep (`hud.orders`), the unit modal of a drone is titled Brood with its type and no equipment (`hud.unit_modal`), the research modal is Evolve; a Lay Resin click queues a convert order; the Crew tab lists the brood grouped by type. Frames: the HUD, the Orders menu, the unit modal, the resin order, the Crew tab |
| `race_hive_takeover` | Phase F step 3: the Brood Heart's panel (a text row and the rung-group toggles: `panel.title`, `panel.rows`); breeding taken over (`taken_over`); a Resin Spire placed by `debug place` opens its panel (readiness, the worlds in reach, Aim at); aiming at the first world takes the launch over; Load sends the shot to hold round it; "I run this world" (`panel_group_*`) takes every group over. Frames: the heart's panel, breeding taken, the Spire's panel, aimed, loaded, the world run by hand |
| `race_hive_rival` | Phase F step 4: a hive run at Rival factions 2 is seeded the rival colony and no rival hive (`campaign.diplomacy.mirror` neutral); a rival colony camp put on the brood's world (`debug presence`), the world viewed again, a drone walked to the camp (`debug rival walk`): the colony turns hostile. The Star Map tags the hive's own world `YOUR NEST 8` and its row `[yours]`; the Factions tab has a `YOUR HIVE` block with its units by type. Frames: the Star Map, the two camps, the colony hostile, the Factions tab |
| `race_autonz` | Phase F step 5: an autonz run (the Race row stepped twice, `race.order`): the node on the start system, the HUD's metal, crystal, ferrite and conversion (`hud.slots`), Assimilation, Lay Wire and Deploy Relay (`hud.orders`); a wire placer's unit modal (type and tier, no needs); a Lay Wire click; a Signal Core placed outside the node opens its panel (readiness, worlds in reach, Transmit here, the group toggles); the node frozen and `debug days 200`: its signal founded more worlds (`player_site_count` 2 or more), the second viewed. Frames: the race row, the node, the unit modal, the core's panel, the Star Map at day 200, the second world |
| `autonz_materials` | Autonz print materials (autonz_materials_plan.md): an autonz run (seed 777) whose node starts flesh (`prints` asserted: four flesh wire placers, two flesh enforcers); wire placers, enforcers, wardens and seekers printed in metal, grafted and flesh (`debug unit`) in a grid below the node, metal on the left, flesh on the right; every body's frame flipped (`debug bounce`); the fabricator's panel (`panel.rows` text, material select, action: As available, Metal, Grafted, Flesh), Flesh chosen, Print... opening the crafting modal with the flesh prints (`craft_recipes` has `print_wire_placer@flesh`); the Reforge order on the flesh seeker until it is grafted (`prints.seeker mixed` 2). Frames: the flesh start, the variants, their second frames, the panel, flesh chosen, the flesh print list, after the reforge |
| `race_autonz_takeover` | The take-over switches on an autonz node with no Signal Core: Orders → Take Over opens the world's panel (`interface.world_panel`: `panel.title` This World, rows world toggle, text, group toggles); taking printing over is recorded (`taken_over`); the cogitator's research modal with the cursor on an entry whose description is the `_draft` placeholder draws no tooltip. Frames: the world panel, printing taken over, the research modal hovered |
| `race_greyish` | Phase F step 6: a grey run (the Race row stepped three times): a ship run, the dashboard adrift with three greys aboard and no tutorial; aboard the saucer (`hud.slots`: metal, crystal, alloy, plastic, specimens), the vat opens its print rows and the console the grey tree with its Hull section (`hud.research_hull`); a locker placed aboard lists the hold (the pocket); Expand Hull clicked on deck 1 and 3000 ticks: the rim breached and the ring's floor spreading; then travel, all three beamed down (`hud.orders` without Sleep), standing after 600 ticks. Frames: the race row, adrift, the saucer, the vat, the console, the locker, the hull growing, the site, the site after 600 ticks |
| `rival_expedition` | Expedition setup stage 4, seed 19: the rival set to a military ship sent to deliver goods; its ship meets ours (`prisoners ship 3`): the Contact popup names the vessel; Parley tells the mission (`known`); the Factions tab's line under its header; a second ship of theirs boarded and the warship deck framed |
| `rivals_title` | Rival selection step 3: an observer run (seed 321) with Rival factions 4 picked in the boxes: rival 1 Hive, rival 2 Hive moved into rival 1's group, rival 3 Random, rival 4 Rival Colony (`title_fields.rivals`, `rival_groups`); after launch `campaign.factions` (the hive in group 2, slot 1; the rival colony `colony!rival` in group 5). Frames: the boxes, the Factions tab (HIVE and THE ASH BROOD apart, the second hive by its draft instance name; the rolled Random, the rival colony) |
| `race_hive_vs_hive` | Rival selection step 3: a hive run (seed 777) with rival 1 picked as Hive: `campaign.factions.hive` (doctrine hive, group 2) beside `campaign.factions.player` (group 1); its brood put on the player's world (`debug presence start hive 8`) and viewed. Frames: the boxes, the two broods, the Factions tab (HIVE beside YOUR HIVE) |
| `unit_modal_scroll` | The colonist panel's Who page (Idris, seed 777) scrolled past its end with 40 small wheel steps, then back past the top: two frames a few ticks apart at each end match (compare them by pixels; vmtest cannot assert them). Before the fix the page scrolled twice per step and its clamp at the end flipped each frame. Frames: top, end_a, end_b, top_a, top_b |
| `cursor_modes` | The cursor's mode on the map and the task squares' families (`task_looks.md`), seed 778 aboard, paused: Forage on a placed tree and Mine on a placed crystal (tinted reticle, label by the cursor), a Dig drag box mid-drag, a Hull Wall (1x1 tile) ghost placeable then red over its own order, a Storage Locker (1x1 entity) and a Bed (1x2) ghost, Cancel and Sleep cursors, then the default cursor over the marked tiles; `cursor_label` and `hover_task` asserted. Frames: forage_cursor, mine_cursor, dig_drag, build_wall_ghost, build_wall_blocked, build_locker_ghost, build_bed_ghost, cancel_cursor, sleep_cursor, marked_tiles |
| `ship_stations` | Ship stations stage 1 (seed 913). The colony ship opened damaged: the bridge and the engine room on auxiliary power (the powered stations drawn in their dark look, no no-power icon on them; the dark rooms' pods keep it), the whole hull with its rooms counted by department (`stations.rooms`), `stations.dark_now`; the drive restored (`debug drive restore`): none dark. Then the military ship, six woken: the bridge in the four looks (`debug look`), the armoury corrupt and derelict, the mess hall (behind rubble, as every new room); a galley unit, a mess table, a pool table and a card table placed in the engine room, open from the start room, `debug stock meal 12` and `debug hungry soft`: someone eats at the mess table with the galley by it (`crew_moods.ate_in_mess`); at 18:00 someone has free time at a rec seat (`rec_room`); through the night someone wakes in their own bunk beside the start room's locker and keepsake shelf (`own_quarters`); the hull's departments; the crew list's moods. Frames: colony_bridge_aux_dark, colony_engine_aux_dark, colony_aux_dark, colony_lit, bridge_normal, bridge_dark, bridge_derelict, bridge_corrupt, armoury_corrupt, armoury_derelict, mess_normal, ate_in_mess, rec_time, own_quarters, military_departments, crew_moods |
| `ship_posts` | Ship stations stage 2a (seed 914). The military ship, six woken; a helm, a navigation table and a sensor console placed in the engine room (the bridge is behind rubble). Docked, nobody takes a post (`posts` null). Under way at regular speed (the travel window): someone takes the Pilot's job and stands at the helm (`posts.holders.pilot`, `posts.staff.pilot`), the journey gaining (`posts.gained`); the crew list. `debug drive wear 40`: an Engineer at the engine console (`posts.staff.engineer`); the Ships tab with the drive worn. `debug arrive`: the log's lines (the helm's days, navigation's fuel). The Engineer made Pilot by `setjob`: the travel window's "(18 with a Pilot)". Frames: docked_nobody_at_posts, pilot_at_helm, crew_pilot, engineer_at_post, ships_drive_worn, arrived_log, travel_modal_pilot |
| `ship_guns` | Ship combat stage 1, piece 1 (seed 101). The military ship alongside a derelict warship: its one gun is behind rubble, so an order to fire finds nobody who can come; a second gun placed in reach, somebody is called to it and it fires until the hull is at nothing; two go aboard. Frames: the armoury, the panel in each state, the gun worked, a hole from inside |
| `ship_fight` | Ship combat stage 1, piece 2a (seed 101). Fight shut at Contact with the gun behind rubble; with one in reach it wakes a crew, who suit up, fire and patch; the science vessel is crippled, the hull ordered repaired, and she is boarded. Frames: both popups, the panel with its deck plan, a hit, the Ships tab, her deck |
| `no_ship` | Ship combat stage 3, piece 1 (seed 777): three people down, the ship removed (`debug cheat ship lose`), the colony plays on; the Colonies tab, Star Map, Crew tab and inventory with no ship; Escape and To Site back to the colony; saved, relaunched, loaded with no ship made; an incident with no Travel; a hull launched from the shipyard is the ship in view. Frames: each of those |
| `run_end_ships` | Ship combat stage 3, piece 1 (seed 4343): two ships, everyone awake dead and nobody asleep on the ship in view: the run goes on for the other ship's sleepers, aboard and on the dashboard; that ship removed, it ends. Frames: aboard, the Ships tab, the end |
| `ship_fight_lost` | Ship combat stage 1, piece 2a (seed 102). A warship: hold fire, a try to break off that fails and one that works; met again and fought until the player's ship has no hull left. Frames: breaking off, a hole in the player's ship, no hull left |
| `ship_fight_guns` | Ship combat stage 1, piece 3a (seed 103). Aiming at a transport's guns from the panel until they are silent and she tries to get away, then at her engines; crippled. Frames: aim_hull, aim_guns, her_guns_silent, crippled |
| `ship_fight_engines` | Ship combat stage 1, piece 3a (seed 101). Two guns with somebody at each, a Pilot and a Sensors officer at their posts; her engines out, she fights on; then her guns; crippled and boarded. Frames: two_gunners (her engine room marked), engines_out, crippled, boarded |
| `ship_fight_lance` | Ship combat stage 1, piece 3b (seed 101). A beam lance and an autocannon against a transport, her engines and then her guns. Frames: lance_manned, lance_fires (and the fight alert's icon), crippled |
| `ship_fight_torpedo` | Ship combat stage 1, piece 3b (seed 101). A torpedo tube and an autocannon against a warship: armoured, holed, her crew in space suits, boarded (`debug focus suit`). Frames: armoured_and_holed, fight_over, crew_in_space_suits |
| `manual_ship_fights` | Ship combat stage 1, piece 3b (seed 101). The Field Manual's pages on ship fights and wrecks. Frames: ship_fights_page, wrecks_page |
| `ship_held` | Ship combat stage 3, piece 3 (seed 777). Six awake and metal aboard, beaten by a warship: the popup, the countdown, the crew mend the first of her hull and she is saved |
| `ship_lost` | The same with no metal (seed 777): two sent down, the rest in pods, she breaks up; the run goes on as a colony, saved and loaded; a ship from its shipyard goes to the wreck, the way to the helm is dug, she is reclaimed, mended, her start room patched and a sleeper woken |
| `ship_lost_all` | The same with nobody sent down: the run ends, and the last screen says who sleeps in the wreck |
| `ship_finish` | Ship combat stage 3, piece 2 (seed 101). A grey scout (`prisoners ship 3 grey`) crippled, finished from the guns' panel (`guns.past`, `guns.wreck`), her wreck left and come back to, boarded, searched and claimed; metal and fuel sent over, a hole patched, some hull mended (`player_ships.1.hull`), and she goes at regular speed. Frames: crippled_offers_finish, coming_apart, broken_up, legends, star_map_wreck, wreck_on_the_list, wreck_boarded, wreck_searched, claimed, ships_tab_two, cargo_over, mend_ordered, patch_ordered, some_hull_back, travel_regular_only, under_way |
| `ship_fight_damage` | Ship combat stage 1, piece 2b (seed 101). A neutral transport: Contact warns that fighting turns it hostile. Both guns knocked out, the drive and life support damaged (`debug shiphit`), someone called to the engine room, the manned gun works again. Frames: the warning, the panel with the guns out, the engine room, a hit landing (blast, glowing, cold), a gun working again, after |
| `ship_gunnery` | Ship combat stage 1, piece 1 (seed 101). The colony ship: the Gunnery category and the gun bench's munitions locked before Ship Gunnery, open after. Frames: gunnery_locked, munitions_locked, gunnery_open, munitions_open, gunnery_every_gun |
| `derelicts_power` | Derelicts stage 2, the owner's answer of 2026-12-15 (seed 114, lighting off): sys_11 built clean with its grid dead (`debug derelict force 0`, `derelict grid off`): working doors, no dead ones, the broken generator; the Star Map's line "dark, its hull whole" (`selected_location.condition`). Frames: clean_dark_landing, clean_dark_generator, starmap_condition_clean_dark |
| `derelicts_decay` | Derelicts stage 2 (seed 114, lighting off). A landed freighter stamped on the landfall world at each decay with its defences woken (`debug derelict ... woken`): a turret at clean, holes in the hull from failing, none at derelict; a failing colony ship with doors in its keel doorways (`doors`), frame wreck_doors. Then seed 114's four abandoned stations, each at a forced decay (`debug derelict force`): clean sys_33 (`derelict grid on`: the running generator, the lights-on message, working doors; then the Star Map's line on it, frame starmap_condition_clean), stained sys_48 (dead doors), failing sys_73 (dead doors, a breached section, no turrets on a quiet site; a dead door's hover lines, the click ordering its force (`hover_task` "Force door"), everyone a Labourer (`setjob @all labourer`), the door forced; the Star Map's line "holed in places", frame starmap_condition_failing), derelict sys_11 (two breached sections or more, no turrets). Frames: wreck_<clean\|stained\|failing\|derelict>, station_clean_generator, station_<decay>_landing, station_<decay>_deck<0-2>, dead_door_hover, dead_door_ordered, dead_door_forced |
| `shipyard` | Getting a ship, stage 4 (seed 777): three beam down on the start world (sys_55); a locker stocked with metal, crystal and circuits; `debug yard small 4 -18` and `yard hull 1`: the console's readout (a click on it) says the hull is open at one tile and has no helm, and Launch refuses; from the Build menu a colonist builds the hull wall at `yard:gap` and, from the Shipyard category, the helm at `yard:helm` (`shipyard.yards.0.problems` empty); the readout says it is ready; Launch: the second ship (`player_ships.1` make `yard_built`, deck 100x100x4, at sys_55) with the builder aboard, the yard bare; the Ships tab lists it and its row goes aboard. Aboard it (a fuel tank and fuel put aboard, `journeys played`): the FTL Drive locked in Engineering, the travel modal's "FTL: no drive"; `unlock ftl_drive_construction` opens the drive; one placed aboard, the modal offers FTL. Frames: yard_hull, criteria_failing, shipyard_menu, hull_closed, criteria_met, launched, yard_bare, ships_tab, aboard_launched, drive_locked, no_drive_travel, drive_unlocked, drive_aboard_travel |
| `shipyard_decks` | Getting a ship, stage 5, decision 23 (seed 777): as `shipyard`, with Shipbuilding and Yard Machinery unlocked; `yard hull 1` and `yard deck 1`: a two-deck hull (`shipyard.yards.0.decks` 2), the readout "on 2 decks", "Deck 1: the hull is open at 1 tiles", no helm; a colonist builds the wall at `yard:gap`; `E` up a deck (`view_deck` 1): the yard's outline; from the Shipyard category a colonist builds the helm at `yard:helm_up`, up the stairs; ready; Launch: the second ship, the yard bare on both decks; aboard, the helm and its builder on the ship's deck 1. Frames: lower_deck, criteria_by_deck, upper_deck_outline, helm_up_built, criteria_met, upper_deck_bare, aboard_lower, aboard_upper |
| `shipyard_gantry` | Getting a ship, stage 5, decision 24 (seed 114, lighting off): three land at sys_73's dock (a quiet abandoned station, `lore_station`'s); Shipbuilding unlocked; `yard gantry small`: a gantry over open space against the hull, its hatch and console; `yard hull 1`, `yard finish 1`: ready; Launch: the second ship at sys_73 (beside the station), the gantry bare. Frames: gantry_laid, gantry_hull, gantry_ready, gantry_bare, ships_tab, aboard_launched, starmap_beside_station |
| `shipbuilding_techs` | Getting a ship, stage 5, decision 26 (seed 777): on the start world, the Shipyard category with no research (the yards, console and arm locked, the helm open); a click with the small yard on `yard:spot` lays nothing; after `unlock shipbuilding` the small yard and the console open and the click lays a yard; after Yard Machinery and Heavy Yards every entry is open. Frames: all_locked, shipbuilding_known, small_yard_laid, all_open |
| `derelict_adrift` | Getting a ship, stage 3 (seed 101): from the start system Ashen Reach (sys_7) nothing adrift is known; a scan (`debug unlock ship_scanner_1`) finds `derelict2`, a clean warship of a fled people (`civ` civ5) 30 away (`campaign.derelicts`); its row and icon on the Star Map; Travel there goes into orbit of its deck (built, listed); three beam onto the gantry, `setjob @all labourer`, the sealed airlock clicked (`focus near:airlock`) and forced (`derelict.forced_doors`); Take the helm on its bridge: the ship is the player's second (`player_ships.1.id` derelict2, make warship). Frames: scan_found, starmap_derelict, in_orbit, gantry, airlock_forced, helm, claimed_aboard, ships_tab, starmap_claimed |
| `derelicts_max` | Getting a ship, stage 3: the New Expedition Max derelicts box, a row of its own under Galaxy size (`title:max_derelicts`, `title_fields.max_derelicts`), shows 10 for medium and follows the size (15, 5) until a value is typed (0); the size then moves it no more; launched, the galaxy has none (`debug adrift count`, `adrift_count`). Frames: default_medium, follows_small, typed_zero |
| `derelicts` | Derelicts stage 1 (seed 11, lighting off), on the landfall world: each of the seven hull styles as a docked warship (its hangar's doors the make's), clean and consuming; a freighter left for centuries (derelict fixtures, no tiles of decay); each of the four station shells as a laboratory module clean, stained, failing, derelict and consuming; the eight growths in a row. All by `debug derelict`, asserting `derelict.last` and growths when corrupted. Frames: ship_<make>_clean, ship_<make>_consuming, ship_standard_derelict_fixtures, station_<shell>_<clean\|stained\|failing\|derelict\|consuming>, growths; then the photosynthesis pool on research station floor clean, derelict and consuming (`debug derelict pool`), frame pool_looks |
| `life_support` | Ship stations stage 2b, life support (seed 915). The military ship, six woken: fresh, nobody takes the job (`posts` null). `debug air wear 38`: the air stale (`posts.stale`), someone takes the Life support job and stands at the unit (`posts.staff.life_support` 1); `debug drive wear 41`: the header's "Drive: 59" and "Air: 61", the crew list, the Ships tab's row without it. The same person made Engineer with the drive full tends the unit at half (0.5); the drive worn calls them back. Frames: fresh_nobody_at_unit, life_support_at_unit, header_air_and_drive, crew_life_support, ships_tab, engineer_covers_unit, engineer_back_at_drive |
| `airlock_use` | Using the airlock (seed 55): the party on the gantry outside the greys' mothership; a click forces the outer door (`airlock.outer`), the chamber loses its air (`airlock.chamber.air`), the party of three (drafted) goes in together by a click each and the door stays open until it is ordered shut; the chamber refills, the inner door opens to its order and stays open; the outer one opened as well, the ship loses its air |
| `airlock_walk` | People working an airlock themselves (seed 55): the same party, ordered into the greys' mothership by three clicks on her floor; the orders wait (`hover_waiting`: the airlock is locked) until a click has the outer door forced, then they go in by themselves, the hover of one waiting saying why (`hover_pen`, `airlock.waits`), both doors shut behind them; three clicks on the gantry bring them back out (`airlock.outside`) |
| `air` | Ship stations stage 2b, air (seed 21, the colony ship): no `air` state on a sound ship; `debug breach 1` opens the engine room's corner, six woken, Cael a Labourer, everyone's enviro gear off: `air.rooms.0` "Engine room", the NO AIR alert, the tint, the hover's "Engine room (no air)"; the Patch ordered; a Labourer suits up at the rack (in the crew's pod room) and patches it; "(refilling)", `air.refilling`; air again (`air` absent) after refill_ticks. Frames: no_air, no_air_hover, suited, refilling, air_again |
| `hull_breach` | Hull breach stage 1 (seed 21, the colony ship): `debug breach 1` opens the engine room's top left corner (54,50); six woken, Cael made a Labourer and everyone's enviro gear taken off (`debug breach strip all`: since the enviro outfit stowed they wake in uniform, so it strips nothing); Orders → Patch hovered (the context) and clicked on the breach; a Labourer walks to the suit rack and suits up (drawn in the owner's space suit; a rack suit fewer), patches it (floor again, 2 metal), and hangs the suit back. State `breach`. Frames: breach, patch_hover, patch_ordered, suited, patched, suit_returned |
| `enviro_outfit` | The enviro outfit stowed (seed 21, the colony ship; `enviro_outfit_plan.md`): three woken in uniform, their twelve pieces in the suit locker (`breach.enviro_stowed`); one ordered to Suit up from the Gear tab (`modal:colonistModal:outfit_on`) walks to the locker and wears the whole outfit, then Stow outfit (`outfit_off`) hangs it back; `debug breach 1` and everyone a Labourer: the patch is done in a space suit from the rack; on the Star Map one beams down in the outfit (four pieces leave the locker), `dash:enviroToggle` turns Beam down in enviro gear off and another beams down in uniform; both beam back up and the locker holds twelve again. Frames: woken_in_uniform, gear_suit_up, suited_up, gear_stow, patching_suited, starmap_switch_on, starmap_beamed_suited, starmap_switch_off, landed_one_suited, beamed_up |
| `ship_alerts` | Ship alerts and the breach outside the tutorial (seed 21, `debug opening damaged`, two breaches at 59,50 and 54,55): the red lines `HULL BREACH x2 - NO PATCH` and `AUX POWER - FTL DRIVE DOWN` (`alerts`), the breaches outlined; a click on the breach line (target `alert:0`) brings the camera to a breach; with the default cursor the breach's hover is the Patch's, a plain click orders its Patch (once, a second click adds none), both clicked: `PATCH ORDERED`; `hover_waiting` says nobody is awake to do it; no lines on the Star Map or on the landfall site after a regular-speed journey. Frames: alerts, camera_away, camera_on_breach, breach_hover, patch_ordered, dashboard_no_alerts, site_no_alerts. Last, somebody down aboard shows (`somebody_down`), and on the site does not |
| `expedition_opening` | The damaged opening outside the tutorial, seed 21 (`debug opening damaged`): the ship dark with its dead, dark pods and sealed doors; the repair ordered at once; FTL and Scan refused; three woken travel at regular speed to the landfall system (eating the hold's algae on the way: day length plan, stage 4), land with rations (`debug stock`: the site has no food and they arrive hungry), a Miner clears the old wreck and carries the part; all beam up, a Labourer aboard fits it: the doors open, the light comes up. Frames: aboard at the start, the travel modal with the drive down, the wreck on the site, the part freed, the ship restored |
| `lore_station` | Seed 114: a blind jump to the quiet station `sys_73`, land at the dock (`view_module` dock, room "Docking Bay"), `debug module walk generator` (room "Main Generator", a `station_generator_broken` in view), then decks 0-2 from the main stair column; lighting off |

Seeds for the lore scripts come from `make history-dump HFIND=<terms>`
(comma-separated, all required: tier, map, location ID, event type, `stamped:<type>` for an event that keeps its structure, `<var>=<value>` for an event var such as `purpose=warship`), which
lists New Expedition seeds with a matching site on the opening Star Map and
the jump's fuel; pick one with low fuel so its row is on screen.

## Recording a trailer

`make trailer` records the shots in `vmtest/trailer/` (one script per shot,
named in the order they play) with mlge's `-record` flag: every frame at 60
fps, into `vmtest/out/<shot>/trailer/rec/`. With ffmpeg installed
(`brew install ffmpeg`) it encodes each shot to `vmtest/out/trailer/<shot>.mp4`
and joins them into `vmtest/out/trailer/trailer.mp4`; titles, cuts and music
are an editor's job. `make trailer SHOTS=vmtest/trailer/05_hive.jsonl`
re-records one shot. The scripts are not in `vmtest-all` and assert nothing:
they are footage, not tests.

A shot script starts with `{"op":"record","on":false}`, does its setup off
camera (title, New Expedition, debug commands, long waits), parks the cursor
over the empty left panel (`{"op":"move","at":[110,600]}`) so no tile
tooltip shows, then `{"op":"record","on":true}` and waits. `{"op":"record",
"every":6}` speeds a stretch up sixfold. Fixed seeds mean the same build
records the same footage, so a shot can be tuned run by run.

The recording plays at game time, so anything drawn from the wall clock
(tile animation) moves at the host's pace, not the game's. A recorded tick
costs about 30-60 ms, so a minute of footage takes a minute or two.

## Release builds

```bash
make vmtest-check
```

Runs `go tool vmtest check`: `cmd/game` must not depend on the VM host or the
vmtest host packages, an untagged binary must contain neither mlge's sidecar
entry point nor `lpHook` (`check_symbols` in `vmtest.json`), and the tagged
binary must contain both, so the check can fail.
