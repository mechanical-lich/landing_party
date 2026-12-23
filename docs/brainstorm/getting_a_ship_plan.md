# Getting a ship: claiming, derelicts adrift, the shipyard

Status (corrected 2026-12-23): all five stages built and on `dev` (stages 1,
3, 4 and 5 2026-12-19, stage 2 2026-12-20; "As built (stage 1)" to "As built
(stage 5)" below). The follow-up it assumes, "every ship in the one list",
is merged. The owner's decisions of 2026-12-18 are below
(two rounds), and three rounds of 2026-12-19; the design follows them. What is left open is for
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

> **Note, 2026-12-23:** this section is as it was before the stages below.
> Built since: changing a ship's owner to the player (stage 1), derelicts
> adrift in space (stage 3), and shipyards that build ships at the console
> (stages 4 and 5).

## Design

### 1. Where a hull comes from

| Source | Where it is | State today |
|---|---|---|
| A ship taken by boarding | beside the player's ship, where it was taken | built by the follow-up; cannot be claimed |
| A derelict adrift | a place of its own in space | not built |
| A hull the player builds | on a shipyard's yard tiles at a site: a world's surface or a space station | fixtures and art only |

> **Note, 2026-12-23:** all three are built: a taken ship can be claimed
> (stage 1), derelicts are adrift (stage 3), and the player builds and
> launches hulls (stages 4 and 5).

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
5. **The shipyard, second pass** (decisions 23 to 26): hulls of several
   decks, a station's yard on a gantry over open space, and the
   Shipbuilding techs. Built: "As built (stage 5)".

> **Note, 2026-12-23:** stages 1 to 4 are built as well, each with its own
> "As built" section below. There are prisoners now (stage 2).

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

## Decisions, fifth round (owner, 2026-12-19)

The four questions stage 3's build raised ("As built (stage 3)"). The
coordinating session gave the owner a pick for each and asked "Go with my
picks on all four questions and have the session apply them before you
merge?"; the owner replied "Yes, apply them". These are the owner's
decisions by approving picks, not their own wording.

17. **A gone star-age people:** a people that fled counts, as well as one
    that died out. Their derelicts take their makes and are decayed by
    when they left.
18. **The Max derelicts box** has a row of its own: the rows below Galaxy
    size move down a row, and the box sits in the form's own column, not
    the left margin.
19. **A failed hop's derelict** stays close, 6 units short of its world.
20. **Unclaimable hulls** stay as built: a scrap hull and one at the worst
    decay have no helm, and the player can build one.

## Decision, sixth round (owner, 2026-12-19)

21. **The FTL drive for a built ship.** Asked how a new ship gets a drive
    (stage 4's question 4: the drive's only build was the repair, which
    needs a quest's drive part), the owner: "Let's make the FTL something
    we can research how to build, which then unlocks it as something we can
    build for new ships." Built as "The FTL drive (decision 21)" under
    "As built (stage 4)".
22. **A claimed hull's drive.** The build's question 6, relayed by the
    coordinating session as "treating a rival hull's drive as working,
    since their ships already hop, but a derelict's as dead until you
    build one"; the owner: "Go with the recommendation". The owner's
    approval of the build's recommendation, not their own wording. Built
    under "The FTL drive (decision 21)".

### Enlarging a claimed ship's deck (built in stage 4)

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

## Decisions, seventh round (owner, 2026-12-19)

Asked stage 4's four open questions (its as-built, "Questions for the
owner", 1, 2, 3 and 5), each with the coordinating session's pick. In the
owner's words:

23. **Hulls of several decks:** "Let's support multideck builds". (The
    pick put to them was to keep one level for now; they chose
    otherwise.) A hull built on a yard over more than one level launches
    whole: the launch carries the yard's column, up to the standard
    depth of 4 decks, not only the yard's own level.
24. **A station's yard:** "I agree, let station yards stand over open
    space beside its hull like a gantry". So a station is not limited to
    the small yard its rooms can hold.
25. **What a launch takes:** "I agree, only what's inside the hull.
    (Makes multideck builds easier too)". As built in stage 4: the hull
    and what stands on it; a person or thing on a bare plate outside the
    hull stays, as do creatures and rivals that are not the colony's.
26. **The console and welding arm:** "Put them behind tech. I like the
    idea of a Shipbuilding tech tree". So shipbuilding is researched,
    and is a small tree of its own, not one tech.

### The second pass, as a draft (built: "As built (stage 5)")

The coordinating session's draft of what decisions 23 to 26 ask for; the
numbers and the tree's shape are for the build to propose and the owner
to change.

- **Several decks:** the yard marks a column, not one level. The closed
  hull check runs on every deck that has hull on it, with stairs or
  hatches joining them counted as inside; the helm may be on any deck;
  the least size counts floor on all decks. The launch moves every deck
  of the column by one offset into the standard level, lowest deck to
  `ship.HullDeck`. What stands in the column outside the hull stays
  (decision 25), on whichever level it is. Open: what holds an upper
  deck up while it is built on a site (the site's own rules for floors
  over air), and how the yard's outline is shown on the levels above.
- **A station's gantry:** at a station, a yard is laid over open space
  against the station's hull: its plates are built outward from an edge
  of the station, and builders work it in suits. On a world a yard still
  needs clear, level ground. Open: where the gantry may attach, and
  whether its plates need the station's power.
- **The Shipbuilding techs:** a small tree in the colony's research.
  Draft shape: *Shipbuilding* (the small yard, its console, the hull
  pieces) leads to *Yard Machinery* (the welding arm, the medium yard),
  then *Heavy Yards* (the large yard), with *FTL Drive Construction*
  (decision 21) moved to hang from Shipbuilding. Like the drive's tech,
  none of these may be taken by the settlement director or a faction,
  so the soaks do not move.

## Decisions, eighth round (owner, 2026-12-20): surrender and the brig

Stage 2. Asked to look into it, the owner added: "I also want to include
the option that a crew may decide to not surrender and may try fighting
to the death (or until knocked down)". The coordinating session then put
six questions, each with a recommendation; the owner's answers, in their
words:

27. **What decides surrender or fighting on.** Recommended: a roll at
    the claim, likelier to be surrender the worse the crew is
    outnumbered and the more of them are hurt; the crew decides
    together. The owner: "I think for starters this is a good way to
    approach it. In the future I'd like it to be part of a personality
    trait or stat that influences how much "fight back" they have."
28. **The knocked-down are spared.** Recommended: the player's people
    stop attacking an enemy who is down, who is then carried to the
    brig; killing one takes an Attack order. The owner: "Similar to
    above, I think this is a good way to start. I do in the future want
    to have a way for some colonists to be more likely to outright kill
    without an order during combat."
29. **With no brig.** Recommended: prisoners are held in the room they
    are in on the claimed ship, a makeshift cell that needs one of the
    player's people awake aboard as a guard; unguarded, they can break
    out and fight again. A real brig holds them with no guard and lets
    them be moved to another ship. The owner: "I like this approach".
30. **No breaking out of a real brig,** in the first version. The owner:
    "Agreed".
31. **Who joins when let out.** Recommended: a crew that surrendered
    joins the player's crew when let out; someone taken after fighting
    until knocked down may refuse, and can only be released or kept.
    The owner: "Agreed for v1".
32. **Ships only.** Recommended: boarded ships now, not rival colonists
    on the ground. The owner: "Let's start with ships and save ground
    for when we do the civilizations plan."

### Surrender and the brig: the design (stage 2, built: "As built (stage 2)")

Follows decisions 8, 11, 12 and 27 to 32.

- **Who it applies to:** the crew of a ship the player has boarded. Greys
  and the hive never surrender (decision 12); today that leaves the
  rival human expedition's crews.
- **The moment:** the claim (decision 1: the player's people outnumber
  the crew and one takes the helm). The crew left able to fight decide
  together, by a roll: surrender, or fight on. The chance of surrender
  rises with how badly they are outnumbered and with how many of them
  are hurt or down. The numbers are data.
- **Surrender:** they stop fighting, at once and for good, and become
  prisoners. They are not the faction's any more and attack nobody.
- **Fighting on:** they fight until dead or knocked down (a grave wound
  puts a person down, as the wounds system already does for human
  rivals). The player's people do not attack someone who is down; an
  Attack order on them is the only way they are killed. A downed enemy
  is a prisoner, taken alive.
- **A prisoner** is held, eats the player's food, does no work, and can
  be treated by a Medic like anyone hurt. Each prisoner remembers how
  they were taken: surrendered, or taken down fighting.
- **The brig:** a room with a cell (the brig's fixtures: the brig field
  or cell door, a cell cot) on a ship of the player's at that place.
  Prisoners are walked, or carried if down, to it. A prisoner in a real
  brig needs no guard and cannot break out (decision 30), and can be
  moved between the player's ships like cargo that walks.
- **With no brig:** the prisoners stay in the room they are in on the
  claimed ship, a makeshift cell. It holds while one of the player's
  people is awake aboard. With nobody awake aboard, the prisoners may
  break out: they are the faction's again and fight.
- **What the player may do with each prisoner,** from the brig's console
  or the prisoner's own panel:
  - **Let out:** one who surrendered joins the player's crew, as one of
    their people from then on. One taken down fighting may refuse (a
    roll when first asked, kept); a refuser cannot be let out.
  - **Release:** put off at the place the ship is at; gone from the
    game, with a Legends line.
  - **Keep:** nothing changes.
- **What it leaves for later** (the owner's words above): a personality
  trait or stat for how much "fight back" a crew has; colonists more
  likely to kill without an order. And from `ship_stations_plan.md`
  decision 7: questioning, trading back, and holding greys and other
  creatures, which wait for the civilizations plan and the brig's other
  stations.
- **On the ground:** not in this stage (decision 32).

## Open for the build

- Surrender and the brig: the surrender roll's numbers; what makes a
  room a brig (which fixtures, and whether it needs power); how a
  prisoner is walked or carried there and by whom; a prisoner's food
  and what happens when there is none; the refusal's chance; what the
  crew list and the Ships tab show for prisoners; whether a makeshift
  cell's prisoners count against the ship's awake limit.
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

> **Note, 2026-12-23:** the sheet is registered and in use
> (`data/tiledefinitions/zzzzz_shipyard.json`), as are the Launch, Take the
> helm and Derelict adrift icons. The Shipyard icon at (208, 48) is not
> used.

**Yard tiles and the hull window,** a new sheet
`assets/tilesets/tiles_shipyard.png` (512x64; suggest the texture name
`tiles_shipyard`), laid out like `tiles_hull.png`. Tiles are 32x32.

| Piece | Cells (x, y) | Notes |
|---|---|---|
| Yard floor, plain | (0, 0), (32, 0) | two variants; a steel plate to a tile, drawn edge to edge |
| Yard floor, keel mark | (64, 0) | a third variant with a dashed yellow line across |
| Yard floor, hazard band on one side | N (96, 0), E (128, 0), S (160, 0), W (192, 0) | for the yard's outer row, the band on the side that faces out |
| Yard floor, hazard band on two sides | NW (224, 0), NE (256, 0), SE (288, 0), SW (320, 0) | the yard's four corners |
| Gantry plate (added later, see stage 5's "Missing art") | variant v at (v * 32, 64), v = 0 to 10 | an open truss over space for a station's yard; the sheet is now 512x96 |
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

### The crew that was outnumbered (interim, replaced by stage 2)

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

> **Note, 2026-12-23:** wired since: the order uses its own icon
> (`data/task_looks.json`, `helm`).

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

## As built (stage 2)

Built 2026-12-19 on `claude/surrender-brig-5e4f8b` from dev 32f821b.
Commits: 88b6787 (surrender, the downed spared, prisoners, the brig and
makeshift cells, the prisoner's panel, the crew list and Ships tab, tests,
vmtest scripts, developer and player docs), then this section. Developer
reference: [`docs/developer/prisoners.md`](../developer/prisoners.md);
player docs: `docs/player/rival_colonies.md`, "Prisoners". **The save's
shape changed (a level's prisoners): `CampaignVersion` is 8; older saves are
refused.**

### How it plays

- **Surrender** (decisions 8, 12, 27). Board a rival colony's ship, beam a
  party aboard, take the helm as stage 1 has it. At the claim the crew's
  people who are down are taken prisoner; those able to fight decide
  together by one roll. Surrendered, they stop at once and for good: their
  fighting script goes, they leave their crew (not counted as its people
  able to fight; counted back as its people alive) and are prisoners of
  the ship's settlement. The claim's alert says which: "Her crew surrender:
  2 are your prisoners." or "Her crew will not surrender: 2 fight on." (and
  "1 of her crew down are taken prisoner."). Greys and the hive never
  surrender (data: `never_surrender`); their crews take no wounds, so they
  are never down either: they fight on until dead, as in stage 1, and no
  grey or hive body is ever a prisoner.
- **Fighting on** (decision 28). They keep fighting. Aboard a boarded deck
  or a claimed ship, a crew member who goes down takes no turn (their
  script waits), any attack under way on them ends ("Spared them"), and at
  the next tick they are taken prisoner, "taken down fighting", with an
  alert ("Pell is down and taken prisoner aboard the Steady Heron."). A
  plain click, the guard rung and a rogue bump never pick a prisoner; the
  Attack cursor's click on one who is down (a prisoner taken fighting, or
  one of the crew down not yet taken) names them, and that attack goes on
  until they die. One who surrendered is never a target, down or not.
  The same holds before the claim: crew down on a boarded deck are the
  boarding party's prisoners, and the party's at the claim become the
  ship's. Nothing changes on a world, a station or a derelict's deck.
- **A real brig** (decisions 29, 30). A cell is a **cell cot** with a
  **brig field** or a **cell door** within 4 tiles on its deck, on a ship
  of the player's; **no power is needed**. Anyone of the holder's free
  (idle, on shift in a run of lives) takes a prisoner out of a cell to the
  nearest free one aboard as work (a new task, "To the brig": walked, or
  dragged if down, as the carry drags; laid on the cot from the open tile
  beside it). A prisoner on a ship with no free cell, while another of the
  player's ships at the place has one, is beamed across, as people go
  across, and taken to it there. In a cell they need no guard and never
  break out. From a cell they can be moved to a free cell of another ship
  at the place (the panel's Move).
- **No brig** (decision 29). They stay where they stand, a makeshift cell.
  It holds while one of the holder's people aboard is alive, not down and
  not asleep. With none, an alert once ("Nobody of yours is awake aboard
  the Steady Heron to guard 2 prisoner(s) in a makeshift cell: they may
  break out."), and each hour every one of them able to walk rolls to
  break out: their crew's again, armed with their fighting script,
  hostile ("Unguarded, Pell, Thorn broke out aboard the Steady Heron and
  fight again!"). One down does not break out. A boarded deck left with
  none of the player's aboard (the ship goes on) frees its prisoners: they
  go with it.
- **A prisoner** (decision 8). Held: no script, no worker, no task. Their
  turn (`PrisonerSystem`): their wounds heal or worsen with no camp care,
  so they are the Medic's patients as anyone hurt aboard (they count for a
  Medic's rounds and for keeping the Medic's job); they grow hungry, eat
  what they carry, then a food item from a container of their holder on
  the level (brought to them), and with none they starve as anyone does.
  They keep their gear and their faction's name (so their crew still
  fighting does not turn on them).

### What the player sees and can do

- **The prisoner's panel**: a click on a prisoner (they come before the
  cot they lie on) opens the inspector with a Prisoner section first:
  "Surrendered aboard the Steady Heron." or "Taken down fighting aboard
  ...", "Held: in a cell of the brig. No guard is needed." / "in a
  makeshift cell, guarded while one of yours is awake aboard." /
  "..., unguarded: they may break out.", and what letting them out would
  do. Buttons: **Let out**, **Keep**, **Release**, and **To <ship>** when
  they are in a cell and another ship at the place has a free one.
  - Let out (decision 31): one who surrendered joins the ship's crew as one
    of the player's people: a worker of its settlement, the crew's
    faction, in a run of lives a life rolled (traits, origin; their name,
    look and body kept) with a Past line ("Star date 0: surrendered aboard
    the Steady Heron, and joined the crew."), and the Legends line
    `prisoner_joined`. One taken down fighting is asked once: a refusal
    (data: `refuse`) is kept, and they can only be released or kept.
  - Release: put off at the ship's place, gone from the game, the Legends
    line `prisoner_released`; refused while the ship is under way.
  - Keep: nothing changes ("Pell stays a prisoner.").
- **The security console**'s page: the brig's cells, the prisoners aboard
  and where each is held.
- **The crew list**: prisoners after the crew, "Thorn [prisoner,
  surrendered, brig] · Steady Heron", their panel's lines on the right.
- **The Ships tab**: a ship's row ends "· 2 prisoners, 1 in the brig".
- The brig's fixture texts say what they do now (cell cot, brig field,
  cell door, security console); the others' "There are no prisoners yet"
  is left as it was.

### Draft numbers (all in `data/prisoners.json` unless said)

| What | Value | Reads as |
|---|---|---|
| Surrender chance | `0.1 + 0.3 * (ours / theirs - 1) + 0.5 * (share of the crew alive hurt or down)`, held in [0.05, 0.95] | 3 against 2, none hurt: 25%; 4 against 2: 40%; 3 against 2, one of the two hurt: 50%; 4 against 3: 20%; 6 against 2, all hurt: 95% |
| Fight back (later) | `fight_back`: empty, everyone 1 | the chance is divided by the crew's mean |
| Kill the downed without an order (later) | `kill_downed`: base 0, no traits | nobody does; no roll is made at 0 |
| Refusal | 0.5 | half of those taken down fighting refuse |
| Break-out | 0.1 an hour, each prisoner able to walk | a 6-hour night unguarded: 47% each |
| A cell | `cell_cot` with `brig_field` or `cell_door` within 4 tiles | no power |
| The hour of a break-out roll | 750 ticks (Go, `prisonerHour`: a day's 18,000 / 24) | |
| An escort given up | after 600 of the escort's turns, or 30 turns without advancing (Go, as the carry's) | tried again after 750 ticks (the carry's `carryRetry`) |

### How the two later wishes plug in (decision 8 of the task)

- **A crew's "fight back"** (decision 27, the owner's later wish): a trait
  id and a weight in `fight_back`. A person's fight back is the product of
  the weights of the traits they hold; the crew's the mean over those able
  to fight; the surrender chance is divided by it. Rival crews have no
  lives today, so a weight reaches them once rival people carry traits
  (a rolled life, or a stat read the same way); the code reads
  `LifeComponent.Traits` and needs no change.
- **Colonists who kill the downed without an order** (decision 28):
  `kill_downed` (a base and per-trait adds) is the chance one of the
  player's people, whose attack on an enemy reaches them as they go down,
  kills them anyway: the game takes the enemy prisoner and marks the kill
  as ordered. A trait in data (a new "ruthless" in `data/lives.json` and
  its add here) is all it needs.

### Choices made in the build (drafts for the owner)

1. **Who is held**: people (`bodies`: the colonist blueprint), of a crew
   whose doctrine surrenders. Today that is the rival human expeditions'
   ships.
2. **Downed before the helm is taken** are taken prisoner at once by the
   boarding party, "taken down fighting", and are the ship's at the claim;
   they do not roll with the rest.
3. **The roll counts as hurt** anyone of the crew alive with a wound or
   down, and the odds are those of the claim (able to fight on each side).
4. **No power for a cell**, and a cell is by distance (4 tiles), not by a
   room: a claimed ship's hull names no rooms.
5. **Prisoners keep their faction's name** on their description (so their
   crew still fighting does not turn on them) and their gear; they are not
   counted as their crew able to fight, and are counted back as its people
   alive, so a deck whose crew are all prisoners is not "taken" as if they
   were dead.
6. **A prisoner on a ship with no free cell is beamed** to another ship of
   the player's at the place with one, by itself; the panel's Move is for
   one already in a cell.
7. **A guard** is anyone of the holder's aboard who is alive, not down and
   not asleep (a sleep or a collapse). So with the whole crew asleep at
   night a makeshift cell is unguarded.
8. **Prisoners do not count against the awake limit**, and joining is not
   refused at it (a ship can hold more awake than its limit after a join,
   as after a claim).
9. **A joiner** keeps their name, look, body, wounds and what they carry,
   takes no job (they choose one as anyone does), and brings none of their
   faction's techs. In a run of lives their life is rolled (an origin from
   the table: "An earlier arrival" in the vmtest).
10. **The escort** is anyone free on shift, before any queued work, and
    ends on the cot; it is not a job's work (Security waits for the ship
    stations plan's stage 6).

### Known problems

- Fixed: a cell whose cot stands where nobody can reach its open side (a
  doorway sealed by the brig's own fixtures, as in an early test layout)
  was tried and given up every 750 ticks. Now such a cell is passed over
  for a free one that can be reached (a flood of the walkers' own step
  costs from where the prisoner lies, worked out again each hour,
  `brig_cell_reach.go`); with none, the prisoner stays in the makeshift
  cell and their page says no free cell can be reached.
- A prisoner looks like any of the crew on the map (see the art below);
  the hover panel over them names the cot when they lie on one.
- Prisoners kept their weapons (fixed after the owner's answers: they
  are disarmed when taken).

### Save

The level's entities carry the new `Prisoner` component (held, taken,
faction, doctrine, presence, ship, day, asked, refused, kill ordered), and
the escort is a new task (assigned directly, not saved, as the carry). The
campaign file's shape is unchanged; `CampaignVersion` is 8 because a level
saved now holds what an older game cannot read back as prisoners.

### Tests

- `internal/prisoners`: the data loads and checks; the greys and the hive
  never surrender, a rival colony does; the chance rises with the odds and
  the hurt, falls with fight back, stays in its bounds, is 0 with nobody
  able to fight; the two later weights are read from data and empty today.
- Game `prisoners_test.go` (a rival colony's ship boarded,
  `colonyDeckScene`): a surrendered crew stops fighting, leaves its crew,
  is never an attack target (down or not) and is always spared, shows in
  the vmtest's state, the crew list and the Ships tab; a crew that fights
  on keeps its scripts, one going down takes no turn, is spared with no
  order, taken alive (fought), a target only of the Attack order, which
  names them; the rule does not apply on a world; the greys never
  surrender; a makeshift cell holds while guarded, says unguarded once and
  breaks out only on the hour when unguarded; a real brig: the party take
  them to its cells, they hold with nobody awake, and one moves to another
  ship's brig only with a free cell; let out (joins, a life, the Legends,
  the crew's faction), refuse (asked once, kept), release (gone, Legends)
  and keep; prisoners eat from the stores, take no camp care and are
  treated by the Medic on shift; prisoners saved and loaded with how they
  were taken, the refusal, the holder and who is in a cell.
- vmtest (new): `prisoners_surrender`, `prisoners_fight_on`,
  `prisoners_break_out`.

### Checks

Logs in the main checkout's `.claude/checks/`. Baseline: `ed65852/` for
the history dump and the soak (dev 32f821b differs from it only in tests,
the gantry plates' art wiring and docs); dev's own `vmtest-all` run here
from a scratch worktree of 32f821b and saved as `32f821b/vmtest-all.log`.

- **88b6787:** `make test` (2 min 33 s) passes in full. `make vmtest-all`
  (3 min 39 s): 95 of 95 pass. `make vmtest-check` (2 s) passes
  (`vmhook.go` changed). The history dump (2 s) is identical to the
  baseline's. `make soak` (7 min 28 s): every table row and PASS line
  identical to the baseline's, no FAIL. The machine did not sleep.
- **vmtest states against dev's:** the 602 states of dev's 92 scripts are
  identical, key for key; the three new scripts are new. No test,
  script, soak row or history line moved.
- **The game's log** in the three new scripts: the one new line is the
  claim's roll (`[claim] fl1: surrender chance 0.25, 2 surrendered, ...`),
  once, and `[prisoners] 2 broke out aboard ...` once in
  `prisoners_break_out`. No new repeating line.
- **Frames:** `vmtest/out/prisoners_surrender/88b6787/`
  (`0001_surrendered.png`, `0002_in_brig.png`, `0003_prisoner_panel.png`,
  `0004_joined.png`, `0005_crew_list.png`, `0006_ships_tab.png`);
  `vmtest/out/prisoners_fight_on/88b6787/` (`0001_taken_down.png`,
  `0002_refused.png`); `vmtest/out/prisoners_break_out/88b6787/`
  (`0001_unguarded.png`, `0002_broke_out.png`).

### Missing art

- **A prisoner's look** (needed: today they look like any of the crew):
  either an outfit for the colonist layers (`data/colonist_layers.json`
  `Outfits`, e.g. "prisoner": a plain orange jumpsuit, a "prisoner shirt"
  on the Shirts sheet and "prisoner trousers" on the Pants sheet, 32x48
  cells for each build, as the other outfits), or a 16x16 marker
  (shackles) on `assets/interface/icons.png`, in a free cell of row y = 48, for the crew list and over their
  head. The first is the better read on the map.
  **Both are drawn and wired** (2026-12-20; wired as below; generator
  `scripts/art/prisoner.py`):
  - "prisoner shirt" at column 32 (x = 1024) of `Shirt.png` and "prisoner
    trousers" at column 18 (x = 576) of `Pants.png`, in all four builds
    (`assets/entities/mid`, `slim`, `child`, `teen`). The Shirt sheets
    grew from 1024 to 1056 wide and the Pants sheets from 576 to 608; every
    older column is unchanged. A plain orange jumpsuit with a white number
    tag, no belt. To wire: `"prisoner shirt": 32` under `Shirts`,
    `"prisoner trousers": 18` under `Pants`, and an outfit of the two in
    `data/colonist_layers.json`.
  - Shackles icon at (224, 48) on `assets/interface/icons.png`, 16x16.
  - Wired: the outfit "prisoner" in `data/colonist_layers.json` is marked
    `Issued`, so no new person is rolled in it (`Manifest.RolledOutfits`).
    A held prisoner is drawn in its shirt and trousers with no hat, and
    the armour or suit they still wear is not drawn, so the jumpsuit
    shows (`EquipmentAppearanceComponent.ResolveLook`); what they wear is
    unchanged, and let out they look as they did. The shackles icon is the
    "To the brig" task's (`data/task_looks.json`, `escort`).
- The open cell door look exists (`cell_door`'s second look) and is not
  used: the door is a fixture, not a door that opens.

### Questions for the owner

Each with the build's draft and a recommendation; none is decided.

1. **No food for prisoners.** Built: they starve as the crew do (a
   starving body loses health), eating only after their own rations.
   Recommendation: keep it, and let the crew eat first when food is short
   (a later rule), so holding prisoners costs food without the player
   being surprised by deaths: the crew list shows their hunger.
2. **The awake limit.** Built: prisoners do not count against it, and a
   join is not refused at it. Recommendation: keep prisoners out of it; a
   join past the limit is the player's choice, as a claim's party is.
3. **What a joiner brings and loses.** Built: their name, look, body,
   wounds and everything they carry (a laser pistol, an enviro suit, a
   ration); a life rolled with an origin from the table; no job; none of
   their faction's techs. Recommendation: as built, but take their weapon
   into the hold when they are taken prisoner (so a break-out is unarmed,
   and a joiner is issued gear like anyone).
4. **Surrender before a claim.** Built: no; the helm is the moment.
   Recommendation: not for v1. If wanted later, a crew down to one able
   to fight against a party could roll at once.
5. **The makeshift cell at night.** Decision 29 says "awake": with the
   whole crew asleep the cell is unguarded, and each prisoner has about a
   47% chance to break out over a 6-hour night. Recommendation: count a
   person on a night shift (a Guard's) as the guard, and say so on the
   alert, or lower the hourly chance.
6. **Beamed to a brig on another ship by itself.** Built so (they go
   across as people do, then are walked to a cell). Recommendation: keep;
   the alternative is an order on the panel.
7. **The greys' and the hive's crews** are never downed (no wounds), so
   never taken: they fight until dead, as in stage 1. Nothing to decide
   unless they are to take wounds (the wounds plan's stage 4).

### The owner's answers (applied)

The owner, 2026-12-19, agreed with each recommendation (questions 1 to 6),
in their words: "Agree". Applied in the commit after fb20e5a:

1. **No food:** prisoners starve as the crew do, and **the crew eat first**:
   a prisoner takes food from the stores only while they hold more food
   items than the holder has people on the level.
2. **The awake limit:** prisoners do not count; a join is not refused at
   the limit (unchanged).
3. **A joiner** keeps name, look, body, wounds and what they wear, gets a
   rolled life, no job, none of their faction's techs (unchanged), and
   **is disarmed when taken**: every weapon they hold or carry goes into a
   container of the holder's on the level that takes it, else onto the
   floor beside them. A break-out is unarmed; one who joins is issued gear
   as anyone is.
4. **No surrender before a claim** in v1 (unchanged).
5. **The night:** half of the Guards already work the night shift
   (`data/lives.json`, `night_shift`) and are awake, so a Guard aboard on
   it keeps a makeshift cell, as the rule already had it. The unguarded
   alert and the prisoner's page now say so ("A Guard on the night shift
   aboard keeps them."). The hourly chance stays 0.1.
6. **Beamed to a brig on another ship by itself** (unchanged).

Checks on 7eb7bf6 (logs in `.claude/checks/7eb7bf6/`): `make test` (2 min
16 s) passes in full; `make vmtest-all` (3 min 25 s) 95 of 95 pass;
`make vmtest-check` (2 s) passes; the history dump (2 s) and `make soak`
(7 min 14 s) are identical to the baseline's. Every vmtest state is the
same as 88b6787's (so as dev's) except in the three prisoner scripts, which
moved only as the answers say: the alert's and the page's added sentence,
and a prisoner's pistol gone from their hand ("Attack: 1d4 (+0)").

## As built (stage 3)

Built 2026-12-19 on `claude/derelicts-adrift-7a4d35` from dev 8a99a86.
Commits: cc1460c (derelicts adrift: the roll, the failed hop, finding,
the deck, the Max derelicts box, tests, vmtest scripts, developer docs),
4084018 (this section), e0a4ec5 (the owner's answers, decisions 17 to 20:
a fled people counts, the box on a row of its own), then this section's
checks. Developer docs: `lore.md` "Derelicts adrift",
`vmtest.md` (the `adrift` debug command, `title:max_derelicts`,
`dash:scanOk`, the two scripts).

### What a derelict adrift is

- **An entry of the one list** with no owner, no fleet and a deck of its
  own (`Deck`), carrying a `Derelict` part: its class (crashed_ship's:
  scout, freighter, colony, warship; a grey saucer), its make, decay and
  corruption, its seed, its occupants (`cryo` sleepers or none), and the
  dead people (`Civ`) or the rival (`Faction`, `Doctrine`) it was. Its
  entry's `Make` is its class ("colony ship" for a colony hull, so it is
  never mistaken for the colony hull of `data/hulls.json`).
- **A place of its own:** a location of a new kind, `drift`
  (`campaign.DriftKind`): a point in space with nothing to land on, as the
  Wreck Site and the gates are (`HasSite` false, `ShipAdrift` true there).
  Its ID is `adrift_<ship id>`, its name the class and a mark off its seed
  ("Derelict warship GP-31", DRAFT), unique.
- **Its deck** is a location as a boarded ship's is (kind encounter, the
  ship's ID, `Boarding` with `Derelict` set and no crew), made when it is
  found; its level is built the first time the player's ship goes there and
  saved as `ship_<id>.json.gz` like any deck. Claiming, the deck's file, the
  helm order and the helm in the build menu work unchanged.

### How many (decisions 4 and 14)

- Rolled once, at the end of `GenerateCampaignOpts`, from a source of its
  own: `Intn(max+1)`, where max is the box's value
  (`GenOptions.MaxDerelicts`) or, with none typed, the galaxy size's
  `derelicts_max` (`data/generation.json`: small 5, medium 10, large 15).
  0 gives none. Each at a point in the galaxy's disc at least 12 (`adrift.clear`)
  from every other place, 64 tries, else left out.
- On seeds 1 to 8 (`TestDerelictsAdriftCountFollowsTheMax`): small
  3 4 1 3 1 0 1 1, medium 7 4 6 9 3 4 0 8, large 5 8 7 3 1 4 3 1.
- **A gone star-age people** (decision 17): a spacefaring civ extinct or
  fled. Its derelicts take two of the ship makes (never the builders', the
  same two for every ship of theirs) and the decay of how long ago it left:
  its last event on a world it died out on or fled (its later passing
  through is not staying), at least 365, 3,650 and 10,950 days ago for
  stained, failing and derelict (a year, ten, thirty: the Star Map's
  "lately down", "some years", "decades", "long dead"); one in five a level
  cleaner. Today's history leaves no spacefaring people extinct (over 20
  seeds: 95 remain, 40 fled), so in play these are fled peoples'.
  - Across seeds 1 to 8 at each size, **21 of 24 galaxies** have a fled
    people's derelicts (2 of the other 3 rolled no derelicts at all), 86
    ships, by decay 61 clean, 8 stained, 14 failing, 3 derelict: most fled
    peoples left within the last four months; a third left one to 35
    years ago. (A first build measured the age as a share of the whole
    history's span, as the stage first had it for a dead people; with fled
    peoples every hull came out clean, so it is days.)
- Otherwise a derelict's class is weighted scout 30, freighter 30, colony
  20, warship 20, and its look is `derelict.RollShip`'s, as a wreck's.
  Sleepers: four in ten colony hulls carry them. All DRAFT
  (`data/derelicts.json` `adrift`).

### A rival's failed hop (decision 4: play adds to them)

Before this stage, a rival ship whose hop went wrong was dropped from the
list and left a `crashed_ship` fixture on its destination's world (crew
dead, sometimes sleepers). Now it is left adrift, and nothing else about it
changed: the same roll from the flight's own source, the same Legends line
("came out of its jump over {site} late and silent"), the same share with
sleepers, the presence ended. The entry stays with its fleet ID, no owner,
no fleet, its class (a grey saucer keeps its hull, clean), at a place 6
units (`adrift.hop_back`) short of its destination along its flight. No
wreck is laid on the world any more. These do not count against the max.

To keep the daily step's order and draws, the entry keeps its fleet until
the day's walk ends (`settleAdrift`, just before the gone fleets are
removed), so the walk sees the fleets it always saw; its faction's ship
count follows by itself (read by owner).

### Found like sites (decision 3)

Unseen until found, by a **scan** in range (listed after the systems, "Found
a ship adrift." in the report), the **scanner's watch** as a ship of the
player's passes (`spotFleets`; an alert, "The scanner picked up a ship
adrift: …"), or a quest's **star charts** (those within the farthest system
they chart; "Star chart: …"). Sight on arrival does not find one: it is a
hull, not a star. **Datapads are left out:** a datapad today names a quest's
system; one naming a derelict would need a new datapad kind.

An unfound derelict is not on the Star Map, not in its list and has no
deck. Found, its place is drawn with the derelict icon (16x16 at (192, 48)
on `icons.png`, wired) and is a destination like any other; after a claim
the place is drawn as empty space (the Wreck Site's cross).

### Getting aboard and claiming (how it plays)

1. Scan, or pass by with a scanner: the derelict is on the map, "Derelict
   warship GP-31 (adrift) — fuel 30".
2. Travel there. Arriving, the ship goes into orbit of its deck, built
   then; the list shows the place "[here]" and the deck "[derelict, no
   owner]", "[in orbit]".
3. The deck: the hull docked (`crashed_ship`, frame station, damage 0) with
   its make, decay and corruption; the ports a docked hull opens for a
   station's corridors are sealed (`sealHull`); decay's rules laid at once
   as on a site that is not quiet: dead lights, holes (hull breaches open
   to space), keel doors, thinned loot, old finds, sleepers, sentry turrets
   (a clean warship's turret fights the party in the vmtest). Corruption is
   looks only.
4. Beam down: the party lands on a 5 by 5 gantry outside the hull's
   airlock (aft first, else a side). **On a hull with no breach the airlock
   is sealed:** a dead door; a click orders it forced (the repair order), a
   Labourer forces it. On a breached hull it rolls as a doorway of its
   decay (open, working or dead); the breaches themselves are open to space
   and need a suit.
5. The helm is on the bridge, unless the hull is scrap or derelict
   (`adrift.no_helm_decay` 3): then it is salvage unless the player builds
   a helm there (decision 15's rule, unchanged). Take the helm: nobody is
   aboard, so it is enough. The ship is the player's (stage 1's change of
   owner: same entry, its `Derelict` part dropped, at its place, a title
   from the lore, in the Ships tab, on the Star Map), its party its crew.
   No Legends line for a derelict from history; one lost by a rival records
   `faction_ship_claimed` as stage 1 does.

### Reachability

`TestDerelictAdriftReachable`: four classes × seven makes × four decays ×
five seeds, and the grey saucer at each decay (580 hulls): from the gantry,
a colonist with no suit reaches the helm (dead doors counting as passable),
or with none the bridge; on a hull with no breach nothing inside is reached
without forcing the sealed airlock. No failures. 292 were entered by a
sealed airlock; 205 had no helm (scrap, or derelict decay: the test weighs
every make and decay alike; a rolled galaxy has fewer).

### A ship the player leaves (not in this stage)

Nothing makes one today. A claimed ship is the player's for good: left with
nobody aboard it stays where it is, one of the player's ships. A taken ship
(its crew killed, never claimed) stays where it was taken with no owner and
its deck as loot, as before, and is not a derelict adrift (no `Derelict`
part, no place of its own).

### Memory

An unvisited derelict has no level. Its deck is built when the ship first
goes there and frozen to its file when the ship leaves with nobody aboard,
as any level; with people left aboard it stays loaded like any staffed
level, under the loaded cap.

### Save

`CampaignVersion` is **5** (ships carry `derelict`, the campaign
`drift_seq`, a deck's `boarding.derelict`); a version 4 save is refused, as
the code already does. Round trip: `TestDerelictAdriftSaveRoundTrip`
(found and unfound, a visited deck), `TestDerelictAdriftLeftAndVisitedAgain`
(the deck left and walked onto again after a load),
`TestDerelictAdriftBoardedAndClaimed` (claimed, after a load).

### The New Expedition box (decision 14)

"Max derelicts:" with a box, a row of its own under Galaxy size (decision
18), the box where the rows' choices are. The rows below it moved down a
row: Race to 512, the Vessel, Mission and Crew rows from 562, Launch to
712 and Cancel to 756, its foot at 792 of 800; a launch error, drawn at
the screen's foot before, is beside Launch on this screen. It shows the
size's default and follows the size until the player types a value; empty
is the default; a value over 99 is 99; anything but a whole number refuses
the launch with a line.

### Choices made in the build (drafts for the owner)

- Every number and line of text above (DRAFT), the names' marks, the
  gantry, "[derelict, no owner]", "adrift" as the place's kind, the scan
  report's and alert's lines, the place's summary before and after a claim.
- A failed hop's derelict sits short of its destination, close to its
  world (6 units; worlds keep 8 apart, rolled derelicts 12): decision 19.
- Arriving at a derelict's place goes straight into orbit of its deck (no
  second Travel to the deck's row).
- A saucer lost to a hop is clean (its hull takes no decay).

### Tests

- Campaign `derelict_adrift_test.go`: the count under the max by size, a
  max of 0 and 3; nothing else moves (same seed with none and with the
  default: locations, ships, quests, history, sequences, and a hundred days
  of two factions); a gone people's makes and decay (fled in play, extinct
  by hand); found by a scan in
  range (not out of range), the scanner's watch (not without a scanner),
  charts, not by sight; unfound off the map with no deck, found on it, its
  deck a row only with a ship of the player's there; a lost rival left
  adrift on the daily step, its faction one ship fewer; claimed; the save
  round trip and a broken entry refused.
- Game `derelict_adrift_test.go`: reachability (above); boarded and
  claimed, before and after a load; left and visited again after a load;
  with the player's ship there, the readers of
  `TestRivalShipsAreNotThePlayers` (the game's ships, the Ships tab, the
  Star Map's crew, the colonies) see only the player's.
- Changed: `TestRivalHopGoesWrong` (the ship adrift, not a fixture);
  `TestNewExpeditionSeesOnlyItsSightRange` (a derelict's place is unseen at
  the start); `TestNoLocationAddedAfterGeneration` (a derelict's place is
  play's own); `TestLoreHistoryKeepsSeedsMapsPositionsNames` (pins the
  galaxy without its derelicts: the golden is unchanged);
  `TestSaveShapeShipsList` (the player's one entry, the rest derelicts).
- vmtest `derelict_adrift` and `derelicts_max` (new).

### Checks

Logs in the main checkout's `.claude/checks/`. Baseline: `8a99a86/` (dev's
history dump, `make soak` and `make vmtest-all`, run from a scratch
worktree of dev).

**On e0a4ec5 (final; code and data):**

- History dump (1.1 s): identical to dev's, line for line.
- `make test` (2 min 8 s): passes in full.
- `make vmtest-all` (2 min 47 s): 88 of 88 pass. `vmtest-check` not run:
  `vmhook.go` is unchanged since cc1460c, where it was ok.
- `make soak` (7 min 24 s): every table row and PASS line identical to
  dev's, no FAIL.
- **vmtest states against cc1460c's run:** 84 of 88 scripts byte for byte
  the same. `derelict_adrift` and `observer_datapad` by the derelicts'
  people, make and decay (decision 17: seed 101's derelict2 is now a fled
  people's, civ5, still a clean warship; `observer_datapad`'s derelict1 is
  civ4's, clean, no longer a derelict-decay scrap hull). `ftl_shield` and
  `ship_stations` by what the mouse hovers after launch: it rests where it
  clicked Launch, which moved down 32 (the hover panel reads another tile,
  `ftl_shield`'s log catalogues a bed). Nothing else.
- **Frames against cc1460c's run** (pixel diff over 0.2%): the New
  Expedition screen in every script that shows it (`colonist_layers`,
  `derelicts_max`, `expedition_setup`, `galaxy`, `new_expedition`,
  `race_autonz`, `race_greyish`, `race_hive`, `race_hive_vs_hive`,
  `rivals_title`); `ftl_shield` and `ship_stations` (the hover panel, as
  above); `factions_greyish` camp and `derelicts` pool_looks (the
  radiation and pool shimmer, wall-clock animation); and eight frames just
  over the line (0.20% to 0.24%: `day_length`, `expedition_opening`,
  `hull_breach`, `lives`, `lives_family`, `lore_ship`, `materials`,
  `tutorial`), noise as before.
- **The New Expedition screen at 1152x800:** looked at with the setup rows
  locked and unlocked and with the rival boxes: nothing overlaps; Cancel's
  foot at 792.
- **The game's log:** no line new against cc1460c's run.
- **Frames:** `vmtest/out/derelicts_max/e0a4ec5/0001_default_medium.png`
  (the box's row), `vmtest/out/expedition_setup/e0a4ec5/0004_rows_picked.png`
  (every row shown), `vmtest/out/rivals_title/e0a4ec5/0001_boxes.png`, and
  `vmtest/out/derelict_adrift/e0a4ec5/` as listed below.

**On cc1460c (first build):** history dump identical to dev's; `make test`
(2 min 10 s) passes; `make vmtest-all` (2 min 58 s) 88 of 88;
`make vmtest-check` ok; `make soak` (7 min 16 s) identical to dev's. Its
vmtest states against dev's: 74 of dev's 86 scripts the same; 10 differ
only by the new `title_fields.max_derelicts`, 2 observer runs only by
`campaign.derelicts` (an observer run marks the whole galaxy identified,
so its derelicts read as found; no deck is made); the game's log gained
only `[claim] derelict2 claimed as Lantern Harbor`, once. Frames:
`vmtest/out/derelict_adrift/cc1460c/` `0001_scan_found` to
`0009_starmap_claimed`; `vmtest/out/derelicts_max/cc1460c/`.

### Missing art

None. The derelict icon (192, 48) is wired. The gantry is plain hull floor
(`tiles_hull`); a gantry or docking-collar tile would read better, if the
owner wants one.

### The owner's answers (applied)

The build's four questions (a dead people that never occurs; where the
box stands; how close a failed hop's derelict sits; how many hulls have no
helm) were answered on 2026-12-19: decisions 17 to 20. Applied in the
commit after cc1460c: fled peoples count, measured in days since they
left; the box on a row of its own; the other two as built.

## As built (stage 4)

Built 2026-12-19 on `claude/shipyard-aae946` from dev 9106aeb. Developer
docs: `the_ship.md` "Shipyards", `vmtest.md` (the `yard` debug command, the
`yard:` targets, the `shipyard` state, the `shipyard` script).

### How building and launching a ship plays

1. On a site, Build > **Shipyard** (a category on sites only) offers Small
   Shipyard (14 x 10), Medium (24 x 16), Large (36 x 24), the Shipyard
   Console, the Welding Arm and the Helm. A yard size's ghost is its whole
   rectangle, red where it cannot go; a click lays the yard out with its
   top-left there, on clear, level ground with nothing built on it and no
   other yard. The yard is recorded at once and its plates are ordered,
   one build per tile (`shipyard_floor`); a colonist lays each as any floor,
   and each plate takes its look from its place: the hazard band along the
   outer rows facing out, on two sides at the corners, the keel mark along
   the middle row, plain plates between.
2. The console is built beside the yard (it serves the first yard within 3
   tiles of it); welding arms beside it make hull work on the yard within 6
   tiles of an arm go twice as fast.
3. The hull is built on the yard from the pieces any building uses: hull
   wall, hull floor, the airlock and blast door, the new **Hull Window**
   (Walls), and the **Helm**, which the Shipyard category lists and which
   may now be built on a yard tile (still also aboard, and on a deck not the
   player's, as stage 1 left it).
4. A click on the console opens its readout in the inspector: the yard, the
   hull's tiles, its floors inside and its helms, and what keeps it from
   being a ship, one line each: the yard not finished (plates to lay), no
   hull, the hull open (how many tiles, the first four by place), no helm,
   too small (its floors inside against the least size). With none: "Ready
   to launch". **Launch** under the readout launches, or says why not.
5. Launched: an alert ("The Lantern Vigil is launched from the shipyard at
   Gleaming Cradle: 1 aboard."), the ship the player's, in orbit of the
   site, named from the lore, in the Ships tab ("Yard-built hull"), on the
   dashboard, the Star Map and the cycle of ships; the yard bare for the
   next hull. The player stays on the site; the Ships tab's row or Tab goes
   aboard.

### The criteria (decision 10)

What is on a yard tile is the hull's (`hullPieceAt`) when the tile has
anything in its middle (a wall, a window), a floor laid over the plate
(hull, bunker, advanced or straw floor: a build.json floor), or a door.
Its floors closed in are its walked-on tiles that are no wall and no door.
**Closed**: no such floor touches a tile that is not the hull (a bare
plate, ground) or the yard's edge, by the four sides people walk across.
Doors and airlocks count as closed, a window as a wall. **A helm**
standing on the hull. **Least size**: 20 floors inside. And the yard
finished (no plate left to lay; a tile built over counts as laid). Power,
a drive, a shield and fuel are not checked.

### What the launch carries and leaves

- **Carries** (`moveYard`, one offset): every hull tile (floor and middle,
  its light and radiation) and everything standing on one: fixtures, doors,
  containers with what they hold, items lying there, the colony's people
  (awake, asleep, downed: anyone of the colony's settlement) and its kept
  animals; a room whose every tile moves. A floor under a moved wall or
  door that is not a laid floor becomes hull floor. The colony's people
  moved are the ship's crew (their settlement the ship's); what the colony
  built and the containers there are the ship's (`takeOver`, as a claim);
  their tasks drop back to the queue.
- **The deck**: a ship level of the standard size (100 x 100 x 4), the
  hull's box centred as `Hull.Build` centres a hull, on the bottom deck;
  its middle (the crew's gathering tile and the camera's) the floor inside
  nearest the box's middle (`ship_middle` region).
- **Leaves**: the yard's tiles bare plates (its middle cleared, every
  plate its own look); a body not of the colony's on the hull (a wild
  creature, a rival's worker) stays where it stood, now on a plate; the
  colony's people and things on bare plates stay; the colony's orders on
  the hull are dropped (its plates still to lay stay). Nothing off the
  yard changes.
- **The record**: an entry of the player's at the site, make `yard_built`
  (a hull with no map, as a claimed ship's), its awake limit the larger of
  its beds and the people aboard, a title from the lore. No Legends line.
  With no ship of the player's left it is the ship in view (decision 7 of
  the ships plan); **nothing in play leaves a run with no ship today**, so
  this is reached only by a test that drops the ship
  (`TestShipyardLaunchWithNoShipLeft`).

### A claimed ship's deck (decision 16)

At a claim the boarding or derelict deck (64 x 48 x 3) is moved whole into
a ship level of the standard size by the same move (`enlargedDeck`):
tiles, entities, rooms, regions, stamps, modules, flags and the clock, its
floors' box centred, each deck kept (z unchanged), the orders of its
settlement moved with it; the ship gets a state of its own on the new
level, and if the claim was made under the player the game goes on aboard
it. **Ships claimed before this** are in version 5 saves, which the bump
to version 6 refuses: there is nothing to enlarge on load, so no load path
was built.

### Draft numbers (all in data)

- Yard sizes (`data/build.json`): small 14 x 10, medium 24 x 16, large
  36 x 24. A plate (`shipyard_floor`): 1 stone, build time 2.
- Console: metal 8, machine parts 2, circuits 4, build time 40. Welding
  arm: metal 6, machine parts 3, build time 30. Hull window: metal 2,
  crystal 2, build time 2. The helm keeps its cost (metal 3, crystal 1,
  circuits 1).
- `data/hulls.json` `shipyard`: least size 20 floors inside, a console's
  reach 3 tiles, a welding arm's reach 6 tiles and speed x2 (arms do not
  add up).
- The parts rule (materials stage 4): the console and arm cost parts with
  no research; the test now reads a shipyard's stations as ship machinery
  (a draft reading, for the owner).

### Choices made in the build (drafts for the owner)

- A yard's tiles are its own floor (laid by colonists), not a structure
  entity; the yard's outline is a record on the level.
- The launch carries the hull only, not bare plates or what stands on them
  (a person on a bare plate outside the hull is not aboard).
- The FTL drive: first built as not buildable new (question 4); the
  owner's answer, decision 21, is built below.
- The reactor was already buildable on a site (the Refiner's machine,
  behind Radiation Shielding); nothing aboard reads it as the ship's power.
- The hull window blocks sight as a wall does (tiles have no see-through
  flag).
- The console and arm keep their ship-station Department line and "Dark on
  auxiliary power" in the inspector (it means nothing on a site).
- Words, all DRAFT: the menu's names and descriptions, the readout's and
  refusals' lines, "Launch", the alert, "Yard-built hull".

### Save

`CampaignVersion` is **6**: a level saves its yards (`Yards`). A version 5
save is refused, as the code already does. Round trips:
`TestShipyardSaveRoundTrip` (half laid with its plates ordered; a hull on
it), `TestShipyardLaunchMovesTheHull` (after a launch),
`TestShipyardLaunchWithNoShipLeft`, `TestClaimedDeckIsTheStandardSize`.

### Tests

- World `shipyard_test.go`: a plate's look by its place; `In`, `Near`,
  `Overlaps`, ids.
- Game `shipyard_test.go`: the closed-hull check (closed, open, doored,
  windowed, walls on the yard's edge, a floor on the edge, a bare plate
  inside); each criterion failing alone; the launch (tiles, window, door,
  helm, a locker and what it holds, an item, a room, a person inside move;
  a person on a bare plate, a creature on the hull and a locker off the
  yard stay; the yard bare with each plate's look; no tile off the yard
  changes; the hull's order dropped; the hull centred, its middle a floor),
  the launched ship the player's for every reader `TestRivalShipsAreNotThePlayers`
  covers (the game's ships, `vmPlayerShips`, the Ships tab, `ShipAt`, the
  Colonies tab, the inventory's rows, the Star Map's crew) before and after
  a load; a colonist laying plates by their place, the welding arm's
  speed and reach; the console's yard and readout and Launch; a yard only
  on clear ground; the save round trips; no ship left.
- Game `ship_claim_test.go`: `TestClaimedDeckIsTheStandardSize` (every
  tile and entity where it was against the helm, rooms and the middle
  moved, the crew's order moved, the helm reached from the crew, the game
  going on aboard, after a load).
- Changed: `TestClaimedShipIsThePlayers` (the claimed ship has a state of
  its own on a standard level, not the deck's; its lab and armory were
  placed by the player's own hull's middle, off the 64 x 48 deck, and are
  placed by the helm now); `TestColonyDoctrineBuildMenuMatchesOldGame` (the
  window in Walls, the Shipyard category); `TestShipStationsBuildable`
  (the shipyard's stations are built on sites, in the Shipyard category);
  `TestPartsRule` (above).
- vmtest `shipyard` (new); `ship_claim` asserts the deck's size.
- Fixed in passing: `TestDerelictAdriftSaveRoundTrip` (campaign) named
  version 5 by number; it reads `CampaignVersion` now.

### Checks

Logs in the main checkout's `.claude/checks/`. Baseline: `e0a4ec5/` (the
same code as dev 9106aeb), and dev's `vmtest-all` run here from a scratch
worktree of 9106aeb for the states.

- **4f84123** (final; the claim's HUD refresh since 64ee0a4): `make test`
  (2 min 38 s) passes; `make vmtest-all` (3 min 43 s) 89 of 89 pass.
- **64ee0a4**: `make test` (2 min 57 s) passes; `make vmtest-all` (4 min
  1 s) 89 of 89; `make vmtest-check` ok; history dump (2 s) identical to
  the baseline's line for line; `make soak` (8 min 37 s) every table row
  and PASS line identical to the baseline's, 16 PASS, no FAIL. The change
  since (the HUD after a claim) touches no soak or campaign step.
- **8be7db2** (first build): `make test` failed only
  `TestDerelictAdriftSaveRoundTrip` (above); vmtest-all 89 of 89; soak and
  history identical. Its vmtest states put every script one tick behind
  dev's: a frame's steps stopped on the state's done flag, which ordinary
  play leaves set (checked with `lives` alone on each tree); taken out in
  64ee0a4.
- **vmtest states against dev's** (4f84123): 86 of 88 byte for byte the
  same. `ship_claim` and `derelict_adrift` move from their claimed frame on
  by the enlarged deck: the crew's, camera's and settlement's places
  (offset into the standard level), what is in view, `player_ships[].deck`,
  the new ship state's own `tick` and settlement stats, and the hover's
  context and room; `ship_claim`'s HUD reads the ship's hold at once (dev
  showed the deck's last count). `shipyard` is new.
- **The game's log** across all 89 scripts: the one new line is
  `[shipyard] yard 1 at sys_55 launched as …`, once, in `shipyard`. No new
  repeating line.
- **Frames:** `vmtest/out/shipyard/4f84123/`: `0001_yard_hull`,
  `0002_criteria_failing`, `0003_shipyard_menu`, `0004_hull_closed`,
  `0005_criteria_met`, `0006_launched`, `0007_yard_bare`, `0008_ships_tab`,
  `0009_aboard_launched`; `vmtest/out/ship_claim/4f84123/0003_claimed_aboard.png`
  and `vmtest/out/derelict_adrift/4f84123/0007_claimed_aboard.png` (the
  enlarged decks).

### Missing art

None needed: `tiles_shipyard` (the plates and the hull window) is wired.
The Launch and Shipyard icons (160, 48) and (208, 48) on `icons.png` are not
used: the Launch order is a button in the inspector and the build menu's
categories have no icons.

### Questions for the owner

1. **A hull taller than one level.** Built: one level, the yard's own deck.
   What stands above the yard (a second deck built over it, a roof) stays
   on the site. Recommendation: keep one level for now; later, carry the
   yard's column up to the standard depth (4 decks) at a launch, so a
   multi-deck hull built with stairs on the yard goes whole.
2. **A space station.** Today's station sites are derelict stations; their
   largest modules (hangar, cargo XL) are 21 by 13, so only a small yard
   (14 x 10) fits, on clear floor, and a medium or large one never. The
   launch from a station runs the same code (the ship at the station's
   place, "beside" it), but it was not tried in play. Recommendation: allow
   a station's yard over open space beside its hull (a gantry), or a yard
   size for stations; for the owner.
3. **What the launch takes.** Built: the hull only. A person or thing on a
   bare plate outside the hull stays; the colony's people on the hull go,
   asleep, downed or awake; a creature or rival not the colony's stays on
   the site; a room or region partly over the hull stays; a fixture of two
   tiles goes with the hull if its anchor tile is the hull's. Is that what
   "everything on those tiles" should mean?
4. **The FTL drive.** Answered: decision 21 (built, below).
5. **The parts rule.** The console and welding arm cost parts with no
   research; the test now counts a shipyard's stations as machinery. Keep,
   or price them in plain materials, or put them behind a tech?

### The FTL drive (decision 21)

Built after the checks above, on the same branch.

- **The research:** FTL Drive Construction (`ftl_drive_construction`,
  `data/research.json`), last in the colony's tree, after Advanced
  Radiation Shielding; at a research lab, Int 14, 600 work, 40 metal, 20
  crystal, 10 radioactive material (no parts: the materials rule). It is
  `manual_only`: no director ever researches it (`director.research` passes
  it over), so the player's colony under a director, the mirrors and every
  soak research exactly what they did.
- **The drive:** `ftl_drive_build` (`data/build.json`), "FTL Drive", built
  once the research is known, of the run's own drive (`type` `ftl_drive`:
  an entity build now places its entry's `type` when it has one; every
  other entity entry's type is its own key, so nothing else changes). 300
  work; 40 metal, 20 crystal, 12 machine parts, 10 circuits, 6 seals, 10
  radioactive material. Ship-only and a yard piece: built aboard (the
  ship's Engineering category) or on a yard (the Shipyard category). The
  build menu shows it locked until the research; a click on a locked entry
  orders nothing now (`techLocked`, on the player's click and the ghost;
  the director's path is untouched). The hidden repair entry (`ftl_drive`,
  a drive part) is unchanged.
- **The FTL hop:** a ship launched from a shipyard cannot jump by FTL
  until a running FTL drive stands aboard (`ftlRefuses`, beside the
  damaged opening's refusal: the journey, the travel modal, the list's
  fuel): "FTL: no drive", "There is no FTL drive aboard. Regular speed only
  until one is built." (DRAFT). A broken drive does not count. Regular
  speed is as before (fuel only). A drive built on the yard goes with the
  hull at the launch. The run's own ship keeps its drive and is unchanged.
- **A claimed ship** (decision 22): a claimed derelict is held to the
  same rule as a launched ship, a claimed rival's hull is not. The ship's
  record carries it: `needs_drive` (`Ship.NeedsDrive`, saved), set at a
  launch and when `ClaimShip` claims a ship with a `Derelict` part (before
  dropping that part), so it is told apart after the claim and after a
  load. A derelict left by a rival's failed hop has a `Derelict` part
  (its drive is what failed): held to it. A ship the player took (its crew
  killed) and left with no owner has no `Derelict` part, and is claimed as
  a rival's hull that flew under its own drive: not held. Regular speed is
  unchanged for both. The travel window says why ("FTL: no drive", as for a
  launched ship). Decided first as "not held" (question 6); changed after
  the owner's decision 22.
- **Fixed in passing:** a launched ship's state was made before it was one
  of the game's ships, so it had a site's build menu (the Shipyard
  category, none of the ship's); it is one of them first now
  (`TestShipyardLaunchedShipHasAShipsMenu`).
- **Tests:** `TestShipyardFTLDriveNeedsResearch` (the entries; locked and
  no order before the research, an order on the yard after, none off it),
  `TestShipyardShipNeedsADriveToHop` (the run's own ship unchanged; a
  launched ship refused FTL and not regular speed, by the journey too; a
  broken drive refused; a running one lets it; before and after a load; a
  claimed hull not held), `TestShipyardLaunchedShipHasAShipsMenu`; the
  snapshots `TestColonyDoctrineResearchMatchesOldGame` and
  `TestColonyDoctrineBuildMenuMatchesOldGame` gain the tech and the drive.
- **vmtest `shipyard`** goes on aboard the launched ship: the drive locked
  in Engineering (`drive_locked`), the travel modal with no drive
  (`no_drive_travel`), after `unlock` the drive open (`drive_unlocked`),
  and with a drive placed aboard FTL offered (`drive_aboard_travel`). A
  fuel tank and fuel are put aboard by the script.
- **Question 6 (a claimed hull's drive)** was answered: decision 22.
- **Tests for decision 22:** campaign `TestClaimingAHeldShip` and
  `TestClaimingATakenShip` (a rival's, and a taken ship's: no
  `needs_drive`), `TestDerelictAdriftClaimed` (campaign: `needs_drive`);
  game `TestDerelictAdriftBoardedAndClaimed` (refused FTL and not regular
  speed, before and after a load; a drive aboard lets it, after a load
  too), `TestClaimedShipIsThePlayers` (the claimed mothership jumps).
- **Fixed in passing:** `TestTakeApartEveryBuildable` walks entity entries
  by their key as a blueprint; an entry placing another's blueprint (the
  new drive) is walked under that one.
- **Checks for decisions 21 and 22,** on **f7e3a14** (final code): `make
  test` (2 min 19 s) passes; `make vmtest-all` (3 min 42 s) 89 of 89;
  history dump (1 s) identical to the `e0a4ec5` baseline line for line;
  `make soak` (8 min 14 s) every table row and PASS line identical to the
  baseline's, 16 PASS, no FAIL. `vmtest-check` not run: `vmhook.go` is
  unchanged since 4f84123. vmtest states against 4f84123's run: 88 of 89
  byte for byte the same; `shipyard` the same in its first nine frames and
  four more (the drive). The game's log: no new line. A first run on
  65071d8 (stopped when decision 22 came) failed `TestTakeApartEveryBuildable`
  on the new drive entry (fixed in f7e3a14). Frames:
  `vmtest/out/shipyard/f7e3a14/0010_drive_locked.png`,
  `0011_no_drive_travel.png`, `0012_drive_unlocked.png`,
  `0013_drive_aboard_travel.png`.

## As built (stage 5)

Built 2026-12-19 on `claude/shipyard-2-1e5dfd` from dev c444f42: decisions
23 to 26. Developer docs: `the_ship.md` "Shipyards (getting a ship, stages 4
and 5)", `vmtest.md` (the `yard deck|finish|spot|gantry` debug commands, the
`yard:helm_up`, `yard:stairs`, `yard:spot` targets, the `shipyard` state's
new fields, three new scripts).

### How a hull of several decks plays (decision 23)

1. A yard marks a column: its own deck and the decks over it, four in all
   (the standard ship's depth), or as many as the site has above it. On the
   decks over the yard its rectangle is outlined in the hazard band's
   colour, so the player sees where an upper deck may go.
2. The upper deck is built as any floor over a site's air is: stairs up
   inside the hull, then floors and walls from the stairs outward. Nothing
   in the site's rules stops a floor over air, so no scaffolding or
   exemption was needed. The helm, a window, the drive and the other yard
   pieces may be built on any deck of the column, not beside it.
3. The console's readout gives the hull's tiles "on N decks" and the yard
   "N decks high", and names each problem's deck: "Deck 2: the hull is open
   at 3 tiles: …", "Deck 2: not joined to the deck below by stairs inside
   the hull." A hull on the yard's deck alone reads exactly as in stage 4.
4. Launch: every deck goes by one offset, the yard's deck to the ship's
   bottom deck and each deck above to the next, people and fixtures on
   each. Aboard, Q and E move between the ship's decks as on any ship.

### The criteria across decks

- On the yard's own deck a hull piece is what stage 4 counted. On the decks
  over it only what was built counts (`yardPieceAt`): a built wall, window
  or stairs (a build.json tile), a laid floor, a door. The site's air, and
  any rock of a hill over the yard, is not the hull.
- **Closed** on every deck: no floor inside touches a tile that is not the
  hull's or the yard's edge. Stairs count as inside, with or without a floor
  under them. Stairs up from the column's top deck, down from the yard's
  deck, or into no hull open the hull where they stand.
- **Joined**: each deck with hull above the yard's has stairs inside the
  hull to the deck below. An upper deck with no stairs to it, or over a
  deck with no hull, is named. A deck that overhangs the yard is open at
  the yard's edge.
- **A helm** on any deck; **the least size** counts the floors inside on
  every deck.

### What the launch carries and leaves (decision 25)

- Carries the hull's tiles on every deck and what stands on them, as stage
  4 does on one deck. The site's air or vacuum inside the hull stays behind:
  the ship's deck is sealed.
- Leaves what is in the column off the hull, on each deck: a stranger on the
  hull, the colony's people on bare plates, anything beside the hull. The
  decks over the yard are open air again (vacuum at a station), the yard's
  deck bare plates.
- A hull on one deck launches exactly as before
  (`TestShipyardLaunchCarriesEveryDeck` checks the ship's upper decks stay
  empty; the stage 4 launch test passes unchanged).

### A station's gantry (decision 24)

- At a station (a level with modules) a yard may lie wholly over open space
  with its edge against the station, in every size (the test lays a small,
  a medium and a large one on its station). Open space away from the hull,
  or a rectangle partly over the station, is refused. On a world a yard
  still needs clear, level ground (the air over a yard too is refused).
- **The way out**: if the yard touches a station floor one can stand on (the
  docking arm's mouth) its builders step off onto it. Otherwise, where it
  meets the station's wall with a deck behind it, laying it orders a hatch:
  `gantry_hatch`, an airlock that is cut through the wall (the wall
  cleared, then the airlock placed), the one nearest the middle of the edge
  they share. With neither, the gantry is refused ("needs a way out to it").
- **Suits**: a laid plate is a floor in vacuum, walkable, so plates and the
  hull on the gantry are suited work under the suit rule (a Labourer from a
  rack). A colonist cuts the hatch from inside and a suited Labourer lays
  the plate beyond it (`TestShipyardGantryHatchAndPlateByColonists`).
- **Power**: none needed, for the plates, the hatch or the console.
- **The launch** puts the ship at the station's place, in orbit of it
  (beside it), as for a world. The gantry's bare plates are open to space
  again. Stations have 4 or 5 decks; a yard on the dock deck (deck 1) of a
  4-deck station is 3 decks high.
- The yard record says `gantry` (saved).

### The Shipbuilding techs (decision 26)

| Tech | After | Unlocks | Work | Cost | Int |
|---|---|---|---|---|---|
| Shipbuilding | Basic Metallurgy | Small Shipyard, Shipyard Console, Hull Window | 300 | metal 20, crystal 6 | 10 |
| Yard Machinery | Shipbuilding | Welding Arm, Medium Shipyard | 400 | metal 30, crystal 10 | 12 |
| Heavy Yards | Yard Machinery | Large Shipyard | 500 | metal 40, crystal 12 | 13 |
| FTL Drive Construction | Shipbuilding (was Advanced Radiation Shielding) | FTL Drive | 600 | metal 40, crystal 20, radioactive 10 (unchanged) | 14 |

All four are `manual_only`: no director or faction takes them
(`TestDirectorLeavesShipbuildingToThePlayer`). They are at the end of the
colony's research list, after the techs the directors walk. Locked entries
show greyed with "(requires …)" as other locked entries do, and a click on
one orders nothing.

Where this departs from the coordinating session's draft, and why:

- **Shipbuilding comes after Basic Metallurgy**, not as a root: hull work is
  metalwork, and it keeps the yard off a colony's very first research.
- **The hull pieces are not locked.** Hull wall, hull floor, the airlock, the
  blast door, stairs and the helm are built aboard every ship, in repairs,
  and by the directors' builds. Locking them would change what simulated
  sites build and lock a ship's own repairs. Only the Hull Window, new with
  stage 4 and built by no director, goes behind Shipbuilding.
- **FTL Drive Construction loses Advanced Radiation Shielding.** A tech has
  one prerequisite, so it hangs from Shipbuilding alone. It keeps its
  radioactive material cost and Int 14.

### Draft numbers (all in data)

- The techs above (`data/research.json`).
- A yard's column: 4 decks (`world.YardDecks`, held equal to
  `ship.LevelDepth`).
- Gantry hatch (`gantry_hatch`): metal 3, crystal 1 (an airlock's), build
  time 20.
- Words, all DRAFT: the techs' names and descriptions, the readout's deck
  lines, the gantry's refusals, the hatch's name and description, the
  yards' descriptions (now naming the gantry and the decks over the yard),
  "Requires … research." on the locked entries.

### Choices made in the build (drafts for the owner)

- A station is a level with modules; a yard laid on a station's floor (not
  a gantry) is still allowed, as in stage 4.
- The hatch is chosen by place (nearest the middle of the edge the gantry
  shares with the station), not by whether the colony can walk to it today:
  a station's dead doors may stand between.
- While a hull on a gantry is built its inside is vacuum (the plates' space
  is under the floors), so all its work is suited; only the launch seals it.
- A gantry's plates that no builder can reach yet wait; a worker's failed
  try logs "[PATH] … no path" once and stops the order for the task's
  restart delay, as for any build out of reach. Plates are taken nearest
  first, so the work spreads out from the hatch.
- A welding arm on the yard's deck speeds work on every deck of the column
  within its reach.
- Two yards' columns may not overlap (a yard laid on an upper deck over
  another's column is refused).

### Save

`CampaignVersion` is **7**: a yard saves `gantry`. A version 6 save is
refused, as the code already does. Round trips: a two-deck hull half built,
with orders on the upper deck (`TestShipyardDecksSaveRoundTrip`); a gantry
after its launch (`TestShipyardGantryLaidAndLaunched`); the techs known
(`TestShipbuildingTechsLockTheirEntries`).

### Tests

- World `shipyard_test.go`: `TestYardColumn` (the column, its top on a
  shallow level, overlaps across decks, `YardColumnAt`).
- Game `shipyard_decks_test.go`: the column is the ship's depth and the deck
  over a test yard is open air; the closed-hull check across decks (two
  decks, a helm below and above, no helm, an open upper deck, a stairwell
  into no hull, an upper deck off the yard's edge, decks with no stairs
  between, two small decks large enough together, one alone too small, the
  readout's decks); the launch carries every deck and leaves what is off
  the hull on each level, the deck over the yard open air again, after a
  load; a one-deck hull leaves the ship's upper decks empty; pieces over the
  yard and not beside it, a colonist building the helm on the upper deck up
  the stairs; the save round trip.
- Game `shipyard_gantry_test.go`: every yard size fits on a station, away
  from the hull or partly over it refused, the air over a world's yard
  refused, no gantry on a world; laid, its plates and hatch ordered, a plate
  in vacuum, a hull on it launched beside the station, sealed, the plates
  open to space again, after a load; the hatch cut and the plate beyond it
  laid by suited colonists.
- Game `shipbuilding_techs_test.go`: each tech's place in the tree, what it
  locks and opens, the common hull pieces never locked, a click laying no
  yard before Shipbuilding and one after, the techs after a load.
- Director `shipbuilding_research_test.go`: with every other tech known, a
  lab and the materials, the director researches none of the four and does
  research the one ordinary tech left.
- Changed: `TestColonyDoctrineResearchMatchesOldGame` (the three techs).
- vmtest: `shipyard_decks`, `shipyard_gantry`, `shipbuilding_techs` (new).

### Checks

Logs in the main checkout's `.claude/checks/`. Baseline: `f7e3a14/` (the
same game code as dev c444f42), and `c444f42/vmtest-all.log`, a `vmtest-all`
run here from a scratch worktree of c444f42 to compare states against.

- **ed65852** (all code): `make vmtest-all` (3 min 12 s) 92 of 92 pass;
  `make vmtest-check` (2 s) ok; history dump (1 s) identical to the
  baseline's line for line; `make soak` (7 min 27 s) every table row and
  PASS line identical to the baseline's, 8 PASS, no FAIL. `make test`
  (2 min 23 s) failed one new test, `TestShipyardGantryHatchAndPlateByColonists`,
  in its setup (the colonists moved behind the hatch could not walk to it):
  seen once in the full parallel run, never alone, shuffled or with that
  process's earlier tests. Another test's leftover state is the likely
  cause, not found.
- **3684a00** (that test now tries each spot until its builders reach the
  hatch; nothing else changed): `make test` passes. It took 85 minutes
  because the machine slept during the run (its power log shows the
  sleeps), not 2 min.
- **vmtest states against c444f42's**: 88 of 89 byte for byte the same.
  `shipyard` moves by the readout's "4 decks high" and the state's new
  fields (`decks`, `unjoined`, `column`, `gantry`, `view_deck`); its
  `shipyard_menu` frame shows the yards, console and arm locked (no research
  in that script). `shipyard_decks`, `shipyard_gantry` and
  `shipbuilding_techs` are new.
- **The game's log** across all 92 scripts: the two new lines are the
  `[shipyard] … launched as …` lines of the new scripts, once each. No new
  repeating line.
- **Frames:** `vmtest/out/shipyard_decks/ed65852/`: `0002_criteria_by_deck`,
  `0003_upper_deck_outline`, `0004_helm_up_built`, `0006_upper_deck_bare`,
  `0008_aboard_upper`; `vmtest/out/shipyard_gantry/ed65852/`:
  `0001_gantry_laid`, `0002_gantry_hull`, `0004_gantry_bare`,
  `0007_starmap_beside_station`; `vmtest/out/shipbuilding_techs/ed65852/`:
  `0001_all_locked`, `0003_small_yard_laid`, `0004_all_open`.

### Missing art

None needed. The gantry plate wished for here is drawn and wired
(2026-12-19): an open truss over space on `tiles_shipyard`, row y = 64 (the
sheet grew from 512x64 to 512x96), 32 by 32, in the same eleven variants
at the same x as the yard plates, so variant v is at (v * 32, 64): 0 a
braced bay, 1 a grated bay, 2 a grated bay with the keel beam, 3 to 6 the
band N E S W, 7 to 10 the band NW NE SE SW. Between the girders the tile
is see-through, for the space under it to show. Wired as
`shipyard_floor`'s variants 11 to 21 (the same eleven, a row down): a
yard whose record says `gantry` asks for its plate's variant plus 11
(`Yard.FloorVariant`), so no second tile is needed. The outline over the yard is drawn
by code (the hazard band's colour); the hatch is the airlock's sprite.

### Questions for the owner

1. **What holds an upper deck up.** Nothing in a site's rules stops a floor
   over air: an upper deck is built from stairs outward like any floor
   above ground, so no exemption or scaffolding was built.
   Recommendation: keep it so; scaffolding only if the owner wants the
   look.
2. **Where a gantry attaches, and power.** Built: anywhere its edge meets
   the station, if builders can step onto it from a floor (the docking
   arm's mouth) or a hatch can be cut through a wall with a deck behind it.
   No power for the plates, hatch or console. Recommendation: keep both.
   One known gap: the hatch is chosen by place, so a station's dead doors
   may stand between the colony and it until they are forced.
3. **A ship taller than the site allows.** Built: the column is cut at the
   level's top and the readout says how many decks high the yard is. On a
   world there is room for all four; on a 4-deck station whose dock is
   deck 1, a gantry on the dock deck is 3 decks high. Recommendation: keep
   it so.
4. **The tree's shape.** The departures above: Shipbuilding after Basic
   Metallurgy, the common hull pieces not locked, FTL Drive Construction
   after Shipbuilding alone (no longer after Advanced Radiation Shielding).
