# Rival Factions (campaign tier)

Enemy factions that spread across the campaign while the player is
elsewhere: Phases A and B of
[enemy_factions_plan.md](../brainstorm/enemy_factions_plan.md). Phase C0 put
the player's own settlement on a doctrine too (see "The player's
doctrine"), C1 added the director, and C2 the director digging, faction
settlements on loaded levels, the mirror colony on its ship, hostility and
ConvertAction (see those sections). Phase D added raids and hunting, ships
proper (tiers, holds, landing and lifting off live), the **greyish** and
their mothership, interception in space and ruins on departure (see "Raids
and hunts" onward). Phase E added the **autonz** (see "The autonz"), and
Phase E2 made the hive a settlement faction (see "The hive as a
settlement"). The
factions are the **hive** (xenos: one organism in many bodies, plant-like
since the hive rework), the **mirror** colony, the **greyish** and the **autonz**. A presence is a small record on a location, stepped once per
star-date day (Tier 1); when its site's level is built it is materialised
into its camp, workers and structures, and counted back into the record when
the level is saved or frozen (Tier 2). Eggs it fires travel the Star Map as
fleets. Code: `internal/campaign/faction.go` (the record, the step, fleets,
reconcile rules), `internal/game/faction_level.go` (the level side),
`internal/factory/type.go` (unit types at spawn).

**Names (the reframe, [simulation_direction.md](../brainstorm/simulation_direction.md)
step 1).** The player's race is **humans**: the `colony` doctrine's `name` is
"Humans" and its `singular` "human"; its rival view (`colony!rival`, faction
key `mirror`) is a **human expedition** ("Human Expedition", "human
expedition"), so Star Map tags, alerts and Legends lines read "HUMAN
EXPEDITION", "a human expedition ship". The inspector's and the
Encyclopedia's faction line name either by that word (`factionWord` in
`internal/game/faction_view.go`) rather than by the key. Every key, id,
save field and Go identifier is unchanged: the doctrine is still `colony`,
the view still `colony!rival`, the docs below still say "the mirror colony"
and "rival colony" for the view in code terms. Individuals are still
colonists and a settlement still a colony.

## Major and minor factions

The direction ([simulation_direction.md](../brainstorm/simulation_direction.md),
[faction_rules.md](../brainstorm/faction_rules.md)) sorts factions in two:

- **A major faction has a director and travels between worlds.** The player
  is one. Today every doctrine in `data/factions.json` is a major faction:
  the four races, **humans** (`colony`, and its rival view, a human
  expedition), the **hive**, the **autonz** and the **greys** (`greyish`).
  Each has a settlement director on a loaded level and a way between worlds
  (a ship, a launcher, a signal), and each can be the player or a rival.
- **A minor faction has no director.** It lives on its world and does not
  travel, with only enough behaviour to stay alive and be interesting
  (a keeper: feed itself, keep its numbers, guard its ground), hostile or
  peaceful by its culture. **None is built.** What minor factions will grow
  out of is already in the game as scenario creatures with no faction
  record: the mutants, the yetis, the risen dead (zombies), the vault's
  wardens and guards, and the generated dead peoples whose ruins fill the
  galaxy. Living minor peoples (true natives, lost human worlds, what
  humans became) are a later step (direction step 3, then 10).

There is no data field or code for the distinction yet: "major" is simply
every doctrine with a director, and "minor" every creature that is not one.

## How a faction moves and acts

Three mechanisms decide what a faction does, and each doctrine uses some
of them. None moves materials or makes things by fiat on a loaded level:
there, workers fetch, haul, build and fight as the player's do.

- **The settlement director** (`internal/director`, [The director](#the-director))
  decides what a camp on a loaded level does: every few ticks it walks its
  doctrine's needs ladder (food, materials, shelter, storage, research,
  digging, arms, raids) and gives the orders a player would, through the
  player's own order paths. It runs every faction settlement (a doctrine
  with a `settlement` block or `settlement_from`), an observer run's
  expedition colony, and under the [observer lock](#observer-mode) the
  player's own colony on every planet.
- **The expedition director** (the expedition table:
  `internal/campaign/doctrine_expedition.go`, flown by `fleetView`,
  `fleetMove` and `DepartShip` in `faction_ships_d.go`; see
  [Observer mode](#observer-mode)) decides where a ship goes and when it
  lands, moves on or packs up, from a doctrine's `expedition` table (fuel,
  site tier and tags, known presences, unvisited sites). It flies every
  fleet-carried colony-doctrine presence: the **mirror colony**'s ship
  (`expedition_from: colony`; [Ships](#ships)) and an observer run's
  **expedition**. A fleet doctrine with no table keeps its `stay_days` hop:
  that is the per-doctrine override, and the greyish use it to keep their
  land, salvage, leave rhythm (stay and hold, then home or on).
- **The mobility rules in the daily step** ([The daily step](#the-daily-step))
  spread a faction with no planner behind them: the hive's launcher fires
  eggs ([Fleets](#fleets)), the autonz signal and wake sleeper nodes
  ([The autonz](#the-autonz)), and a fleet-carried doctrine's ships land,
  stay and lift off ([Ships](#ships)), asking their table first when they
  have one.

| Doctrine | Carrier | Mobility kind | Settlement director | Expedition director | Hostility default |
|---|---|---|---|---|---|
| [hive](#the-hive-as-a-settlement) | planet | `launcher` | yes (phase E2; reworked: plants maturing in pods, Mother Plants, lichen, grafts) | no | hostile (no diplomacy) |
| [rival colony](#the-mirror-colony) (`colony!rival`, faction key `mirror`) | ship | `fleet` | yes (the colony's) | yes (the colony's) | neutral until the player lands on its site |
| [greyish](#the-greyish) | ship (and mothership) | `fleet` | yes | no (the stay and hold rhythm) | hostile |
| [autonz](#the-autonz) | planet | `signal` | yes (phase E3: typed prints at the fabricator and foundry, structures on wire, the assimilation tree, the transmit walk) | no | hostile (no diplomacy) |
| [colony](#the-players-doctrine): the player | the player's ship | `ship` | under the observer lock | no (the player flies) | n/a |
| [colony](#observer-mode): an observer run's expedition | ship | `ship` (a fleet in the step) | yes | yes | neutral (no player to be hostile to) |

Planned, not built: playable races (phase F) running another doctrine's
blocks for the player; faction against faction on the campaign tier;
taking over an observer run's expedition mid-run.

## The record

`Location.Factions []FactionPresence`, one per faction on the site:

| Field | Meaning |
|---|---|
| `id` | `fp<n>`, unique in the campaign (`Campaign.FactionSeq`) |
| `faction`, `doctrine` | doctrine key in `data/factions.json` (the same key for every Phase A faction) |
| `population`, `growth` | bodies, and the fractional progress toward the next one (negative toward a loss) |
| `stage` | index into the doctrine's `stages`; only rises |
| `stockpile`, `conversion` | strip / convert tallies; unused by the hive, reserved for Tier 2 |
| `arrived_day`, `last_step_day`, `last_shot_day` | star dates; `last_shot_day` is the launcher cooldown |
| `known_techs`, `research_pts` | the doctrine's research walk |
| `seed` | makes its materialisation deterministic |
| `known`, `events` | whether the player has seen it, and the live events recorded while unseen |
| `materialized`, `level_stage` | built onto its site's level, and the highest stage whose stamp stands there |
| `launcher_lost`, `launcher_lost_day` | its launcher was destroyed on the level; it regrows after `cooldown_days` and the hive cannot fire meanwhile |
| `dormant`, `wake_day` | phase E: founded by a signal and asleep until `wake_day` (no growth, work, research or spread; a sleeper node on its level) |

Known techs live on the presence for every faction, the player's included:
`Campaign.Player` is the player's settlement as a presence (id `player`,
faction and doctrine `colony`), on no location, so the daily step never
touches it. `Campaign.KnownTechs()`, `HasTech` and `UnlockTech` read and
write its `known_techs`.

Campaign fields: `faction_count` (the New Expedition choice), `faction_day`
(last day stepped), `faction_seq`, and `fleets` / `fleet_seq` (things in
flight, see Fleets). `Location.Husks` are presences that died out on their
own, waiting to be stamped on the level.

`Location.Tags` keeps the archetype's tags (`ore`, `biomass`, `hostile`,
`radioactive`, `hive`, `salvage`) for carrying capacity.

## `data/factions.json`

```json
{
  "pressure_per_faction": 0.4,
  "doctrines": {
    "hive": {
      "name": "Hive", "singular": "hive", "seedable": true,
      "morphs": { "crawler": { "blueprint": "xeno" } }, "default_morph": "crawler",
      "home_scenarios": ["exterminate_xenos", "troid_outbreak"],
      "seed_population": 3, "badge": [214, 96, 230], "economy": "biomass",
      "mobility": { "kind": "launcher", "spread_share": 0.7, "spread_min": 5,
                    "crowded_capacity": 12, "base_range": 25,
                    "cooldown_days": 50, "payload": "xeno_egg",
                    "shot_pop": 3, "egg_pop": 2, "egg_speed": 0.5 },
      "growth": { "per_day": 0.065, "starve_per_day": 0.05 },
      "capacity": { "base": 6, "min": 3,
                    "tags": { "biomass": 14, "hive": 12, "hostile": 4, "ore": 2, "salvage": 4, "radioactive": -4 },
                    "kinds": { "station": 2, "asteroid_field": -2, "moon": -2 } },
      "hazard": { "zombie_plague": 0.5, "crystalline_blight": -0.5,
                  "exterminate_xenos": 1.25, "troid_outbreak": 1.25 },
      "stages": [ { "pop": 0, "name": "seedling", "mix": { "viner": 0.7, "crawler": 0.3 } },
                  { "pop": 6, "share": 0.3, "name": "thicket", "stamp": "hive_nest", "w": 13, "h": 13,
                    "mix": { "viner": 0.35, "slasher": 0.15, "hive_guard": 0.15, "scythe": 0.1, "spitter": 0.1, "crawler": 0.15 },
                    "structures": { "evolution_chamber": 1, "plant_wall": 8 } },
                  { "pop": 12, "share": 0.6, "name": "overgrowth", "launcher": true, "stamp": "hive_core",
                    "w": 21, "h": 21, "mix": { "viner": 0.25, "...": "..." },
                    "structures": { "evolution_chamber": 1, "egg_launcher": 1, "plant_wall": 16 } } ],
      "research_per_day": 1,
      "research": [ { "id": "hive_guard_graft", "cost": 25 },
                    { "id": "launcher_range_1", "cost": 40, "range": 15 },
                    { "id": "hive_scythe_graft", "cost": 60 },
                    { "id": "launcher_range_2", "cost": 80, "range": 20 },
                    { "id": "hive_lichen_flow_1", "cost": 60, "conversion_rate": 0.5 }, "..." ],
      "aggression": 8,
      "types": { "viner": { "morph": "crawler", "sprite_dx": 0, "name": "Viner", "cost": 3,
                            "mature_cost": 2, "mature_ticks": 300, "matures_into": [ "slasher", "scythe" ], "...": "..." },
                 "...": "eight in all: The hive's creatures" },
      "morph_fallback": { "crawler": "viner" },
      "economy_types": [ "crawler", "viner" ], "keep_types": [ "mother_plant" ],
      "found": [ "mother_plant", "viner", "viner", "viner", "viner", "crawler", "crawler" ],
      "body_skills": [ "radiation_resist" ],
      "settlement": { "...": "The hive as a settlement" },
      "biomass": { "per_drone": 3, "tag": 0.5, "eat": 0.5, "cap": 60, "per_pool": 10 },
      "conversion": { "tile": "hive_resin", "radius": 14, "per_day": 0.008, "cap": 0.8, "floor": 1.0 },
      "level": { "egg_share": 0, "adult_share": 0.4, "launcher": "egg_launcher",
                 "husk": "dead_growth", "husk_w": 11, "husk_h": 11 }
    }
  }
}
```

| Key | Meaning |
|---|---|
| `pressure_per_faction` | the launcher cooldown is divided by `1 + this * (faction_count - 1)` |
| `name`, `singular` | the faction's own names ("Hive", "hive"): what player-facing text calls it unless its morph names it |
| `morphs`, `morph_by_scenario`, `default_morph` | the body plans and, optionally, their names (`name`, `singular`, `tag`: the greys' "Greys"; a name left out is the doctrine's, so the hive's one morph names nothing); a site's morph (`MorphAt`) |
| `seedable` | New Expedition seeding draws from these |
| `seed_population` | a seeded presence's size |
| `badge` | Star Map colour |
| `economy` | the tag spread and seeding prefer (weight 1, +3 per matching tag) |
| `mobility` | `kind` (`launcher` is the only one stepped); the firing threshold `spread_share` of the site's capacity, at least `spread_min`, at most the capacity (`FireThreshold`); `crowded_capacity`, below which the cooldown stretches by `crowded_capacity / capacity` (`CooldownAt`); `base_range` in star-map units (the `FuelCost` metric); `cooldown_days`; `shot_pop` lost per egg, `egg_pop` it lands as; `egg_speed` units per day (at least one day in flight); `payload` (the blueprint Phase B spawns) |
| `growth` | `per_day` fraction added, `starve_per_day` fraction lost above capacity |
| `capacity` | `base` + each of the site's tags + its kind, floored at `min`. A station is the `station` kind with the `salvage` tag |
| `hazard` | growth multiplier by the site's scenario id (from its history). Below 1 slows, negative shrinks the presence every day until it dies. Unlisted is 1 |
| `stages` | reached at `pop`, or at `share` of the site's capacity when that is lower (so a small site still reaches its launcher stage); `launcher` marks a stage that can fire |
| `research_per_day`, `research` | points per day per stage reached; each entry's `cost`, and `range` it adds to the launcher (`conversion_rate` to the conversion rate). The hive's walk keeps Phase A's spine (`hive_warrior_brood`, `launcher_range_1`, `hive_hunter_brood`, `launcher_range_2` at Phase A's costs), then its other evolve entries |
| `aggression` | for materialised units (Phase C) |
| `morphs.*.blueprint` | the prefix of the morph's life-stage blueprints (`xeno`: `xeno_egg`, `xeno_hatchling`, `xeno_stage2`, `xeno_stage3`, `xeno_egg_cracked`) |
| `home_scenarios` | scenarios whose threat is this faction (`exterminate_xenos`, `troid_outbreak`): a presence there builds by the chapter's origin |
| `types`, `morph_fallback`, `body_skills` | unit types (phase E2; [The hive's creatures](#the-hives-creatures)): the colour block, stats, role, tasks, kit and egg of each, the research that unlocks it; where a locked type's share goes; skills on every typed body |
| `stages[].stamp`, `w`, `h`, `mix`, `structures` | the structure script a presence of that stage stands on its level and its footprint; its bodies' share per type (a typed doctrine) or crew blueprint (the autonz); the structures a settlement of that stage stands |
| `biomass` | a biomass economy's abstract daily tally (Tier 1 bookkeeping: [The hive as a settlement](#the-hive-as-a-settlement)) |
| `level` | `egg_share` of a presence's bodies are eggs and `adult_share` of the rest adults (the others stage 2); `launcher` the blueprint at a launcher stage; `husk`, `husk_w`, `husk_h` the stamp an exhausted presence leaves |

## Balance

Tuned 2026-11-08 to: Rival factions 1 about 2–3 hives by day 100, half the
reachable opening sites by day 200, not full before about day 300; Rival
factions 3 about half by day 100, full around day 200; a fresh hive's first
shot 20–30 days after it arrives; a cramped site fires rarely, not never.
Measured with the dump below over seeds 1–6 on the opening map, no player
(a jump costs `ceil(fuel / 3)` days, so day 100 is roughly 12–20 jumps).
Presences / total population, min–max over the seeds:

| Rival factions | Day 0 | Day 40 | Day 100 | Day 200 | Day 300 |
|---|---|---|---|---|---|
| 0 | 0 / 0 | 0 / 0 | 0 / 0 | 0 / 0 | 0 / 0 |
| 1 | 1 / 3 | 1 / 8–22 | 1–2 / 8–44 | 3–5 / 37–78 | 6–9 / 89–144 |
| 2 | 2 / 6 | 2 / 24–44 | 3–4 / 50–72 | 6–9 / 89–157 | 6–10 / 89–164 |
| 3 | 3 / 9 | 3 / 48–64 | 5–6 / 64–93 | 6–10 / 89–162 | 6–10 / 89–164 |

Each seed's map fills at 6 to 10 presences. Days from arrival to first shot
are 20–37 on an ordinary site and about 75 on a crowded one (capacity 8).
Rival factions 1 at day 100 lands slightly under the target on one seed in
six (seed 4, whose brood starts on a capacity-8 site). `TestFactionPaceRivalOne`
pins the day-40 and day-100 counts for Rival factions 1 so the pace cannot
drift silently; retune it on purpose. Re-measured after Phase B (fleets,
husks, reconcile): the same table, since B changes no Tier 1 number.

### On the pregenerated galaxy (2026-11-15)

Re-measured on a **medium galaxy** (80 systems), seeds 1–6, no player, with
every rival arriving at a rolled landfall on the rim
(`make history-dump HFACTIONS=0,1,2,3,4 HFSEEDS=1-6 HFDAYS=300
HFCOLS=0,40,100,200,300`). Presences / total population, min–max (eggs and
ships in flight are not counted):

| Rival factions | Day 0 | Day 40 | Day 100 | Day 200 | Day 300 |
|---|---|---|---|---|---|
| 0 | 0 / 0 | 0 / 0 | 0 / 0 | 0 / 0 | 0 / 0 |
| 1 | 1 / 3 | 1 / 22–24 | 2 / 26–46 | 4–6 / 51–91 | 8–15 / 101–230 |
| 2 | 1 / 3 | 1 / 22–24 | 2 / 28–48 | 4–7 / 76–132 | 6–18 / 97–257 |
| 3 | 1 / 3 | 1 / 22–24 | 2–3 / 27–46 | 5–7 / 71–121 | 9–18 / 126–290 |
| 4 | 2 / 6 | 2 / 25–30 | 3–4 / 40–61 | 11–14 / 93–153 | 18–36 / 199–425 |

What moved and why:

- **Day 40 and day 100 barely move.** A brood still takes 26 to 50 days to
  its first shot, and day 100 is still one or two hives. Rival factions 1
  now has two on every seed (it had one or two): every landfall system has at
  least three systems within 30, where the old opening map's start could be
  cramped.
- **Day 200 and 300 grow past the old ceiling.** The old opening map
  filled at 6 to 10 presences because nothing beyond it existed; the galaxy
  has 80 systems and a hive keeps finding room. Rival factions 1 reaches 8
  to 15 hives by day 300 (was 6 to 9), Rival factions 4 (with the autonz) 18
  to 36, close to half the galaxy. That is the plan's risk "rivals with a
  whole galaxy do not overrun it" coming true at four rivals; the levers are
  the launcher range and cooldown data. Not retuned here (a balance question
  for the owner).
- Days to a hive's first shot: 26 to 127, averages 35 to 70 (were 20 to 37,
  about 75 on a crowded site).
- Day 0 for Rival factions 2 and 3 shows one presence: the second and third
  rivals are ships (the mirror, the greys), landed at their own landfalls.

Re-measured with the gate (plan step 4: rival colonies seek it and leave,
their camps refining 4 fuel a day): Rival factions 1 is unchanged, and
Rival factions 2 to 4 hold within two presences of the table above at every
column (day 300: 6–17, 9–18, 18–34). The rival colony's ship, not counted
there, is what moved: it was usually gone through the gate before day 300.
Since the reframe (simulation_direction.md step 1) it no longer seeks the
gate and stays in the galaxy, flying by its table; see "The rival colony and
the gate" below.

`TestFactionPaceRivalOne` now pins Rival factions 1 on a medium galaxy: one
presence at day 40, one to three at day 100 with two on at least five seeds
of six, 8 to 15 at day 300. `TestGreyishPaceRivalThree`'s golden
(`testdata/greyish_pace.golden`) is re-pinned: the greys land 16 to 32
times by day 300 (were 7 to 29) and four seeds of six have a warship by
then (two before): a scout leaving its landfall finds free ore-bearing
sites in every direction instead of a handful of opening systems.

## The daily step

`Campaign.StepFactions(loaded)` steps every day from `faction_day` to the
star date. The world manager calls it from `TickBackground` (every world
tick, cheap when the day has not changed) and from `Travel` after the jump's
days are added. `loaded` is `WorldManager.IsLoaded`: presences on a loaded
planet (live or background-ticking) are skipped, since they are simulated
for real (and launch by the live rule, Tier 2), and an egg bound for one
waits in orbit until it unloads. A
day's random draws come from their own stream (`Seed*31 + day*2654435761`),
locations in ID order, so a seed steps to the same presences every time.

Per day: fleets due land first (a new presence, or reinforcement for one of
the same faction; an egg whose target has become ineligible is lost). Then
per presence:

**Work steps** (day length plan, stage 3,
`docs/brainstorm/day_length_plan.md`): the rates named per day in the data
(`growth.per_day`, `starve_per_day`, `research_per_day`,
`assimilation_per_day`, `conversion.per_day`, a ship's yields and
`fleet_refuel_per_day`, the larvae tally) are per work step of 750 ticks
(`campaign.workStepTicks`: the live play they were tuned against, the day
before the day length plan). A day of 18,000 ticks runs `workSteps` (24) of
steps 1 to 4 below, and a landed ship's growth, digging, refuelling and
research, so a rival stepped by the day keeps pace with one on screen. The
day's timers run once a day and keep their day counts (decision 12): the
spread and its cooldown, a lost launcher's regrowth, a stay, a dormant
presence's wake, flights. A loaded site reconciles its presences (stage,
conversion) and tries its launch at each work step too
(`WorldManager.TickBackground`).

1. **Grow.** `delta = per_day * hazard * pop`, or `-starve_per_day * pop`
   above capacity; the fraction carries in `growth`. Growth stops at
   capacity. Population 0 removes the presence (`faction_wiped`).
2. **Work.** Nothing for the biomass economy in Phase A.
3. **Stage up** to the highest stage whose `pop` is reached
   (`faction_grew`).
4. **Research.** Points accrue from stage 1; each finished entry joins
   `known_techs`.
5. **Spread** (`launcher`): at the firing threshold or more, on a launcher
   stage, with the cooldown passed. The first shot waits only on growth
   (`last_shot_day` is -1, `NeverFired`), except on a crowded site, where
   it waits the stretched cooldown from arrival; after a shot the cooldown
   (stretched when crowded, divided by the faction-count pressure) runs from
   that day, and never while its launcher is lost. The target is an eligible site (below) within
   range, not loaded, with no presence of this faction and no egg of this
   faction already bound for it, weighted toward the economy tag. With none,
   nothing fires and the cooldown is not spent. A shot costs `shot_pop`,
   records `faction_launched` and puts a projectile fleet in the air for
   `ceil(distance / egg_speed)` days.

A presence whose population reaches 0 in the step died out on its own (a
hazard): `faction_exhausted`, and a husk on its site. A lost launcher regrows
once `cooldown_days` have passed since it was lost.

Faction against faction on one site is ignored (the plan's open question).

## Fleets

Things flown by the day (`Fleet`). Eggs (`projectile`) are in
`Campaign.Fleets []Fleet`; a faction's ship is an entry of the campaign's
one list of ships (`Campaign.Ships`, owner its presence's faction) carrying
its `Fleet` (`Ship.Fleet`, `internal/campaign/ship_fleet.go`; see "Every
ship in the one list" below). Both are numbered by `FleetSeq` (`fl<n>`),
and `Campaign.Flights()` walks both merged by that number, which is the
order of the one fleet list they were in before. Phase B has one kind,
`projectile` (an egg): `id` (`fl<n>`), `from_id`, `to_id`, their
coordinates, `launch_day`, `arrive_day`, `presence` (the brood it lands as:
faction, doctrine, `egg_pop`, the parent's techs) and `known`.
`Fleet.Pos(t)` is its position at star time `t` (`Campaign.StarTime`: the
date plus the day's ticks), interpolated along the line and held at the
target while it waits in orbit of a loaded planet. On arrival it founds a
brood presence (or reinforces one of its faction), built onto the level the
next time it is.

A fleet is known (drawn) when the hive that fired it is known, at launch or
when the player later sees that hive (`RevealPresences`); when a scan sweep
covers it; or when it comes within the ship scanner's range of the ship's
location (checked each day; no scanner, no sighting). Ships (greyish, the
mirror colony) arrived in phase C2: see "The mirror colony".

## Tier 2: the hive on a level

`internal/game/faction_level.go`, `faction_hive.go`. Since phase E2 the hive is
a settlement faction ([The hive as a settlement](#the-hive-as-a-settlement));
the creature path below serves only its husks and any stage doctrine without
a settlement block (none ships).

**Centre.** `buildParked` calls `materialiseFactions` after the quest
fixtures, so the site's history is built first. A presence's centre is the
level's origin flag `faction_<id>` if set, else a site from its seed
(`generation.FactionSiteNear`): the whole largest stage footprint at least
`hazard_keep_out` (40) outside the landing reserve and clear of every stamp,
best open ground of 400 samples. On a home scenario it samples within 30
tiles of the chapter's origin first. The pick is saved as the origin flag.

**Husks** are stamped once: the doctrine's `husk` (`dead_growth`, since
2026-11-27: a disc of grey regolith where the lichen died, DRAFT "Dry
Stems" (`dry_stems`: its own sprite at (192, 64) on `flora`) and DRAFT "Dead
Pod"s (`dead_pod`: its own sprite at (32, 64) on `hive_eggs`; both drawn
2026-12-17 and used with a white tint), a room "Dead Growth" and a
datapad) at the dead presence's centre, its remaining bodies removed. A
world the history's `hive_world` arc consumed (`hive_consumption`) has the
same stamp at its origin.

**Reconcile.** `writeLocation` (every save and every freeze) calls
`reconcileFactions`, which hands `Campaign.ReconcilePresence` each
presence's living body count and whether its launcher stands: the count
becomes `population` (the stage rises with it, never falls), a launcher
stage whose launcher is gone is marked lost, and no bodies left is a wipe:
`faction_wiped`, made known, the presence dropped. A presence not yet built
onto the level is left alone. `presenceBodies` leaves out structures,
larvae and shells; `presenceLauncher` matches a doctrine's launcher
blueprint (the hive's heart and clusters are Kin structures too).

**Live launch.** Tier 1 skips loaded planets, so once a star-date day
`WorldManager.stepLiveFactions` runs `Campaign.LiveLaunch` for every
presence on a loaded level: the live count becomes the record and the Tier 1
rule fires, with the same `last_shot_day` cooldown and only while the
launcher stands. For the hive the launch is physical: it fires only with
`shot_pop` of its workers standing within the launch rung's `walk` of the
spire, and those are the bodies that leave; with nobody there it waits a
day and the cooldown is not spent. On the planet in orbit an alert names
the morph.

The GameMaster is unchanged: it spawns a scenario's waves, and every hive
body, wild or settled, counts toward its `hostile_max`.

## The hive's creatures

`data/blueprints/entities/hive.json`, faction `hive`, every body with a `Kin`
component (`internal/components/KinComponent.go`: `morph`, `type`,
`presence`, `settlement`). Since the hive rework
([hive_rework_plan.md](../brainstorm/hive_rework_plan.md)) the hive is
plant-like, drawn from `hive_units` (`assets/entities/hive_creatures_32x48.png`:
eight units, two frames each, frame 2 at +32: an `Appearance` with `Bounces`
draws its second frame at `SpriteX + width`), `hive_eggs` (pods) and
`hive_structures`.

**Wild and settled.** A scenario's, the GameMaster's and a husk's creatures
are **wild**: scripted, ageing pod (`xeno_egg`, `troid_egg`) → Crawler
(`*_hatchling`) → stage 2 → stage 3. The ids are Phase B's, so history
evidence, quests, objectives and saves still name them; the rework
re-skinned them: a wild xeno grows Crawler → Scythe → Hive Guard, a wild
troid Crawler → Spitter → Lobber, the last two ranged (their bag holds the
spit or lob gland; `stage2.basic` and `stage3.basic` shoot when the body has
a ranged weapon). Nothing flies; every wild body has `vacuum_resist` and
`radiation_resist` (the scenarios roll asteroids and moons). The troid
blueprints carry the script var `hold` 1: a holding line's Crawler stays
within 3 tiles of where it sprouted, its Spitters and Lobbers within 2 of
where they matured, shooting what comes within 10, and half its Spitters
never grow on. The xeno line roams: it hunts within 12, 16 or 20 (by
stage) and walks to waypoints within 15 of where it matured; a Hive Guard
that has lived `raid_after` turns (var, default 900) starts a raid one
waypoint in three, walking to the landing (`start_x`, `start_y`) in legs
of 20. No wild body lays anything: since 2026-11-27 only a wild Mother
Plant spawns (below).
Every wild body is morph `crawler`. A presence's bodies are **settled** (see
"The hive as a settlement"). `find_nearest_worker` skips workers of the
caller's own faction, so a wild body never hunts the hive's.

**Types** (the rework). One crew body, `xeno_crew`, draws every type at its
`sprite_dx` (its cell on the sheet); `factory.ApplyType` gives an adult its
absolute stats, initiative, skills, kit, role, tasks, `rooted` (the worker
never walks: `WorkerComponent.Rooted`, checked by `MoveTowardsTarget`,
`TryStep` and the colonist swap) and `no_needs` (no `Needs` component), with
its presence's known grafts folded in (`factory.TypeSource`,
`internal/game/faction_types.go`). The sheet has no evolved frame: no hive graft
sets `evolved`.

| Type | Cell x | Role, tasks | Matures into | Feed (biomass), ripening | Unlocked by |
|---|---|---|---|---|---|
| viner | 0 | worker: chop, mine, dig, haul, convert, craft, research | slasher, scythe | 2, 300 | start |
| slasher | 64 | worker: the Viner's plus build; work ×1.1 | hive_guard | 4, 450 | start |
| hive_guard | 128 | guard: attack | — | 6, 600 | `hive_guard_graft` |
| scythe | 192 | hunter: attack (patrols, raids) | — | 5, 450 | `hive_scythe_graft` |
| crawler | 256 | crawler: none (self-defence) | viner, spitter | spawned | start |
| spitter | 320 | spitter: attack (spit gland, range 6) | lobber | 4, 450 | `hive_spitter_graft` |
| lobber | 384 | spitter: attack (lob gland, range 9) | mother_plant | 8, 600 | `hive_lobber_graft` |
| mother_plant | 448 | mother: attack (lob gland); rooted, no needs | — | 20, 1500 | free while none stands, else `hive_mother_graft` |

Every typed body also gets the doctrine's `body_skills` (`radiation_resist`).

## The hive as a settlement

Phase E2 ([hive_plan.md](../brainstorm/hive_plan.md)), reworked
([hive_rework_plan.md](../brainstorm/hive_rework_plan.md)). The hive runs on
the same doctrine, settlement and director machinery as the mirror, the
greyish and the autonz.

**Doctrine** (`data/factions.json`, `hive`): `types` (above), one morph
(`crawler`, which only gives the blueprint prefix `xeno`), `morph_fallback` (crawler → viner),
`economy_types` (a shot takes Crawlers, then Viners), `keep_types` (the
Mother Plant: lost last, never shot), `found` (a new presence's bodies:
Mother Plant, four Viners, two Crawlers; a rival of population 3 or a seed
of 2 takes the head of the list), stage `mix` by type and
the stage's `structures` (thicket: the Grafting Bed, 8 plant walls;
overgrowth: the bed, the Seed Spire, 16 walls; DRAFT stage names).

**Settlement block.** Crew (viner, crawler); `diet` `["biomass"]`; build menu
`Orders` and `Hive` (pool, Hive Node, Grafting Bed, Seed Spire, Thornwall,
each `required_floor: hive_resin`); research, the twenty hive grafts; units,
the seven pod feed recipes; `pod`; `spawn`; `walls`; `converts` (materials stage 1: wood and fruit become biomass in its stores; stage 2 adds fibre, resin and hide; docs/developer/materials.md); `kill_drops`
(`biomass: 3`); `bloom`; a staged camp with the pool as its storage.

**Maturing** (`internal/game/hive_pods.go`). `Orders.Mature` (`orderMature`)
walks a unit onto a lichen tile: a deploy whose request names the type it
matures into (`DeployRequest.Into`); after `pod.ticks` there it becomes a
`hive_pod` (the olive egg, HP 20) with a `PodComponent` (from, into, the
unit's stable id) and its Kin type set to the target, so it counts as a
body of what it will be (`hiveBodies` includes pods). Refused when the type
has no such edge, the target's research is unknown (`Doctrine.CanMature`)
or the tile is not lichen. An unfed pod posts its own feed every 30 ticks
(`orderPodFeed`: the `hive_pod_<type>` recipe, `feed_station`, at the pod),
so a pod ripens whoever ordered it and whatever the player took over;
workers carry the biomass and work it in; `workerai.OnStationFed` marks it
fed, sets its ripening to the target's `mature_ticks` and moves its sprite
to the cracked egg (`fed_dx`). `stepHivePods` ripens it; ripe, the unit
emerges on its tile as the target (`emergeFromPod`). A killed pod loses the
unit; `cancelPod` (the cancel order on a pod) brings it back as it was and
drops what it was fed. A feed whose pod is gone hands back what the worker
carries and puts down what it delivered.

**The Mother Plant** (`internal/game/hive_mother.go`). `settlement.spawn`:
every 250 ticks each standing Mother Plant spawns a Crawler beside it (out
to three rings, lichen first) for 1 biomass from the pools, while the
settlement's bodies (pods included) are under the cap: 10 + 10 per standing
Hive Node, never above the site's capacity (`crewCap`, which Tier 1 grows
the presence to). With no biomass it waits; with no Mother Plant nothing
spawns and the nest lives on its bodies. Materialise places
`NodesFor(population)` nodes, puts the first Mother Plant on the centre, and
gives a presence that has none one of its economy bodies as a Mother Plant
(`Doctrine.EnsureKeep`: a nest that lost its plant while frozen).

**Lichen.** `hive_resin` (id kept; it reads "lichen" through the tile's
`label`) has a tile `speed` map `{ "hive": 0.75, "*": 1.4 }`
(`internal/game/resin_speed.go`). The nest stamps lay it, walled in
overgrown stone; the director's lichen rung lays it outward. The presence's
`conversion` is its lichen share of the radius-14 patch beyond its camp's
own floor (`floor: 1.0`: it caps nothing). The **lichen bloom**
(`resin_bloom`) grows on lichen as before.

**Plant walls** (`internal/game/hive_walls.go`). `settlement.walls`: a
standing Thornwall (`plant_wall`) regains 1 HP every 150 ticks; destroyed,
it leaves a `plant_wall_stump` (not solid) that grows back into a whole
wall after 3000 ticks, waiting while a body stands in it. Built behind
`hive_plant_walls`, on the ring 7 out from the centre (a build rung's
`ring`); materialise stands them there too. A built Kin structure carries
its builder's settlement and presence.

**Materialise** (`materialiseHive`): the settlement record; the staged
camp; lichen to the record's share; the stage's structures whose research
is known (`Doctrine.StageBuilt`), walls on their ring, nodes for the size;
pools for the stock; units by the composition rule for a presence that
came with a population and none (an observer run's landed expedition, a
debug presence); bodies topped up or culled to
`units` type by type, the first Mother Plant on the centre. Idempotent and
deterministic.

**Reconcile** (`reconcileHive`): `units` by type (pods as their target),
`population`, the pools' stock, the lichen share and the techs; `larvae` is
0. **Live** (`stepLiveHive`, daily): the live counts become the record.

**The director table** (in order; `max_open` 3, radius 14, reach 50; a pod's
own feed is not the director's order and does not use its budget):

| Rung | What it orders |
|---|---|
| `viners` | a Crawler into a Viner where it stands while Viners are under 2 + 0.35 × bodies, leaving 0.5 biomass a body |
| `forage`, `haul` | forage plants while stock is under 40 (fruit and wood count as biomass: the pools convert them, materials stage 1); loose biomass into a pool |
| `lichen` | `ConvertAction`s outward until 60 + 15 per worker tiles are lichen |
| `pools` | a pool (1 + 0.1 per worker) |
| `chamber`, `evolve` | the Grafting Bed from the nest; the next graft at it |
| `slashers` | a Viner into a Slasher (the builder) to 1 + 0.1 × bodies, two workers kept out of pods |
| `nodes` | a Hive Node while the bodies stand at the cap and the cap is under the site's capacity (`when_full`) |
| `guard` | Hive Guards hold posts 6 out and are set on a hostile inside 12 |
| `ranged` | Spitters, Lobbers and the Mother Plant shoot a hostile inside 12 that is within 9 of them, and hold where they stand (`reach`) |
| `guards` | a Slasher into a Hive Guard to a 0.15 share |
| `line` | a Crawler into a Spitter, or a Spitter into a Lobber, by the stage's mix, its pod on the ring 5 out |
| `brood` | the rest of the mix (Viner, Slasher, Hive Guard, Scythe) where the body stands |
| `walls` | Thornwalls on the ring 7 out, to the stage's count |
| `mother` | a Lobber into a Mother Plant at the centre while none stands |
| `spire`, `launch` | the Seed Spire at the overgrowth (the top stage); on a ready day `shot_pop` bodies, Crawlers then Viners, walk to it and hold |
| `scythes` | idle Scythes patrol a ring 30 out; one near the player sets the contact flag |
| `excavate` | dig rock near the centre when the lichen rung has no ground left (Viners and Slashers) |
| `raid` | after contact: Hive Guards and Scythes |
| `hunt` | attack the nearest creature of another faction (never the site's own: `Site.Owns`) while stock is low |

The `mature` rung (`internal/director/mature.go`): with a `type`, mature
into it while under `min + share × bodies` (`none`: only while none
stands); without, the type most under the stage's mix among `only`. The
body is the idle one nearest the centre of a type that may mature into the
target (`Site.MatureOK`), when the stock covers the feed and every pod
already owed and leaves `reserve` a body; `keep` holds that many others of
its role out of pods (a live run once podded every Viner, leaving none to
feed them); `site` is `here`, `ring` (with `ring`) or `centre`.

**Grafts.** `data/research.json` entries with `"tree": "hive"`, researched at
the Grafting Bed (`evolution_chamber`, id kept). The Tier 1 walk keeps
Phase A's spine: `hive_guard_graft` 25, `launcher_range_1` 40,
`hive_scythe_graft` 60, `launcher_range_2` 80, then the rest, twenty in all
at the old costs and positions, so the seed range grows on the same day.

**Tier 1 bookkeeping** (`internal/campaign/doctrine_types.go`,
`faction_hive.go`): `units` (a new body to the type most under the stage's
mix among unlocked; starvation from the type most over, the economy types
late and the Mother Plant last; a shot takes Crawlers, then Viners; a new
presence from `found`); the biomass stock (`biomass`: 3 per Viner × 1.5 on
a biomass site, less 0.5 a body and each new body's `cost`, its biomass from
a Crawler: spawn plus every edge on its path); lichen (`per_day` 0.008).
There is no larva tally. None draws a random number or touches
`population`: `TestFactionPaceRivalOne` and the history-dump table are
unchanged by the rework.

**Scenarios: the wild Mother Plant** (2026-11-27). `exterminate_xenos`
(DRAFT "Wild Hive: Hunters": mobile and melee) and `troid_outbreak` (DRAFT
"Wild Hive: Thicket": rooted and ranged) each have a scenario
`wild_patch` block (`scenario.WildPatch`, `internal/game/wild_patch.go`):
`mother` (`xeno_mother`, `troid_mother`: the Mother Plant's cell, rooted,
`wild_mother.basic` strikes what is adjacent and lobs at what comes within
9), `spawn` (the line's Crawler), `cap` (default 8), `every_ticks`
(default 900), `radius` (the lichen disc, default 5), `start` (what stands
on it at landing: two Crawlers and a Scythe; two Crawlers and two
Spitters) and `min_distance` (default the hazard keep-out plus the landing
reserve's half-size, 50). `placeWildPatch` runs after the setup scripts on
a fresh level: the plant's tile is walkable (8-neighbour, doors count)
from the camp and the open ground within 6 of it (a station's camp can
open onto a wall), standable, at least `min_distance` from the start,
outside the reserve's keep-out and off every stamp; nearest the
chapter's origin when the history left one, else a random fit within 40
steps of the nearest fit; on a small asteroid the farthest walkable tile.
It lays lichen on the disc and keeps the tile as the `wild_patch` origin
flag (a reload leaves the level as it is). `stepWildPatch` (both world
step paths, after the faction directors) spawns one Crawler beside each
living plant every `every_ticks` while fewer than `cap` of its line live
(every body with the plant's blueprint prefix but the plant, pods in, split
pods and settled bodies out). The patch has no director: no research,
building, raids, seeds or spreading lichen, and it is never a faction. A
dead plant spawns nothing; survivors stay. The setup scripts only build
the camp and post the (DRAFT) messages; the old scattered eggs and the
troid spawn rules are gone.

The objective is the plant: `threat_blueprints` (the "threat cleared"
history line, `threat_name` "wild Mother Plant") are the mother and a hive
presence's bodies (`xeno_crew`, `troid_crew`, `hive_larva`, `hive_pod`),
since a presence on its home scenario's world builds by the chapter's
origin as one organism with the scenario's creatures (`home_scenarios`,
unchanged); the wild creatures it budded are mop-up. The `purge` quest
counts the two mother blueprints. A background (unloaded) level does not
step the patch. `TestWildPatchPlaced`, `TestWildPatchSpawnsToTheCap` and
`TestWildPatchLive` (a calm moon: no wild creature within 20 of the
landing and no one lost in 9,000 ticks) hold it.

**Names.** The hive is named openly (the hidden identity was dropped on
2026-11-27): "Hive" on the Star Map (`HIVE`), in alerts and Legends; bodies
carry their type's `name` (`bodyName`: the Hive Guard, the Mother Plant);
the tile reads "lichen"; what the launcher fires is a "seed"
(`mobility.payload_name`). The Factions tab lists a hive's units by type.

**The playable hive** (the doctrine's `interface` block): resources biomass,
brood and cap; the unit modal's `mature` section (`gui.SectionMature`,
filled by `MainState.unitExtras`) lists the unit's edges with their feed
(a locked one says what it needs) and a Mother Plant's spawn line; choosing
one arms `CursorModeMature`, and the click orders the pod; the cancel order
on a pod cancels it. The take-over switches are on the world's panel (the
take_over order) and the Hive Node's.

## Factions and doctrines

Since rival selection (rival_selection_plan.md) a faction is an
**instance** of a doctrine, not the doctrine itself. `Campaign.FactionTable`
holds a `Faction` row per instance (key, doctrine, name, badge, slot,
group, ordinal); `EnsureFactionTable` (at `NewWorldManager` and on load)
gives every faction the campaign holds a row, the player in group 1.
Keys are opaque: one faction of a doctrine keeps the doctrine's key (so the
count path is unchanged), a second is `<key>.2`. Every
lookup by a faction key goes through `Campaign.DoctrineOf` (or the game's
`doctrineOfFaction`). Per faction: the stance toward the player, techs, the
mothership and hoard, spread targets, the Star Map badge and tag, the
Factions tab block and Legends lines (a second of a kind is numbered,
"Hive 2"; an observer run names it by its instance name). **Groups**:
`Campaign.Hostile(a, b)` (same group friendly, else hostile) is what bodies
consult on a level (`components.HostileFactions`: the scripted AI's enemy
test, the guard and hunt rungs); a faction of the player's group is neutral
to the player and never turns; no faction spreads onto its own side's world
(`HeldBySide`). A second instance's bodies, eggs, young and structures carry
its key, never their blueprint's. A **doctrine view** (`<key>!rival`, from a
doctrine's `rival` block) is what a rival faction of the doctrine runs: the
colony's is the rival colony (see "The mirror colony"). New Expedition's
**rival boxes** pick each rival's doctrine (or Random, rolled from the seed)
and group (`GenOptions.Rivals`, `seedRivals`); without them the Rival
factions number seeds by `seed_from` as before (`seedFactions`).

## The player's doctrine

Phase C0: the player's settlement reads what it can build, research, craft
and crew from a doctrine, so a playable race is a doctrine entry plus a
title-screen choice (phase F). The game's is `colony` in
`data/factions.json`, which reproduces the game as it was before doctrines:

```json
"colony": {
  "name": "Colony", "singular": "colony", "playable": true, "seedable": false,
  "economy": "industry", "mobility": { "kind": "ship" },
  "settlement": {
    "crew": [ { "blueprint": "colonist", "share": 1.0 } ],
    "needs": true,
    "build_menu": [ { "id": "orders", "label": "Orders" }, { "id": "walls", "label": "Walls" }, ... ],
    "buildables": [ "hull_wall", "bunker_wall", ... ],
    "research": [ "basic_metallurgy", ... ],
    "units": [ "print_colonist", "hauler_robot", "excavator_robot", "security_robot", "construction_robot" ],
    "recipes": [ "refine_fuel", "medkit", ... ]
  }
}
```

| Key | Meaning |
|---|---|
| `playable` | the player's settlement can run this doctrine |
| `seedable` | false: the colony is never seeded as a rival |
| `mobility.kind` | `ship`: the campaign shape (`Doctrine.CampaignMode`, `ship` or `launcher`); declared, read in F |
| `economy` | `industry` (build, mine, craft, research); matches no location tag; declared |
| `settlement.crew` | the starting crew: blueprints and shares. `SeedShipCrew(n)` spawns `CrewBlueprints(n)`, `n` split by share with the remainder to the first entry |
| `settlement.needs` | the crew eats and sleeps; declared (the blueprints carry the `Needs` component), read in F |
| `settlement.build_menu` | the build menu's categories in order (`id`, `label`). Each lists the build.json entries whose `category` is its id and that are in `buildables`, by `order` then name. `orders` holds the cursor-mode orders, which stay in code |
| `settlement.buildables` | build.json keys the settlement may build |
| `settlement.research` | research.json keys in its tree; the research modal lists only these, and queuing another is refused |
| `settlement.units` | crafting recipes that make a unit (a printed colonist, a robot) |
| `settlement.recipes` | every other crafting recipe it may make; the crafting modals list a station's recipes that are in `units` or `recipes`, and queuing another is refused |

The lists name entries of the shared content files (build.json,
research.json, crafting_recipes.json), which keep their own schemas. **New
content must be added to the colony's lists** or it drops out of the
player's game; `TestColonyDoctrineCoversContent` fails until it is.

**Selection.** `campaign.PlayerDoctrine(c)` is the one place: the doctrine
of `Campaign.Player`, else `DefaultPlayerDoctrine` (`colony`, also with no
campaign). A new campaign's player presence takes `GenOptions.Doctrine`
(`""` is the colony). The hive has no `settlement` block yet.

**Readers** (`internal/game/player_doctrine.go`): `MainState.applyDoctrine`
hands the HUD the menu (`gui.SetBuildMenu`) when the GUI is built and when a
campaign is attached; `researchSnapshot` and `addResearchTask` use the tree;
the station click and `addCraftTask` use `units` and `recipes`. A recipe's
`requires_tech` is checked against the techs of whoever orders it: in a
campaign the player's live on the campaign record (`MainState.hasTech`),
a faction settlement's on its settlement (`orderCraft` takes the known-tech
func, as `orderResearch` does), and the bench checks again through
`workerai.KnowsTech`, wired to the campaign for player settlements;
`SeedShipCrew` and the non-campaign start use the crew; the unlock-all
debug option unlocks the tree.

**`deploy_on_craft`** (a crafting recipe flag, finding 4): the output is put
on the level at the station as a worker of the crafter's settlement instead
of into the crafter's bag. `print_colonist` sets it; the Robot Workbench's
robots do not (they go into the bag and deploy when put down).

## The director

Phase C1: `internal/director`. What the player's cursor is to colonists, the
director is to a settlement. Every `every_ticks` it reads its level and its
doctrine's `settlement.director` table and gives the orders a player would,
through the player's own order paths (`director.Orders`, implemented in
`internal/game/director_orders.go` with the cursor's functions:
`queueBuild`, `queueMine`, `queueRetrieve`, `addResearchTask`,
`addCraftTask` and the Cancel Task order). It never moves materials or makes
anything itself: workers fetch, haul and build as they do for the player, so
physical storage holds. Phase C1 runs it on the player's settlement only
(observer mode); a faction settlement is a doctrine with its own table.

```json
"director": {
  "every_ticks": 30, "max_open": 2, "radius": 10, "reach": 40,
  "max_mines": 2, "max_hauls": 3, "stuck_ticks": 3000,
  "dig_depth": 6, "dig_reach": 80,
  "priorities": [
    { "id": "food", "haul": "food" },
    { "id": "materials", "mine": { "metal_ore": 12, "crystal": 6 } },
    { "id": "shelter", "build": "bed", "per_colonist": 1 },
    { "id": "storage", "build": "storage_locker", "min": 1, "per_colonist": 0.5 },
    { "id": "workbench", "build": "basic_workbench", "min": 1 },
    { "id": "lab", "build": "research_lab", "min": 1 },
    { "id": "research", "research": true },
    { "id": "smelter", "build": "smelter", "min": 1, "after": "research_lab" },
    { "id": "smelt", "craft": "smelt_metal", "min": 12 },
    { "id": "dig", "dig": true },
    { "id": "parts", "craft": "make_machine_parts", "min": 2, "until": "gun_bench" },
    { "id": "defences", "build": "gun_bench", "min": 1 },
    { "id": "arms", "craft": "stun_baton", "per_colonist": 0.5 }
  ]
}
```

| Key | Meaning |
|---|---|
| `every_ticks` | ticks between plans |
| `max_open` | open orders that spend materials (build, research, craft) at once; the ladder's higher rungs take them first |
| `radius` | how far from the settlement centre it builds, and counts structures (and stations, the lab) as its own |
| `reach` | how far it looks for deposits, choppables and loose items, and how far its reachability flood runs |
| `max_mines`, `max_hauls` | open mining orders per resource, open haul orders |
| `stuck_ticks` | an order of its own with no progress (work done or materials delivered) for this long is cancelled and its site avoided |
| `dig_depth`, `dig_reach` | how many levels below the centre, and how far across, it digs for ore (phase C2; 0 depth: never) |
| `priorities` | the needs ladder, walked in order every plan; each rung is one of `build` (wanted `min + per_colonist × colonists` within `radius`, built or ordered), `research` (the next tech of the doctrine's tree that is unlocked, not known and within the cleverest colonist's Int; one at a time, at a research building within `radius`), `craft` (a recipe at its station within `radius`, until `min + per_colonist × colonists` of its output are stored or carried), `mine` (resource → stock wanted beyond what open orders need; the nearest deposit face or choppable that drops it (or drops what the settlement's `converts` turns into it), on the surface, else below down the settlement's stairs; a wild plant gets the forage order, anything else the mine order: materials stage 1, docs/developer/materials.md), `haul` (`food`, anything edible, or a blueprint: loose items brought into storage, nearest first; a deposit counts for what the settlement's `converts` makes of its ore, so the autonz' and the greys' `metal` want mines ore: materials stage 3), `dig` (see "The director digs"), `convert` (a floor tile: ConvertActions until `min + per_colonist × colonists` tiles within `radius` are it; see "ConvertAction"), and since phase D `hunt`, `raid` (see "Raids and hunts") and `grow` (see "The greyish"); any rung may name `after`, a blueprint it waits for to stand (materials stage 3: the colony's smelter after its lab), and `until`, a blueprint whose standing or ordered build ends it (materials stage 4: the colony's machine parts for its gun bench) |
| `max_hunts`, `hunt_ticks`, `hunt_reach` | the hunt rung's open orders, how long one may run, how far it hunts (phase D) |

**Rules.** A build, research or craft is ordered only when the stock and
carried materials not yet promised to open orders (their cost less what
has been delivered) cover its cost. Build sites are on a grid around the
centre (columns two apart, rows three apart, so a two-tall bed keeps a
walkway), nearest first, the seed picking where each ring starts; a site
needs every footprint tile open and empty, a reachable tile beside it to
work from, and must not cut anything reachable now off from the centre
(open builds count as walls). Reachable is a four-way flood from the
centre (or the colonist nearest it) through open ground, workers and doors
the colonists' faction may pass, within `reach`. Choices are
deterministic for a level, a tick and the seed (`campaign seed`, location
ID).

**What it cannot do yet.** It does not beam supplies, assign colonists,
equip, fight, dig rooms or build walls.

### The director digs

Phase C2: `internal/director/dig.go`. The opening maps have no ore on the
surface; their veins lie one to five levels down, 20 to 250 tiles from the
landing. A `mine` rung that wants a resource and finds no face for it
(short, or under twice its target) records it, and the `dig` rung goes
down for it, one order at a time:

1. **Target**: the nearest deposit yielding it below the centre, within
   `dig_reach` across and `dig_depth` down (a bounded search of the level:
   the ore a player would find by digging; the player's scanner overlay is
   not consulted).
2. **From** the reachable tile nearest that ore, deepest first, so a shaft
   already begun is carried on (everything is read from the level each
   plan, so a reloaded settlement picks up its own shaft). Below the
   surface, reachable is a flood down every Stairs Down in reach.
3. Above the ore's level, a **Stairs Down** (the player's build order): on
   the surface at that tile; below it on the next tile toward the ore,
   since one tile cannot hold an up and a down stair, so the shaft steps
   one tile across per level. A landing that would pave over ore is
   skipped.
4. On the ore's level, a **tunnel**: the next tile toward it Dug, or Mined
   when it is a deposit itself.

Once the ore is a face, the mine rung mines it like any other, and the
miner hauls each chunk to storage as it does for the player. The dig rung
sits after research: it waits (and the rungs below it with it) while a
structure a rung above ordered is still going up, so the lab and its first
research have first claim on the kit. The stairs a shaft still needs are
held back from the rungs below it; once a shaft is begun, they are held back
before the ladder, from every rung, so a second research cannot spend its
last stair. A z step without the right stair under foot now costs 10⁷ in the
path search (`internal/world/tile.go`): at 1,000, a worker idling on a
stair landing made the invalid drop beside the shaft look as cheap, the
search returned it, the path checks rejected it, and the shaft was
unreachable.

## Observer mode

Two things share the name; they differ in whether the player has a ship.

**An observer run** is a New Expedition started with `observerMode` on
(`data/config.local.json`, or a vmtest script header's `config`): the title
screen passes `GenOptions.Observer` and the campaign is saved with
`observer: true`, so the whole run is one (`NewWorldManager` sets the
game's `observerRun()` from it). With observer mode on, the title screen's
tutorial toggle starts off (a run has no ship to teach on, and
`StartNewExpedition` keeps a run tutorial-free whatever the toggle says). There is **no player ship**. The crew, hold
and fuel the player would have flown are the **expedition**: a
fleet-carried presence of the player's doctrine (`colony`), faction
`expedition`, `campaign.AddExpeditionFleet` (`internal/campaign/observer.go`),
starting at the Wreck Site with the start colonists, the normal hold as its
stockpile and the start fuel in its tanks. It is a mirror colony in all but
name: the expedition table (`expedition`, see below and [Ships](#ships))
decides where it goes and when it leaves, it lands, its colony is a faction
settlement (`expedition:<site>`) that the settlement director runs whenever
its planet is loaded, and Tier 1 steps it (grows, researches, refuels)
when nobody is looking. It leaves the Wreck Site on its first day (`launch`)
and may take the first-jump sites (they are kept for the player, and here
it is the player's). Its landing visits the site and reveals what holds it.
Its techs are its own presence's; `Campaign.Player` is left unused. A run
is lost when the expedition fleet is gone (`checkTotalWipe`). The Star Map
shows it as a fleet with the badge and tag `EXPEDITION` (the colony
doctrine's `expedition` morph), and the doctrine carries the Tier 1 fields
a fleet presence needs (the mirror's growth, capacity, camp stage and
research walk; `ship_speed` 3, the player's jump rate).

The player-ship surface is gone in a run, not disabled: the Star Map has
no Travel Here, Beam Down or Up, Scan or crew lists (the expedition's
panel stands there: where it is, crew, fuel, hold, why it last lifted off),
the dashboard has no To Ship or To Site, Escape does nothing there, and the
header reads `OBSERVER · Star Date · expedition on <site>, fuel <n>`. The
destination line gives the expedition's jump there. No popup is addressed
to a player who is not there: interceptions are only detected on the
player's jumps and incidents only on the player's colonists, and both keep
a guard that answers them silently in a run. The viewer is a free camera:
**View** on the Star Map opens any charted site's level (a fleet marker
sits on its planet: select the planet), the HUD shows `VIEWING <planet>`
and `OBSERVER`, the Dashboard button reads Star Map, and the whole level is
drawn (`RevealAll`, rendering only; a planet nobody is on would otherwise
be black under the fog of war). Viewing the expedition's planet opens on
its camp. See [Viewing](#viewing) below. The viewer is omniscient: every
presence, fleet and faction event is on the Star Map, in Legends and in the
Factions tab from day zero, a rule of the view alone (see "What the player
sees").

`observer off` in the console is refused in a run: taking over the
expedition mid-run is not supported in this pass (a todo).

**The inspector.** In observer mode (a run or the lock) a left click with
the default cursor on any entity, on the viewer's own level or a Viewed
planet, opens the read-only entity inspector (`entityInspector`,
`internal/game/entity_inspector.go`): a scrolling text modal with only a
Close button (Escape closes it too), refreshed every 30 ticks while open so
health and task stay live; the default cursor's hover hint says so
(`Inspect: <name>`, `Read: <name>` on a datapad, nothing on an empty tile;
`observerContext`), where a normal campaign's hints name the order a click
gives. `inspectEntity` reads and changes nothing. It
shows the name and blueprint, the tile, the faction (the creature's
doctrine key), its settlement or a container's owner, for a kin body its
unit (morph and type), print tier, the settlement that laid it, its
presence (id, faction, stage, bodies) and the upgrades that presence knows
for its type (the evolve entries, `typeUpgrades`; the same techs
`upgradedType` folds in), the description, then sections: Stats (health,
Str/Dex/Con/Int/Wis, AC with worn armour, attack dice and modifier,
initiative, work speed), Activity (AI state, role, current task and its
tile, behaviour key, hunger and exhaustion), Equipment and Carrying (worn
slots and bag), a container's Contents (items summed by blueprint, slots
used of capacity, accepted tags), a station's kind, power and repair state,
and a datapad's text. In a normal campaign the colonist, crafting,
research and storage modals keep their clicks, and the default cursor's
order branches (attack, harvest, retrieve, sleep, repair) are unchanged;
only a click that selected a body that acts (health and initiative) with no
other modal (a neutral creature, another faction's worker that is not an
attack target) now opens the inspector.

**Datapads.** A datapad (`DatapadComponent`) reads, in the inspector, the
words a colonist picking it up posts: `datapadReading` (its own clue text,
else its event's datapad account, `Campaign.DatapadText`, which renders
like `RevealDatapad` without marking the event known; and its quest's lead
from `Campaign.QuestDef`, without unlocking it); a station log console
lists every record `readStationLog` would read (`stationLogText`).
`collectDatapads` uses the same helper, so the two cannot drift. Reading in
the inspector reveals nothing: an observer run's Legends and quests are
untouched. In a normal campaign every datapad picked up (and every new
station-log record) is kept on `Campaign.DatapadsRead` (`datapads_read`:
star date, site, text; `RecordDatapad`), and the Legends tab's **Datapads
read** filter lists them word for word (the chronicle shows an event's
chronicle line, not a side's own account or a clue's words).

**The observer lock** is the same flag on a normal campaign (one loaded
with the flag set in the file), or the console's `observer on|off`, which
sets the loaded campaign's lock (`observerLock`, reset by every
`NewWorldManager`) and never the config flag: the flag alone seeds a new
observer run, so the console's lock cannot turn the next New Expedition into
one. The player keeps the ship, its popups and
the Star Map's pause; the lock only takes the ground:

- the settlement director runs the player's settlement on every planet,
  live or in the background (`MainState.stepDirector`), never on the ship;
- the cursor gives no orders: a click only selects; the order cursors, the
  dig and mine marquee, right-click cancel, rogue mode, the B-key beam-up and
  the crafting and research modals' requests do nothing;
- the HUD shows the `OBSERVER` marker and the whole level is drawn;
- the Star Map's View button appears (it would scout any planet for free
  in play, so only the lock and a run have it).

Under `go test` the local file is never read (`config.applyLocalOverrides`
checks `testing.Testing()`), so a developer's flag cannot change a test.
(Phase C1's lock also answered incidents Ignore and refused the Star Map
pause; v2 gives those back to the player.)

**The expedition table** (`expedition` in the colony doctrine;
`campaign.DoctrineExpedition`, `internal/campaign/doctrine_expedition.go`).
The decision logic lives on the campaign tier because fleets are stepped
there and `internal/director` imports the campaign, not the other way:
`Destination`, `Worth`, `SiteScore`, `EncounterAnswer`. A site's score is
the table's `score` weights (`tiers`, `tags`, `unvisited`, `presence` per
known presence, `colonized`, `reinforce`, `per_fuel` per unit of the jump)
plus a jitter from the fleet's seed that breaks ties the same way every
run. A site is worth a jump when the ship could found there (nobody of
ours there, a founding crew aboard, scoring at least `found_score`); the
jump must leave `fuel_reserve`. For a fleet (the expedition, a rival
mirror; `fleetView`, `fleetMove`, `refuelShip`, `DepartShip` in
`faction_ships_d.go`): the colony is the whole crew, so founding is the
landing and there is no second colony to reinforce; it **packs up** when
its crew is down to `pack_up_at`, **moves** past `stay_days` (the table's,
4) to a site scoring `fleet_move_margin` better than staying, and otherwise
keeps the old rhythm as the fallback: at `mobility.stay_days` (40) to the
table's best site (`stay`), or with none worth it to a free site the fuel
reaches (`fallback`). `Fleet.last_move` says which. A landed day off a
loaded site refuels from its stockpile's fuel and `fleet_refuel_per_day`,
up to `fleet_fuel` (a ship launched with more, the expedition's 400, is
not cut down). The table's `found_crew`, `reinforce_*`, `kit`,
`incident_fuel` and `encounter` fields are for a ship carrying more than
one colony and for the player's popups; no fleet uses them yet (there is
no fleet against fleet interception).

**Viewing.** <a id="viewing"></a> `WorldManager.ViewLocation`
(`internal/game/view.go`; docs/developer/background_simulation.md,
"Viewed planets"): a level not in memory is built or thawed as
`buildParked` does and kept loaded while viewed, ticking live; leaving it
(the Star Map, the ship, another planet: `EndView`) freezes it again unless
a colony worker of the player's is on it. An observer run has none, so a
viewed planet, the expedition's included, always goes back to Tier 1 when
left, as a rival's does. Enemy camps, hives, autonz hubs and grey saucers
on a viewed planet are materialised (by `buildParked`, after the fixtures)
and running as on any loaded level, and the camera opens on them
(`frameView`: the expedition's camp, else the largest presence's stamp,
else the landing; a planet's presences are often far from the plaza, and an
early build opened on empty ground, which looked like a missing hive).
`debug faction` and `debug rival` frame a viewed level as any other.
What a view leaves behind: the level is saved (`SaveFile`; the Star Map
then knows its size), its presences are `Materialized` with their stamps
standing on the saved level, and its `Visited` is put back as it was.
While viewed, Tier 1 skips it and refuses it as an egg target, and its
presences step by the live rule; once left, it steps exactly as a planet
never viewed (`TestViewedPlanetStepsAsBeforeOnceLeft`).

`MainState.settlementStats` measures the player's settlement (the vmtest
sidecar's `settlement_stats`); `rival` measures the faction settlement on a
viewed level, the expedition's included. The sidecar's `observer_run`,
`expedition` (`landed`, `site`, `to`, `crew`, `fuel`, `last_move`),
`viewing`, `loaded`, `location` and `view_label` show the run
(docs/developer/vmtest.md).

**The soaks.** `make soak` runs the observer soak, the expedition soak, the
autonz soak, the hive soak, the greyish soak and the race run soaks (the
hive run, the autonz run and, since phase F step 6, the grey run:
`TestGreyRunSoak`, `make soak-grey-run`, a grey run's crew beamed down on
the start system and left alone for forty days, a wiped crew failing;
`LP_SOAK=1`). Every soak runs its seeds as separate processes side by side
(`make soak-observer`, `make soak-expedition`, `make soak-autonz`, `make soak-hive`, `scripts/soak_par.sh`: the soaks share package globals,
so they cannot be parallel subtests): each process runs one seed
(`LP_SOAK_ONLY=observer:3`, `expedition:3`, `node:3`, `hub:3`, `hive:3`) and writes its row into
`LP_SOAK_ROWS`, and a join test (`TestObserverSoakJoin`, `TestExpeditionSoakJoin`, `TestAutonzSoakJoin`, `TestHiveSoakJoin`)
prints the table and applies the thresholds. `SOAKJOBS` (10) bounds the
processes; `AUTONZTICKS`, `HIVETICKS` and `HUBSEEDS` the runs.

**Two sizes** (day length plan, decision 9 as changed 2026-12-06). The
**quick** soaks (`make soak`, and `make soak-<doctrine>` for one) are about
a day of play each (a day is 18,000 ticks: observer and expedition 20,000
ticks, autonz and hive 30,000, greyish 22,500, the run soaks 30,000 live)
and run per change that touches simulation behaviour, by doctrine (the
table in `CLAUDE.md`). They check what shows within a day: first builds,
survival, no stalled director, the factions' conversion and gathering. The
**full** soaks (`make soak-full`, and `make soak-full-<doctrine>`, e.g.
`soak-full-hive-run`; `LP_SOAK_FULL=1`) cover the days a check needs (a
landing, a launch, a stay ending, nobody starving over days): observer and
expedition 108,000 ticks (six days), hive 90,000 (five), autonz 90,000
(five), greyish 144,000 (eight), the run soaks 90,000 live (five), then Tier
1 to day 150 as before. They run only before dev is merged to main, not to
merge a branch or a finished plan into dev; a failure found then may come
from any merge since the last full run, so its report says which tables
moved since that run. A check that only makes sense over days belongs to
the full set: the expedition soak's landing and its landed colony's
survival are checked only there (the quick one checks the fuel). A failing
soak of either size is explained from its table and never tuned without
the owner. Timings and every threshold are in the day length plan's "As
built (stages 1 to 4)". **Determinism.**
The same campaign seed plays the same way: `NewWorldManager` seeds the
global `math/rand` source the simulation draws from (sleep rolls, script
`rnd_int` and `find_open_tile`, GameMaster spawns, deposit richness, mlge
and ml-rogue-lib dice) from the campaign's seed and day (`seedSimRand`;
`go.mod`'s `godebug randseednop=0` makes `rand.Seed` work again). The other
source was mlge's stopped-task delay, five real seconds (`task.Stop`; the
scheduler skips a stopped task until then), so a headless run faster than
real time depended on CPU load: the director re-queues a task it takes a
worker off (`ReQueue`, no delay), and a worker's own stops go through
`workerai.StopTask`, which the soaks and `TestHiveSoakDeterministic` swap
for `ReQueue` (`deterministicTaskStops`). In the running game the delay is
on game time: `NewGame` gives mlge's task clock (`task.SetClock`) the game's
start plus 1/60 s per update, so a stopped task waits 300 updates every run;
the tests above do not run the game loop, so they keep `ReQueue`. The same
seed twice now gives the same row. The observer soak (`TestObserverSoak`) is
the lock on a normal campaign: ten New Expeditions (seeds 1 to 10), each
landing four colonists and an opening kit of 30 metal and 15 crystal on its
start system, the settlement director running them headless for 20,000
ticks (stepped as `Update` does; 108,000 in the full set). It fails when more than two seeds miss a
milestone (a director bed built by tick 5,000, a storage container by
8,000, a research order by 15,000) or end with fewer than three alive. The
expedition soak (`TestExpeditionSoak`, `expedition_soak_test.go`) is ten
observer runs at Rival factions 2 (the hive and a mirror, whose ship flies
by the same table): the world steps as the dashboard does until the
expedition lands, then the viewer opens its planet and it steps live, the
settlement director running the expedition's colony, for the rest of the
run (20,000 ticks, 108,000 in the full set). It fails when any jump leaves
the fuel under the reserve, and, in the full set only (the landing is on
day 4), when more than two seeds never land or end with fewer than three
of the expedition alive; its table has the mirror ships' lift-offs by reason
(`mir t/s/f`). `make soak SOAKSEEDS=3 SOAKTICKS=6000` for a shorter run;
`LP_SOAK_DEBUG=1` logs more. `LP_EXPEDITION_DAYS=100 go test
./internal/game -run TestObserverRunLog -v` prints the expedition's moves
on seed 777 (`LP_EXPEDITION_SEED`, `LP_EXPEDITION_FACTIONS`). The numbers
are in the plan's "Phase C1 as built" and "Observer mode v2 as built".

## Playable races

Phase F ([playable_races_plan.md](../brainstorm/playable_races_plan.md)).
The New Expedition screen's **Race** row offers the `playable` doctrines (the
colony first, the default; `campaign.PlayableDoctrines`), with the doctrine's
`race.blurb` under it. The choice is `GenOptions.Doctrine`; an observer run
is always the colony's. `Doctrine.CampaignMode()` is `ship` (the colony, the
fleet doctrines) or `spread` (`mobility.kind` `launcher` or `signal`: the
hive, the autonz). `Campaign.SpreadRun()` (never in an observer run) makes
the run a **race run**; the game reads it once (`spreadRun()`, set by
`NewWorldManager`).

**A race run has no ship.** `shiplessRun()` (an observer run or a race run)
gates the ship surface exactly as observer v2 did: no ship crew, hold, fuel,
Travel, Beam, Scan, crew lists, To Ship or To Site, incidents or
interceptions; no tutorial and no quests (they pay fuel into a hold there is
not). The player's people are **presences of faction `player`**
(`campaign.PlayerFaction`) running the race's doctrine, planet-carried like
a rival hive's: `Campaign.AddPlayerBrood` puts the first on the start
system from the doctrine's `race.start` (stage, units by type, stockpile: since
the hive rework a Mother Plant, four Viners and two Crawlers), Known, the start system Visited, `Diplomacy["player"]`
neutral, `Campaign.Player.Faction` `player`. From there everything is the
rival machinery: Tier 1 grows, researches and launches the frozen ones;
materialise, the settlement director, the Mother Plant's spawning, pods, bloom, the live launch and
reconcile run the loaded ones; an egg lands as a new `player` presence
(`landFleet` keeps the fleet's faction and doctrine; `newPresence` now takes
both) and is Known.

**The faction key is not the doctrine key.** `factionDoctrines`
(`internal/game/faction_hive.go`, set from the campaign by
`setFactionDoctrines`) maps `player` to the race and `expedition` to the
colony; `doctrineOfFaction` / `doctrineOfSettlement` resolve a faction or a
settlement name (`player:<loc>`) to its doctrine for `settlementBlock` (diet,
kill drops), unit types at spawn (`doctrineType`) and resin speed
(`bodyDoctrine`). `syncFactionHostility` skips only the player's faction
key, so a rival hive is still marked hostile to a hive player.

**View is the camera; your world gives you the cursor.** The Star Map's View
(`viewing()`: observer mode or a race run) opens a world the player holds
(`Campaign.HoldsSite`); others are refused in a race run. A race run opens
viewing the brood. After a level's presences materialise
(`buildParked`), `bindPlayerSettlement` points `MainState.MainSettlement` at
the player's presence's settlement (`player:<loc>`), so `colonyName()` is that
settlement and every order path, the crew panel (`PlanetColonists` reads the
viewed world in a race run), the keep-loaded rule and lore recording see the
brood. `ordersHere()` is the cursor's gate (never in observer mode; in a race
run only on a bound world). Techs in a race run are each presence's own
(`campaignTechs()` is false: `knownTechs`, `hasTech` and `unlockTech` read
the bound settlement, and a finished evolve retypes the living). The
settlement director keeps running every rung (**assist**): the player's
orders go into the same queue.

**The player spreads; the director never does** (the owner, 2026-11-12). A
race run's launcher or signal fires only at the world the player aimed it at
(`FactionPresence.LaunchTarget`; `campaign.aimed`), on a loaded world and in
Tier 1 alike; unaimed it holds fire, and a shot spends the aim. The director
still walks a ready shot to the Spire or Core toward that aim (the launch
group, which the player can take over and load by hand). **Leaving a world
hands it back:** `WorldManager.handBack` releases every group taken over
there when the viewer leaves it (`EndView`, or View of another world); the
aim stays.

**The end** (`WorldManager.checkSpreadEnd`, once a star-date day in
`TickBackground`; `Campaign.SpreadOutcome`): **lost** when no presence of the
player's (a dormant one counts) and no egg or signal of it in flight is left
anywhere, frozen worlds included; holding awake presences on
`race.milestone.sites` systems at once (the hive: 6) is a milestone, not a
win (there is none). The end screen takes the race's `loss` title and text
(draft) and is shown by whichever state
is up (`takeEnd`). `checkTotalWipe` leaves a race run alone.

The Star Map in a race run tags held worlds `[yours]` and shows **Your
worlds** (each with its stage and population, dormant ones with their wake
day, eggs in flight) where the ship's crew lists stand; the dashboard header
reads `Star Date: n      Your worlds: k / 6`.

**The world from a race's side** (step 4). Seeding (`seedRaceFactions`):
the rival colony first, so the humans exist from Rival factions 1; the
player's own doctrine left out of the bag; the rest by `seed_from`, the cycle
repeating; a colony run's seeding is untouched. Contact (`RaceContact`): a
neutral faction turns hostile everywhere when its ship lands on a world the
player holds (`LandShip`) or when a body of the player's comes within 8 tiles
of one of its workers on a loaded world (`WorldManager.raceContacts`, every
30 ticks: a worker passing a camp is there for moments); the hostility marks
are synced and its people take their hostile stance. Wild xenos
are strangers to a player hive (their faction `hive`, the brood's `player`):
they hunt its Viners and its guards fight them. The fog: a world at its
launcher or signal stage charts every site within its reach once a day
(`ChartRaceReach`, `InRaceReach`); View opens a held world, or one in reach,
which it sees as a ship in orbit would (its presences revealed, the whole
level drawn: none of the player's bodies is there to light it). The
player's own bodies carry their types' names (`doctrineType`, for any
doctrine), its Star Map tag is `YOUR <stage> <pop>` and its row
`[yours]`, its Factions block `Your Hive` with units by type, the HUD names
its faction "yours", and its `faction_*` Legends lines name the hive. Its
units' deaths are counted, not named: a world losing five or more in a day
records one `brood_losses` event (draft).

**The autonz run** (step 5) is the same machinery over the signal: the
autonz' `race` block (a node start: four wire placers, two enforcers, 12
metal, 6 crystal; metal ore until materials stage 3), its interface (metal, crystal, ferrite
and the conversion share; Lay Wire and **Deploy Relay**, the `deploy` order:
the nearest idle unit whose type deploys walks to the clicked wired tile and
folds into its structure, `MainState.deployAt`; Assimilation; a unit modal
without needs; the crew grouped by type and tier), its rung groups, and the
Signal Core's panel (the signal's readiness, the worlds in reach, Transmit
here, the group toggles). A signal founds a **dormant** node of the
player's: Known, shown with its wake day on the Star Map's Your worlds, alive
for the loss, not a world held toward the win until it wakes. The title
screen's races are ordered by `race.order` (the hive 1, the autonz 2).

**The greys, a ship race** (step 6). Greyish is `playable` but a `fleet`
doctrine, so its run is a **ship run**, not a race run: the ordinary ship,
Travel, Beam and quests (and no automatic win). What differs:

- **Faction.** Any race's player presence takes the key `player`
  (`NewPlayerPresence`; the colony keeps `colony`), so rival greys stay
  hostile. `systems.PlayerFaction` (`playerPeopleFaction`: the player's key
  in a ship run, `colony` in a race or observer run) is admitted by every
  door owned `colony` (the ship's, a station frame's, a scenario's airlock)
  and unlocks keyed doors; setup scripts' `colonist_faction` reads it. A
  printed unit takes its crafter's faction, so the player's prints are the
  player's.
- **Crew and hold.** `Doctrine.ShipStart` (a ship race's `race.start`):
  `units` the crew by type (`seedRaceCrew`: typed, faction `player`),
  `gear` each type's kit, `aboard` the structures stood by the hull centre
  (the vat and console), `stockpile` the hold; a crew without needs gets
  no rations. The tutorial is the colony's only.
- **Ship-only structures.** A buildable's `ship_only` refuses the player's
  build order off the ship (`MainState.aboardShip`): the vat, console and
  array. Rival directors are unaffected.
- **Linked lockers.** When the player's doctrine keeps a storage pocket,
  `pocketOwner` counts the player's own settlement names
  (`playerPocketOwner`: the base, `<base> Ship`, `<base> @ <world>`): one
  pocket aboard and one per world, relinked every 30 ticks
  (`linkPlayerPockets`) and before a beam (`relinkPlayerPockets`), joined
  by the beam. The inspector lists the whole pocket and offers no beam from
  another owner's pocket door; the global inventory's tiers are open from
  the start.
- **The saucer.** The settlement block's `ship` block (`DoctrineShip`:
  `layout` `grid`, the default, or `saucer`; `saucer.start` radius and
  decks, `rings`, `decks`, `floor`, `wall`) picks the ship level
  (`buildShipLevelFor`; `ship.BuildSaucerLevel` carves a `world.RoundRoom`
  round `ship.HullCenter`). **Expand Hull** (click a deck) and **Add Deck**
  (`internal/game/race_hull.go`) grow it by ordinary orders in phases kept
  in the ship level's flags (`hull_r:<z>`, `hull_decks`, `hull_job`):
  breach, floor (only the reachable frontier is ordered), open (the old rim
  dug out), rim (the outline's stepped corners, reachable only from the
  outline beside them) and wall; a deck is stairs, floor, rim, wall. A
  ring or deck may need a tech (`requires_tech`; the greys' lattice and
  spine, whose `develop.hull` keeps rival directors off them). The
  research modal's Hull section is `MainState.hullLines`.

Station clicks check the owner (`stationOwner`, `internal/game/station_owner.go`):
a station's owner is the settlement its Kin names (a larva), else the
faction settlement whose director radius covers it; a click on a foreign one
opens the inspector, never the player's crafting or research modal. The
GameMaster's `hostile_max` count and `checkThreatCleared` skip the player's
own bodies (`ownedBySettlement`).

### The interface block

Phase F step 2 (the owner's direction: the interface adapts to a faction
through data, by a middle path, not a layout engine). A playable doctrine's
`settlement.interface` says what the player's HUD and modals show; every list
and label a race needs is here, and Go holds only a fixed set of **kinds**
each field picks from. An absent block, or field, is the colony's interface
as it was; the colony declares its own anyway, as documentation. Code:
`internal/campaign/doctrine_interface.go` (the schema),
`internal/gui/interface.go` (the HUD's spec, section kinds, order registry),
`internal/game/interface_doctrine.go` (the spec from the doctrine, resource
sources, type lines, crew grouping, validation),
`internal/game/structure_panel.go` (panels).

```json
"interface": {
  "resources": [ { "id": "biomass", "source": "storage" }, { "id": "brood", "source": "brood" }, { "id": "cap", "source": "cap" } ],
  "unit_label": "Brood", "units_label": "Brood",
  "research_label": "Evolve",
  "orders": [ { "id": "default" }, { "id": "mine", "label": "Forage" }, { "id": "convert", "label": "Lay Resin", "description": "..." } ],
  "unit_modal": [ "identity", "type_tier", "stats", "needs", "task_filters", "inventory" ],
  "crew_group": "type",
  "panels": { "egg_launcher": { "title": "...", "rows": [ { "kind": "readiness", "source": "launcher" }, ... ] } },
  "groups": [ { "id": "breeding", "label": "Breeding" }, ... ]
}
```

| Key | Meaning | Kinds (registry) |
|---|---|---|
| `resources` | the HUD resource bar's slots, in order; `id` names the slot | `source`: `storage` (the ID as a blueprint in storage), `food` (edible items), `larvae` (the player's larvae on the level; no doctrine uses it since the hive rework), `brood` and `cap` (the player's hive's bodies on the level and its spawn cap), `conversion` (the converted share of the patch, percent); none: the colony's rule (food by edibles, the rest by blueprint). A race run counts only its own settlement's storage; the colony counts every storage on the level, as it did |
| `unit_label`, `units_label` | one of the player's people (the unit modal's title, a fallback name), many (the population tab, the hover hints: "Send brood to this location.") | words, draft |
| `research_label` | the research modal's title | words, draft |
| `orders` | the build menu's Orders category, in order; `label` and `description` override the defaults | `default`, `dig`, `mine`, `store`, `drop`, `cancel`, `attack`, `sleep`, `convert` (lays the doctrine's `conversion.tile` where clicked: the order is open to a doctrine with one, so the colony's stays gated on `terraforming`), `deploy` (the nearest idle unit whose type deploys folds into its structure there), `post` (the nearest idle unit with one of the entry's `roles` walks to the tile and holds it: the player's guard post), `take_over` (no cursor mode: opens the `world_panel`) |
| `unit_modal` | the unit modal's sections; the crew panel's detail follows `needs`, `stats` and `equipment` too | `identity` (name, Take Control), `type_tier` (the type's name and print tier), `stats`, `needs` (an exhaustion limit out of reach is not drawn), `equipment` (the six slots and the storage column), `task_filters`, `inventory` (Carrying and Pickup) |
| `crew_group` | the crew panel's grouping key; a race run's crew panel lists every loaded world's bodies and a row per frozen world | `""` (none: the colony), `type`, `type_tier` |
| `panels` | a structure blueprint's panel (step 3): a click on one of the player's opens it | row `kind`: `readiness`, `target_list`, `action`, `text`, `group_toggles` (one toggle per group), `world_toggle` (one switch taking every group over: "I run this world"); `source`: `launcher`, `signal` (readiness), `launch_targets`, `signal_targets` (target_list); `action`: `launch_at`, `transmit_to`, `load_launcher` (the shot of the player's units, the launch rung's roles first, walks to hold round the structure: the launch rung's walk by hand) |
| `world_panel` | the world's own panel, tied to no structure: the `take_over` order opens it on any world the player gives orders on, so the take-over switches do not depend on a structure standing (an autonz node has no Signal Core and its fabricator is a crafting station; the hive rework took the Brood Heart away). The hive and the autonz declare one: `world_toggle`, a `text` row and `group_toggles` | the `panels` row kinds, less `load_launcher` (it acts on the panel's structure); `take_over` without a `world_panel` is refused |
| `hidden_research` | research entries of the doctrine's shared tree the player's research screen leaves out: they act only for a rival (the greys' Tractor Lock, Cloak, Mothership Bulwark and Armory Module); rival walks keep them | ids in the settlement's `research` |
| `groups` | the director's rung groups the player may take over (step 3); rungs carry `group`, and every rung of a playable race has one, so the player can take the director's place entirely | ids and labels |

**Validation.** `validateInterfaces` (run by `ValidateData` at start-up and
by `TestInterfaceBlocksValidate`) refuses an unknown section kind, order,
resource source, crew group, panel row kind, source or action, naming the
doctrine. **Adding a kind**: add it to its registry (`gui.UnitModalSections`
and `ShowUnitModal`; `orderRegistry` and a cursor mode; `resourceSources` and
`resourceValues`; `crewGroups` and `crewGroupKey`; `panelRowKinds`,
`panelSources`, `panelActions` and the panel's drawing), then any doctrine may
name it. A fourth doctrine reusing existing kinds needs no Go:
`TestFourthDoctrineUnitModal` loads a made-up one and checks its modal,
titles and orders.

## Faction settlements

Phase C2: `internal/game/faction_settlement.go`. A presence whose doctrine
has a `settlement` block (the mirror colony now; greyish and autonz later)
is not a swarm but a rival landing party. `materialiseFactions` builds it
(`materialiseSettlement`) before the creature presences:

- **Camp**, once: at the presence's centre (`presenceCentre`, the hive's
  rule: outside the landing's keep-out, saved as an origin flag), a bunker
  room the size of the doctrine's first stage (at least 9×7), an airlock on
  its south wall owned by the faction with the ground outside it cleared, a
  storage locker owned by the settlement and a workbench.
- **Settlement** `"<faction>:<locID>"` (finding 5) in
  `settlement.Settlements`, centred on the camp, holding the presence's
  techs; a thawed save restores it instead (`locationSettlements` saves
  every `*:<locID>` settlement with the location, `Freeze` drops them).
- **Workers** topped up or culled to `population`: the doctrine's crew
  blueprints (`CrewBlueprints`), with `Worker` and the faction settlement,
  `Description.Faction` set to the faction. `IsColonyWorker` compares the
  settlement name, so they are never the player's: not in the crew list,
  the loss check, the beam lists or the keep-loaded rule.
- **Stockpile** into the camp's locker on the first build (materials as one
  stack, other items one each).
- **Director**: `MainState.stepFactionDirectors` (live and background
  ticks) runs one `director.Director` per faction settlement on the level,
  the doctrine's table at the settlement's centre with its own techs and
  queue, through `settlementOrders`: the player's order paths, now
  functions of a settlement and level (`internal/game/settlement_orders.go`;
  the cursor's `queue*` wrappers call the same ones). Its workers pick tasks
  from their own settlement through the unchanged `WorkerSystem`; a finished
  research unlocks on their settlement (`ResearchDoneEvent.Settlement`), not
  the player's. Their task chatter stays out of the player's log.

**Reconcile** (`reconcileSettlement`, every `writeLocation`): living
workers into `population`, `storage.Summarize` over the settlement into
`stockpile`, its techs into `known_techs`; a fleet-carried presence is
written onto its fleet. No workers left is a wipe, as for the hive.

## The mirror colony

Since rival selection step 2 (rival_selection_plan.md) the rival colony is
not a doctrine of its own: it is the colony doctrine's **rival view**
(`colony!rival`, derived by the loader from the colony's `rival` block: its
name, badge, fleet mobility, ore economy, kit and seeding), and a
count-seeded campaign keys it `mirror` (the view's legacy key, which also
keeps its seeding order; `FactionData.Resolve` reads a rival pick or a
debug command's `mirror` as the view). What
follows describes it as it was built, as the `mirror` doctrine.

Phase C2. Doctrine `mirror` ("Rival Colony"): `settlement_from: "colony"`
(the colony's crew, build menu, research and director ladder, copied on
load), `mobility.kind` `fleet`, `diplomacy` `neutral`, a `kit` (30 metal,
15 crystal, 12 rations), `seed_from` 2 (seeding draws it only when the New
Expedition count is at least 2, so Rival factions 1 is still one hive: it
takes one of the first slots, whose hive draw is still made with its site
and presence number kept back, and picks its own site from a stream of its
own, so every later hive lands, and is seeded, where it was before), and
a short abstract research walk. It has no morphs: a rival colony is openly a
colony, so player-facing text names it as itself.

**The ship** (`internal/campaign/faction_ship.go`). A fleet faction's
presence rides a `Fleet` of kind `ship`, landed (`landed_id`,
`landed_day`) or flying (the egg's from/to/days and `Pos`). Seeding puts it
landed on its site with the kit in its hold. Once a star-date day, a landed
ship off a loaded site grows toward the site's capacity and researches; once
`stay_days` (40) have passed it lifts off for a free site (no presence, no
other ship, a site a presence may be on, not loaded) within `base_range`
(40) at `ship_speed` (4 a day), taking everyone and the hold; its camp
stays on the level. It lands on arrival (built fresh there when that level
is next built) and waits in orbit while its target is loaded. A loaded
site's ship is simulated by the level and reconciled onto the fleet. The
plan's `Location.FleetIDs` is not stored: `Campaign.LandedFleets(loc)`
derives it.

**Every ship in the one list** (multiple_ships_plan.md, "As built (every
ship in the one list)"). A ship fleet is an entry of `Campaign.Ships`: its
`ID` is the fleet's (`fl<n>`, kept so every reference and the seeds drawn
from the number hold), `Owner` the presence's faction (never the player's;
an observer run's expedition is "expedition"), `Make` its class (the tier's
name, "mothership", "saucer"; `RefreshShipMake` where a tier rises), and
`Fleet` its presence and day-based flight. Its place is derived from the
flight (`ShipPlace`: held, landed, arrived, none under way). Make a ship
with `AddFleet` (which routes a ship to the list and an egg to `Fleets`),
find one with `FleetByID`, `FactionShips()` (the ships' fleets, in fleet
order), `ShipOfFleet`; drop one with `RemoveFleet`. The daily step walks
`Flights()`; what reads the player's ships asks by owner (`ShipsOf`,
`ShipAt(OwnerPlayer, …)`), so a rival's ship never counts as the
player's.

**Diplomacy.** `Campaign.Diplomacy` records stances that changed from a
doctrine's starting one (`Campaign.Stance`: the record, else the doctrine's
`diplomacy`, else hostile). The mirror is neutral until the player beams a
colonist down onto a site it holds (`WorldManager.contactFactions` from
`BeamDown`): then it is hostile, everywhere, at once; a `faction_hostile`
Legends event and an alert record it.

**What the player sees.** From orbit (or a scanner sweep, or in the ship
scanner's range) the ship is known: the Star Map draws it as a dart in the
doctrine's colour, beside the site it holds or flying with a dashed line to
its target; the info panel tags a site it holds `RIVAL COLONY · NEUTRAL` /
`· HOSTILE` and a target `RIVAL COLONY SHIP INBOUND · N DAYS`; the
Destinations row notes `[rival colony]`. Legends: `faction_landed`,
`faction_departed`, `faction_hostile`. On the ground: the camp, four
colonists in the player's own sprites, beds and lockers going up.

## Hostility

Phase C2, finding 3 (`internal/components/hostility.go`,
`internal/game/faction_hostility.go`). A faction's stance marks it for the
player's colonists (`components.SetFactionHostile`, synced from the
campaign when a world manager starts and when a stance changes): a living
worker of a hostile faction is an attack target (`IsAttackTarget`: orders,
bump attacks, a colonist meeting one on a tile); a neutral one's are left
alone, and a colonist never picks another settlement's worker up off a
tile. Spawned faction workers defend themselves (`SelfDefend`). A
doctrine's scripted unit (a guard; none spawn yet) has its `hostility` var
seeded before its first turn: the doctrine's `aggression` when hostile, 1
(below every hunting threshold of the humanoid script) when neutral, so the
script does not roll its own. Scenario and hive creatures keep their own
rules. There are no player turrets in the game to update.

## ConvertAction

Phase C2. The conversion economy's primitive: `task_requests.ConvertAction`
with a `ConvertRequest` (tile, shared progress, 8 ticks), worked by
`workerai.handleConvertTask` (stand on or beside the tile, lay the floor;
a tile already converted or with no floor finishes at once) and saved with
the queue. Directors order it through a `convert` rung (no doctrine has one
yet; the autonz will, phase E). A doctrine's `conversion` block (`tile`,
`radius`) makes a presence's `conversion` share a biome patch:
`generation.ApplyConversion` brings the convertible ground within the radius
up to that share, laying the shortfall nearest the centre first, ties by a
hash of the presence seed and the tile (deterministic, idempotent, only
adds), when the presence materialises. Ground already converted anywhere in
the radius counts (a live director lays by reach from its converter nodes,
not nearest first), so a freeze and thaw never ratchets the share up; `ConversionShare` reads it back on reconcile. The
player's order path (`queueConvert`) is refused until the settlement knows
`terraforming` (`ConvertTech`), which no research entry gives yet: the plan's
open question answered as "gated behind research", with no player content.

## Raids and hunts

Phase D (`internal/director/raid.go`, `grow.go`). Two rungs close C2's
gaps: a hostile rival now fights, and every settlement feeds itself.

**Raid** (`{ "id": "raid", "raid": { ... } }`, last in the colony ladder,
so the mirror has it; the greyish too). Only when the site is hostile
(`Site.Hostile`, the faction's stance) and has the player's colony on the
level (`Site.Enemy`); neutral settlements and the player's own never raid.

| Key | Meaning |
|---|---|
| `fighters` | armed workers wanted, at aggression 5; the threshold is `ceil(fighters × 5 / aggression)`, at least 1 (aggression 8 raids with fewer, 2 waits for more) |
| `party` | at most this many sent (never more than the fighters) |
| `home` | workers left at the camp (at least 1) |
| `cooldown_ticks` | between raids at aggression 5, scaled the same way |
| `max_ticks` | a raid out this long is called home (its attack orders end) |
| `reach` | how far from the centre it looks for a target (400: camps are far from the landing) |
| `unarmed` | every worker counts as a fighter (the greyish); else only workers holding a weapon, and stored weapons are equipped first (`Orders.Equip`) |
| `roles` | only crew of these roles fight (the greyish: `soldier`) |

The target is the player's colonist nearest the camp, else a storage
container of the player's that can be hit. Party members are set on it
directly (`Orders.Send`, `orderSend`: the worker drops its task): the task
queue hands out the nearest work and a raid is never near. On the level in
orbit an alert names the raiders (`Doctrine.RaidAlert`). Mirror numbers:
two stun batons (its arms rung) arm two crew, a party of two or three walks
the ~280 tiles from the camp to the landing in about 3,700 ticks.

**Hunt** (`{ "id": "hunt", "hunt": "food", "min": 2, "per_colonist": 1,
"hunger": 30 }`, second in the colony ladder). Once the hungriest
colonist's hunger reaches `hunger` (the opening's builds come first), while
food items stored and carried (plus one per open hunt) are under the want:
attack orders on the nearest creatures whose drops are food (critters drop
protein bars), up to `max_hunts` (2), within `hunt_reach` (90; game
wanders, so beyond the reachability flood a hunt simply runs), each called
off after `hunt_ticks` (1,500). And the doctrine's food recipe: any recipe
in its units or recipes whose output is food, at its station, when the
stock covers it, its inputs chopped or mined first. The colony's is the new
`protein_press` (2 biomass into a protein bar at the workbench), which the
player can craft too. The haul rung brings the drops home.

**Never their own** (materials stage 1's hive run soak). The hunt rung's
kill-drop prey and the guard rung's hostile (`hostileNear`) both skip
anything the site owns (`Site.Owns`): a worker of its settlement, a body or
structure whose Kin names its settlement (a structure its workers built)
or its presence (`Site.Presence`, one materialise placed), or one of its
stores. The faction test alone let a player's hive in a hive run hunt and
guard against its own Seed Spire: the player's settlement is
`player:<loc>` and its bodies are faction `player`, while a spire keeps its
blueprint's faction, `hive`. The rule is by settlement, not faction name,
so it is the same for every race a player runs and for rivals, and a
second hive (which shares the blueprint faction) is still another
settlement's.

Fixes made on the way: a rival's kill or chop drops into the rival's bag
(the killer search took only the player's workers); the director's chop
search looks at static flora (trees); and a path the level's greedy A*
drove through a wall (its squared-distance heuristic outweighs a wall's
5,000 cost over a long walk, so a raid party stood at its camp wall) is
searched again with a step cost of 1 and a Manhattan heuristic
(`internal/path`, `crossesSolid`, `steadyGraph`).

## Ships

Phase D (`internal/campaign/faction_ships_d.go`, `faction_ship.go`;
`internal/game/faction_ship_live.go`). A ship fleet carries its presence
(crew, hold as `stockpile`, techs) and `ship_tier`; a doctrine's `ships`
block (none for the mirror):

| Key | Meaning |
|---|---|
| `marker` | the Star Map marker: `dart` (default) or `saucer` |
| `tiers` | in order: `name`, `crew` (the crew cap; growth stops there, on the level the grow rung prints to it), `cost` (what the mothership spends to raise a ship to it) |
| `hold_target` | a landed ship whose hold reaches this many units lifts off for the mothership |
| `yield` | a landed ship's abstract digging per crew member a day, by site tag (`base`: every site), fractions carried in `yield_frac` |
| `mothership` | `crew`, `ship_cost` (a new tier-0 ship), `max_ships` |

**The rhythm** (Tier 1, `stepShip`): a landed ship off a loaded site grows
to its site's capacity under its crew cap, digs into its hold, researches
(the first entry of its walk it does not know, as planet presences do: the
live colony's techs are merged in on reconcile in any order),
and leaves (`ShipLeaving`) when its stay is over or its hold is full
(`DepartShip`): a full ship flies to its mothership (`returning`) and docks
(`dock`: hold and techs into the mothership's, the mothership's techs back,
the next tier bought from the hoard when it covers it, `faction_upgraded`;
then out again from there to a free site in range: `setOut`, which only
puts it in flight, since leaving the mothership's orbit is no landing and
leaves no ruin or `faction_departed` there), else to a free site in
range (no presence, no other ship, not the mothership's site, not loaded).
A mothership (`stepMothership`) orders a new ship when its hoard covers
`ship_cost` and it has fewer than `max_ships`; ships ordered in a day are
built after the day's fleet pass (`buildShip`), and fleets step in place.

**Live** (`WorldManager.stepLiveShips`, once a star-date day with the live
launcher rule). A ship bound for a loaded site no longer waits in orbit:
it lands (`LandShip`, `faction_landed`), its camp and crew are built onto
the level at once (`materialiseSettlement`) and it is seen when the site is
in orbit, with an alert ("A grey ship has come down on Ember Pit."). A
landed ship on a loaded level has its record brought up to date from the
level each day (`liveHold`: crew, hold, techs), and when it is done it
lifts off live: the record reconciled first, then `DepartShip`, and only
once it is going `liftOffLive` (crew aboard, storage emptied, orders
dropped, the settlement gone; `faction_departed`, an alert), leaving its
camp as a ruin (see "Ruins"). With nowhere to go (no free site, no fuel) it
stays exactly as it is: nothing is taken off the level. A landed ship whose whole crew dies on its loaded level is wiped at
once (phase E, `wipeShipLive` and `Campaign.WipeShip`): `faction_wiped` in
Legends, the fleet gone, its settlement and director dropped, its camp left
standing as it is, an alert on the planet in orbit.

**Flown by a table** (observer mode v2). A fleet doctrine with an
expedition table (its own `expedition`, or `expedition_from`: the mirror
flies the colony's) asks the table where to go and when to leave, with
`fuel` on its presence (`fleet_fuel` at launch, a jump costing its
distance, as the player's): see "The expedition table" under
[Observer mode](#observer-mode). An observer run's expedition is such a
fleet of the colony doctrine itself. The same rules run live
(`ShipLeaving`, `DepartShip`). The greyish have no table and fly exactly
as before. A table-flown ship from a save before v2 (no fuel, no
`last_move`) is given a full tank on its first look at the table.

## The greyish

**Metal (materials stage 3).** The greys' costs, stock, ship tiers, yields,
beam stock and floor and print costs are kept in `metal`; their `converts`
takes the metal ore they mine (and carry) in as metal, unit for unit, a
stopgap like stage 2's fibre and resin until their own chains (stage 5).
See `docs/developer/materials.md`, "Stage 3".

Phase D, rebuilt in Phase E4 as the high-tech, expensive settlement faction
(docs/brainstorm/greyish_plan.md and its "As built"). Doctrine `greyish`
("Greyish"; players meet them as Greys, morph `grey`): `seedable` from the
third rival faction (`seed_from: 3`), `diplomacy` hostile, `mobility.kind`
fleet (range 50, speed 5, a 30-day stay), economy `ore`, a kit of 12 metal
and 6 crystal, aggression 6, and:

- **Ships**: tiers scout (crew 3), freighter (5; 40 metal, 15 crystal),
  warship (8; 90 metal, 40 crystal); `hold_target` 30; yields by tag;
  a mothership of crew 10 over its landfall system, a new ship for 60 metal and
  20 crystal, three at most. Each tier lists its `modules` (below). The
  mothership keeps a beam stock apart from its hoard (`mothership.beam`):
  once a day a grey camp on a loaded level is topped up to the beam floor
  from it, then from the hoard (Tier 1 never beams); it carries metal,
  crystal and a little plastic. Beamed stock the camp
  has not spent does not count toward the hold target
  (`Fleet.HoldForHome`).
- **Types** (`types`, E2's mechanism; `Broods()` is false for them because
  their types name no morph, `ShipSettles()` true): worker (`greyish_crew`,
  mine dig haul build craft, `dig` 4 and `bore` 4: it tunnels fast),
  technician (`whitish_crew`, Int 16, the only researcher), soldier
  (`pinkish_crew`), heavy (`greenish_crew`, after `grey_cloning`, tentacles),
  skimmer and lancer (`skimmer_crew`, `lancer_crew`: flying constructs,
  after their patterns). Printed at the `grey_vat` from metal, crystal,
  `grey_alloy` and (the fliers) `specimen`; `print_*` recipes carry
  `kin_type` and cost the type's `print_cost`. Every crew body has
  `NeverSleep`; `needs` false.
- **Items**: `grey_alloy` (refined at the armory, 3 metal + 2 crystal),
  `plastic` (pressed at the armory, 2 biomass to 2: research, the array and
  the emitters take most of their metal as plastic),
  `specimen` (from a grey's kill of wildlife: `kill_drops`), the beam
  pistol, rifle and disruptor, the field harness and cowl (each with a
  `GearDrop` chance: a dead grey's gear usually breaks, now and then drops
  intact), `grey_lance` and `grey_emitter_beam` (natural: never drop).
- **Structures**: modules (carried by the hull tier, unpacked on landing,
  packed on lift-off): `grey_vat` and `grey_console` (`module_only`: a
  director never builds them), from the freighter the armory once the
  armory module is known (a scout builds its own), and on the warship two
  emitters once the field emitter is known. Ground structures
  (`settlement.ground`): `grey_armory`, `grey_array` (the advanced research
  building), `grey_emitter` (a turret, `grey_emitter.basic`, which holds its
  fire while the greys are neutral: `hostile_to_player()`), each left as its
  `wrecks` entry when the ship leaves.
- **The storage pocket** (`settlement.storage_pocket`): every container the
  settlement owns on a level is a door onto one inventory
  (`StorageComponent.Pocket`, a runtime link `linkPockets` rebuilds; totals
  count each door's own slice, `OwnCount`). A door destroyed moves its slice
  into the others; the last spills the pocket round its tile, stored
  `GearDrop` gear rolling its chance; a day later the ship re-places its
  cockpit door (`DoorLostTick`) and `haul: "any"` brings the rest back. The
  player cannot beam up from another's pocket door.
- **The tree**: sixteen `tree: "greyish"` entries with a `develop` effect
  block (`unlock`, `upgrade`, `craft`, `build`, `module`, `print_time`,
  `salvage`, `intercept`, `boarding`): live or Tier 3 only, never a number
  Tier 1 reads (a content test). Tier 1 walks the spine (`research`, three
  entries) and a second walk (`second_walk`, by hull tier 0.5 / 1 / 1.5 a
  day) while a ship is landed off a loaded site; `TestGreyishPaceRivalThree`
  pins the pace.
- **Materialise** (`materialiseGreyish`): the saucer, the tier's modules,
  the ground structures (`Built`, else `Doctrine.ShipBuilt` for its tier,
  techs and days down), the pocket, bodies by type (a body's Kin type, else
  the crew entry's type, else `type_fallback`), and gear (the
  record's `Gear`, else the doctrine's `gear_floor`). Reconcile reads units,
  ground structures, gear, techs and the hold back.
- **The director**: a lancer for each standing emitter (`grow` with `per`,
  over the crew cap), grow at the vat (the stage mix, keeping a `reserve` of
  a fifth of the hold target), mine, dig (above every build: ore lies deep
  and far on most sites), a locker by the far mine (`near: "mines"`), haul
  loose things, the armory (`stay_left` 8), research, alloy, weapons and
  armour per soldier and heavy (`per_role`), the `arm` rung, guard,
  emitters with lancers posted, the array (`stay_left` 12, `tier_min` 1),
  specimen hunts, skimmer patrols, raids after contact led by a heavy. It
  plans every 15 ticks. `raid_alert` is the greys' own line.
- **Ruins**: a departure leaves a landing scar (below).
- **Boarding**: the crew by the ship's units, armed from its gear, the
  hull's emitters on deck (a mothership's from `grey_mothership_bulwark`).

The greyish soak (`make soak-greyish`, `TestGreyishSoak`): ten scouts and
five warships landing live on the nearest ore world, a 30-day stay each.

**Seeding** puts the scout landed on its site and the mothership in orbit
of its landfall system (the one its first ship landed on), from
a random stream of its own (`newMothership`), at the top tier.

**The mothership destroyed** (the plan's open question). Taking it
(boarding, below) calls `DestroyMothership`: the mothership is gone and its
hoard returned as the boarding party's loot (it is in a locker aboard),
`faction_mothership_lost` is recorded, no ship's tier rises again and no
ship is built (tiers freeze where they are), and every ship bound home
scatters to the free site nearest where it was. Why: the mothership is the
faction's growth ceiling and the player's target, so destroying it should
stop the escalation (no more tiers, no more ships) without erasing ships
the player has not fought, which stay a threat at their current size and
now land wherever they were; a faction that vanished with its mothership
would make one boarding end a campaign-long threat too cheaply.

## Interception

Phase D, the plan's Tier 3 (`internal/campaign/faction_intercept.go`,
`internal/game/faction_encounter.go`). `Travel` asks
`DetectInterception(from, to, day, jump days)` before the jump's days
pass: a mothership (or a ship docked at one) in orbit of the destination is
met there (`at: orbit`); else the first ship in flight, in fleet order,
whose position comes within `intercept.range` (6) of the jump's line at any
of `samples_per_day` (4) samples a day (`at: crossing`). Eggs and landed
ships are never met. A ship met is known.

On arrival `Campaign.Encounter` waits for an answer in the **Contact**
popup (`encounterPopup`, hosted with the incident popup; the clock stops,
`WorldManager.PopupUp`): "A grey scout crosses your path on the way to …" /
"A grey mothership waits in orbit of …".

| Answer | Result |
|---|---|
| Evade | `evade_fuel` by tier (2, 3, 5; a mothership 8) taken from the hold; caught at `catch_chance` (0.1, 0.25, 0.45; 0.7), then boarded anyway (`faction_evaded` when it works) |
| Board | the ship gets its own deck; it is held beside the player's ship, which goes into orbit of the deck where it is (`faction_boarded`) |
| Parley | only when the faction is neutral (the mirror): both go on (`faction_parley`) |

Every roll is drawn from the campaign seed, the fleet's seed and the day,
so a campaign answers the same way every time. Observer mode answers Evade.

**Boarding** (since "every ship in the one list", multiple_ships_plan.md
decisions 12 and 14 to 17). The deck is the ship's own: `newBoarding`
marks the ship's entry `Deck` and gives it a location to reach the level
by, Kind `encounter` (never a site factions may hold), its ID the ship's,
at the place where the player's ship met it (the jump's destination),
map and scenario `boarding`: the `void` primer with no docking deck
(`deck_w` 0: open space, `boarding_ship` at the centre; the map is
`internal`, so history never picks it). Its level is saved as
`ship_<id>.json.gz`. The ship is held (`boarded_at` is that place) and
drawn beside it; the deck is a row of the Star Map's list
(`DeckShown`, "[held beside you]") but no place drawn on the map. The
player's ship stays at its place and goes into orbit of the deck, and back
over the world, with no jump (`deckOrbit`, `switchOrbit`); the header, the
crew lists, the beam and the colony name go by what it orbits
(`orbitOf`). On its build `materialiseBoarding` sets the deck height
under the hull's box and stamps the hull, `crashed_ship` by the ship's
class (scout, freighter, warship from the tier's name; the greyish saucer;
a mothership the warship hull at 31×21), docked (`frame: station`, no
furrow), at `damage` 1, closes the gaps that tears in its outer wall and
puts in one sealed airlock (`finishBoardedHull`, `the_ship.md`), with a
gantry outside it tagged `starting_floor`, where the party beams in; the crew in their fighting forms (`greenish_crew` fights as
`greenish`, scripted AI and all; a crew member whose form has no script of
its own, the mirror's colonists, gets the humanoid fighting script under the
ship's faction at hostility 8 and loses its idle `Worker`: `armBoarder`,
phase E), tagged as the fleet's presence; and the ship's hold (a
mothership's hoard) in a locker aboard. Its crew dead (checked once a day
and on every write of the level, `ReconcileBoarding`) is the ship taken:
the faction has it no more (`faction_ship_taken`; a mothership by
`DestroyMothership`) and it stays where it was held with no owner, its
deck and the loot aboard (`dropFleet`), drawn grey on the Star Map
("[taken, no owner]"). A ship crippled in a fight and finished goes the same
way as a wreck ("[wreck, no owner]"; `the_ship.md`, "Finishing a ship"). A
human rival whose ship the player takes, claims or destroys has its mission
marked lost (`RivalExpedition.LostDay`, in `dropFleet`). Leaving the deck (it freezes) with none of the
player's aboard and crew alive lets the ship go on with them and its deck
(`ReleaseBoarding`); met and boarded again, it is the same deck as it was
left. A ship removed for good (wiped) takes its deck location with it.

## Ruins

Phase D4 (`internal/game/faction_ruin.go`). Every ship that lifts off from
a site it landed on records a `FactionRuin` there (never the mothership's
orbit site: a ship setting out from it landed nowhere), folded into an
unstamped ruin of the same presence on that site if one is waiting
(`Location.addRuin`: a presence's camp always sites on the same spot, so a
ship that lands and leaves again before the level is built leaves one ruin,
not one per visit) (`Location.Ruins`: its presence, the
`faction_departed` event, whether its camp stood on the level). The level
ruins it once (`stampRuins`, before any settlement is built, so a ship back
on the same site builds anew): at once on a loaded level (the player
watched it go), else at the level's next build, building the camp first if
the ship came and went while the level was frozen. The crew and whatever
the camp's storage held are gone (the stockpile left with the ship);
`ruin_pass` breaks it at damage 2 (hull or bunker walls and floors); its
footprint joins `StampFootprints` (the lore budget and later stamps keep
clear of it; the footprints are saved with the level, so a presence first
sited after a thaw keeps clear too, and a first siting also keeps clear of
a box over what the player's colony owns, `colonyFootprint`); the departure event gets an origin at the camp; and a datapad
there holds that Legends line.

A ship settlement (the greys, phase E4) leaves a **landing scar** instead
(`stampGreyScar`): the hull went with the ship, so its walls are cleared and
its floor scorched (`crater_ground`); its modules are packed; each ground
structure is replaced by its wreck in place (placed from the ruin's `Built`,
or `ShipBuilt` for its tier, techs and days down, when the camp was never
built); the cockpit's locker goes with the hull and outside lockers are left
empty and unowned; the footprint, origin and datapad are as above.

## Star Map counterplay

Phase D, as far as D covers Tier 3. Ships draw by their doctrine's marker
(a dart, a saucer; a mothership larger with a ring, beside its site; a
ship docked at it above it). The info panel names a ship by what players
know it as and its class (`fleetTag`: `GREY SCOUT`, `GREY MOTHERSHIP`, a
doctrine without tiers `RIVAL COLONY SHIP`): a ship landed here with its
stance (`GREY SCOUT · HOSTILE`; the mirror's tag is unchanged), a ship in
orbit here (`GREY MOTHERSHIP IN ORBIT · HOSTILE`), ships inbound
(`GREY FREIGHTER INBOUND · 3 DAYS`) and ships that left here with their
heading (`GREY SCOUT BOUND FOR EMBER PIT · 4 DAYS`, `BOUND FOR ITS MOTHERSHIP` when going home).
The Destinations row notes `[grey mothership]`. A scan sweep reveals the
ships within its range (landed, flying or in orbit) as it reveals
presences.

## The autonz

**Metal (materials stage 3).** The autonz' costs, stock, start stock, kit,
print costs, print `materials` body and director wants are kept in `metal`;
their `converts` takes ore in as metal, in the lockers and in a unit's bag,
unit for unit (decisions 4 and 8). Ferrite stays ferrite. See
`docs/developer/materials.md`, "Stage 3".

Phase E (`internal/campaign/faction_signal.go`, `internal/game/faction_autonz.go`);
Phase E3 made it a full settlement faction (`internal/game/faction_autonz_settle.go`,
[autonz_plan.md](../brainstorm/autonz_plan.md)).
Doctrine `autonz` ("Autonz"; no morphs, so players meet them by name): a
**planet-carried** settlement faction whose economy is conversion and whose
mobility is a signal. Hostile by default (no `diplomacy`). `seed_from` 4: Rival factions 1 to
3 seed exactly as before (every vmtest seed's sites are unchanged), Rival
factions 4 adds one autonz node (`factions_max` is now 4). Seeding records
`faction_swarm_landed` (`arrival_event`). `home_scenarios`:
`autonz_incursion`, so a presence on an incursion world builds by the
chapter's origin, one organism with the scenario's own wire placers and
enforcers (the same faction string, `autonz`, so they never fight).

**Conversion is the economy** (`economy: convert`, the `conversion` block):

| Key | Meaning |
|---|---|
| `tile`, `radius` | the floor its conversion lays (`blue_wires`) and the patch radius around its centre that `conversion` is a share of (16) |
| `per_day` | the abstract daily rate at full population (0.006), times the rate techs (`conversion_rate` on research entries), the scenario's hazard (never below 0), the population's share of the site's capacity and `1 + tags` |
| `tags` | added to the rate by site tag: ore 0.5, salvage and radioactive 0.25 (ore feeds it) |
| `cap` | the most of the patch it converts (0.85) |
| `floor` | the share of the site's capacity it carries with nothing converted (0.35) |

Live, the same rate techs act on the work: `orderConvert` stamps each
`ConvertRequest` with `Rate`, the settlement's `Doctrine.ConversionRate`
over its known techs (`convertRate`), and the worker's convert work is
multiplied by it (`multStep`), so Resin Flow and Surge, and Lattice Weave I
and II, speed the resin and the wire on a loaded level as they do the
abstract `per_day`.

`Doctrine.ConvertCap(loc, p)` is the capacity under conversion:
`ceil(capacity × (floor + (1 − floor) × min(conversion / cap, 1)))`, at least
the doctrine's minimum. Tier 1 grows toward it, starves above it, and a
**fully converted** presence (`conversion` at the cap) stops growing: from
then on every signal costs it population it does not regrow. On a level the
director's convert rung lays the wire and reconcile reads the share back
(`ConversionShare`) on every save and freeze, and once a day while the level
is loaded (the live rule), so the grow rung's crew cap (`crewCap`: the
conversion-capped capacity for a planet-carried converting presence) rises
with the wire actually laid.

**Signals** (`mobility.kind: signal`). From a stage marked `signal` (the hub),
on `cooldown_days` (60, divided by the faction-count pressure), when the
population reaches the firing threshold of the site's full capacity
(`spread_share` 0.8, at least `spread_min` 6) or `conversion` reaches
`signal_conversion` (0.5), with at least `shot_pop + 2` bodies: a site within
the signal range, eligible, not loaded and holding no autonz, nearer ones
likelier (economy weight over 1 + distance), gets a **dormant** presence of
`egg_pop` (1) that wakes `wake_days` (30) later. The range
(`Doctrine.SignalRange`, Phase E3) is `base_range` (16) plus `pylon_range`
(4) per relay pylon standing, up to the stage's `relay_pylon` count, plus the
range techs: Tier 1 counts the stage's pylons as standing (a hub: 16 + 4,
Phase E's 20), a live level the ones that stand. The signal costs `shot_pop`
(2), taken from `units` by `economy_types` (wire placers, then relay drones),
and records `faction_signalled` (with `to`); with nothing in range nothing
is sent and the cooldown is not spent. It is the same Tier 1 step as the
hive's launcher with no projectile: no fleet, no flight. A dormant presence
neither grows, works, researches nor spreads; on its wake day it wakes
(`faction_woke`, its arrival day reset) and steps as a node.

Pace (seeds 1 to 6, Rival factions 4, opening map, no player; awake + dormant
autonz : mean conversion of the awake): day 40 one node at 12–20%, day 100
1–2 presences at 40–80%, day 200 3–5 + 1 at about 30%, day 300 6–9 at 40–70%.
`make history-dump HFACTIONS=4` prints the autonz row under each seed;
`HFDETAIL=1` adds a line per presence: units by type, structures,
conversion and the assimilation walk.

**Stages**: `node` (pop 0; stamp `autonz_node` 9×9, a small wired chamber
open on four sides with a red-wired centre; structures: a cogitator) and
`hub` (pop 7 or half the capacity; stamp `autonz_hub` 15×15, a round wired
hall with four ways out, a red-wired core and the Signal Core on it;
structures: cogitator, Signal Core, a relay pylon, the foundry, two converter
nodes, two defence pylons; `signal`). Each stage's `mix` is by type (below).

**Types and tiers** (Phase E3, [autonz_plan.md](../brainstorm/autonz_plan.md)).
`types` keyed by unit, one silhouette each on `autonz_units`
(`autonz_creatures_32x48.png`, 32×48 cells, two frames each; the three rows
are print materials, below), each with its own crew `blueprint` in
`autonz_crew.json` and a `print_cost` its print recipe matches:

| Type | x | Role, tasks | Unlocked by | Made at |
|---|---|---|---|---|
| wire placer | 48 | `converter`: convert, mine, dig, haul, build, craft, research | start | fabricator, 4 metal |
| enforcer | 192 | `guard`: attack (laser pistol) | start | fabricator, 8 metal 1 crystal |
| relay drone | 0 | `relay`: none (patrol and deploy orders) | `autonz_relay_pattern` | fabricator, 4 metal 2 crystal |
| seeker | 96 | `seeker`: attack (patrols; contact) | `autonz_seeker_pattern` | fabricator, 5 metal 1 crystal |
| harvester | 288 (flying) | `harvester`: mine, dig, haul | `autonz_foundry_pattern` | foundry, 4 metal 2 ferrite |
| sentinel | 240 (flying) | `sentry`: attack (`sentinel_emitter`, range 6) | `autonz_sentinel_pattern` | foundry, 6 metal 1 crystal 3 ferrite |
| warden | 216 | `warden`: attack (laser pistol; HP 30, 2d6) | `autonz_warden_pattern` | foundry, 10 metal 2 crystal 4 ferrite |

A locked type's share goes to its `fallback` (fighters to the enforcer,
workers to the wire placer), so with nothing unlocked a node is Phase E's
0.75 / 0.25 and a hub 0.6 / 0.4. **No tiers**: the steel and bronze print
tiers were removed with print materials (the owner, 2026-11-25: the
autonz upgrade by building with more metal, not by research). The generic
tier mechanism (`tiers`, `Doctrine.TierOfType`, `Kin.Tier`, the tree's
`assimilate.tier`) is kept in the code, unused by any doctrine; an old
save's bronze body loads as a plain unit (its line shows no tier). Every
body drops ferrite (two for the
foundry units). Crew bodies carry `NeverSleep`: machines work through the
night.

**Print materials** ([autonz_materials_plan.md](../brainstorm/autonz_materials_plan.md)).
The autonz' upgrade path: economic, not researched. The doctrine's
`materials` block: `body` (the part of a `print_cost` that is the body,
`metal` since materials stage 3, which turned the autonz' ore into metal in
their stores and bags; `metal_ore` before), `substitute` (`biomass`), `ratio` (substitute per body unit,
1), `start` (the kind a presence with no remembered mix prints: `flesh`)
and `kinds`, in order of rising substitute share. Each kind has a
`sprite_dy` (its row: metal 0, mixed 48, flesh 96), a `share_max` (a print
whose substitute share of the body is at or below it, and above the last
kind's, is this kind: metal 0, mixed 0.75, flesh 1), a `print_share` (what a
print of it pays in the substitute: mixed half, rounded, at least one;
flesh all), an `ac` change and an `initiative` factor (metal +2, ×1.2;
mixed the type's own stats; flesh −2, ×0.8; floored at AC 0 and
initiative 1), and a `wreck` swap (that share of the body's ferrite drops
is biomass). Fittings (crystal, ferrite) never change. A body changes
material only by reforging (below).

- **Recipes.** A print of a material is the key `<recipe>@<material>`
  (`print_enforcer@flesh`). `crafting.Derive`, wired by the campaign
  package (`doctrine_materials.go`), answers such a key with the base
  recipe, its cost split by `Doctrine.PrintCost`, its name with the
  material's, and `Recipe.Material` set; `DoctrineSettlement.CanCraft`
  accepts it when the base is a unit. The plain key is the metal print.
  Nothing is generated or written per material. On completion
  `handleCraftTask` calls `factory.ApplyMaterial` after `ApplyType`:
  `Kin.Material` (saved), the row, AC, initiative and the wreck's drops
  (`factory.MaterialSource`, wired in `faction_types.go`). `Retype` keeps a
  body's material on its stats.
- **The director.** `print_materials` on the director table
  (`{"order": ["metal", "mixed", "flesh"], "reserve": {"metal": 12}}`):
  a print is the first kind in `order` whose cost the free stock covers
  with the reserve left of every resource that kind spends, else the last
  kind (`Doctrine.AvailablePrint`): as much metal as the network can spare,
  biomass for the rest, and never the ore that wire, structures and
  research need. A station whose material was chosen on its panel prints
  that one. The `forage` rung (`mine: {"biomass": 16}`, chopping flora) and
  a `biomass` haul rung run under the ore rung; `kill_drops:
  {"biomass": 2}` on the settlement block, as the hive's.
- **Reforging.** `materials.reforge_work` (0.5): a body steps one kind
  toward metal (flesh to mixed, mixed to metal; `Doctrine.NextMaterial`)
  at the station that prints its type. `Doctrine.Reforge` gives the cost
  (what a print of the new kind spends beyond the old: the body ore), the
  refund (the biomass that comes out), the work (half the print's) and the
  station. The unit does it itself: a bound `ReforgeAction` task
  (`orderReforge`, `handleReforgeTask`) fetches the ore, works at the
  station, then `factory.Rematerial` sets its row, AC, initiative and
  wreck afresh from its type and the new kind (health and kit kept) and
  the biomass goes into its bag, then storage. The player's **Reforge**
  order (`CursorModeReforge`) sends the clicked unit; the director's
  `reforge` rung (after `grow`) sends one at a time, the fleshiest first,
  only from ore beyond the `print_materials` reserve, never a unit at a
  deploy, an attack, a print or another reforge.
- **The selector.** `interface.panels` has `autonz_fabricator` and
  `foundry` with a `material_select` row (As available, the default and
  the director's rule over the stored stock, then a toggle per kind; the
  choice on `CraftingStation.Material`, "" for As available) and an
  `open_station` action (the crafting modal, each print listed once as the
  chosen material's variant: `printVariants`).
- **The start.** A rival node's first stock is the settlement's
  `start_stock` (12 metal, the director's reserve, so it goes to the
  first pattern and structures; 4 crystal; 24 biomass), plus 10 ferrite
  with a foundry; a player's (`race.start`) is 12 metal, 6 crystal and
  30 biomass. Every presence with no remembered mix (a landing, a world a
  signal founded, a woken sleeper, the player's start) prints the `start`
  kind, flesh. Scenario autonz (`autonz.json`) are old metal hardware:
  untyped, they carry metal's stats in their blueprints.
- **Freeze and thaw.** `FactionPresence.Materials`, bodies by kind, written
  by `reconcileAutonz` whenever there are bodies, read by
  `spawnAutonzUnit` (each new body the kind most under its share). Tier 1
  never reads it: no cost, yield, capacity or pace number depends on a
  material. A body with no material (a wild one) reads as metal.

**The assimilation tree.** `research.json` entries with `tree: "autonz"` and
an `assimilate` block (`unlock` a type, `tier` (unused now), `build` a
structure for the effect line, `range`, `conversion_rate`), researched at
the cogitator; durations in work steps. Tier 1 walks two lists: the
`research` spine (the four Phase E entries, unchanged: their days and the
pace do not move) on `research_per_day` × stage, and the `assimilation`
list (unit patterns and structures, no range or rate) on its own points,
`assimilation_per_day` per stage (node 1, hub 2; `AssimPoints`). Known techs
are the union. Rough abstract arc: relay pattern by day 20, seeker by 50,
foundry about 75 at a hub. Live, the settlement's
`research` list interleaves both walks and the assimilate rung works it one
entry at a time (about 300 ticks of one placer per abstract point).

**Structures** (on wire: `required_floor ["blue_wires", "red_wires"]`;
`autonz_structures.json`, the foundry in `workbenches.json`): the
**cogitator** (research station), the **Signal Core** (the hub's
transmitter: no live signal while it is down, and the director rebuilds
it), the **relay pylon** (`deploy_only`: a relay drone deploys into it;
+4 range each), the **foundry** (station `autonz_foundry`: the foundry
units and `refine_ferrite`, 4 metal 1 crystal → 2 ferrite), **converter
nodes** (a second convert origin; `ConvertBoost` halves a ConvertAction's
work within 5 tiles) and **defence pylons** (a sentinel's post). Each is
unlocked by the buildable's `required_tech`. Tier 1 keeps `built` (the
stage's structures its techs allow; `Doctrine.StageBuilt`), reconcile the
ones standing. A nil `built` is unknown (materialise places the stage's
set); an empty one is nothing standing (a razed settlement), kept across a
save (the field has no `omitempty`), so a razed settlement stays razed on
reload and thaw; Tier 1 then rebuilds one missing structure a day
(`tier1Rebuild`), not the whole set at once.

**On a level** (`materialiseAutonz`). The settlement block's camp is
`staged`: the stage's stamp is the camp, its storage claimed and the
`autonz_fabricator` placed by the centre; a risen stage is re-stamped with
the settlement's own things (structures, lockers and their contents, the
fabricator) lifted out and put back. Then the wire to the recorded share,
then the recorded structures on wire (relay pylons at the wire's edge,
defence pylons spread round it, the rest on the director's grid), the stock
(a floor of 20 metal, 4 crystal and 10 ferrite with a foundry when the
record has none), and the bodies by type at their tier. Reconcile writes
`units`, `built`, stock, techs and conversion back.

**The director** (`settlement.director`, walked every 30 ticks):

| Rung | What it orders |
|---|---|
| `placers` | a wire placer while under 2 + 0.3 × crew (within the crew cap) |
| `convert` | ConvertActions outward from the hub and each converter node (`convert_origins`) while under 40 + 60 per crew member; at the crew cap it keeps laying (`at_cap`: the cap is the conversion) |
| `materials`, `haul` | mine metal 40, crystal 10; loose ferrite home |
| `storage`, `cogitator`, `assimilate` | lockers (1 + 0.1 per crew), the cogitator, the next research entry |
| `dig` | stairs and tunnels toward ore (depth 6, reach 80) |
| `guard` | enforcers to 0.15 × crew; guards and wardens hold posts 6 out and answer hostiles within 12 |
| `core`, `relay`, `foundry`, `ferrite`, `converters`, `pylons` (hub) | the Signal Core; a relay drone printed, then deployed on the wire's edge toward the nearest site its signal could reach (a deploy that stops, its drone blocked, taken off it or dead, no longer counts against the rung: `forgetDeploys`; a blocked drone keeps its deploy and tries again); the foundry; ferrite under 10; two converter nodes; two defence pylons with a sentinel posted beside each |
| `grow` | the type most under the stage's mix among the unlocked, at its station, within the crew cap (one print a station at a time) |
| `transmit` | on a ready day (`Campaign.SignalReady`) two placers (then relay drones, never wardens) walk to the Signal Core and hold; the live rule signals with them |
| `seekers` | seekers and spare relay drones patrol a ring at 30 (contact) |
| `raid` | after contact, hostile; once wardens are known, only around a warden |

**Dormant on a level**: a single **sleeper node** (`level.sleeper`,
`autonz_sleeper_node`: the core block tinted dark, a `Kin` structure of the
presence) at its centre and nothing else: no camp, settlement, crew or
wire. Destroyed before its wake day, reconcile wipes the presence
(`WipeDormant`, `faction_wiped`). Woken while frozen, the next build removes
the node and builds the node camp; woken on a loaded level, the daily live
rule (`stepLiveAutonz`: `WakePresence`) does it at once with an alert. The
`autonz_sleeper` hazard's derelict is `enforcer_dormant` (the unlit tripod).

**Live** (`stepLiveAutonz`, once a star-date day beside the hive's live
launch): an awake presence's level goes into its record (units, built,
conversion, techs), a stage it has reached is stamped, and it signals by the
Tier 1 rule (`LiveSignal`) only with the Signal Core standing and the
transmit rung's bodies held at it (those bodies leave the level; an alert on
the planet in orbit); its range counts the relay pylons standing.

**The Factions tab** lists an autonz presence's units by type and its
structures under its row, in both modes. The cheat console's `faction tech <faction> <tech>`
teaches the presence on the site on screen a tech (its next prints take it).

**Star Map.** The badge is a square chip in the doctrine's colour
(`badge_shape: square`), filled when awake with a pip per stage, an outline
while dormant. The info panel tags `AUTONZ NODE` / `AUTONZ HUB`, and a known
dormant presence `AUTONZ SIGNAL · WAKES IN N DAYS` (`Campaign.SignalNote`);
the Destinations row notes `[autonz hub]` / `[autonz signal]`. A scan sweep
reveals dormant presences in its range like any other.

## The rival colony and the gate

Removed in the reframe ([simulation_direction.md](../brainstorm/simulation_direction.md),
step 1). From the gate (plan step 4) until then, the rival colony's view
carried `objective: leave` and a `gate` block (`sense_range`,
`switch_days`, `switch_loss`, `explore_stay`), and `fleetMove` flew such a
ship by `gateMove` instead of its table: exploring deep, learning the gate
within its sense range (`Faction.GateKnown`), routing hop by hop to the
controls world (`routeHop`), switching the gate on there (`Fleet.GateWork`
off a level, `orderGateRepairs` on one) and leaving through the lit gate
(`faction_left_galaxy`). All of that is gone, with its save fields
(`gate_known`, `gate_work`, `explore_to`).
The `legacy` branch keeps it.

What is left:

- **It flies by its expedition table again**, as before the gate: the
  table's move when a site in reach scores better than staying, the
  `stay_days` hop when its stay is over, `pack_up` when its crew is down to
  `pack_up_at` (`TestMirrorFleetFliesByTheTable`). Its camp still refines
  `fleet_refuel_per_day` 4 fuel a day (raised from 1 for the gate; kept).
- **The objective hook stays**: `Doctrine.Objective` and the rival block's
  `objective`, copied into the view by `rivalViewOf`. No doctrine sets one
  and nothing reads it; it is where the motivations (direction step 8) will
  hang. `DoctrineGate` and the doctrine's `gate` block are gone.
- **The gate itself stays** (`campaign/gate.go`), now the gate network
  (`SwitchGateOn(g, by)`, `Gate.On`, the alert for anyone but the player,
  the `gate_switched_on` Legends line). Only the player lights a gate in
  play; `gateRepairer` still credits a faction settlement if one ever does
  the repair.

## Hops that go wrong (FTL travel, stage 6)

`internal/campaign/faction_hop.go`;
[ftl_travel_plan.md](../brainstorm/ftl_travel_plan.md) stage 6. A ship
arriving off screen (`stepShip`, not bound home, not a mothership, its
destination not loaded) whose flight went through no gate rolls
`travel.rival_wrong_per_day` (0.004) for each day of the flight
(`hopGoesWrong`), from a source of its own (`hopRNG`: the campaign seed,
the presence id, the launch day), so no other roll of the daily step moves
and a history differs only where a hop went wrong. A ship that came back
wrong (`loseShip`) is lost with its crew (the fleet goes, as a wiped crew
does), records `faction_ship_lost` at its destination ("came out of its
jump late and silent"), and leaves a derelict there: a `QuestFixture` of
kind `derelict` (`crashed_ship`, the class `freighter`, or `saucer` for a
doctrine whose ships are saucers; crew dead; `occupants` `cryo` for
`travel.rival_cryo_percent` (40) of them, the cryo bay still full, else
`none`; its Legends event as the datapad's `event`). `QuestFixture.Params`
(new) are passed to the script; the fixture is built when the level is
(`spawnLocationFixtures`, placed up to 60 tiles from the landing). A gate
flight never goes wrong: the gates are the safe road.

`history-dump HFACTIONS=0,1,2,3 HFSEEDS=1-5 HFDAYS=100` against dev: one
row of twenty moved (three factions, seed 4: a ship lost about day 80).

## Ships and the gates

Any ship may pass through a lit gate (gate_network_plan.md, rule 5). Only
two doctrines fly ships: greyish (`fleet`) and the colony's rival view
(`ship`, the human expedition, also the observer's expedition). Hive eggs
(`launcher`) and the autonz signal (`signal`) are not ships and keep the
straight line; the player race runs with no ship do not jump.

`Campaign.shipRoute(x, y, to)` is the cheaper of the straight flight and a
flight to a lit gate A, across to another lit gate B (the gates'
`jump_fuel`, `jump_days`), and on to `to`; its fuel is the rounded flight
plus the jump. With fewer than two lit gates it is the straight flight to
the float (`TestShipRouteStraightWithoutTwoLitGates`), so the off-screen
simulation is unchanged until the network has two ends. It is used for a
ship's range (`shipCandidates` against `base_range`, by the flight's
length), its fuel (`fleetView`'s site `Cost`, `DepartShip`'s spend) and its
flight (`setOut`: days from the flight's length; `Fleet.ViaA` / `ViaB` and
their positions recorded, `Fleet.Pos` following the two legs, the crossing
instant). Landing, docking and a scatter clear the via (`clearVia`); the
scatter after a mothership is lost flies straight from open space. The
Star Map draws a gate flight's line to its first gate (`OnFirstLeg`), then
on from the far one. `TestRivalShipsUseLitGates` measures it: with every
gate of three large galaxies lit, 22 of 164 rival flights over 300 days
went through the gates.
- The Legends events `faction_found_gate` and `faction_left_galaxy` stay in
  `events.json`, no longer recorded.

## Where a presence may be

`Campaign.FactionSiteOK(loc, seeding)`: a site (`HasSite`), not the Wreck
Site, not the Training Ground, and not a first-jump site
(`firstJump`: within `safe_start_radius` of the Wreck Site, whose history
`BindSiteSafe` keeps safe) unless the player has already visited it. Seeding
refuses first-jump sites outright, so the start system is always clean. The
gate has no site. Every other landfall's safe start is open to the rivals:
it is where they arrive.

## Seeding and the stepper

New Expedition's **Rival factions** stepper (0 to `factions_max`, starting at
`factions_default`, both in `data/generation.json`) is
`GenOptions{Factions}` to `GenerateCampaignOpts`. `GenerateCampaign` is the
same with 0. After the galaxy is made, `seedFactions` draws doctrines
from the seedable ones without replacement, refilling the bag when it runs
out (so a one-doctrine file still seeds `n` presences). Every faction
arrives from outside the galaxy (`arrivalSite`): each takes the system of a
landfall rolled from those free (never the player's, never two on one), so
a run may begin beside a rival or far from all of them; with no landfall
free it falls back to an eligible site weighted toward its economy.
`seedArrival` puts a planet-carried rival on it at its first stage, or a
ship faction's first ship landed there, and a grey mothership in orbit of
the same system (a mothership's position is the site it orbits, so it is
the landfall system rather than the rim point beside it). The rival boxes
(`seedRivals`) and a spreading race's rivals (`seedRaceFactions`) seed the
same way. Their random streams are their own: the galaxy of a seed is the
same at every count.

## What the player sees

**Names.** Every faction is named as it names itself: its morph's names
where the morph sets them (the greys' "Greys", a rival colony's
"Expedition"), else the doctrine's (the hive: "Hive", `HIVE`), through
`Doctrine.MorphAt`. Stages are their own names (the hive's top stage is
"hive"), and the HUD's "Faction:" line, the entity inspector and the
Encyclopedia name every faction and blueprint (`TestFactionsNamedPlainly`).
Until 2026-11-27 a doctrine with morphs had a hidden identity (seen names,
`hiddenFaction`, `stageWord`, `presenceWord`), meant for a phase B+ in
which the player would discover that two species were one hive; the hive
rework made it one plant and the owner dropped B+, so that machinery is
gone. The morph mechanism stays for the life-stage blueprint prefix and
the greys' and colonies' names; a faction's instance name and ordinal
(`FactionSuffix`) still tell two hives apart.

A presence is unseen until the ship is in orbit of its site (`Travel` calls
`RevealPresences` and posts "Hive presence detected on Rust Tangle.", `Doctrine.OrbitAlert`) or a ship scan
sweeps it (`Scan` reveals every charted site within the scanner tier's
range). The Star Map draws seen presences only: a diamond in the doctrine's
colour left of the site icon with a pip per stage, a `[hive nest]` note on
the Destinations row, and an outlined `HIVE NEST` tag under the tier tag.
Known fleets draw as a small egg in the doctrine's colour at their position
with a dashed line to their target, and the target's info panel adds an
`HIVE SEED INBOUND · N DAYS` tag.

**The Factions tab** (dashboard, beside Legends; `internal/game/factions_panel.go`)
is what every faction holds at a glance: one block per faction with its
colour, total population, techs and counts, then a row per site it holds
(stage, population, converted share; a dormant signal with its wake day)
and per fleet (kind or tier, crew, cargo, landed, in orbit or heading and
arrival day, fuel for a table-flown ship; an egg with its arrival day). A
site row selects the site on the Star Map tab (so View can open it); a
fleet row selects the site it is at or bound for. It is rebuilt on entry
and once a star-date day. It exists in both modes with different fog: in a
normal campaign it shows what the player has seen (the Known flags), a
block per faction named as the player meets it, numbered past the first
("Hive 2"; the player's faction intelligence screen); in an observer run it
shows everything, named by faction, the expedition included as one more
colony-doctrine faction. (The tab bar's seventh tab is why To Site and To
Ship are narrower.)

**Observer runs see everything** (`internal/game/faction_view.go`): every
presence and fleet from day zero, badges, tags with the population
(`HIVE BROOD 3`), egg and ship markers, dormant autonz nodes with their
wake day, Destinations notes like `[hive nest 12]`, and every `faction_*`
event in Legends. It is a rule of the view keyed on the run
(`shownPresences`, `shownFleets`, `fleetShown`, `eventShown`,
`presenceCount`): the records' Known flags are never written
for it, so a normal campaign is unaffected (`TestRevealOnlyInObserverRun`).

## Live history

`faction_arrived`, `faction_grew` (fill `stage`), `faction_launched`,
`faction_wiped` (the player cleared it) and `faction_exhausted` (it died out
on its own, leaving a husk) (all with `faction` and `singular`, filled with
the faction's names through `MorphAt`, so "a hive seed came down on ...") are live events in
`data/history/events.json`. They are written with `History.RecordBeside`: the
event names its site, so Legends lists it under the site's filter, but it does
not join the site's own event list, so the generated history (its events,
chapter, scenario, tier) is never changed. An event about an unseen presence
is recorded unknown and kept on the presence (the most recent 64; an
observer run, which shows every faction event, keeps none); revealing the
presence makes its events known. Seeding records `faction_arrived` on day 0.

Phase C2 and D add `faction_landed`, `faction_departed` (with `to`),
`faction_hostile`, `faction_upgraded` (with `tier`),
`faction_mothership_lost`, `faction_evaded`, `faction_parley`,
`faction_boarded` (with `ship`) and `faction_ship_taken`, and ship combat
stage 3 `faction_ship_destroyed` (with `ship`), written the same
way and named by morph (the greyish as "grey").

## Rival expeditions' vessels and missions

Since expedition setup stage 4 every human rival (the colony's rival view)
rolls a vessel and a mission at seeding, from a stream of its own, saved
on its faction row (`Faction.Expedition`). The vessel sets its crew at
landing, kit, fuel, starting techs, ship class and make (its deck, tags and
Factions row), its evade index at an interception and how readily its crew
surrenders; the mission gives its expedition table a pull toward a target
site until it lands there or gives up (`ExpeditionSite.Pull`, zero for
every other ship), with `faction_mission_reached` and
`faction_mission_given_up` in Legends. See
[expedition.md](expedition.md), "Rival expeditions (stage 4)".

## Saves

The faction layer is saved with the campaign: presences, fleets, husks,
the faction table (a human rival's vessel and mission with its row), diplomacy, the encounter and boarding decks, ruins. A
presence's `built` is written even when empty (no `omitempty`: `null` is
unknown, `{}` razed). There is no migration: `campaign.CheckLoadedCampaign`
refuses a campaign of another `CampaignVersion` (see
[campaign.md](campaign.md)) and gives one without a faction table its rows
(`EnsureFactionTable`).

## Tools and tests

```bash
make history-dump HFACTIONS=0,1,2,3 HFSEEDS=1-5 HFDAYS=100
```

prints, per stepper value and seed, `presences/eggs:population` every ten
days of an untouched opening map, and the days from each site's first
arrival to its first shot (average, range, sites that fired). `HFCOLS=0,40,100,200,300`
picks the days; `HFDETAIL=1` lists each presence with its capacity, stage,
techs and Destinations row.

Tests, Phase E: `internal/campaign/faction_autonz_test.go` (the doctrine;
seeded only from Rival factions 4, over six seeds; conversion drives the
capacity and growth, faster on ore, capped; a fully converted site spends
population on signals and stops growing; signals found dormant presences
within range only, on the cooldown, deterministically; the wake day and
waking a loaded presence; a scan reveals dormant presences and the signal
note), `internal/game/faction_autonz_test.go` (materialise lays the node, its
locker, fabricator and crew by the stage's mix, and the conversion share as
wire; reconcile reads it back and wire laid raises it; the hub stamps over
the node keeping the hold; a dormant presence is one sleeper node, wakes
live on its day, and is wiped when its node is destroyed; an incursion world
joins the chapter; the Star Map notes), the autonz soak
(`TestAutonzSoak`, `make soak`), `TestShipCrewWipedLive` and
`TestBoardedMirrorCrewFightBack` (D's leftovers), and the `factions_autonz`
vmtest script.

**The autonz soak** (`TestAutonzSoak`, `make soak-autonz`; extended in
Phase E3): New Expeditions with an autonz presence put on the start system,
neutral, one colonist beamed down so the level is live, 30,000 ticks
(`AUTONZTICKS`) headless. Two starts: ten node seeds (four, landing with
the doctrine's `start_stock`, flesh) and five hub seeds (up to nine, 40
metal, 8 crystal, 10 ferrite, the relay and foundry patterns, flesh too;
the start system read as an ore and salvage world so a hub has room). A
seed misses when the converted share rose by less than 0.05, it never
worked toward ore (no ore mine, stairs or tunnel order), no cogitator stood
by 15,000, a node learned no assimilation entry by 10,000 (the reserve rule
must leave its ore to research), or a hub printed no metal or mixed body
(the upgrade path); more than two misses of one start fails, and any raid
or a wiped settlement fails. The table has prints by type and by material,
units at the end by type and material, bodies killed, ore and biomass mine
orders, techs with their first tick, the structures standing and ferrite
refined. Numbers in the plan's "Phase E as built" and
[autonz_plan.md](../brainstorm/autonz_plan.md) "As built".

Tests, Phase D: `internal/director/raid_test.go` (a raid only when
hostile and at the threshold, aggression scaling, called home and cooling
down, arming from storage, someone left home; hunting the nearest critter
until food is stored), `internal/game/faction_raid_test.go` (a hostile
mirror's party reaches and hurts the player's colonist, a neutral one never
raids; `TestMirrorFedFortyDays`: four crew, no rations, forty days, all
alive and none starving, skipped with `-short`),
`internal/campaign/faction_greyish_test.go` (seeding with a mothership,
the hold filled on an ore site and the tier raised only at the mothership,
the mothership building ships, destroying it freezes tiers and scatters
ships, a scan reveals ships in range), `faction_intercept_test.go`
(crossing and orbit detection, every answer the same per seed and both
outcomes of an evasion over seeds, boarding holds and takes the ship,
parley only when neutral, boarding the mothership),
`internal/game/faction_ship_live_test.go` (a ship lands and lifts off
live on the planet in orbit), `faction_greyish_test.go` (the saucer camp,
grey crew, hold and bio-printer; printing up to the crew cap),
`faction_encounter_test.go` (an interception on `Travel`, evading costs
fuel, the boarding level with hull, crew and loot, the crew killed takes
the ship), `faction_ruin_test.go` (a ruin left live with its datapad and
origin; one built after a frozen departure), `starmap_fleets_test.go`, and
the `factions_greyish` and `factions_intercept` vmtest scripts.

Tests, Phase C2: `internal/director/dig_test.go` (digging reaches ore two
levels down through stairs and a tunnel, one order at a time, the shaft
held back; nothing out of range; a shaft stays walkable past a worker on
its landing), `convert_test.go` (the convert rung), `internal/generation/
conversion_test.go` (the patch is deterministic, idempotent and read back),
`internal/campaign/faction_ship_test.go` (seeding the mirror from two
factions as a landed ship, a ship staying, lifting off, waiting in orbit and
landing, nowhere to go, stances), `internal/game/faction_settlement_test.go`
(a settlement presence builds, its director builds, reconcile round-trips
through a freeze and a thaw; a mirror ship lands, is seen from orbit, turns
hostile on contact and its workers become targets; scripted hostility
seeding; ConvertAction end to end and the player's gate), the soak's dig
columns and the `factions_mirror` vmtest script.

Tests, Phase C1: `internal/director/director_test.go` (the ladder's order,
mining when short, a plan never moves materials, determinism, stuck orders
cancelled, food hauled), `internal/game/observer_test.go` (observer mode end
to end on a small colony, off by default, the stats),
`internal/workerai` `TestBuild_SizedWaitsForAWorkerInTheFootprint` and
`TestBuild_BuilderStepsOutOfItsFootprint`, the soak above, and the
`observer` vmtest script.

Tests, Phase C0: `internal/game/player_doctrine_test.go` (the colony's
build menu, research lists along a walk of the tree, units and recipes per
station and crew equal snapshots of the old game; content missing from the
colony doctrine fails), `campaign_version_test.go` (a campaign of another
version is refused by `LoadCampaign`), `internal/campaign/player_presence_test.go`
(the round trip and load check, the player presence on a new campaign,
doctrine selection),
`internal/workerai` `TestCraft_DeployOnCraft` and `TestCraft_DeployOnCraftData`,
and `TestFactionHiveMorphNames` (the alerts never name the faction).

Tests, Phase B: `internal/factory/tier_test.go` (tier application, kin
spawning, one faction for both morphs), `internal/systems/hive_test.go` (an
egg hatches its kin through the shared script), `internal/game/lore_troid_test.go`
and `lore_xenos_test.go` (the scenarios' hives are fliers and crawlers of the
hive faction), `internal/game/faction_level_test.go` (materialise is
deterministic and idempotent, respects the keep-outs, tops up and tiers,
joins a hive world's chapter; reconcile round-trips population, stage and
launcher, wipes; husks stamp once; a live hive launches on its cooldown),
`internal/campaign/faction_level_test.go` (exhaustion leaves a husk,
reconcile rules, a lost launcher regrows), `faction_fleet_test.go` (fleet
motion and arrival, visibility, save round-trip), and the content test for
the two stamps. vmtest: `factions_site` lands on seed 777's Rust Tangle hive
after `debug days 36`.

Tests, Phase A: `internal/campaign/faction_test.go` (growth, hazard, launcher and
cooldown, the firing threshold, a crowded site firing late, the Rival
factions 1 pace, loaded
skip, determinism and the map unchanged across counts, excluded sites over 40
seeds, events hidden until revealed, save round-trip, station capacity, histories untouched, morph names, the troid hazard and the research order). vmtest: `new_expedition` walks the
stepper; `factions_starmap` shows a presence unseen, then badged from orbit
as `XENO BROOD`, then in Legends as a xeno egg.
