# Ship combat plan

Status: stage 1, piece 1 (guns, and something to shoot at) built and
approved 2026-12-23, see "As built (stage 1, piece 1)", and merged on `dev`
(49c3a4f). Piece 2 has a build note, its seven recommendations approved by
the owner 2026-12-23, see "Piece 2: the fight (build note)"; its part 2a
(the fight) is built, approved and merged on `dev` 2026-12-23 (2f53462), see "As built
(stage 1, piece 2a)"; part 2b (what breaks aboard) is built, approved
and merged on `dev` 2026-12-23 (9bd58fc), see "As built (stage 1, piece 2b)".
Piece 3 has a build note, its questions answered 2026-12-23, see "Piece 3:
aiming and the rest of the crew (build note)"; part 3a (aiming
and who comes) is built, approved and merged on `dev` 2026-12-23 (4efb24b), see
"As built (stage 1, piece 3a)"; part 3b (the other guns, armour, suits,
emergencies, the manual) is built, approved and merged on `dev` 2026-12-23
(7fb255f), see "As built (stage 1, piece 3b)". What stage 1 comes to is under
"Stage 1 as built". Stage 3 (losing) has a design note, decided
2026-12-27, see "Stage 3: losing (design note, 2026-12-27)"; its piece 1 (a
run that goes on with no ship) is built, approved and merged on `dev`
(f9b75aa), see "As built (stage 3, piece 1)"; its piece 2 (finishing a ship,
and the wreck) is built, approved and merged on `dev` (05d7ecc), see "As built
(stage 3, piece 2)"; its piece 3 (losing yours) is built, approved and merged on `dev`
2026-12-31 (7522bdb), see "As built (stage 3, piece 3)". Stage 2 (they open
fire) has a design note, decided 2027-01-01, not built, see "Stage 2: they
open fire (design note, 2026-12-31)". The rest a plan. Written 2026-12-02 against dev at 45ea2d4. Brought up to date 2026-12-22 against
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
   them, and a ship out of sight calls the player. (Design note
   2026-12-31, decided 2027-01-01, not built.)
3. **Losing.** Ships destroyed, wrecks to salvage, the player's ship lost,
   and a run that goes on with none. (Built before stage 2, in
   three pieces, the last merged 2026-12-31, 7522bdb.)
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
   Sensors operator. The deck itself is seen on boarding. (Changed
   2026-12-23: a plan of the deck is shown in the panel, see "Questions for
   the owner (piece 2)", question 5. The rest stands.)
   (The owner, 2026-12-23, shown the panel as built and asked by the
   coordinator "Should the deck plan stay visible with nobody at the
   sensors, or appear only once someone is there?": "Keep it visible". So
   the outline and the holes show with nobody at the sensors.)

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
| 8. Seen only through sensors | **Holds, partly built:** the sensor console already sets how much is known at Contact. (2026-12-23: changed for the deck plan, see the notes on decision 8 above.) |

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
| A gun firing, a hit landing | drawn and wired 2026-12-23 (below); the beam lance and the torpedo tube firing: wired with piece 3b |
| Wreckage of a fixture | drawn and wired 2026-12-23 (below); the loose debris: drawn, not wired |
| Icons: the fight's alert, Repair Hull | Repair Hull drawn and wired 2026-12-23; the alert's wired with piece 3b |
| Sounds: guns, a hit, an alarm | **missing.** Stand-ins: the sounds the game has |

The rack's and the magazine's descriptions both say "A ship's gun" and
need correcting.

**Drawn 2026-12-23** (art only; generator `scripts/art/ship_combat2.py`).
`assets/structures/ship_damage.png` grew from 256x64 to 256x128; its first
two rows are unchanged. 32x32 cells:

| Row | Cells |
|---|---|
| y = 64, flat, to draw over the gun's own tile, two frames each | autocannon firing (0, 64), (32, 64); beam lance firing (64, 64), (96, 64); torpedo tube firing (128, 64), (160, 64) |
| y = 64, flat, over the tile hit | blast 1 (192, 64), blast 2 (224, 64); then the "hit (glowing)" and "hit (cold)" cells of row 0 |
| y = 96, wreckage of a fixture, standing | wrecked console (0, 96), wrecked machine (32, 96), wrecked rack (64, 96) |
| y = 96, flat | loose debris (96, 96) |

The firing frames are fitted to each gun's sprite (the autocannon's two
muzzles in turn, the lance's emitter and coils, the tube's bore with the
cradle left empty), so each is drawn at the gun's own position, over it.

Icons, 16x16 on `assets/interface/icons.png`: under fire, for the fight's
alert, at (160, 80); Repair Hull at (176, 80).

Still not drawn: the fight panel (it is text and the deck plan today; it
needs a say on what it should show before art), and the sounds.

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

**Art still wanted** (firing, hits and wreckage since drawn and wired, section 9). The fight panel; a gun firing and a hit landing (the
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

## Piece 2: the fight (build note)

Status: a build note, 2026-12-23. The owner approved its seven
recommendations the same day (see "Questions for the owner (piece 2)").
Nothing here is built. Code read on `dev` at 49c3a4f. It adds to "Stage 1: the
first fight" and does not repeat it: only what the code says now, what is
missing, and where that note was wrong or vague. The recommendations are
the build session's. Names, texts and numbers are DRAFT. Figures marked
*measured* come from a throwaway test, since deleted, on a few seeds: good
for sizes, not for balance.

### What the code says that changes the plan

1. **One hole can kill half the crew, or most of it** (*measured*). The
   colony ship, six people awake in the start room, one hole in its wall:
   three dead, on a new ship whose doorways are still blocked by rubble.
   With 12 awake on another run, ten died. Someone without air dies in about
   800 ticks. The patch took 640 to 750 ticks, and then the room refills for
   up to 750 more, so the patch comes too late. Dug-out doorways did not
   settle it: two of six still died and the hole stayed open (cause not
   traced; the build must). On the military and science ships nobody was in
   the holed room and nobody died.
   **With everyone in the enviro outfit first, nobody died** on any of the
   three, and the patch was quicker (510 to 570 ticks). The outfits are
   there: 24 pieces in the locker for six people. Nothing puts them on
   unasked: the "emergency suit-up" is `ship_stations_plan.md` 2b build
   stage 3, not built. Question 1.
2. **Piece 1's rate of fire is too fast for a fight.** A shot every 100
   ticks takes a hull from full to nothing in 1,300 ticks, 22 seconds at
   normal speed. That is less than two patches: nobody could mend anything
   or decide anything. Question 2.
3. **A new military ship cannot fight at once** (*measured*). Its gun is in
   the armoury, behind rubble: four people awake with nothing ordered never
   reached it in 20,000 ticks. Waking a gun crew does not help until it is
   dug out. The popup must say so, not offer a wake that does nothing.
4. **Only a Labourer patches.** "People patch holes" is true only if someone
   awake has that job. A lone woken Gunner does not leave the gun to patch.
5. **"A military rival's crew" is one person.** The warship carries one
   marine torso, so one of its crew lacks a whole outfit (*measured*: the
   others were safe without air). One hole never wins that fight, as the
   stage 1 note feared; it would kill one of them. The approved answer 6
   still holds, and is small.
6. **Greys take no wounds.** Only the colonist body does (`data/wounds.json`,
   `bodies`). A grey caught by a hit loses health, 12 in all, and can die.
7. **The other deck's crew stand still in a fight.** The deck is not stepped,
   so nobody aboard walks, flees or loses air until the player boards. The
   air map itself is kept: holes empty rooms at once.
8. **Evading twice in a day gives the same answer.** The roll comes from the
   campaign, the fleet and the day. Trying again to break off needs the try
   counted in.

### What piece 2 builds

| Point | After piece 1 | Missing | Wrong or vague in the stage 1 note |
|---|---|---|---|
| **Fight at Contact** | Evade, Board, Parley; the deck built and held beside the ship by Board | The button; an answer that builds the deck without going aboard; turning a neutral expedition hostile (`SetStance` exists) | Not offered with no gun, no munitions, no power, no way to a gun, or against a mothership: shown shut, with the reason |
| **Waking a gun crew** | Waking is instant, into the start room, under the awake limit; the call to the guns takes only someone already awake and out of bed | Picking sleepers; getting people up from bunks | Who wakes besides the Gunner (question 3) |
| **The fight itself** | An order to fire, saved on the ship; the target must have no owner and nobody aboard | A saved fight: the two ships, who fires, tries to break off, how it ended. It ends a fast forward and stops the ship leaving or changing what it lies beside | A route already stops at a meeting |
| **They fire back** | Nothing | See "What a rival needs" | |
| **Hits on the player's ship** | `strike` picks a tile, opens the outer wall, counts hull and hits; it reads any ship | A version for the player's ship: no fixture is wrecked, people near are wounded, sleepers are safe | What becomes of a bed or a locker in the room (question 4) |
| **Wounds** | `wounds.Inflict` needs no attacker | Who is near: within one tile of the hit | On their deck a death must be marked and counted at once: today it is counted once a day |
| **Damage to stations** | The drive, life support and the shield have a condition; a gun has none | Damage beside the wear for each, and a condition for guns | |
| **The Engineer's repairs** | Mends by the day: 3 points of drive, 5 of shield | A rate for a fight: at today's a whole fight mends about a point. Guns: the Engineer's posts are all in the engine room | The Engineer mends from the engine room, guns too. Walking to what is broken is new work for piece 3, if wanted |
| **Patch by itself** | The Patch order, its suits, its 2 metal | Placing it for each hole; remembering a cancelled one, so it is not placed again | Point 4 above |
| **Repair Hull** | Lost hull stays lost, a claimed ship's too | The order: metal and a Labourer's work, for any ship of the player's | Where it is ordered: a claimed ship may have no gun or console to click. The guns' panel, and the ship's row on the Star Map's Ships tab |
| **Breaking off, and their leaving** | Evade's fuel and chance; leaving a deck lets its ship go on, damaged | A try that costs time under fire | Met at a gate or in empty space, leaving the deck would build a world where there is none; the ship must go back to lying at the place. Board looks to have this fault today (from the code and a contrived test, not from play) |
| **Crippled, then boarded** | Boarding, claiming, surrender and prisoners work on the deck as it is | Holding the ship there after the fight | "Hull or engines at nothing": engines wait for aiming (piece 3), so in piece 2 only the hull cripples |
| **The suits of a holed military crew** | Point 5 above | Dressed when the player boards a holed ship, the armour left aboard | |

Two things follow from what is built, and are not questions:

- Their hold is in a locker, and a hit can destroy a fixture with what it
  holds (the owner's approved answer of 2026-12-23 for empty ships). So a
  long fight can cost the loot (*measured*: a small ship lost one of its two
  lockers in 13 hits).
- A rival that gets away keeps its lost hull and its holes. Nothing mends
  them until stage 4. Its lost crew may be made up, as today.

### What a rival needs to fire back

**Recommended:** numbers by class, in data, and nothing on its deck. Each
class has a hull, a number of guns, a time between shots and the hull a hit
takes. It fires slower with fewer of its crew able, by the share still
standing, and not at all with none. It does not run out of munitions.

A first set, for play testing (the player's hull is 100, a hit takes 8):

| Class | Hull | Guns |
|---|---|---|
| Scout, science vessel, grey scout | 60 | 1, at half the rate |
| Freighter, colony ship, grey freighter | 100 | 1 |
| Warship, grey warship | 140 | 2 |

By these, one autocannon beats a scout and loses to a warship, which is the
plan's "meet a grey scout and win; meet a warship and break off".

**Why:** it is answer 3 as approved: a real deck, real holes, hurt crew, and
hurting the crew slows their fire. **What it leaves out:** no gun to see or
wreck when boarding, and none to loot. **Alternative:** put a gun on each of
their decks and stand someone at it. Closer to what is found on boarding, but
nobody works it until stage 4.

### How it fits the approved answers

- **1, a gun unstaffed does nothing:** as built. Fight wakes a crew in the
  same click when nobody awake can man a gun ("Wake a gun crew and fight").
- **2, what the player chooses:** Fire or Hold, and Break off. **Aim is not
  shown in piece 2:** every shot is at the hull and lands anywhere.
- **3, a simple crew on a real deck:** above.
- **4, hits on the player's ship:** wounds, never a kill by the hit itself;
  no fire; a pod keeps its sleeper, though one in a room without air cannot
  be opened until the room has air, as today.
- **5, patching unasked:** the order appears by itself and can be cancelled.
- **6, a military crew when holed:** dressed when the player boards.
- **8, the player's ship cannot be lost:** at no hull its guns stop, it
  cannot jump until some hull is mended, and the enemy leaves. One place in
  the code decides it, for stage 3 to change.
- **9, no grey mothership:** Fight is not offered.

### Seeing the ship being fired at

**With no new art** the panel can already say it in words: hull, hits, holes,
crew. A **plan of the deck** needs none either: the game's map draws a level
in flat colours, one square a tile. The largest rival hull that can be fought
is 31 by 17 tiles, so at 8 pixels a tile it fits the panel.

**What it takes:** one new kind of row in the panel, a drawing of its own
(the map's leaves unexplored tiles black, and nobody has been aboard), and
the place of each hit. Small beside the rest of the piece.

**With decision 8 of 2026-12-02.** That decision has the panel show the hull
and which systems are up, better with a good Sensors operator, and "The deck
itself is seen on boarding". A deck plan goes past that last sentence, so it
is the owner's to change. **Recommended:** show it by steps, so sensors still
decide how much:

| At the sensor console | Shown |
|---|---|
| Nobody | The hull's outline, with holes marked as they open |
| Another bridge officer | Rooms too, and each hit where it landed |
| A Sensors officer | The crew too, as dots, and which rooms have no air |

The first step matters most: the console is on the bridge, which starts
behind rubble, so many first fights have nobody at it. **Alternative:** words
only, which keeps decision 8 as it stands. Question 5.

### The cut

**Recommended: split it in two, by what a hit breaks,** not by who mends.

- **2a, the fight.** Fight at Contact, the gun crew, the outfits, firing
  back, hull, holes and wounds on both ships, Patch by itself, Repair Hull,
  the deck plan, and every ending.
  *Play it:* meet a grey scout and win, then board it through the holes;
  meet a warship and break off.
- **2b, what breaks aboard.** Damage to the drive, the shield, life support
  and the guns; the Engineer mending in a fight; a damaged drive making it
  harder to get away.
  *Play it:* have the only gun knocked out and wait for the Engineer.

The stage 1 note would split at the repairs: all the damage first, mended by
order, then the Engineer. That needs a repair order for each station, thrown
away one step later. Cut this way, everything 2a breaks can be mended in 2a.
**Alternative:** one piece. The fight then arrives whole, but it is a long
branch, and the pace and danger of 2a are what most need playing first.
Question 6.

### 2b: added scope (2026-12-23)

Asked by the coordinator "Do you want the warning on Fight against a
neutral, and the two small faults, added to 2b's scope?", the owner
answered: "Add to 2b". That is the owner's approval of the coordinator's
proposal; the wording is the coordinator's. Built with 2b. 2b also takes:

1. **A warning at Contact** when Fight is chosen against a neutral ship:
   one line saying that faction turns hostile for good (wording DRAFT).
   *The build session's note:* a rival in the player's own group is neutral
   too and never turns, so the line would be untrue of it.
2. **The fault that colonists on a world already loaded** keep treating that
   faction as neutral after a fight, until the game is reloaded.
3. **The fault that Legends gives a fight's cause** as "took the colonists'
   landing as a threat".

What is behind each is under "Open: the coordinator's observations (piece
2a, 2026-12-23)".

### What it would move

- **Save version:** 14 to 15 with 2a (the fight, cancelled patches), 16 with
  2b (damage and the guns' condition).
- **Soaks:** only a player's ship travelling meets anyone, and the only trip
  a soak makes is to the place it starts at, so none should move. But getting people up from bunks and dressing
  them touches `internal/workerai`, which every colony uses, so by the table
  in `CLAUDE.md` all the quick soaks run, once, on each part's final commit.
- **What keeps it still elsewhere:** nothing runs without a saved fight. Its
  rolls come from its own seed, as piece 1's do. The calls to posts and
  outfits name one ship of the player's. A test steps a colony, a ship with
  no fight and a rival's camp, and checks that nobody is called or dressed
  and no shared roll is drawn. The factions' daily step is not touched, but
  a rival's crew lost in a fight does change its numbers, as boarding does.
- **Screens:** Contact, the guns' panel and the Ships tab; new vmtest scripts
  for a win, for breaking off, and for a ship with nobody awake.

### Questions for the owner (piece 2)

**Answered** (2026-12-23). Asked by the build session "Do you approve the
seven recommendations for piece 2?", the owner answered: "Approve all
seven". This is the owner's approval of the recommendations; the wording of
each is the build session's, not the owner's. By it:

- Everyone awake puts on the outfit when a fight starts, unasked: an
  exception to outfits being worn only by order (question 1).
- The last sentence of decision 8 of 2026-12-02, "The deck itself is seen on
  boarding", is changed: a plan of the deck is shown in the panel during a
  fight, how much of it depending on the sensors (question 5).
- Piece 2 is built in two parts, 2a and then 2b, as "The cut" has them
  (question 6).

The questions as they were put:

1. **Do people put on their enviro outfits when a fight starts?**
   *Recommended:* yes, everyone awake, without being told, and they stow them
   again after. Without it one hole in a crowded room can kill half the crew
   before it is patched. It bends the rule that outfits are worn only by
   order. *Alternative:* you order it yourself, and forgetting is deadly.
2. **How long should a fight last?** *Recommended:* about a minute at normal
   speed to bring down an equal ship, by slowing the autocannon to a third
   of its rate now. Patching can then just keep up with the holes.
   *Alternative:* keep today's rate: over in about 20 seconds, before anyone
   can mend anything.
3. **Who does the one click wake?** *Recommended:* two people, a Gunner and
   someone to patch, the best suited asleep. They stay up afterwards until
   you send them back to their pods. *Alternative:* only the Gunner, and
   nobody mends a hole until you wake more.
4. **What does a hit do to the rest of a room on your ship** (beds, lockers,
   the algae vat)? *Recommended:* it scorches the floor and destroys
   nothing. On other ships a hit still wrecks what it lands on.
   *Alternative:* the same on yours, so you can lose a locker with all it
   holds.
5. **Do you see the ship you are firing at?** *Recommended:* yes, as a small
   plan of its deck in the panel with the holes marked, and more of it with
   someone at the sensors. This changes your earlier decision that the deck
   is seen only on boarding. *Alternative:* words only.
6. **Is it built in two parts?** *Recommended:* yes: first the fight, with
   hull, holes and wounds; then damage to the drive, guns and life support,
   with the Engineer mending. *Alternative:* all at once.
7. **Can you send people aboard in the middle of a fight?** *Recommended:*
   no, only once the other ship is crippled or its crew dead. Board at
   Contact stays as it is, for those who would rather not shoot.
   *Alternative:* yes, at any time, and both ships hold their fire while your
   people are aboard.

## As built (stage 1, piece 2a)

Built 2026-12-23 on `claude/ship-combat-piece2-605a33`: the fight, without
what breaks aboard (2b) or aiming (piece 3). Every number and line is DRAFT;
the numbers are `generation.json` `travel.stations.guns`, `rivals` and
`fight`.

**How it plays.** Contact has a fourth answer, Fight. With nobody up it
reads "Wake a crew and fight" and names the two it would wake: one for the
guns, one to patch. Shut, it says why; the military ship's is "no way to a
gun: it is behind rubble, dig it out first". The ship that met her comes
into view with the guns' panel open. Everyone awake gets up and puts the
enviro outfit on, one is called to the guns and one to patch. The player
fires or holds, and may try to break off. Each hole gets one Patch order as
it opens; one the player cancels stays cancelled. Afterwards the holes are
patched, those called go back to their own work and the outfits are stowed.

**Their side** is numbers by class: hull, guns, the ticks a gun takes to
load with the whole crew able (slower as they are hurt), hull a hit. Their
guns begin to load 500 ticks in, about what the player's crew need to reach
theirs. Without that an equal fight was lost by one or two shots each time.

| Class | Hull | Guns | Loads in | A hit |
| --- | --- | --- | --- | --- |
| scout | 60 | 1 | 600 | 8 |
| freighter, colony ship | 100 | 1 | 300 | 8 |
| warship | 140 | 2 | 300 | 8 |

The autocannon loads in 300 (it was 100).

**A hit on the player's ship** takes 8 hull, scorches bare floor, wounds
whoever is within a tile (70, 25 and 5 in 100 minor, serious, grave) and
one time in three opens the hull. It destroys nothing, and reaches nobody
in a pod. Hull opens only beside deck somebody could stand on once the
doorways' rubble is dug out: holes in the airlock chamber, or in a strip
behind the pods, could never have been patched.

**Endings.**

- *Broke off*: evading's fuel (what there is of it) and 300 ticks under
  fire, with evading's chance of being caught; try again as often as liked.
- *They left*: at a quarter of her hull or less she tries every 600 ticks,
  one chance in four.
- *Crippled*: no hull left, or nobody able. She stays alongside, over a
  load too, to be boarded as she was left. Her crew, if she is holed, meet
  the party in whole outfits, what armour that displaces left aboard. Going
  elsewhere lets her go.
- *Taken*: nobody of hers is left alive.
- *Beaten*: no hull left on the player's ship. She is never lost. The guns
  are still, the other ship goes, and she cannot travel until some hull is
  mended (`WorldManager.beaten`, `stayReason`: the one place).

**Repair Hull**, from the guns' panel or the Ships tab: a Labourer, 5 metal
and the build's time for 10 hull, one after another until the hull is whole
or the order is taken back. Not during a fight. A claimed ship's too. It
cleans the scorches as it goes, and gets a ship with no hull and no metal
moving again ("The owner's answers").

**Seeing her.** The panel draws her deck from above in flat colours, 8
pixels a tile. Nobody at the sensors: outline and holes. Another bridge
officer: rooms and where hits landed. A Sensors officer: her crew, and
rooms without air.

**How long, and who is hurt** (`LP_FIGHTS=scout,transport,military go test
-run TestFightTable -v ./internal/game`: seeds 12 to 21 but two whose rival
had gone, one gun, doorways clear, no player orders; once with 6 awake and
once with 12):

| Against | Ticks | How it ended (16 each) | Hurt in a fight | Dead |
| --- | --- | --- | --- | --- |
| scout | 2,740 to 3,070 | crippled 16 | 0 to 3 | 0 |
| freighter | 3,970 to 4,400 | crippled 6, she left 6, beaten 4 | 0 to 6 | 0 |
| warship | 2,450 | beaten 16 | 0 to 6 | 0 |

Every hole was patched within 6,000 ticks of the end. With the doorways
still full of rubble, holes behind it stay open until someone digs, and the
crew stow their outfits after 4,500 ticks regardless. A colony ship has the
freighter's numbers.

**Kept out of everything else.** `stepFight` returns at once without a
saved `Campaign.Fight` for that ship. Nobody is called, dressed or woken
anywhere else; every roll is from a source of its own. Looking at the popup
changes nothing. `TestNoFightNothingHappens` runs 3,000 ticks after a
Parley. `hull_repair` is hidden, and no director names it. Two changes are
felt outside a fight: the slower autocannon, against derelicts too, and
(452dad5) how people leave and patch a holed room.

**Found on the way.**

- *Deaths in a holed room* (452dad5): someone pushed back in could never
  swap out again, a swap over the doorway put people back into the vacuum,
  and one cut off from the suits kept putting the Patch off for everyone.
  Colony ship, six awake, 20 runs: 39 deaths before and 10 rooms never
  patched; after, none and all.
- *Leaving a deck in empty space* (8607db4) built a world there, on `dev`
  too.
- Someone of hers shot down was taken prisoner with nobody of the player's
  aboard. Not until someone is.
- Routes are rationed to ten a frame, so an order to fire given in a busy
  one could find "nobody" and wait 600 ticks. Fight starts with a fresh
  ration, and its popup walks the deck instead.

**Differences from the build note.** `ready_ticks` is new. A hole opens
only where it can be patched.

**Saved.** `Campaign.Fight`, `Ship.HullMax` and `HitAt`,
`LifeComponent.FightSuit`. `CampaignVersion` is 15; a save of 14 is refused.

**Checks.** `ship_fight_test.go`, `hull_repair_test.go`; vmtest `ship_fight` (Fight shut, waking,
crippling, Repair Hull, boarding) and `ship_fight_lost` (caught, broke off,
beaten). "They left" has been seen only in the fights of the table above;
"taken" has not been reached at all. The full set, run by the coordinator on
dfe0820, 2026-12-23: `make test` passes (793 game tests, 183 campaign),
`make vmtest-all` 110 of 110, `make vmtest-check` ok, and all eight of
`make soak` pass with every row as in the baseline (8de033e).

**Art still wanted** (both icons since drawn, section 9). As piece 1, and an icon each for the fight's alert
and Repair Hull. The deck plan needs none.

### The owner's answers (piece 2a, 2026-12-23)

Asked by the coordinator "Is 2a right as built, with which answers to the
three questions?", the owner answered: "Yes with recommendations". That is
the owner's approval of the recommendations; their wording is the build
session's.

1. *May a warship beat a ship with one gun every time?* Yes, as built: she
   is the one to break off from, and a second gun or 2b's shield is the
   answer to her.
2. *A beaten ship with no metal, in empty space, cannot leave.* Repair
   Hull's last order mends slowly without metal when none is aboard. Built:
   `hull_repair_bare` in `build.json`, 600 of work against 60, for the same
   10 hull. Only with no hull left, so once: then she can travel, and the
   rest takes metal. *The build's reading:* "none" is less than one order
   takes (5), or 4 metal would strand her as surely as none. Metal counts
   stored, carried, loose on the deck or already brought to the order; the
   order changes kind within 10 ticks as metal comes or goes, so nothing is
   mended free with metal aboard.
3. *A hit's scorch stays on the player's floor for good.* A Labourer cleans
   them as part of Repair Hull. Built: each order cleans its share, in step
   with the hull it mends, and a whole hull has none.

Found building these: taking back a Repair Hull order lost the metal
already brought to it. It is left on the deck now.

### Open: the coordinator's observations (piece 2a, 2026-12-23)

Nothing was changed for them in 2a. The first is partly answered, the
second is open.

1. (Partly answered 2026-12-23: a warning, and the two gaps below mended,
   are built in 2b, see "2b: added scope". What attacking a neutral should cost
   beyond turning that faction hostile still waits on civilizations.)
   **Fight is offered against a neutral ship,** one that would let the
   player pass. What it does today, from the code:
   - *That faction* turns hostile as the fight begins
     (`Campaign.SetStance`), for good: nothing in play turns a faction
     neutral again. Its ships no longer offer Parley, and its people on a
     world are hostile when the world is next built or loaded. Only the
     rival human expeditions start neutral, so only they are concerned.
   - *A rival in the player's own group* never turns: it can be fired on
     and stays neutral.
   - *Nobody else* minds. No other faction, that one's own group included,
     changes how it treats the player.
   - *Two gaps.* Colonists on a world already loaded go on treating that
     faction's people as neutral until the game is loaded again
     (`SetFactionHostile` is called for a landing, not for a fight). And
     Legends tells it as "took the colonists' landing as a threat", which
     was written for a landing.
   - Boarding a neutral ship, by contrast, changes no stance at all, as
     before this piece.
   The plan ties consequences to civilizations; what attacking a neutral
   should cost is the owner's.
2. **The slower autocannon** (300 ticks, was 100) is also the one that
   fires on an empty ship, so piece 1's derelict takes three times as long
   to shoot to nothing: about 3,900 ticks, or 65 seconds.

## As built (stage 1, piece 2b)

Built 2026-12-23 on `claude/ship-combat-piece2-605a33`, after the owner's
"Merged, start 2b": what breaks aboard, who mends it, and the three
additions of "2b: added scope". Every number and line is DRAFT; the numbers
are in `generation.json` `travel.stations.guns.fight`.

**What a hit damages.** Besides what 2a gives it, a hit damages one of the
stations in the room it lands in, if there are any. The damage is a number
beside the ordinary wear, so wear and its upkeep are as they were.

| Station | A hit takes | What it means |
| --- | --- | --- |
| A gun | 60 of 100 | Below 50 it is knocked out: it does not fire until mended to 50 |
| The drive | 40 | Breaking off fails more often: up to 0.4 more at nothing, 0.9 at the most. At nothing no FTL hop; regular speed still goes |
| Life support | 25 | Stale air below its mark, as when worn: a mood, and patched rooms refill slower. Never below its floor of 50 |
| The transit shield | 25 | Nothing in the fight. The harm comes at the next hop, which can now find it failing |

**Who mends it.** Unasked and at no cost, from the Engineer's posts: 6
points in 100 ticks. First a gun that is out (the one someone is at; one
nobody can come to waits), then the drive, then life support, then the
shield and what is left of the guns. Life support is mended at its own unit:
by whoever has that job, or by the Engineer going over to stand in for half,
which is the cover rule they have already. If nobody with either job can
come, someone awake is called to it as to the guns. With only two awake, the
one standing by to patch mends too, and goes back to patching when a hole
they can reach opens: air comes first. The call lasts through the clearing
up (4,500 ticks at most); what is left waits for an Engineer, at the same
pace. The player has no order for any of it.

**The rival's guns and engines** cannot be knocked out in this part. Her
fire already slows as her crew are hurt, and with no aiming a gun of hers
lost would be luck the player had no hand in. Question 1.

**A neutral ship.** Contact says "Fight them and they are hostile to you for
good." It does not for one already hostile, for a rival in the player's own
group (which never turns), or with Fight shut. Everyone on a loaded world
knows at once. Legends has a line of its own for it.

**How fights go now** (`TestFightTable`, as in 2a: seeds 12 to 21 but two,
one gun, doorways clear, no player orders, 6 and 12 awake; 16 fights each):

| Against | Ticks | Ended | Hurt | Dead | Guns hit | Drive | Life support | Shield |
| --- | --- | --- | --- | --- | --- | --- | --- | --- |
| scout | 2,740 to 4,930 | crippled 16 | 0 to 3 | 0 | 6 | 2 | 2 | 10 |
| freighter | 4,030 to 4,400 | beaten 8, she left 6, crippled 2 | 0 to 7 | 0 | 20 | 8 | 12 | 22 |
| warship | 2,450 | beaten 16 | 0 to 7 | 0 | 20 | 12 | 10 | 22 |

The station columns are hits over all 16. About one hit in three damages something.
The only gun was out for 170 to 320 ticks in most fights that lost it, and
1,200 to 2,000 in one seed whose gun was hit three or four times. All damage
was mended and every hole patched within 6,000 ticks of the end. An equal
fight has turned against the player: in 2a it was crippled 6, she left 6,
beaten 4. Question 2.

**Kept out of everything else.** Only a hit in a fight makes damage, and
with none nothing here acts. `TestDamageLeavesWearAlone` runs the drive's
and life support's wear with damage and without, to the same figure, and
2,000 ticks of a ship at rest with nobody called. The hostility and Legends
changes act only when a fight turns someone.

**Saved.** `Ship.DriveHurt`, `AirHurt`, `ShieldHurt`, `GunHurt`.
`CampaignVersion` is 16; a save of 15 is refused.

**Checks.** `station_damage_test.go`, `fight_neutral_test.go`; vmtest
`ship_fight_damage` (the warning, guns knocked out, the mending), and
`ship_fight`, `ship_fight_lost`, `ship_guns`, `rival_expedition` again.

**Art still wanted.** A gun knocked out, and a damaged drive and life support
unit. Today only the shield looks worn.

### The owner's answers (piece 2b, 2026-12-23)

Asked by the coordinator "Is 2b right as built, and which answers do you want
on the four questions?", the owner answered: "Take the reccomendations for
the combat thread. I also committed art for the plans to dev." The
coordinator reads "the recommendations" as this build's, below; the
coordinator had suggested the alternatives on questions 2 and 4, and those
are not taken. That is the owner's approval of the recommendations; their
wording is the build session's. All four stand as built.

1. *Can her guns or engines be knocked out before there is aiming?* No. It
   waits for piece 3, where the player chooses it.
2. *An equal fight is now lost more often than won,* with one gun and no
   orders given. Left for piece 3, which evens it by aiming; breaking off and
   a second gun answer it till then.
3. *What does a hit on life support do once "failing" is built*
   (`ship_stations_plan.md`, decision 28)? A hit may then take the unit below
   its floor and start the same day's reserve, and mending it stops that. A
   note for that later build; nothing is built for it now.
4. *Someone called to mend does it as well as an Engineer.* Kept.

### After the approval (2026-12-23)

**The art is wired** (section 9 has the cells). A gun firing shows its two
frames over its own tile (`firing` in `generation.json`, so the other guns
bring theirs). A hit shows the blast, then glows and goes cold over about a
second, on the player's ship and on the other ship's deck when that is on
screen. It is drawn over the tile; the scorch or the wreckage under it is
what stays, as before. A fixture wrecked on another ship leaves a wrecked
console, rack or machine by its name (`wreckage_of`; anything else, a
machine), cleared for metal as Fallen Plating is. Repair Hull has a task
square of its own with its icon. The "under fire" icon is not wired: the
ship's alerts are lines of text and none has an icon.

**A fault in 2a: not everyone got their outfit on.** The log line "Can't
reach the suit locker" at the start of a fight was not the rubble. Everyone
was sent to the one locker at once. With four or more before it each swapped
places with the one ahead in turn, so nobody got past the person at the
front, and whoever failed four times went without for the whole fight. On
the military ship with six awake it could leave five without; on the colony
ship with twelve, one to three. Now three go at a time, the nearest first,
and one who fails is sent again. Measured on the military, colony and science
ships, 8 seeds, with 2, 6 and 12 awake: all suited in all 72, in 60 to 570
ticks. Someone with no way at all to the locker goes without and is tried
again every 600 ticks. Until then a holed room is survived by leaving it.

## Piece 3: aiming and the rest of the crew (build note)

Status: a build note, 2026-12-23, its questions answered the same day (see
"Questions for the owner (piece 3)"): questions 2 to 8 as recommended,
question 1 changed. The note below is as changed by that answer. Code read on
`dev` at 9bd58fc. It says only what the code
has now, what is missing, and where the earlier notes were wrong or vague.
The recommendations are the build session's; names, texts and numbers are
DRAFT. Figures marked *measured* come from throwaway changes to a copy of the
code, since dropped: good for choosing first numbers, not final balance.

### What the code says that changes the plan

1. **An equal fight is about even already** (*measured*). The 16 fights of
   piece 2b's table are eight meetings, each counted with 6 awake and with
   12. Run again on 9bd58fc they give beaten 9, she left 6, crippled 1 (the
   outfit fix moved it a little). Over 27 different meetings (seeds 12 to 41,
   less three whose rival had gone) it is crippled 10, she left 5, beaten 12.
   What aiming has to give is a choice that wins more often, not a rescue.
2. **A second gun is not worked.** The order to fire calls one person, and
   away from the tactical console one person works one gun. The console is on
   the bridge, behind rubble at the start. The approved answer to a warship is
   "a second gun", and that gun stands idle. The stage 1 note had one person
   for each gun. Question 4.
3. **Her deck has an engine room, but no gun.** Every human rival's hull has a
   room named Engine Room and one named Bridge, so a hit on her engines can
   land where it should. Nothing aboard is a gun, so a hit on her guns has no
   room to land in. A grey saucer has no named rooms at all.
4. **A claimed rival has nothing aboard to mend her engines from.** Her hull
   has no drive fixture and flies without one, and no post for an Engineer.
   Engines shot to nothing and kept so after a claim would stop her jumping
   until the player had built an engine room station aboard.
5. **The Pilot and the Sensors officer are not called.** They come only in
   their own hours, and only if someone has the job already. After a hop
   nobody is up. Nothing in a fight reads the helm.
6. **The military crew's suits are nearly done.** Piece 2a dresses them as the
   player boards. Only one of the five wears armour in place of a piece. Her
   deck is not stepped in a fight, so nobody can see them change.
7. **Two buttons under each other in the panel overlap** by a few pixels
   (`todo.md`). Aim adds three choices, so this has to be mended first.

### Aiming

- **Exists:** Fire, Hold fire and Break off. Every hit takes 8 of her hull and
  lands anywhere. Her guns and engines are not numbers of their own.
- **Recommended: one choice in the panel, Aim at: her hull, her guns, her
  engines.** It is for every gun, holds until changed, is saved, and starts at
  the hull. It shows only in a fight; an empty ship is always shot at the hull.
- **Half the shots go where they are aimed,** more with someone at the sensors
  (below). The rest land anywhere. A shot takes its hull either way, as the
  stage 1 note has it.

| Aim at | A shot on the mark | At the end of it |
| --- | --- | --- |
| Hull | nothing more | No hull: she is crippled, as now |
| Guns | 25 of 100 off one gun, the same gun until it is out | Below 50 a gun is silent for the rest of the fight: three on the mark, about six shots. With none left she tries to get away |
| Engines | 20 of 100 off them, and the hit lands in her engine room (34 as tuned, below) | Each hit makes her less likely to get away. At nothing she cannot, and goes on firing |

- **Her engines at nothing hold her there; they do not end the fight** (the
  owner's change to question 1). She fires as before. This is not the stage 1
  note's "crippled (hull or engines at nothing)", which it replaces.
- **Her guns stay out.** Nobody on her side mends before stage 4 (approved
  answer 3). *New:* with no gun left she tries to leave, whatever her hull,
  unless her engines are out too. Question 2.
- **With neither guns nor engines she is crippled,** as with no hull: she
  cannot hurt anyone or go, and can be boarded with what hull she has left.
  This is the build session's reading of "must also silence her guns or break
  her hull".
- **Boarding her** comes only then, or with no hull left: not with her engines
  alone out.
- **Met again,** she is as she was left, guns and engines too, as with her hull
  today. **Claimed,** her engine and gun damage is wiped (point 4): the build's
  reading, not asked below.
- **The panel** says "Her guns: 1 of 2 firing" and "Her engines: 60". Both are
  known with nobody at the sensors, as her hull is.

**The fights with aiming, under the decided rules** (*measured* in a throwaway
copy, with the numbers above; 27 meetings a row, 6 awake, doorways clear, no
other orders; "won" is crippled). Each cell is won / she left / beaten, and the
player's own hull left on average.

| Against | Hull | Guns, then hull | Engines, then guns |
| --- | --- | --- | --- |
| Freighter, one gun | 10 / 5 / 12, hull 3 | 13 / 13 / 1, hull 51 | 14 / 1 / 12, hull 4 |
| the same, Sensors officer | as above | 11 / 16 / 0, hull 64 | 17 / 0 / 10, hull 9 |
| Freighter, two guns | 27 / 0 / 0, hull 53 | 19 / 8 / 0, hull 81 | 27 / 0 / 0, hull 54 |
| the same, Sensors officer | as above | 15 / 12 / 0, hull 87 | 27 / 0 / 0, hull 57 |
| Warship, one gun | 0 / 0 / 27, hull 0 | 2 / 3 / 22, hull 2 | 0 / 0 / 27, hull 0 |
| the same, Sensors officer | as above | 4 / 6 / 17, hull 5 | 0 / 0 / 27, hull 0 |
| Warship, two guns, both worked | 1 / 0 / 26, hull 0 | 17 / 5 / 5, hull 37 | 2 / 0 / 25, hull 1 |
| the same, Sensors officer | as above | 15 / 12 / 0, hull 54 | 6 / 0 / 21, hull 3 |

- **Best against an equal ship:** her guns. Beaten once in 27, where the hull
  and the engines are beaten 12 times. The engines win only one more.
- **Best against a warship:** her guns, by far: with two guns 17 won against 1
  and 2.
- **Best against a ship you outgun:** the hull or the engines, all 27.
- **So one choice was plainly best** wherever the fight was in doubt. Her
  engines cost so many shots that her guns were still firing when the
  player's hull ran out.
- **What to tune, in data:** (1) her engines take **34** a hit on the mark, not
  20: three such hits, as a gun takes, not five; (2) with all her guns out a
  try to get away works **half** the time, not a quarter, so that silencing
  her first is safe but often loses her. The table as built is under "As built
  (stage 1, piece 3a)".

(The first form of this table, with her engines out ending the fight, had
engines first winning 22 of 27 against a freighter. The coordinator's reason
for the change, put to the owner and marked as the coordinator's: it left her
whole and made engines the answer to nearly every ship.)

### A Gunner for each gun

In a fight, one person is called for each gun nobody works, unless someone can
reach the console, from where one works them all. Those awake are called;
nobody more is woken than Fight wakes today. Someone to patch and someone to
mend come before a second Gunner. On an empty ship one is still enough. The
"two guns" rows above assume both are worked. Question 4.

### Sensors and the Pilot

| Post | Adds in a fight | A bridge officer covering | Nobody there |
| --- | --- | --- | --- |
| Sensors | 70 shots in 100 go where they are aimed, and more of her plan (as built) | 60, and some of the plan (as built) | 50, the outline and holes |
| Helm | Trying to break off fails 0.15 less often, never below 0.05 | half of that | as today |

- An unstaffed bridge loses nothing it has today: staffing stays a bonus.
- **Recommended:** whoever has the Pilot's or the Sensors job, awake aboard, is
  called to their post for the fight, whatever the hour, as the stage 1 note
  has it for the Pilot. Nobody without the job is called to it, and nobody is
  woken for it. Question 5.
- The panel says what each gives: "Sensors: 70 in 100 on the mark."

### The beam lance and the torpedo tube

- **Exists:** both blueprints, all looks and both firing frames
  (`ship_damage.png`, y = 64: the lance at x = 64 and 96, the tube at x = 128
  and 160). A gun's `firing` cells are data, so the frames need no code. The
  Gunner's posts name only the autocannon and must name these too. Both
  descriptions say "Nobody fires it yet".
- **Recommended,** from the art catalogue's draft:

| | Autocannon | Beam lance | Torpedo tube |
| --- | --- | --- | --- |
| Best against | a hull | guns and engines | armour |
| Loads in | 300 | 300 | 900 |
| Hull a hit | 8 | 4 | 25, and armour takes nothing off |
| On the mark | 25 to guns, 20 to engines | twice that | as the autocannon |
| Opens the hull | 1 hit in 3 | 1 in 3 | every hit |
| Munitions a shot | 1 | none | 3 |
| Costs (a workbench's parts) | as built | 6 metal, 4 crystal, 3 circuits | 10 metal, 3 machine parts, 2 seals |
| Research, after Ship Gunnery | | Beam Weapons: 200 ticks, 8 metal, 10 crystal | Torpedoes: 200 ticks, 16 metal, 4 crystal |

- **Measured** as the only gun against a freighter: the lance at her engines
  wins 25 of 27 and is beaten twice (this and the next line under question
  1's first form: to be measured again with 3b); the tube at her hull wins 14, she leaves
  4 times, and it is beaten 9 times. The lance at a warship's engines wins 14
  of 27, where the autocannon wins 3.
- **Munitions:** the stage 1 note has one item for all guns, as drawn, so a
  torpedo is three munitions and needs no new item, recipe or art.
- **The lance uses none.** That bends decision 4 of 2026-12-02 ("Weapons need
  munitions and power"): it needs power only. Question 6.
- **The rules:** both costs ask for made parts behind a research tech, so they
  fit the parts rule, and no research costs parts. Both techs are
  `manual_only`, with a test for every doctrine. No ship starts with either.
- The magazine stays unbuildable: the rack is enough.

### Armour by make

- **Exists:** no armour. A rival warship's hull is 140 where the others' is
  100. The player's military ship has the same 100 as any other, so the
  "strong hull" of `expedition_setup_plan.md` is nowhere on the player's side.
- **Recommended:** armour is hull taken off each hit, by make, in data, the
  same for both sides. The military ship and the warship have 2; every other
  ship has none. A hit of 8 on them takes 6. The warship's hull goes from 140
  to 110 with it, so an autocannon needs 19 hits where it needed 18, and a
  torpedo needs 5.
- **What it gives the player:** a military ship stands 17 hits, not 13. One gun
  still loses to a warship (*measured* before question 1 changed, both
  armoured: beaten 19 to 22 of 27). A claimed warship keeps
  hers. Armour does not protect guns, engines or people. Question 7.

### The military crew's suits

**Recommended:** they change as the first hole opens, not as the player boards,
with a line in the log: "The warship's crew change into suits." The armour is
left aboard, to be found. The dressing on boarding stays for a ship holed
earlier. That is answer 6 of stage 1 in full, and all that is missing from it.
It is little to see, because it is one person of five.

### The emergencies in one place

- **Exists:** three separate things. The ship's **alerts** (five sources, each
  reading the ship for itself; four lines at most); the **log**, one line for
  each hit, posted as it lands; and the **incident popup**, only for people
  hurt on a level the player is not on. Nothing says that someone is down,
  that hull is low, or that the drive or life support is damaged, except the
  guns' panel.
- **Least that serves:** one list, worked out when asked for and not saved:
  what is wrong aboard a ship, each with its kind, its place and how urgent it
  is. An emergency is over when it is no longer in the list. The kinds: a
  hole; rooms without air; someone down; hull at a quarter or less; every gun
  out, or no munitions; the drive or life support damaged.
- **Who reads it:** the alerts, for the lines they have and three new ones
  (someone down, hull low, a station damaged). The log gets one line as each
  begins and one as it ends, in place of what is posted piecemeal now. A click
  goes to its place, as today. The "under fire" icon goes on the fight's line.
- **For the Captain:** the list, and no more. Nobody acts on it but the player
  and the jobs that do already. It wakes nobody and opens no popup.

### The Field Manual's page

One page, "Ship fights", after "Suits and breaches", in `data/tutorial.json`
`topics`, marked DRAFT, about as long as the page on wounds: what Fight needs;
who comes unasked; the three aims and what each is for; what the bridge adds;
the three guns; the ways it ends; mending afterwards. The panel's words are the
page's words.

### The slower autocannon on an empty ship

**Recommended: leave it.** Nothing shoots back and nobody waits on it, a second
gun halves the 65 seconds, and shooting a derelict spoils its salvage, so it is
practice. A rate of its own for empty ships would make the same gun behave two
ways. Question 8.

### The cut

**Recommended: two parts,** by whether it needs research.

- **3a, aiming and who comes.** Aim, her guns and engines, a Gunner for each
  gun, what Sensors and the Pilot add, the panel's buttons.
  *Play it:* put a second autocannon aboard the military ship, silence a
  warship and take her engines before she gets away, then board and claim her.
- **3b, the other guns and the rest.** The lance, the tube, their research,
  armour, the suits, the emergencies, the Field Manual's page.
  *Play it:* research a torpedo tube and use it on a warship; read the page.

3a is what most needs playing, and 3b's numbers rest on it. Armour goes with
the tube, which is its answer. The page comes last, so that it is written once.
**Alternative:** one part. Everything arrives together, but if aiming is wrong,
the guns, the armour and the page are done again. Question 3.

### What it would move

- **Save version:** 16 to 17 with 3a (the aim; her guns and engines). 3b saves
  nothing new.
- **Soaks:** no soak has a fight, so none should move. By the table in
  `CLAUDE.md` both parts still call for all the quick soaks: 3a touches
  `internal/workerai` (calling people to posts), and 3b `build.json` and
  `research.json`, which every director reads. One run on each part's final
  commit, by the coordinator.
- **What keeps it still elsewhere:** everything hangs on the saved fight, as
  2a and 2b do. The aim's rolls have a source of their own, so today's hits
  land where they did with the aim at the hull. Tests: a colony, a ship at
  rest and a ship firing on a derelict call nobody new and draw no shared
  roll; no doctrine's director researches or builds the new things.
- **Screens:** the guns' panel, the alerts and the Field Manual. New vmtest
  scripts for a warship crippled by her engines, and for the lance and tube.
- **Art wanted:** still the fight panel; nothing new for this piece.

### Questions for the owner (piece 3)

**Answered** (2026-12-23). Asked by the coordinator "Do you approve the eight
recommendations, or want question 1 changed so a ship with her engines out
keeps firing?", the owner answered: "Change question 1". *The coordinator's
reading:* questions 2 to 8 are approved as recommended, and question 1 takes
its alternative. That is an approval; the wording of each is the build
session's, not the owner's.

- **Question 1 as decided:** with her engines shot out she cannot get away, but
  she goes on firing; the player must also silence her guns or break her hull.
  Her engines out does not end the fight.
- **Question 6** makes an exception to decision 4 of 2026-12-02 ("Weapons need
  munitions and power"): the beam lance needs power only.

The questions as they were put:

1. **Do her engines, shot out, end the fight?** *Recommended:* yes. She has no
   power, so her guns stop, and she lies there to be boarded with her hull
   mostly whole and her crew mostly unhurt. *Alternative:* she cannot get away
   but goes on firing, and you must also silence her guns or break her hull.
2. **What does a ship do with all her guns out?** *Recommended:* she tries to
   get away, so silencing her is the safe choice, but about half of them
   escape. *Alternative:* she stays until her hull is low, and guns first
   becomes the best answer to nearly every ship.
3. **Is it built in two parts?** *Recommended:* yes: first aiming and who comes
   to their posts, then the new guns, armour, alerts and the manual's page.
   *Alternative:* all at once.
4. **Does somebody come to every gun?** *Recommended:* yes, one person for each
   gun, unless someone can work them all from the bridge. Without it a second
   gun does nothing until the bridge is dug out. *Alternative:* one person
   only, as now, which makes clearing the bridge matter more.
5. **Are the Pilot and the Sensors officer called to a fight?** *Recommended:*
   yes, if they are awake, at any hour, but nobody is woken for it and nobody
   else is put in their place. *Alternative:* only in their own hours, as now.
6. **Does the beam lance use munitions?** *Recommended:* no, only power. It
   does little to a hull, so it does not replace the autocannon. You decided
   that weapons need munitions and power, so this would be an exception.
   *Alternative:* one munition a shot, like the autocannon.
7. **Is a strong hull armour, on both sides?** *Recommended:* yes: your
   military ship and a rival warship each lose a quarter less to every hit,
   except from a torpedo. *Alternative:* only a bigger hull number, and the
   torpedo is then just a slow, heavy gun.
8. **Does shooting at an empty ship stay slow?** *Recommended:* yes, about 65
   seconds with one gun. *Alternative:* three times as fast when nobody is
   aboard to shoot back.

## As built (stage 1, piece 3a)

Built 2026-12-23 on `claude/ship-combat-piece3-30056c`, on the owner's "Change
question 1": aiming, and who comes to a fight. Every number and line is DRAFT;
the numbers are `generation.json` `travel.stations.guns` (`kinds`, `fight`).
Approved by the owner the same day (see "Questions for the owner (piece 3a)").

**How it plays.** The guns' panel has "Aim at:" with Hull, Guns and Engines, one
choice for every gun, changed at any time. A fight begins aimed at the hull.
Under it the panel says how many shots in 100 go where they are aimed; above,
how many of her guns still fire and what her engines have left.

| Aim at | A shot on the mark | In the end |
| --- | --- | --- |
| Hull | every shot takes its 8 | No hull: crippled |
| Guns | 25 of 100 off one gun until it is below 50 (three shots), then the next; 4 hull | None left: she fires no more and tries to get away, half the tries working |
| Engines | 34 of 100 off them (three shots); 4 hull; it lands in her engine room | Each makes her less likely to get away. At nothing she cannot, and goes on firing |

- With neither guns nor engines she is crippled, whatever her hull, and can be
  boarded.
- Half the shots go where they are aimed; 60 in 100 with another bridge officer
  at the sensors, 70 with a Sensors officer. A shot off its mark lands anywhere
  and takes its 8.
- **The plan of her deck** marks her engine room while it is aimed at, with
  anyone at the sensors. A hit on her guns lands anywhere: there is no gun on
  her deck. On a grey saucer, which has no engine room, so does one on her
  engines.
- Met again she is as she was left.

**Who comes.** The one click at Contact wakes whom it did, a Gunner and someone
to patch, and nobody else. Of those awake, called in this order, whatever the
hour, and sent back when the fight ends:

1. a Gunner, someone to patch, someone to mend, as before;
2. whoever has the Pilot's and the Sensors job, if they can walk to the post.
   Nobody without the job is sent, and the calls in 1 and 3 take them only with
   nobody else;
3. one more person for every gun in reach, unless the tactical console is in
   reach, from where one works them all. The last called goes to patch or mend
   if nobody else can.

Someone at the helm takes 0.15 off the chance that breaking off fails (another
bridge officer half of that), never below 0.05.

**The fights as built** (`TestFightTable` with `LP_AIM`, `LP_GUNS`,
`LP_SENSORS`; 27 meetings a row, seeds 12 to 41 less three whose rival had gone;
6 awake, doorways clear). Each cell is won / she left / beaten, and the player's
own hull left on average.

| Against | Hull | Guns, then hull | Guns, then engines | Engines, then guns |
| --- | --- | --- | --- | --- |
| Freighter, one gun | 10 / 5 / 12, hull 3 | 5 / 22 / 0, hull 57 | 14 / 13 / 0, hull 57 | 16 / 0 / 11, hull 9 |
| the same, Sensors officer | as above | 3 / 23 / 1, hull 57 | 18 / 8 / 1, hull 57 | 24 / 0 / 3, hull 23 |
| Freighter, two guns | 27 / 0 / 0, hull 52 | 11 / 16 / 0, hull 83 | 20 / 7 / 0, hull 83 | 27 / 0 / 0, hull 57 |
| the same, Sensors officer | as above | 9 / 18 / 0, hull 86 | 24 / 3 / 0, hull 86 | 27 / 0 / 0, hull 68 |
| Warship, one gun | 0 / 0 / 27, hull 0 | 1 / 1 / 25, hull 0 | 1 / 1 / 25, hull 0 | 0 / 0 / 27, hull 0 |
| the same, Sensors officer | as above | 0 / 6 / 21, hull 4 | 2 / 4 / 21, hull 4 | 0 / 0 / 27, hull 0 |
| Warship, two guns | 0 / 0 / 27, hull 0 | 8 / 18 / 1, hull 34 | 22 / 4 / 1, hull 34 | 6 / 0 / 21, hull 1 |
| the same, Sensors officer | as above | 6 / 19 / 2, hull 46 | 21 / 4 / 2, hull 46 | 17 / 0 / 10, hull 14 |
| Scout, one gun | 25 / 2 / 0, hull 74 | not run | 16 / 11 / 0, hull 82 | 27 / 0 / 0, hull 65 |

- **Against an equal ship** her engines first wins most (16 of 27) and is beaten
  11 times; her guns and then her engines wins 14 and is never beaten, but she
  gets away 13 times. The hull wins 10. The fight is about even, and the aim
  chooses which way it goes wrong.
- **Against a warship** one gun loses, as approved. With two worked guns, her
  guns first wins 22 of 27, her engines first 6, the hull none.
- **Against a ship you outgun** the hull or the engines win all 27.
- **Against a scout** the hull is quickest and costs least. Her engines first
  also catches the two that get away, for more damage.
- No aim is best everywhere. Someone at the sensors is worth most to her engines
  (against an equal ship 16 won becomes 24).

On piece 2b's own 16 fights: the hull, beaten 9, she left 6, crippled 1; engines
first, crippled 10, beaten 6; guns first, crippled 8, she left 8. In those 48
nobody died, every hole was patched and all damage mended within 6,000 ticks.

**Tuned while building,** all in data. As the note had them, her guns first was
plainly best. `engines_hurt` is 34, not 20. `flee_disarmed` is 0.5, twice
`flee_chance`. `mark_hull`, new, is 0.5: with every shot taking its whole hull,
aiming at the hull was never better than aiming at anything else. Question 2.

**Kept out of everything else.** The aim is part of the saved fight and asked
nowhere without one: an empty ship is shot at as before, one person comes to its
guns however many there are, and nobody to the bridge
(`TestDerelictCallsNobodyMore`). The new calls are made only from a fight's own
look at its crew. In the shared code (`workerai/post_call.go`) `CallHolder` and
`WorkingAs` are new and only a fight uses them; `CallToPost` and `CallToWork`
take a list of those to call last, empty outside a fight, and pass over anyone
already at that work. No colony or rival calls any of them. No shared roll is
drawn. `TestNoFightNothingHappens` also checks these.

**Found on the way.**

- *A post given up for the whole fight.* Routes are rationed to ten a tick, and
  someone who gets none strikes the post off until bedtime. As a fight begins
  everyone wants one. In a fight those called try again every 60 ticks. The
  same can happen outside a fight, as before; it was not touched.
- *Two buttons under each other* overlapped by a few pixels, in every structure
  panel. Mended. Fire and Break off stand side by side, so the panel fits the
  screen with everything damaged.

**Differences from the note.** The three numbers above. "Hits" and "Hull tiles
opened" are one line now.

**Saved.** `Fight.Aim`; `Ship.DriveHurt` and `GunHurt` on the other ship too.
`CampaignVersion` is 17; a save of 16 is refused.

**Checks.** `fight_aim_test.go`, `ship_claim_test.go`, and the fight, gun and
damage tests; vmtest `ship_fight_guns` and `ship_fight_engines` (new),
`ship_fight`, `ship_fight_lost`, `ship_fight_damage`, `ship_guns`, and two others
that show the panel's buttons, `race_hive_takeover` and `autonz_materials`.
The full set, run by the coordinator on 7b30528, 2026-12-23: `make vmtest-all`
113 of 113, `make vmtest-check` ok, and all eight of `make soak` pass with every
row as in the baseline. `make test` failed once, on `TestJourneyFastForward` ("a
fast-forwarded frame ran 33 ticks"), and passed on a rerun (818 game tests, 183
campaign). The coordinator checked that it was not 3a: alone, twenty runs took
the same time on `dev` and here, and with twelve copies at once `dev` failed 1
run in 96 and this branch none. It is the wall-clock flake `todo.md` knows of.

**Art wanted.** Nothing new.

### Questions for the owner (piece 3a)

**Answered** (2026-12-23). Asked by the coordinator "Is 3a right as built, with
those three as they are?", the owner answered: "Yes, run full set". That is the
owner's approval of the build and of the three recommendations; the wording of
each is the build session's, not the owner's. By it:

- a claimed ship's engines and guns are whole again;
- a shot on her guns or engines takes half its hull;
- a silenced ship's tries to get away work half the time.

The questions as they were put:

1. **What becomes of a ship's shot-out engines and guns when you claim her?**
   *Recommended, and built:* they are whole again, because nothing aboard her
   can be mended by your Engineer. *Alternative:* her engines stay out, and she
   travels at regular speed until you build an engine room station aboard and
   someone mends them.
2. **Does a shot that hits her guns or engines do less to her hull?**
   *Recommended, and built:* half as much, so the hull is a choice of its own
   and a ship you take by her guns and engines is less of a wreck.
   *Alternative:* the full amount; then there is never a reason to aim at the
   hull.
3. **How easily does a silenced ship get away?** *Recommended, and built:* each
   try works half the time, and against an equal ship she escapes in about half
   the fights. *Alternative:* a quarter, as when her hull is low; then silencing
   her first is the best answer to nearly every ship.

## As built (stage 1, piece 3b)

Built 2026-12-23 on `claude/ship-combat-piece3-30056c`, on the owner's "Merged,
start 3b": the last of stage 1. Every number and line is DRAFT; the numbers are
`generation.json` `travel.stations.guns`. Approved by the owner the same day,
with one change, made (see "Questions for the owner (piece 3b)").

**The guns.**

| | Autocannon | Beam lance | Torpedo tube |
| --- | --- | --- | --- |
| Best against | a hull | guns and engines | armour |
| Loads in | 300 | 300 | 900, and is loaded as a fight begins |
| Hull a hit | 8 | 4 | 30; armour takes nothing off |
| On the mark, off guns and off engines | 25 and 34 | 50 and 50 | 25 and 34 |
| Opens the hull | 1 hit in 3 | 1 in 3 | every hit |
| Munitions a shot | 1 | none, power alone (question 6) | 3 |
| Costs | as built | 6 metal, 4 crystal, 3 circuits, 50 ticks | 10 metal, 3 machine parts, 2 seals, 60 ticks |
| Research, after Ship Gunnery | | Beam Weapons: 200 ticks, 8 metal, 10 crystal, intelligence 11 | Torpedoes: 200 ticks, 16 metal, 4 crystal, intelligence 11 |

- Both are built from Gunnery, worked by a Gunner at them or at the console, and
  show their own firing frames. A torpedo is three munitions: no new item.
- A gun without munitions waits; the others go on. Nobody is sent home while any
  gun aboard can fire. Fight is offered with a lance and an empty hold.
- No ship starts with either, or knows either tech. Both are `manual_only`.

**Armour.** The military ship and a rival warship lose a quarter less to each hit
but a torpedo's: 6 of an autocannon's 8. It counts only in a fight, so an empty
ship is shot at as before. A claimed warship keeps hers. The warship's hull is
110 now, not 140, which had stood in for armour: 19 autocannon hits where it was
18. The panel says "armoured" after a hull that is. Armour protects no gun, no
engine and nobody aboard.

**The warship's crew.** As a shot first opens her hull all of them change into
space suits, with a line in the log, and the armour they wore is left in a locker
aboard. Boarded, they are seen in the suits. The suit of one who dies is lost with
them, as a rival's gear is; the armour in the locker is the player's to take.
Other human crews have the whole outfit on already.

**Emergencies.** One list of what is wrong aboard a ship, worked out when asked
and not saved (`emergencies.go`): a hole, a room without air, somebody down, no
gun that can fire, the drive or life support damaged, a quarter of the hull or
less. The alerts show it, with three new lines (down, damaged, hull low), up to
five lines at once, not four. In a fight, and while its holes are patched, the
log has a line as one begins and as it ends, where nothing said so already. A
click goes to its place. The "under fire" icon is on the fight's line: an alert
can have an icon now. Nobody acts on the list but the player and the jobs that
did.

**The Field Manual** has a page, "Ship fights", after "Suits and breaches".

**The fights as built** (as 3a's table: 27 meetings a cell, 6 awake, doorways
clear; won / she left / beaten, then the player's own hull left on average).

Against a freighter:

| Guns aboard | Hull | Guns, then engines | Engines, then guns |
| --- | --- | --- | --- |
| Autocannon | 10 / 5 / 12, 3 | 14 / 13 / 0, 57 | 16 / 0 / 11, 9 |
| Beam lance | 0 / 0 / 27, 0 | 17 / 10 / 0, 74 | 25 / 0 / 2, 39 |
| Torpedo tube | 16 / 7 / 4, 28 | 11 / 10 / 6, 25 | 15 / 2 / 10, 13 |
| Two autocannons | 27 / 0 / 0, 52 | 20 / 7 / 0, 83 | 27 / 0 / 0, 57 |
| Autocannon and lance | 24 / 2 / 1, 36 | 22 / 5 / 0, 90 | 27 / 0 / 0, 67 |
| Autocannon and tube | 22 / 5 / 0, 68 | 19 / 8 / 0, 76 | 27 / 0 / 0, 54 |

Against a warship, from a ship without armour:

| Guns aboard | Hull | Guns, then engines | Engines, then guns |
| --- | --- | --- | --- |
| Two autocannons | 0 / 0 / 27, 0 | 23 / 3 / 1, 34 | 6 / 0 / 21, 1 |
| Autocannon and lance | 0 / 0 / 27, 0 | 22 / 5 / 0, 60 | 20 / 0 / 7, 12 |
| Autocannon and tube | 17 / 3 / 7, 14 | 9 / 9 / 9, 17 | 0 / 0 / 27, 0 |

Against a warship, from a ship with a military ship's armour:

| Guns aboard | Hull | Guns, then engines | Engines, then guns |
| --- | --- | --- | --- |
| Two autocannons | 1 / 2 / 24, 0 | 24 / 3 / 0, 51 | 16 / 0 / 11, 12 |
| Autocannon and lance | 0 / 0 / 27, 0 | 22 / 5 / 0, 70 | 25 / 0 / 2, 29 |
| Autocannon and tube | 20 / 6 / 1, 32 | 17 / 9 / 1, 34 | 16 / 0 / 11, 7 |
| Two lances | 0 / 0 / 27, 0 | 22 / 5 / 0, 72 | 27 / 0 / 0, 43 |
| Two tubes | 27 / 0 / 0, 65 | 21 / 5 / 1, 43 | 23 / 1 / 3, 32 |

- **The lance** is for guns and engines: alone against a freighter it wins 25 by
  her engines, where the autocannon wins 16, and none by her hull.
- **The tube** makes a warship's hull worth aiming at: with one 17 won, or 20 from
  an armoured ship, where two autocannons win none or 1. Against a freighter it
  is better than an autocannon by her hull (16 won, not 10), no better by her
  engines and worse at silencing her.
- **The autocannon** is the one that does everything, the first to be had and the
  cheapest. Two of them are still a sound answer to a warship, by her guns.
- **The three aims** each are best somewhere: her hull with a tube or against a
  weaker ship, her engines with a lance, her guns with autocannons against a
  warship. Her guns first is still the safest, and still loses her most often.
- **Two tubes** win all 27 against a warship by her hull. Question 2.

**Tuned while building,** in data. The build note's tube (25 a hit, 900 ticks)
was worst against the very ship it is for: with an autocannon it won 4 of 27
against a warship, where two autocannons won 23, because it got two shots away.
It hits for 30 now, and is loaded as the fight begins (`loaded`, new). Holding
fire does not load it again. The lance takes 50 off engines, not twice the
autocannon's 34: two hits either way.

**Kept out of everything else.** Armour, the suits and the loaded tube are asked
of the saved fight. The list says that no gun can fire only in one, and no ship
but the one fighting is watched for the log (`TestNoFightNoNewEmergencies`).
Somebody down is the one new line shown outside a fight, by question 4
(`TestSomebodyDownShows`); it reads the ship and changes nothing. A lance or a tube fires on an empty ship as the
autocannon does. No doctrine's director builds or researches any of it, tested
for each. No shared roll is drawn.

**Differences from the note.** The tube's numbers. The suits are the space suits
themselves, on the whole crew, not the outfit on the one in armour. Armour is a
share of a hit, a quarter, not 2 off it: the same for an autocannon, kinder to
the lance. "Under fire" and "hull low" are two lines.

**Saved.** Nothing new: `CampaignVersion` stays 17. A tube loaded before the
fight is not so after a load.

**Checks.** `ship_gun_kinds_test.go`, `emergencies_test.go`, and the fight, gun,
damage, alert, research and parts rule tests; vmtest `ship_fight_lance`,
`ship_fight_torpedo` and `manual_ship_fights` (new), `ship_gunnery`,
`ship_fight`, `ship_fight_lost`, `ship_fight_guns`, `ship_fight_engines`,
`ship_fight_damage`, `ship_guns`, `ship_alerts`, `ship_stations`,
`rival_expedition`, `hull_breach`. Not run: the full `make test`, `make
vmtest-all`, the soaks. The change calls for all the quick soaks: `build.json`,
`research.json` and `factions.json` are read by every director.

**Art wanted** for stage 1 as a whole: the fight panel; a gun knocked out, and a
damaged drive and life support unit (32x32 each, the look of the fixture on
`ship_stations.png`); sounds for each gun, a hit and an alarm (the rifle shot
stands in). The loose debris is drawn and not wired.

### Questions for the owner (piece 3b)

**Answered** (2026-12-23). Asked by the coordinator "Are both right as built,
with question 4 on 3b changed to show 'someone is down' always?" (the other was
another branch), the owner answered: "Take the recommendations for 3b with your
change". That is an approval of the build and of the recommendations on questions
1 to 3, and of the coordinator's change to question 4; the wording of each is
not the owner's. By it:

- a torpedo tube is loaded as a fight begins;
- a ship may have two tubes;
- a dead crew's space suits are lost with them, and the armour in the locker is
  the player's;
- **question 4, changed:** the screen says that someone is down whenever anyone
  aboard is, not only in a fight. *The coordinator's reason, put to the owner:*
  it is useful whenever it is true, and feeding the downed is arriving on another
  branch.

*As built for question 4:* the line "DOWN: 1 OF THE CREW" shows on the deck of
any ship of the player's, while that deck is on screen, for the player's own
people awake aboard. It does not count prisoners or anyone of another people's,
nor sleepers in their pods. It does not show on a site, for those down there, nor
on the dashboard. The log says "is down" only in a fight and while its holes are
patched, as built; the other lines are as they were.

The questions as they were put:

1. **Is a torpedo tube loaded when a fight begins?** *Recommended, and built:*
   yes. Its first torpedo goes as soon as somebody is at it, which makes it the
   gun to open on a warship with. *Alternative:* it loads like the others, and
   needs to load faster or hit harder to be worth building.
2. **Are two torpedo tubes too good against a warship?** *Recommended, and
   built:* no; they cost a tech of their own, two tubes and three munitions a
   shot, and somebody at each. *Alternative:* one tube to a ship.
3. **Do you get the space suits of a warship's crew who die?** *Recommended, and
   built:* no, they are lost with them, as a rival's gear is now; you do get the
   armour they left in a locker. *Alternative:* the suits fall where they died,
   up to five of them, more than any ship starts with.
4. **When does the screen say that someone is down?** *Recommended, and built:*
   only in a fight and while its holes are patched. *Alternative:* whenever
   anyone aboard is, which is useful, but new outside fights.

## Stage 1 as built

How a ship fight works now, in short:

- Contact offers Fight against any ship but a mothership. One click wakes a
  Gunner and someone to patch if nobody is up.
- The player's ship comes into view with the guns' panel. The player chooses to
  fire or hold, what to aim at (hull, guns, engines), and when to break off.
- The crew do the rest: outfits, a Gunner at every gun, patching, mending, and
  the Pilot and Sensors officer at their posts if there are any awake.
- Three guns: the autocannon, the beam lance and the torpedo tube, each behind
  research, with munitions made at the gun bench.
- Hits on the player's ship take hull, open rooms, wound people and damage the
  guns, drive, life support and shield. Hits on the other land on her real deck.
- She fights by numbers, runs when she is badly hurt or has no guns, and is
  crippled with no hull, nobody able, or neither guns nor engines. She can then
  be boarded, as holed as she is, and claimed.
- The player's ship is never lost. With no hull left she cannot travel until
  some is mended.

What the later stages would add: **2,** they open fire: a failed Evade is a
fight, hostile ships start them, and a ship out of sight calls the player. **3,**
losing: ships destroyed, wrecks to salvage, the player's ship lost and a run that
goes on. **4,** they work their ship, mend her and come aboard the player's.
**5,** more than one ship a side, and stations as targets. (The coordinator's
note, 2026-12-22, not the owner's: 3 should follow soon and not be left.)

## Open question for piece 2 (2026-12-23)

Decided 2026-12-23 with piece 2's build note: a plan of the deck in the
panel, more of it with someone at the sensors ("Seeing the ship being fired
at", question 5). Kept as it was put:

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

## Stage 3: losing (design note, 2026-12-27)

Status: decided 2026-12-27; built in three pieces, all merged on `dev`
(f9b75aa, 05d7ecc, 7522bdb). The owner decided question 3 in their
own words, "Wrecks can be reclaimed", and approved the recommendations on the
other nine: "Approve all nine" (see "Decisions on stage 3 (owner,
2026-12-27)"). Built before stage 2. Code
read on `dev` at b2b38e4. The wording is the design session's; names, texts
and numbers are DRAFT. Figures marked *measured* come from throwaway tests on
a copy of the code, since deleted. Each section says what exists, what will be
built, and the alternative not taken.

**In one paragraph.** A ship of yours shot to no hull begins to come apart.
Her crew fight to hold her together, and if they get some hull back in time
she is saved, crippled as today. If not, everyone who can goes to a pod, and
she is lost: a wreck lies where she was, with your sleepers alive in it. With
another ship, or one built at a colony's shipyard, you can go back, take her
helm, mend her and wake them.
With no ship the run goes on from your colonies. The other side's ships are
crippled as now, and broken up only if you choose to finish them.

### What the code says

1. **"Hull at nothing" has one definition, and each side its own answer.**
   `Ship.Crippled` (no hull left) is the definition. For the player's ship
   `WorldManager.beaten` asks it, and `stepFight` ends the fight as "beaten":
   the guns are still, the other ship goes, and `stayReason` keeps her there
   until some hull is mended. For the other ship `stepFight` asks `Crippled`
   itself and holds her alongside to be boarded. So stage 3 changes two
   places in one function, not one. Hull never goes below nothing (`TakeHit`
   stops there), and the guns refuse a ship with none left (`gunTarget`).
2. **An entry can leave the list of ships, but none of the player's ever
   does.** A faction's ship with no deck is removed (`RemoveFleet`). One with
   a deck stays with no owner (`dropFleet`), as a ship whose crew is dead
   does today. The save deletes the level file of a ship no longer listed.
   Nothing turns a ship of the player's into anything else: the claim
   (`ClaimShip`, `claimDeck`) goes one way.
3. **A run with no ship does not crash** (*measured*: a run's only ship
   dropped, then every dashboard tab, the Star Map's orders, a colony viewed
   and 1,200 ticks). It goes wrong in quieter ways: 17 places, listed below.
4. **The game's guard for "no ship" asks another question.** `shiplessRun`
   means a hive, autonz or observer run. It is false for a human run that has
   lost its ship, so its 21 uses do not help such a run, and must not simply
   be widened: several also mean "nobody is there to play".
5. **Every fight is over a place.** A meeting is answered on arrival, so
   there is nearly always a world below. When a fight ends as beaten, the
   ship is back over that world and people can be beamed down as usual. In
   the fight itself nobody can cross.
6. **The warning is short.** Against a warship the "hull low" alert comes 450
   ticks before the hull is gone, 7 seconds at normal speed (*measured*, one
   gun, no armour).

### The places that cannot cope with no ship

The plan said "about a dozen" on 2026-12-22. Counted now: **17**. Seven do
the wrong thing and ten say or offer the wrong thing.

| | Place | With no ship |
|---|---|---|
| 1 | `ensureShips` (`player_ship.go`) | **Loading a save makes a new ship out of nothing:** a colony ship at no place, empty (*measured*) |
| 2 | `enterStartingOrbit` (`world_manager.go`) | A load does not bring the colonies back into play. Each stands still until it is opened (*measured*) |
| 3 | `SleepersLeft` (`lives.go`), asked by `checkTotalWipe` | Counts only the sleepers of the ship in view. **A fault today with two ships:** the run ended with four people asleep on the other one (*measured*) |
| 4 | `checkTotalWipe` (`main_state.go`) | Asked only while a level is on screen. With nobody left and the dashboard up, the run never ends (*measured*) |
| 5 | `applyQuestReward` (`world_manager.go`) | The reward is announced and goes nowhere |
| 6 | `EvaluateQuests` (`quest.go`) | A quest tied to a world counts only while a ship of the player's is there, so a colony on that world cannot meet it. New contracts come only from travel, so none come |
| 7 | `encounterShip` (`ships_multiple.go`) | A meeting still waiting for the lost ship is put to the ship in view. With none, Board fails and the other ship is held there for good (*measured*) |
| 8 | `headerText` (`dashboard_state.go`) | "Fuel: 0 ... in transit" |
| 9 | `viewLabel` (`view.go`) | "VIEWING Leaden Fold · IN TRANSIT" |
| 10 | `shipAwayReason` (`view.go`) | "The ship is in transit." |
| 11 | `NoSiteReason` (`world_manager.go`) | "Travel to a site from the Star Map first" |
| 12 | To Ship, To Site and Escape (`dashboard_state.go`) | "Board failed: the ship is not available" |
| 13 | `shipStops`, `nextColony` (the Tab key) | Tab has a stop for a ship that is not there, and drops the player on the dashboard |
| 14 | The Star Map's ship controls (`starmap_panel.go`) | Travel, Scan and the beam buttons are drawn and refuse; "On Ship" and "Planetside" stand over empty lists |
| 15 | `crewPanel.refresh` (`crew_panel.go`) | The Crew tab is empty: it lists the ship in view and the world under it, not the colonies |
| 16 | `collectSites` (`global_inventory_data.go`) | An empty "Ship Hold" row |
| 17 | The incident popup's Travel, the Colonies tab's help (`incident.go`, `colonies_panel.go`) | Travel offered and refused; the help speaks of the ship |

**What already works with no ship:** opening and running a colony (View, the
Colonies tab), its research, building and crafting, the factions' days,
saving, and launching a ship from a shipyard, which becomes the ship in view
(`TestShipyardLaunchWithNoShipLeft`). Orders to a ship answer "there is no
ship".

### 1. What destroys a ship

**Yours**

- **Exists:** no hull, and she is beaten; she never gets worse. Repair Hull,
  5 metal for 10 hull, or slowly with none.
- **To build: with no hull she begins to come apart, on a clock the player
  sees.** The fight is over and the other ship goes, as now. An alert counts
  down: "BREAKING UP - 4 HOURS". The clock is 3,000 ticks, 50 seconds at
  normal speed, and it can be paused.
  - **Holding her:** Repair Hull is ordered by itself, as Patch is. The first
    10 hull back stops the clock, and she is crippled as today.
  - **Leaving her:** the player may beam people and cargo down to the world
    below, or across to another ship of theirs there, as at any other time.
  - **At the last,** 500 ticks before the end, everyone still aboard goes to
    a free pod without being told. Then she breaks up.
- **Why:** each step before the end is one the player can act on: break off
  in time, wake more hands, carry metal, get people down. It uses what is
  built, and the owner's rule that people know their jobs.
- **How often she is saved** (*measured*: eight meetings a row, beaten by a
  warship, colony ship, one gun, Repair Hull ordered at once):

| Aboard | Ticks until the first hull is back | Saved within 3,000 |
|---|---|---|
| Six to twelve awake, metal aboard | 611 to 1,571 | all |
| Two awake, metal aboard | 661 to 4,411 | 6 of 8 |
| Six awake, no metal | 5,501 to 7,041 | none |
| Two awake, no metal | 5,231 or more; three not within 12,000 | none |
| *For comparison:* six awake, all into pods | 212 to 412 | |

  So a ship is lost when too few are up, when they are hurt, or when there is
  no metal. Those are things a player can prepare for. Two is what the one
  click at Contact wakes.
- **Not taken:** she is gone the moment the hull is gone. Simple and harsh.
  The time to act is then before: the "hull low" alert would have to come
  much sooner than 7 seconds.
- **Considered and not put forward:** the enemy goes on firing at a ship with
  no hull until she breaks. It treats both sides alike, but nobody can leave
  a ship in a fight, so the player could only watch.

**Theirs**

- **To build: as now, crippled at no hull. She breaks up only if the
  player chooses to go on firing** ("Finish her"), after about 25 hull more:
  four autocannon hits, or one torpedo. The shot that takes the last of her
  hull never breaks her, however big.
- **Why:** taking a ship is worth more than breaking her, so the default must
  not spoil it. Finishing her is the answer to a crippled ship the player
  does not dare to board; greys never surrender.
- **Since wrecks can be reclaimed,** finishing her is also a way to get a ship
  with no fight aboard, at the price of a worse one (section 3, decision 8).
- **Not taken:** she breaks up as her hull goes. Then only guns and engines
  cripple, and shooting the hull is never the way to take a ship.
- An empty ship is as now: the guns stop at no hull.

### 2. The people aboard

- **Exists:** a hit never kills outright, and sleepers are safe in their
  pods (approved 2026-12-22). A sleeper in a room without air is alive and
  cannot be woken until it has air.
- **To build:**
  - **Asleep in a pod: alive,** in the wreck, for as long as it takes.
  - **Awake and beamed off:** alive, wherever they went.
  - **Awake with no pod: dead,** killed as she breaks, though their outfits
    would hold air. *Measured* with twelve awake, four found no
    pod in half the runs (cause not traced; the build must). The alert says
    who has none, so the player can send them down.
  - **Prisoners: as anyone awake with no pod.** The player can let them out
    or release them while the clock runs.
  - **Deaths** go through the game's ordinary way of dying, so partners and
    friends grieve and the ship's last line in Legends names how many.
- **Why:** "sleepers are safe in their pods" stays true, and a lost ship
  leaves something to go back for. The earlier text here, "lost with everyone
  aboard" (Design, 4), is the design's and not the owner's; decision 4 of
  `multiple_ships_plan.md` says only that the run goes on.
- **Not taken:** everyone aboard dies with her. A colony ship can carry
  some thirty sleepers, so one bad fight would end most of a run's people.
- **Not in this stage:** the other ship taking survivors or prisoners. That
  is coming aboard, stage 4.
- **Theirs, when finished:** all dead. A player who wants them alive boards.

### 3. What is left

**Decided** (question 3; the owner, 2026-12-27): "Wrecks can be reclaimed".
The first form of this note recommended that a wreck never fly again.
Decisions 8, 9 and 10 settle what the answer left open: both kinds of wreck,
a dead drive, and nobody else gets there first.

**How a derelict is claimed and mended today**

1. A ship of the player's goes to it, and a party beams across. A dead airlock
   is forced.
2. Nobody is aboard, so one person at the helm makes her the player's. With no
   helm left, one can be built there first. She needs no power, no air and no
   repair for it.
3. She gets a name from the lore, and the party is her crew.
4. Each hole is a Patch order, 2 metal. A room has air again once it is closed.
5. She flies at regular speed at once if there is fuel in her hold. FTL waits
   until a drive is built aboard: a derelict's own is dead (decision 22 of
   `getting_a_ship_plan.md`).
6. Her hull number is whole. Age is holes and dead fixtures, not lost hull.

**What state a wreck is in**

| | Your lost ship | A rival's ship you finished |
|---|---|---|
| Hull | nothing left | nothing left |
| Holes and air | about a dozen more holes; no air until they are patched | the same |
| Rooms and stations | her own, but for some fixtures wrecked as hits wreck them. Never the helm, and never a pod with someone in it | her rooms, a helm, a locker. She never had stations |
| Guns | those not wrecked, as damaged as they were | none: hers were only numbers |
| Drive | dead, like a derelict's (decision 9) | the same |
| Hold | what was in containers not wrecked | the same |

**What it takes to make her fly**

- **To move at all:** someone at the helm, the first 10 hull (5 metal, or slow
  work with none), and fuel. The rule that a ship with no hull cannot travel
  already does this.
- **To live aboard:** the holes patched, some 25 to 40 metal.
- **To be whole:** 50 metal for the rest of the hull.
- **To jump:** FTL Drive Construction, and a drive (40 metal, 20 crystal, 10
  radioactive material, 12 machine parts, 10 circuits, 6 seals).

A new small ship is cheaper, about 60 metal. What a reclaimed colony ship has
that a new one lacks is her size, her pods, her shield and her people.

**Your sleepers and cargo meanwhile.** Nothing happens to them. Sleepers do
not eat or age, a level nobody is on stands still, and nobody else goes there:
the factions' daily step walks only ships that are flown by somebody. So they
wait for as long as it takes (decision 10).

**Waking them** gets simpler with this decision. Claimed, she is a ship of the
player's again, her pods are a ship's pods, and people are woken as always,
with the wounds and gear they lay down with. Their pod's room needs air first.
So does the start room, where the woken step out: today only the pod's own
room is checked.

**Both kinds of wreck can be reclaimed** (decision 8). They are not alike:

- **In the code a rival's is nearly free.** A ship left with no owner on her
  own deck can be claimed today. Finishing her has only to leave her so, with
  no hull and a dead drive.
- **In the code yours is the harder.** The claim only goes from a deck to a
  ship; the way back does not exist. And the claim, used as it is on a ship
  that was yours, would do four wrong things: give her a new name; mend her
  guns and drive for nothing (`ClaimShip` wipes that damage); leave racks that
  are not on the claimed ships' list out of her hold; and, if she was a claimed
  or yard-built ship, make what your crew had built aboard useless to them.
  She has to come back as herself.
- **In the design a rival's is the harder.** To claim a crippled ship you must
  outnumber her crew aboard. Finish her instead, and one person at the helm
  has her. Against greys, who never surrender, that would be the easy way every
  time. The price is a ship with no hull, a dead drive and a dozen holes.
  Whether that price is enough is to be watched in play (the coordinator's
  note on decision 8).

**The rest**

- **With the derelicts plan:** a wreck is claimed like a derelict adrift, but
  is not kept as one. That part of an entry says what to *build* a deck from,
  and a wreck has its real one. It meets this plan's "derelicts gain a cause".
- **Wrecks on worlds are not touched:** "No, let's leave them as just wrecks"
  (the owner, 2026-12-18) was said of those, and stands.
- **In empty space** (a gate, a derelict's place) the wreck lies at that
  place, which is already on the map.
- **What losing a ship then costs:** those with no pod, the time, the metal and
  the drive; and with no other ship, a ship built first. It is less final than
  the first form of this note.

### 4. Your ship is lost

**With another ship.** The next ship comes into view, a popup says what
happened, and play goes on. Anything waiting on the lost ship is dropped: her
route, her orders, meetings in the queue, incidents aboard. The other ship can
go to the wreck, claim her and bring what she needs: metal, fuel, people.

**With none left.** This is decision 7 of `multiple_ships_plan.md`: "With no
ship left, the run is a colony that must build one."

- **What the player sees:** the popup, then the dashboard on its Colonies tab.
  The header says "No ship". The Star Map shows the galaxy and the wreck, with
  View and the clock and without the ship's controls. The Crew tab lists the
  colonies' people.
- **What they can do:** run their colonies, and build a ship. A ship launched
  from the world the wreck lies over is beside it at once, so the smallest hull
  that can be launched is the way back to the old ship and her crew. The colony
  cannot reach the wreck without one: every beam is a ship's.
- **How much of "a colony that must build one" exists: the building, all of
  it; the living without a ship, not.** A small shipyard, a console and a
  hull with a helm need Shipbuilding (400 work of research with what comes
  before it) and, for the smallest ship, about 60 metal, some crystal and
  circuits, and 140 stone for the yard. She flies at regular speed at once,
  and by FTL after FTL Drive Construction and a drive. What does not exist is
  the list of 17 above. **Nobody has played it:** how long a colony takes to
  launch, and whether two or three people beamed down with nothing can live
  that long, is not known.
- **What dries up:** no new contracts, no scanning, no moving between
  colonies, no rescue from outside. New people only by birth, or found
  asleep on the world they are on. It stays so (decision 6), except that a
  quest on a world where the player has people can be met there.
- **When the run ends:** when nobody of the player's is awake anywhere, and
  no ship or world of theirs has a sleeper who can be woken. **Sleepers in a
  wreck alone do not keep it going,** though she could be reclaimed: somebody
  has to stand at her helm, and nobody is awake to. Decision 4 of
  `multiple_ships_plan.md` has the run go on "while the player has a ship or a
  colony left", and a wreck is neither. The last screen says so: "Twenty-four
  still sleep aboard the wreck of the Patient Heron."
- **Not taken:** the wreck wakes one of them, who tries to make her a ship
  again, alone. A run would then end only when the last person dies. It needs a rule for waking someone where there is no
  air, and a suit in reach. The run ending with the last ship was against
  decisions 4 and 7 of that plan.

**Lost early,** with no colony and everyone aboard, the run is over unless
someone is beamed down in time. That is the hard end of this design. The
Fight button should say so once: "Lose her hull and you may lose the ship."

### 5. A rival's ship is destroyed

- **Exists:** a ship whose crew is dead leaves its faction by `dropFleet`,
  outside the daily step. A mothership by its own rule; it cannot be fought.
- **To build:** a finished ship goes the same way, with a Legends line of
  its own. Its crew die, its hold is in the wreck.
- **What it does to them:**
  - **A human expedition is one ship.** It is the end of that expedition, as
    taking her is today. Nothing brings another. Its row says its mission is
    still "bound for" somewhere; it should say it was lost.
  - **The greys** lose a scout, freighter or warship. Their mothership builds
    more as its stores allow, as now.
  - **Standing:** a neutral faction has already turned hostile when the fight
    began. Nobody else minds until `civilizations_plan.md`.
- **The daily step** has one ship fewer to walk, so later days roll
  differently in that run, exactly as after a ship is taken. A meeting that
  names a ship that is gone is already dropped.
- **Two rivals never fight each other,** so none is lost that way.

### 6. What it needs, and why it comes before stage 2

- **From stage 2: nothing.** The end of a fight is the same code whoever
  started it.
- **From "failing" (life support): nothing.** It could later add a slower way
  to lose the people of a ship, not the ship.
- **From stage 4: nothing.** Being boarded, captured or taken is left out
  here. The change "from the player to a faction" stays unbuilt.
- **It comes first** (decision 7). The design session's three reasons, from
  the code:
  1. Its first piece mends a fault a run with two ships has today (3 in the
     list) whatever comes next.
  2. Stage 2 has hostile ships attack ships nobody is watching. Built first,
     each such fight ends in "she has no hull and must be mended", which
     stage 3 would then change again.
  3. One gun loses to a warship nearly every time (25 to 27 of 27), so the
     choice at Contact already carries the risk, once there is one.
  - **What is weak about it:** until stage 2, a player who never presses Fight
    never loses a ship. The clock's length will want another look then, when
    fights find a sleeping ship.

### 7. What it would move

- **Save version:** 17 to 18 with piece 2 (how far past nothing she has been
  shot), 19 with piece 3 (the clock). That a ship is a wreck needs no mark of
  its own: no owner and no hull say it.
  Piece 1 saves nothing new: a campaign that ever had a ship is known by its
  ship counter. Each step refuses older saves, as always.
- **Soaks:** none has a fight, loses a ship or loads a save, so none should
  move. Piece 3 sends people to pods and to mend. If that stays in the fight's
  own files no soak is called for by the table in `CLAUDE.md`; if it touches
  `internal/workerai`, all the quick soaks.
- **`history-dump`:** not called for. The factions' daily step is not touched.
- **vmtest:** `ship_fight_lost` changes (beaten now starts the clock).
  `ship_fight`, `ship_claim`, `derelict_adrift`, `ships_two`, `ships_travel`,
  `remote_command` and `race_hive` are the ones to watch. New: a run with no
  ship, a ship finished and claimed, a ship saved, a ship lost, reclaimed and
  her sleepers woken. `vmhook.go` gains a debug command, so `make
  vmtest-check` too.
- **The Field Manual:** "Ship fights" gains what losing means.
- **Other plans:** `multiple_ships_plan.md` (decisions 4 and 7),
  `derelicts_corruption_plan.md` (a pointer), `todo.md`.
- **Approved answers it changes:** question 8 of stage 1 (never lost), as
  planned. The slow mending with no metal (piece 2a's second answer) stays,
  but alone is too slow to save her.

### 8. Art and text

- **Art: nothing is required.** The wreck uses the holes, scorches and
  wrecked fixtures there are, and the grey marker of a ship nobody owns.
- **Would help:** a broken-hull marker for the Star Map; a picture for the
  popup; an alarm and a break-up sound (the alarm is already on the list).
- **Text, all DRAFT until the owner writes it:** the countdown alert, the
  crew's lines as they hold her and as they leave her, the popup for a ship
  lost with another left and with none, the end screen with sleepers left,
  the "No ship" header, "Finish her", three Legends lines (yours lost, theirs
  destroyed, sleepers brought home), the manual's paragraph; the line as a
  lost ship is yours again.

## Decisions on stage 3 (owner, 2026-12-27)

**Decision 3 is the owner's own.** Shown the first seven questions with their
recommendations and alternatives, they answered: "Wrecks can be reclaimed".
That was the alternative to question 3, and it raised questions 8 to 10.

**The other nine are approvals.** Shown questions 1, 2 and 4 to 10 with their
recommendations and alternatives, and asked by the coordinating session "Do you
approve the nine recommendations, or want any changed?", the owner answered:
"Approve all nine". That is the owner's approval of the recommendations; the
wording of each is the design session's, not the owner's.

1. **When your ship is lost:** with no hull she starts to come apart, and
   there are about 50 seconds, which can be paused. The crew try to hold her
   together by themselves; with enough people up and metal aboard they do. If
   not, she is gone. *Not taken:* she is gone the moment her hull is gone.
2. **The people still aboard:** sleepers live on in their pods in the wreck,
   and those awake run for a free pod at the end. Anyone without one dies,
   prisoners too. People can be beamed down while there is time. *Not taken:*
   everyone aboard dies with her.
3. **"Wrecks can be reclaimed"** (the owner's words): claimed and mended like
   a derelict. *Not taken,* and it was the recommendation: a wreck is only
   people and salvage.
4. **How another ship is destroyed:** only if the player chooses it. With no
   hull she lies crippled, as now, to be boarded or finished. Finished, all
   aboard die, and a wreck is left. *Not taken:* she breaks up as soon as her
   hull is gone, and a ship is taken by her guns and engines instead.
5. **When the run ends:** when nobody of the player's is left who is awake or
   can be woken. With no ship and people on a world it goes on. If only
   sleepers in a wreck are left it ends, and says so. *Not taken:* the wreck
   wakes one of them, who tries to make her a ship again alone.
6. **A colony that has no ship** gets no help. It builds one at a shipyard, and
   play will show whether that is too hard. Even a wreck right overhead is out
   of reach until then. *Not taken:* something comes now and then, such as a
   derelict found close by, or a passing ship that trades.
7. **Losing is built before hostile ships start fights.** Until then a ship is
   only lost in a fight the player chose. *Not taken:* hostile ships first.
8. **A rival's ship that was finished off can be reclaimed too.** She comes
   with no hull, a dead drive and a dozen holes, the price for not having to
   fight her crew aboard. *Not taken:* a rival's wreck is just salvage.
9. **A wreck's FTL drive is dead,** for both kinds, as a derelict's is. She
   flies slowly until a drive is built. *Not taken:* the player's own drive is
   only damaged, and a rival's flies under its own.
10. **Nobody else gets to a wreck first.** She waits, with the people in her,
    for as long as it takes. *Not taken:* after some weeks others may strip her
    or take her.

**To be watched in play** (the coordinator's notes, not the owner's; shown to
the owner before they approved):

- *Decision 8:* finishing a crippled ship and then claiming the wreck skips
  the fight aboard, which matters most against greys, who never surrender. It
  makes shooting the cheaper way to take any ship.
- *Decision 5:* losing the last ship with everyone awake dead ends the run,
  even though a wreck full of sleepers, which could be reclaimed, exists.

## The build of stage 3

Piece 1 started on the owner's word (2026-12-28: "Merged, start piece 1").
Three pieces, each played
and merged before the next. The order is smallest first, and each works if
the next never comes. By the table in `CLAUDE.md`, each has the quick checks
while it is built, and `make test` and `make vmtest-all` once, before it
merges.

1. **A run that goes on with no ship.** The 17 places. The end of the run
   asked everywhere and counting every ship's sleepers. A ship of the player's
   taken out of the game cleanly, by a debug command only.
   *Play it:* found a colony, lose the ship by the command, save and load,
   build a ship and launch her.
   *Costs:* `make vmtest-check`. No soak, no save change.
   *Worth having alone:* it mends the end of the run for two ships (3 in the
   list).
2. **Finishing a ship, and the wreck.** "Finish her", how a ship breaks up,
   what it does to the faction, Legends. Claiming the wreck is the claim that
   is built, with a dead drive.
   *Play it:* cripple a grey scout, finish her, claim the wreck and mend her.
   *Costs:* save version 18. No soak.
   Started on the owner's word (2026-12-30: "Merged, start piece 2"); built, see
   "As built (stage 3, piece 2)".
3. **Losing yours.** The clock, holding her, the pods, the popup; your ship
   becoming a wreck, and coming back as herself when claimed; the end screen,
   the manual's paragraph.
   *Play it:* fight a warship with two people up; then with six and metal.
   Lose her, build a small ship at the colony below, reclaim her and wake the
   sleepers.
   *Costs:* save version 19. The quick soaks if it touches how people take
   work.

Piece 3 is the largest. If it proves too large it splits at the reclaiming,
but only if both parts merge together: a ship lost with no way back to the
sleepers is worse than none.

## As built (stage 3, piece 1)

Built 2026-12-29 on `claude/ship-combat-no-ship-790b0e`, from b531398.
Approved by the owner 2026-12-29 (see "The owner's answers (stage 3, piece
1)") and checked in full; ready to merge, waiting on the owner. Every text is DRAFT. No new number,
no save change (version 17), no art.

**How it plays.** Lose the only ship with people on a world and the run goes
on as their colony. The dashboard opens on its Colonies tab and says "No
ship"; the Star Map keeps the map, Locate, View and the clock; the Crew tab
lists the colonies' people. A quest on a world your people are on can be met
there, and pays into that colony. Launch a ship from a shipyard and she is
yours, over the colony, and everything a ship brings is back. The run ends
when nobody is awake anywhere and nobody asleep on any ship of yours can be
woken. Nothing in play takes a ship away yet: only the console's
`ship lose [id]`.

**The code.** `no_ship.go`: `noShipLeft` (a run that flies ships and has none;
false for hive, autonz and observer runs, so none of their guards moved) and
what such a run needs. `ship_removed.go`: taking a ship out.

### The 17 places

| | Place | Now, with no ship |
|---|---|---|
| 1 | `ensureShips` | Makes a ship only for a campaign that never had one (`ShipSeq` is 0) |
| 2 | `enterStartingOrbit` | A load brings back every world that was loaded when saved |
| 3 | `SleepersLeft` | Still the ship in view's, for the screens. The end of the run asks `runOver`, over every ship |
| 4 | `checkTotalWipe` | Asked from the dashboard too, each frame its clock runs (`stepDashboardFrame`) |
| 5 | `applyQuestReward` | Into the colony's storage where it was met; what does not fit lies on the ground at its middle, and a line says so. Star charts are of the systems near that world |
| 6 | `EvaluateQuests` | A quest on a world is met by the player's people there, read from that world's own level (`EvaluateQuestsAt`). Only with no ship |
| 7 | `encounterShip` | Nil when the ship it names is gone. Such a meeting is dropped, and answering one holds nobody |
| 8 | `headerText` | "No ship      Star Date: 4" |
| 9 | `viewLabel` | "VIEWING Gleaming Cradle · NO SHIP" |
| 10 | `shipAwayReason` | "There is no ship." |
| 11 | `NoSiteReason` | "There is no ship. Open a colony from the Colonies tab." The inventory's Current Site is the colony last on screen |
| 12 | To Ship, To Site, Escape | To Ship is not drawn. To Site and Escape open the colony last on screen |
| 13 | `shipStops`, `nextColony` | Tab goes round the colonies only |
| 14 | The Star Map's ship controls | Not drawn; "Your colonies" and their headcounts stand there. The list has the colonies first, then by name, with no fuel |
| 15 | `crewPanel.refresh` | Everyone on every colony, by colony; a frozen colony is one row; prisoners last |
| 16 | `collectSites` | No "Ship Hold" row |
| 17 | The incident popup, the Colonies tab's help | No Travel button (View, Pause and Ignore stay); the help says there is no ship and how to get one |

### Places beyond the 17

- **Sleepers found on a world** could not be woken with no ship: the pod had
  to be on the world the ship is over. Mended (`isFoundPod`, `wakeFoundPod`).
  With a ship elsewhere it is as before.
- **The dashboard's food line** named only the ship and the world under it. It
  is now the last colony's.
- **A new ship rolled the lost one's name:** the name is seeded by how many
  ships the player has, which had gone back to none. It counts those there
  have been (`newShipIndex`); names in a run that lost none do not change.
- **A claimed ship did not come into view** when taken by a party left on a
  derelict's or a boarded ship's deck with no ship, unless the player was
  watching. She does now. Such a deck counts as a colony row, so the run goes
  on.
- **A dashboard open when a ship goes** (or when the first one is gained) is
  made again: its tabs depend on there being a ship.

### The end of the run

`runOver`: nobody of the player's awake on any ship or world, and no ship of
theirs with a sleeper who can be woken. Two things follow from "can be woken"
that were not so before, with one ship too:

- a sleeper in a room with no air does not count, unless the room is closed
  and refilling: with nobody awake, nobody will patch it;
- a sleeping child does not count, as a child awake never has.

It walks the ships that are the player's. A wreck (piece 3) has no owner, so
its sleepers do not count, which is decision 5; piece 3 has only the last
screen's line about them to add.

### Taking a ship out, for pieces 2 and 3

`letGoShip(sh)` is the part piece 3 needs: she stops being the player's.

| | What happens |
|---|---|
| Everyone and everything aboard | Untouched, still on her level: the awake, the sleepers, the prisoners, the hold |
| Her entry | Kept, with no owner, no route and no order to fire |
| Her orders to her crew | Gone with her settlement |
| Meetings waiting for her, up or queued | Dropped |
| Incidents aboard | Dropped |
| A fight she is in | Ended as beaten, with its Legends line; the other ship goes on |
| The world she was over | Frozen if nobody is on it; kept in play under a colony |
| The view | The next ship in the list, or none. Her deck, if on screen, goes to the dashboard |

`RemoveShip(id)` does that and then drops her entry, so everyone and
everything aboard is gone: not dead, no grief, no graves, no Legends line. Her
level's file goes at the next save. It is refused in the guided first landing.

What piece 3 has to do itself: get people down or into pods first; kill those
with no pod in the ordinary way, before the call; keep her level and give the
ownerless entry its deck; and call it between ticks, as `settleClaims` runs,
not while the ships are being stepped. Piece 2 finishes a rival's ship, which
leaves its faction by `dropFleet`, so it calls neither.

### Where the note was wrong or thin

- `shiplessRun` is as the note says: false for a human run that lost its ship.
- The note's place 3 reads as if `SleepersLeft` should count every ship. The
  Star Map's title and the tutorial ask it about the ship in view, so it stays.
- Place 6, "a quest on a world where the player has people can be met there":
  built for a run with no ship only (question 1).

### Checks

Run: `go build ./...`, `go vet` on the two packages; the new tests, shuffled,
three times (`no_ship_test.go`, `ship_removed_test.go`); the neighbouring game
and campaign tests by name; 20 vmtest scripts, `no_ship` and `run_end_ships`
new; `race_hive`, `race_autonz`, `observer` and `ships_two` against `dev`: the
same states, and frames the same but one that `dev` also draws two ways.
Not run by the build session: `make test` in full, `make vmtest-all`, any
soak. `vmhook.go` is not touched.

The full set, run by the coordinating session on 2baf6b4 after the approval
(logs in `.claude/checks/2baf6b4/`): `make vmtest-all` 125 of 125; `make
vmtest-check` ok; `make soak`, all eight pass, every row identical to the last
run (3eb3901); `make test`, 902 game tests with one failure,
`TestSickAirCatches`. That test is flaky on `dev` too and is not this piece's:
the fault was in the test, mended on this branch (47efef1; see
`wounds_sickness_plan.md`, "As built (stage 3, piece 4: sick worlds)").

`make test` again, on 567f9aa (`.claude/checks/567f9aa/`): all 902 game tests
pass; of 185 campaign tests one failed, `TestInterceptionDeterministicPerSeed`,
again `dev`'s and not this piece's. It read the factions' data before setting
where the data is, so it passed only when another test in its process had set
it. Every campaign test was then run alone in a process of its own:
`TestRivalVesselFitted` had the same fault, and no other. Both are mended on
this branch (922870b, test files only). After: all 185 pass alone, and the
package passes shuffled ten times.

`make test` on 44ef136 (`.claude/checks/44ef136/`): 902 game and 185 campaign
tests, all passing. Only test files and docs changed between 2baf6b4 and
44ef136, so the vmtest and soak runs above stand for it.
Soaks: none should move.

### Questions for the owner (stage 3, piece 1)

1. **A quest on a world your people are on, while you still have a ship
   elsewhere.** Recommended: leave it as it is, a ship has to be there; only a
   run with no ship is different. Alternative: people there are always enough.
2. **Where a reward goes with no ship.** Recommended, and built: into the
   colony's storage, the rest on the ground. Alternative: it is kept for the
   next ship.
3. **When only children are left awake.** Recommended, and as today: the run
   ends, as a child cannot work and a world with only children stands still.
   Alternative: it goes on until the last of them dies or grows up.
4. **Sleepers shut in rooms with no air, and nobody awake.** Recommended, and
   built: the run ends, since nobody could ever wake them. Alternative: it goes
   on, with nothing the player can do.

### The owner's answers (stage 3, piece 1, 2026-12-29)

Shown piece 1, the four questions with their recommendations and
alternatives, and the three smaller choices below, and asked by the
coordinating session "Do you approve piece 1 with the four recommendations,
so I run the full set?", the owner answered: "Approve all four". That is the
owner's approval of the recommendations; the wording of each is the build
session's, not the owner's.

1. **A quest on a world your people are on, with a ship elsewhere:** a ship has
   to be there, as before. Only a run with no ship is different.
2. **A reward with no ship:** into the colony's storage, the rest on the
   ground.
3. **Only children left awake:** the run ends.
4. **Sleepers shut in rooms with no air, and nobody awake:** the run ends.

The three smaller choices, approved with piece 1:

- To Site and Escape open the colony last on screen.
- The Crew tab lists everyone on every colony.
- A meeting queued for a lost ship is dropped.

**To be watched in play** (the coordinator's note, not the owner's; shown to
the owner before they approved): *question 3,* the run ending when only
children are left awake, may read as abrupt for a story game.

## As built (stage 3, piece 2)

Built 2026-12-30 on `claude/ship-combat-wreck-7ab233`, from f9b75aa.
Approved by the owner 2026-12-30 (see "The owner's answers (stage 3, piece
2)") and checked in full; ready to merge, waiting on the owner. Every text
and number is DRAFT.

**How it plays.** A ship you have crippled lies beside yours as before. The
guns' panel now offers "Finish her". The guns go on, the panel counts "She is
coming apart: 16 of 25", and Hold fire stops it. After about four autocannon
hits she breaks up: all aboard die, a dozen more holes are torn in her, and
her wreck stays there with nobody's name on it. Beam people over, force her
airlock, search the lockers, and one of them at the helm makes her yours. She
has no hull, no air and a dead FTL drive. Send metal and fuel across on the
Ships tab, mend the first 10 of her hull, and she goes, at regular speed.

**Numbers** (`generation.json` `travel.stations.guns.fight`):

| | |
|---|---|
| `finish_hull` | 25: hull past nothing at which she breaks up. Four autocannon hits, one torpedo, seven beam lance hits |
| `wreck_holes` | 12: hull tiles torn open as she does |

**The code.** `campaign/ship_wreck.go` (`BreaksUp`, `BreakUp`),
`game/ship_finish.go` (`finishable`, `breakUp`, `tearHull`). In
`the_ship.md`, "Finishing a ship".

**Settled in the build** (approved with piece 2, 2026-12-30):

- Finishing is the ordinary order to fire, on the ship crippled in the last
  fight and still held. So it calls a Gunner, uses munitions, and is saved.
- It has no "are you sure": the panel says what it does beside the button, and
  the shots take some 1,200 to 1,500 ticks, during which it can be held.
- With any of the player's people aboard her the guns are silent.
- A ship crippled by her guns and engines, or with nobody able to fight, still
  has hull. Finishing her takes that first, then the 25.
- What was shot past nothing stays if the fire is held, also if she limps away
  and is met again (nothing mends another people's ship today).
- The last of her crew dying under the guns does not stop it, or she would
  have been a ship taken, with a living drive.
- Every hole can be reached from the helm, through rubble at worst. The
  breaking up wrecks fixtures but no store, so her hold is not lost to it; a
  hit in the fight can still wreck a locker.
- Her airlock is still locked, and forced as on any ship boarded. Its closed
  chamber keeps its air, as before.

**What it does to them.** As the note has it: the greys have one ship fewer; a
human expedition is over, and its Factions line says "lost with its ship before
it reached Ember Pit". That line is also right now for a ship taken or claimed,
which had the same fault. The factions' daily step is not changed.

### Where the note was wrong or thin

- **"That a ship is a wreck needs no mark of its own: no owner and no hull say
  it."** They do not. A ship crippled by her hull, then boarded and her crew
  killed, has no owner and no hull either, and flies under her own drive. So
  `Ship.Wreck` is saved. It goes when she is claimed; `needs_drive`, set as she
  breaks up, stays.
- **"No air until they are patched"** came for nothing: a rival's hull is one
  room for air, so one hole empties her. It also means she has no air until the
  last hole is patched.
- **"To be whole: 50 metal"** is a 100 hull's. A scout's 60 takes 30, a
  warship's 110 takes 55.

### Decision 8 in practice

*Finishing* (measured: grey scouts of 3 and warships of 8, 8 ships each, one
autocannon): 4 shots, 4 munitions, 1,220 to 1,500 ticks, no risk to anyone.
Then 13 to 21 holes, 26 to 42 metal.

*Boarding* (measured: the same ships, parties of 2 and 4 against 3, of 4 and 9
against 8, put inside the hull with no orders, 5,000 ticks, 32 boardings):
nobody of the player's died, and one at most was down. Most of the greys were
still alive, standing where they were. This is a poor picture of a played
boarding: nobody went for the helm, and a party has to come through the
airlock.

So on these figures the fight aboard costs little, and finishing her costs the
drive (40 metal, 20 crystal, 10 radioactive material and parts, after
research) and some 24 metal in holes. What finishing really buys is not having
to bring more people than she has crew: one person is enough for a warship of
eight. The coordinator's worry holds for people, not for materials.

### Checks

Run: `go build ./...`; `go vet` on the two packages; the new tests
(`ship_finish_test.go`, `ship_wreck_test.go`) each alone in its own process,
and shuffled; some 200 neighbouring game tests and the campaign's fight,
claim, interception and rival tests, shuffled; `make vmtest-check` (`vmhook.go`
is touched); 20 vmtest scripts, `ship_finish` new, all passing.
Not run by the build session: `make test` in full, `make vmtest-all`, any soak,
`history-dump` (not called for: the daily step is not changed).

The full set, run by the coordinating session on ef01522 after the approval
(logs in `.claude/checks/ef01522/`): `make test`, 909 game and 188 campaign
tests, no failure; `make vmtest-all` 126 of 126; `make vmtest-check` ok; `make
soak`, all eight pass, every row identical to the last run (2baf6b4). Only docs
changed after ef01522.

**Open, a small fix waiting on the owner's word** (older than this piece): the
guns' panel is drawn over the ship's alerts and hides the left end of a long
one, such as "HULL BREACH x1 - PATCH ORDERED". The panel is 460 pixels wide and
centred, to x 806; an alert reaches left to 736. Moving the panel left aboard a
ship would mend it.

Save version 18: `Ship.HullPast`, `Ship.Wreck`, `RivalExpedition.LostDay`. An
older save is refused with the usual line, "start a new expedition".

**Art.** None made. Stand-ins: the hole, scorch and wreckage tiles, and the grey
ship marker. Wanted: a broken-hull marker for the Star Map, a sound for a ship
breaking up.

**For piece 3.** `HullPast` counts for any ship, the player's too once
something may hit her with no hull. `Wreck` and its Star Map row, tag and claim
line are any ship's. `tearHull` holes any deck with a helm. `killAllAboard`
is not for the player's ship: it empties the pods.

### Questions for the owner (stage 3, piece 2)

1. **Should finishing her ask first?** Recommended, and built: no. The panel
   says what it does, and it can be stopped until the last shot. Alternative:
   an "are you sure", since her crew die and her drive is lost.
2. **Is the price of a wreck right?** Recommended: leave it, and watch it in
   play. Alternative: more holes, or hull that costs more to mend on a wreck,
   so that boarding is clearly the better way to take a ship.

### The owner's answers (stage 3, piece 2, 2026-12-30)

Shown piece 2, the two questions with their recommendations and alternatives,
the measurements on decision 8 and the small choices, and asked by the
coordinating session "Do you approve piece 2 with both recommendations, so I
run the full set?", the owner answered: "Approve both". That is the owner's
approval of the recommendations; the wording of each is the build session's,
not the owner's.

1. **Finishing her does not ask first.**
2. **The price of a wreck stays as built,** to be watched in play.

The small choices, under "Settled in the build", are approved with it.

**The coordinator's note, not the owner's** (shown to the owner before they
approved): the real check on finishing comes in stage 2, when ships fire back
and four unanswered shots stop being free.

## As built (stage 3, piece 3)

Built 2026-12-30 on `claude/ship-combat-losing-yours-b98ae4`, from 05d7ecc.
Approved by the owner the same day (see "The owner's answers (stage 3, piece
3)"), and merged on `dev` 2026-12-31 (7522bdb). Not split; a
lost ship can be reclaimed. Every text and number is DRAFT.

**How it plays.** Lose the last of your hull in a fight and a popup says your
ship is coming apart: four hours, 50 seconds at normal speed. The clock stops
in a pause, and is on the screen wherever you are. Somebody goes straight to
mending her, and the first 10 hull saves her. While she holds you can beam
people and cargo down, or across to another ship. At the last everyone aboard
runs for a pod. Then she breaks up. Whoever is awake dies; the sleepers stay
asleep in her wreck, marked on the Star Map. You go on from another ship, or
from your colonies. Bring people back to the wreck and one of them at her helm
has her again, as she was: her name, her hold, her stations, her damage. Mend
some hull, patch the rooms, wake your people.

**How a player gets there today.** Only by choosing Fight at Contact. A
warship beats a ship with one gun nearly every time, so: meet one, fight, do
not break off, and have no metal aboard.

**Numbers** (`generation.json` `travel.stations.guns.fight`): `apart_ticks`
3,000; `pod_ticks` 500 (how long before the end they run); `wreck_holes` 12, as
a rival's. In code: another is tried after 350 ticks of no progress
(`holdPatience`).

**The code.** `campaign/ship_lost.go` (`LoseShip`, `Reclaim`),
`game/ship_lost.go` (the clock, holding her, the pods, the loss),
`game/ship_notice.go` (the popup). In `the_ship.md`, "Losing the player's
ship".

### How often the crew save her

*Measured* (`TestHoldTable`): a colony ship with one gun, fresh from her
first fight, beaten by a warship, ten seeds a row.

| Awake | Metal aboard | Saved | Ticks |
|---|---|---|---|
| 1 | yes | 10 of 10 | 612 to 922 |
| 2 | yes | 10 of 10 | 612 to 922 |
| 6 | yes | 10 of 10 (19 of 19 on more seeds) | 582 to 1,392 |
| 9 | yes | 10 of 10 (19 of 19) | 592 to 2,322 |
| 12 | yes | 10 of 10 | 522 to 912 |
| 2, 6, 9 or 12 | none | 0 of 10 each | |

So metal decides it, not how many are up: 5 metal and one person on their
feet. The note measured 6 of 8 with two awake, over eight meetings a row, a
crew worn by the fights before. With the order alone and nobody put to it, as
the note has it, two awake also saved her 10 of 10 (to 1,892 ticks). See
question 1.

### Settled in the build

- **Somebody is put to it.** Repair Hull is ordered, and one person called to
  it before patching. Two in one doorway could change places for ever (one
  seed in twenty, she was lost with metal aboard), so another is then tried.
  Taking the order back stops it.
- **The game goes back to normal speed** as it begins: at the fastest it would
  be four seconds.
- **The popup** also says when nobody is anywhere else, so that the run would
  end with her.
- **Those down are carried to a pod** if somebody is on their feet. A robot,
  a prisoner, and one who dreads the pods has none.
- **Pods.** The note's four in twelve who found none: their pods were behind
  rubble never dug out. The alert counts them ("NO POD FOR 4"). People were
  also sent to a pod in a room with no air, which refused them; it is now
  passed over.
- **Her own wreck is boarded in her start room,** not at the airlock, and a
  party may use her hold and racks before it has the helm.
- **Her bridge may be behind rubble** still. Then a Miner has to dig first.
- **No store is wrecked,** as with a rival's wreck, so her whole hold is there.
- **Waking** needs air in the start room too, but not with nobody awake
  aboard: nobody else could ever patch it, and the run would end.
- **A save made before the loss** still has her whole: the wreck has a file of
  its own (`wreck_<id>.json.gz`).
- **Not in the guided first landing:** no clock runs, as before.

### Where the note was wrong or thin

- "Rooms have no air until patched" is so while she is a wreck. Hers again,
  her rooms close off from one another, and those with no hole of their own
  fill by themselves.
- The four things today's claim would do to her are true, and go by keeping
  her settlement's name: her racks, her hold and what was built aboard are
  owned by it.
- "That she is a wreck needs no mark" was wrong already in piece 2. Here a
  second mark, `Ship.Lost`, says she was the player's.

### On decision 5

The coordinator's worry shows at once. With no colony, everyone running for
the pods lives, and that ends the run: "30 still sleep aboard the wreck of the
Hollow Courier", all thirty alive and unhurt, nobody dead. It is the usual end
of a ship lost early, unless the player sends somebody down. The popup now says
so while there is time. See question 2.

### Checks

Run: `go build ./...`; `go vet` on the two packages; the new tests
(`ship_lost_test.go`) each alone in its own process, and three times shuffled
with the fight's and the finishing's; some 390 neighbouring game tests by name
and the campaign's ship, fight, claim and faction ones, shuffled; the other
packages; `make vmtest-check` (`vmhook.go` is touched); 15 vmtest scripts,
`ship_held`, `ship_lost` and `ship_lost_all` new, all passing.
Not run: `make test` in full, `make vmtest-all`, any soak, `history-dump` (the
daily step is not changed).

Soaks: none should move. `internal/workerai` is not touched, and everything
here waits on a ship of the player's beaten in a fight, which no soak has. The
one change outside a fight is which pod someone is sent to when a room aboard
has no air.

Save version 19: `Ship.Apart`, `Ship.Lost`, `Ship.Asleep`. An older save is
refused with the usual line, "start a new expedition".

**Art.** None made. Stand-ins: the hole, scorch and wreckage tiles, the grey
ship marker, the plain popup. Wanted: a broken-hull marker for the Star Map,
one that tells yours from a rival's; a picture for the two popups; an alarm for
the countdown and a sound for her breaking up.

**Seen, not touched** (older): with two ships, the "ABOARD ..." label is drawn
over the top alert, as the guns' panel is.

### Questions for the owner (stage 3, piece 3)

1. **Is she too easy to save?** With 5 metal aboard and one person up she was
   saved every time. Recommended: leave it, and look again in stage 2, when
   fights come to ships with nobody up and crews already hurt. Alternative:
   make it harder now, with more metal or more work for the first of the hull.
2. **When everyone reaches a pod and you have nobody elsewhere, does the run
   end?** Recommended, and built, as decided: yes, and the popup warns of it.
   Alternative: the one the note set aside, that the wreck wakes one of them,
   alone, to try to make her a ship again.
3. **Do you beam straight into your own wreck?** Recommended, and built: yes,
   into her start room, as you always come aboard her. Alternative: outside
   her airlock, which is forced, as on a rival's wreck.

### The owner's answers (stage 3, piece 3, 2026-12-30)

Shown piece 3, the three questions with their recommendations and
alternatives, and how often she is saved, and asked by the build session "Do
you approve piece 3 with all three recommendations?", the owner answered:
"Approve all three". That is the owner's approval of the recommendations; the
wording of each is the build session's, not the owner's.

1. **She stays as easy to save as built,** to be looked at again in stage 2.
2. **The run ends** when everyone is in a pod and nobody is elsewhere; the
   popup warns of it.
3. **You beam straight into your own wreck,** into her start room.

## Stage 2: they open fire (design note, 2026-12-31)

Status: decided 2027-01-01, not built. The owner approved all eleven
recommendations (see "Decisions on stage 2 (owner, 2027-01-01)"). Code read
on `dev` at 7522bdb. The wording is the design session's, not the owner's. Names, texts and
numbers are DRAFT. Figures marked *measured* come from throwaway tests, since
deleted; "How it was measured" says how.

**In one paragraph.** A hostile ship that catches you opens fire, with her
guns already loaded. You still choose first, at Contact, wherever you are
looking. In flight that is what happens when Evade fails. At rest, a grey ship
now and then comes looking for one of yours, seldom, never in the first weeks,
and seen coming if you have a scanner. A fight you do not watch is played by
your crew all the same, and they break off by themselves when it goes badly.
Losing her is made a real risk, which today it is not.

### What the code says

1. **A failed Evade costs nothing.** `AnswerEncounter` marks it "caught" and
   puts the two ships side by side, as Board does. Nobody goes across, nobody
   fires, and the player may fly off the next moment (*measured*: everyone
   asleep, no fuel aboard, 5,000 ticks beside a warship: no hull lost, free to
   leave). The line says "prepare to board", and nothing follows it. "A failed
   Evade ends with the player boarding them" ("What exists today") is so only
   if the player then sends people.
2. **Breaking off is a free Evade.** Both fail by the same chance, 0.1, 0.25 or
   0.45 by the other's tier. A try takes 300 ticks, and her guns begin to load
   only 500 ticks into a fight, so her first shot comes 650 ticks in at the
   earliest. The first two tries are over by then (*measured*, 126 fights
   broken off at once: whoever got away on the first try had all her hull).
   If a failed Evade only began a fight as fights begin now, it would be a
   second free roll.
3. **Fuel does not matter to either.** Both take "what there is of it": a ship
   with none evades as well as a full one. A Pilot helps breaking off (0.15)
   and not evading.
4. **Hostile ships are hardly ever met** (*measured*). Of the trips of 40 fuel
   or less between any two worlds:

   | Rivals | Hostile ship met, day 30 | Day 60 | Day 100 |
   |---|---|---|---|
   | 1 (the default) | 0.6 in 100 | 1.4 | 2.0 |
   | 4 (the most) | 2.1 | 5.2 | 5.6 |

   `factions.md` counts 12 to 20 jumps in a hundred days. So in most default
   games a player would meet none in that time. Only 18 default runs in 60 have
   greys at all, and of those with ships only the greys are hostile from the
   start.
5. **A ship at rest is never attacked, nor would be.** Meetings are looked for
   only as a ship leaves (`WorldManager.leave`). And rivals keep away: a ship
   choosing where to go passes over every world that is loaded
   (`shipCandidates`), which is every world the player's people are on or the
   ship in view is over. *Measured:* 120 runs of a hundred days with the ship
   over the landfall: not one hostile ship came within meeting range (6).
   So "a ship in orbit can be attacked by one that arrives" (Design, 1) does
   not come about by itself. Something has to send her.
6. **A fight out of sight is already played in full.** Every ship of the
   player's is always loaded and steps every tick, seen or not, and the other's
   deck is loaded with the fight (`TickBackground`, `stepFight`). The plan's
   "resolved from the two ships' numbers" (Design, 8) solves a problem that is
   not there.
7. **"Cannot come" does not arise either.** Contact stops the clock and shows
   on any level and on the dashboard. Looking at another ship is instant.
8. **One fight at a time for the whole campaign** (`Campaign.Fight`). Another
   ship's meeting waits in the queue, but time does not: the ship she met flies
   on and may have landed by the time it is answered.
9. **A ship with no gun cannot break off.** The button is in the guns' panel,
   which opens on a gun, and with none aboard is cut short before that button.
   Four of the five vessels start with no gun, so this is most players.
10. **A meeting on the way to a gate is lost** (*measured*). `arrive` puts a
    meeting to the player at a world or a derelict, not at a gate or in other
    empty space. Harmless while meetings are; not once they are fights.
11. **Speed.** A fight begins at whatever speed the player had. At the fastest
    (12 times) a warship has a hull at nothing in 3.4 seconds.
12. **Nothing in the code keeps the guided first landing from meeting a ship.**
    The stage 1 note says that it "meets nobody"; that is luck, though very good
    luck (*measured*: no meeting on the first trip of 120 ordinary runs).
13. **The greys' own ships, flown by the player,** have no guns, and their crew
    have no jobs to be called to: nobody would patch, mend or hold her.

### 1. A failed Evade becomes a fight

- **Exists:** Contact, the roll, the fight, one-click waking for Fight.
- **Missing:** 1, 2 and 9 above; waking for an Evade that fails.
- **Recommended: caught by a hostile ship, the fight begins at once, with her
  guns loaded.** One gun fires at once, a warship's second soon after.
  - *Before:* Evade's line names who is woken if it fails, as Fight's does:
    still one click. The odds are said in words, not left unsaid as now.
  - *After:* she comes into view at normal speed with the panel open. The
    player may fire, aim or break off. With no gun the panel has Break off
    and says why there is nothing else. No surrender: there is nobody to
    surrender to until stage 4.
  - *Not caught by:* a neutral ship. She has no reason to; Evade then always
    works. (Today it rolls.)
- **What the first shot does** (*measured*, 14 meetings a cell, everyone asleep
  and two woken; hull left is lowest, middle, highest):

  | Two woken | Scout | Freighter | Warship |
  |---|---|---|---|
  | Break off at once, as built: hull left | 100, 100, 100 | 92, 100, 100 | 52, 100, 100 |
  | **She fires first:** hull left | 84, 92, 92 | 76, 92, 92 | 28, 84, 84 |
  | Fight for her hull, as built: beaten | 0 of 14 | 4 | 14 |
  | **She fires first:** beaten | 0 | 13 | 14 |
  | Her guns, then her engines, as built: beaten | 0 | 0 | 12 |
  | **She fires first:** beaten | 0 | 1 | 14 |

  So being caught costs a shot or two of hull to a player who runs, and an
  equal ship can still be answered by aiming at her guns.
- **Alternative:** the fight begins as one the player chose does. Fairer to a
  sleeping crew, but it is nearly the free second roll of point 2.
- **Whose:** the owner's, question 1. That a Pilot helps Evade as it helps
  breaking off, and that fuel stays as it is, are the build's.

### 2. Which hostile ships start fights, when, and how often

- **Exists:** meetings in flight, at the rate of point 4. Stances: the greys
  are hostile; a human expedition turns so if the player lands on ground it
  holds, or fires on it; one of the player's own group never does.
- **Missing:** anything that brings a hostile ship to one at rest.
- **Recommended, three rules,** for a human crew's ship. The player's own grey
  ship is left as she is (point 13): her meetings end as today.
  1. **Only a hostile ship,** never a neutral one. Nobody turns hostile by
     this stage.
  2. **Always through Contact.** In flight or at rest, the player gets the
     popup, the clock stopped, before a shot. She fires if Evade fails.
  3. **The greys come looking.** When a grey ship sets out from within 50 of
     a ship of the player's at rest, now and then she makes for that ship
     instead. She is on the Star Map if the scanner reaches her. If the ship
     has gone when she arrives, she goes on with her own errands. One hunt at
     a time; the same ship is left alone for 20 days after one.
- **How often.** *Measured:* where greys live within 50 of the landfall (8 of
  the 60 default runs, 21 of 60 with four rivals), one sets out some 13 times
  in a hundred days in a default run. One in six makes about **two hunts in a
  hundred days** there, and none elsewhere. A hundred days is about eight
  hours at normal speed, under one at the fastest. The player who spreads out
  comes nearer to them.
- **Why not the human expeditions:** each is one ship with a mission of its
  own. A hostile one fires when met. Hunting would end it, or the player.
- **Alternatives:** (a) meetings only. Little work, but by point 4 few players
  would ever see this stage. (b) A wider meeting range: 20 instead of 6 gives
  5 trips in 100 at day 100 with one rival, and does nothing for a ship at rest.
- **The daily step.** Recommended: it is not changed. The hunt is looked at by
  the world manager just after it, once a day, with a roll of its own, and
  only turns a ship that has just set out. So `history-dump`, which has no
  world manager, should come out the same to the byte. The comparison is owed
  all the same, once, to show it. If the build finds the hunt has to go inside
  `stepShip`, that is a change to how factions live, and is reported as one.
- **At a colony:** the ship is attacked, never the ground (decision 6 of
  2026-12-02). A landing party stays down until it is over, since nobody
  crosses in a fight. A colony with no ship over it is not hunted.
- **Whose:** the owner's, questions 2 and 3. The rest is the build's.

### 3. What she does in a fight she started

- **Exists:** guns by class, slower as her crew are hurt; every shot lands
  anywhere aboard; she runs at a quarter of her hull or with no guns; crippled
  as stage 1 has it. When the player's hull is gone "the warship leaves you to
  it".
- **Recommended:** all of that stays, whoever began it. She does not aim. One
  who came looking and got away, or was left behind, goes back to her errands,
  holed as she is.
- **A beaten ship is left.** *What she wants* is to drive the player off, until
  stage 4 lets her want the ship, the hold or the people. What is lost
  meanwhile is hull, metal and time, and the ship herself if the crew cannot
  hold her.
- **Alternative: she fires on** until the ship breaks up. She needs four hits
  past nothing (`finish_hull`), by her numbers 600 ticks for a warship and
  1,200 for a freighter, against 501 to 981 for the first hull to be mended
  (below), and always too soon if section 6's 40 is taken. Against a warship
  that is a coin toss at best, with nothing for the player to do.
- **Tribute** (Design, 7, "called off") is left out: it wants somebody to
  bargain with, which is parley with a hostile people.
- **Whose:** the owner's, question 4.

**A mothership** (question 5). She cannot be fought (stage 1, question 9), and
catches 7 in 10 who try to evade. By point 1 that is harmless, so the
strongest ship there is would be the only one that never fires.
*Recommended:* she fires, with guns by number like any class, and the player
can only break off; her hull is still past these guns. *Alternative:* as
today, nothing. She is met only by going to where she lies.

**Board at Contact** (question 6). The stage 1 note left it "to look again in
stage 2, when a hostile ship fires at those who come close". Today it is free,
against ships that then do nothing. *Recommended:* it stays, and a hostile ship
fires each of her guns once as the player closes; then she is held, as now.
That is 8 hull, or 16 from a warship. *Alternative:* no Board at Contact
against a hostile ship: cripple her first. That would also leave no way at all
to take a mothership.

### 4. A ship out of sight

- **Exists:** points 6, 7 and 8. Fight brings the ship into view.
- **Recommended:**
  - **Called:** Contact, which names the ship with more than one. It works from
    a colony, another ship or the dashboard.
  - **It is played, not worked out from numbers.** Stay away and it goes on.
    The header of any screen says "THE HERON IS UNDER FIRE - HULL 60", as it
    does for one breaking up.
  - **Left to the crew, they break off at half hull,** by themselves, and try
    again until it works. A switch in the panel, on for a fight nobody is
    watching, off for one the player goes to. It stops at that: no choosing of
    aims, no waking. *Measured* with her first shot, two woken, aiming at her
    guns: against a freighter 7 broke off, 6 times she left, 1 crippled, none
    beaten; against a warship 11 broke off and 3 were beaten.
  - **Asleep:** the one click at Contact wakes two. Nobody is woken without it.
    Told to carry on with everyone asleep, she is beaten in 2,450 ticks by a
    warship, 4,400 by a freighter, 8,300 by a scout, every time. Breaking off
    takes somebody awake (today it does not; the build's).
  - **Nobody aboard, awake or asleep:** she is passed over. There is nobody to
    fire, run or be hurt, and taking an empty ship is stage 4.
  - **Two ships at one place:** the one hunted fights; the other watches, and
    is open to people beamed across only before or after. Fighting together is
    stage 5.
- **Alternative** to playing it: the plan's numbers. It would be a second set
  of rules to keep in step with the first, for no gain (point 6).
- **For the build:** a waiting meeting must hold the ship that was met, or be
  dropped if she has gone (point 8).
- **Whose:** the owner's, question 7. Numbers against playing it is settled by
  the code, unless the owner wants it otherwise.

### 5. Fairness and warning

- **What protects a new player today:** the opening trip met nobody in 120
  runs, and no hostile ship came to the landfall. Most first weeks are safe
  because the greys are far off, not by any rule.
- **What does not:** four vessels of five have no gun, and one takes Ship
  Gunnery (350 ticks of research from nothing, 20 metal, 6 crystal). With the
  FTL drive down there is no power for guns.
- **Recommended:**
  - **No hunt until 20 days after the FTL drive is mended,** and none in the
    guided first landing, where no ship is met at all (point 12).
  - **An unarmed ship can always run.** By the first table she loses a shot or
    two; at the worst, five tries from a warship, she kept 28 hull.
  - **Warning of a hunt:** with a scanner (40 at the first level, which most
    hunts from 50 come through), a line and the news: "A grey warship is making
    for the Patient Heron: 3 days." Time to leave, to wake people, to bring
    metal aboard. Without one, Contact is the warning. It gives the scanner
    something to do.
  - **Contact says what is at stake:** who is woken, that she may be lost, and
    when there is no metal aboard to hold her with.
  - **A fight sets normal speed as it begins.**
- **Alternative:** no grace, and the first hunts fall where they fall. In the
  8 default runs above the first grey ship set out near the landfall on day 1
  to 94, four of them by day 2.
- **Whose:** the owner's, question 3, with how often.

### 6. Looking again, as promised

**Is she too easy to save?** (stage 3, piece 3, question 1.) Yes, as things
stand. *Measured* over 14 meetings a cell: a ship with everyone asleep through
the whole fight, beaten, then **one** person woken: saved 42 of 42, in about
500 to 980 ticks of the 3,000, whoever beat her. Two woken by Fight, worn by
it: 30 of 30. Every vessel starts with 40 metal or more. So a player who answers the
popups cannot lose a ship, and what stage 3 built would hardly be seen.

What it would take, beaten by a warship: the ticks until so much hull is back
(least, middle, most) and how many of 14 are in time.

| Hull that holds her | Metal | One woken after | Two woken by Fight | Six awake |
|---|---|---|---|---|
| 10 (as built) | 5 | 501, 591, 981: 14 | 611, 701, 861: 14 | 621, 721, 1,391: 14 |
| 30 | 15 | 1,491, 1,771, 2,671: 14 | 1,691, 1,981, 2,451: 14 | 1,701, 2,051, 2,711: 14 |
| **40** | 20 | 1,981, 2,361, 3,521: 9 | 2,231, 2,621, 3,241: 13 | 2,241, 2,801, 3,351: 12 |
| 50 | 25 | 2,441, 2,901, 4,291: 8 | 2,731, 3,211, 3,971: 2 | 2,741, 3,441, 3,951: 3 |

- *Recommended:* **40.** A crew with metal saves her in 34 of 42; it takes four
  orders and 20 metal, so the player can see it going well or badly and send
  people off in time. The alert counts it: "HOLDING HER: 20 OF 40". Once held
  she keeps the 40. *Alternatives:* leave it at 10; or a shorter clock, which
  has to be under 1,000 ticks, 16 seconds, before it matters at all.
- Only a ship beaten in a fight. A wreck reclaimed still flies with her first
  10.
- Question 8.

**Finishing a rival, then claiming the wreck** (stage 3, decision 8). The
coordinator's note expected the check here, "when ships fire back and four
unanswered shots stop being free". They do not stop: only a ship already
crippled can be finished, her fight is over, and she fires at nobody, whoever
began it. So this stage changes nothing about it. It still costs 4 munitions
and 1,220 to 1,500 ticks, then the drive and 26 to 42 metal of holes (measured
in piece 2). *Recommended:* leave it until stage 4, when her crew mend: then a
ship being finished can get a gun working again, which is the price that is
missing. *Alternative:* dearer wrecks now. Question 9.

**The run ending while a wreck of sleepers exists** (decision 5). It will come
up more: a hunt can find an only ship with no colony. By the table, with 40
hull wanted, about one beaten crew in five would not hold her. *Recommended:*
it stays as decided. The popup says beforehand that the run hangs on her, and
at rest over a world there is always somewhere to send one person, who keeps
the run going. *Alternative:* the one set aside twice, that the wreck wakes one
sleeper. Question 10.

### 7. What it would move

- **Tests:** those of interception (a failed Evade is "boarded" in several),
  of the fight's start and of holding her. New: caught armed and unarmed; a
  neutral never catches; a meeting at a gate; the hunt, its grace and its
  rate; a fight unwatched; a queue whose ship has gone.
- **vmtest:** `factions_intercept` (Board against a mothership now costs hull),
  `ship_fight_lost`, `ship_held` and `ship_lost` (the 40) change. To watch:
  `ship_fight`, `ship_claim`, `rival_expedition`, `prisoners_surrender`,
  `ships_two`, `ships_travel`, `ships_route`, `remote_command`. New: caught
  with no gun; hunted while looking elsewhere. A debug command for a hunt
  touches `vmhook.go`, so `make vmtest-check`.
- **Soaks:** none has a fight. The colony soaks seed no rivals, and observer
  and race runs, the greys' too, are left out of this stage (point 13). None
  should move. The hunt's numbers sit best in `data/factions.json`, which by
  the table in `CLAUDE.md` calls for the quick soaks, once.
- **`history-dump`:** once, for the hunt (section 2).
- **Saves:** 19 to 20 with the first piece that saves something (who began the
  fight, the crew's order to break off), 21 with the hunt.
- **Art:** nothing is required. Would help: a Star Map marker for a ship making
  for yours. The alarm is on the list already.
- **Text, all DRAFT until the owner writes it:** Evade's line, "caught", the
  panel with no gun, the header under fire, the warning of a hunt, Contact for
  one who came looking, Legends (she attacked you; you beat her off), and in
  the Field Manual "Ship fights" (as long as its page is tall, so a page of its
  own for being attacked) and a line in "Losing your ship".
- **Other text to put right:** `factions.md`, "Interception".

### 8. The guns' panel over the alerts

The panel is 460 wide and centred, from x 346 to 806. An alert reaches left to
736. Both are on screen all through a fight. *Recommended:* yes, in the first
piece: aboard a ship the panel stands at x 268, so it ends at 728 and clears
the build sidebar (217). Nothing is resized. The tutorial's panel is there too,
but no fight can start in it. The "ABOARD ..." label over the top alert with
two ships goes in the same change. *Alternative:* leave it; the player shuts
the panel to read them. Question 11.

### 9. What is left for later

- **Stage 4:** her boarding a ship with nobody up, taking a beaten or an empty
  one, taking people or cargo; mending her guns and holes; surrender, by either
  side; what finishing a ship should cost.
- **Stage 5:** two hunters at once; the player's other ships there joining in;
  more than one fight at a time.
- **The Captain:** who decides when the player does not. Stage 1's note thought
  that note "best written before" this stage, "or with it"; the owner's "after
  ship combat" (2026-12-21) stands. The one standing order here, break off at
  half hull, is the crew's and is all of it.
- **Civilizations:** tribute, and hostile peoples who can be talked to.

### How it was measured

- *Meetings:* 60 galaxies (seeds 1 to 60), medium, one and four Random rivals,
  stepped by the day with the landfall held as loaded; `DetectInterception`
  asked for every pair of worlds within 40 at days 30, 60 and 100, some 38,600
  trips a figure; passes looked for four times a day.
- *Hunts:* the same, 200 days; each time a grey ship set out, how far from the
  landfall.
- *Fights:* the scene `TestFightTable` uses (colony ship, one autocannon, 40
  munitions, metal aboard, a human rival across the jump), seeds 12 to 27 less
  two whose rival had gone. Breaking off "as built" was run with no gun aboard,
  "she fires first" with one; it makes no odds in so short a fight. "She fires
  first" set her guns loaded, half a load apart. The hull that holds her: the same crew kept at it, its order given
  again after every 10, counted by the clock.
- *Not measured:* a grey ship's own deck, a second ship, any played game.

### Where the plan and the brief were wrong or thin

- Points 1, 5, 6, 7, 10 and 12 above, against "What exists today", Design 1 and
  8, and the stage 1 note.
- **"Look again in stage 2"** in the stage 1 note is about Board at Contact,
  not about how a fight ends.
- **The check on finishing a ship** does not come in this stage (section 6).
- The "first days" need less protection from meetings than expected, and the
  stage needs a way for ships to meet at all.

## Questions for the owner (stage 2)

**Answered** (2027-01-01): all eleven as recommended. See "Decisions on stage
2 (owner, 2027-01-01)". The questions as they were put:

1. **When Evade fails against a hostile ship, does she get the first shot?**
   *Recommended:* yes: the fight starts with her guns loaded. *Alternative:* it
   starts like one you chose, and then you nearly always slip away unhurt.
2. **Do grey ships come looking for you?** Meetings by chance are so rare that
   most games would never see a hostile ship open fire. *Recommended:* yes, the
   greys only, and always with Contact before a shot. *Alternative:* only the
   ships you happen to meet.
3. **How often, and from when?** *Recommended:* about twice in a hundred days
   where greys live near, never until 20 days after the drive is mended.
   *Alternative:* once in a hundred days, or no days of grace.
4. **Does she leave once your hull is gone?** *Recommended:* yes, as now, until
   she can board you in stage 4. *Alternative:* she fires on, and a warship then
   destroys you at least as often as not.
5. **What does a mothership do when she catches you?** *Recommended:* she fires
   and you can only break off. *Alternative:* nothing, as today.
6. **What does Board at Contact cost against a hostile ship?** *Recommended:*
   each of her guns fires once as you close. *Alternative:* you cannot board
   until she is crippled.
7. **What does a crew do in a fight you are not watching?** *Recommended:* they
   fight it, and break off by themselves at half hull; you can switch that off.
   *Alternative:* they fight on until you say otherwise.
8. **Should your ship be harder to save?** Today one person and 5 metal save
   her every time. *Recommended:* yes, 40 hull has to be mended in the same 50
   seconds, for 20 metal: about four in five are saved. *Alternative:* leave it.
9. **Does a finished rival's wreck stay as cheap as it is?** *Recommended:* yes,
   until stage 4 gives her crew a way to answer. *Alternative:* a dearer wreck
   now.
10. **Does the run still end when only sleepers in a wreck are left?**
    *Recommended:* yes, as decided; the popup warns you while you can still send
    someone off. *Alternative:* the wreck wakes one of them.
11. **Is the guns' panel moved off the alerts now?** *Recommended:* yes, in the
    first piece. *Alternative:* later.

## Decisions on stage 2 (owner, 2027-01-01)

Shown the eleven questions with their recommendations and alternatives, and
the coordinating session's line "I agree with all eleven recommendations", the
owner answered, in full: "I agree".

That is the owner's approval of the recommendations. The wording of each below
is the design session's, not the owner's. Numbers and texts stay DRAFT.

1. **When Evade fails against a hostile ship** the fight begins at once, with
   her guns loaded. *Not taken:* it begins as a fight the player chose does.
2. **Grey ships come looking for the player,** the greys only, and always with
   Contact before a shot. *Not taken:* only ships met by chance.
3. **How often, and from when:** about twice in a hundred days where greys live
   near, and never until 20 days after the FTL drive is mended. *Not taken:*
   once in a hundred days, or no days of grace.
4. **She leaves once the player's hull is gone,** as now, until she can board in
   stage 4. *Not taken:* she fires on.
5. **A mothership that catches the player fires,** and the player can only break
   off. *Not taken:* nothing happens, as today.
6. **Board at Contact against a hostile ship** costs one shot from each of her
   guns as the player closes. *Not taken:* no boarding until she is crippled.
7. **In a fight the player is not watching** the crew fight it, and break off by
   themselves at half hull; the player can switch that off. *Not taken:* they
   fight on until told otherwise.
8. **The player's ship is harder to save:** 40 hull has to be mended in the same
   3,000 ticks, for 20 metal, where it was 10 for 5. This changes what stage 3,
   piece 3's first answer left "as easy to save as built". *Not taken:* leave it.
9. **A finished rival's wreck stays as cheap as it is,** until stage 4 gives her
   crew a way to answer. *Not taken:* a dearer wreck now.
10. **The run still ends when only sleepers in a wreck are left,** with the
    warning the popup gives now. *Not taken:* the wreck wakes one of them.
11. **The guns' panel is moved off the alerts** in the first piece. *Not taken:*
    later.

## The build of stage 2

Not started; piece 1 waits on the owner's word. Three pieces, each played and merged before the next. The first two are worth
having if the next never comes.

1. **Caught.** A failed Evade is a fight with her first shot; who is woken; the
   panel and Break off with no gun; a neutral never catches; meetings at a gate
   put to the player, none in the guided landing; normal speed as a fight
   begins; the panel moved.
   *Play it:* on a ship with no gun, meet a freighter, fail to evade and run.
   *Rests on:* stages 1 and 3 as built; questions 1 and 11.
   *Costs:* save version 20 if it saves who began it. No soak.
2. **What it costs, and who minds the ship.** The 40 hull that holds her;
   Board's price; the mothership's guns; the crew breaking off at half hull; the
   header under fire on every screen.
   *Play it:* lose to a warship with a crew up and metal, twice; go down to a
   colony during a fight and let them get away by themselves.
   *Rests on:* piece 1; questions 4 to 8.
   *Costs:* save version 20 if piece 1 did not take it. No soak.
3. **They come looking.** The greys' hunts, the grace, the warning; a ship at
   rest attacked, in sight or not; an empty one passed over; a waiting meeting
   whose ship has gone; the Field Manual's page.
   *Play it:* rest over a colony near the greys, see one coming on the scanner,
   and stay or go.
   *Rests on:* pieces 1 and 2, since a hunt finds ships nobody is watching;
   questions 2 and 3.
   *Costs:* save version 21; the `history-dump` comparison; the quick soaks.

Piece 1 alone will seldom be seen in play, by the figures under "What the code
says", 4. Question 2 was answered yes, so piece 3 stays whole.
