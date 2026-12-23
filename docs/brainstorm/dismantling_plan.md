# Taking things apart plan

Status: stages 1 and 2 built (see "As built (stage 1)" and "As built
(stage 2)"); stage 3 not built. Decisions 1 to 14 settled (see Decisions). Written 2026-12-15
against dev at 67af038, with derelicts stage 2 in progress on its own
branch. Every name, text and number is a DRAFT.

## Goal

- **A fixture can be taken apart for what it is made of:** a bed, a locker,
  a console, a med bay.
- **Your own building can be undone.** A bench in the wrong place can be
  taken down and put up again somewhere else.
- **Old wrecks and stations are worth stripping,** a clean one more than a
  derelict one (`derelicts_corruption_plan.md`, section 6: "materials,
  fixtures and parts, more from a cleaner place").

## What exists today

- **Nothing can be taken apart.** A fixture stays where it was built. The
  Relocate order moves materials between stores, not fixtures.
- **Walls can be dug out,** and give nothing back.
- **Rubble is mined** for a little metal ore. That is the only scrap there
  is.
- **What a fixture is made of is known** for most of them: `data/build.json`
  holds the cost. 162 of the 247 structure blueprints have an entry. Many
  of the rest belong to the hive, the autonz and the gates.
- **Most of what wrecks and stations place has a cost:** lockers, benches,
  airlocks, beds, labs, tanks and bins do. Station lights, station consoles
  and the broken generator do not.
- **Made parts** (machine parts, circuits, seals) are items with a use:
  the ship's stations, robots and powered armour cost them.

## Design

### 1. The order

- **Take apart** is an order like Dig: choose it, click a fixture or drag
  over several. Its task square and cursor use `data/task_looks.json`, in
  the construction family.
- **A Labourer does it,** as they do building. Draft: half the work the
  fixture took to build.
- **What comes out lands on the tile** and is hauled to the stores as any
  loose material is.
- **The hover says what it would give** before the order is placed.

### 2. What comes back

| Fixture | Draft return, each unit of its cost |
|---|---|
| One you built | 50% chance; 75% and 100% by research (decision 3) |
| Found, clean | 60% chance |
| Found, stained | 40% chance |
| Found, failing | 20% chance |
| Found, derelict | 10% chance, and at least one metal ore, as rubble gives |

- **Yours loses some** (decision 1), so a misplaced bench costs the work
  and a little material.
- **Found things give less, and less again with age.**
- **One rule for all:** each unit of the cost is rolled on its own, so a
  derelict console can still hold a good circuit now and then.
- **A fixture with no build cost** that should give something (a station
  light, a station console) gets its own short list in data.

### 3. What cannot be taken apart

- **Anything in use:** a bed someone is asleep in, a pod with a person in
  it, a bench being worked at. The order waits.
- **Anything a run needs:** the ship's drive, shield and stores, the
  teleporter, gates, a mission's or quest's objects, and a station's main
  generator.
- **Anything that belongs to someone living:** a rival's, the hive's or the
  autonz's. An abandoned place belongs to nobody.
- **Walls, floors and stairs.** Dig already removes walls.

### 4. Care needed

- **A store with things in it:** the contents are set down on the tile
  first, never lost.
- **A fixture with a job behind it:** taking the last stove, vat or lab
  closes that job, as losing it does today.
- **A vat, plot or trough in use:** what is growing is lost, and a pen with
  no trough stops being a pen. The order should warn first.

## Stages

1. **Your own fixtures:** the order, the work, the partial return, what is
   protected, stores emptied, aboard and on a site. Useful on its own.
2. **Found fixtures:** the return by condition, data for fixtures with no
   cost, and wrecks and stations worth stripping. After derelicts stage 2
   is merged.
3. **Later, if wanted:** greys and rival colonies stripping wrecks; and
   breaking up a whole ship (`multiple_ships_plan.md`, decision 8).

## Decisions (owner, 2026-12-15 and 2026-12-16)

1. **Your own buildings lose some material** when taken apart. Asked
   whether they should give back everything they cost: "No, lose some". The
   75% is a draft.
2. **The order, as described to the owner and asked to be built**
   (2026-12-15):
   - Its own order, "Take apart" (draft name), in the Orders menu beside
     Dig, Mine and Patch; the cursor shows its label, colour and icon as
     the other orders do; its task look in the construction family.
   - Hovering a fixture says what it would give ("Take apart: Storage
     Locker, up to 2 metal"), or why it cannot be taken apart.
   - Click one fixture or drag a box over several. The box picks up only
     fixtures, never walls, floors, stairs or rubble, and skips anything
     protected. Each gets a task square; Cancel removes it like any order.
   - A Labourer does it, in half the work the fixture took to build
     (draft).
   - The materials drop on that tile and are hauled to storage like any
     loose material.
   - A store's contents are set down on the tile first, so nothing is lost.
   - Something in use (a bed someone is asleep in, a pod with a person in
     it, a bench being worked at): the order waits until it is free, and
     the waiting line says so.
   - Something growing or holding animals (a vat or plot with a crop, a
     pen's trough): the player is warned before the order is placed.
   - What comes back: each unit of the cost rolled on its own at 75%
     (draft, in data), made parts whole at the same share, never more than
     was paid; the roll moves no other random roll and cannot be rerolled
     by saving and loading.
   - "Your own" is what the player's people built and what came with the
     ship and the starting camp. Found fixtures (wrecks, stations, ruins)
     are stage 2, refused with a reason in stage 1.
   - Protected, with a reason on hover: what the ship needs to fly and keep
     people alive, a gate, quest and mission objects, the tutorial's
     objects while it runs, anything of a living faction's. The ship's
     other stations can be taken apart (draft). The last pod, bed, stove
     or vat is the player's choice, but nobody is ever lost or stranded by
     it.
   - Out of scope: stages 2 and 3, walls, floors and stairs, moving a
     fixture whole, a button on the fixture's own panel, any director
     using the order.
3. **What comes back is researched** (2026-12-16): players start getting
   half back, each unit rolled on its own (so a cost of one circuit can
   come back as none), and research raises it to 75% and then 100%. Made
   parts come back as the parts. It is based on the fixture's build cost
   (its recipe), made parts included. Answers open questions 1, 4 and 5.
4. **What came free gives back the same** as if built (2026-12-16), for
   simplicity. Answers open question 6.
5. **Life support is not protected** (2026-12-16): "if a player decides to
   do that, that's on them". Answers open question 7.
6. **Every door can be taken apart** (2026-12-16), one holding the air in
   included: the player's call. Answers open question 9.
7. **The warning stays a second click**, with a message that says to click
   again (2026-12-16). Answers open question 8.
8. **The hover does not mention research** (2026-12-16): it says the share
   only, not "Research raises it".

The next five were the coordinator's suggestions, which the owner accepted
("Yes, use those", 2026-12-16):

9. **Stations give less than wrecks:** a station's found fixtures use the
   gentler factors 0.4, 0.25, 0.12 and 0.05 (clean to derelict); wrecks on
   worlds keep 1, 0.7, 0.4 and 0.15, since they give little as it is. A ruin
   follows the wreck's.
10. **At least one metal ore** comes only from derelict fixtures.
11. **The violet growths cannot be taken apart for now:** refused with a
    line a crew would see, never naming or explaining the growth; the drag
    box skips them, and they have no cost entry. Corruption is removed by
    killing its sources (`derelicts_corruption_plan.md`, decision 4), with
    that plan's stage 4.
12. **A ruin with no recorded decay** counts as stained.
13. **A beaten sentry turret leaves something to take apart:** a small
    amount, with an existing thing and no new art.
14. **The derelict ore is cut** (2026-12-16): asked "Cut the derelict ore
    to a one-in-four chance per fixture?", the owner said "Yes, cut it". A
    derelict found fixture whose roll gives nothing has a 25% chance of one
    metal ore (`found_least_chance`), in wrecks and stations alike, rolled
    as the rest of the return is (fixed by the fixture and its tile). The
    hover says it is a chance. Closes open question 11.

## Open for the owner

1. ~~Is 75% right for your own buildings?~~ Settled: decision 3 (research).
2. **Are the shares for found things right?** They decide how much of a
   colony's metal comes from stripping instead of mining.
3. **Should taking apart the ship's own stations be allowed?** Draft: yes,
   except what the ship needs to fly and keep people alive (decision 5:
   life support is the player's call).
4. ~~Does it need research or a tool?~~ Settled: decision 3.
5. ~~Should made parts come out whole?~~ Settled: decision 3, yes.
6. ~~What came free~~: settled, decision 4.
7. ~~Life support~~: settled, decision 5.
8. ~~The warning~~: settled, decision 7.
9. ~~Doors~~: settled, decision 6.
10. **The research's cost and place in the tree.** Draft: Careful
    Dismantling (3 metal, 100 work, Int 8, no prerequisite), Full Recovery
    (6 metal and 2 crystal, 160 work, Int 10, after it).

## Open for the build

- **Telling found from built.** Nothing on a fixture says which it is in
  every case. Stage 1 can mark what the player builds; a fixture with no
  mark in a wreck or station is found.
- **How much a station would give.** Stations hold many lockers and
  benches, so even low shares could flood a colony with metal. Measure it
  over at least 50 seeds at each condition, beside what a day of mining
  gives, before settling the shares.
- **The soaks.** No director would use this order in stages 1 and 2, so
  their tables should not move.

## Art

An icon for the order, 16x16 on `assets/interface/icons.png`. A scrap
pile is not needed: what comes out is ordinary items.

## Out of scope

- Repairing found fixtures to use where they stand.
- Moving a fixture whole, without taking it apart.
- Learning how to build something by taking it apart.

## As built (stage 1)

Built 2026-12-15 on `claude/dismantle-1-9f79d9` from dev 67af038. Developer
detail: `docs/developer/take_apart.md`. Player: `docs/player/buildings.md`,
"Taking apart"; `docs/player/controls.md`; the Field Manual's Orders.

### What was built

- **The order.** Orders → Take apart (`gui.CursorModeTakeApart`, the colony
  doctrine's Orders list after Patch). Hover, click, drag box; its task
  look `take_apart` (construction family, no icon yet). The order is a
  `take_apart` task on the fixture's tile whose data is plain (the
  blueprint and the work), so it saves without an entity pointer.
- **The work.** The Labourer job takes it (`data/lives.json`). It walks
  beside the fixture and works half its build time (rounded, at least 1).
- **What comes back** lands on the fixture's tile as loose material. A
  store's own contents are set down there first.
- **Cleanup** when it goes: the orders worked at it (their delivered
  materials dropped on the tile), hauls and drop-offs to or from it, other
  take-aparts of it, the level's pens, and the panels that held it
  (inspector, storage inspector, structure panel, crafting and research
  modals, selection, a pending Relocate).
- **In use** waits: a pod with a sleeper, someone on it, someone working
  at it, resting in it, carried to it, getting into it, or hauling to or
  from it. Nobody takes the order meanwhile; the tile's "Waiting:" line
  and the hover say why.
- **Warnings**: a vat or plot with something growing, a trough or a
  door/gate bounding a pen with animals in it. The hover says "Click twice
  to take it apart"; a click warns in the message log and the hover then
  reads "Click again to take apart: X"; a second click on the same fixture
  orders it. A drag box skips them and says how many.
- **Research** (decision 3): `careful_dismantling` and `full_recovery`
  (after it) in the colony's research. The hover says the share now
  (decision 8: it does not mention research).

### The rule for "your own"

Aboard one of the player's ships, every fixture is the player's (what the
hull placed, what was stowed, what was built). On a site, a fixture is the
player's when it carries the new `Built` mark naming the player's colony.
The build handler sets the mark on every fixture it places, for its
builder's settlement; the tutorial's supply pad carries the colony's. A
site fixture with no mark was found there. This needs no list of what a
scenario or a wreck places, and a ship level never holds found things.

The "starting camp": a human run has none on a site. The only fixture set
down for the player on a site is the tutorial's supply pad, which is
marked.

### Protected, and why

| Fixture | Where | Reason (DRAFT) | Why |
|---|---|---|---|
| FTL drive (`ftl_drive`, `ftl_drive_down`) | aboard | the ship flies on it | flight; the down drive is also repair-only |
| Transit shield | aboard | it shields the pods in FTL | without it pods open mid-hop: people exposed |
| Teleporter | aboard | it is the ship's hold | the beam hold (`beamHoldEntity`): fuel and beamed cargo land in it |
| Fuel tank | aboard | it is the ship's fuel store | the fuel store |
| Any store holding fuel | aboard | the ship's fuel is in it | fuel on the floor is not counted for a hop until hauled back |
| Gate controls (dark or lit) | anywhere | never taken apart | a gate |
| Station generator | anywhere | it powers the station | its power flag would stay on |
| A dead door | anywhere | it can only be forced open | derelicts stage 2's Force door |
| Anything awaiting repair (`Repairable`) | anywhere | waits to be repaired | repair-only |
| Quest targets, datapads, a hop's found things, a mission's found pod | anywhere | a mission or quest needs it | quests and missions |
| What the tutorial's steps build, and teleporters | while the tutorial runs | the tutorial needs it | it counts them |
| Another settlement's | anywhere | it belongs to another settlement | stage 3 |
| Found on a site | site | it was found here | stage 2 |
| No build entry or no cost | anywhere | it was never built | nothing to give |

Not protected (decisions 5 and 6: the player's call): every door, one
holding the air in included; life support, the teleporter pad, the helm and the
other ship stations, since none of them does anything flight or life needs
in the code today (life support's own description says nobody works it).
The last pod, bed, stove or vat is the player's choice: a pod with someone
in it waits until they are woken, a hop without pods is ridden awake, and a
job loses its workplace as it does when one is lost any other way.

### The numbers (all DRAFT, `data/take_apart.json`)

- Own share 0.5 a unit to start; 0.75 with Careful Dismantling; 1.0 with
  Full Recovery. Made parts included.
- Work 0.5 of the build time.
- Found shares by condition (0.6, 0.4, 0.2, 0.1) are in the file for stage
  2 and unused.

### Fixtures whose cost differs from their build entry

| Case | What it gives |
|---|---|
| Placed free by the hull (stations, beds, pods, the vat, lockers, the suit rack) | its build entry's cost at the share, as if built (decision 4) |
| The tutorial's supply pad (a teleporter) | refused while the tutorial runs; after, a teleporter's cost (4 metal, 2 crystal) at the share (decision 4) |
| Repairs with `Replace` (the drive, a station generator, gate controls) | nothing: all protected |
| Patch (`hull_patch`, a kit or the hold's metal) | not a fixture: nothing |
| Upgrades | the colony has none (the greys' hull tiers are a race run's) |
| The damaged opening's wrecks (`aux_generator`, `sealed_door`, `stasis_pod_failed`, `ship_debris`, `drive_wreck`, `armoury_rack`, `cargo_stack`), grave markers, the 7 ship stations with no build entry (`autocannon`, `beam_lance`, `torpedo_tube`, `munitions_rack`, `magazine`, `shipyard_console`, `welding_arm`) | refused: never built |
| Debug `place`/`placeby` (vmtest) | marked as built, so treated as the player's |

The roll is keyed by the fixture's blueprint and tile: it never gives more
than the build cost and is the same after a save and a load.

### Choices on open points

- **The warning** uses the "click again" pattern (the FTL button, the
  tutorial's Skip), with the hover and the message log saying to click
  again (decision 7). A drag box never takes a growing or penned fixture.
- **A full store** sets everything down on its own tile: a tile holds any
  number of loose stacks. The game's own way with a destroyed store
  (`pocketDoorLost`) loses an ordinary locker's contents, so it is not
  used.
- **Doors** are fixtures and can all be taken apart (decision 6).
- **The roll's key** is blueprint and tile, not the fixture's saved id: the
  saved id is drawn at random, which would have made vmtest runs differ.
  The same fixture rebuilt on the same tile gives the same again.
- **The order is the colony's only**: the race doctrines' Orders lists do
  not name it, and no director gives it.

### What differs from the plan

- The plan's "a station's main generator" is protected anywhere, not only
  in stations, since a repaired one is marked as built.
- Doors were not named in the plan: they can all be taken apart.
- The share is researched (decision 3), not the plan's flat 75%.
- No icon: the order's look has none until the art exists.

### What stage 2 needs

- Replace the "it was found here" refusal in `takeApartWhy` with the share
  for the place's condition. The condition is the place's decay as
  derelicts stage 2 has it: `Level.DecayedPlaces[i].Decay` (a `world.PendingPlace`) for the place whose
  rectangle holds the fixture, rolled from the place's own seed
  (`derelict.RollShip`/`RollStation`; `internal/derelict/decay.go`,
  `data/derelicts.json`). Read it there, not from the fixture's look (`found` in `data/take_apart.json`; the share is
  already an argument of `workerai.TakeApart`).
- A list for costless fixtures (station lights, consoles, the opening's
  wrecks).
- The plan's 50-seed measure of what a station gives against a day of
  mining.
- Dead doors, sentry turrets, dead lights and "old finds" in containers
  (derelicts stage 2) are found, and refused in stage 1. A dead door has
  its own reason (it can only be forced); a take-apart ends if its fixture
  comes to wait for a repair, so it never sits beside a Force door order.
  A door the player built can be taken apart.

### Known problems

- A fixture built before this change has no mark: on a site it reads as
  found. (Old saves need not load.)
- On a fixture wider than a tile (a bed), the task square and the Cancel
  click are on its centre tile only.
- An order whose fixture cannot be reached is taken and dropped in turn by
  the Labourers, as any order is; the hover does not say it is unreachable
  (the waiting line never asks for a path).
- A Labourer's job now lists `take_apart`, so queued take-aparts draw people
  to the job as builds do.
- The hover's "It waits" and the box's skip count are text only; no
  separate highlight.

### Art missing

- The order's icon: one 16x16 cell on `assets/interface/icons.png` (sheet
  `icons`), to be named in `data/task_looks.json` under
  `tasks.take_apart.icon`. A scrap pile is not needed.

> **Note, 2026-12-23:** drawn and wired since (4e97ba4): (176, 0), named in
> `data/task_looks.json`.

### Checks

**Stage 1's final commit is 1d56d44** (code and data; the commit after it
adds only this section). Logs in the main checkout's `.claude/checks/`:

- `1d56d44/make-test.log`: everything passed but `TestContentShipsBuild`,
  the 100 ms build-time test that fails under load; it passes alone
  (`1d56d44/TestContentShipsBuild-alone.log`). 1d56d44 differs from c862fd6
  only by the colony's research snapshot test, which now holds the two new
  techs.
- `c862fd6/vmtest-all.log`: 81 scripts passed (`dev`'s 80 and
  `take_apart`). None moved: the scripts pick orders by name, so the new
  Orders row shifted nothing. (Valid for 1d56d44: only a test changed.)
- `d72b370/vmtest-check.log`: ok. `vmhook.go` has not changed since.
- `c862fd6/soak.log`: passed; all 90 data rows the same as `dev`'s
  (`ecc6d72/soak.log`, which stands for a48e4b0). The two research techs
  moved nothing.

## As built (stage 2)

Built 2026-12-16 on the same branch, in the commits after stage 1's final
one (1d56d44; 210a647 records its checks). Developer detail:
`docs/developer/take_apart.md`, "Your own and found".

### What was built

- **Found fixtures can be taken apart:** everything in a wreck, a station or
  a ruin the player's people did not build, unless refused below.
- **The share by condition** (decision 9): the own share with its
  research, times a factor for the place's condition: for wrecks and ruins
  clean 1, stained 0.7, failing 0.4, derelict 0.15 (`found_factor`); for
  stations 0.4, 0.25, 0.12, 0.05 (`station_found_factor`). Found never beats built, and research helps in wrecks
  too. With no research: 50%, 35%, 20%, 7.5% a unit; with all of it 100%,
  70%, 40%, 15%.
- **A chance of a metal ore** from a derelict fixture whose roll gives
  nothing: one in four (`found_least`, `found_least_at`,
  `found_least_chance`; decisions 10 and 14).
- **Costless fixtures** get a cost in data (`costless`): station consoles,
  station lights, and a beaten turret's Fallen Plating (decision 13). The
  growths are refused (decision 11). See the
  developer page for the census of what wrecks and stations place and what
  each gives.
- **The hover** says the condition, the share that is rolled and the least
  ("Found, derelict. ... comes back 8% of the time. At least 1 metal
  ore."), in the HUD's context box, which wraps.
- **Containers'** contents, old finds included, are set down first, as in
  stage 1.

### Choices on open points

- **Where the condition is read:** a wreck's from the last of
  `Level.DecayedPlaces` whose rectangle holds the fixture (the last laid
  wins); a station's from the level's `station_decay` flag (stations are not
  in `DecayedPlaces`); anything else, a ruin with no decay, counts as
  stained (`found_unknown`, draft).
- **A place the player has lived in** keeps the condition it was found in;
  the order saves it. What the player builds there is their own.
- **Live sentry turrets** are refused ("beat it first"). A beaten one leaves
  Fallen Plating (decision 13).
- **Found doors** can be taken apart (decision 6). A dead door must be
  forced first ("force it open first"); forced, it can go.
- **Owned by a living faction** now means a settlement with someone on the
  level: a departed faction's ruin is nobody's.
- **"Aboard"** asks about the level the fixture is on (`shipOfLevel`), not
  the ship in view, so it holds with two ships.

### Still refused

Gate controls, a station's generator (working or broken: the broken one
waits to be repaired), quest and mission objects (datapads, quest targets,
a mission's survivors' pods), any pod with someone in it (it waits), what
the ship needs aboard, anything of a living faction's, live sentry
turrets, dead doors until forced, and a found fixture with no cost and no
`costless` entry (a grave marker).

### Nothing a run needs is lost

`TestTakeApartStripKeepsWhatARunNeeds` strips every wreck kind (scout,
freighter, colony, warship, mothership, a rival lost to a bad hop, a
mission's derelict) and stations, at every condition, on 50 seeds each:
every need still stands, and nothing reached before is out of reach. It
passed.

### The measure

What stripping a whole place gives, on average over 50 seeds at each
condition (the strip test's log), by material:

| Place, condition | Fixtures | No research | All research |
|---|---|---|---|
| Station, clean | 288 | 253 metal, 84 crystal, 58 metal ore, 20 biomass, 11 wood, 8 stone | 501 metal, 163 crystal, 40 biomass, 22 wood, 15 stone |
| Station, stained | 265 | 152 metal, 51 crystal, 98 metal ore, 14 biomass | 304 metal, 99 crystal, 22 metal ore, 28 biomass |
| Station, failing | 252 | 79 metal, 27 crystal, 152 metal ore | 160 metal, 54 crystal, 81 metal ore |
| Station, derelict | 237 | 27 metal, 9 crystal, 199 metal ore | 53 metal, 18 crystal, 166 metal ore |
| Freighter, clean | 18 | 16 metal, 4 crystal, 3 metal ore, 4 stone | 34 metal, 9 crystal, 6 stone |
| Freighter, derelict | 17 | 2 metal, 14 metal ore | 4 metal, 11 metal ore |
| Warship, clean | 20 | 14 metal, 7 crystal, 5 stone, 5 metal ore | 34 metal, 14 crystal, 11 stone |
| Colony ship, clean | 22 | 12 metal, 9 wood, 6 metal ore, 4 crystal | 26 metal, 16 wood, 8 crystal |
| Mothership, clean | 18 | 11 metal, 3 crystal, 4 wood | 21 metal, 7 crystal, 8 wood |
| Scout, clean | 7 | 5 metal, 3 crystal | 11 metal, 6 crystal |
| Any wreck, derelict | 6 to 21 | 1 to 2 metal, 5 to 18 metal ore | 1 to 4 metal, 5 to 15 metal ore |

**No made parts come out of found places:** nothing a wreck or a station
places costs machine parts, circuits or seals, so stripping never floods a
colony with circuits.

Beside it:

- **One Miner's working day:** about 100 metal ore (measured,
  `TestTakeApartMeasureMinerDay`: one Miner beside rich deposits, 7,500
  ticks), which smelts into about 100 metal.
- **A starting hold:** the colony ship carries 100 metal, 100 crystal, 25
  metal ore, 12 machine parts, 6 circuits, 6 seals; a science or
  exploration ship 40 metal and 40 to 60 crystal.
- **Labourer time:** the work itself is short, half a build time each: about
  1.4 hours of work for a clean station's 288 fixtures, under 0.1 hours for
  a wreck. The walking and the hauling of 300 loads is most of the time;
  the test does not measure it.

**Does it flood?** A clean station, stripped once, gives about 250 metal
and 85 crystal with no research (2.5 Miner-days of metal, 2.5 times a
colony ship's hold) and about 500 metal and 160 crystal with all of it (5
Miner-days, 1.6 holds of crystal). That is a one-time windfall per station,
not a stream, but it is large beside the hold. A derelict station's 200
metal ore comes almost all from the least rule (a metal ore for each
fixture that gives nothing). Wrecks give little: 5 to 35 metal.

Shares that would not flood (suggested, not settled): factors 0.4, 0.25,
0.12, 0.05, so a clean station gives about 100 metal with no research and
200 with all of it (1 to 2 Miner-days); and the least rule only at
derelict, or a metal ore only for a fixture whose cost had metal.

### What differs from the plan

- The plan's flat found shares (60, 40, 20, 10%) became factors on the own
  share (the coordinator's draft), since decision 3 started the own share
  at 50%.
- The least is at every condition, not only derelict.
- Growths are refused (decision 11).

### Known problems

- A sealed wreck (no hole, no door: a stained or clean freighter) cannot be
  reached; the orders sit until someone digs in, as any order on an
  unreachable tile. The hover does not say so.
- The census covers wrecks and stations as the tests build them; a lore
  stamp's fixtures and a departed faction's ruin give their build cost at
  the unknown condition, and a ruin's costless fixtures (none were found)
  would be refused.
- The vmtest's `derelict` debug lays wrecks over one another; the last laid
  wins the condition lookup, as it would in play.

### Art missing

None new. The order's icon is drawn and wired (2026-12-17): (176, 0) on
`assets/interface/icons.png`, 16x16, a plate parted from its fixings with
a pry bar (`tasks.take_apart.icon` in `data/task_looks.json`).

### Checks

Before decisions 9 to 13, on b0a057a (superseded by the checks after the
answers, below): Logs in the main checkout's `.claude/checks/b0a057a/`:

- `make-test.log`: passed, the strip test included.
- `vmtest-all.log`: 82 scripts passed (`dev`'s 80, `take_apart`,
  `take_apart_found`). None moved.
- `vmtest-check.log`: ok (`vmhook.go` changed: `focus near:`).
- `soak.log`: passed; all 90 data rows the same as `dev`'s
  (`ecc6d72/soak.log`). No director uses the order.

**Stage 2's final commit is b51bada** (decisions 9 to 14; the commit after
it adds only this record). Logs in the main checkout's
`.claude/checks/b51bada/`:

- `make-test.log`: passed, the strip test included.
- `vmtest-all.log`: 82 scripts passed (`dev`'s 80, `take_apart`,
  `take_apart_found`). None moved.
- `soak.log`: passed; all 90 data rows the same as `dev`'s
  (`ecc6d72/soak.log`). The turret's plating comes from game code the
  soaks run, and moved nothing.
- `vmtest-check`: `b0a057a/vmtest-check.log`; `vmhook.go` has not changed
  since.

### Questions for the owner

Answered as decisions 9 to 13 (2026-12-16); built in "After the answers"
below.

### After the answers (decisions 9 to 13)

- **Station factors** (`station_found_factor`: 0.4, 0.25, 0.12, 0.05) apart
  from the wrecks' (`found_factor`). The order records whether the fixture
  was found on a station (`TakeApartRequest.Station`): a station's level is
  a station (its `station_decay` flag); a wreck docked at one, and every
  ruin, follow the wreck's factors. Splitting them was simple: one more
  table and one flag.
- **The least** only at derelict (`found_least_at`), one time in four
  (`found_least_chance`, decision 14), rolled from its own source keyed by
  the fixture and its tile. The hover: "If nothing comes back, a 25% chance
  of 1 metal ore." 
- **Growths refused**: "It will not come away." (DRAFT). Their cost entries
  are gone; the drag box skips refused fixtures.
- **A beaten turret** leaves **Fallen Plating** (`ship_debris`, the damaged
  opening's debris: existing art) where it fell. It can be taken apart for
  up to 2 metal (a `costless` entry) at the place's condition, or mined as
  before (its Mine drop is a metal ore). Only the derelict defence's
  blueprint (`sentry_turret`) with no settlement: a turret the player or a
  rival built is another blueprint and leaves nothing new. The death hook
  draws nothing; what the plating gives is rolled when it is taken apart,
  keyed by its tile. The plating is the same entity the damaged opening
  lays aboard, so aboard it can now be taken apart too (the player's own,
  up to 2 metal at the own share); it could only be mined before.

### The measure, again (decisions 9, 10 and 14)

On average over 50 seeds at each condition, every turret beaten first:

| Place, condition | Fixtures (turret plating) | No research | All research |
|---|---|---|---|
| Station, clean | 266 (3.4) | 107 metal, 35 crystal, 5 wood, 4 stone, 1 biomass | 216 metal, 71 crystal, 9 wood, 8 stone, 3 biomass |
| Station, stained | 241 (1.8) | 56 metal, 19 crystal | 115 metal, 39 crystal |
| Station, failing | 227 (0.8) | 26 metal, 9 crystal | 50 metal, 18 crystal |
| Station, derelict | 212 (0) | 10 metal, 4 crystal, 49 metal ore | 20 metal, 7 crystal, 46 metal ore |
| Freighter, clean | 18 (1.5) | 17 metal, 4 crystal, 4 stone | 37 metal, 9 crystal, 6 stone |
| Warship, clean | 20 (1.5) | 16 metal, 7 crystal, 5 stone | 37 metal, 14 crystal, 11 stone |
| Colony ship, clean | 22 (1.5) | 13 metal, 9 wood, 4 crystal | 29 metal, 16 wood, 8 crystal |
| Mothership, clean | 16 (1.6) | 12 metal, 4 wood, 3 crystal | 24 metal, 8 wood, 7 crystal |
| Scout, clean | 8 (1.5) | 7 metal, 3 crystal | 14 metal, 6 crystal |
| Any wreck, derelict | 6 to 19 (0) | 1 to 2 metal, 2 to 5 metal ore | 1 to 4 metal, 1 to 4 metal ore |

- **A clean station** gives about 107 metal and 35 crystal with no
  research, about one Miner's day of metal (about 100 metal ore, smelted
  one for one) and about a colony ship's hold of metal; with all the
  research about 216 metal, two Miner-days.
- **A clean station is worth more than a derelict one,** as wanted: 107
  metal against a derelict's 10 metal and 49 metal ore (about 60 metal
  once smelted) with no research; 216 against about 66 with all of it.
- **Turrets** add little: a clean wreck has 1.5 on average and a clean
  station 3.4, each up to 2 metal at the share; none stand at derelict.
- No made parts, as before.

### Open questions

11. ~~A derelict station's least gives about 200 metal ore.~~ Settled:
    decision 14.
