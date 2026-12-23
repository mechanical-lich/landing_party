# Ship combat plan

Status: stage 1, piece 1 (guns, and something to shoot at) built and
approved 2026-12-23, see "As built (stage 1, piece 1)"; the rest a plan. Written
2026-12-02 against dev at 45ea2d4. Brought up to date 2026-12-22 against
dev at 6bd98d5: "What exists today" rewritten, notes on the decisions, a
new cut of the stages, and a design note for stage 1. The owner approved
the note's ten recommendations the same day (see "Decisions (owner,
2026-12-22)"), the new stages among them.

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

Rewritten 2026-12-22 from the code on `dev` at 6bd98d5. The first
version (2026-12-02) was older than the one list of ships, derelicts
adrift, stations and their jobs, wounds, air and airlocks.

### Meeting a ship

- **Only a ship that travels meets anyone.** The crossing is worked out as
  the journey begins (`campaign.DetectInterception`; never for a gate
  jump), and the player is asked **on arrival**, in the Contact popup,
  with their ship at the destination. A ship waiting at a place is never
  met.
- **Contact offers Evade, Board and Parley** (Parley to a neutral faction
  only). Evade costs 2, 3, 5 or 8 fuel and fails with a chance of 0.1,
  0.25, 0.45 or 0.7, by the other ship's tier. A Pilot changes neither.
- **A failed Evade ends with the player boarding them.** Nobody ever
  boards the player.
- **The popup stops the whole clock.** With several ships it names the one
  that was met; answering Board brings that ship into view. Further
  meetings wait in a saved queue.
- **Most meetings find nobody awake:** an FTL hop is made asleep, and
  nothing wakes anyone on arrival.
- **Who has ships:** the greys and rival human expeditions. The greys are
  hostile. A human expedition is neutral until the player lands on ground
  it holds. The hive and the autonz have none.

### The other ship

- **A real deck, once boarded** (`materialiseBoarding`): the hull by
  class, sealed with one locked airlock, its crew and hold aboard. It is
  the ship's own deck and stays as it was left.
- **It has a helm and no other station:** no guns, drive, shield or life
  support as fixtures.
- **Its crew only fight on foot.** 3 to 10 of them by class. They hold no
  jobs, man nothing, repair nothing and do not flee bad air.
- **It is one compartment.** Its rooms have few inner doors, so one hole
  takes the air from the whole ship. Greys do not breathe. Human crews
  wear the enviro outfit, except a military ship's, whose armour takes
  the place of a piece: they would die in about 800 ticks, an hour of the
  clock.
- **It stands still unless one of the player's people is aboard.** Only
  the player's ships and levels with their people on them are stepped.
- **What the player knows of it** is told by the sensor console: its crew
  with someone covering, its hold too with a Sensors officer.

### The player's ship

- **Stations are worked by jobs** (`ship_stations_plan.md`, stage 2a):
  Pilot, Navigator, Sensors, Engineer and Life support, with posts,
  shifts and cover at half. The bridge starts behind rubble on every hull.
- **Rooms hold air** (stage 2b). A breach empties its compartment at once,
  people without protection walk out, and Patch closes it (2 metal). On
  the five hulls each doorway holds, so a breach costs one room. Nothing
  opens a breach in play yet, outside the damaged opening.
- **Three things have a condition:** the drive, life support and the
  transit shield. Wear stops at a floor. The Engineer and Life support
  hold them up.
- **Nothing else aboard can be damaged.** Consoles, pods, the vat, the
  reactor and the guns have no health. There is no hull number and no
  fire. Shots on a deck pass through shut doors and walls.
- **Wounds exist** and can be given without an attacker
  (`wounds.Inflict`).
- **Nothing can take a ship from the player.** No code removes one, and
  the game assumes there is at least one.

### Weapons

- **Three guns and two stores have blueprints** and all their looks:
  autocannon, beam lance, torpedo tube, munitions rack, magazine. They are
  not in the build list, stand on no hull, and no code uses them.
- **Munitions are a picture only:** no item, no recipe.
- **The tactical console** can be built and stands on the military ship's
  bridge. It does nothing.
- **No Gunner job.** Its icon is drawn.

### How a ship changes hands

- **Claiming** a rival ship: outnumber its able crew aboard and take its
  helm. A human crew may surrender; greys never do. Prisoners are built.
- **A crew all dead** leaves the ship held where it was, with no owner,
  to board and claim.
- **Derelicts adrift** are ships in the same list and can be claimed.

## Design

(2026-12-22: written before stations, air and airlocks were built, and
kept as it was. Where the stage 1 note below differs, the note is newer
and its recommendations are approved.)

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

The plan's stage list since 2026-12-22, when the owner approved it
(question 10). It replaces the first cut, kept below.

1. **The first fight.** The player opens fire on a ship they meet. Guns,
   munitions, the Gunner, hits in rooms on both ships, repair. It ends with
   either side leaving, or the other ship crippled and boarded. The
   player's ship cannot be lost.
2. **They open fire.** A failed Evade becomes a fight, hostile ships start
   them, and a ship out of sight calls the player.
3. **Losing.** Ships destroyed, wrecks to salvage, the player's ship lost,
   and a run that goes on with none.
4. **They work their ship and come aboard.** Rival crews with stations,
   repair, suits and airlocks; the player's ship boarded and taken.
5. **More than one ship a side,** and stations as targets.

Five stages again, cut differently: old stage 2 goes into the first, and
old stage 3 splits by what is ready and what is not. Stage 2 before stage
3 means the player is attacked before they can lose a ship; that order can
be swapped if fights then feel empty.

(The coordinator's note, 2026-12-22, not the owner's: because the player's
ship cannot be lost in stage 1 (question 8), stage 3 should follow soon
and not be left.)

### The first cut (2026-12-02), superseded 2026-12-22

Kept for the record. The list above replaces it.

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

### Where the first cut stands (2026-12-22)

| Stage | Now |
|---|---|
| 1. Guns and damage | Still first. "The enemy as numbers" conflicts with decision 2. Breaches, air and wounds are ready to be used. |
| 2. Crew at stations | Mostly built by `ship_stations_plan.md`. What is left is one job, the Gunner, and repair of damage: too small for a stage, and stage 1 is poor without it. |
| 3. Endings | Uneven. Crippling then boarding is close, since boarding, claiming, surrender and prisoners are built. Losing a ship and being boarded are each large. |
| 4. Enemies that open fire, ships out of sight | Holds. The two belong together: a ship out of sight is only in a fight if the enemy starts it. |
| 5. More than one ship a side | Holds. The one list of ships is built. |

### What waits on ship combat (2026-12-22)

| What waits | Plan | Given by |
|---|---|---|
| The Gunner, the guns, the munitions stores and item | `ship_stations_plan.md` 10; `materials_plan.md` | 1 |
| Something that opens a breach in play; holes in rival ships | `hull_breach_plan.md`; the owner, 2026-12-21 | 1 |
| Wounds from a ship hit | `wounds_sickness_plan.md` stage 5 | 1 |
| What protects a military crew whose hull is opened | `ship_stations_plan.md`, the owner, 2026-12-21 | 1 (question 6) |
| Damage to life support | `ship_stations_plan.md` 2b, build stage 3 ("failing") | 1 down to today's floor; below it once "failing" is built |
| The Captain's own note, "after ship combat" | `ship_stations_plan.md` | after 1; it matters most from 2 on |
| Losing a ship; a run with none | `multiple_ships_plan.md` 4 and 7 | 3 |
| Derelicts with a cause: a ship lost in a fight | `derelicts_corruption_plan.md` | 3 |
| Rival crews using their airlocks; repair outside a hull | `ship_stations_plan.md`, airlocks, questions 7 and 8 | 4 |
| A rival boarding the player; a ship passing from the player to a faction | `multiple_ships_plan.md` | 4 |
| Shots through shut doors and walls | `ship_stations_plan.md`, airlocks | none needs it; best settled by 4, when fights come aboard the player's ship |

Not ship combat's: scrapping or grounding a ship (`multiple_ships_plan.md`
8).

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

### Which still hold (2026-12-22)

The decisions above are as the owner made them. These notes are the
design session's reading of what later work did to each.

| Decision | Now |
|---|---|
| 1. On the player's own deck | **Holds.** With several ships, the ship that was met comes into view, as Board does today. |
| 2. The other ship a real deck, crew at stations | **Half built, and at odds with stage 1 as first written** ("the enemy as numbers"). The deck is real and is the ship's own (`multiple_ships_plan.md`, decisions 12 and 14 to 17; `ship_stations_plan.md`, decision 36). It has no stations and its crew has no jobs. See question 3. |
| 3. Crew at stations; nobody awake cannot fight back | **Holds, partly built.** Stations and four of the jobs exist; the Gunner does not. It agrees with "staffing is mostly a bonus": that decision keeps a short essential list which does nothing unstaffed, and that plan's design text puts the guns on it. What is new is that crews arrive asleep, so it would bite nearly every time. See question 1. |
| 4. Munitions and power | **Holds, not built.** No power system exists, only a ship on auxiliary power or not. Read here as the design says it: on auxiliary power, no guns. |
| 5. No combat shields | **Holds.** The transit shield is a fixture a hit can damage, and it stops nothing. |
| 6. Stations can be fired on, worlds cannot | **Holds, for a later stage.** Orbital stations are places today, not ships in the list. |
| 7. Attack anyone, with consequences | **Holds.** A faction can be turned hostile today; standing with its friends waits on `civilizations_plan.md`. |
| 8. Seen only through sensors | **Holds, partly built:** the sensor console already sets how much is known at Contact. |

## Decisions (owner, 2026-12-22)

Shown the stage 1 note's ten questions with their recommendations and
alternatives, and asked by the coordinator "Do you approve the ten
recommendations, with one-click waking of a gun crew on question 1?", the
owner answered: "Approve all ten".

This is the owner's approval of the recommendations. The wording of each
is the design session's, not the owner's. In full under "Questions for the
owner (stage 1)":

1. **A gun with nobody at it does nothing,** and choosing Fight offers to
   wake a Gunner. In the coordinator's wording, which the approval covers:
   waking a gun crew must be one click from the Fight choice, not a search
   through the pod list.
2. **In a fight the player chooses** what to aim at, fire or hold, and
   breaking off. The crew do the rest.
3. **The other ship's crew is simple in stage 1:** the real deck, with
   real holes and hurt crew. Its crew working stations and repairing comes
   in stage 4. This stages decision 2 of 2026-12-02; it does not drop it.
4. **A hit on the player's ship** wounds and opens rooms. People can die
   from lack of air, but no hit kills outright, and sleepers are safe in
   their pods. No fire yet.
5. **People patch holes from a fight without being told;** the player can
   cancel the order.
6. **A military rival's crew** change into space suits when their ship is
   holed, and lose the heavy armour.
7. **Guns and munitions:** the military ship starts with one gun and some
   munitions. Any other ship can build an autocannon with no research; the
   beam lance and the torpedo tube need research. Munitions are made from
   metal and machine parts. (Changed 2026-12-23: the autocannon and
   munitions need research too, "Guns behind research" in "As built (stage
   1, piece 1)". The rest stands.)
8. **The player's ship cannot be lost in stage 1.** At worst it is
   crippled and the enemy leaves. Losing it comes in stage 3.
9. **A grey mothership cannot be fought in stage 1.** Evade and Board stay
   as they are.
10. **The new list of stages** is the plan's (see "Stages").

## Open for the build

- **Two decks at once** (decision 2): every fight loads and steps a
  second ship level at full speed, with an AI that crews its stations,
  repairs and decides when to run. The faction ships' crews fight on
  foot today and have no such behaviour. A mothership's deck is large.
  (2026-12-22: in stage 1 it is loaded and not stepped, question 3.)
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

## Stage 1: the first fight (design note, 2026-12-22)

Status: a design note, not built. The owner approved its ten
recommendations, 2026-12-22 (see "Decisions (owner, 2026-12-22)"). The
rest is the design session's, and the build's to settle. Code read on
`dev` at 6bd98d5. Names, texts and numbers are DRAFT.

**In one paragraph.** The player meets a ship and chooses Fight. Their own
ship comes into view, with a panel for the other. The Gunner goes to the
guns, the Engineer to what breaks, and the rest carry on. The player sets
what to aim at and when to stop. Hits open rooms, hurt people and break
stations on both ships. It ends when one side leaves, or when the other
ship can no longer run and is boarded, with the holes still in it.

"Whose" below says who settles a point: the owner's if a player would
notice it, otherwise the build's.

### 1. How a fight starts and where it is watched

- **Exists:** Contact, on arrival, with the clock stopped. Board already
  brings the ship that was met into view, and the other ship is already
  held beside it.
- **Missing:** a Fight answer, and a fight that goes on in time and is
  saved.
- **Recommended:** Contact gains **Fight**. The ship that was met comes
  into view and the clock starts again. The panel opens over the player's
  own deck and shows the other ship's hull, guns and engines, as well as
  the sensors can tell, and the player's own beside them. One fight at a
  time; other meetings wait in the queue they already have. The player may
  look elsewhere; the fight goes on, and its line stays in the alerts.
  A fight stops a fast forward and holds the ship's route.
- **Why:** it is decision 1 with the pieces Board already uses. It fits
  several ships, because a fight belongs to one ship and one place.
- **Out of sight:** cannot arise in this stage. The player starts every
  fight, and starting one brings the ship into view.
- **Alternative:** a screen of its own for fights. Clearer to read, but it
  hides the crew, which is what the fight is about.
- **Whose:** settled by decision 1; the panel's layout is the build's.

**With whom:** greys and human expeditions, met as they are today. Firing
on a neutral expedition turns it hostile (decision 7). A mothership is
question 9. A greyish run's own saucer has no tactical console and its
crew no such jobs, so Fight is not offered there in this stage.

### 2. What the player does

- **Exists:** orders, jobs, drafting, alerts. The owner, 2026-12-22, on
  another feature: "In general this is a very indirect control style
  game".
- **Recommended:** three standing choices on the panel, changed at any
  time, and no button that fires a shot:
  - **Aim at:** hull, guns or engines.
  - **Fire** or **hold fire.** Firing stops by itself once the other ship
    is crippled.
  - **Break off.**

  Everything else is the crew's: who mans what, loading, repair, getting
  out of a room with no air. The player can still give any order they can
  give today.
- **Why:** each choice is a decision about what the player wants from the
  fight (stop them hurting us, stop them leaving, end it), and none needs
  watching for the right moment.
- **Alternative:** an order for each gun: target and timing. More to do,
  and against the owner's words above.
- **Whose:** the owner's, question 2.

### 3. The Gunner and the guns

- **Exists:** post jobs with shifts and cover; the tactical console;
  blueprints for the guns and stores; crafting benches; machine parts and
  circuits.
- **Missing:** the job, the munitions item and its recipe, the guns in the
  build list, and any gun aboard any ship.

**The job.** A Gunner has two kinds of post. At the **tactical console**
one person fires every gun aboard. At **a gun** they fire that gun alone.
The second is needed because every bridge starts behind rubble (owner,
decision 22 of `ship_stations_plan.md`): without it a military ship could
not fire until it was dug out. It also gives clearing the bridge a reward.
A bridge officer covers the console at half speed, as at the other bridge
posts; nobody covers at a gun.

**Who takes it.** The player can set it at any time. By choice, people
take it only when a fight begins, at once, one for each gun that has
nobody, and give it back afterwards. Today people think about their job
once a day, which is too slow for a fight, so this needs a small change.
In a fight, a Gunner, an Engineer and a Pilot go to their posts whatever
their shift, and get up from their bunks.

**Nobody at it.** An unstaffed gun does not fire. This is not an exception
to "staffing is mostly a bonus": the same decision keeps a short essential
list that does nothing unstaffed, and that plan's design text puts the
guns on it. It also agrees with decision 3. But crews arrive asleep, so
**Fight** must be able to wake people: with nobody awake who can man a
gun, the popup offers to wake a gun crew first, one click from the Fight
choice and not a search through the pod list. Waking is instant today, and
needs a free place under the awake limit. The alternative was a gun the
ship's computer fires at half speed. Question 1.

**Munitions.** One item for all guns, as drawn. Made at the gun bench from
metal and machine parts. A gun uses what is aboard, one a shot. The rack
and the magazine are stores for them near the guns; the hold does without
them. Nobody carries shells in this stage. The military ship starts with
one autocannon, a rack and enough for two or three fights. Every other
ship builds its own. Question 7.

**Power.** No firing on auxiliary power (decision 4, as the design reads
it). The reactor's part waits for `materials_plan.md`.

**The three guns** as the art's draft has them: the autocannon is best
against hull, the beam lance against stations, the torpedo tube against
armour. The first piece needs only the autocannon.

### 4. What a hit does

- **Exists:** breach tiles that empty a room at once, people who leave it,
  Patch, wounds without an attacker, and conditions for the drive, shield
  and life support.
- **Missing:** a hull number, a condition for guns, damage below the
  floors that wear stops at, and anything that picks a room.

**Which room.** Aimed at guns or engines, half the hits land in a room
that has them. The rest, and all aimed at the hull, land in any room, a
large one more often. Hits always land (decision 5); sensors make the
share that goes where it was aimed larger, not the chance to hit. The spot
is a floor tile of the ship, not a room of the hull's map, so it also
works on claimed and launched ships.

**What it does there:**

| Effect | Recommended |
|---|---|
| Hull | Always lost, less what the make's armour takes off. |
| A hole | About one hit in three, one or two tiles, at the nearest outer wall. The rooms' doorways hold the rest, as built. |
| Stations in the room | The drive, shield, life support or a gun loses condition. A gun at nothing does not fire. The drive at nothing cannot jump, but still travels at regular speed. |
| People near it | A wound: mostly minor, sometimes serious, seldom grave. A hit alone does not kill. Being left without air can. |
| Sleepers | Safe. A hit in the pod room does all of the above, but opens no pod. |
| Fire | None in this stage. The art waits. |

- **Why no fire:** nothing in the game burns yet. Fire that spreads, uses
  air and is put out is a feature of its own, and holes already give the
  crew an emergency.
- **Life support** goes no lower than today's floor (stale air), until
  2b's "failing" is built. Its own damage then takes it lower.
- **For the build:** upkeep pulls wear back to its floor every 10 ticks,
  so damage must be a number of its own beside the wear.
- **Alternatives:** a hit can kill outright, or open a pod. Truer to a
  shot through a hull, but it kills people the player could do nothing
  about.
- **Whose:** the owner's, question 4. The shares and sizes are the
  build's, for play testing.

### 5. The drive, the shield and the Engineer

- **The drive** is what breaking off depends on. Damaged, it lowers the
  chance of getting away. A Pilot at the helm raises it; that gives the
  Pilot something in a fight, which they do not have today.
- **The shield** stops nothing (decision 5). A hit in its room wears it,
  and the harm comes at the next jump. Repair Shield mends it as today.
- **The Engineer** mends damage without being told, worst first: guns,
  drive, life support, shield. At no cost, as they mend the shield's wear
  today (`ship_stations_plan.md`, decision 18). Life support covers them.
- **The hull** does not mend by itself. A **Repair Hull** order restores
  some for metal, like Repair Shield, and can wait until after the fight.
- **Holes:** Patch is an order today. Recommended: the ship places the
  Patch order itself for a hole made in a fight, and the player can cancel
  it. Alternative: the player orders each. Question 5.

### 6. The other ship

- **Exists:** its deck, crew and hold, built once and kept.
- **Missing:** guns or a drive on that deck, a crew that works them, and
  any stepping of a deck with none of the player's people aboard.
- **Recommended:** the deck is built when the fight begins, exactly as
  boarding builds it, and is not stepped during it. The hits land on it
  for real: holes in its rooms, wounds and deaths among its crew. Its
  hull, guns and engines are numbers by class, kept on the ship. It fires
  slower with fewer of its crew able, and not at all with none. Boarding
  walks into that deck.
- **Why:** it keeps what decision 2 is for: one ship, seen now through
  sensors and later on foot, with the same harm. The owner, 2026-12-21:
  "Combat would later introduce the idea of shooting holes into those
  ships as well."
- **What it leaves out:** its crew at stations, repairing and patching.
  That half of decision 2 comes in stage 4. Today those crews have
  no jobs at all, and their hulls no stations.
- **Alternative:** all of decision 2 now: stations on five kinds of rival
  hull, jobs for their crews, and their deck stepped throughout. Better to
  board, but the player would hardly see it from the panel, and it may
  double the stage.
- **Whose:** the owner's, question 3, since it splits their decision.

**What they decide.** They fire while they can. A ship with its hull low
tries to leave, if its engines still work. Greys never surrender. A human
crew may, when boarded, by the roll that exists.

**Air on their ship.** One hole empties the whole hull. Greys do not mind.
A human crew wears the enviro outfit and lives, except a military crew,
which would be dead an hour after boarding begins. The owner left this
here: "keep the hangar doors, leave the crew suits for ship combat"
(2026-12-21). Recommended: a military crew changes into the enviro outfit
once its ship is holed. They live, and have lost their heavy armour, which
is a fair reward for the shooting. The hangar's blast doors stay.
Alternative: they stay in armour and suffocate, which makes one hole win
the fight. Question 6.

### 7. How it ends

| Ending | What it leaves |
|---|---|
| **The player breaks off** | As a good Evade: fuel, and a chance by the other's tier, the drive and the Pilot. Failing costs time under fire, and it can be tried again. The other ship goes on its way, damaged. |
| **They get away** | They go on their way with what was done to them. Met again, it is the same ship. |
| **They are crippled** (hull or engines at nothing) | Firing stops. The ship lies beside the player's. Board, claim, surrender and prisoners then work as built. If the player goes, it limps away. |
| **Their crew is dead** | The ship is taken, with no owner, as built today. |
| **The player's ship is crippled** (hull at nothing) | Its guns stop and it cannot jump until its hull is mended. The other ship has made its point and goes. |

- **Nothing is destroyed in this stage,** on either side. No wreck, no
  derelict.
- **The player's ship is never lost in it.** Losing one touches decisions
  4 and 7 of `multiple_ships_plan.md`: "A ship can be lost, and the run
  goes on" and "With no ship left, the run is a colony that must build
  one". The code has no way to remove a ship, and about a dozen places
  give up when there is none. That is a stage's work of its own.
- **What this stage must do for it:** keep hull damage as a number on the
  ship, and have one place where "hull at nothing" is decided, so that
  stage 3 changes the answer there and nothing else.
- **What it must not do:** remove a ship, or end a run because of one.
- **The cost of this:** in stage 1 the worst case is a wrecked ship,
  wounded people and perhaps some dead for want of air. Question 8.

**Board at Contact.** It is offered today at no cost, against a whole ship
and a full crew. A fight first makes boarding easier: fewer able crew, no
heavy armour, a ship that cannot leave. Recommended: leave Board as it is
now, and look again in stage 2, when a hostile ship fires at those who
come close.

### 8. What it leaves for the Captain's note

The owner's words on the Captain (2026-12-21) include handling
emergencies, "useful when multiple ships are involved", and that
"emergencies could trigger waking them". This stage only makes sure there
is something to hand over:

- Everything urgent in a fight (a hole, a station out, someone down, hull
  low, no munitions) is raised **in one place**, with its kind, its ship
  and whether it is over. The alerts and the ship's log read it from
  there.
- Nobody acts on it but the player and the jobs above.

For the Captain's note to settle: who acts when the player is not
watching, what may wake whom, and when to break off without asking. Stage
2 is where a ship out of sight can first be attacked, so that note is best
written before it, or with it.

### 9. Art

| Needed | State |
|---|---|
| Three guns, munitions rack, magazine, tactical console | drawn, all looks |
| Munitions item, Gunner's icon, eight panel icons | drawn |
| Hit, scorch, cracked plating, sparks | drawn (`ship_damage.png`) |
| Fire and smoke | drawn, not used in this stage |
| The fight panel | **not drawn.** Stand-in: the game's plain panel with the drawn icons |
| A gun firing, a hit landing | **not drawn.** Stand-in: the hit and spark tiles, shown briefly |
| Sounds: guns, a hit, an alarm | **missing.** Stand-ins: the sounds the game has |

The rack's and the magazine's descriptions both say "A ship's gun" and
need correcting.

### 10. What it would move

- **Save version 13 to 14,** for the fight, the hull, damage and guns. By
  the pieces below, 14 comes with the first piece; a later piece that adds
  saved fields moves it again.
- **Soaks:** none has a player's ship meeting a rival, so none should
  move. Two things could: a job added to the list that people choose from,
  and any new random draw in the daily step. The build keeps the job out
  of the choice on a ship with no guns, and draws the fight's rolls from
  its own seed. One soak, on the final commit of each piece.
- **UI tests** likely to change: those with the job buttons, Contact, the
  military hull and the build list. New ones for the fight.
- **Speed:** the other deck is loaded and not stepped, as a boarded deck
  is once left. The limit of three loaded worlds counts it.
- **The tutorial** meets nobody and needs no step. The Field Manual gains
  a page.

## Questions for the owner (stage 1)

**Answered** (2026-12-22): all ten as recommended. See "Decisions (owner,
2026-12-22)" for the answer and for what was added to question 1.

1. **What does a gun do with nobody at it?** *Recommended:* nothing. It
   needs a Gunner, and choosing Fight offers to wake one. It is what your
   earlier decisions say, and it makes the Gunner matter. *Alternative:*
   the ship's computer fires at half speed, so a sleeping ship can fight.
2. **Is this the right amount to do in a fight:** choose what to aim at,
   fire or hold, and break off, with the crew doing the rest?
   *Recommended:* yes. *Alternative:* orders for each gun.
3. **May the other ship's crew be simple in this stage?** You decided it
   is a real deck with its crew at their stations. *Recommended:* the real
   deck now, with real holes and hurt crew, and the crew working stations
   and repairing in a later stage. *Alternative:* all of it now, for a
   much larger first stage.
4. **How deadly is a hit on your own ship?** *Recommended:* it wounds and
   opens rooms, and people can die from lack of air, but no hit kills
   outright and sleepers are safe in their pods. No fire yet.
   *Alternative:* hits can kill, and can open a pod.
5. **Do people patch holes from a fight without being told?**
   *Recommended:* yes; the order appears by itself and you can cancel it.
   It uses 2 metal a hole. *Alternative:* you order each, as today.
6. **What happens to a military rival's crew when you hole their ship?**
   Their armour does not hold air. *Recommended:* they change into space
   suits and lose the heavy armour. *Alternative:* they suffocate, so one
   hole is enough to take a warship.
7. **Where do guns and munitions come from?** *Recommended:* the military
   ship starts with one gun and some munitions. Any other ship can build
   an autocannon with no research; the beam lance and the torpedo tube
   need research. Munitions are made from metal and machine parts.
   *Alternative:* every gun needs research, so only the military ship can
   fight early.
8. **Is it right that you cannot lose your ship yet?** *Recommended:* yes;
   at worst it is crippled and the enemy leaves. Losing it comes in stage
   3, with a run that goes on without one. *Alternative:* build losing
   first, so that fights are dangerous from the start.
9. **Can a grey mothership be fought in this stage?** *Recommended:* not
   yet; Evade and Board stay as they are. With no loss possible it would
   be too cheap a way to beat the greys. *Alternative:* yes, as a very
   strong ship.
10. **Is the new list of stages right?** The first fight; they open fire;
    losing; they work their ship and come aboard; more than one ship a
    side. *Recommended:* yes. *Alternative:* losing before they open fire.

## Proposed build of stage 1

Three pieces, each played and merged before the next.

1. **Guns, and something to shoot at.** The autocannon, rack and munitions
   can be built and made; the military ship starts armed; the Gunner's
   job and posts. The guns can be fired at **a ship with nobody aboard**
   lying at the same place (a derelict adrift, or a taken ship), with the
   first form of the panel. Holes and damage land in its rooms.
   *Play it:* arm a ship, set a Gunner, shoot a derelict, then go aboard
   and walk through the holes.
2. **The fight.** Fight at Contact, waking a gun crew, the other ship
   firing back. Hits on the player's ship, wounds, damage to stations, the
   Engineer's repairs, Patch by itself, Repair Hull. Ends by breaking off,
   by their getting away, or by either ship crippled; the crippled rival
   can be boarded as it was left.
   *Play it:* meet a grey scout and win; meet a warship and break off.
3. **Aiming, and the rest of the crew.** Aim at guns or engines, the beam
   lance and torpedo tube, armour by make, what Sensors and the Pilot add,
   the military crew's suits, the emergencies raised in one place, the
   Field Manual's page.
   *Play it:* take out a warship's engines, then board and claim it.

Piece 2 is the largest. If it proves too large, it splits at the repairs:
the fight first, with damage mended by order, then the Engineer's part.
Until piece 3, holed military crews are simply dressed in the outfit when
the player boards, if question 6 is answered so, so that piece 2 is never
won by one hole.

Shooting at an empty ship is worth keeping after piece 1 only as practice.
It costs munitions and spoils what could be salvaged, so it needs no other
rule.

## As built (stage 1, piece 1)

Built 2026-12-23 on `claude/ship-combat-note-cb772f`, on the owner's
"Build piece 1". Every line and number is DRAFT; the numbers are data:
`generation.json` `travel.stations.guns` (`campaign.GunsConfig`), and the
usual build, recipe, hull and vessel files. How the code goes is in
`docs/developer/the_ship.md`, "The ship's guns".

**What there is.**

- The **autocannon** (6 metal, 2 machine parts, 1 circuits, 40 ticks) and
  the **munitions rack** (3 metal, 12 ticks; 4 stacks of munitions, nothing
  else) in a new Build category aboard, Gunnery. **Munitions**, an item,
  made ten at a time at a gun bench from 3 metal and 1 machine parts. All
  three need the **Ship Gunnery** research ("Guns behind research", below).
- The **military ship** starts with one autocannon and a rack of 40
  munitions, in its armoury, which is behind rubble at the start, and
  knows Ship Gunnery. No other vessel has any of the three.
- The **Gunner**, a job with a day and a night shift. Posts: the tactical
  console, where one Gunner works every gun aboard, and any autocannon,
  where they work that one. The other bridge officers stand in at the
  console at half (slower fire), not at a gun. A gun with nobody at it does
  nothing (question 1 of the note). Nobody takes the job by choice: the
  player gives it, or the order to fire calls someone.
- **The panel**, its first form: the game's plain structure panel, opened
  by a click on a gun or the tactical console. It says what is alongside,
  its hull, hits and holes, each gun's state, who works them and the
  munitions aboard; its one button is Fire, or Hold fire.
- **Firing.** A worked gun fires every 100 ticks (one munition a shot, from
  anywhere aboard) and takes 8 off the target's hull of 100, so 13 shots
  bring it to nothing, where the guns stop. No misses: an empty ship adrift
  does not move. On auxiliary power the guns do nothing. An alert in the
  corner says the guns are firing, or why not.
- **What a hit does.** It lands on a tile of deck inside the hull, picked at
  random, so large rooms are hit more. A fixture there is destroyed with
  what it held and leaves Fallen Plating; bare deck is scorched. The helm
  is never destroyed, nor a door, so a ship shot to nothing can still be
  boarded and claimed. One hit in three opens one or two tiles of the
  nearest outer wall (about four such hits in the thirteen), never beside a
  door. The rooms behind lose their air as with any breach, and are
  patched as any breach is.

**Guns behind research.** The full test run found that munitions broke the
materials rule of 2026-12-05 (made parts in a cost only behind a research
tech, or for a basic bench or the ship's machinery): `TestPartsRule`. The
coordinator put three choices: (1) munitions in plain metal, (2) munitions
as a named exception, (3) munitions behind a research tech. The owner,
2026-12-23: "3 and put guns behind the same tech". It changes the part of
question 7's answer that let any other ship build an autocannon with no
research; the military ship starting armed, and the beam lance and the
torpedo tube needing research, stand.

- **Ship Gunnery** (`ship_gunnery`; name, numbers and place DRAFT): after
  Tactical Systems, itself after Combat Armor; 150 ticks of work, 10 metal
  and 4 crystal, intelligence 10, at a research lab. From nothing the three
  are 350 ticks, 20 metal and 6 crystal. It unlocks the autocannon, the
  munitions rack and making munitions. The tactical console stays free.
- The menus list the three locked, "requires Ship Gunnery". Firing a gun
  already aboard needs no research.
- **No director researches it:** the tech is `manual_only`, the mark the
  Shipbuilding techs have, which every settlement director passes over. No
  rival's own research list names it.
- **The military ship starts knowing it.** The owner, 2026-12-23, asked
  "Does the military ship start with Ship Gunnery?": "Yes, starts with
  it". Four of the five vessels start with techs, the military ship with
  Combat Armor and Tactical Systems too, and without this one it could not
  make a shell for the gun it carries.

**The call to the guns.** The order to fire calls one person at once,
whatever their job and hours, unless a Gunner on shift can already get to a
gun.

- *Who can be called:* someone grown and awake aboard who can walk to a gun
  or the console. Not the drafted, the badly hurt, anyone keeping to
  themselves, anyone where the player sent them until they are done, or
  anyone asleep, in a pod or in a bunk. Nobody is woken: that is piece 2's.
- *Who is picked:* a Gunner off shift first; then people who chose their
  own job before those the player gave one; then those on shift; then the
  most apt (Dexterity and the job's traits).
- *With nobody who can come,* the panel says "Nobody awake aboard can come
  to the guns.", the alert "GUNS - NOBODY AT THEM", and the order stands:
  somebody is looked for again every second or so and called when they can
  come.
- *When it ends* (Hold fire, no hull left, someone goes aboard, no
  munitions, no power) they go back to their own job and hours: to work, to
  their free time or to bed. Their own job and who set it are never
  changed, so nothing has to be put back. Work they put down for the call
  went back to the queue. With new munitions somebody is called again.
- One person is called, not one for each gun: without a console in reach
  they work one gun. A called person stays past their bedtime until the
  order ends or they are too tired to stand, when another is called.
- The call is not saved; after a load the guns call again.

**What can be shot at.** Only a ship with no owner and nobody aboard whose
deck the shooter is alongside: a derelict adrift, or a ship taken and left.
The order is refused, with the reason, for a crewed ship, one with the
player's people aboard, and one with anybody asleep in its pods. Someone
going aboard ends the firing.

**Kept from others.** The Gunner is open only where an autocannon stands,
and nobody ever takes it by choice; a call reaches only the crew of a ship
of the player's whose guns are ordered to fire. The two
buildables are `ship_only`, on no doctrine's list, and no director names
them or the recipe.

**Differences from the note.**

- The note has people take the job when a fight begins, one for each gun,
  and get up from their bunks. Here one is called, awake, and lends a hand
  without changing job.
- The magazine, torpedo rack, beam lance and torpedo tube stay unbuildable.

**Saved.** The order to fire, and on each ship its hits, holes and lost
hull. `CampaignVersion` is 14; a save of 13 is refused, as every other
version always is. A load now also puts the ship in view back alongside a
derelict adrift (before, it lay at the place alongside nothing until it
was sent there again).

**Checks.** `internal/game/ship_guns_test.go`; vmtest `ship_guns`, `ship_gunnery` (locked and open).

**Art still wanted.** The fight panel; a gun firing and a hit landing (the
sparks of `ship_damage.png` stand in for the first); gun, hit and alarm
sounds (the rifle shot stands in for the gun); wreckage of a fixture
(Fallen Plating stands in).

**The owner's answers (2026-12-23).** Asked by the coordinator "Is piece 1
right as built, with question 5 changed so the order to fire calls a Gunner
at once?", the owner answered: "Yes, with that change". Questions 1 to 4
stand as built: the owner's approval of the recommendations, not the
owner's own wording.

1. *Where may a gun stand?* Anywhere aboard (not only against the outer
   wall).
2. *What does a hit destroy?* Any fixture but the helm, with what it held.
3. *May a derelict with sleepers be shot at?* No, and the refusal says so,
   which tells the player there are sleepers before anyone goes aboard.
4. *What of a holed ship that is then claimed?* Its holes can be patched,
   but its lost hull stays lost until piece 2 brings Repair Hull.
5. *When does somebody come to the guns?* Changed: the order to fire calls
   somebody at once. Built first as an ordinary post job, on shift only
   and up to a day before anyone chose it. See "The call to the guns".

## Open question for piece 2 (2026-12-23)

Not decided; for the owner when piece 2 is designed.

**Is the ship being fired at seen, and how much of it?** After watching
piece 1 the owner asked, 2026-12-23: "Is it possible to see the ship being
fired at?" It is not, as built: a deck is on screen only with one of the
player's people aboard, and Fire is refused then, so the hits are seen only
after boarding. Offered a note of it for piece 2, the owner answered: "Note
for piece 2".

- *The coordinator's proposal, not the owner's:* a small plan of the
  target's deck in the fight panel, with each hit marked as it lands, and
  how much of the deck is shown depending on the Sensors officer (decision
  8 of 2026-12-02: the other ship is seen only through sensors).
- *The owner's to decide:* how much is shown, and whether it depends on
  Sensors.
