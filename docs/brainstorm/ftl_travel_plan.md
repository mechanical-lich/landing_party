# FTL travel plan

Status: plan, decisions settled (see Decisions), not built. Written 2026-11-28
against `claude/lives-stage0-e581f9` at 8c5b774 (colonist lives, not yet on
dev). It turns decisions 1 to 7 of `setting_lore.md` into mechanics. Build
after colonist lives is merged; see Order with the gate network.

## Goal

Travel inside the galaxy becomes a choice with a cost in people, not only in
fuel:

- **FTL** is fast, and safe only when everyone aboard is asleep.
- **Regular speed** is slow, and safe with people awake.
- **A gate** is fast and safe either way.

An FTL hop made with people awake, or behind a failing shield, is how a ship
and its crew come back wrong.

## What exists today

- **One kind of travel.** A journey costs fuel equal to its distance on the
  Star Map (`Campaign.FuelCost`) and takes `ceil(fuel / 3)` days
  (`JumpDays`, `jump_fuel_per_day` in `data/generation.json`).
- **The days are skipped, not played.** The star date jumps forward on
  arrival; the ship's level is not simulated during the journey. The galaxy
  off screen does advance by those days.
- **Everyone starts asleep** in stasis pods, and the player wakes who they
  want (colonist lives, after-play changes). Waking is permanent:
  `WakeSleeper` empties the pod and nothing puts a person back.
- **The ship holds at most 12 awake.** There are 30 people at the start and
  the hull has room for 40 pods (`ship.MaxPods`).
- **Mood, breaking points and traits** exist for people (colonist lives).
- **Rival ships** travel by their own table off screen (`data/factions.json`).

## Design

### 1. Pods are reusable

- **Anyone aboard can be put into an empty pod,** and woken again later.
  A pod inspector on an empty pod offers the people aboard; a person's panel
  offers "Return to stasis" when a pod is free.
- **All to pods:** one control on the ship that sends everyone aboard to a
  free pod, walking there. It reports anyone left over when pods run out.
- **A sleeper costs nothing:** no food, no mood change, no ageing of
  children, no day.
- **Their state is kept:** job, ties, mood reasons with time left, kin.
  Ties do not decay while asleep.
- **The pod count is the limit** on how many can cross safely. Families
  can grow a crew past it; more can be built, with no fixed limit
  (decision 7).

### 2. Two modes on the Star Map

When a destination is selected, the travel control offers both, each with
its fuel, its days and its warning:

| | FTL | Regular speed |
|---|---|---|
| Fuel | the distance, as today | half |
| Days | as today (3 units a day), give or take | four times as many |
| People awake | exposed | safe |
| Shield | wears | untouched |

- **FTL duration varies a little:** the stated days plus or minus about a
  tenth, and now and then noticeably longer. The Star Map shows a range,
  not a number. The roll comes from the campaign seed and the hop.
- **Before an FTL hop the game lists who is awake** aboard. With anyone on
  the list the travel button reads as a warning ("3 awake") and asks once
  to confirm. It never forbids the hop.
- **A regular-speed journey is played out** aboard the ship (see "Journeys
  are played").

### 3. What an awake FTL hop does

Each person awake through a hop is **exposed**. Exposure grows with the
hop's length and falls with the shield's condition. The hop is played out
(decision 5), and each exposed person, and the ship, can meet an outcome
from a table in data at some moment along the way.

Outcomes, mildest and most common first. Every label the player sees is
what the crew would call it (setting decision 8); none says what it is.

- **Shaken:** a mood reason for some days ("slept badly since the hop").
  The usual result.
- **Marked:** a lasting trait from a small set (hears things, will not
  sleep in the dark, cannot bear the pods). Each has a real effect on mood
  or behaviour and never goes away.
- **Changed:** rare. The person comes back wrong: breaking-point behaviour
  without the low mood, souring every tie, drawing others to them. The seed
  of a possession or a cult aboard, built on the friction rules.
- **The ship itself:** rare. Something stays aboard: a room people will
  not work in, things moved, a mood weight on everyone on the ship until
  its source is found and removed (decision 4).
- **Something comes through:** very rare, and only on a long hop with a
  poor shield. Hostiles aboard, mid-hop.

A hop with everyone asleep behind a sound shield is skipped and almost
always clean; very rarely it is not (decision 8).

### 4. The shield

- **A structure aboard the ship** (draft name: transit shield) with a
  condition from 0 to 100, shown on the Star Map beside fuel.
- **Each FTL hop wears it** by an amount that follows the distance. Regular
  speed and gates do not.
- **Repair** is work at the shield by a Crafter, costing materials.
- **A sound shield** (above a threshold) and a sleeping crew is the safe
  case. **A worn shield** raises exposure for anyone awake. **A failing
  shield** (below a lower threshold) puts sleepers at risk too: a pod can
  open mid-hop, and that person rides the rest awake.
- It can be damaged like any structure aboard.

### 5. Gates

A jump between lit gates (`gate_network_plan.md`) is the safe road: no
exposure with people awake, no shield wear, no variation in time. Nothing
in that plan changes; this plan gives it a second reason to exist.

### 6. Who is affected

- **People** (anyone with a life): yes.
- **Robots:** yes, by their own table (decision 6).
- **The player's colonies on planets:** not at all. Only those aboard the
  ship during the hop.
- **Other playable races** have no ship and do not hop.
- **Rival ships off screen:** unchanged in the first build, so the
  off-screen history stays identical. A later stage lets a rival hop go
  wrong, which is where found ships that "came back wrong" come from.

### 7. The first hop and the tutorial

- A run starts with everyone asleep, so a player who wakes people and hops
  at once meets the warning on their first journey. That is the lesson.
- The tutorial's journeys need a line each: the first is made with three
  awake, and the return from the Training Ground is where
  "All to pods" is taught.

## Stages

Each is playable without the next.

1. **Reusable pods:** return to stasis, All to pods, state kept; building
   more pods.
2. **Two modes and the played journey:** in transit as a state, regular
   speed and FTL with their costs, the time variation, the awake list and
   the confirmation, time controls, saves. No consequences yet beyond a
   mood reason for an awake hop. This is the largest stage.
3. **Exposure and its outcomes:** shaken and marked.
4. **The shield:** condition, wear, repair, pods opening mid-hop.
5. **The rare outcomes:** changed people, the ship itself, something
   coming through.
6. **Off screen:** rival hops that go wrong, and derelict scenarios built
   from them (see `setting_lore.md`).

Stages 1 and 2 change how every journey works and should land together.

## Order with the gate network

Both plans change the Star Map's travel control and the travel rule. Build
one, merge it, then the other. Either order works:

- **Gates first** is smaller and already fully decided.
- **FTL first** makes gates more valuable the day they arrive.

## Decisions (owner, 2026-11-28)

1. **Regular speed costs half the fuel and four times the days** of an FTL
   hop over the same distance.
2. **A regular-speed journey is played out day by day.** The ship keeps
   running while it travels: people work, eat, sleep, form ties. See
   "Journeys are played".
3. **Risk is per person awake.** Each rolls for themselves and adds a
   little to the ship's own roll. The player can choose who rides awake.
4. **A ship with something staying aboard must have it found and
   removed.** It does not fade by itself. See "Open for the build".
5. **An FTL hop with anyone awake is played out too,** and what goes wrong
   happens during it, in front of the player. With everyone asleep the hop
   is skipped, as travel is today.
6. **Robots are exposed, differently.** No mood and no possession, but a
   hop can corrupt or turn one. They have their own outcome table, so a
   robot crew is not a free watch.
7. **More pods can be built, with no fixed limit** (revised by the owner
   the same day: the ship is designed to be expandable). A pod is a costly
   structure placed wherever there is room aboard, and the player makes
   room by expanding the ship. So a growing population can always be given
   pods, at a price in materials and space. The 40 of `ship.MaxPods` is only
   how many the starting hull places, not a cap.
8. **A hop with everyone asleep behind a sound shield can still go wrong,
   very rarely.** FTL is never fully trusted; the gates are the only truly
   safe road.
9. **Warning** (not asked, taken as the default): the awake list and the
   confirmation are the warning; the tutorial adds one line.

## Journeys are played

Decisions 2 and 5 are the largest part of this plan. Today a journey is a
jump in the star date; now the ship is in transit for real.

- **In transit** is a state of the campaign: the ship has left, has not
  arrived, and has days left. The ship's level is the live one and runs at
  full speed. Background colonies keep stepping as they do now.
- **Nothing reaches the ship:** no beaming, no landing. Remote command of
  colonies on planets still works (the player can view and order them); it
  never depended on where the ship is.
- **Fast forward or play** (owner, 2026-11-28) depends on who the player
  has to play with while the ship travels:
  - **Nobody on a planet, nobody awake aboard:** the game fast forwards
    until the journey is over. There is nothing to do, so there is no
    choice to offer.
  - **A colony with the player's people on it:** the player chooses. Fast
    forward to arrival, or let the game run as normal and keep playing the
    colony; the ship turns up at its destination when it arrives.
  - **People awake aboard** (a regular-speed journey, or an FTL hop made
    awake): the journey is played aboard (decisions 2 and 5), with the same
    choice to fast forward.
- **Fast forward is running the days quickly, not jumping the date:** a
  staffed colony lives through every day of the journey, eats and works,
  whichever the player chooses. (Today's travel adds the days to the star
  date in one step; that has to change for staffed worlds.)
- **An FTL hop with everyone asleep** makes the rare roll of decision 8 on
  the way, whether fast forwarded or run.
- **Something that needs the player stops the fast forward:** an incident
  on a colony, an outcome aboard.
- **Food and supplies** come from the hold as people eat, by the ordinary
  rules, not in one step. A long slow journey has to be provisioned.
- **Exposure happens during an awake FTL hop,** not as a table on arrival:
  the mood reasons, the marks, a person turning, something aboard, and
  hostiles coming through all arrive at moments along the way, while the
  player watches and can still act (send people to pods, draft guards).
- **Saves** must hold a ship in transit: origin, destination, mode, days
  left, and the rolls not yet spent.
- **Rivals** are unchanged in the first build.

## Art

Drawn 2026-11-28, in the game's style. **Art only: none of it is in
`data/assets.json` or any blueprint.** Positions are (SpriteX, SpriteY).
The generator is `scripts/art/lives_ftl.py` (local, not in the repo); its
positions are also in `scripts/art/lives_ftl.layout.json`.

**Already in the game** (colonist lives): the stasis pod, occupied (32, 160)
and empty (64, 160) on `colony_structures`. Reusable and buildable pods
(design 1, decision 7) need no new art: the empty look is a free pod.

**Transit shield** (design 4), 32x32 on
`assets/structures/colony_structures.png` (texture `colony_structures`,
now 256x224), one look per condition band:

| Look | Position | When |
|---|---|---|
| sound | (160, 192) | above the upper threshold: blue field, four pips |
| worn | (192, 192) | between thresholds: amber field breaking up, two pips |
| failing | (224, 192) | below the lower threshold: red, cracked, sparking |

**Interface icons,** 16x16, row 1 (y = 16) of the new sheet
`assets/interface/icons.png` (row 0 is job icons, see
`colonist_lives_plan.md`):

| Icon | Position | For |
|---|---|---|
| FTL | (0, 16) | the FTL mode on the travel control |
| regular speed | (16, 16) | the regular-speed mode |
| gate | (32, 16) | a gate jump |
| shield | (48, 16) | shield condition beside fuel |
| awake | (64, 16) | the awake list ("3 awake") |
| asleep | (80, 16) | people in pods, All to pods |
| warning | (96, 16) | the confirmation before an awake hop |

The Star Map and its controls draw no sprites today (text and procedural
shapes), so using these is a choice for the build.

**Something comes through** (design 3), a new sheet
`assets/entities/transit_32x48.png`: 32x48 cells, each with its second
frame beside it, so thing i is at x = i * 64, y = 0. Wire like
`data/blueprints/entities/yetis.json` (`SpriteWidth` 32, `SpriteHeight`
48). None has a name the player should see.

| i | Working name | Looks like |
|---|---|---|
| 0 | shade | a person-shaped dark figure, two lights for a face |
| 1 | crawler | low, many-limbed, one eye |
| 2 | tall_one | thin, pale, too tall, arms to the floor |
| 3 | flicker | broken slabs of light around a dark square |

**The ship itself** (design 3, "found and removed"), 32x32 on
`assets/structures/props.png` (texture `props`, now 256x96), row y = 64:

| Working name | Position | Looks like |
|---|---|---|
| found_stone | (0, 64) | a dark shard with violet flecks |
| found_growth | (32, 64) | a pale growth |
| found_stain | (64, 64) | a dark mark on the floor (flat, no outline) |
| found_door | (96, 64) | a door frame that opens on nothing |

**Robots** (decision 6): `assets/entities/robots_corrupt_32x48.png` is the
robots sheet with the same cells, darkened, with violet lights and torn
rows. A corrupted or turned robot keeps its SpriteX and swaps texture.

**Not drawn**

- A marked or changed person. They look like anyone else; the game never
  says what happened. A changed person uses the paper doll as it is.
- A ship marker for "in transit" on the Star Map: the map is procedural.
- A pod opening mid-hop: it is the empty pod look.
- New emotes for the mood reasons.

## Open for the build

- **What "found and removed" means.** A thing aboard with a place: the
  crew's behaviour points to a room, the player has it searched, and what
  is found is destroyed or put out of the ship. The detail is a design
  note for stage 5, kept within the rule that the game never says what it
  was.
- **The robot table:** what corrupt and turned mean (works wrongly, stops
  answering orders, becomes hostile), and how likely.
- **How rare "very rarely" is,** and what the sleeping case can roll: the
  recommendation is the mildest outcomes only (a long hop, a pod that
  opens), never the worst.
- **How fast a fast forward runs,** and its cost in real time for a long
  regular-speed journey with staffed colonies loaded.
- **Numbers** for exposure, wear and odds, all in data.

## Out of scope

- The deep crossing between galaxies, and leaving this one.
- Building or commanding more than one ship.
- What the things in the other reality are.
- Derelict and cult-ship scenarios (noted in `setting_lore.md`).
