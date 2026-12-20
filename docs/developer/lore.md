# Lore and History

Every campaign has a generated history of alien civilizations, and every
charted site's history explains what is there: the map is the present, the
threat scenario is the latest chapter, and the evidence stands on the map
where it happened. Play adds to the same history. Design and decisions:
[lore_plan.md](../brainstorm/lore_plan.md) (see its Implementation notes).

## Packages

| Where | What |
|---|---|
| `internal/history` | The model (`History`, `Civ`, `Figure`, `Event`, `SiteHistory`, `SitePoint`, `PlanetState`, `StarDate`), the data library, the generator (`BindSite`, `BindSiteEnding`, `BindSiteSafe`), rendering (`Render`, `Summary`), evidence and lore flags. Below `campaign`: it imports `mapdef`, never `campaign`. |
| `internal/campaign` | `Campaign.History`, `Campaign.StarDate`; charting binds a history in `newLocation` (`bindHistory`); history quests (`history_quests.go`); `RecordLive`, `RevealEvent`. |
| `internal/generation` | Origins (`ResolveOrigins`, `Origin`, the `at` anchor on features), lore flags set on the level before features run. |
| `internal/game` | Site lore into the build (`siteLoreFor`, `lore_site.go`), the recorder (`lore_recorder.go`), the Legends tab (`lore_legends_panel.go`). |
| `cmd/history-dump` | Headless chronicles and frequency tables. |

## The star date

`Campaign.StarDate` (days) and `StarTick` are the one campaign clock: a day
is `history.TicksPerDay` ticks (18,000, five minutes at speed 1; 750 before
the day length plan). The world manager ticks it once per world tick in
`TickBackground` (at speed N, N ticks a frame), so it runs
with a live level and with the dashboard open, and stops whenever the world
clock is stopped. A jump adds `ceil(fuel / jump_fuel_per_day)` days
(`data/generation.json`). Prehistory is dated in negative star dates
("N years before landfall"); levels keep their own `Day`/`Hour` only for the
day-night cycle.

## Data

All under `data/history/`, loaded by `history.DefaultLibrary()` (cached; it
reads maps from `data/maps` itself). The text in them is draft.

**`arcs.json`** — story shapes. `id`, `uninhabited` (no one ever lived there;
a quarter of sites draw one), `layer` (an older people's arc run before a
main arc, see below), `stages`, `ends` (the state the arc must finish in),
`summary` (the Star Map line; `{civ}` is the site's civ). Each stage `pick`s
an eligible event type; `optional` stages happen at their `chance` (percent,
default 50); `repeat: [min, max]` picks that many, each re-checked (a type
already picked in the stage repeats only if `repeatable`); `epoch` marks a
world-setup stage (a biosphere) that a main arc skips after a layer.

**`events.json`** — event types.

| Field | Meaning |
|---|---|
| `requires` | Planet state (`life`, `population`, `status` any-of; `remains`, `contaminants` all-of), `events` / `any_events` already on the site, `resident` true/false |
| `effects` | `life`, `population`, `status`, `add_contaminants`, `remove_contaminants`, `add_remains`, `ruins_if_populated`, `resident_fate` (`died`, `fled`, `dwindled`) |
| `civ` | Who acts: `resident`, `arrive` (a pool civ settles), `native` (a new civ arises), `visitor`, `war` (`{civ}` and `{enemy}`) |
| `species` | For `native`, what the civ became; for pool roles, a preference |
| `figures` | `[{role, fate}]`, created on demand (a living figure of the same role and civ on the site is reused) |
| `origin` / `origin_from` | The event has a place on the map: rolled, or reused (and claimed) from an earlier event of the listed types; with both, `origin_from` is a preference and the event rolls its own origin without such an event |
| `scenario`, `tier`, `weight` | Makes it a chapter. `tier` is `threat` (the default with a `scenario`) or `hazard` (a local, finite danger playing the map's `base_scenario`, or a gentle `scenario` of its own). `weight` is per map and relative to the other chapters of its tier |
| `safe_start` | The hazard may end a first-jump site |
| `prelude` | Event types that happen just before the chapter (a wreck disturbed) |
| `flags` | Extra lore flags for the site's build (`chapter_crew: "dead"`) |
| `gap_days` | Time from this event to the next (or to the present) |
| `vars` | Random template fills |
| `evidence` | Feature blocks the event leaves; `"at": "origin"` anchors one at its origin (anchored counts are absolute, never scaled by map area); `lore_datapad` is implied by any origin; every stamp passes `occupants` (`"none"` for ruins: see structure_scripts.md) |
| `place` | Where its trace is, for quest lines ("the vault") |
| `omen` | A chapter's Star Map line |
| `live`, `fills` | A play event the recorder writes, and the fills it sets |
| `interlude` | A small happening (a figure born, a festival, a comet) the generator may add after any stage; never stamps, at most a third of interlude types take an origin (datapad only) |
| `repeatable` | The type may follow itself on a site, and be picked twice in a repeating stage |
| `text` | The chronicle template: `{date}`, `{site}`, `{civ}`, `{enemy}`, `{during_war}`, `{war_end}`, figure roles, vars, fills |

**`civs.json`** — the civ pool: size range (1–10), name and figure syllables,
species weights, ancestor and war chances, `lifeless_percent`, `reuse`
(preference for civs already in the chronicle).

**Maps** (`data/maps/*.json`) carry `present` (`life`, `status`, `arcs`,
`tiers`, `safe_tiers`, `density`, `layers`) and `base_scenario` (what quiet and hazard sites play;
always calm: passive wildlife at most).
**Archetypes** and **contract templates** may name a `spawn_event`.
**Scenarios** may list `threat_blueprints` and `threat_name` (what "threat
cleared" means).

Validation tests (`internal/history/lore_*_test.go`) check references,
template fills, evidence kinds and structure scripts, anchorable kinds,
scenario support and coverage.

## Density, interludes and layers

After every stage the generator rolls the map's `density` (percent: earth 65,
alien 76, ocean 64, frozen 62, desert 52, moon 40, station 40, asteroid 25)
for one eligible interlude. `layers` (`{"chance": 40, "arcs": [...]}`) runs
an older people's layer arc first (`elder_natives`, `elder_aliens`,
`elder_colony`), which must end with nobody living there; the main arc then
skips its `epoch` stage and its people may rise on the ruins
(`civ_rises_on_ruins`, a native civ, 30% descended from the former one) or
settle them (`settles_on_ruins`, also the optional succession stage after a
decline). Both fill `{former}`. `make history-dump HSTATS=500` measures it:
events per site by map and by population (layered sites apart), origins,
kept stamps, civs, span and tiers, then pool-civ recurrence.

## Tech levels

Every civ has a level: `primitive`, `medieval`, `industrial`, `atomic`,
`spacefaring` (`history.TechLevels`). Pool civs are spacefaring. A native
people rolls its start from `civs.json` `native_tech` (60 primitive / 40
medieval), capped by `species_tech_max` (yetis stop at medieval), and climbs
through `tech_advances` stages (`effects.tech: "+1"`), never past atomic;
`civ_collapses` costs a level. `Civ.Tech` is the highest it reached.

A people's homes reflect its rise, not its peak: the rise stamps a village
(primitive or medieval). A people that has reached industrial or atomic may
then rebuild: the native arcs' golden-age stage (the one after their
`tech_advances`, picking `civ_rises` / `civ_thrives`) also offers
`city_grows` (industrial or atomic: `@dwelling`, a city block) and
`silos_dug` (atomic: `@works` with the `command` purpose, a missile silo) as
alternatives, so they replace a golden age rather than add events. Over 500
seeds about 1.7% of sites keep a city block and 0.8% a missile silo.

Every event with a civ snapshots that civ's level then into `vars.tech`, so
`{tech}` renders its label ("iron age") and `{weapon}` one of its weapons.
`requires.tech_min` / `tech_max` gate the acting civ: reactors and nuclear
war need atomic, labs industrial, observatories and archives medieval;
ships and every pool beat are spacefaring. Arc summaries may use `{tech}`
(the site civ's highest level).

`data/history/tech.json` maps evidence roles (`dwelling`, `seat`, `fort`,
`shrine`, `works`, `grave`, `battlefield`, `landing`) to structure scripts per
level with their footprints (`small` on small maps, to keep the 3% footprint
budget). `data/history/purposes.json` gives each purpose (why a place was
built or a ship came) its ship class, room names, loot table and clue line.
`History.Evidence` passes every history stamp the structure library's
contract: `script` (a role resolved), `w`/`h`, `class` (ships, from their
purpose; a mothership only on a large map, counting three stamps), `event`,
`civ`, `species`, `tech`, `purpose`, `holds`, `clue` (rendered with the
event's fills), `room_<key>` names, `size` and `damage` (at least 1 on a
fallen world, 2 where a later collapse, meltdown or war's end happened at the
same origin). Ship events roll a `purpose` var (ancient wrecks: survey,
cargo, colony hold, warship, flagship, smuggling).

The role table, briefly:
a stamp with `"script": "@seat"` (or `@fort`, `@shrine`, `@works`,
`@landing`) becomes, in a medieval age, a castle town or a plain castle (half
each; a plain castle on small maps) and a bunker in an atomic one. A role may
list alternatives with weights; each stamp picks one by its site seed and
event, so each side of a war rolls its own and a site can hold two castles,
two towns or one of each (about 2% of sites have two or more castles);
a level without the role drops the stamp (its datapad stays). Every history
stamp gets a `tech` param. Each kept structure also leaves one of its
level's relics (`relics`, item blueprints in
`data/blueprints/items/relics.json`; `machine_parts`, the made item since
materials stage 4, is in `resources.json`) on the ground at its origin.
`history-dump -stats` prints the tech distribution of natives and events,
and the kept (and budget-dropped) stamps by script with the share of sites
that hold one.

## Two peoples: the war arc and its variants

A site can hold a `rival` people beside its resident. Civ roles: `twins`
(two native peoples rise at once), `rival_native` (a people splits off the
resident), `rival_visitor` (a pool civ comes down as an overlord; its tech
gates read the people it comes down on), `rivals` (`{civ}` the resident,
`{enemy}` the rival) and `rival` (the other way round). `requires.rival` and
`effects.rival_fate` mirror the resident's. When a rival appears the map is
split across a rolled axis: the resident holds one half, the rival the
other. `origin_at: "side"` rolls an origin in the leading people's half,
`"border"` in the middle band. A `per_side` event is emitted once led by each
people (own figures, origin and level), days apart, its planet effects
applied once; its `text_side` is that people's own account, read on its
datapad (`History.RenderSide`, `Campaign.RevealDatapad`) while the chronicle
keeps `text`. Density counts a per-side pair as one happening
(`History.Happenings`).

Arcs: `sundered_world` (earth, frozen, alien, desert, moon): twin peoples,
tech advances per side, a border, war, a `@fort` on each side, one or two
great battles at the border, then `mutual_ruin`, `mutual_annihilation`
(atomic; leaves the world dead) or `one_side_prevails` (the survivors fall to
primitive; the `remnant_band` hazard can follow, yetis or mutant scouts).
`uplifted_people` (earth, frozen, alien, ocean): a visitor lands among a
primitive people (`@landing`), lifts them two levels, then leaves or leaves
weapons behind that split them into a war. `enslaved_world` (earth, alien):
an overlord's landing and mines (`@works`), forced labour, then an uprising
won (a warship left behind) or crushed.

## Tiers, the two-roll chapter choice and hazards

A history ends in two rolls on the site stream: a tier by the map's `tiers`
(`{"threat": 35, "hazard": 45, "quiet": 20}` on every map), then a chapter of
that tier by per-map `weight`. A tier with nothing eligible falls back threat →
hazard → quiet. A first jump (`BindSiteSafe`) rolls `safe_tiers` (`hazard` 60,
`quiet` 40) and takes only `safe_start` hazards. `SiteHistory.Tier` records the
outcome (`TierOf` derives it from the chapter when it is empty).

Hazards spawn finitely at generation, through their evidence, anchored at
their origin (at most six hostiles); they add no spawn rules. Each sets the
lore flag `hazard: <id>`. `derelict_pod` and `fauna_spawner` honour `at`:
anchored, they place their count on free tiles within `jitter` (default 8)
of the origin.

| Hazard | Grows from | Evidence | Safe start |
|---|---|---|---|
| `old_reactor_leak` | `reactor_meltdown`, `reactor_built` (needs `reactor`) | radiation pocket peak 120 | yes |
| `fallout_hotspots` | `nuclear_war`, `reactor_meltdown` (needs `radiation`) | 2–3 radiation pockets peak 100 | yes |
| `wreck_leak` | `ancient_wreck`, `crew_crash` | radiation pocket peak 90 | yes |
| `blight_patch` | own origin | crystal grove r 3, radiation peak 60 | yes |
| `worm_sign` | own origin | 1–2 worms in caves within 40 | yes |
| `scout_accident` | own origin | plays `crashed_ufo` with a dead crew | yes |
| `dormant_nest` | `ancient_wreck` | 2–3 wild seed pods (`xeno_egg`) | no |
| `troid_clutch` | `impact`, `impact_cataclysm` | 2–3 wild blue pods (`troid_egg`) | no |
| `hostile_fauna` | own origin (native life) | 2 yetis | no |
| `mutant_band` | ruins of a collapse, claim, station or seat, else own | 2–3 mutant grunts, a scout | no |
| `restless_graves` | a collapse, crash, war or impact (needs `graves`) | 2–4 zombies | no |
| `autonz_sleeper` | `ancient_wreck`, `drone_station_built` | an enforcer | no |

Five more need their own mechanics (lore content step 7):

| Hazard | Maps | Mechanic | Safe start |
|---|---|---|---|
| `toxic_bloom` | alien, ocean, earth | 4–6 `spore_pod`s (`data/scripts/ai/spore_pod.basic`): hit a colonist beside them every few turns, never move, can be cut down | yes |
| `unstable_ground` | solid maps | `rubble_field` feature kind: the nearest cave below the origin fills with rubble over a locker of relics (at the surface when no cave is in reach) | yes |
| `ancient_defences` | solid maps (a fort, battle, relay or seat's origin, else its own) | `defence_post` stamp with `sentry_turret`s (`sentry_turret.basic`): dormant until a colonist is within 7 tiles in sight, then fire their weapon for good | no |
| `unexploded_ordnance` | solid maps (a battle's origin) | 3–5 `old_munition`s (`old_munition.basic`): go off when a colonist steps beside one or when struck (two hits on everyone beside it, a crater) | no |
| `hull_breach` | station | `hull_breach` stamp: a section blown open to space; colonists cannot enter space tiles without vacuum resistance (a full enviro outfit), so its stores need a suit. Vacuum blocks, it does not damage | no |

An evidence block may declare `hostiles` (a count) for the budget and
keep-out when its creatures are not spawners (spore pods, munitions,
turrets).

The calm bases: `desert_calm`, `frozen_calm`, `alien_wilds` (alien and
ocean), and `abandoned_station` without mutants; the scenarios they replaced
stay threats (`worms` via `burrowers_stir`, `yeti_territory` via
`yeti_return`, `alien_world`, and `station_mutants` via `station_experiment`).
`make history-dump` prints tier shares per map above the scenario table.

The Star Map shows a tag before a charted site's summary, `Calm`, `Hazard` or
`Threat` in its colour (`data/history/tiers.json`, draft words): the danger
class, never the scenario. `Location.Tier` holds it (saved);
`Campaign.LocationTier` derives it from the site history when it is empty.

## The landing reserve and the lore budget

`BuildWorld` picks the landing before any feature (`generation.ReserveLanding`:
the primer's anchor, else a plaza search on the location seed's own salted
stream) and tags it `landing_zone`, a box `2*landing_half+1` wide.
`findStartingPlaza` lands in it after the primer anchors, so the landing is
the same on every build of a site. History keeps out of it:

- `ResolveOriginsKeepOut` moves each origin `keep_out` tiles beyond the box
  (an event's own `keep_out`, else `hazard_keep_out` 40 for the chapter and
  anything that spawns creatures, else `keep_out` 16), along the line from the
  landing, then to open ground outside. Origins rolled on one tile move
  together. On a map too small for the distance it goes as far as it can.
- Anchored features never place inside `keep_out` of the box; stamps never
  overlap it and keep the size class's `spacing` from each other (see
  [stamps.md](stamps.md)).

`History.Evidence` spends the site's budget (`lore_budget` in
`data/generation.json`, by the rolled map width: small ≤180, medium ≤384,
large): stamps 3 / 5 / 7, their footprint 3% of the surface, underground
stamps 1 / 2 / 2, creatures 6 / 10 / 14 (a stamp with guards counts five),
radiation pockets 2 / 3 / 4. The chapter's evidence is spent first: its
structures always stay, its radiation pockets and creatures clamp to the
limits (logged). The rest is kept newest first, and a block that would break a limit is dropped with a
`lore budget:` log line and listed in `SiteEvidence.Dropped`. A dropped block
keeps its event's origin and datapad.

## The structure library

History stamps build through structure scripts in `data/scripts/structures/`
(authoring guide: [structure_scripts.md](structure_scripts.md)). Every
script stays inside its `w`×`h` footprint on every level (underground parts
too), lays no doubled or lone wall, and builds in under 100 ms (0.3–5 ms
measured); `internal/game/content_*_test.go` checks each at its smallest and
largest footprint with every param it takes.

**The param contract.** `History.Evidence` passes each history stamp
`script` (an `@role` resolved through `tech.json`), `w`/`h` (the role's
footprint, `small` on maps up to 180 wide), `event`, `civ`, `species`,
`tech`, `purpose` (the event's `vars.purpose`, else the role's default),
`holds` (the purpose's loot table), `clue` (the purpose's clue line with the
event's fills), `room_<key>` names, `size` (`small`/`medium`/`large`),
`damage` (0–3: the block's own, at least 1 on a fallen world, 2 when a later
collapse, meltdown or war's end happened at the same origin) and
`occupants` (`none` unless the event says otherwise). Ships also get `class`
(from the purpose) and `stamps` (3 for a mothership). Quest fixtures and
scenario stamps pass none of these, and every script then builds what it
always did (frozen copies compared tile for tile).

| Script | What | Params beyond the contract | Footprint |
|---|---|---|---|
| `crashed_ship` | a hull of sections aft to fore, crash furrow, damage 0–3 | `class` (scout, freighter, colony, warship, mothership, saucer), `crew` (alive/dead), `occupants: cryo` | scout 13×9 … mothership 60×60 (field) |
| `ship_bridge`, `ship_quarters`, `ship_cargo`, `ship_reactor`, `ship_engine`, `ship_cryo_bay`, `ship_armoury`, `ship_hangar` | one section each (called by `crashed_ship`); also station modules (below) | `crew_state`, `holds`, `room_<section>`, `z`, `frame` | the section's rect |
| `crashed_ufo` | wrapper: `crashed_ship` class `saucer` | `crew` | 17×17–21×21 |
| `castle_town` | the castle (unchanged) with cottages in a ring outside its walls, doors facing it, a road from its gate to the edge; below 36×28 the castle alone | `tech` | 36×28–48×40 |
| `village` | huts round a fire; palisade from medieval | `tech` | 17×13–31×25 |
| `city_block` | buildings on a street grid, a block office | `tech` | 21×17–37×29 |
| `outpost` | three starfaring modules in a row | | 17×9–31×15 |
| `standing_stones` | paired stones round a worn floor | | 11×11–21×21 |
| `fort` | palisade / star fort / redoubt (trench, pillboxes, command post) by tech | `tech` | 17×13–33×25 |
| `landing_platform` | lit pad, control booth, fuel | | 13×13–25×25 |
| `mine` | pithead over a shaft and gallery, ore carts, office | `tech`, `purpose: forced_labour` (pens, graves) | 17×13–29×21 |
| `missile_silo` | round hatch over a launch well, control bunker | | 19×13–29×19 |
| `burial_mound` | sealed chamber with grave goods, stone ring | `tech` | 11×11–19×19 |
| `graveyard` | rows of graves, chapel; atomic: mass trenches | `tech` | 15×11–29×21 |
| `battlefield` | craters, stakes/trenches/wreckage, the dead, dropped weapons | `tech` | 15×11–41×31 |
| `castle`, `bunker`, `underground_bunker`, `underground_hideout`, `abandoned_reactor` | as before, plus rooms, goods, clue, wear when history asks | `purpose`, `depth` (underground) | castle 18×16–33×27, bunker 9×7–15×11, underground_bunker 11×9–17×15, hideout 17×13–23×19, reactor 21×19–27×23 |
| `circle_tower` | stacked round chambers | `purpose` (`observatory` adds a desk), `height` | 21×21–29×29 |
| `circle_ruined_tower` | wrapper: `circle_tower` at damage 2 | | 21×21–25×25 |
| `underground_dungeon` | unchanged | `depth` | 25×21 |
| `nest` | an old chamber of eggs (no longer stamped by any data; kept for old content) | `egg`, `eggs` | 9×9–15×15 |
| `hive_nest`, `hive_core` | a faction presence's stage stamps ([factions.md](factions.md)): one lichen chamber; a wide one with two ways in (DRAFT room names) for the launcher. Terrain only | | 11×11–17×17, 17×17–25×25 |
| `dead_growth` | what a dead hive leaves: grey ground, dry stems, dead pods, a datapad (an exhausted presence's husk; `hive_consumption`'s evidence) | `pod`, `eggs`, `stems` | 9×9–15×15 |
| `cave_in` | collapsed chamber, cache to dig out | `tech` | 9×7–17×13 |
| `defence_post` | broken wall round sentry turrets | `tech`, `turrets`, `occupants: dormant` | 9×9–15×15 |
| `hull_breach` | a station section open to space, stores at its heart | | 9×7–15×11 |
| `station_dock`, `station_generator`, `station_lab`, `station_botany`, `station_archive`, `station_observatory`, `station_relay`, `station_refinery`, `station_medbay` | station modules: one room each, furnished, lit by `station_light`s, centre row and column kept clear for the frame's doors (see "Stations") | `z`, `room_<kind>`, `sealed` | S 7×7, M 11×9, L 15×11, XL 21×13 |
| `ruin_pass` | helper: wears a footprint by `damage` | `wall`, `floor` | any |

**Builtins** (all structure and setup scripts): `fill_container(x, y, z,
table)` fills the locker there from `data/history/loot.json`;
`spawn_lore_datapad(x, y, z)` places a datapad bound to the param `event`,
reading the param `clue` when set; `name_room(x, y, z, w, h, name)` names an
area (saved; the hover panel shows `Room: <name>`); `carve_round_room` lays a
single 4-connected outline; `mirror(x, y, w, h, flip_x, flip_y)` reflects
everything the script builds after it, so each ground script, hazard prop and
history ship comes out in one of four seeded orientations (the frozen
quest/scenario scripts excepted). `ruin_pass` is the shared damage helper.
`has_param(key)` is 1 when the caller set the param (even to 0): station
modules, the ship sections, `crashed_ship` and `ruin_pass` read the deck
from param `z` when it is set (`deck_z`), else from `get_surface_z`, so the
same script builds on a station's decks and on the ground. `frame=station`
marks a station module: a ship section then comes either way round and a
hangar keeps its blast doors; `crashed_ship` docked at a station lays no
furrow; `ruin_pass` cracks no floors.

**Data.** `data/history/tech.json` (levels: label, role → script and
footprint, or a list of weighted alternatives; weapons, relics), `data/history/purposes.json` (ship classes; per
purpose its class, rooms, holds and clue), `data/history/loot.json` (loot
tables: blueprint, min, max, percent chance).

**Looking at one.** On a site, the cheat console's `stamp <script> [w h]
[key=value ...]` builds a script around the camera centre with `occupants:
none` (e.g. `stamp crashed_ship 29 15 class=warship damage=2`); with
`debugDisableLighting` the whole footprint shows. `go test ./internal/game
-run ContentView` with `CONTENT_VIEW="script w h k=v,..."` prints one build
as ASCII with its time. The structure viewer (`go run
./cmd/structure-viewer`) has a Presets… list, `data/history/structure_presets.json`:
every ship purpose at its class's footprint, every tech level's roles at
their normal and small footprints with the role's default purpose, and each
fixed event stamp, all with `occupants: none`, and (group "Station
modules") every station module at its slot sizes; its Damage control sets
`damage` 0–3, and hovering a named room shows the name in the toolbar. The
presets are drawn from `tech.json`, `purposes.json` and `events.json`;
`TestContentPresetsMatchData` fails when they drift (regenerate the list
rather than hand-editing it) and `TestContentPresetsBuild` builds each one
intact and ruined.

## Stations

The Abandoned Station (`present.kind: "station"`) is built from its history
the way a crashed ship is built from sections (design and as-built notes:
[station_plan.md](../brainstorm/station_plan.md)).

**Site kind.** `requires.site` keeps an event to planets or stations
(`meteor_fall`, `buried_cache`, `impact`, `quake`, `raid` ... are
planet-only); an evidence block's `on` builds it on one kind only. A ground
stamp on a station is dropped (`Dropped`, limit `no_surface`): only
`hull_breach` and `crashed_ship` (as the docked wreck) build there, and a
stamp whose script paints nothing is never recorded in `StampFootprints`.

**The plan.** The founding event (`station_built`, `drone_station_built`)
rolls `vars.purpose = "@station_purpose"` from the map's
`present.station_purposes` among `data/history/purposes.json`
`station_purposes` whose `arcs` include the site's (a drone relay is always
`relay`). The purpose gives the frame (`spine`, `ring`, `cross`), the decks,
the modules it always has and those it often has (percent), the cargo's
holds, room names, a clue, sealed modules, and `event_weights` /
`chapter_weights` that tilt the arc's picks and the chapter roll. Events add
modules with evidence kind `module` (`params.module`, `sealed`,
`occupants`, `log`; `@optional` for `station_expanded`); a module the
station already has is reused. `origin_at: "module:a,b"` binds the event's
origin to the first such module (`@outer` a non-core module, `@any` any but
the dock); an event growing from another's origin (`origin_from`) shares its
module. `requires.modules` needs a module of a kind. `History.Evidence` puts
the plan in `SiteEvidence.Station` and the bindings in `OriginModules`;
`history-dump` prints it per site.

**The primer** (`internal/generation/primer_station_modules.go`, terrain
`station`) reads the plan from `TerrainParams.station_plan` (else
`DefaultStationPlan`), allocates modules to decks by band (dock; generator
and reactor below it; hangar, cargo and refinery low; quarters, botany,
medbay, cryo middle; bridge, lab, archive, armoury upper; observatory and
relay top), never a chapter's or creature-spawning module on the dock's
deck, and lays each deck's frame: modules hung off the corridors in slots
(S 7×7, M 11×9, L 15×11, XL 21×13) sharing walls, their scripts run into the
slot with `z` and `frame=station`, spare slots filled with `station_bay`
rooms. The dock is deck 1 of a station of 4+ decks (deck 0 below it), with
its airlock pair and a 10-tile arm; two stair columns, each alternating two
tiles so every deck has an up and a down. Regions: `starting_floor` and
`station_dock` (the dock), `station_hub`, `station_deck:<z>` (main column),
`module:<id>`, `station_room_large`. `Level.Modules` (saved) holds each
module's rect, deck, name, door, seal, damage and event.

| Module | Script | Slot |
|---|---|---|
| dock | `station_dock` | M |
| generator | `station_generator` | M |
| reactor | `ship_reactor` | L |
| cargo | `ship_cargo` | L, XL |
| quarters | `ship_quarters` | M, L |
| hangar | `ship_hangar` | XL |
| bridge | `ship_bridge` | M |
| lab | `station_lab` | M, L |
| cryo | `ship_cryo_bay` | L |
| armoury | `ship_armoury` | S, M |
| botany | `station_botany` | L |
| archive | `station_archive` | M |
| observatory | `station_observatory` | M |
| relay | `station_relay` | L |
| refinery | `station_refinery` | XL |
| medbay | `station_medbay` | S, M |
| (filler) | `station_bay` | S, M |

A kept `crashed_ship` becomes `plan.Wreck`: docked at the far end of a
deck away from the dock (the top one down), joined to the corridor by a
gangway, the level module `wreck`. Its events' origins stand in it.

**Origins** on a station (`ResolveStationOrigins`): a bound origin resolves
to its module's centre on its deck; an unbound one to the nearest module,
each deck of difference counting 12 tiles, never the dock (and a hazard's
never on the dock's deck). Anchored features read the origin's deck;
`landingDistanceAt` adds the deck cost; an anchored stamp builds into its
module's rect.

**Decay.** The plan carries a status floor (fallen or dead 1, a drone relay
0), each event's `station_damage` (`scope` `station`, `deck` with `spread`,
or `module` with `deck` and `station` floors; `kind` `breach`, `nanite`,
`meltdown`, `abandoned`) and the chapter's module (+1 hazard, +2 threat).
`StationPlan.ModuleDamage` gives each module the largest of its own, its
deck's and the station's. Looks: breach runs `hull_breach` into the module
at 3; nanite wires floors (and that deck's corridors); meltdown leaves
rubble outside the reactor and a hot core (`ship_reactor` on a station is
cold below damage 2); abandoned keeps a third of each locker and opens its
doors.

**Power and goals.** Stations are dark: `station_light`s carry `Powered`
and `StationPowerSystem` holds them at 0 until `power:main`. Clicking the
dead generator (`Repairable`) orders a haul-and-build of the hidden
`station_generator` buildable (4 machine parts, 5 fuel) that replaces it
and sets `power:main`; the dock's spares locker (`station_spares`, claimed
for the colony by `station_setup.basic`) always covers it. The bridge door
is `Powered` (locked until power); sealed modules have a locked blast door
with `KeyId` `station_keycard`, the keycard lying in the bridge (else the
generator); `KeyDoorSystem` opens it for a colonist beside it whose colony
holds the key, sets `door:<module kind>` and gives the door to the colony.
The station log (a `Datapad` with `Log`) reveals every event with an origin.
Every station site gets the `station_power` quest, and one with a sealed
archive `station_archive` (`addStationQuests`, drawn from the site's own
data, not the campaign stream).

## Derelict looks

Derelicts and corruption, stage 1 ([derelicts_corruption_plan.md](../brainstorm/derelicts_corruption_plan.md),
"As built (stage 1)"). Every wreck and the abandoned station has a **make**
(a ship's hull style or a station's shell), a **decay** (0 clean, 1 stained,
2 failing, 3 derelict) and a **corruption** (0 none, 1 creeping, 2
spreading, 3 consuming). This section is the looks; what decay does in
play (stage 2) is "Derelict decay" below. Corruption still does nothing.
Package `internal/derelict`, data `data/derelicts.json` (all DRAFT).

- **The roll** (`RollShip(class, seed)`, `RollStation(purpose, floor,
  seed)`): its own `math/rand` source seeded from the place's seed (xor
  "Look"), so it moves no other draw. A wreck's seed is its stamp's seed
  mixed with its rect (`placeSeed`; the stamp seed is the setup context's
  `seed`, set by every entry point that stamps a wreck); the station's is
  the level's. The make is weighted by the wreck's class or the station's
  purpose; a station's decay is at least its plan's `StationDamage`. Every
  draw is made whatever is overridden, and `Override` then applies the
  params `make`, `decay`, `corruption`. `derelict.Force` changes every roll
  (tests).
- **Tiles**: `ship_<make>_wall_<s>` / `_floor_<s>` (s 0 clean, 1 to 3
  corruption; `tiles_ships`, `tiles_ship_floors`) and
  `station_<shell>_wall_<s>` / `_floor_<s>` (s 0 clean, 1 to 3 decay, 4 to
  6 corruption; `tiles_stations`, `tiles_station_floors`), in
  `data/tiledefinitions/zzzz_derelicts.json`, written by
  `scripts/derelict_looks.py`. A floor has nine variants in every state
  (four plain, two with a faint mark, three damaged, each differently), so
  no one mark repeats often: 0 to 2 in the state's three columns, 3 to 5
  and 6 to 8 the same columns one and two blocks of rows down (a block is
  the sheet's styles: 7 rows for ships, 4 for stations). Each has `base` `hull_wall` or `hull_floor`:
  `world.TileBase` reads it, so a rule naming a hull tile holds on its looks
  (spawn rules, `ruleTile`, the station's gangway and wiring checks). The
  walls share `mixId` 2 with `hull_wall`, so a wall's shape is drawn as it
  always was. A ship has no decay tiles: its age shows in its fixtures.
- **Doors**: `ship_<make>_door_<s>` and `station_<shell>_door_<s>`
  (`ship_doors`, `station_doors`) are door blueprints; `Dress` restyles an
  `airlock` or `blast_door` (`door_from`) in place to its make's sprites,
  keeping its blueprint, name, owner, lock and power.
- **Fixtures**: a fixture on a sheet in `fixture_looks`
  (`colony_structures`, `ship_stations`) swaps its `Appearance.Resource` to
  `<sheet>_corrupt` on a corrupted tile, else to `<sheet>_derelict` from
  decay `derelict_from_decay` (2), as a ship station's look does
  (`looks.go`). Every fixture on those sheets has both looks drawn
  (`TestDerelictSheetCells`).
- **Growths**: eight blueprints `growth_*` on `corruption_props`, inanimate,
  not solid, doing nothing. A corrupted place has sources (a vein knot or a
  maw in turn, `level * floor tiles / floor_tiles_per_source`, at least the
  level); a tile's corruption is the place's level less one per
  `corruption_reach` tiles from the nearest source on its deck, ragged; a
  consuming place is at least creeping everywhere. Growths are laid out on
  corrupted floor at `growth_percent` by state, from `growths_by_state`.
- **Dress** (`derelict.Dress(level, look, x, y, w, h, zs, seed)`) restyles
  only tiles named `hull_wall` / `hull_floor`, so a wreck docked in a
  station keeps its own make; on a station only what stands on the
  station's own floor is dressed. The growths go to `level.Pending`, not the
  level: `derelict.LayPending` places them once the site is built (the end
  of `MainState.generate` outside a campaign, the end of `buildParked`
  after the fixtures and factions, after fixtures spawned on arrival, the
  cheat `stamp`, vmtest `derelict`), each on its tile only if it is still
  free, so nothing placed before them moved.
- **Where**: `crashed_ship` calls `dress_place("ship", ...)` last (not the
  saucer); the faction encounter's living ship passes `looks: "none"`. The
  station: `generation.DressStation` at the end of `MainState.generate`,
  once the setup script has run.
- **Saves**: the look is its tiles (saved by name) and its entities'
  sheets (saved with them); the level save's shape is unchanged.
- **Tests**: `TestDerelictSheetCells`, `TestDerelictRoll`,
  `TestDerelictWrecksBuildEveryLook`, `TestDerelictStationBuildsEveryLook`,
  `TestDerelictTilesCountAsTheirBase`, `TestDerelictSaveLoad`; the layout
  goldens are under "Derelict decay". vmtest script `derelicts`.

## Derelict decay

Derelicts and corruption, stage 2 ([derelicts_corruption_plan.md](../brainstorm/derelicts_corruption_plan.md),
"As built (stage 2)"). A place's decay (its look's `Decay`) now acts in
play: power, doors, breaches, defences, loot and sleepers. Rules in
`internal/derelict/decay.go`, the station's in
`internal/generation/station_decay.go`, numbers in `data/derelicts.json`
`decay` (lists by level: clean, stained, failing, derelict; all DRAFT).

- **Its own source.** Every new roll draws from `rand.New(seed ^
  derelict.DecaySalt)` (the place's seed, "Rust"), apart from the look's and
  the growth's; a station's defences from that xor "Def". Nothing else at
  the site moves.
- **A wreck's decay waits for the site** (`derelict.Queue`, a
  `world.PendingPlace` on `level.PendingPlaces`, queued by `dress_place`
  for a ship): `derelict.LayPending` runs it (`DecayShip`) before the
  growths, once the site is built, and records it on `level.DecayedPlaces`
  (generation only, not saved). In order: its work lights (dead ones lose
  their light and read "(dead)"), holes in its outer hull (`hull_holes`:
  the wall cleared to open ground on a world; a `hull_breach` tile on a hull
  docked at a station, `frame=station`), its loot, its sleepers, its
  defences.
- **A station's decay is laid by its primer** (`StationLook(params, plan,
  seed)` is the same look `DressStation` dresses it in): breached modules
  (`breached_modules`; the module's script is `hull_breach` instead of its
  own, its stores on the deck plate in vacuum), a door in each module
  doorway (`doorway_*` weights: open as before, a working `airlock` owned
  by the colony, or a dead one), the bridge's powered door dead
  (`bridge_door_dead_percent`), then its lights (`lights_powered_percent`),
  loot and sleepers module by module, and a live grid when
  `StationGridLive` (only at clean, by `grid_live_percent` for its purpose,
  at most `grid_live_abandoned_percent` when its plan's `StationKind` is
  abandoned and `grid_live_trouble_percent` when a module is Hazard, rolled
  from the seed xor "Grid"; `derelict.ForceGrid` sets it): the broken
  generator replaced by a running one, `power:main` set and marked found
  (`power:main:found`, `generation.FoundSuffix`), the setup's first message
  saying the lights are on. A quest goal met by a flag the place had when
  found completes with no reward (`foundSet`, `evaluateQuests`). The level
  flag `station_decay` is the decay. Its defences wake in `DressStation` (`StationDefences`), once
  the site's flags are known.
- **Never breached**: the dock, the generator, the bridge, the keycard's
  and the log's module, a module with an event, a chapter's (`Hazard`), a
  sealed or occupied one, the relay core and a hangar; a breached module
  is a room off a corridor, so no corridor, stair or other room is cut
  off. Never a dead door: the dock's doorway, a sealed (keycard) door.
- **Dead doors** (`derelict.KillDoor`): shut, locked, nobody's, off any
  grid, named "<name> (dead)", with a `Repairable` whose `Into` is
  `force_door`. The default click on a Repairable already orders its
  repair (`addRepairTask`); for `force_door` (build.json, hidden, `force`)
  it orders a build of `force_work` work, no cost, a Labourer's. **Wreck
  doors**: `wreck_doors_percent` of wrecks put a door in each keel doorway
  (`keelDoorways`: a one- or two-tile gap in a column of hull wall near the
  hull's middle row), rolled as a station's doorway, an `airlock` restyled
  to the make's door at the tile's state. When done
  (`handleBuildTask`) `derelict.ForceDoor` leaves the door open for good,
  unlocked, not solid, "(forced)", instead of replacing it. Task look
  `force` (task_looks.json). Hover lines and the inspector say what opens
  it.
- **Defences**: the existing `sentry_turret`, `defences` by kind and level,
  at `defence_health_percent`, each on a free deck tile that splits no
  walkable region of its rect (`PlaceDefences`), a station's in a module
  other than the dock. None on a quiet site (`derelict.QuietSite`: tier
  `quiet` or unset), so a start with no chapter stays quiet.
- **Loot** (`DecayLoot`): each stack survives at `loot_keep_percent`; a
  container may hold one `old_finds` entry at `old_find_percent`. Never a
  container someone owns, nor the dock's lockers (the opening's spares).
- **Sleepers** (`DecaySleepers`): a "Cryo Sleeper" lives at
  `sleepers_alive_percent`; a mission's survivors (pods outside the hull)
  and quest targets are not touched.
- **Frames**: `RollFrame(planned, seed)` lays a station on `station_frames`
  weights by its plan's frame, from its own source: spine, ring, cross, and
  two new frames from the same pieces, `twin` (two spines joined at both
  ends) and `comb` (a spine with an arm north and one south)
  (`station_frames.go`). `generation.ForceFrame` sets it (tests).
- **A place's seed known in advance**: a history wreck stamp carries
  `place_seed` (`history.PlaceSeed(site seed, event ID)`), a fixture wreck
  gets one when placed (`fixturePlaceSeed`); `dress_place` rolls the look and
  queues the decay from it instead of from the stamp's seed and rect. The
  Star Map's condition line (`siteConditionOf`, `site_condition.go`) reads
  the same rolls before landing: a mission's or lost rival's wreck, else the
  station, else the first history wreck; shown with the summary, above it.
  Not for a wreck a scenario's own features stamp (no seed in advance).
- **Saves**: dead doors are doors with a Repairable (both saved); a force
  order is a BuildRequest with its progress (saved with the settlement);
  breaches are tiles. The save's shape is unchanged.
- **Tests**: `TestDerelictLayoutUnchanged` (at clean, on its plan's frame,
  with the live grid and defences off, every case builds dev c8b7b7a's
  golden; at every decay, a site outside its wrecks is the clean build's;
  each decay mode pinned by `testdata/derelict_decay_golden.json`, written
  with `LP_WRITE_DERELICT_GOLDEN=1`), `TestDerelictReachable` (every kind of
  place, every decay, 50 seeds: nothing a run needs out of reach without a
  suit; `-v` logs the effect by level), `TestDerelictStationRulesByLevel`,
  `TestDerelictWreckRulesByLevel`, `TestDerelictDockedHullBreaches`,
  `TestDerelictLootByLevel`, `TestDerelictSleepersByLevel`,
  `TestDerelictQuietSiteHasNoDefences`, `TestDerelictSameSeedSamePlace`,
  `TestDerelictStationFrames`, `TestDerelictForceDoor`,
  `TestDerelictDecaySaveLoad`, `TestDerelictWreckDoors`,
  `TestDerelictStarMapConditionMatchesTheSite`,
  `TestDerelictFoundPowerPaysNothing`. vmtest scripts `derelicts_decay`,
  `derelicts_power`.

## Derelicts adrift

Getting a ship, stage 3 ([getting_a_ship_plan.md](../brainstorm/getting_a_ship_plan.md),
"As built (stage 3)"). A derelict adrift is an entry of `Campaign.Ships`
with no owner and no fleet, carrying a `Derelict` part (class, make,
decay, corruption, seed, occupants; a gone people's `Civ` or a lost
rival's `Faction`), at a location of its own, kind `drift`
(`campaign.DriftKind`: no site, like the Wreck Site). Campaign side in
`internal/campaign/derelict_adrift.go`, game side in
`internal/game/derelict_adrift.go`, tuning in `data/derelicts.json`
`adrift` and `data/generation.json` `galaxy.sizes[].derelicts_max`.

- **Rolled** at the end of `GenerateCampaignOpts`, from a source of its
  own (the campaign seed and `derelictSalt`): `rng.Intn(max+1)` of them,
  `max` the New Expedition box (`GenOptions.MaxDerelicts`, nil the size's
  default). Each at a point in the galaxy's disc at least `adrift.clear`
  from every place, its look from its own seed (`derelict.RollShip`). A
  galaxy whose history has a spacefaring civ that is gone, extinct or fled
  (`goneStarAge`), gives its derelicts that people's makes (`civMakes`) and
  the decay of how many days ago it left (`leftDate`: its last event on a
  world it died out on or fled; `fellDecay`, `adrift.fell_decay_days`). Derelict places are left out of `tooClose`, so nothing
  placed after them moves.
- **Left by a failed hop** (`faction_hop.go`): `leaveAdrift` marks the
  ship, `settleAdrift` drops its fleet after the day's walk, before the gone
  fleets are removed, so the walk and its draws are as before. No wreck is
  laid on the destination's world any more.
- **Found** by `Scan`, the scanner's watch (`spotFleets`, which posts a
  line to `Campaign.News`) and `RevealCharts`, never by sight.
  `FindDerelict` marks its place seen and identified and makes its deck
  location (kind encounter, ID the ship's, `Boarding.Derelict`), the shape
  a boarded ship's deck has, so claiming (`ship_claim.go`), the deck's save
  file (`ship_<id>.json.gz`) and the helm order work unchanged. The deck is
  a Star Map row only while a ship of the player's is at the place.
- **The deck** is built by `materialiseBoarding` → `materialiseDerelict` the
  first time the ship arrives (arriving at the place goes into orbit of
  it): `crashed_ship` docked (`frame` station, damage 0) with its make,
  decay and corruption, the ports the docked frame cuts sealed
  (`sealHull`), decay laid at once as on a site that is not quiet, then an
  airlock in the outer wall facing space (aft first) with a 5 by 5 gantry
  outside it the party beams onto. The airlock is sealed (a dead door)
  when the hull has no breach, else rolled as a doorway of its decay. A
  helm on the bridge unless `derelict.HasHelm` says the hull lost it
  (scrap, or decay at `adrift.no_helm_decay`).
- `TestDerelictAdriftReachable` checks the gantry reaches the helm (or the
  bridge) at every class, make and decay.


## Determinism

- History randomness never touches the campaign's rng: the civ pool draws from
  `Seed ^ historySalt`, each site from that plus its site seed, history quests
  from the site seed with their own salt.
- Charting keeps a discard draw where the scenario roll was, and history
  quests take location-based IDs, so a seed's maps, positions and names are
  unchanged (`TestLoreHistoryKeepsSeedsMapsPositionsNames`, golden file).
- A site's history depends on the campaign seed, the order sites are bound and
  its own seed; the same seed charts the same sites and histories, including
  after save and load.

## Lore flags

Set on the level before any feature (so structure scripts see them) and again
before setup scripts:

| Flag | Value |
|---|---|
| `origin_x`, `origin_y`, `origin_z` | The chapter's resolved origin; -1 without one |
| `origin_event` | The chapter's event type, `""` if quiet |
| `origin_civ` | The chapter's civ name |
| `has_wreck`, `has_reactor` | 1 when the history left a wreck or reactor |
| `population` | `never`, `outpost`, `colony`, `civilization` |
| `origin:<event>:x/y/z` | Every event's resolved origin (`generation.Origin`) |
| `station_purpose` | A station's purpose (`relay`, `research`, ...), `""` elsewhere |
| `power:main`, `door:<kind>` | Set in play: the generator repaired, a sealed module opened |
| chapter `flags` | e.g. `chapter_crew` |

Scripts read them with `get_flag` or `get_flag_or(key, default)`; helpers
`find_open_tile_near(x, y, z, r)` and `find_cave_tile_near(x, y, r)` grow a
threat from a point. Every scenario setup script uses the origin when there is
one and keeps its old behaviour without (tested against frozen copies in
`internal/game/testdata/lore_old_scripts`).

## Live history and what the player knows

`History.Known` is all the player sees. Events become known by:

- picking up a lore datapad (one at every event origin; quest datapads carry
  the site's story event);
- a ship scan charting a site (its story event);
- a colonist standing within 2 tiles of an event's origin;
- completing a quest (the event behind it).

The recorder (`loreRecorder`, one per level) writes live events, known at
once and dated in the star date: `colonist_died` and `boss_slain` (killer from
the last `EntityDamagedEvent`), `colony_founded`, `colony_left`,
`colony_wiped`, `quest_completed`, `contract_taken`, `threat_cleared`.
Rival factions add `faction_arrived`, `faction_grew`, `faction_launched` and
`faction_wiped`, recorded beside the site's history rather than in it and
known only once the presence is seen ([factions.md](factions.md)).
Player-facing text uses display names (the expedition's colony, quest titles
without their site suffix).

History quests (`figure_log`, `civ_relic`, `threat_source` in
`data/quest_templates.json`, `history` field) bind at charting and complete
when their event is known (`flag_set` on `known:<event>`).

## Tools

```bash
make history-dump HSEED=42 HSITES=8
```
```bash
make history-dump HSEED=729 HCHARTED=1 HFREQ=0
```
```bash
make history-dump HCAMPAIGNS=1000 HFREQ=0
```

```bash
make history-dump HFIND=hazard,dormant_nest
```

The first prints a standalone chronicle, the second a campaign charted the way
the game charts it, the third the scenario share per map through real
charting, the fourth New Expedition seeds whose opening Star Map has a site
matching every term (for vmtest scripts). The planet generator shows a site's history and, with "Scenario from
history" on, builds the site the way the game does. Its History section
gives the site's tier, the lore budget readout (stamps, footprint share,
hostiles, underground and radiation against the size class's limits, for the
map's rolled size) and a button to the landing reserve; each event with an
origin lists what stands there (event type, script, class, purpose, tech,
damage; "not placed" when the build found no room; what the budget dropped).
The map and the overview label origins in magenta, outline the landing
reserve and its keep-outs (squares: the keep-out is Chebyshev distance from
the reserve box) in blue, and every placed stamp's footprint in orange.

vmtest scripts: `lore_site` (Star Map summary), `lore_xenos`, `lore_ufo`,
`lore_autonz` (structures at the origin, via `debug origin walk`) and
`lore_legends` (a datapad's event in the Legends tab, via `debug datapad`).
See [vmtest.md](vmtest.md).
