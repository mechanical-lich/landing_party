# TODO

Two parts. "What is left" is a survey of every plan in this folder
against what is built, made 2026-12-22 against `dev` (c42141b). The sections
after it ("Older open notes", "Verify", "Done") are the earlier list,
audited 2026-10-29 against `dev` (d3f4e56) and added to since; they were
not re-audited for the survey, so some of their items may be done.

## What is left (2026-12-22)

A survey of every plan in this folder against what is built, made
2026-12-22 against `dev` (c42141b) by reading all 45 files and checking
stages against the code. It replaces the survey of 2026-12-20. Where a
plan's own status line disagrees with its "As built" sections or the code,
the code was taken; those plans are listed under "Plan text that is out of
date".

### In flight (2026-12-23)

- Ship combat, stage 1 (`ship_combat_plan.md`): part 3a (aiming and who comes)
  is merged on `dev` (4efb24b). Part 3b (the beam lance and torpedo tube,
  armour, the warship crew's suits, the emergencies in one list, the Field
  Manual's page) is built and approved on
  `claude/ship-combat-piece3-30056c` (2026-12-23, "As built (stage 1, piece
  3b)"), with "somebody down" shown at any time; the full set has not run on it.
  Stage 1 is complete once it merges. Stage 2 (they open fire) and stage 3
  (losing) wait on the owner's word; the coordinator's note is that losing
  should follow soon. One older observation stays open: what attacking a neutral
  ship costs beyond that faction turning hostile.
- The airlocks' open questions are answered (2026-12-23): refill time by room
  size and only airlock doors passing air are confirmed as built; no change
  at a launch, the player builds an airlock door aboard; grouping is dropped
  for now ("Drop it for now"). See `ship_stations_plan.md`, "Airlocks: the
  open questions answered".
- Wounds stage 3 (sickness): the owner approved the design note's twelve
  recommendations (2026-12-23). Piece 1, feeding the downed, is merged
  (652adce), and piece 2, sickness (Blood fever, Radiation sickness; cc7a274).
  Piece 3, medicine, is merged (d4b9377); its full set passed on 3faeec0. Piece 4,
  sick worlds, is built on `claude/sickness-piece4-ff1d61`, approved with its eight
  choices, and its full set passed on 033df56 (2026-12-26). It is not merged: the
  owner wants piece 5 on the same branch ("Let's do 5 in the same branch"), so both
  merge together. Piece 5, food (Gut rot and Underfed), is built there and approved with
  its four recommendations (2026-12-26), two of them built after: safe raw food first,
  and a warning before starving (`wounds_sickness_plan.md`, "As built (stage 3, piece
  5: food)"). The full set passed on 3eb3901. Stage 3 is built on this
  branch, ready to merge, waiting on the owner.

### Pick up here

1. On the owner's word, 2b stage 3 (failing, the reserve, the emergency
   suit-up).
2. On the owner's word: people work the airlock, stage 2 (outside at
   home).

### Finished

Every stage built; only small leftovers or balance notes remain, listed in
each plan.

- Ships and travel: `getting_a_ship_plan.md` (five stages),
  `multiple_ships_plan.md` (six stages and the one-list follow-up; see
  below for its decisions with no stage), `ftl_travel_plan.md` (six),
  `remote_command_plan.md`, `expedition_setup_plan.md` (five),
  `enviro_outfit_plan.md`, `radiation_avoidance_plan.md`.
- Galaxy and lore: `pregenerated_galaxy_plan.md`, `gate_network_plan.md`
  (seven steps), `lore_plan.md` (steps 1 to 5; step 6 went to the factions
  work), `lore_content_plan.md` (eight steps), `station_plan.md` (nine).
- Factions: `enemy_factions_plan.md` (phases A to F; B+ dropped),
  `hive_plan.md` and `hive_rework_plan.md`, `autonz_plan.md` and
  `autonz_materials_plan.md`, `greyish_plan.md`,
  `playable_races_plan.md` (six steps), `rival_selection_plan.md`.
- Colony: `farming_plan.md` (four stages), `day_length_plan.md` (four),
  `physical_storage_plan.md` (seven steps), `tutorial_plan.md`,
  `tutorial_lives_plan.md`.
- Tools and early work: `vmtest_plan.md`, `vmtest_mlge_plan.md`,
  `conversion_plan.md`, `audio.md`.
- Superseded, not to be built: `campaign_objectives_plan.md` (its content
  was to carry over as the direction's Aims).
- Notes, not plans: `faction_rules.md`, `setting_lore.md`,
  `design_decisions.md`, `ship_stations_art.md`.

### Started, with stages left

| Plan | Built | Left |
|---|---|---|
| `ship_stations_plan.md` | 1 (departments and beds); 2a (the bridge and the Engineer); 2b build stages 1 and 2 (air, life support); rival ships sealed and airlocks (decision 36); people work the airlock, stage 1 (6bd98d5) | 2b build stage 3 (failing, the reserve, the emergency suit-up); airlock stage 2 (outside at home), on the owner's word; stages 3 to 6 (cryo and sick bay; science bay and computing; transport, shuttle bay and cargo hold; armoury and brig); the Captain (a design note of its own, after ship combat) |
| `ship_combat_plan.md` | stage 1, piece 1 (49c3a4f): Ship Gunnery, the autocannon, munitions, the Gunner, firing on an empty ship; piece 2a (2f53462): the fight; piece 2b (9bd58fc): what breaks aboard, the Engineer mending, the warning before fighting a neutral ship; piece 3a (4efb24b): aiming, a Gunner for every gun, the Pilot and Sensors officer | stage 1, piece 3b (the other guns, armour, the suits, the emergencies, the manual's page; built, not merged, see "In flight"); stages 2 to 5 (they open fire; losing; they work their ship and come aboard; more than one ship a side) |
| `wounds_sickness_plan.md` | 1 (wounds and the Medic), 2 (infection, marks, death); a vacuum wound kind, from ship stations 2b | 3 (sickness: designed and answered 2026-12-23; piece 1 of 5, feeding the downed, merged (652adce); piece 2, sickness, merged (cc7a274); piece 3, medicine, merged (d4b9377); pieces 4, sick worlds, and 5, food, built and approved, on one branch, the full set passed on 3eb3901, ready to merge); 4 (greys, hive bodies, animals); 5 (sick bay and Surgeon, wounds from a ship hit, the rest tied to other plans) |
| `materials_plan.md` | 1 to 4 | 5 (the greys' chains); the reactor's power role; smelting loss |
| `derelicts_corruption_plan.md` | 1 (looks), 2 (decay in play), ships adrift (built under getting a ship) | the rest of 3 (stations in orbit as places to board); 4 (corruption in play); 5 (stories); 6 (corruption that travels, claiming a station); 7 (ships that came back wrong) |
| `hull_breach_plan.md` | 1 (patch and suit up); 3 (air), built under ship stations 2b | 2 (suits for reaching things), partly covered since air applies on boarded and derelict decks; a recipe for space suits |
| `dismantling_plan.md` | 1 and 2 | 3 (rivals stripping wrecks, breaking up a whole ship: "later, if wanted") |
| `colonist_lives_plan.md` | 0 to 4 and the after-play changes | found humans (wait on outposts) |
| `multiple_ships_plan.md` | all stages | decisions with no stage: a ship can be lost and the run goes on (4); a run with no ship left (7, partly); scrap or ground a ship (8); a ship changing owner from the player to a faction; a ship the player abandons becoming a derelict; being joined by a ship (waits on civilizations) |
| `simulation_direction.md` | step 1 (the reframe), 7 (the gate network), "later: Lives" | 0 (content variety), 2 (resource geography), 3 (minor factions), 4 (relations by nature), 5 (powers with an age), 6 (human outposts), 8 (motivations: the hook and a rival expedition's mission only), 9 (Aims), 10 (more minor kinds) |
| `content_variety_plan.md` | a few harmless animals (by farming stage 4) and the gate vault (by the gate network) | nearly all of it: the content net test, biomes, ground edges, look-only and new worlds, ruin styles, structures, hunters and guardians, station palettes, distribution |

### Not started

- `civilizations_plan.md`: 7 stages, art only. Waiting on it: being joined
  by a ship, surrender and prisoners on the ground, questioning and trading
  prisoners, a rival racing the player to their mission's target, trade
  with rivals, faction against faction on the campaign tier.
- No plan file yet: resource geography (direction step 2), human outposts
  (step 6; found humans and claiming a station wait on it), Aims (step 9).
- `brainstorms.md`: one idea, colonists soft-claiming nearby tasks of the
  same kind.

### What ship combat would unblock

- Losing a ship, and a run that goes on with none.
- A rival boarding the player's ship.
- Anything that opens a breach in play: today nothing does outside the
  opening.
- Damage to the life support unit, the reason "failing" (2b build stage 3)
  exists; holes in rival ships; something to repair outside the player's
  own hull (airlock stage 2).
- The magazine and the torpedo rack, unused; the fight panel's art.

### Waiting on the owner's decisions

| What | Needs |
|---|---|
| The Captain | whether Charisma and Perception become stats; cover; what a hurt or dead Captain means |
| Content variety | all 14 of its questions have a default and no answer |
| Balance calls recorded and not answered | autonz (live conversion pace, slow research, relay pylon timing, the ore reserve and start kits); greys (ore scarcity and the beam, research pace with plastic); hive (spawn cost, the cap, start numbers); farming's three questions, put off to play testing |
| Small design points | what a stations stage 5 shipyard's upper deck stands on; a rival's saucer size by tier; `settlement_from` / `expedition_from` kept or removed |

### Plan text that is out of date

The plans the survey listed here were corrected 2026-12-23: status lines
rewritten, and dated notes beside text that is no longer true. Left as they
are:

- `faction_rules.md` says nothing is built from it, but the hive rework
  carried lore over from it. Whether that counts is the owner's to say.
- "Older open notes" and "Done" below still say "not yet merged" of work
  that is on `dev` (the factions phases, the station, the lore content and
  history). They were not part of the survey.

### Not settled by the survey

- Whether the two expedition seeds that never land in the full soak
  (`day_length_plan.md`: "Not yet looked into") were ever looked into.
- Whether the legacy single-level save path (`SaveSettlement`, `LoadSave`)
  can still be reached from the UI.
- Whether `stepHiveLarvae` and `DoctrineLarvae` are live or left over from
  before the hive rework.

### Small leftovers

- The content build-time tests (a 100 ms limit) fail under load and pass
  alone. Changing how they measure needs the owner's say-so.
- The New Expedition screen is full at 1152 by 800: Cancel ends 8 pixels
  from the bottom.
- A 32 by 32 Suit Locker is needed on `ship_stations.png`; the armoury
  locker stands in.
- The Ships tab's row is too long at 1152 wide since ship stations 2a
  added "drive N": it is cut off at "14 as(leep)".
- The tutorial's job help page (`data/tutorial.json`) should name the
  four ship jobs, in a tutorial pass of its own (ship stations decision
  21).
- An Engineer or Life support officer who chose the job seldom gives it
  up: each keeps it while the drive, the shield or the air is below full,
  and someone awake is always wearing the air. Suggested: each job counts
  the other's condition only while nobody holds the other job
  (`engineerWanted`, `lifeSupportWanted`). Put off by the owner,
  2026-12-22; see `ship_stations_plan.md`, "As built (stage 2b, build
  stage 2)".
- Datapads that name a derelict adrift were left out. They need a new
  datapad kind: a field on the datapad component naming the derelict
  (saved with the level's entities, so a change to the save), a rule for
  which sites' datapads name one, and the pick-up calling the find that
  scans and star charts use (`FindDerelict`).
- The Medic's job icon is drawn and nothing draws job icons; a lying
  look for a person who is down needs drawing code.
- The Shipyard icon (208, 48 on `icons.png`) is drawn and unused.
- Stars under a gantry's truss plates: fixed by the leftovers pass, but
  too faint to see in its frame; check in play.
- Someone already starving when the game was saved is not reported after the
  load.
- A downed person in the crowded start room can block the only way out for
  their carrier, who gives up and tries again for ever (wounds stage 1's crowd
  limit, seen again building sickness).
- A sick person's Day section says "Now: working" while they lie in bed.
- A locker filled from a loot table holds one of an item that does not stack,
  whatever the entry says ("2 to 5 medkits" is one; rations too). An entry can
  say `each` (medicine's does); the others wait on the owner.
- A ship wiped for good, a claimed ship from an older save: neither is
  carried over (saves are refused across versions by design).
- Fetching an item from a tile somebody stands on can put the person in
  the fetcher's bag, and they are gone from the level
  (`PickupItemFromTile` takes the first item or worker there). Older than
  the airlock work, which found it; not mended.
- People work the airlock, stage 1 (no art needed): somebody left idle in
  the doorway itself, not the chamber, holds the door open until they are
  sent on; flying robots work the doors, but their routes do not count the wait;
  shots pass through shut doors and walls, as everywhere in the game, and
  it shows more from the chamber.

- Someone who gets no route on a busy tick (ten are planned a tick) gives up
  that post until bedtime. A fight has them try again (ship combat 3a); outside
  one it is as before.
- Ship combat, stage 1: art wanted for the fight panel, a gun
  knocked out, a damaged drive and life support unit, and gun, hit and alarm
  sounds (stand-in: the rifle shot). Drawn and not wired: the loose debris.
  The structure panel widens to its
  longest line, and past about 50 letters its close button goes under the
  minimap at 1152 wide; the guns' panel wraps its lines, other panels do
  not.

### Housekeeping

- The full soak of `dev` ran on `fae8a7f` on 2026-12-20
  (`.claude/checks/fae8a7f/soak-full.log`): all eight pass. Against the
  last, on `9106aeb`: nobody died in the observer colonies, which now
  build digesters (nine seeds) and farm plots (four); their first
  research starts later on six seeds (seed 9: tick 2600, was 1250). The
  expedition's colonies make 34 to 40 builds, was 12. Grey scout seed 2
  had not left by the end of the run (it left at tick 75000 before),
  with more research and weapons made. The hive, autonz and run tables
  moved by their usual small amounts. `dev` needs another before it goes
  to `main`: ship stations 2a merged after `fae8a7f` (its quick soaks
  were identical to the baseline's).
- Test-made campaign folders left in `saves/campaign` beside the owner's
  saves by runs before the save-folder fix: `contact`, `expedition_11`,
  `hive`, `mirror`, `mirror_ship`, `observer_777`, `remote`, `walk`. Not
  deleted; the owner's to say.
- Branch `text-rework`: two commits not on `dev`, not reviewed.
- Branch `claude/tutorial-locker-mining-clarity-45bb40` and its worktree
  `.claude/worktrees/silly-chebyshev-4337f6`: judged superseded earlier;
  the worktree was opened by another session.
- Branches already on `dev`, safe to delete: `ai-stimuli`,
  `campaign-overworld`, `colonist-gear-layers`, `feat/audio`,
  `feat/concurrent_planets`, `feat/generation-improvements`,
  `feat/ui-rework`, `restructure-and-cleanup`, `storage_overhaul`.
- Branches that still carry commits: `docs/scenarios-and-quests`,
  `legacy`, `ai-optimization-attempt-1`.
- Three old stashes (one on `dev`, two from the lives branch).

### A suggested order

1. "Pick up here", above.
2. Planning: ship combat re-read against what is built, with a design note
   for its first stage; the owner's four answers for sickness; a design
   note for ship stations stage 3 (cryo and sick bay); the Captain's note
   after ship combat.
3. Civilizations and content variety after those.

## Older open notes

- The living galaxy ([simulation_direction.md](simulation_direction.md)):
  step 1, the reframe (humans, major and minor defined, no exit ending), is
  built (2026-11-27, `claude/reframe-ab924a`; see its "As built"). Open from
  it: a lit gate does nothing until the gate network (step 7), while the
  vault is still guarded and looted as before, so lighting it is a reward
  with no use; the owner may prefer to hide the gate and its vault until
  then. The premise's player-facing lines are drafts, and the readme's
  "damaged ship's AI" and "alien colonist blanks" opening contradicts
  "humans from another galaxy" (left for the owner). Next: step 0 (content
  variety) and step 2 (resource geography). The campaign objectives plan is
  superseded by the direction's "Aims".

- Door sounds. `data/blueprints/structures/doors.json` has no `Sound`
  component and `data/audio.json` has no door entries.
- Expanding enemy factions: two-tier model (abstract presence on the
  campaign, carried by a planet or a fleet; materialized into worker-driven
  faction settlements on loaded levels), data-driven doctrines. Order:
  hive (xenos + troids merged, two morphs, colour tiers, identity hidden
  until discovered) → mirror colony → greyish → autonz. Hive spreads via a
  research-ranged egg launcher; doctrine-driven player settlement so races
  become playable later. Planned 2026-10-31, updated 2026-11-05.
  Plan: [enemy_factions_plan.md](enemy_factions_plan.md). Phase A (campaign
  tier: presences, hive doctrine, daily step, Rival factions stepper, Star
  Map badges, Legends events) and Phase B (hive morphs and tiers at spawn,
  presences materialised on their level and reconciled on save/freeze, husks
  and wipes, eggs as fleets on the Star Map, live hives launching) and
  Phase C0 (the player's settlement reads its build menu, research tree,
  printer units, recipes and crew from the `colony` doctrine; the player's
  techs on its own presence, save version 4; `deploy_on_craft`) built
  2026-11-08 on `claude/factions-a-a379f7`, not yet merged, and Phase C1
  (the director on the player's settlement, observer mode, the soak) and
  Phase C2 (the director digs to ore below, faction settlements on loaded
  levels, the mirror colony on a ship, neutral until the player lands on its
  site, hostility seeding, `ConvertAction`) and Phase D (raids and
  hunting, ships with tiers and holds landing and lifting off live, the
  greyish and their mothership, interception and boarding, ruins on
  departure, Star Map ship tags) and Phase E (the autonz: planet-carried,
  converting, spreading by signals that found dormant sleeper nodes; Rival
  factions 4 brings them in) and Phase E2 (the hive as a settlement
  faction: unit types instead of colour tiers, drones laying eggs on larvae,
  resin creep, an evolve tree, the hive director, Tier 1 bookkeeping, the
  hive soak; [hive_plan.md](hive_plan.md); reworked 2026-11-26 around the
  plant sprites: eight types maturing in pods, Mother Plants spawning
  Crawlers to a cap raised by Hive Nodes, lichen, grafts, plant walls,
  seeds; [hive_rework_plan.md](hive_rework_plan.md)) and Phase E3 (the autonz as a
  settlement faction: unit types with steel and bronze print tiers, the
  assimilation tree, structures on wire, relay pylons deployed by drones,
  the transmit walk into the Signal Core, the autonz director, the parallel
  soak harness; [autonz_plan.md](autonz_plan.md)); Phase F (playable races,
  [playable_races_plan.md](playable_races_plan.md)) steps 1 to 6 are built
  (2026-11-13): the Race row on New Expedition, hive and autonz runs with no
  ship, View your worlds to give orders, the director in assist with
  rung-group toggles, the Spire and Signal Core aimed by hand, the
  doctrine's `interface` block, the world seen from the race's side; the
  greys as a ship race (a grey crew, linked lockers, a saucer grown in
  rings and decks). Rival selection
  ([rival_selection_plan.md](rival_selection_plan.md), built 2026-11-14):
  factions as instances of doctrines with groups, the mirror folded into
  the colony doctrine, and New Expedition's rival boxes (each rival's
  doctrine or Random, and its group). B+ (hidden identity: `LoreLinks`,
  per-morph naming, the types' names) is dropped, never built, on the owner's decision, 2026-11-27: "it's now less about finding out that these different but similar species are the same hive. Now they are a literally aggressive weed that spreads from planet to planet by launching their seeds (formerly eggs)." The hive is named openly. Doc:
  [factions.md](../developer/factions.md).
- Start camps can open onto rock. Seed 2's start (a 7x7 bunker room from a
  scenario setup script) was laid against an outcrop: its airlock (the
  colony's own) opens onto solid rock, so the crew is sealed in. Found by the
  observer soak, 2026-11-08. The camp scripts need a cleared approach outside
  the airlock (or the site picker should keep the camp's door side open).
- Rival colonists use the player's sprites (phase C2).
- Phase D leftovers (factions): boarded decks stay on the Star Map as
  destinations. (A ship crew dying on a loaded level and boarded mirror crew
  with no AI were closed in phase E; the greys' live research and their
  scout's single soldier were taken up by phase E4.)
- Phase E4 leftovers (greyish, branch claude/greyish-build-571417; see
  greyish_plan.md "As built"): mining metal is scarce on today's maps (ore
  2-5 levels down and far off); the mothership's beam-down carries the
  camps (owner's call, 2026-11-12); beamed stock does not count toward the
  hold target; research takes plastic pressed from biomass (scouts learn
  1-2 entries a stay): balance questions in "As built". The grey player,
  the growing saucer and the player's linked lockers are Phase F step 6
  (playable_races_plan.md "As built"). Not built: research progress
  carried across a lift-off; research-modal effect lines. Checked in Go
  tests only, not played: lancers posted at emitters, a heavy-led raid,
  colonists smashing every grey locker.
- Phase E leftovers (autonz): a stage reached on a loaded level is stamped
  once a day by the live rule, not the moment it is reached; the autonz
  research walk is abstract (no lab on the level), like the greys'; the
  start-system soak sites are poor (capacity 4 to 7 at a third converted),
  so the crew barely grows in 20,000 ticks, and seeds 2 and 7 never find ore
  within the dig reach; autonz spread is 1 to 2 sites at day 100 and 6 to 9
  by day 300 at Rival factions 4 (owner's call on pace); the player's
  ConvertAction stays gated behind a `terraforming` tech no entry grants; the
  boarded-mirror fight and an autonz raid were checked in Go tests only, not
  played in the VM.
- Phase E3 leftovers (autonz): the hive's crew bodies lack `NeverSleep`, so
  every non-colonist worker stops at night (the autonz got it in E3; the
  hive's evolve stall in E2 may be the same night stop, owner's call); the
  harvester's "repairs" (no repair task), a pylon seeing the colony as
  contact, and mine orders preferring harvesters were not built; materialise
  places structures with the director's grid rule but not its reachability
  check, so positions agree with a live build only where the first free
  wired site is the same; a hostile autonz raid led by a warden and the
  transmit walk ending in a live signal were checked in Go tests, not
  played in the VM; balance questions in autonz_plan.md "As built" (live
  conversion well above Phase E's now that the crew works nights and wires
  at its cap; research is slow live: two or three entries in forty days, no
  bronze yet at a hub started with the relay and foundry patterns; a node's
  relay pylon comes 6 to 10 days after its pattern, not within 2).
- Autonz print materials (2026-11-25, branch `claude/autonz-materials-3fc24b`,
  [autonz_materials_plan.md](autonz_materials_plan.md)): metal, grafted and
  flesh bodies (the sheet's three rows); metal is the buffed body and the
  autonz' only upgrade (bronze removed); nodes start flesh on a
  biomass-heavy stock; the director prints the most metal a 12-ore reserve
  spares; the fabricator's material selector (As available by default).
  Owner's calls left open (the plan's "Open questions"): the stat numbers,
  the names (draft), fittings by material, reforging
  (built 2026-11-26: the Reforge order and a director rung; price, rivals
  and work time decided), the
  ore reserve, the start kits, old saves' unmaterialled prints. Balance:
  four of ten autonz run soaks no longer signal inside the live forty days
  (second world day 71–101, was 51–52); a hostile raid on a flesh node was
  not measured. Not played by hand.
- Observer mode v2 leftovers: take over the expedition mid-run (an
  observer run cannot be switched off yet); the expedition never scans for
  new systems; a fleet does not refuel while its site is loaded; crew keep
  the food they carry rather than sharing it with a starving crewmate
  (worker AI); the owner's stray beam (three colonists on a planet the ship
  had left) was not reproduced (beams pinned to the planet in orbit by a
  test).
- `protein_press` (biomass into a protein bar at the workbench) joined the
  player's recipes with phase D's food rung: the game had no other renewable
  food. Owner's call whether the player keeps it.

- Phase F leftovers (playable races; playable_races_plan.md "As built"):
  a grey run's ring is slow (8 to 10 took some 70 days with the start's two
  builders: a haul from the hold per floor tile); the greys' start, texts
  and hull tiles are placeholders; task stops wait five wall-clock seconds (`task.Stop`), so a headless run
  replays them differently from a live one (the soaks use
  `deterministicTaskStops`); the level's opening
  message is the colony's ("Welcome to your new home. Establish a
  perimeter."); the Star Map still draws the ship's range circle and its
  marker at the Wreck Site in a race run; the rival colony met the brood on
  no soak seed (its raids on a hive are tested in Go and the vmtest, not
  measured); the GameMaster counts a player's Resin Spire (a scripted
  structure) toward `hostile_max`; the soaks vary a little run to run, as the
  hive soak does; balance questions for the owner in the plan's "As built"
  (an autonz node of six signals on day 2; no hive run wins by day 150 at
  Rival factions 1 but two of ten do at 2; the hive's spire comes earlier in
  a race run than in E2's soak).

- Hive rework leftovers ([hive_rework_plan.md](hive_rework_plan.md),
  "Open questions" and "As built"): the owner's calls on the defaults (the
  spawn cost, what the cap counts, the start numbers, the hidden name and
  the seen names, the sheet order of the Hive Guard and the Scythe, the
  Mother Plant's research); plant wall art (the flora cactus stands in);
  every name is a draft; the Crawler starvation the hive run soak measures
  (2 to 4 bodies on four seeds); old Phase E2 blueprints
  (`hive_heart`, `egg_cluster`, `hive_larva`, `troid_crew`) are kept only
  so old saves load.

## Verify

- Fix the resource tracker. No tracker-named code found; confirm which HUD
  readout this meant and whether it still misbehaves.
- Balance all building resource costs.
- Fix gear items to better match what they are.
- Replace the notify and research sounds. Both `notify.ogg` and
  `research_done.ogg` were (re)added on 2026-07-17; decide if those are the
  final ones.
- Ration consumption aboard the ship looks too fast: in a headless probe six
  idle crew went from 20 rations to 2 in about 11 minutes, more than one meal
  each. Seen 2026-10-31 during tutorial planning; cause unknown. Matters for
  the tutorial's food budget.

## Done

- The greys and multiple ships (owner, 2026-12-16), built with multiple
  ships stage 4: a saucer's hull lines and "Transit shield repaired" name
  their ship; the player's ships take "<doctrine>_ship" names (the greys'
  "greyish_ship"). Open: whether rival grey ships are named the same way.
- Renaming a ship (owner, 2026-12-16), built with multiple ships stage 3
  on `claude/ships-2-f7a4d1`: the Ships tab's name field renames the ship
  in view (`RenameShip`: its `Title` only, never its settlement's `Name`).
- Observer mode / self-play, 2026-11-08, on `claude/factions-a-a379f7` (not
  yet merged; phase C1 of the factions plan): the director runs the
  player's settlement under config `observerMode`, settlement stats in the
  vmtest sidecar, the `observer` script and `make soak` (ten seeds, written
  thresholds). Found and fixed: sized builds ate their materials when a
  worker stood in the footprint. Found then: the director could not reach
  ore below the surface (it digs since phase C2) and seed 2's start camp is
  sealed (its airlock opens onto rock; open, above). See the plan's "Phase
  C1 as built" and "Phase C2 as built".
- Observer mode v2, 2026-11-08, on `claude/factions-a-a379f7` (not yet
  merged): an observer run (observer mode on at New Expedition) has no
  player ship; the expedition is a colony-doctrine fleet flown by the
  expedition table, like the mirror's ship now is, its colony run by the
  settlement director when viewed; the Star Map's View opens any planet;
  `observer on|off` is the ground lock on a normal campaign; the run's
  viewer sees every faction (a view-only reveal), and a Factions tab
  (both modes, each with its own fog) lists what every faction holds. Tests no
  longer read `data/config.local.json`. Fixed: `TestMirrorFedFortyDays`
  starved crew because the food haul did not reach the hunt's kills. See
  the plan's "Observer mode v2 as built".
- Bio-printer fixed, 2026-11-08, on `claude/factions-a-a379f7` (not yet
  merged): the crafting modal queued a recipe's output as its ID, so
  printing a colonist (`print_colonist`, output `colonist`) never queued;
  it sends the recipe key now. The Bio-Printer is in the Structures build
  menu (it had no category, so it could not be placed). It needs no
  research. See the plan's "Phase C0 as built".
- Abandoned Station rebuilt from its history, 2026-11-07, on
  `claude/station-5b3f90` (not yet merged): stations built from modules on
  a spine, ring or cross frame, purposes from the founding event, origins
  in their modules on their decks, decay from the ending, a dead generator
  to repair, powered lights and doors, a keycard-sealed archive, the station
  log. Plan and as-built notes: [station_plan.md](station_plan.md).

- Fixed 2026-11-07 on `claude/todo-fixes-9fd09a` (not yet merged):
  - The tutorial panel drops to its title row, below the modal, while any
    HUD modal is open (Esc menu, save, load, crafting, research, colonist),
    as it did for the storage inspector; it no longer covers the research
    and crafting modals' bottom rows. vmtest `tutorial.panel_covered`.
  - `find_nearest_worker(r)` and the other scripted-AI finders search r
    tiles in every direction, inclusive (rlworld's box was exclusive on its
    far side), and drop a cached target that has left r. The spore pod and
    old munition ask for radius 1 instead of searching 2 and checking
    distance.
  - City blocks and missile silos are stamped: an industrial or atomic
    people's golden-age stage may instead rebuild (`city_grows`,
    `silos_dug`). About 1.7% of sites keep a city block and 0.8% a missile
    silo; events per site unchanged. `history-dump -stats` gains a stamps by
    script table.

- Lore content plan, steps 1–8, implemented 2026-11-07 on
  `claude/lore-content-649632` (not yet merged): hazard tiers and calm
  bases, Star Map danger tags, landing reserve and lore budget, denser
  histories with layers, tech levels, the two-peoples war arc and variants,
  the five new-mechanic hazards, the 35-script structure library (with castle towns), and the
  previews (structure viewer presets and damage control; planet generator
  tier, budget readout, origin labels, landing reserve and keep-outs). Plan
  and implementation notes: [lore_content_plan.md](lore_content_plan.md).

- Lore and history, steps 1–5, implemented 2026-11-07 on
  `claude/lore-history-4d1fe2` (not yet merged): star date, generated
  prehistory, histories bound at charting (scenario from the chapter, Star Map
  summary, evidence and lore datapads at resolved origins), every scenario's
  threat grown from its origin, live history and the Legends tab, quests from
  history. Step 6 deferred to the enemy factions work. Plan:
  [lore_plan.md](lore_plan.md); system: `docs/developer/lore.md`.

- Tutorial planet, merged 2026-11-01 (`80d3132`): guided first landing,
  Travel lock, pack-up and jump-start on a second planet, every expedition
  now starts adrift at the Wreck Site. Plan: [tutorial_plan.md](tutorial_plan.md).
  A real playthrough for pacing and prompt wording is still owed; the vmtest
  `tutorial` script drives all steps headlessly.
- Background planet simulation, merged 2026-11-01 (`52151dc`): per-level
  scenario and settlements, scoped saves, staffed planets stay loaded and
  tick on an owed-ticks budget, incident popup, dashboard notifications,
  Star Map pause, HUD pause marker. Plan: `docs/developer/background_simulation.md`.
- VM play-test framework, merged 2026-11-03 (`a2b8b69`), then moved into
  mlge v1.15.0 and run from the engine via `go tool vmtest` (`a7b0e72`,
  2026-11-05). Six starter scripts under `vmtest/scripts/`; see
  `docs/developer/vmtest.md`. Plans: [vmtest_plan.md](vmtest_plan.md),
  [vmtest_mlge_plan.md](vmtest_mlge_plan.md).
- VM play-test UI defects, fixed 2026-11-03 on `claude/ui-fixes-1229e3`:
  - Modals draw their title bar, close X and button/field faces again: mlge
    v1.14.1 strokes rounded borders with `FillRule: ebiten.NonZero` (since
    Ebiten 2.9 the default FillAll filled the whole shape in the border
    colour).
  - Star Map info column clipped above the Scan / Pause row with an ellipsis.
  - Tutorial panel collapse button shows its "-" / "+" (padding left no room).
  - Esc menu buttons pinned to 240px, so "New Game" is no longer "New Ga…".
  - Tutorial highlights stand down while any modal is open (HUD modals, map,
    console, incident popup, scan report).
  - Research and crafting cost lines sorted by material.
  - Pause marker moved above the message log, clear of the tutorial panel.
  - Arrows and other glyphs Roboto lacks replaced with ASCII (`< Back`,
    `Beam Down  v`, `Beam Up  ^`, `Relocate`, `•`, `—`); a test checks every
    UI string against the font.
  - `ModalOpen` knows the colonist, crafting and research modals; the HUD's
    own modals no longer feed `SetInputBlocked` (that would freeze them).
  - Research modal widened to 760px so each tech row fits, its right edge
    kept left of the minimap so the close X stays visible.

- Attack, pickup, retrieve, store, relocate and entity-mine orders survive save
  and load, via a `StableID` component; orders whose target is gone are dropped.
- Rations and other single items list and beam in the Storage Inspector; beam-up
  no longer destroys what a full hold refuses (fixed 2026-11-01).
- Loose stack counts: the hover panel lists "Metal Ore x37" and the map labels
  a pile with its tile total; mined units stay separate entities on the ground.
- Colonists starving while asleep: hunger now wakes a sleeping or passed-out
  worker when food exists, and they keep their exhaustion (fixed 2026-11-01).
- Planet generation race: `PlanetPrimer.Prime` workers no longer touch the
  shared `DirtyColumns`; columns are marked after the join (fixed 2026-11-01).
- Stack duplication in `StorageComponent.AddItem` when a stackable partly
  fit a full container (fixed 2026-10-31; regression test in
  `internal/components/storage_test.go`).
- Physical storage: all material use is carried, with a per-trip shopping
  list and a Str-based carry limit, replacing the old "unified storage" idea.
  Plan: [physical_storage_plan.md](physical_storage_plan.md).
- Colonist detail modal can equip gear from the colonist's own bag as well as
  storage (`[Equip]` on bag rows in `internal/gui/hud_screen.go`).
- Resource deposits hold a quantity that takes a while to mine out
  (`internal/world/resource_amount.go`: ore 25-100, crystal 15-60,
  radioactive 10-40, rubble 3-6).
- "Ancient" hunt scenario: `ancient_yeti` blueprint plus the deep-complex
  quest template in `data/quest_templates.json`.
- Resources glow: `ore_deposit` has `lightLevel`/`lightRange` in
  `data/tiledefinitions/resources.json`; documented in the player research
  guide.
- Task speed scales with worker stats (`internal/workerai/work_speed.go`).
- Worker robots: hauler, excavator, security, and construction chassis in
  `data/blueprints/entities/robots.json`, printed at the Robot Workbench.
