# Getting a ship: claiming, derelicts adrift, the shipyard

Status: stage 1 built (2026-12-19; "As built (stage 1)" at the end),
stages 2 to 4 planned. The owner's decisions of 2026-12-18 are below
(two rounds), and one of 2026-12-19; the design follows them. What is left open is for
the build. This plan is stage 5 of `multiple_ships_plan.md` ("getting
a ship in play") written out, together with the part of
`derelicts_corruption_plan.md` stage 3 that concerns ships adrift. It
assumes the follow-up "every ship in the one list" (branch
`claude/ships-one-list-f8f89d`, not on `dev` as this is written) is
merged.

## Goal

The player ends up with a second ship by something they did in play, not
by a debug command. There are three places a hull can come from: a ship
taken by boarding, a derelict adrift, and a hull the player builds. A
wreck on a world stays a wreck (decision 7).

## What exists today

- **The one list of ships** (`internal/campaign/ship.go`): every ship has
  an owner (the player, a faction, nobody). With the follow-up merged,
  rival and grey ships are in it.
- **A taken ship** (the follow-up, decisions 14 to 17): a rival ship the
  player's party boarded and cleared stays where it was taken, with no
  owner, drawn grey beside the player's ship. Its deck is its own level
  and is reached from the Star Map's list with no jump. Nothing can be
  done with it but loot it.
- **Changing a ship's owner** is designed in `multiple_ships_plan.md`
  ("7. Changing an entry's owner") and not built. What it lacks: the
  game building one of the player's ships around a level that already
  exists, and a make a player ship can use for a rival's hull.
- **A second ship of the player's** works: its own deck, hold, fuel,
  crew and journeys, the Ships tab, transfers between ships at one place
  (stages 2 to 4). The only way to get one is the debug command.
- **Wrecks on worlds** (`crashed_ship`, derelicts stages 1 and 2): seven
  makes (`standard`, `liner`, `warship`, `freighter`, `science`,
  `builder`, `scrap`), four levels of decay, corruption as looks only.
  Decay sets power, doors, breaches, turrets and loot. They are part of
  their site's level (decision 13).
- **No ship is adrift in space.** The abandoned station is the only
  derelict off a world.
- **Repair pieces that exist:** the Patch order for a hull breach, the
  repair order for a dead door ("Force door"), the FTL drive repair
  (`ftl_drive`: a drive part and machine parts), the reactor, fuel
  refining.
- **Shipyard art and fixtures:** a shipyard console and a welding arm are
  buildable fixtures that do nothing ("DRAFT. Part of a shipyard. Nothing
  is built at it yet."), and `assets/structures/shipyard.png` has a hull
  on the slip in three stages.

## Design

### 1. Where a hull comes from

| Source | Where it is | State today |
|---|---|---|
| A ship taken by boarding | beside the player's ship, where it was taken | built by the follow-up; cannot be claimed |
| A derelict adrift | a place of its own in space | not built |
| A hull the player builds | on a shipyard's yard tiles at a site: a world's surface or a space station | fixtures and art only |

A wreck on a world is not a source (decision 7): it is salvage, as today.
"Be joined by one" (decision 1 of the ships plan) waits for
`civilizations_plan.md` and is out of this plan.

### 2. Making it yours: outnumber them and take the helm

One rule for every ship that is not the player's (decision 1).

- A ship is **claimed** when the player's people aboard outnumber its
  crew aboard and one of the player's people takes the helm.
- It does not need power, a sealed hull or any repair to be claimed.
- A derelict adrift has no crew, so one person at its helm claims it. A
  ship still crewed can be claimed without killing everyone: its crew
  must be outnumbered, by losses or by the party's size.
- Claiming is the change of owner already designed: the ship keeps its
  ID, deck and hold, takes a name from the lore, and appears in the Ships
  tab. The player's people aboard become its crew.
- **Who counts** (decision 11): people able to fight on that deck, the
  player's against the crew's, read when someone takes the helm.
  Sleepers and the downed do not count.
- **The crew that was outnumbered** surrender (decisions 8 and 12): they
  go to the player's brig, and the player decides from there whether to
  let them out. Let out, they join.
- **Greys and the hive do not surrender,** for now (decision 12). A grey
  or hive ship is claimed by the same rule, and whoever of its crew is
  left fights on. (The coordinating session's reading: the helm can
  still be taken while they are outnumbered; the build should say if
  that plays badly.)
- A claimed ship is not yet able to leave. As for any ship of the
  player's, travel needs fuel, a working drive, a shield for FTL, and a
  pilot awake at regular speed (ships plan, decision 5). A claimed ship
  with breaches and no power is the player's, and a great deal of work.
- A hull with no helm left (the `scrap` make, or one whose helm was
  taken apart) cannot be claimed until a helm is built aboard. Whether
  the player may build on a ship that is not theirs is for the build.

This replaces how a ship is "taken" in the follow-up (taken when none of
its crew are left alive, then left with no owner): that stays as what
happens when the party kills everyone and nobody takes the helm.

### 3. A claimed ship of another people

Decision 2: a ship the crew can partly use.

- The claimed ship keeps the hull and fixtures it has. Its make is its
  class (scout, freighter, warship, mothership, the grey saucer).
- The player's crew use a fixture where they could use that kind of
  fixture anyway (a bed is a bed, a locker a locker, a door a door).
- What is particular to the greys or the hive stays as it stands and
  does nothing for the player's crew. It can be taken apart, and the
  player's own fixtures built in its place.
- Which fixtures count as usable is a list in data, per kind.

### 4. Derelicts adrift

A derelict can be floating in space, with no world under it.

- **What it is:** an entry in the one list with no owner, with a make, a
  decay and a corruption rolled from its own seed, as a wreck on a world
  rolls them. Its deck is its own level: the hull alone in open space.
- **Where it is:** a place of its own on the Star Map, away from any
  world, travelled to like any destination. A taken or claimed ship the
  player abandons is a derelict adrift from then on, where it was left.
- **Found like sites** (decision 3): it floats unseen until found, by
  the same means a site is found: a scan, the scanner's watch as a ship
  passes, a quest's star charts, a datapad that names it.
- **How many** (decisions 4 and 14): a random number up to a "max
  derelicts" setting, rolled at the campaign's start. The setting is an
  input box on the New Expedition screen, beside Galaxy size, and
  defaults to 5, 10 or 15 for a small, medium or large galaxy. Play adds
  to them without regard to the cap: a rival ship whose hop went wrong (the
  daily step already rolls this) is left adrift where it failed.
- **From history:** the ones rolled at the start belong to a dead
  star-age people where the galaxy has one, in its makes, decayed by how
  long ago it fell.
- **Getting aboard:** travel there, beam down. A hull with no breach is
  entered through its airlock: a sealed door, forced with the existing
  repair order.
- **What is aboard:** by its decay and story: loot, sleepers, dead power,
  dead or working doors, sentry turrets (derelicts stage 2's rules).
  Corruption is looks only until derelicts stage 4.
- **Claiming:** section 2. Nobody is aboard, so the helm is enough.

Stations in orbit stay with `derelicts_corruption_plan.md` stage 3; a
station is not a ship.

### 5. Building a ship on a shipyard

Decisions 6, 9 and 10: the player builds the ship themselves from hull
pieces, on a shipyard, and launches it if what they built meets the
criteria for a ship. There is no list of makes to choose from and none
to learn.

- **A shipyard is a structure with yard tiles,** and it is the size of
  the ships it can make. Shipyards come in sizes; a bigger ship needs a
  bigger shipyard.
- **Where** (decision 13, for the first version): at a site. On a
  world's surface, or on a space station, built there the same way as on
  the ground. Not aboard a ship, which decision 5 allowed and the owner
  set aside for the first version.
- **The ship is built on the yard tiles** from hull pieces, laid out as
  any building is: hull wall, hull floor, hull door, an airlock, a
  window, and the fixtures a ship needs (helm, reactor, drive mount).
  Each costs metal and parts (`materials_plan.md`); a ship is meant to
  be the largest thing a colony ever builds.
- **The criteria for a ship** (decision 10) are checked when the launch
  is ordered, and the order says which are not met:
  - the hull is closed: every floor tile inside it is walled off from
    the outside, doors and airlocks counting as closed;
  - it has a helm;
  - it is at least a least size.
  Power, a drive, a shield and fuel are not needed to launch, only to
  travel, as for a claimed ship.
- **Launching:** everything on the yard tiles becomes the new ship's
  deck level: the tiles, the fixtures, the items lying there and the
  people standing there. The yard tiles are left bare for the next
  hull. The ship is the player's, in orbit of that world (or beside that
  station), with a name from the lore.
- **The new deck is the standard size** (decision 16): the same level
  every ship of the player's has (100 by 100, 4 deep,
  `ship.LevelWidth`/`LevelHeight`/`LevelDepth`), with the hull placed in
  it and open space around. So the yard limits the hull at launch, not
  the ship's final size: the player keeps building onto the ship in
  space, as they can on any ship of theirs today.
- The yard's fixed outline is what makes the launch buildable: the game
  moves a known rectangle from the site's level to a new one, not a hull
  of any shape found wherever it lies.
- With no ship left (ships plan, decision 7), this is how a colony gets
  the player travelling again.
- **The shipyard console and welding arms** already drawn: the console
  is where the launch is ordered and the criteria are read; a welding
  arm speeds hull work near it. The three-stage hull on the slip is not
  used by this design.

## Stages

1. **Claim a ship you have boarded:** the outnumber-and-helm rule, the
   change of owner, the game building a player ship around an existing
   deck, the fixtures a crew can use aboard another people's ship. Ends
   with a second ship earned in play.
2. **Surrender and the brig:** the outnumbered crew held in the player's
   brig, and let out or not. Needs prisoners, which nothing has today
   (the brig's fixtures exist and say "There are no prisoners yet").
3. **Derelicts adrift:** entries with no owner at places of their own,
   rolled by the galaxy's size under the campaign's cap, and left by a
   rival's failed hop; found like sites; the airlock door; claimed by
   stage 1's rule.
4. **Building a ship:** shipyards and their yard tiles, hull pieces, the
   criteria, the launch that turns the yard's contents into a deck of
   the standard size; the same move enlarges a claimed ship's deck
   (decision 16).

Stage 1 needs the follow-up "every ship in the one list" merged. Stages
3 and 4 are independent of each other and of stage 2, and could be built
side by side.

## Decisions (owner, 2026-12-18)

Asked the eight questions this plan first listed, in the owner's words:

1. **When a ship becomes yours:** "Our crew onboard out numbers theirs
   and we take the helm. It does not need power or to be fully
   repaired."
2. **A claimed ship of another people:** "A ship your crew can partly
   use."
3. **Finding a derelict adrift:** "Floating until found like sites."
4. **How many are adrift:** "random number based on size of galaxy.
   Maybe include a "max" derelicts setting when a user sets up a
   campaign."
5. **Where a ship can be built:** "Also aboard a large ship or claimed
   station", besides on a world.
6. **Makes:** "If by "make" you mean types of ships. I think players
   should be able to build the ship using the hull pieces and launch
   that in space assuming it meets the criteria for a ship." So there is
   no choosing or learning of makes; the player lays out the hull.
7. **Repairing a wreck on a world:** "No, let's leave them as just
   wrecks". This amends `multiple_ships_plan.md` decision 13, which had
   a wreck become an entry on the day it was repaired: it never does.
8. **A boarded crew:** "boarded crew can surrender or join."

## Decisions, second round (owner, 2026-12-18)

Asked the five points the first round raised, in the owner's words:

9. **Where a hull stands while it is built:** "I think I want to make it
   so that the ship yard is a structure with tiles that is the size of
   the ships it can make. You build the ship on the shipyard yard tiles,
   and when the ship is launched everything on those tiles are turned
   transitioned to a deck level."
10. **The criteria for a ship:** "I like your criteria": a closed hull,
    a helm and a least size; power and a drive only to travel.
11. **Who counts when outnumbering:** "I agree": people able to fight on
    that deck, not sleepers or the downed.
12. **Surrender and joining:** "greys and hive don't surrender for now.
    Surrendering/joining puts the opposing crew in your brig. You can
    decide from there if you let them out or not."
13. **Where a shipyard stands, first version:** "For v1, ship yards are
    always planet based. Or I guess "site based" you could build one
    on a space station the same way as on the ground." This narrows
    decision 5 for the first version: not aboard a ship.
14. **The "max derelicts" setting:** "Defaults to 5,10,15 based on
    galaxy size. Shows up as a input box on the campaign settings
    screen."

## Decision, third round (owner, 2026-12-19)

15. **A helm aboard a boarded hull.** Building stage 1 found that no
    boarded hull has a helm: every rival deck is the crashed-ship stamp,
    whose bridge holds a research lab, a work light and a datapad, and
    the grey saucer's cockpit a locker. The owner picked "Both" from
    three options (both / a helm on the bridge only / build your own
    only); this is a pick, not their own wording. As put to them: every
    boarded ship's deck gets a helm on its bridge (the saucer's cockpit)
    when the deck is first built, and the player can also build a helm
    aboard a ship that is not theirs, for a hull whose helm is gone. The
    coordinating session kept the placed helm to boarding decks (wrecks
    on worlds unchanged) and what may be built aboard a ship that is not
    the player's to the helm alone.

## Decision, fourth round (owner, 2026-12-19)

16. **A ship can be built onto in space, and every ship of the player's
    has the same room to grow.** The owner: "I want players to be able
    to expand the size of their ship in space by continuing to keep
    building onto it. This is supported currently already but I think
    the main thing that limits it is the deck level's size." Checked:
    every ship of the player's is built in a fixed level of 100 by 100,
    4 deep, whatever its hull (the five starting hulls are between 25 by
    21 and 36 by 15), but a boarded ship's deck is 64 by 48, 3 deep, and
    a claimed ship keeps that level. Asked whether to record both of
    these, the owner said "Yes, record both in the plan":
    - a ship launched from a shipyard gets the standard deck size and
      can be built onto in space (section 5);
    - a claimed ship's deck is enlarged to the standard size when it is
      claimed (below).

### Enlarging a claimed ship's deck (not built)

Stage 1 turns the boarded deck's own level into the player's ship with
no new level, so a claimed ship is 64 by 48, 3 deep. To give it the same
room as any other ship of the player's, the claim moves the deck's
contents into a standard level: tiles, fixtures, items, people, rooms
and the hold, by one offset, with the hull centred as `Hull.Build`
centres one. This is the same move the shipyard's launch makes (a known
rectangle from one level into a new one), so it is built once and used
by both. A ship claimed before this is built keeps its smaller deck
unless the load enlarges it; that is for the build to say.

Nothing in the game resizes a level, and growing a ship past 100 by 100
is out of this plan.

## Open for the build

- The brig: which ship's or colony's brig a surrendered crew goes to,
  and what happens when the player has none. What a prisoner is: fed,
  guarded, able to break out. What "let out" does besides joining.
- The shipyard's sizes and their costs; the least size of a ship; how a
  ship taller than one level is built on yard tiles.
- Launching from a station: where the new ship is put.
- Memory with many ships: a ship with nobody awake should be frozen and
  stepped cheaply (ships plan, "Open for the build"). An unclaimed
  derelict's deck should be loaded only while someone is aboard.
- The list of fixtures a crew can use aboard another people's ship
  (section 3): drafted in stage 1 (`data/hulls.json`, `claimed_usable`).
- Whether the player may build aboard a ship that is not theirs:
  decision 15, the helm alone.
- What the Star Map draws for a derelict adrift, and its art.

## Art for stages 3 and 4

Drawn 2026-12-19. **Art only: none of it is in `data/assets.json`, a tile
definition or a blueprint.** The generator is
`scripts/art/shipyard_yard.py` (local, not in the repo).

**Yard tiles and the hull window,** a new sheet
`assets/tilesets/tiles_shipyard.png` (512x64; suggest the texture name
`tiles_shipyard`), laid out like `tiles_hull.png`. Tiles are 32x32.

| Piece | Cells (x, y) | Notes |
|---|---|---|
| Yard floor, plain | (0, 0), (32, 0) | two variants; a steel plate to a tile, drawn edge to edge |
| Yard floor, keel mark | (64, 0) | a third variant with a dashed yellow line across |
| Yard floor, hazard band on one side | N (96, 0), E (128, 0), S (160, 0), W (192, 0) | for the yard's outer row, the band on the side that faces out |
| Yard floor, hazard band on two sides | NW (224, 0), NE (256, 0), SE (288, 0), SW (320, 0) | the yard's four corners |
| Hull window | piece m at (m * 32, 32), m = 0 to 15 | the sixteen `hull_wall` pieces with glass let in, in the same order, so a `hull_window` tile is a copy of `hull_wall` with `resource` changed (same `autoTile` and `mixId`, so it joins the wall) |

The band tiles are picked by where a tile sits in the yard's rectangle,
not by an autotile mask: the yard's outline is fixed (decision 9). The
window is drawn for the plain hull only (`tiles_hull`), which is what the
player builds with; the seven makes on `tiles_ships` have none.

**Icons,** 16x16 on `assets/interface/icons.png`, row y = 48:

| Icon | Cell | For |
|---|---|---|
| Launch | (160, 48) | the launch order at the shipyard console |
| Take the helm | (176, 48) | stage 1's order and task, which use the Move icon |
| Derelict adrift | (192, 48) | a derelict on the Star Map and in lists (stage 3) |
| Shipyard | (208, 48) | the shipyard's build category or its yard |

Already drawn and wired: the shipyard console and welding arm
(`ship_stations.png`, row y = 480). The hull pieces a ship is built from
exist: `hull_wall`, `hull_floor`, the airlock and blast door, the helm,
the reactor, the FTL drive.

Not drawn: yards of different sizes need no art of their own (the same
tiles, more of them); the three-stage hull on the slip
(`assets/structures/shipyard.png`) stays unused by this design.

## Out of scope

- Being joined by a ship (`civilizations_plan.md`).
- Stations in orbit and claiming a station (derelicts stages 3 and 6).
- Corruption in play (derelicts stage 4).
- Ship weapons and crippling a ship (`ship_combat_plan.md`).

## As built (stage 1)

Built 2026-12-19 on `claude/claim-ship-432857` from dev 654bf98.
Commits: d590317 (the claim, the change of owner, the deck as a player
ship, the usable list, the two faults), c79a16a (decision 15: a helm on
every boarded deck's bridge, the helm buildable aboard a ship not the
player's; the `ship_claim` vmtest), 9b123ec (the order's task look),
47af529 (`race_greyish` expects the new order), then this section.

### How a claim plays

1. Board a ship as before (an interception, Board). Its deck is built
   once, now with a helm in its command room: the keel's bridge (a scout,
   freighter, warship, the mothership's warship hull) or the saucer's
   cockpit.
2. Beam people aboard. Orders > **Take the helm** (DRAFT): the cursor's
   hover over the helm says whether the ship would be the player's if
   they took it now, and why not ("Outnumbered: 3 of yours able to fight
   aboard against 10 of theirs; you need 8 more", "there is no helm
   aboard"). Away from the helm it says the same for the deck.
3. A click on the helm queues the order: one of the player's people
   (anyone, whatever their job, as a ground click) walks to it. Reaching
   it, the claim is judged then: the player's people able to fight on
   the deck must outnumber the ship's crew able to fight there, or none
   of its crew is left. Able to fight: alive, not down with a grave
   wound, not asleep in a bed (decision 11). Outnumbered, the order ends
   with an alert saying why, and the player orders again.
4. Claimed, at the end of the step: an alert ("The Grey mothership is
   yours: your people hold its helm. She is the Slow Voyager now.", plus
   how many of its crew fight on), a Legends line
   (`faction_ship_claimed`), and the ship is the player's: in the Ships
   tab, on the dashboard, on the Star Map, in the cycle of ships. If the
   player was on the deck they are aboard it, the ship in view.

### The change of owner (campaign, `ship_claim.go`)

`ClaimShip` on the same entry: ID, deck and hold kept; the `Fleet`
dropped (`dropFleet`; a mothership by `DestroyMothership`: its tiers
freeze and its ships scatter, as when it is taken), so its faction's
ship count follows by itself; `LocationID` the place where it was held;
`Owner` the player, `Title` from the lore; `Boarding.Taken`; one Legends
line; the deck's location removed (the game holds a player's ship by the
ship). `CanClaim` says why not (the player's already, nobody aboard). The
same works for a ship taken and left with no owner.

### The deck becomes a player ship, no new level (game, `ship_claim.go`)

- The deck's loaded `MainState` is moved to a new `playerShip` in place:
  out of the loaded locations, its scenario and location cleared, ship
  lighting, spawns suppressed, the ship's build menu.
- The boarding party's settlement aboard is renamed the ship's
  ("<colony> Ship <n>"), so the party are its crew; what they built is
  the ship's. Containers of the kinds the crew can use become the ship's
  hold (the mothership's hoard in the vmtest: crystal, metal, weapons).
- The player's ships that were over the deck are over the place again,
  as is the claimed ship.
- Saved, its level is `ship_<id>.json.gz` as before; loaded, it is built
  as any ship of the player's from that file.
- **A claimed ship's hull:** its make is its people's class (scout,
  freighter, warship, mothership, saucer), which names none of
  `data/hulls.json`'s hulls. That is how it is known (`claimedShip`): its
  hull (`ship.Claimed`) has no map, its middle where the hull was stamped
  (the level's `boarding_ship` region), named by its make ("Mothership"
  in the Ships tab). No new field, so **the save's shape is unchanged and
  `CampaignVersion` stays 4.**

### The helm (decision 15)

- `placeBridgeHelm`: when a boarded deck is first built, a helm on the
  free floor tile nearest the middle of its room named Bridge or Cockpit,
  off the keel's row; with no such room, by the hull's middle. Boarding
  decks only; wrecks on worlds, stations and history are unchanged.
- **Decks built before this (in a version 4 save) have no helm.** The
  player can build one there: on the deck of a ship that is not the
  player's, the helm (and nothing else that is built only aboard) is in
  the build menu, in the doctrine's bridge category.

### A ship the crew can partly use (decision 2)

`data/hulls.json`'s `claimed_usable` (DRAFT) lists the kinds the crew use
aboard a claimed ship: bed, storage locker, mineral bin, hazmat vault,
fuel tank, cargo stack, research lab, work light, airlock, blast door,
armoury rack, teleporter, helm. Any other kind, unless the crew built it
there, does nothing for them: no work is done at it
(`workerai.Unpowered`'s hook) and a container of its kind is not part of
the hold. It can be taken apart by the found-fixture rules. Today every
fixture the ship stamps place is on the list; the rule is for grey or
hive fixtures when decks carry them.

### What a claimed ship can and cannot do

- Can: be viewed and boarded, transfer people and cargo with another
  ship of the player's at the same place, build (the ship's full build
  menu), take things apart, be renamed, beam down to the world below.
- Its awake limit (DRAFT, for the owner): the larger of the beds aboard
  and the player's people aboard at the claim.
- It has no pods, no transit shield and no drive of the player's kind.
- **Travel (for the owner):** travel today checks only fuel in the
  ship's own hold (and the damaged opening's drive), for every ship of
  the player's: no check for a working drive, a shield or a pilot exists
  (ships plan, decision 5, not built). So a claimed ship can fly on fuel
  alone until those checks exist. It starts with whatever fuel was in
  its hold (none on the vmtest's mothership); fuel can be sent across
  from another ship.

### The crew that was outnumbered (interim, until stage 2)

They keep their fighting AI and their faction and fight on, aboard what
is now the player's ship: they attack the crew, who fight back and can be
ordered to attack them. A ship of the player's in the background raises
the usual incident alerts when its people are hurt. The coordinating
session's reading for peoples other than greys and the hive (the owner
said only "greys and hive don't surrender for now"); surrender and the
brig are stage 2. In play, the helm can be taken past a crew still
fighting only if the walker reaches it alive; the test run with the
greys' saucer had three of a party of four downed by its three greys
before anyone got there, so in practice the crew are worn down first.

### The two faults from the last piece

- A level of open space alone (a ship's deck before its hull is
  stamped) no longer logs "landing reserve: no plaza fits on this level"
  (`generation.hasGround`); a level with any ground still does.
- A save deletes the level file of any ship no longer in the list
  (`dropGoneShipFiles`), once the campaign that no longer names it is
  written: until then a save on disk may still need it.

### Choices made in the build (drafts for the owner)

- The order is a task of the deck's settlement (`HelmAction`), taken by
  anyone, so a claim pending is saved with the deck and taken up again
  after a load.
- Outnumbered at the helm, the order ends; the person does not wait
  there.
- Words, all DRAFT: "Take the helm", the hover and alert lines; the task
  look uses the Move icon.

### Known problems

- Unusable fixtures stop work at them and are left out of the hold;
  beds and doors of an unlisted kind would still be used (none exist).
- The claimed ship's deck keeps the boarding level's size (64 by 48) and
  regions.

### Missing art

None needed. The optional icon for the Take the helm order and task is
drawn and not wired: a ship's wheel at (176, 48) on the `icons` sheet
("Art for stages 3 and 4"); the order still uses the Move icon.

### Tests

- Campaign `ship_claim_test.go`: a held ship claimed (entry kept, fleet
  dropped, faction's ships one fewer, place stored, deck gone, Legends,
  list rules hold, not twice; the player's own refused); a taken ship
  claimed; the mothership claimed (lost to the greys).
- Game `ship_claim_test.go`: outnumbering (3 to 3 refused; a downed
  crewman makes it 3 to 2; the downed and one asleep in a bed count on
  neither side; a helm reached while outnumbered claims nothing); a
  crewless ship needs only the helm, none aboard refused, the helm alone
  buildable there; the claim walked end to end (the order queued once,
  a person reaches the helm, the same entry and level, the faction's
  ship gone, Legends, in view, the party its crew, the loot its hold,
  orbits, a lab usable and the greys' armory not), checked for the game's
  ships, `vmPlayerShips`, the Ships tab, `ShipAt` and the hull's middle
  before and after a load; the order saved with the deck; the helm on
  the saucer's cockpit and a keel hull's bridge; the usable list's kinds
  exist; a save drops a gone ship's file and keeps the rest.
- Generation `landing_ground_test.go`: open space has no ground, a
  docking deck has.
- vmtest `ship_claim` (new): outnumbered hover, the helm free, claimed
  aboard, the Ships tab, the Star Map. `race_greyish`'s order list gains
  "helm".

### Checks

Logs in the main checkout's `.claude/checks/`. Baseline: `d727a58/` (the
same code as dev 654bf98), and dev's `vmtest-all` run here from a scratch
worktree of 654bf98.

- **9b123ec:** `make test` (2 min 27 s) passes in full. `make vmtest-all`
  (3 min 35 s): 85 of 86 pass; `race_greyish` failed on its list of the
  greys' orders, which now has the helm (fixed in 47af529).
- **47af529** (a vmtest script only since 9b123ec): `race_greyish` alone
  passes; the history dump (2 s) is identical to the baseline's; `make
  soak` (7 min 45 s): every table row and PASS line identical to the
  baseline's, no FAIL. `vmtest-check` not run: `vmhook.go` is unchanged.
  An earlier `make test` on c79a16a failed `TestEveryActionHasALook` and
  `TestEveryModeHasALook` (the new task and cursor had no look): fixed in
  9b123ec.
- **vmtest states against dev's:** with `hud.orders` set aside (it gains
  "helm" in every human and grey run), 84 scripts are byte for byte the
  same. `factions_intercept` moved only by the mothership deck's helm
  (`site_structures.helm` 1 in states 2 to 4, and in view in state 3).
  `ship_claim` is new.
- **The game's log** across all 86 scripts: "landing reserve: no plaza
  fits" is gone; the one new line is `[claim] fl2 claimed as …`, once,
  in `ship_claim`. No new repeating line.
- **Frames:** `vmtest/out/ship_claim/c79a16a/` (and in the 9b123ec run):
  `0001_outnumbered.png`, `0002_helm_free.png`, `0003_claimed_aboard.png`,
  `0004_ships_tab.png`, `0005_starmap.png`;
  `vmtest/out/factions_intercept/9b123ec/0003_deck.png` (the helm on the
  mothership's bridge).
