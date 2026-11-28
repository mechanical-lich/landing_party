# Remote command plan

Status: built 2026-11-27 (see "As built" at the end). Written 2026-11-27 against dev 6dfb133.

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

## As built (2026-11-27)

One commit per step on `claude/remote-command-db7002`.

1. **The gate** (`view.go`): `remoteCommand` (a campaign with a ship,
   outside the tutorial), `viewOffered`, `staffedWorld` and `canView`. The
   Star Map's View shows whenever `viewOffered`, enabled by `canView`; an
   empty world says "None of your people are there. The ship has to go."
   Observer mode and race runs take their old branches of `canView`. The
   site HUD's top-right button reads Dashboard on a viewed colony (it read
   To Ship, the observer's label, but it opens the dashboard).
2. **The audit.** Decisions per call site:
   - `crew_panel.go` (2), `dashboard_panels.go` (Global Inventory's Current
     Site and its Beam Down / Beam Up buttons), `dashboard_state.go` (To
     Site, Esc, Save, the info line), `starmap_panel.go` (tags, crew lists,
     Travel, Beam Down / Up, the planet column title): **orbited site,
     unchanged.** The dashboard always ends the view first
     (`openDashboard` → `EndView`), so on the dashboard the site in orbit is
     the only one in play and beaming there is legitimate.
   - `faction_pocket.go` `relinkPlayerPockets`: **orbited site**; it only
     runs before a beam, which is refused on a viewed colony.
   - The tutorial bridge (7): **orbited site, unchanged**; View, the
     Colonies tab, Tab and the popup's View are all off during the
     tutorial, so a view elsewhere cannot happen while it runs.
   - `installCampaignStorageHook`: **viewed site, unchanged**; it is
     level-scoped (the provider is the level asked about).
   - `WorldManager.BeamUp`, `BeamDown`, `BeamResourceDown`,
     `BeamResourceUpFrom`: **disabled while viewing elsewhere** with
     `shipAwayReason` ("The ship is at <site>." / "The ship is in
     transit."). BeamUp would have pulled a colonist off a level it was not
     on.
   - The site HUD: the **B key** posts the reason; the **storage
     inspector** greys Beam Up / Down and shows the reason in place of the
     tag list (Relocate stays). No site control lists the ship's hold, so
     nothing to hide there. Landing a party is the Star Map's Beam Down,
     on the dashboard only.
   - Everything the colony does by itself needed no change: orders,
     research, crafting, priorities, drafting and the inspector act on the
     live `MainState`.
3. **Switching** (`colonies_panel.go`): `WorldManager.colonies` (by name,
   then ID), the dashboard's **Colonies** tab (last, after Factions; row
   "<name> (<kind>) — N crew [ship here] [frozen]", click to open), and
   **Tab** on a level (`cycleColony`: the ship, then each colony; a level
   not in the cycle goes to the ship). `openDashboard`'s leaving is now
   `leaveLevel`, shared with Tab. To fit the eighth tab, the dashboard's To
   Site and To Ship moved down onto the info line, right-aligned (Save
   stays in the tab row).
4. **Incident popup**: Pause, Travel, **View**, Ignore (buttons 100 wide).
   `ViewIncident` opens the world with `openColony` (The Ship's own
   incident boards the ship), no fuel, no jump; greyed in the tutorial.
5. **Tests** (`remote_command_test.go`) and `vmtest/scripts/remote_command.jsonl`
   (target `row:colonies:<n|id>`, `popup:view`). The tutorial tests'
   `dash` helpers now end the view as `openDashboard` does: they ran
   dashboard frames with the site still viewed, so after a jump the beam
   guard took the old site for a view elsewhere.
6. **Docs**: the player guide (`star_map.md` "Commanding your colonies from
   afar", `README.md` The Colony, `controls.md` Tab),
   `docs/developer/background_simulation.md` "Remote command",
   `docs/developer/vmtest.md`.

Choices the plan left open:

- "Name, world" in the colonies list is the world's name and its kind
  (every colony shares the campaign's colony name).
- The cycle order is by world name, the same as the list.
- The Colonies tab is absent (not greyed) during the tutorial; the
  dashboard is rebuilt on every open, so it appears once the tutorial ends.
- The dashboard's crew list still shows only the ship and the orbited site;
  colonists on other worlds are seen by opening them.
- An incident's View from a viewed colony does not freeze the colony left
  behind at once; if its crew are gone the background sweep freezes it on
  the next frame, as before.
