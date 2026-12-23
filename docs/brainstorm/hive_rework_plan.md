# The Hive Rework: Plants, Pods and the Mother Plant

Status (corrected 2026-12-23): **built**, steps 1 to 9, and on `dev`. Built
2026-11-26 on `claude/hive-rework-7df6e7` (branched from `dev` at `72fb2c3`,
the graphics overhaul), with `dev` merged in after the autonz print
materials landed there (`2d312e5`). It replaced most of `hive_plan.md`. See
"As built" at the end for what landed and where it differs. All draft text here (unit,
structure and research names, the hidden name, alerts, panel words) is
placeholder that the owner rewrites: `_draft` in data, `// DRAFT` in Go.

Read with: [hive_plan.md](hive_plan.md) (Phase E2: types, the evolve tree,
the director table, Tier 1 bookkeeping, materialise and reconcile, and its
"As built"), [factions.md](../developer/factions.md) ("The hive's
creatures", "The hive as a settlement", "The interface block"),
[playable_races_plan.md](playable_races_plan.md) (the hive run) and
[faction_rules.md](faction_rules.md) ("The hive").

## Decision

The owner's direction (2026-11-25). The graphics overhaul gave the hive
plant-like sprites; the hive is reworked to match them.

- **Resin is now called lichen.** The hive still lays it.
- **The roster**, in the order of the new sheet:
  1. **Viner.** Lays lichen and gathers resources. Matures into a Slasher
     or a Scythe for a cost.
  2. **Slasher.** More durable; can build structures; does everything a
     Viner does 10% better. Can mature into a Hive Guard.
  3. **Hive Guard.** A durable offensive unit that cannot build or lay
     lichen.
  4. **Scythe.** Offence only: fast, good attack speed and damage, not
     durable; cannot lay lichen or build.
  5. **Crawler.** The old hive's larva. Can defend itself. Matures into a
     Viner or a Spitter.
  6. **Spitter.** A slow, ranged defensive unit. Matures into a Lobber.
  7. **Lobber.** A slow, ranged defensive unit, better than the Spitter.
     Can be upgraded into a Mother Plant.
  8. **Mother Plant.** Immobile; spawns Crawlers; has a ranged attack. It
     replaces the hive's spawning structures. A hive starts with one
     centred on its landing point, where the seed landed.

  The maturing graph: Crawler → Viner or Spitter; Viner → Slasher or
  Scythe; Slasher → Hive Guard; Spitter → Lobber; Lobber → Mother Plant.
- **Maturing** (the owner's words): "Costs are biomass. You pick the
  upgrade, the location it should make the change at, and then the unit
  goes into a pod at that location, workers take the biomass to it, and
  then after awhile it emerges upgraded. That way we can position slow
  units strategically and it covers the mother plant since it is
  immobile."
- **Structures**: a research structure whose tasks unlock new Mother
  Plants, Hive Guards and so on; a launcher that fires seeds at new
  planets; plant walls that regrow; biomass pools for storage; a Hive Node:
  "Crawlers will keep spawning until a population cap is hit ... each hive
  node adds more to the population count. The population count initially
  starts at 10. Each node can maybe add 10 more."
- **Scenarios**: the troid and xeno scenarios have their creatures replaced
  with Scythes, Hive Guards and Spitters or Lobbers.

Lore carried over (faction_rules.md): one organism in many bodies; it eats
a world's life; it never negotiates; it names nothing; its origin is
generated per starting site as something that got loose.

Constraints carried over: Phase A's spread pace (`TestFactionPaceRivalOne`
and the `history-dump` faction table) unchanged where possible; physical
storage (bodies haul everything, nothing made from nothing on a loaded
level); data-driven in the doctrine (no Go names a hive unit where a
doctrine field can carry it); scenarios and maps stay rolled; the
`claude/autonz-materials-3fc24b` branch edits other parts of
`data/factions.json`, `data/crafting_recipes.json` and the director, so
changes to shared files stay inside the hive's blocks.

## Where the code is today

Read against `dev` at `72fb2c3`. What the rework touches:

- **Types.** `data/factions.json` `hive.types` has six: drone, scout,
  warrior, hunter, burrower, spitter, each with a `morph` (crawler or flier),
  `sprite_dx` (all 0 since the overhaul: every type draws the same sprite),
  `seen_name`, stats, `role`, `tasks`, `unlock`, `cost`, `hatch_turns`.
  `factory.ApplyType` (`internal/factory/type.go`) adds `sprite_dx` to the
  blueprint's sprite and sets stats, role, tasks and kit;
  `factory.Retype` re-applies upgrades. The greyish and autonz types carry
  their own `blueprint`; the hive's come from the morph (`xeno_crew`,
  `troid_crew`).
- **Bodies.** `data/blueprints/entities/hive.json`: per morph an egg, a
  cracked shell, a hatchling, stage 2, stage 3 and a crew body, plus
  `hive_larva` (a crafting station), `hive_heart`, `egg_cluster`,
  `evolution_chamber` and `egg_launcher` (the Resin Spire). The overhaul
  already pointed them at the new sheets: wild xeno stage 2 and the crew at
  cell 0 (the Viner's), xeno stage 3 at x=64, xeno hatchling at x=256,
  troid hatchling at 320, troid stage 2 and crew at 384, troid stage 3 at
  448; eggs on `hive_eggs`; the four structures on `hive_structures`.
- **Animation.** An `Appearance` with `Bounces` draws its second frame at
  `SpriteX + width` (`internal/world/drawing.go`), so a unit needs only its
  first cell's x.
- **Eggs and larvae.** The heart and egg clusters lay a grey larva every
  250 ticks up to a cap (`stepHiveLarvae`, `internal/game/faction_hive.go`).
  A larva is the station of the six `hive_egg_*` recipes
  (`consume_station`, `kin_type`): a drone carries the biomass there and
  works it (`handleCraftTask`, `internal/workerai/task_handlers.go`); the
  larva becomes a typed egg; the egg script hatches it; a settled hatchling
  runs `nursery.basic` and grows into the crew body
  (`factory.KinStageOverride`, `KinPrepare`).
- **Deploy.** `Orders.Deploy` and `task_requests.DeployRequest` already walk
  a unit onto a tile and replace it with a structure after some work
  (`internal/workerai/deploy.go`; the autonz relay drone into a relay
  pylon). This is the first half of a pod.
- **Movement and fighting.** Workers walk through
  `workerai.MoveTowardsTarget`; `handleAttackTask` shoots with an equipped
  ranged weapon (the spit gland) when in range, else closes in. Scripted
  creatures have `ranged_attack_at` and `has_ranged_weapon`.
- **Resin.** `hive_resin` (a floor in `data/tiledefinitions/dungeons.json`,
  with a `speed` map), laid by the convert rung, required under hive
  buildables (`required_floor`), the presence's `conversion`.
- **The director** (`internal/director/hive.go`, `director.go`): the typed
  grow rung (egg on a free larva), guard posts, launch, patrol (scouts set
  the contact flag that gates raids), excavate (burrowers dig rock so resin
  has floor), raid, hunt; take-over `group`s on each rung.
- **Tier 1** (`internal/campaign/faction_hive.go`, `doctrine_types.go`):
  `units` by type through the stage mix; a larva tally; the biomass tally
  (drones forage, bodies eat, each new body spends its type's `cost`); the
  resin share. None draws a random number or touches `population`, so the
  pace is Phase A's.
- **Materialise and reconcile** (`materialiseHive`, `reconcileHive`): the
  staged camp (heart at the centre, a pool, the stage's stamp laid with
  resin), structures by stage, bodies topped up by type, larvae.
- **Hidden identity.** Two morphs (crawler "Xenos", flier "Troids");
  `morph_by_scenario` makes `troid_outbreak` a flier site; fighting types
  swap with their other-morph counterpart there. Seen names ("Red Xeno")
  until B+; the top stage's seen name "great nest".
- **The playable hive.** The doctrine's `interface` block: resources
  (biomass, larvae), orders (Lay Resin, Post Guard, Take Over ...), the
  heart's panel with the take-over toggles, the Spire's panel (readiness,
  targets, aim, load).
- **Scenarios.** `exterminate_xenos` and `troid_outbreak` spawn the wild
  life cycle (egg → hatchling → stage 2 → stage 3, scripted, melee).

## The art available

Surveyed cell by cell (non-transparent bounding boxes) on 2026-11-26.

**`hive_units`** (`assets/entities/hive_creatures_32x48.png`, 512×48,
cells 32×48, two frames per unit, frame 2 at +32):

| Unit | Frame 1 x | Frame 2 x | Drawn height (px) | Notes |
|---|---|---|---|---|
| Viner | 0 | 32 | 42 | upright, arms out |
| Slasher | 64 | 96 | 44 | bulkier, hooked arms |
| Hive Guard | 128 | 160 | 46 | spindly, many arms (reads more like a striker than a tank: the owner's sheet order is followed) |
| Scythe | 192 | 224 | 45 | a tall curled stalk (reads heavy: sheet order followed) |
| Crawler | 256 | 288 | 20 | low and small |
| Spitter | 320 | 352 | 32 | small upright pod on a stem |
| Lobber | 384 | 416 | 48 | tall, two glowing bulbs held out |
| Mother Plant | 448 | 480 | 48 | tall, glowing trunk, root skirt |

Every unit has both frames.

**`hive_eggs`** (`assets/entities/hive_eggs.png`, 96×96, cells 32×32):
row 0 olive egg (0,0), cracked (32,0), hatched shell (64,0); row 1 the same
in blue (0,32), (32,32), (64,32); row 2 the grey egg (0,64); (32,64) and
(64,64) are empty. **Pods** use the olive egg (0,0), and the cracked olive
egg (32,0) once fed and ripening. The blue eggs stay with the wild troid
eggs; the grey egg (the old larva) is no longer used.

**`hive_structures`** (`assets/structures/hive_structures.png`, 256×32,
cells 32×32): pink crystal cluster (0,0), green blob (32,0), magenta blob
(64,0), red blob (96,0); (128..224, 0) are empty.

| Structure | Art | Note |
|---|---|---|
| Seed launcher (the old Resin Spire, `egg_launcher`) | crystal (0,0) | as today |
| Hive Node | green blob (32,0) | the old heart's art |
| Research structure (`evolution_chamber`) | red blob (96,0) | as today |
| Biomass pool | `colony_structures` (192,64), the violet blob | as today |
| Plant wall | **missing**. Uses `flora` (192,0), the green cactus | |
| Plant wall stump | **missing**. The same cactus tinted dark | |
| (spare) | magenta blob (64,0), the old egg cluster | unused |

**Lichen**: no new tile art. `hive_resin` keeps the `tiles_dungeons`
floor variants (320..416, 192).

## Design

### a. Types

The eight units are doctrine `types`, replacing the six. One crew body,
`xeno_crew` (sprite at x=0), serves all eight: each type's `sprite_dx` is
its cell (0, 64, 128 ... 448), so the factory draws it with no Go change.
Every type is morph `crawler` (there are no fliers; see g). Stats
(absolute, adult), with today's benchmarks:

| Type | dx | HP | Str | Dex | AC | Attack | Init | Role | Tasks | Unlock |
|---|---|---|---|---|---|---|---|---|---|---|
| crawler | 256 | 8 | 6 | 12 | 5 | 1d4 | 10 | crawler | none (self-defence) | start |
| viner | 0 | 14 | 8 | 12 | 6 | 1d4 | 10 | worker | chop, mine, dig, haul, convert, craft, research | start |
| slasher | 64 | 22 | 11 | 12 | 9 | 1d6 | 10 | worker | the Viner's plus build; work ×1.1 | start |
| hive_guard | 128 | 32 | 16 | 12 | 12 | 2d6 | 12 | guard | attack | `hive_guard_graft` |
| scythe | 192 | 16 | 14 | 18 | 8 | 1d10 | 7 | hunter | attack | `hive_scythe_graft` |
| spitter | 320 | 18 | 10 | 14 | 8 | spit gland 1d10, range 6 | 14 | spitter | attack | `hive_spitter_graft` |
| lobber | 384 | 26 | 12 | 14 | 10 | lob gland 2d8, range 9 | 18 | spitter | attack | `hive_lobber_graft` |
| mother_plant | 448 | 120 | 10 | 10 | 14 | lob gland | 20 | mother | none (rooted) | `hive_mother_graft` (beyond the first) |

Crawler weakest; Viner today's drone; Slasher tougher; Hive Guard today's
warrior; Scythe fast and fragile with the most damage per time (1d10 at
initiative 7 against the guard's 2d6 at 12); Spitter today's spitter, now
slow; Lobber longer range and harder hit, slower still; Mother Plant very
durable, immobile, ranged.

The old jobs land: **patrols that make contact** (which gates raids) go to
Scythes; **digging rock** so lichen has floor goes to Viners and Slashers
(`dig` is in their tasks; the excavate rung's roles become `worker`).

Two new type fields: `rooted` (the body never walks: `WorkerComponent.Rooted`,
checked in `MoveTowardsTarget` and by the attack handler, which gives up on
a target out of range) and `needs: false` (no hunger or sleep: a rooted
body cannot walk to a pool). Old saves: `type_aliases` in the doctrine map
a body's old type to the nearest new one (drone → viner, scout → scythe,
warrior → hive_guard, hunter → scythe, burrower → slasher, spitter →
spitter), for living bodies and for a presence's `units`.

### b. Maturing replaces egg laying

A type lists its edges: `matures_into` on the source; the target carries
`mature_cost` (biomass) and `mature_ticks` (the pod's ripening time) and
`unlock`. A **mature order** names the unit, the target type and a tile:

1. **The walk.** `Orders.Mature` is a deploy (`DeployRequest`) with `As`
   the doctrine's pod blueprint and a new `Into` (the target type): the
   unit walks onto the tile and, after a few ticks there, is replaced by a
   **pod** carrying its identity (`PodComponent`: from and into types, its
   name, its stable id) and its presence and settlement. The tile must be
   lichen (`floor`), so a pod is inside the nest.
2. **The haul.** The pod (`hive_pod`, the olive egg, HP 20, attackable) is
   a crafting station; a recipe `hive_pod_<target>` per target has the
   biomass cost and a new `feed_station` flag: a worker carries the cost
   there and works it briefly, and the pod is marked fed (its sprite turns
   to the cracked egg). The director's `pods` rung orders the feed on every
   unfed pod; it is in no take-over group, so it runs in a player's hive
   too ("workers take the biomass to it").
3. **The emerge.** A fed pod ripens for the target's `mature_ticks`, then
   the unit emerges on the pod's tile as the target type: a new crew body
   typed by the factory, with the old body's name and stable id.
4. **Destroyed.** A pod is a body with health; killed, the unit is lost.
5. **Cancel.** The cancel order on a pod (or `CancelPod`) puts the unit
   back as its old type on the tile and drops the delivered biomass there
   when it was fed. An unfed pod's feed in progress fails and its carrier
   takes the biomass back to storage (the existing missing-station path).

A Lobber maturing into a Mother Plant roots where its pod stood. Pods count
as bodies (the cap, reconcile) under their target type for the director.
The six `hive_egg_*` recipes, the larva and the per-type egg orders go.

### c. Mother Plants spawn Crawlers

The settlement block's `larvae` becomes `spawn`: `{ "type": "crawler",
"from": "mother_plant", "every_ticks": 250, "cost": 1, "cap": 10,
"per_node": 10, "node": "hive_node" }`. Each standing Mother Plant spawns a
Crawler on an open lichen tile beside it every `every_ticks` while the
nest's bodies (every body of that settlement on that world, pods
included) are under the cap, taking `cost` biomass from a pool; with none,
it waits. The cap is `cap + per_node × hive nodes`, and never above the
site's capacity (the number Tier 1 grows to), so a loaded level never
outgrows what the abstract step will hold. Materialise places enough Hive
Nodes for its population to fit under the cap, so a hive that grew while
frozen lands with the nodes its size implies.

### d. If the Mother Plant dies

The nest lives while bodies remain; no Crawlers spawn; a Lobber can still
mature into a new Mother Plant (the Mother Plant's `unlock` gates only a
plant beyond the first: `unlock_beyond: 1`). A nest with no bodies is wiped
out as today.

### e. Structures

- **Biomass pool**: stays.
- **Hive Node** (`hive_node`, new): a buildable on lichen; +10 to the cap.
- **Research structure**: `evolution_chamber` keeps its id (it is in saves
  and in every research entry's `required_building`) with a new name. The
  tree is rebuilt around the roster, twenty entries at Phase E2's costs and
  positions, so the launcher range still grows on the same day:

  | # | New entry | Cost | Effect | Old entry it replaces |
  |---|---|---|---|---|
  | 1 | `hive_guard_graft` | 25 | unlock Hive Guard | `hive_warrior_brood` |
  | 2 | `launcher_range_1` | 40 | seed range +15 | same |
  | 3 | `hive_scythe_graft` | 60 | unlock Scythe | `hive_hunter_brood` |
  | 4 | `launcher_range_2` | 80 | seed range +20 | same |
  | 5 | `hive_lichen_flow_1` | 60 | lichen rate +0.5 | `hive_resin_flow_1` |
  | 6 | `hive_viner_vigour` | 60 | Viner work and health ×1.25 | `hive_drone_vigour` |
  | 7 | `hive_guard_bark_1` | 80 | Hive Guard health ×1.25 | `hive_warrior_carapace_1` |
  | 8 | `hive_spitter_graft` | 90 | unlock Spitter | `hive_burrower_brood` |
  | 9 | `hive_lobber_graft` | 100 | unlock Lobber | `hive_spitter_brood` |
  | 10 | `hive_plant_walls` | 100 | unlock plant walls | `hive_wing_membrane` |
  | 11 | `hive_scythe_thorns_1` | 100 | Scythe str ×1.25 | `hive_hunter_talons_1` |
  | 12 | `hive_guard_bark_2` | 120 | Hive Guard health ×1.25, str ×1.2 | `hive_warrior_carapace_2` |
  | 13 | `hive_scythe_thorns_2` | 120 | Scythe str ×1.2, health ×1.25 | `hive_hunter_talons_2` |
  | 14 | `hive_lichen_flow_2` | 120 | lichen rate +0.5 | `hive_resin_flow_2` |
  | 15 | `hive_mother_graft` | 120 | a second Mother Plant | `hive_scout_eyes_1` |
  | 16 | `hive_slasher_sinew_1` | 120 | Slasher work ×1.25 | `hive_burrower_mandibles_1` |
  | 17 | `hive_spitter_acid_1` | 120 | Spitter str ×1.25 | same id |
  | 18 | `hive_lobber_sap_1` | 140 | Lobber str ×1.25, health ×1.25 | `hive_scout_eyes_2` |
  | 19 | `hive_slasher_sinew_2` | 140 | Slasher work ×1.25, str ×1.2 | `hive_burrower_mandibles_2` |
  | 20 | `hive_spitter_acid_2` | 140 | Spitter str ×1.2, health ×1.25 | same id |

  Old ids go to `tech_aliases` (old → new), so an old save's known techs
  carry over; Phase B's `tier_advanced` / `tier_elite` point at the new
  unlocks.
- **Seed launcher**: `egg_launcher` keeps its id and rules (a great nest
  fires at other worlds on its cooldown; a destroyed one regrows); its name
  and the alerts say seeds, not eggs.
- **Plant walls** (`plant_wall`, new): a buildable wall on lichen, unlocked
  by `hive_plant_walls`. It regrows health slowly; destroyed, it leaves a
  stump (`plant_wall_stump`) that grows back into a wall. Data:
  `settlement.walls`.
- **Gone**: `hive_heart` and `egg_cluster` (and `hive_larva`). Their
  blueprints stay so old saves load; materialise removes a settlement's
  hearts, clusters and larvae. The Mother Plant is the centre. The
  `hive_nest` / `hive_core` stamps stay terrain only (stamps place no
  entities), laid with lichen; their rooms are kept for the egg clusters'
  old places to read as clearings round the Mother Plant, and the plant
  walls the director grows are the nest's defence.

### f. Start

Every hive presence begins as a Mother Plant on the landing point with a
few bodies and some biomass. The doctrine's `found` list
(`["mother_plant", "viner", "viner", "viner", "viner", "crawler",
"crawler"]`) is the order a new presence's bodies take: a player's run
starts with all seven and 30 biomass. A rival's arrival (population 3)
and a seed's landing (population 2) are Tier 1 numbers that the pace
rests on, so they take the head of the list: a rival lands as a Mother
Plant and two Viners, a seed as a Mother Plant and a Viner, and the
Crawlers follow from the plant. (Flagged: the brief's seven bodies for
every arrival would move the pace.)

### g. Naming

"Resin" becomes "lichen" wherever the player reads it (tile, order,
research, descriptions). The tile id `hive_resin` stays (it is in saves,
maps and stamps), as do research and blueprint ids where saves name them.
The unit the owner's first draft called Launcher is the Lobber; the
structure that fires seeds keeps a launcher name.

Hidden identity: one morph (`crawler`, the single hidden name "Xenos",
draft: the owner's to choose); the flier morph and `morph_by_scenario` go,
so there is no counterpart swap. The top stage keeps its seen name "great
nest". Seen names never say "hive": the Hive Guard is seen as "Xeno Guard"
and the Hive Node's blueprint is named "Xeno Node" until the owner names
them; the type's `name` ("Hive Guard") is B+'s.

### h. Scenarios

The smaller change that keeps both scenarios playing as threats: **the wild
life cycle stays and is re-skinned**, since every scenario, history hazard,
quest and objective names the wild blueprint ids. A wild xeno: pod (the
olive egg) → Crawler → Scythe → Hive Guard. A wild troid: pod (the blue
egg) → Crawler → Spitter → Lobber, the last two ranged (the stage scripts
shoot when the body holds a ranged weapon), no longer flying.

### i. The director and the abstract step

New director rung `mature` (the typed grow rung's place): with a `type`,
mature a body into it while that type is under `min + share × bodies`;
without, the type most under the stage's mix. It picks the idle body
nearest the centre of a type that matures into the target, when the stock
covers the cost and the reserve, and orders the pod where the rung says:
`site: "here"` (where the body stands, on lichen), `"ring"` (a free lichen
tile on a ring `ring` out from the Mother Plant: the ranged line's posts)
or `"centre"` (the Mother Plant's place: a new one when none stands).

The ladder: feed pods; Viners (from Crawlers) to 2 + 0.35 × bodies; forage;
haul; lichen; pools; a Slasher (the builder) to 1 + 0.1 × bodies; Hive
Nodes while the bodies are at the cap; guard posts (Hive Guards, Spitters,
Lobbers); the research structure; evolve; the rest by the stage mix
(Spitters and Lobbers on the ring); plant walls on a ring round the Mother
Plant from the nest; a new Mother Plant when none stands; the spire;
launch; Scythe patrols (contact); excavate (Viners and Slashers dig); raids
(Hive Guards and Scythes); hunt.

The abstract step keeps its stages, pace and launch rules: the stage mixes
name the new types; a body's `cost` is its biomass from a Crawler (the
spawn cost plus every edge on its path: a content test holds them equal);
the larva tally goes; a shot takes Crawlers, then Viners. Expected: the
pace test and the history-dump table identical to `dev`.

### j. The playable hive

From the doctrine's `interface` block:

- A **Mature** section in the unit modal: the unit's edges with their
  costs (locked ones say so); choosing one turns the cursor into a
  placement (cursor mode `mature`); the click orders the pod there.
- The **Mother Plant's** unit modal shows a spawn line: bodies against the
  cap, nodes, and whether it is spawning, at the cap or out of biomass.
- The take-over toggles regrouped for the new rungs, on the world panel
  and the Hive Node's panel (the heart is gone).
- The seed launcher aimed as the Spire is today.
- Resources: biomass, and the brood against its cap in place of larvae.

## Order of work

Each step committed with `go build ./...`, `go vet ./...` and
`go test ./...` passing.

1. This plan and the art survey.
2. Types, sprites, stats and tasks; `rooted`, `needs`; old saves' bodies
   and units mapped through `type_aliases`.
3. Pods and maturing: the order, the pod, the feed, the emerge, cancel;
   tests for the walk, the haul, the emerge, a destroyed pod and a cancel.
4. The Mother Plant: spawning, the cap, Hive Nodes, the start (`found`);
   larvae gone. **Report.**
5. Structures: the research structure and rebuilt tree, the seed launcher,
   plant walls that regrow, the lichen rename, the stamps.
6. The director ladder and the abstract mapping; the pace check.
7. Scenarios (the re-skinned wild cycle) and hidden naming (one morph).
8. The playable hive's interface.
9. Soaks (`make soak-hive`, `make soak-hive-run`, the full `make soak`),
   thresholds re-read and rewritten with reasons; a vmtest script (every
   unit in both frames, a pod, a Mother Plant spawning to its cap, a Hive
   Node raising it); docs (`factions.md`, the player page, `todo.md`).
   **Report.**

## Open questions (for the owner)

1. **Spawn cost.** A Crawler costs 1 biomass from the pools (default).
   Free instead?
2. **What the cap counts.** Every body of the hive on that world, pods
   included (default), or Crawlers only?
3. **Start numbers.** One Mother Plant, four Viners, two Crawlers, 30
   biomass for a player's run; a rival and a seed take the head of that
   list (their Tier 1 population). Seven for every arrival instead (moves
   the pace)?
4. **The hidden name.** "Xenos" kept as the one hidden name; seen names
   "Xeno Guard", "Xeno Node". The owner's to choose.
5. **Sheet order.** Cell 3 (spindly, many arms) is the Hive Guard and cell
   4 (a tall curled stalk) the Scythe, by the brief's order; the art reads
   the other way round. Swap?
6. **Plant wall art.** None exists; the flora sheet's cactus stands in.
7. **Mother Plant research.** Replacing a lost Mother Plant needs no
   research; a second one does. Or always free, or always gated?
8. **Every name** (units, structures, research, panel words) is a draft.

## Riskiest assumptions

- **Pods through deploy and craft.** The pod reuses the deploy walk and the
  craft's material haul. If a worker's feed craft cannot path to a pod
  (blocked by bodies standing round it), the pod waits; the director
  re-orders it after the stuck timeout.
- **Rooted bodies.** Everything that moves a worker must go through
  `MoveTowardsTarget` (or check `Rooted`); a missed path lets the Mother
  Plant walk. Wander and self-defence are the ones to watch.
- **The cap and capacity.** Bounding the live cap by the site's capacity
  keeps reconcile and Tier 1 agreeing; a level where nodes are destroyed
  while frozen bodies exceed the cap only stops spawning, it never culls.
- **The pace.** The tally changes (costs, no larvae) must not reach
  `population` or a random draw.
- **Old saves.** A `dev` save holds drones, larvae, a heart: the aliases
  and materialise's clean-up must turn it into a nest with a Mother Plant
  (placed when none stands) without losing its bodies.

## As built

### Steps 2 to 4: types, pods, the Mother Plant

Built together and committed together: the six old types, the egg recipes
and the larvae were each holding the others up, so no state between them
passed the tests on its own.

- **Types.** The eight types are in `hive.types` as planned (one crew body,
  `xeno_crew`, at each type's `sprite_dx`; every type morph `crawler`). New
  type fields: `rooted`, `no_needs`, `work` (the Slasher's 1.1),
  `matures_into`, `mature_cost`, `mature_ticks`, `unlock_beyond`. Doctrine
  fields: `type_aliases` (old types to new, applied to a presence's units
  in `NormalizeUnits` and to living bodies on materialise, which replaces
  an old-typed body with a crew body of the new type on its tile),
  `found`, `keep_types`, `economy_types` (Crawlers, then Viners).
  `WorkerComponent.Rooted` stops `MoveTowardsTarget`, `TryStep` and the
  colonist swap; the attack handler lets a rooted body's out-of-range
  target go. The Lobber's `lob_gland` (2d8, range 9) is a new natural
  weapon.
- **The tree was rebuilt in step 2, not step 5**: every type's `unlock`
  names an entry, so the tree had to exist first. Twenty entries at the old
  costs and walk positions (the table in e). Old ids are `tech_aliases`;
  `upgradedType` and `ConversionRate` read through the aliases, so an old
  save's upgrades still apply. **No entry sets `evolved`**: the new sheet
  has two frames per unit and no evolved frame, and the factory's evolved
  shift (two cells along) would draw the next unit. The old
  stage-3-follows-stage-2 test went with it.
- **Seen names**: as the types' names except the Hive Guard ("Xeno
  Guard"). The campaign test that a seen name ends with the morph's name
  now checks only that it never says "hive"; the type's `name` (the
  owner's "Hive Guard") is B+'s.
- **Pods.** As planned. `DeployRequest.Into` makes a deploy a pod
  (`workerai/deploy.go` gives the pod a `PodComponent` and the unit's
  stable id); `Orders.Mature` (`orderMature`, `internal/game/hive_pods.go`)
  checks the edge, the research (`Doctrine.CanMature`) and the floor; the
  pod (`hive_pod`, the olive egg) is a crafting station; recipes
  `hive_pod_<type>` carry `feed_station` and the target's cost; a feed
  finishing calls `workerai.OnStationFed`, which marks the pod fed, sets
  its ripening and moves its sprite to the cracked egg (`settlement.pod`:
  blueprint, walk-in ticks, floor, `fed_dx`). `stepHivePods` ripens and
  opens pods. A feed whose pod is gone hands back what it carried and puts
  down what it had delivered (deliveries are taken from the bag on
  arrival, so without this they vanished). `cancelPod` is the cancel;
  the player's cancel order on a pod comes with step 8.
- **Pods count as bodies**: `hiveBodies` includes them (as their target
  type), so reconcile, the cap and the director agree.
- **The Mother Plant.** `settlement.spawn` replaced `larvae`
  (`stepHiveSpawn`, `internal/game/hive_mother.go`): spawning searches out
  to three rings round the plant, since Crawlers idle where they stand and
  eight neighbours fill at once. The cap is `min(10 + 10 × nodes, site
  capacity)`; materialise places `NodesFor(population)` Hive Nodes. The
  heart, the egg clusters and the larvae are gone from the doctrine; their
  blueprints stay for old saves and `clearOldHive` removes a settlement's
  on materialise. The first Mother Plant is placed on the centre.
  `egg_share` is 0: a presence materialises as working bodies only.
- **Feeding is the pod's own, not a rung.** The plan had a `pods` rung in
  no take-over group; the doctrine rule that every rung has a group (so
  "I run this world" stops the director entirely) refused it. Instead an
  unfed pod posts its own feed into its settlement's queue every 30 ticks
  (`orderPodFeed`), like a build site asking for its materials: a pod
  ripens whoever ordered it and whatever the player has taken over.
- **The director**: rungs `mature` (with a type, or by the mix among
  `only`; sites `here`, `ring`, `centre`; `keep`), a `when_full` build rung
  (the Hive Node), and a guard's `reach` (the ranged line shoots what
  comes within 9 and holds its place). `keep: 2` came from a live run in
  which every Viner went into a pod and nothing was left to feed them: a
  worker goes into a pod only while two others of its role stay out. The
  new ladder is in the doctrine; step 6 tunes it.
- **A nest always lands with its Mother Plant**: `Doctrine.EnsureKeep`
  turns one of an old save's (or a frozen nest's) economy bodies into a
  Mother Plant on materialise when it has none, standing in for the Lobber
  that would have rooted one while it was away.
- **Built Kin structures carry their builder's settlement and presence**
  (`handleBuildTask`), which they did not before: the plant wall's regrowth
  (step 5, already in `hive_walls.go`) finds its walls by it.
- **The hive run's HUD** (needed for its tests now, not step 8):
  resources biomass, brood and cap (sources `brood`, `cap`) in place of
  larvae; the take-over switches on the world panel and the Hive Node's
  panel; "Lay Lichen". The lichen tile has a display `label` (the hover
  panel showed the raw id `hive_resin`, a hidden-identity leak on `dev`).
- **Checks.** `go test ./...` passes. `TestFactionPaceRivalOne` passes
  unchanged, and the history-dump faction table (`HFACTIONS=0,1,2,3
  HFSEEDS=1-6 HFCOLS=0,40,100,200,300`) is byte-identical to `dev`'s.

### Step 5: structures, the seed launcher, plant walls, lichen

- **Ids kept, names changed.** `evolution_chamber` is the Grafting Bed and
  `egg_launcher` the Seed Spire (both ids are in saves, in every graft's
  `required_building` and in the doctrine's `level.launcher`);
  `resin_bloom` is the Lichen Bloom; `hive_resin` reads "lichen" through
  the tile's new `label`. All draft names.
- **Seeds.** The launcher's rules are unchanged. What it fires is named
  by a new `mobility.payload_name` ("seed"), read by the Factions tab's
  fleet line, the hive run's status lines and the Star Map's inbound label
  (`Doctrine.PayloadWord`, "egg" when unset); the payload blueprint stays
  `xeno_egg` (display only).
- **Plant walls.** `plant_wall` (the Thornwall: the flora sheet's cactus,
  HP 40, AC 8) and `plant_wall_stump` (the same cactus tinted brown, not
  solid, HP 10) in `hive.json`; a buildable behind `hive_plant_walls`, on
  lichen, 3 biomass. `settlement.walls` (regrow 1 HP every 150 ticks; a
  stump grows back into a whole wall after 3000, waiting while a body
  stands in it); `stepHiveWalls` and the death hook `plantWallFell`
  (`internal/game/hive_walls.go`). The director's `walls` rung builds
  them on the ring 7 out from the centre (a build rung's new `ring`), up
  to the stage's count (8 at the nest, 16 at the great nest); the
  director's site check leaves the gaps that keep the nest connected.
- **Stamps.** `hive_nest` and `hive_core` stay terrain-only lichen rooms;
  their walls are `overgrown_stone_wall` in place of `eldritch_wall`, the
  nearest plant-like wall tile there is.
- **Husks** take an old save's hearts and clusters and the walls and
  stumps with the rest of a dead nest.

### Steps 6 to 8: the director, the abstract step, scenarios, the UI

Committed together (`7d5ae3e`); the soak's tuning touched all three.

- **The pace.** Unchanged, as planned: `TestFactionPaceRivalOne` passes,
  and the history-dump faction table (`HFACTIONS=0,1,2,3 HFSEEDS=1-6
  HFCOLS=0,40,100,200,300`) is byte-identical to `dev`'s at every step.
  Only the detail listing (`HFDETAIL`) differs: tech names, units by the
  new types, larvae 0.
- **What the soak changed.** A first 40-day hive soak grew every seed to
  its capacity but researched one graft in 40 days. Two causes: a pod's own
  feed order counted against the director's `max_open`, so a few unfed pods
  starved every other rung of orders (a feed is no longer the director's
  order: it does not use the budget); and the maturing rungs spent the
  biomass before the research rung was reached (the Grafting Bed and the
  evolve rung now come straight after the pools). Materialise also stood
  plant walls without their research: the stage's structures now go
  through `Doctrine.StageBuilt` (a buildable's `required_tech`), and the
  walls stand on their ring.
- **Scenarios: the wild cycle re-skinned**, the smaller change of the
  two: every scenario, hazard, quest and objective names the wild ids, so
  the ids and scripts stay and the blueprints change. A wild xeno is pod →
  Crawler → Scythe → Xeno Guard; a wild troid pod → Crawler → Spitter →
  Lobber, the last two carrying the spit and lob glands, and
  `stage2.basic` / `stage3.basic` shoot when the body has a ranged weapon
  (`ranged_attack_at`), else close in. The troid blueprints lose `flying`
  and `spacefaring` and gain `vacuum_resist` (troid outbreaks roll on
  asteroid maps). Wild names: Wild Seed Pod, Wild Blue Pod, Wild Crawler,
  Wild Scythe, Wild Xeno Guard, Wild Spitter, Wild Lobber (drafts).
- **Hidden name.** One morph (`crawler`, "Xenos", draft); the flier morph
  and `morph_by_scenario` are gone, so a troid world's alerts and Legends
  lines say "Xenos" and its Star Map tag is `XENO`. Every hive blueprint,
  the old troid crew body too, is morph `crawler`.
- **The UI** (step 8, built here because its tests needed the director's
  shape): the unit modal's `mature` section, `CursorModeMature`, the
  cancel order on a pod, the Mother Plant's spawn line (in its unit modal,
  not a separate panel: the Mother Plant is a unit), the resources brood and
  cap, the take-over switches on the world's panel and the Hive Node's. The
  Seed Spire is aimed as the Resin Spire was.

### Step 9: soaks, vmtest, docs

- **The hive soak** (`make soak-hive`: ten seeds, 30,000 ticks, the
  found list on the start system, stance neutral). Its miss rule was
  re-read and one part rewritten: "laid an egg" became "a pod opened on a
  matured body" (there are no eggs; a pod opening is the rework's growth),
  the rest kept (lichen +0.05, population held, at most one starved).
  **No seed missed.**

  | Seed | Lichen 0 / 10k / 20k / 30000 | Pop start / end (cap; Tier 1) | Stage | Units at the end | Pods opened | Crawlers spawned | Peak pods | Nodes / walls | Biomass | Chops / hunts / hauls | First graft | Grafts | Great nest / spire / launch-ready / first launch tick | Launches | Starved | Cancelled |
  |---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|---|
  | 1 | 0.01 / 0.13 / 0.17 / 0.35 | 8 / 24 (24; 24) | 2 | crawler 3, mother_plant 1, slasher 8, viner 12 | slasher 7, viner 15 | 19 | 6 | 2 / 0 | 7 | 146 / 386 / 0 | 25320 | hive_guard_graft | 2250 / 7320 / 3000 / 7500 | 1 | 0 | 7 |
  | 2 | 0.01 / 0.13 / 0.22 / 0.29 | 8 / 22 (22; 22) | 2 | crawler 2, hive_guard 4, mother_plant 1, slasher 4, viner 11 | hive_guard 4, slasher 7, viner 14 | 17 | 6 | 2 / 0 | 50 | 145 / 337 / 0 | 6930 | hive_guard_graft | 2250 / 2940 / 3270 / 3750 | 0 | 0 | 9 |
  | 3 | 0.01 / 0.13 / 0.17 / 0.37 | 8 / 24 (24; 24) | 2 | crawler 3, hive_guard 4, mother_plant 1, slasher 4, viner 12 | hive_guard 4, slasher 7, viner 15 | 19 | 8 | 2 / 0 | 37 | 150 / 348 / 0 | 7320 | hive_guard_graft | 2250 / 5940 / 3000 / 6000 | 1 | 0 | 8 |
  | 4 | 0.01 / 0.09 / 0.18 / 0.35 | 8 / 24 (24; 24) | 2 | crawler 3, mother_plant 1, slasher 8, viner 12 | slasher 7, viner 15 | 19 | 5 | 2 / 0 | 17 | 145 / 0 / 0 | 24720 | hive_guard_graft | 3750 / 4410 / 4770 / 5250 | 0 | 0 | 8 |
  | 5 | 0.01 / 0.11 / 0.20 / 0.30 | 8 / 22 (22; 22) | 2 | crawler 3, mother_plant 1, slasher 7, viner 11 | slasher 6, viner 13 | 17 | 6 | 2 / 0 | 14 | 141 / 218 / 0 | 24630 | hive_guard_graft | 3000 / 3570 / 4020 / 4500 | 0 | 0 | 9 |
  | 6 | 0.01 / 0.13 / 0.22 / 0.35 | 8 / 24 (24; 24) | 2 | crawler 3, mother_plant 1, slasher 8, viner 12 | slasher 7, viner 15 | 19 | 6 | 2 / 0 | 43 | 146 / 329 / 0 | - |  | 2250 / 6600 / 3270 / 6750 | 0 | 0 | 9 |
  | 7 | 0.01 / 0.13 / 0.23 / 0.30 | 8 / 22 (22; 22) | 2 | crawler 3, mother_plant 1, slasher 7, viner 11 | slasher 6, viner 13 | 17 | 6 | 2 / 0 | 13 | 133 / 267 / 0 | 25110 | hive_guard_graft | 1500 / 6150 / 2520 / 6750 | 0 | 0 | 8 |
  | 8 | 0.01 / 0.10 / 0.14 / 0.33 | 8 / 24 (24; 24) | 2 | crawler 3, hive_guard 4, mother_plant 1, slasher 4, viner 12 | hive_guard 4, slasher 7, viner 15 | 19 | 6 | 2 / 0 | 36 | 147 / 278 / 0 | 6870 | hive_guard_graft | 3000 / 3690 / 4020 / 4500 | 1 | 0 | 7 |
  | 9 | 0.01 / 0.10 / 0.12 / 0.31 | 8 / 24 (24; 24) | 2 | crawler 3, hive_guard 4, mother_plant 1, slasher 4, viner 12 | hive_guard 4, slasher 7, viner 15 | 19 | 6 | 2 / 0 | 40 | 158 / 253 / 0 | 6780 | hive_guard_graft | 3000 / 3720 / 3750 / 4500 | 1 | 0 | 9 |
  | 10 | 0.01 / 0.13 / 0.16 / 0.28 | 8 / 22 (22; 22) | 2 | crawler 2, hive_guard 4, mother_plant 1, slasher 4, viner 11 | hive_guard 4, slasher 7, viner 14 | 17 | 8 | 2 / 0 | 47 | 143 / 194 / 0 | 7470 | hive_guard_graft | 1500 / 5970 / 2520 / 6000 | 1 | 0 | 7 |

  Measured against Phase E2's soak (hive_plan.md, as built): the same
  growth to the site's capacity (Tier 1's number) in every seed and the
  same lichen (+0.27 to +0.36, E2's resin +0.25 to +0.38); no starvation
  (E2: 6 bodies over three seeds); 22 to 25 pods opened and 17 to 19
  Crawlers spawned per seed; the
  first graft on 9 of 10 (E2's first evolve on 8 of 10), on days 9 to 10
  on five seeds; one graft in forty days, as E2. The great nest stands its
  Seed Spire on days 4 to 10 (E2: 8 to 27) and every seed fired by day 10
  (the first-launch column; "Launches" counts only seeds still in flight
  at the end). Plant walls stand on none: their graft is tenth in the
  walk.
- **The hive run soak** (`make soak-hive-run`: a hive run with the player
  doing nothing, 30,000 ticks live, then Tier 1 to day 150). Its rule (not
  lost inside the live forty days) is unchanged; "Eggs laid" counts pods
  now. **No run was lost.**

  | Seed | Bodies 0 / 10k / 20k / end | Units at the end | Eggs laid or pods | Biomass | Starved | Stage | Spire / first launch tick | Lost tick | Worlds live end / day 100 / end | Second world day | Lost / won day | Mirror hostile |
  |---|---|---|---|---|---|---|---|---|---|---|---|---|
  | 1 | 7 / 24 / 24 / 24 | crawler 8, mother_plant 1, slasher 4, viner 11 | 15 | 14 | 3 | 2 | 18150 / - | - | 1 / 2 / 3 | 82 | - / - | false |
  | 2 | 7 / 12 / 19 / 22 | crawler 7, mother_plant 1, slasher 4, viner 10 | 16 | 6 | 2 | 2 | 20970 / 21000 | - | 1 / 2 / 3 | 54 | - / - | false |
  | 3 | 7 / 20 / 24 / 24 | crawler 6, hive_guard 2, mother_plant 1, slasher 4, viner 11 | 21 | 11 | 0 | 2 | 18150 / 18750 | - | 1 / 2 / 4 | 64 | - / - | false |
  | 4 | 7 / 20 / 24 / 24 | crawler 8, mother_plant 1, slasher 4, viner 11 | 15 | 1 | 0 | 2 | 17970 / 18000 | - | 1 / 2 / 4 | 43 | - / - | false |
  | 5 | 7 / 22 / 22 / 22 | crawler 7, mother_plant 1, slasher 4, viner 10 | 14 | 6 | 4 | 2 | 18330 / 24000 | - | 1 / 2 / 3 | 50 | - / - | false |
  | 6 | 7 / 24 / 23 / 24 | crawler 3, mother_plant 1, slasher 8, viner 12 | 24 | 35 | 0 | 2 | 19380 / 19500 | - | 1 / 2 / 3 | 52 | - / - | false |
  | 7 | 7 / 22 / 21 / 22 | crawler 7, mother_plant 1, slasher 4, viner 10 | 14 | 6 | 0 | 2 | 19440 / 19500 | - | 1 / 2 / 3 | 50 | - / - | false |
  | 8 | 7 / 24 / 24 / 24 | crawler 8, mother_plant 1, slasher 4, viner 11 | 15 | 21 | 3 | 2 | 20310 / - | - | 1 / 2 / 4 | 76 | - / - | false |
  | 9 | 7 / 17 / 24 / 24 | crawler 7, hive_guard 1, mother_plant 1, slasher 4, viner 11 | 18 | 1 | 0 | 2 | 6960 / 7500 | - | 1 / 1 / 2 | 48 | - / - | false |
  | 10 | 7 / 16 / 22 / 22 | crawler 4, mother_plant 1, slasher 6, viner 11 | 19 | 16 | 0 | 2 | 21390 / 21750 | - | 1 / 2 / 4 | 55 | - / - | false |

  Every run reached its world's capacity, fired, and held two to four
  worlds by day 150, its second on days 43 to 82. Four seeds starved 2 to
  4 bodies (Crawlers waiting by an empty pool while the stock was spent on
  pods): measured, not a threshold; a note for the owner's balance pass.
- **The full soak** (`make soak`, on `8ed0ecf`): every soak passes (the
  observer and expedition soaks, the autonz, hive and greyish soaks, and
  the hive, autonz and grey run soaks).
- **The merge with the autonz print materials.** The owner landed
  `claude/autonz-materials-3fc24b` on `dev` as one commit (`c50b5c1`, the
  same tree as that branch), and `dev` was merged into this branch
  (`2d312e5`). Five files conflicted, each with the two features side by
  side, and both were kept: `internal/campaign/doctrine_settlement.go` (the
  hive's `mature`, `when_full` and `ring` beside the autonz' `reforge`),
  `internal/director/director.go` (`Orders.Mature` beside `Orders.Reforge`,
  the mature rung beside the reforge rung), `internal/director/director_test.go`
  and `internal/game/director_orders.go` (both methods),
  `internal/game/hive_run_soak_test.go` (the pods column beside the deaths
  column). The print materials apply only to a doctrine that declares
  materials, which the hive does not. On the merged tree: build, vet and
  `go test ./...` pass; `TestFactionPaceRivalOne` passes and the
  history-dump faction table is byte-identical to the new `dev`'s and the
  old; `make vmtest-all` passes all 45 scripts (`dev` brought one more);
  the full `make soak` passes, the hive soak's rows identical to the run
  before the merge.
- **vmtest.** `vmtest/scripts/hive_rework.jsonl` (new): a hive run on seed
  777; the start (a Mother Plant, Viners, Crawlers, cap 10); the brood
  spawned to the cap of 10 and held there; a Hive Node raising the cap to
  20 and the bodies passing 10; a Crawler in a pod; the eight types in a
  row in sheet order, paused, in frame 1 and (`hive frame`) frame 2. New
  debug verb `hive` (`roster`, `frame`, `mature <type>`, `node`, `biomass
  <n>`) and the `faction` state's `pods`, `nodes`, `cap`. The old hive
  scripts were updated (the heart's panel is the world's, larvae are brood
  and cap, the drones are Viners, the troid morph is gone);
  `factions_hive`'s three-day check now asks for a body matured, since a
  nest built from its record already has more lichen than its rung wants.
  `make vmtest-all`: all 44 scripts pass.
- **Docs.** `docs/developer/factions.md` ("The hive's creatures", "The hive
  as a settlement", the doctrine sample, the interface block), the player
  page `docs/player/xenos_and_troids.md` (since renamed `the_hive.md`; then "Xenos": the plant nest, and
  the spoiler half for the new roster, maturing, the cap, the run's
  Mature panel), the player pages that link it, `docs/brainstorm/todo.md`.

## After the rework: the hive named openly (2026-11-27)

The owner's decision: the hive is no longer a hidden identity to discover
but "a literally aggressive weed that spreads from planet to planet by
launching their seeds (formerly eggs)", still called the hive. Built on
`claude/hive-scenarios-e1d4af`:

- **Hidden identity removed** (g above is superseded): no seen names, no
  `hiddenFaction`; the morph keeps only the blueprint prefix `xeno`, so
  every name is the doctrine's ("Hive", `HIVE`); bodies carry their type's
  name (the Hive Guard), the node is the Hive Node. Phase B+ is dropped.
- **Scenarios** (h above is superseded): each wild scenario has a wild
  Mother Plant on a lichen patch (`wild_patch`, `internal/game/wild_patch.go`)
  spawning its line's Crawlers to a cap of 8; the xeno line roams and
  raids, the troid line holds its ground; the objective is the plant. No
  wild body lays eggs. See factions.md, "Scenarios: the wild Mother Plant".
- **History** reads as an invasive plant (drafts); a dead hive or a
  consumed world leaves the `dead_growth` stamp (grey ground, dry stems,
  dead pods).
- **Names** (drafts): stages seedling, thicket, overgrowth; second and
  third hives the Ash Thicket, the Red Bramble, the Hollow Briar; the
  race's people Plants; the wild Hive Guard. The player page is
  `docs/player/the_hive.md`, with no spoiler half.

