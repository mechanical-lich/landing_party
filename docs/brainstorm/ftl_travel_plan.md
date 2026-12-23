# FTL travel plan

Status (corrected 2026-12-23): built, stages 1 to 6, and merged to `dev`
(1d54fac, 2026-11-29); see "As built" at the end. Decisions settled (see
Decisions). Written 2026-11-28 against `claude/lives-stage0-e581f9` at
8c5b774 (colonist lives, merged since). It turns decisions 1 to 7 of `setting_lore.md` into mechanics. Build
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

> **Note, 2026-12-23:** wired since: the transit shield's three looks, the
> four things that come through, the found things aboard and the corrupted
> robots. The icon sheet is registered.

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

## As built

### Stage 1: reusable pods (as built)

**Built.** Anyone aboard with a life can go back into an empty pod and be
woken later, the same person (developer detail: `lives.md`, "Reusable
pods").

- The pod keeps the whole person (`StasisPodComponent.Body`, a saved
  entity) and when they went under (`Since`). Waking rebuilds them: stats,
  gear, skills, stable id, job, ties, kin, mood. The time asleep is taken
  off their clocks (`lives.Slept`): mood reasons keep the time left, a child
  does not grow, a pair's close-friend days do not run. A sleeper is on no
  level: no food, no day, no ageing.
- They walk to the pod (a `stasis` task, assigned directly) and go in
  beside it. A baby or youngster (no worker) goes in at once.
- Return to stasis: the empty pod's inspector (Who / Put to sleep) and the
  person's panel (Work tab, `[ Return to stasis ]`).
- **All to pods** on the Star Map, reporting who is left over.
- **Buildable pods:** `stasis_pod` in Structures, ship only, 10 metal ore
  and 6 crystal, no limit but materials and room.

**Differs from the plan.**

- **The hull's first pod room is open.** The pods stood behind rubble in
  sealed rooms, so nobody could walk back to one before digging, and the
  tutorial's "All to pods" lesson could not work. The doorway from the
  start room up to the room above is now open from the start and that
  room fills first (so the expedition's own six sleep there). The other
  rooms are unchanged. Every new ship's layout differs from before in that
  one doorway and in which room holds which sleeper.
- **All to pods is on the Star Map** (above the planetside list), where
  the hop is chosen, not on the ship's own HUD. One control, as planned;
  only its place was open.
- **Walking uses a flood-fill fallback.** The pathfinder plans through
  beds and then refuses the plan, which boxed a person in the crowded
  start room; `floodStep` walks them out.

**Not built.** A sleeper is not told of a kin's death while asleep (grief
walks the levels). The save version is not raised for this stage alone:
the pod's new fields are additive. It goes up with stage 2.

**Known problems.** The pod inspector's stat preview of a re-slept person
is read from the blueprint and their traits, not their kept stats.

**Sprites.** None needed: the empty pod look (64, 160) is a free pod, as
the plan said.

### Stage 2: two modes and the played journey (as built)

**Built.** (Developer detail: `campaign.md`, "Journeys".)

- **Two modes** on the Star Map's travel control, a modal opened by Travel
  Here: FTL (the distance in fuel, its days as a range, "sometimes
  longer") and regular speed (half the fuel rounded up, four times the
  days), each with its fuel against the hold and a button. A gate jump is
  instant as before and opens no modal.
- **The time variation:** an FTL hop's length is rolled once from the
  campaign seed, the journey's number and its ends: plus or minus a tenth,
  and one hop in eight longer by a quarter to a half.
- **The awake list and the confirmation:** the modal lists everyone awake
  aboard (people, the young and robots). With anyone on it the FTL button
  reads "FTL (3 awake)"; the first click arms it ("Jump: 3 awake"), the
  second jumps. It never forbids the hop.
- **In transit** as a campaign state (`Campaign.Transit`), stepped tick by
  tick with the clock; the ship's level runs, so the awake work, eat from
  the hold and sleep; staffed colonies live every day; the galaxy steps by
  its daily rule. Nothing reaches the ship: no beam, landing or scan.
  Remote command works.
- **Time controls:** with nobody awake aboard and nobody on a planet the
  journey runs by itself (up to 3000 ticks a frame, within 14 ms);
  otherwise Fast forward / Play on, on the Star Map (the Travel button
  while under way) and aboard or on a site (beside Dashboard), up to 40
  ticks a frame. Fast forward runs the days; it never jumps the date. An
  incident stops the player's fast forward.
- **Saves** hold the ship in transit (from, to, mode, ticks done, the
  interception it will meet, the moments not yet spent). Save version 9;
  older saves are refused.
- **The one consequence:** an FTL hop's middle gives everyone awake aboard
  then the mood "Awake through the hop" (-8, 3 days). Regular speed: none.
- **Tutorial** (design 7, revised 2026-11-29; see "Tutorial, revised"
  below): every hop is taught asleep. 31 steps.

**Choices on open points.**

- **How fast a fast forward runs:** 40 ticks a frame for the player's
  choice (a 3-day hop in about a minute of frames at 60 a second), 3000 by
  itself, both capped at 14 ms of a frame so the game stays responsive with
  staffed colonies loaded. All in `generation.json` `travel`.
- **A journey with nobody to play with is run, not skipped.** It runs
  every tick quickly (a frame or a few for a short hop) instead of jumping
  the date, so one code path serves every journey, and a pod opening
  mid-hop (stage 4) can turn it into a played one.
- **The travel control is a modal.** The Star Map's button row was full;
  a modal shows both modes side by side, the awake list and the warning in
  one place.
- **The incident popup's Travel** now serves only an incident aboard: a
  colony's incident can no longer be reached at once, so it tells the
  player to View it (remote command) instead.
- **The interception roll** is made on leaving, with the journey's rolled
  days, and answered on arrival, as before.
- **vmtest:** the guest starts with journeys instant (`instantJourneys`),
  so the 39 scripts that click Travel keep their timing; `debug journeys
  played` turns them on for `ftl_journey`.

**Differs from the plan.** Nothing in the Decisions. The plan's "Fast
forward or play" is built as written, with the empty case run quickly
rather than skipped (above).

**Not built.** No sprites are used (the Star Map and controls stay text
and procedural shapes; the ship in transit is a procedural dot). Robots
are on the awake list but nothing happens to them yet (stage 3 and later).

**Known problems.**

- Fast forward with several staffed colonies loaded shares the
  background budget as before (two planets at full speed a tick); a third
  degrades as it always has.
- The travel modal's awake list can run long with twelve awake; it wraps
  within the modal.

**Sprites.** None needed for this stage. The plan's icons are drawn and in
the repository (`assets/interface/icons.png`, 256x32, row 1: FTL (0,16),
regular (16,16), gate (32,16), awake (64,16), asleep (80,16), warning
(96,16)) but not registered in `data/assets.json`; the controls do not use
them yet (the Star Map draws text). Wiring them is a small follow-up.

### Stage 3: exposure, shaken and marked (as built)

**Built.** (Developer detail: `lives.md`, "Exposure".) An FTL hop has an
exposure moment every half day; at each, everyone with a life awake aboard
rolls for themselves (decision 3) and on a hit meets an outcome, during the
hop, in the message log:

- **Shaken** (85 of 100 hits): "Slept badly since the hop", -12 for 5 days.
- **Marked** (15 of 100): a lasting trait from a set of three, never lost,
  never inherited, never rolled at birth: *Hears things* (mood -6), *Won't
  sleep in the dark* (max exhaustion x0.8: tires sooner), *Can't bear the
  pods* (will not go into a pod: always exposed after). A Legends line
  records it in the crew's words.

**Choices on open points.** Numbers: chance 0.18 a moment, a moment every
375 ticks, weights 85/15, all in `generation.json` `travel`. A 3-day hop
with one person awake: about five moments, so roughly a two-in-three chance
of an outcome, mostly shaken. Rolls come from the journey's own source, so
a save mid-hop replays them; people roll in name order (a stable id is
random per run, a name is the seed's).

**Differs from the plan.** The stage 2 mood for everyone awake at the
hop's middle ("Awake through the hop") stays alongside shaken: a mild cost
for all, a heavier one for the unlucky.

**Not built.** Exposure does not yet depend on a shield (stage 4: the
hook `shieldExposure` returns 1). Robots are not exposed yet (stage 5).

**Known problems.** None found.

**Sprites.** None: a marked person looks like anyone else (the plan's
"Not drawn").

### Stage 4: the shield (as built)

**Built.** (Developer detail: `campaign.md`, "The transit shield".)

- **Condition** 0 to 100 on a structure aboard (`transit_shield`): its
  health, so it is damaged like any structure. The starting hull places
  one in the crew's pod room; more can be built aboard (ship only). Shown
  beside fuel on the Star Map's header and on the travel modal's FTL line
  with what the hop will cost it. Its look follows its band, with the
  three cells drawn for it.
- **Wear:** an FTL hop wears it by half its fuel; regular speed and gates
  do not.
- **Repair:** a Crafter's recipe at the shield (Repair Shield: 4 metal ore
  and 2 crystal, +25). The shield is a Crafter workplace.
- **Sound** (above 60): exposure unchanged. **Worn**: exposure rises to
  double at the failing line. **Failing** (below 25, or no shield):
  exposure tripled, and each sleeper's pod may open mid-hop (6 in 100 a
  hop), that person riding the rest awake.
- **Decision 8:** a hop with everyone asleep behind a sound shield opens
  one pod one hop in 60. Its other mild outcome, a long hop, was already
  the time variation of stage 2.

**Choices on open points.** "How rare very rarely is": one hop in 60, and
only a pod opening, never the worst outcomes (the plan's recommendation).
Numbers in `generation.json` `travel.shield`. Wear is taken as the hop
leaves, so the hop's own rolls use the worn condition.

**Differs from the plan.** Repair is a crafting order at the shield, not a
build order: the Crafter works it, as planned, through the feed-station
recipe mechanism the hive's pods already use. The condition is the
structure's health rather than a separate number, so combat damage and
wear are one thing.

**Not built.** Nothing of the stage left out.

**Known problems.** A shield at 0 health is not removed (the clean-up
walks only moving entities): it stays, failing, until repaired.

**Sprites.** None needed: the three shield cells on `colony_structures`
(160, 192), (192, 192), (224, 192) are used. The shield icon (48, 16) of
`assets/interface/icons.png` is not used (the header is text).

### Stage 5: the rare outcomes (as built)

**Built.** (Developer detail: `campaign.md`, "The rare outcomes".)

- **Changed** (2 in 100 of a person's hits): breaks without the low mood,
  sours on everyone near, draws others to them, on the friction rules.
  Nothing shows it; Legends records what the crew said.
- **Robots** (decision 6), their own table: corrupt (works at half speed)
  or turned (takes no work), each with the darkened robot sheet.
- **The ship's own roll**: each person and robot awake adds a little
  (decision 3), scaled by the shield. **The ship itself** (a haunt): a
  found thing aboard (the four drawn props); the crew will not work near
  it and everyone aboard is uneasy each day until it is destroyed.
  **Something comes through** (only on a hop of 6 days or more behind a
  shield that is not sound): one to three hostiles aboard mid-hop, the
  four drawn things.

**Choices on open points.**

- **"Found and removed":** the found thing is visible where it fell (a
  floor tile aboard outside the start room); the crew's behaviour points
  to it (no work within 3 tiles, so a room's jobs go undone). The player
  clicks it to order it cleared (the ordinary Mine/Chop order, which the
  shunning lets through), and once it is gone the unease ends. The game
  names it only as the crew would ("Dark shard", "Pale growth", "Stain",
  "Empty doorframe").
- **The robot table:** corrupt = works wrongly (half speed), turned =
  stops answering orders (takes no work). "Becomes hostile" was not built:
  it needs a robot to change sides mid-level, which is expensive; a turned
  robot is the cheaper reading of decision 6.
- **Odds:** changed 2 of 100 hits; robots corrupt 80, turned 20; the ship
  0.002 a moment for each one awake (about 3 in 100 for a 3-day hop with
  three awake behind a sound shield); haunt 75, incursion 25 (incursion
  only on a long hop behind a worn or failing shield).

**Differs from the plan.** "Things moved" (part of the ship itself) was
not built: the unease and the room nobody works in carry it.

**Not built.** A robot turning hostile (above). Things moved.

**Known problems.**

- A turned robot's task filters can be set again by the player from its
  panel, which makes it work again.
- The hostiles that come through use the humanoid AI with the yetis'
  sheet wiring; they fight anyone not of their faction, as raiders do.

**Sprites.** None needed: `transit_32x48.png` (things 0 to 3 at x = i *
64), `robots_corrupt_32x48.png` and the props row y = 64 are used and now
registered in `data/assets.json` (`transit`, `robots_corrupt`).

### Stage 6: off screen (as built)

**Built.** (Developer detail: `factions.md`, "Hops that go wrong".) A
rival ship's straight flight (through no gate) can come out wrong: 0.004
for each day of the flight, rolled from the flight's own source on arrival
off screen. The ship is lost with its crew, Legends records it in what
anyone could see ("came out of its jump over {site} late and silent.
Nobody aboard answered."), and a **derelict** lies at its destination: the
existing `crashed_ship` script, of its class (a saucer for the greys),
crew dead, and for 4 in 10 the cryo bay still full (setting_lore's "ships
where cryosleep failed": the silent ship, everyone dead in their pods).
The player finds it on landing; its datapad carries the Legends event.

**Choices on open points.** The plan's stage 6 says "derelict scenarios
built from them" while Out of scope lists "derelict and cult-ship
scenarios". Built here: the derelict as a place, from existing pieces
(the hull script and its cryo occupants), with no new scenario, faction
or encounter. The cult ship as an actor, mutated descendants and a ship
found possessed remain out of scope. Rolls use a source of their own so
the rest of the off-screen history is unchanged where nothing goes wrong.

**history-dump** (`HFACTIONS=0,1,2,3 HFSEEDS=1-5 HFDAYS=100`, against
dev): one row of twenty moved. Three factions, seed 4: from day 80 a
presence fewer (2/5 to 2/4 presences/eggs), population the same: a ship
lost to a hop. Everything else identical.

**Differs from the plan.** Nothing else.

**Not built.** Ships that came back wrong acting in the galaxy (a cult or
possessed ship as a faction) and derelicts with survivors or something
aboard: both are the scenario work the plan leaves out of scope.

**Tests.** Two campaign tests pin an off-screen history to the day (the
greyish pace table, the ships left after the mothership dies) and are not
about hops; a ship is lost to a hop in their runs, so they switch hop risk
off (`noRivalHops`). Their goldens are unchanged.

**Known problems.** A derelict at a destination the player has already
built is placed the next time that level is built or arrived at
(fixtures spawn on build and arrival), not the day it is lost.

**Sprites.** None needed.

### Tutorial, revised (owner, 2026-11-29)

The owner's fix for a stall found after stage 5: the first hop had been
made with three awake as the lesson, and a person it marked "Can't bear the
pods" could never finish `all_to_pods` (it waited for nobody awake), which
left only Skip tutorial. Now:

- **The tutorial travels asleep, then wakes the crew.** The order is
  `sleepers` (inspect a pod), `to_bridge`, `choose_planet` (FTL jump with
  everyone asleep: it runs by itself), `wake_crew` (aboard at the Training
  Ground), and on; before the second jump `all_to_pods`, then `next_jump`
  and `wake_again`. `choose_planet` says why travel is done asleep, in the
  crew's words ("those who jump awake come back sleeping badly, hearing
  things, not quite themselves, and nobody can say why"), never the game's
  own (setting decision 8).
- **No special case.** The tutorial's hops use the ordinary rules: the
  warning and its second click, the ordinary outcomes for anyone awake.
- **Nothing stalls on that choice.** `all_to_pods` is done when everyone
  who could go into a pod is asleep (one who will not, one with no pod to
  reach, and robots do not count); `wake_crew` and `wake_again` are done on
  three awake, whoever they are.
- **Order chosen:** the first hop before waking (a run starts with nobody
  awake, so the safe way is also the shortest), All to pods taught before
  the second hop.
- **Tests:** a second walkthrough takes the first hop awake and still
  finishes with a person who dreads the pods, a found thing aboard and a
  turned robot. The travel modal now opens below the tutorial's panel, and
  the shield's cost has its own line in it.
