# Remote command plan

Status: plan, decisions settled, not built. Written 2026-11-27 against dev 6dfb133.

## Goal

In a human campaign the player can open any world where they have people and
give orders there, wherever the ship is. Today a human player can only stand on
the ship or on the site the ship orbits.

Anything physical stays with the ship: beaming people and cargo, landing a
party, reaching the ship's hold. That keeps logistics meaningful, and it is what
will make extra ships worth building later.

## What already exists

Most of this is built. It is switched off for human campaigns.

- **Viewing a world the ship is not over** (`internal/game/view.go`,
  `WorldManager.ViewLocation`, `EndView`, `viewedID`). It loads or thaws the
  level, makes it the live one, keeps it loaded while viewed, and freezes it
  again on leaving unless the player has a worker there.
- **Commanding from a view.** A hive, grey or autonz run has no ship and already
  plays every world it holds through views, with full orders.
- **Background simulation.** Every staffed world stays loaded and steps in the
  background, sharing a per-frame tick budget (`TickBackground`). The viewed
  world steps at full speed; the others share the budget.
- **The HUD line** "VIEWING <planet> · SHIP AT <site>" (`viewLabel`).
- **The gate.** `viewing()` in `director_orders.go` offers the Star Map's View
  button only in observer mode or a spreading race's run. `starMapPanel.view`
  checks reach for race runs.

So the work is: open the gate for humans on the right worlds, make the
orbit-bound controls behave on a world the ship is not over, and give the
player a quick way to switch.

## Design

### 1. Which worlds can be opened

A human player can view any world where they have at least one colony worker
(the same test as `isStaffed`, and for a frozen world its recorded
`Location.Colonists`). Worlds with nobody on them still need the ship: scouting
stays a reason to travel.

A frozen staffed world (see the cap, below) thaws on view, as `ViewLocation`
already does.

### 2. What works on a world the ship is not over

Everything the colony does by itself: build, dig, zone, craft, research queue,
work priorities, drafting and combat orders, the inspector, the Encyclopedia.

Not available, greyed with a one-line reason ("The ship is at <site>"):

- beam people or cargo up or down;
- the ship's hold and locker as a source or destination;
- landing a party, and anything else that reads the landing zone;
- "To Ship" as a walk-aboard action. Going to the ship's own level stays
  possible from any view; it just changes what the player is looking at.

The known call sites that assume "the site in view is the orbited one" are the
ones that read `wm.Current()`: `crew_panel.go` (2), `dashboard_panels.go` (4,
including the beam controls at line ~313), `dashboard_state.go` (7),
`faction_pocket.go` (1), `starmap_panel.go` (6) and the tutorial bridge (7).
Each needs a decision: act on the orbited site, act on the viewed site, or be
disabled while `ViewedElsewhere()` is true. `PlanetColonists` already makes
this split for race runs and is the model.

### 3. Switching

- **Star Map:** the View button appears for a human campaign on any row where
  the player has people. Travel is unchanged.
- **Dashboard:** a colonies list (name, world, headcount, "ship here" mark),
  each row opening that world.
- **Incident popup:** today an incident on an away world offers Ignore, Pause
  and Travel (which costs fuel). Add View, which opens the world without moving
  the ship.
- **A key to cycle** through the ship and each staffed world, in a fixed order.

### 4. The loaded-planet cap

`maxLoadedPlanets` is 3 by default, because a loaded planet costs 90–290 MB.
Past the cap the least recently visited world is frozen even when it is
staffed, and a frozen world is not simulated at all.

This plan does not change that, but remote command makes it visible: a player
with five colonies has two standing still. The colonies list should mark a
frozen colony as such, and viewing one thaws it (and freezes another). Raising
the cap, or giving frozen colonies an abstract step, is a separate piece of
work.

### 5. Time

No change. The viewed world runs at full speed and every other staffed world
shares the background budget, exactly as when the player stands on the orbited
site today.

## Steps

1. **Open the gate.** `viewing()` and `starMapPanel.view` allow a human
   campaign to view a world where it has workers. The tutorial keeps its travel
   lock; View is hidden during the tutorial.
2. **Audit the orbit-bound controls.** Go through every `wm.Current()` call
   site listed above and the site HUD's beam and hold controls; disable or
   redirect each while viewing elsewhere, with the reason line.
3. **Colonies list** on the dashboard, and the cycle key.
4. **View on the incident popup.**
5. **Tests and a vmtest:** found a colony, leave it staffed, travel away, view
   it, give a build order, see it carried out, confirm beam controls are
   disabled, return to the ship. Also a test that leaving a view of a staffed
   world does not freeze it, and that viewing does not mark anything visited
   that was not.
6. **Docs:** the player guide's Star Map and colony pages, and
   `docs/developer/background_simulation.md`.

## Decisions (owner, 2026-11-27)

1. **Free.** Remote command is available from the start; nothing to build or
   research.
2. **Only where you have people.** A world needs at least one of the player's
   workers on it to be opened. Empty worlds still need the ship.
3. **The cap stays at 3.** Frozen colonies are marked in the colonies list and
   thaw on view. Fixing the cap is separate work.
4. **The ship's hold is not shown** from a colony the ship is not over; beam
   controls are greyed with the reason.
5. **Rivals.** Human expeditions are run by a director and need none of this.

## Out of scope

- Building more ships, and choosing where each one is.
- Simulating frozen colonies.
- Colonist lives (routines, relationships, families) and replacing printing.
