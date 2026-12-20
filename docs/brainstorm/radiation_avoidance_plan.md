# Radiation: walk round it, unless protected

Status: plan, the owner's decisions below; not built. Written 2026-12-20
against `dev` (3ae0bfc), after a trace on the farming stage 4 branch
(`claude/farming-4-8f927d`) found the fault.

## Goal

People and units stop walking through radiated ground by accident, and
stop being sent onto it by the game's own choices. Whoever is protected
from radiation walks and works there freely. The player may still order
anyone onto it.

## What was found

In the quick autonz soak, node 10 lost seven wire placers. The trace on
the farming branch:

- All seven died on one patch of radiated desert (radiation 70 and 40 on
  its worst tiles, 45 radiated tiles within 6), worn down from 8 health.
  Nothing attacked them.
- The first was sent to forage a tree beyond the patch. The pathfinder
  takes no account of radiation, so its route ran through it.
- Its drops lay on a radiated tile. The director ordered them fetched,
  and the tree foraged again, over and over; each unit sent died there.
- The farming branch only changed the order the node foraged in, and so
  which side the first forager came from. On `dev` the same tree is
  reached over clean ground. The same node lost five units when farming
  stage 2 changed the forage order; very likely the same patch (not
  rerun to confirm).

So the fault is older than either branch, and applies to the player's
colonists as much as to a faction's units.

## What exists today

- **Damage** (`internal/systems/RadiationSystem.go`): a living entity on
  a tile with radiation loses health each turn, 1 to 4 by the tile's
  level, "survivable for short crossings but lethal for camping".
- **Protection is a skill.** `radiation_resist` makes an entity immune;
  `radiation_heal` makes it heal on radiated ground. Gear grants the
  first: every piece of the enviro suit, the radiation set and the super
  radiation set carries it, and any one piece is enough (the rule is
  whether the skill is held). Greys, mutants, builders and hive bodies
  hold one or the other innately. Autonz units and unsuited colonists do
  not.
- **Paths are found per walker** (`internal/path/path.go`,
  `GetPossiblePathForEntity`). The walker's faction and whether it holds
  `vacuum_resist` are already passed into the cost of a step
  (`world.PathCostFunctionForEntity(level, faction, vacuumResist)`), so
  a suited walker and an unsuited one already get different routes
  around vacuum. Nothing reads a tile's radiation.
- **The director and workers choose targets** (forage, mine, fetch,
  haul) with no regard to radiation at the target or on the way.

## Design

### 1. Routes go round radiation, for the unprotected

- A step onto a radiated tile costs extra for a walker that holds
  neither `radiation_resist` nor `radiation_heal`. The cost rises with
  the tile's radiation, and is high enough that a route goes well out of
  its way, but it is a cost and not a wall: where there is no other way,
  the walker crosses, by the least radiated tiles.
- A walker with `radiation_resist` pays nothing extra and routes as
  today. So does one with `radiation_heal`.
- The check is the one the damage rule makes, read when the route is
  found, as `vacuum_resist` is. Putting protective gear on or taking it
  off changes the next route found.
- It applies to everyone who walks: the player's colonists, rivals, the
  autonz, creatures. Fliers, climbers and burrowers have their own
  graphs; each needs the same cost, or a reason it does not.

### 2. The game's own choices keep the unprotected off radiated ground

- When the director, or a worker choosing work for itself, picks a
  target (something to forage, mine, fetch, haul or build), a target
  standing on a radiated tile is left to someone protected. With nobody
  protected, it is left alone.
- This ends the chain in the trace: drops lying on radiated ground are
  not fetched by the unprotected, and a tree on it is not foraged by
  them.
- A target on clean ground that can only be reached across radiation is
  still taken, by the least radiated way (section 1). The first death in
  the trace was of this kind and would now be a detour.
- Where a faction has protected and unprotected units, the director
  sends a protected one. (Today the autonz have none; the greys and the
  hive are all protected or healed.)

### 3. The player's order is obeyed

The owner: "allow for the player to still be able to order the pickup in
a radiated tile. If the colonists die because the player made a bad
decision that's part of the game."

- An order the player gives by hand (a pickup, Store, Move here, forage,
  mine, build, Take apart, anything aimed at a tile) is carried out
  whether or not the target is radiated and whether or not the colonist
  is protected. Section 2 never cancels or refuses it.
- The route to it still goes round radiation where it can (section 1),
  and crosses where it must.
- The order's hover says so before it is given: that the tile is
  radiated, how strongly, and whether the colonists who would take it
  are protected. No confirmation box.
- Needs a way to tell a task the player ordered from one the game
  chose, if tasks do not record that today.

### 4. What it does not change

- The damage rule, and that any one protective piece gives immunity.
- Radiation on the map, and clearing it.
- Sleep, eating and idling on radiated ground. (A person idling on a
  radiated tile is a fault of the same family; note it if seen, fix it
  only if small.)

## Soaks

Every route on a map with radiation can change, so most soak tables will
move. This is the point of the change, and it must still be read:

- Autonz node 10 should lose no units to radiation.
- No colony or faction should do worse for it; a seed that does is a
  fault to trace (for example a site whose only ore is on radiated
  ground and whose miners now leave it).
- The greys and the hive are protected or healed throughout, so their
  rows should move only where they share a map with unprotected walkers.
- Build it on its own branch, after farming stage 4 is merged, so its
  movement is not mixed with farming's.

## Decisions (owner, 2026-12-20)

1. **The fix:** routes that avoid radiation (the trace's option B), with
   the game not fetching from radiated tiles (option C), as the
   coordinating session recommended. Asked whether to write that up, the
   owner said "Yes, write it up."
2. **Protection changes the behaviour.** The owner asked: "If we go with
   B, is it possible to make them behave differently if they are wearing
   gear that protects from the radioactivity?" Yes: the route and the
   choice of work read the same skill the damage does.
3. **The player's order stands:** "But allow for the player to still be
   able to order the pickup in a radiated tile. If the colonists die
   because the player made a bad decision that's part of the game."

## Open for the build

- The cost's numbers, and whether a tile next to radiation costs
  anything.
- Whether section 2 covers every kind of work a worker picks for itself,
  or only gathering and fetching at first.
- How a task records that the player ordered it.
- Whether the director should have unprotected units fetch protective
  gear first, where the faction can make it. Not in this plan.
- Whether "any one piece protects" is right. The enviro helmet alone
  makes a colonist immune today. Changing it is the damage rule's
  question, and the owner's.

## Out of scope

- Sickness from radiation (`wounds_sickness_plan.md`, stage 3).
- New protective gear, or research for it.
