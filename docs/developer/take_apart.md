# Taking things apart

The Take apart order (`docs/brainstorm/dismantling_plan.md`, stage 1): one
of the player's own fixtures is taken apart by a Labourer for some of what
it cost. Every name, text and number is a draft.

## Files

| File | What |
|---|---|
| `data/take_apart.json` | `own_share` (0.5 before research: each unit of the cost comes back on its own roll), `own_share_by_tech` (0.75 with `careful_dismantling`, 1.0 with `full_recovery`), `work_share` (0.5 of the build time), `found` (stage 2's shares by condition, unused) |
| `data/research.json` | `careful_dismantling`, `full_recovery` (after it): in the colony's research list (`data/factions.json`) |
| `internal/takeapart` | Loads the data; `Roll` (what comes back), `Work`, `Text` |
| `internal/task_requests/take_apart.go` | `TakeApartAction` (`"take_apart"`) and `TakeApartRequest{Blueprint, Progress, Required}` |
| `internal/workerai/take_apart.go` | The handler; `InUseWhy`, `TakeApartWaiting`, `TakeApart` (empty the store, end what points at it, remove it, drop the return) |
| `internal/game/cursor_tool_take_apart.go` | The cursor mode: hover, click, the drag box, the warning, `takeApartWhy` (what is refused and why), `noticeTakenApart` (panels let go) |
| `internal/components/BuiltComponent.go` | `Built{By}`: the settlement whose people built a fixture |

The order is in the colony doctrine's Orders list (`data/factions.json`,
`interface.orders`), after Patch; a race run and the rivals do not have it,
and no director gives it. Its task look is `take_apart` in
`data/task_looks.json` (the construction family, no icon yet). The
Labourer job takes it (`data/lives.json`, `jobs[labourer].actions`).

## The order

- **Hover** (`takeApartTool.Hover`): "Take apart: Storage Locker, up to 2
  metal" (the build cost), a warning if something is lost, and "It waits:
  ..." if the fixture is in use; or "Cannot take apart: X" with the
  reason.
- **Click** orders one fixture. One with something growing or penned in it
  (`takeApartWarning`) says "Click twice to take it apart" on hover; the
  first click posts the warning to the message log and the hover then reads
  "Click again to take apart: X"; a second click on the same fixture
  orders it. There is no confirm modal in the game; this is the
  "click again" pattern the FTL button and the tutorial's Skip use.
- **Drag** (the marquee, `commitMarquee` → `commitTakeApart`): every
  fixture under the box, once each. Tiles (walls, floors, stairs, rubble)
  are never picked. Refused fixtures and ones that would warn are skipped,
  and a line says how many.
- **The task** is on the fixture's own tile, with the fixture's blueprint
  in its data and no entity pointer, so it saves as plain data
  (`settlement/persist.go`). Cancel removes it as any order on the tile.
  On a fixture wider than a tile, the square and the Cancel click are on its
  centre tile.

## The work

`handleTakeApartTask`: the fixture of the order's blueprint on its tile
(`FixtureAt`); none, and the order ends. A Labourer walks beside its
footprint and works `takeapart.Work(build_time)` steps (Str); a fixture
that has come to wait for a repair (a door killed into a Force door order)
ends the order instead, so a take-apart and a force never sit on one door.
Then it calls
`TakeApart`:

1. **What comes back** is `takeapart.Roll(key, cost, share)`: each unit of
   the build cost on its own roll, made parts whole, so a cost of one
   circuit can come back as none. The share is `workerai.OwnShare(owner)`:
   the highest of `own_share` and the share of each known tech
   (`Data.ShareFor`, through `SettlementKnowsTech`); the hover shows the
   same share (`MainState.takeApartShare`, `shareText`), without a word on
   research. The source is seeded
   from the key `"<blueprint>@x,y,z"`. It draws nothing from the game's
   random source, and the same fixture on the same tile always gives the
   same, so a save and a load cannot roll it again.
2. **A store's contents** (its own `Items`; a storage pocket's other doors
   keep theirs) are put down on its tile as loose things. A tile holds any
   number of loose stacks, so nothing is lost. The game's own way with a
   destroyed store (`OnEntityDead` → `pocketDoorLost`) moves a pocket
   door's things to its other doors and loses an ordinary locker's, so it
   is not used.
3. **What points at it is ended** (`endOrdersAt`): the owner's queued orders
   on its footprint (a craft at its bench, research at its lab, a vat's
   tending, a sleep in its bed, a build on its tile), with anything
   delivered to them dropped on the tile; hauls to or from it (Retrieve
   `Dest`, Relocate `Source`/`DestEntity`); workers' `DropOffDestEntity`
   and `GatherTarget`; other take-aparts of it.
4. It goes from the level (`RemoveEntity`: both lists and the index of
   every footprint tile), the return is dropped on its tile, and
   `workerai.TakenApart` is counted. `OnTakenApart` makes the game forget
   the level's pens at once.
5. Each frame, `noticeTakenApart` closes what still holds a fixture taken
   apart since the last frame: the entity inspector, the storage
   inspector, the structure panel, the crafting and research modals, the
   selection and a pending Relocate.

What needs nothing: a bed's owner lives on the bed; a person's known bed
(`NeedsComponent.LastBed*`) is checked when used (`NeedsSystem.findBed`);
room departments, pens, lights, jobs' workplaces and storage totals are
counted from the level each time.

## In use

`InUseWhy` (the order is not taken while it is: `takeApartWaits` in
`pickAffordableTask`; a worker holding it when it becomes busy puts it back):
a pod with a sleeper; a living body on its footprint (a bed's sleeper, a
patient); a worker whose current order is worked at it (a craft at its
bench, a sleep in its bed, a carry to it, a stasis order at it, any order on
its tile); a worker hauling to or from it. The tile's hover panel says why
(`taskWaiting` → `TakeApartWaiting`).

## What is refused

`takeApartWhy`, first match:

| Refused | Reason (DRAFT) | Why |
|---|---|---|
| Gate controls (dark or lit) | a gate's controls are never taken apart | the run's gates |
| Station generator | it powers the station | a repaired one sets the station's power flag; taking it would not clear it |
| A live sentry turret (`derelict.Rules().DefenceBP`) | it is a live sentry turret: beat it first | beaten, it leaves Fallen Plating to take apart |
| A violet growth | it will not come away | decision 11 |
| A dead door (derelicts stage 2) | the door is dead: force it open first | its Force door order; forced, a found door can go |
| Anything `Repairable` (a dead drive, a broken generator, dark gate controls) | it waits to be repaired | repair-only things |
| A `QuestTarget`, `Datapad` or `FoundThing`; a mission's found pod | a mission or quest needs it | quests and missions |
| Aboard: the FTL drive (up or down) | the ship flies on it | flying |
| Aboard: the transit shield | it shields the pods in FTL | without it sleepers wake mid-hop and are exposed |
| Aboard: the teleporter | it is the ship's hold | the beam hold, where fuel and beamed cargo land (`beamHoldEntity`) |
| Aboard: a fuel tank | it is the ship's fuel store | the fuel store |
| Aboard: any store holding fuel | the ship's fuel is in it | fuel set down on the floor is not counted for a hop until hauled back |
| While the tutorial runs: what its steps build, and any teleporter (its supply pad) | the tutorial needs it | the tutorial counts them |
| A living settlement's (its `Built` mark or a store's owner naming a settlement with someone on the level; a faction's ground by `stationOwner`) | it belongs to another settlement | stage 3. A settlement with nobody left (a ruin's) owns nothing |
| A fixture with no build cost and no `costless` entry | it was never built | nothing to take it apart into |

Not protected (the owner's decision: the player's call): every door, one
holding the air in included; life support, the teleporter pad, the helm and every other
ship station (none does anything a flight needs today); the last pod, bed,
stove or vat (the player's choice: a pod with someone in it waits, and a
hop without pods is taken awake).

## "Your own" and found

Aboard one of the player's ships every fixture is the player's: what the
hull placed, what the expedition stowed, what was built. Which ship is the
level's own (`wm.shipOfLevel(s.level)`), not the ship in view, so it holds
with two ships. On a site a fixture is the player's when its `Built` mark
names the player's colony. The build handler (`handleBuildTask`) marks every
fixture it places for its builder's settlement, a rival's included; the
tutorial's supply pad is marked the colony's. A fixture built before the
mark existed has none.

Every other fixture on a site is **found** (stage 2): a wreck's, a
station's, a ruin's. `takeApartFound` gives its condition, the decay of the
place it stands in:

- a wreck: the last of `Level.DecayedPlaces` whose rectangle holds it (each
  a `world.PendingPlace`, its decay rolled from the place's own seed by
  `derelict.RollShip`; `internal/derelict/decay.go`);
- a station: the level's `station_decay` flag (the primer sets it from
  `StationLook`);
- anything else (a departed faction's ruin, a lore stamp): `found_unknown`
  (stained, decision 12), with a wreck's factors.

A place keeps the condition it was found in, however long the player lives
there. The condition is read when the order is given and saved in the order
(`TakeApartRequest.Found`, `Decay`).

### The found share

`own share (with its research) x factor[condition]`, the factor a
station's (`station_found_factor`: 0.4, 0.25, 0.12, 0.05) or a wreck's and a
ruin's (`found_factor`: 1, 0.7, 0.4, 0.15) (decision 9). Research helps in
wrecks too and found never beats built. `takeApartFound` gives a `foundAs`
(found, decay, station); the order saves all three.
`MainState.takeApartShareOf` gives the hover the same share the worker
rolls at (`handleTakeApartTask`: `OwnShare(owner)` times
`Data.FoundShare`). A derelict fixture whose roll gives nothing has a
`found_least_chance` (0.25, decision 14) of `found_least` (1 metal ore, as
rubble gives; `found_least_at`, decision 10), drawn from a source of its
own keyed like the return (`Data.leastComes`); the hover says the chance
(`Data.LeastText`), never a promise.

### Costless fixtures

`costless` in `data/take_apart.json` gives a found fixture with no build
cost a cost and a build time. What wrecks and stations place (a census of
50 seeds of each, `take_apart_strip_test.go`):

| Placed | Gives | Why |
|---|---|---|
| Lockers, bins, vaults, tanks, silos, beds, labs, work lights, airlocks, blast doors, a fuel refiner | its build cost (`data/build.json`) | built things |
| `station_console` | 2 metal, 1 crystal (work 5) | a station's console; no build entry |
| `station_light` | 1 metal, 1 crystal (work 2) | as a work light |
| The growths (`derelict.Get().Growths()`) | refused: "It will not come away." | decision 11: removed by killing its sources, with the corruption plan's stage 4; the line never names the growth |
| `ship_debris` (Fallen Plating) a beaten turret leaves | 2 metal (work 2) | decision 13; mined as before too |
| `station_generator_broken` | refused: waits to be repaired | |
| Gate controls, the generator | refused | |
| `sentry_turret` | refused while alive; beaten, it leaves Fallen Plating (`turretFell`, from the clean-up's death hook) | |
| Datapads, the keycard, loot, old finds | items, not fixtures: hauled as they are | |
| A store's contents (old finds included) | set down on its tile first | |

The make doors (`ship_*_door_N`, `station_*_door_N` in derelicts.json) are
looks: the entity stays an `airlock`, and gives an airlock's cost.

## Tests

`internal/game/take_apart_test.go` (stage 1) and
`internal/game/take_apart_strip_test.go` (stage 2).
`TestTakeApartStripKeepsWhatARunNeeds` builds every wreck kind and stations
at every condition on 50 seeds, takes apart everything the order allows,
and checks every need (a quest's or mission's thing, a log, the keycard,
the generator, a sleeper, a gate's controls) still stands and nothing a
colonist reached before is out of reach; it logs what stripping gives by
material (the measure). `TestTakeApartMeasureMinerDay` (with
`TAKEAPART_MEASURE=1`) measures a Miner's day. `TestTakeApartEveryBuildable` walks every
`is_entity` entry of `data/build.json`: places it aboard, protected ones
refused with their reason, every other taken apart with a store's item, a
queued order with something delivered, a haul and a drop-off pointing at
it, a bed's owner and a person's known bed, and checks nothing is left that
points at it. A fixture added to `build.json` is covered without a change.
vmtest: `vmtest/scripts/take_apart.jsonl` (own), `take_apart_found.jsonl`
(found: a ruin's and a wreck's hover at two conditions, a turret refused,
a wreck stripped).

The hover text is the HUD's context box, which wraps its own lines; the
hover details panel (`gui/tooltip_wrap.go`, `wrapDetail`) is not used.

## Stage 3

Other factions taking things apart, and breaking up a whole ship
(`multiple_ships_plan.md`, decision 8). Not built.
