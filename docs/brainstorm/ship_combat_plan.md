# Ship combat plan

Status: plan, first decisions settled (see Decisions), not built. Written
2026-12-02 against dev at 45ea2d4.

This plan changes `multiple_ships_plan.md`, which decided "ships are
boarded, not shot" (its decision 6) and put ship weapons out of scope.
With this plan ships can shoot. Boarding stays, as one way a fight ends.
(2026-12-13) Both sides' ships are meant to come from that plan's one
list of ships once its follow-up stage moves rival ships into it.

## Goal

Two ships that meet in space can fight with ship weapons. The fight is
played with the things the game is already about: a hull made of rooms,
and the people in them.

## What exists today

- **Meeting a ship in space:** a journey can cross a faction ship, or
  find one in orbit at the destination. The Contact popup offers
  **Evade** (costs fuel, can fail), **Board**, and **Parley** when the
  faction is neutral.
- **Boarding is real:** the other ship's deck is built as a level from
  its class, with its crew and its hold. Kill the crew and the ship is
  taken; leave, and it goes on.
- **No ship weapons.** Nothing a ship does harms another ship. Every
  fight is people on a deck.
- **Hull damage exists as scenery:** the damaged opening rolls breaches
  (tiles open to space), fallen plating and failed pods. Nothing causes
  a breach in play.
- **Ships are data:** five hulls with rooms, and faction ships by tier
  (scout, freighter, warship, mothership; the grey saucer).
- **The transit shield** protects against FTL exposure only.
- **Art drawn, not wired** (`ship_stations_art.md`): a tactical console,
  a sensor console, a helm, a damage control locker, an armoury row, and
  icons for Gunner, Pilot, Sensors and Engineer. Added 2026-12-04, also unwired: three ship guns,
  two munitions stores, damage and fire for tiles, panel icons and a
  munitions item (same file, "Added for the plans").
- **Planned, not built:** more than one player ship
  (`multiple_ships_plan.md`), derelicts and ships that came back wrong
  (`derelicts_corruption_plan.md`), spacefaring civilizations with ships
  (`civilizations_plan.md`).

## Design

### 1. When a fight starts

- **The Contact popup gains Fight,** beside Evade, Board and Parley.
- **A hostile ship can open fire** when it catches the player's ship,
  where today it could only be boarded.
- **A failed Evade** leads to a fight, not straight to boarding.
- Later: a ship in orbit can be attacked by one that arrives, and the
  player's ships at the same place fight together.

### 2. How a fight is played

The player stays on their own deck (decision 1), in the game's ordinary time (pausable), with a panel that shows
the other ship. The crew carry on being people: they work the stations,
get hurt, panic, put out damage.

### 3. A ship in a fight

A ship has, for fighting:

- **Hull:** how much it can take before it breaks up.
- **Weapons:** fixtures aboard that fire at intervals. Each has a damage,
  a rate and something it is good against.
- **Defence:** armour by make (the military ship's "strong hull"). There
  are no combat shields (decision 5).
- **Engines:** for closing, holding off and running.
- **Sensors:** for hitting what is aimed at.

Each is a real thing in a room, so a hit that reaches that room can
knock it out.

### 4. Damage lands in rooms

A hit on the player's ship picks a room and does real harm there:

- a **breach** (tiles open to space, as the opening's breaches are);
- **fixtures damaged or destroyed** (a pod, the vat, the drive, a gun);
- **people hurt** in the room;
- **hull lost** from the ship's total.

Crew respond as work: repair orders on fixtures, patching a breach,
carrying the hurt to a bed. A ship that loses its hull is lost with
everyone aboard (`multiple_ships_plan.md`, decision 4).

### 5. The other ship

The other ship is a real deck throughout the fight (decision 2): a
loaded level built from its class, as a boarding builds it today, with
its crew working its stations as the player's do. A hit on it does to its
rooms what a hit does to the player's: breaches, broken fixtures, crew
hurt. The panel shows what the player's sensors can tell of it, and the
player chooses what to aim at. Boarding it walks into the same deck, as
the fight left it.

### 6. Who does what

Weapons and manoeuvres are worked by crew at stations (decision 3).

- **Gunner** at the tactical console: aim and fire.
- **Pilot** at the helm: close, hold off, run.
- **Sensors:** accuracy, and what is known of the enemy.
- **Engineer and anyone free:** repair.

A ship with nobody awake cannot fight; it can only be boarded or shot.
This is the first use of the ship's stations as places of work.

### 7. How a fight ends

- **The enemy runs,** if it can.
- **The enemy is destroyed:** a wreck is left at that place, to salvage.
- **The enemy is crippled:** it can be boarded, with its crew weakened.
- **The player runs:** by engines and fuel, as Evade today.
- **The player is crippled:** boarded, or left adrift.
- **The player's ship is lost.**
- **It is called off:** some enemies take tribute or cargo.

### 8. Ships out of sight

A player ship in a fight nobody is watching is resolved from the two
ships' numbers, with the player called to it first when they can be.

### 9. What else changes

- **Vessels differ:** a military ship starts armed; a transport does not.
- **Weapons are built aboard** like other fixtures. They need munitions,
  made from materials and carried in the hold, and the drive's power
  (decision 4): a long fight runs a ship dry, and a ship on auxiliary
  power has no guns.
- **Factions:** greys, rival human expeditions and star-age
  civilizations have armed ships by tier. The hive and the autonz have
  no ships.
- **Derelicts** gain a cause: a ship lost in a fight.
- **Legends** records fights and losses.
- **Saves** break.

## Stages

1. **Guns and damage:** ship weapons as fixtures, the hull number, hits
   landing in rooms on the player's ship, the enemy as numbers, Fight on
   the Contact popup, the fight panel.
2. **Crew at stations:** Gunner, Pilot, Sensors and repair as work.
3. **Endings:** running, wrecks to salvage, crippling then boarding with
   the harm stamped on the deck, being boarded.
4. **Enemies that open fire,** and fights for a ship out of sight.
5. **More than one ship a side,** with `multiple_ships_plan.md`
   (2026-12-13: both sides' ships from its one list of ships, once its
   follow-up stage moves rival ships into it).

## Decisions (owner, 2026-12-02)

1. **A fight is played on the player's own deck,** in ordinary pausable
   time, with a panel for the other ship.
2. **The other ship is a real deck throughout,** with its crew at its
   stations. This is the heaviest choice in the plan; see "Open for the
   build".
3. **Crew at stations work the weapons and the manoeuvres:** Gunner,
   Pilot, Sensors, and repair as work. A ship with nobody awake cannot
   fight back.
4. **Weapons need munitions and power.**
5. **No combat shields: armour only.** Hits always land, and armour by
   make reduces them. The transit shield stays the only shield.
6. **Stations can be fired on; colonies and worlds cannot.** A station in
   orbit is a hull and fights like a ship. Nothing on the ground is shot
   from orbit, by the player or at them.
7. **The player can attack anyone, with consequences:** it turns that
   faction or people hostile and lowers standing with their friends
   (`civilizations_plan.md`, relationships).
8. **The other ship's deck is seen only through sensors** during a fight:
   the panel shows its hull and which systems are up, better with a good
   Sensors operator. The deck itself is seen on boarding.

## Open for the build

- **Two decks at once** (decision 2): every fight loads and steps a
  second ship level at full speed, with an AI that crews its stations,
  repairs and decides when to run. The faction ships' crews fight on
  foot today and have no such behaviour. A mothership's deck is large.
- How a hit chooses its room on either ship, and how aiming changes it.
- What munitions are made of and where (`materials_plan.md`, made
  parts).
- Art: the fight panel. Guns, munitions stores, damage and fire on tiles
  and the panel's icons are drawn (`ship_stations_art.md`).

## Out of scope

- Fighters, boarding craft and shuttles as weapons.
- Positioning ships on a map during a fight (unless open question 1 says
  otherwise).
- Weapons for the hive and the autonz.
