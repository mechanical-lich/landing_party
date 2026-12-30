# Wounds and sickness plan

Status: plan, first decisions settled (see Decisions); stages 1 and 2 built (see "Stage 1 (as built)" and "Stage 2 (as built)" at the end); stage 3 is designed and its questions answered, and its pieces 1 to 3 of 5, feeding the downed, sickness and medicine, are built (see "Stage 3: sickness (design note)", "The owner's answers (2026-12-23)" under it, and "As built (stage 3, piece 1: feeding the downed)" "As built (stage 3, piece 2: sickness)" and "As built (stage 3, piece 3: medicine)" at the end). Written
2026-12-05 against dev at 80a5579. `ship_stations_plan.md` (decision 5)
decided wounds and sickness exist and left them to a plan of their own.
The notes in "What exists today" come from searching the code, not from
playing it.

## Goal

Being hurt or ill is something that happens to a person and goes on
happening: it has a kind, it slows them, it gets better or worse, and
someone can treat it. Health stays the measure of how close to death a
body is.

## What exists today

- **A body has one health number.** Nothing records what happened to it.
- **What takes health:** a hit in a fight, starving, radiation on a tile,
  and a brawl between colonists (never below 1).
- **What gives it back:** sleep in a bed, 1 health per sleep cycle. The
  Sleep order sends the most wounded idle colonist to a bed.
- **Medkits are made and carried, and seem to do nothing.** The item has
  a "heal" effect in its data (1 cloth and 1 biomass at the crafter), and
  the search found no code that applies it.
- **Low health changes nothing** about how a person walks or works.
- **Poison exists in the engine library** (a creature can inflict damage
  over a few turns) and is not used by anything in the game's data.
- **No sickness.** FTL exposure gives moods and traits (shaken, marked,
  changed), not illness.
- **Traits already change a body:** stats, hunger rate, how long a person
  can stay awake, behaviours. A lasting mark can be a trait.
- **Art drawn, not wired** (`ship_stations_art.md`): the sick bay row
  (diagnostic arch, surgery table, pharmacy cabinet, quarantine tube,
  revival bed) and a Surgeon or Medic job icon.
- **Other plans wait on this:** harm in a room without air
  (`hull_breach_plan.md`, stage 3), people hurt by a hit on the ship
  (`ship_combat_plan.md`), the growth working on people
  (`derelicts_corruption_plan.md`), taking someone alive
  (`ship_stations_plan.md`, decision 7).

## Design

### 1. Wounds

- **A hard enough hit leaves a wound** (decision 1). A graze only takes
  health. Draft: a hit that takes a fifth of a body's health or more
  leaves one.
- **A wound has a kind and a severity.** The kind comes from what caused
  it:

  | Kind | From | Slows |
  |---|---|---|
  | Cut | blades, claws, bites | work |
  | Break | blunt blows, falls, cave-ins | walking, carrying |
  | Burn | energy weapons, fire | work, mood |
  | Vacuum | a room without air, unsuited | everything, for a short time |
  | Bite or sting | some wildlife | as a cut, and may carry a sickness |

- **Severity is minor, serious or grave.** A minor wound heals by
  itself in a few days. A serious one heals slowly and can worsen. A
  grave one puts the person down: they cannot work or walk far, and
  must be carried to a bed.
- **A person can have several wounds.** Each is listed on them, with its
  cause ("cut, serious: a stalker, day 14").
- **Health and wounds are separate.** Health comes back with rest as
  today. A wound is what keeps a rested person slow, and what a Medic
  works on.

### 2. Sickness

- **A sickness has a cause, a course and a cost.** It runs for days. It
  slows the person, raises hunger or tiredness, lowers mood, and at its
  worst takes health.
- **The causes** (decision 6, all four):
  - **Some worlds:** a world can carry a sickness of its own (spores,
    bad air, a fever). People on the ground without enviro gear risk it.
    A scan can warn of it.
  - **Infected wounds:** a serious or grave wound left untreated.
  - **Bad food and hunger:** raw algae, raw wild food, long hunger.
  - **Radiation and the growth:** long exposure to radiation, on top of
    the damage it does today; the corruption's growth has its own, when
    `derelicts_corruption_plan.md` is built.
- **Some kinds are catching** (decision 3). Most stay with the person who
  met the cause. A few pass to people who share a room, a table or a
  bed. Keeping the sick apart stops it.
- **A person who has had a kind** resists it afterwards (draft).

### 3. Getting better, and worse

- **Minor cases heal untreated.** Rest in a bed speeds it.
- **Serious and grave cases can worsen** (decision 2): each day
  untreated is a roll, worse for the hungry, the tired and the old. A
  wound becomes infected. An infection or a grave sickness takes health
  daily and can kill.
- **A bad case that heals can leave a mark** (decision 2): a lasting
  trait such as a limp (slower), a weak arm (slower work), a scar (no
  effect, a line in their story), weak lungs (tires sooner). Good
  treatment makes a mark less likely.
- **Deaths and marks go into Legends** and the person's own history.

### 4. Treatment

- **The Medic is a new job** (decision 4), open when a treatment bed
  stands.
- **A treatment bed** is a new fixture, built aboard or on a colony's
  ground. Draft: one patient each, one Medic can tend a few.
- **What the Medic does,** as work, without orders:
  - carries a person who is down to a treatment bed (or any bed);
  - treats each wound and sickness once a day, which stops it worsening
    and speeds its healing;
  - goes to a person hurt in the field with a medkit.
- **Supplies** (decision 8):
  - **A medkit treats a wound.** One is used up per treatment of a
    serious or grave wound. Medkits start working: a person carrying one
    uses it on their own wound when no Medic can reach them, for a
    weaker result.
  - **Medicine treats a sickness.** A new item, made from a medicinal
    crop (`farming_plan.md` lists one as not built) or found in old
    stores.
  - **Treatment without supplies still helps,** slowly.
- **A Medic's stats and traits matter** as at any work.
- **With no Medic,** people rest in ordinary beds and serious cases take
  their chances.
- **Later, the ship's sick bay** (`ship_stations_plan.md`, stage 3) is
  the better version: the Surgeon is the Medic's job aboard, the surgery
  table and diagnostic arch treat faster and leave fewer marks, the
  pharmacy cabinet holds the supplies, the quarantine tube holds a
  catching case.

### 5. Cryosleep

- **A pod pauses a wound or a sickness** (decision 7): it neither heals
  nor worsens. A dying person can be put on ice until there is a Medic
  or supplies.
- **A catching sickness goes into the pod** with them and wakes with
  them.
- A person who is down must be carried to the pod.

### 6. Who it applies to

**Everything alive** (decision 5), each with its own kinds:

- **People:** the player's, rival expeditions, and the native peoples
  when `civilizations_plan.md` is built. The full system.
- **Greys:** wounds as people; their own sicknesses, and none of the
  human ones (draft).
- **Hive bodies:** wounds that slow them. The hive does not treat; a
  wounded body heals on the lichen or is reclaimed (draft).
- **Animals:** wounds that slow them, so a hurt animal can be run down
  or will flee; some carry a sickness in their bite.
- **Robots and autonz units** are not alive: they take damage and are
  repaired, as today.

### 7. What the player sees

- **On the person:** their wounds and sicknesses with kind, severity,
  day and whether treated, in the inspector and the crew panel.
- **Above them:** an emote for hurt and for sick.
- **In the news:** a grave wound, an infection, a catching sickness
  found aboard, a death.
- **On the dashboard:** who is hurt or ill, who is being treated, how
  many medkits and how much medicine.
- **On the Star Map:** a scanned world's sickness, as its other hazards
  are shown.

### 8. What else changes

- **Fights cost more than health.** A won fight leaves people who are
  slow for days.
- **Brawls** (`colonist_lives_plan.md`) leave minor wounds.
- **The damaged opening** can wake people already hurt (draft: on some
  runs, with the other damage it rolls).
- **Mood:** being hurt or ill, a friend or kin being so, and being
  treated well each give a reason.
- **Enviro gear** gains a second use: it keeps a world's sickness out.
- **The tutorial** should not need a step; nobody is hurt in it.
- **Saves** break.

## Stages

1. **Wounds and the Medic:** wounds from hits, with kinds, severities
   and their slowing; healing and worsening; being down and carried;
   medkits made to work; the Medic and the treatment bed; the pod's
   pause; shown on the person and in the news. The player's people and
   human rivals on a site.
2. **Infection, marks and death:** a wound turning; lasting traits;
   Legends; the mood reasons.
3. **Sickness:** the kinds and their courses; worlds that carry one,
   the scan's warning and enviro gear; bad food and hunger; radiation;
   medicine and the medicinal crop; catching kinds and keeping people
   apart.
4. **Everything else alive:** greys, hive bodies and animals, each with
   their own kinds; rivals' own Medics.
5. **With the other plans, as each is built:** the sick bay and Surgeon;
   vacuum wounds with air; wounds from a hit on the ship; the growth's
   sickness; taking someone who is down alive.

## Decisions (owner, 2026-12-05)

1. **Wounds are named.** A hard enough hit leaves a wound with a kind
   and a severity; each slows the person in its own way and heals over
   days. Health stays the measure of how close to death. No body parts.
2. **Untreated, a case can worsen, kill, and scar.** A serious wound can
   become infected and kill; a bad one that heals can leave a lasting
   trait. Minor ones heal by themselves.
3. **Some kinds of sickness are catching,** most are not.
4. **A Medic job now,** with a treatment bed built aboard or on the
   ground. The ship's Surgeon and sick bay later become the better
   version of the same thing.
5. **Everything alive can be wounded and fall sick:** greys, hive bodies
   and animals too, each with their own kinds. Robots only take damage.
6. **Sickness comes from all four causes:** some worlds, infected
   wounds, bad food and hunger, radiation and the growth.
7. **A cryo pod pauses a wound or a sickness.**
8. **Treatment uses medkits for wounds and medicine for sickness.**
   Treatment without supplies still helps, slowly.

## Open for the build

- **The numbers:** how hard a hit leaves a wound, how much each kind
  slows, how long each severity takes to heal, the daily chance of
  worsening, and how often a mark is left.
- **Being down:** whether a grave wound always puts a person down,
  whether a hit that would kill can leave someone down and dying
  instead, and who carries them when there is no Medic. Prisoners
  (`ship_stations_plan.md`, decision 7) need a way for someone to be
  downed and not killed.
- **The other factions and the soaks** (decision 5): a slowed, untreated
  body changes how every faction's site plays out, so all eight soaks
  will move in stage 4. What the hive, the autonz's living parts (if
  any) and the greys do about their wounded has to be settled before it
  is built.
- **Hunger is slow** (about 3.75 a day), so "long hunger" as a cause
  needs its own measure.
- **The sicknesses themselves:** how many kinds, their names and which
  worlds carry which. Player-facing text is the owner's.
- **The medicinal crop:** wild on which worlds, and whether medicine
  needs a machine and the Refiner or is made by the Medic.
- **A fight nobody is watching** and the daily step in the campaign: how
  wounds and sickness are counted for people off screen.
- **Art:** the sick bay row and the job icon are drawn. Still needed: a
  treatment bed for the ground (or the sick bay's bed used there), a
  medicine item, a medicinal crop's looks, and emotes for hurt and sick.

## Out of scope

- Wounds on body parts, and lost limbs.
- Surgery as a detailed procedure, and prosthetics.
- Mental illness beyond what moods, breaks and FTL outcomes already do.
- Age and dying of it.
- Repairing robots, beyond what exists.

## Stage 1 (as built)

Built 2026-12-05 on `claude/wounds-stage1-8f6fa0` from dev a1cb649, with dev
ce276e0 (materials stage 4, made parts) merged in.
Developer reference: [`docs/developer/wounds.md`](../developer/wounds.md);
player docs: `docs/player/colonists.md` ("Wounds and the Medic"),
`docs/player/buildings.md` (Treatment Bed); the Field Manual's new
"Wounds and the Medic" article (`data/tutorial.json` topic `wounds`).
`CampaignVersion` is 20 (materials stage 4 took 19 first): older saves are refused.

### What was built

- **Wounds from hits.** `combat.Hit` gives a `colonist` (the player's
  people, teens, rival human expeditions, an observer run's people) a
  named wound when one hit takes a fifth of its max health or more: kind
  from the damage type, severity from the share taken, cause (the
  attacker's name) and the star date. A graze only takes health; a killing
  hit kills. Several wounds are held at once; a new hit never makes an old
  wound worse. A brawl leaves both a minor break. Vacuum and bite wounds
  are not built (their stages).
- **Slowing**, per kind: a cut slows work, a break slows walking (lost
  steps) and cuts what a gather trip carries, a burn slows work and holds a
  worse mood. Per wound by severity, multiplied, floored.
- **Healing and worsening.** Every wound heals by days: by itself at its
  severity's untreated rate, faster in a bed and while treated. It steps
  down a severity at a time (grave, serious, minor, gone). An untreated
  serious wound rolls each day to turn grave. No infection, no death from a
  wound alone, no lasting traits.
- **Being down.** A grave wound puts the person down: no work, no walking,
  no fighting back, no direct control. They are carried to a bed (a
  treatment bed first) or, if sent to stasis, to the pod. In a bed they
  rest (health and rest as any sleep) and stay there while down. They eat
  only from their own bag.
- **The Medic and the treatment bed.** `treatment_bed` (the drawn infirmary
  bed), buildable aboard or on the ground; only the hurt sleep in it. The
  `medic` job opens while one stands. On shift, unordered, the Medic carries
  the downed, then treats whoever has a wound not treated today: fetches
  medkits from the stores when needed, works beside the patient, and treats
  every wound for a day (a medkit on each serious or grave one while there
  are any, otherwise without one: slower healing, still no worsening).
- **Medkits work.** One per treatment of a serious or grave wound. Someone
  carrying one dresses their own serious or grave wound with it when no
  Medic is at work on the level (a weaker result than the Medic's). The
  recipe is unchanged.
- **The pod pauses a wound.** The wound's clocks are the person's own
  turns, and a sleeper takes none; the wound rides in the pod's `Body`.
- **What the player sees.** The unit modal's Who tab and the entity
  inspector list each wound (kind, severity, cause, star date, how treated
  today or untreated) under "Down" when down; the crew list tags rows
  `[hurt]`, `[down]`, `, treated`, lists the selected person's wounds under
  their health, and a footer counts who is hurt, down and treated today
  and the medkits aboard and on the site in view; the red-cross emote for a
  new wound and now and then for the downed, a heart when treated; news
  (`Crew`) for a grave wound, a wound turned worse, going down and getting
  up; moods `hurt` (the wounds' value while held) and `treated`.
- **Rivals.** Wounded and slowed as the player's people. The simplest rule
  that keeps them from piling up grave wounds: they have no lives or jobs,
  so their camp tends every wound each day without supplies. Their wounds
  never worsen and heal at the plain treated rate; their downed lie where
  they fell until the wound eases to serious (about five days).
- **Debug and vmtest.** `debug wound <name> <kind> <severity>`; state `hurt`,
  `medkits`, crew rows' `wounds`, `down`, `carried`; target `row:crew:<n>`;
  `debug strip <blueprint> bags`; script `wounds`.

### The numbers (all DRAFT)

| What | Value | File |
|---|---|---|
| Who takes wounds | `colonist` | `data/wounds.json` `bodies` |
| A hit leaves a wound at | 20% of max health (minor); 35% serious; 50% grave (a colonist's 20: 4, 7, 10) | `wound_at`, `serious_at`, `grave_at` |
| Kind by damage type | physical, ballistic, bludgeoning (claws, bites, blows of creatures): cut; explosive: break; energy, fire, electric, acid: burn; a person's bare hands and a brawl: break | `damage_kinds`, `unarmed_kind`, `brawl_kind` |
| What a kind slows | cut: work; break: walking and carrying; burn: work, and -3 more mood | `kinds` |
| Slowing per wound | minor 0.9, serious 0.75, grave 0.5 (multiplied, floor 0.4) | `severities[].slow`, `min_mult` |
| Days to step down a severity | minor 3, serious 6, grave 6 | `severities[].days` |
| Healing rate untreated | minor 1, serious 0.5, grave 0.25 | `severities[].untreated` |
| Healing rate treated | medkit 2, plain (Medic, no medkit) 1.25, self (own medkit) 1.5, camp (rivals) 1.25; times 1.5 in a bed | `rates` |
| Worsening untreated, a day | serious 10% (to grave); minor and grave 0 | `severities[].worsen` |
| Hurt mood | minor -3, serious -6, grave -10 a wound, burn -3 more, floor -25 | `severities[].mood`, `kinds[].mood`, `mood_floor` |
| A day of wound time | 75 of the person's turns | `turns_per_day` |
| A treatment lasts | one day | `turns_per_day` |
| Medic's work beside a patient | 6 work steps (Int scales) | `treat_turns` |
| Medkits a Medic takes at once | 3 | `medkit_carry` |
| How far the Medic and a carrier look | 60 tiles (a level apart counts 10) | `reach` |
| A carry gives up | 30 turns without getting nearer, or 600 turns in all; then nobody tries for 750 ticks | `internal/workerai/wounds.go` |
| A self-treatment check | every 10 turns of the first wound | `internal/workerai/wounds.go` |
| Medic job | Int, sharp and warm, shift 8 to 18, keep; +2 a hurt person on the level (up to 6), +5 with nobody in it; a free person rethinks their job once a day while hurt people have no Medic | `data/lives.json`, `internal/workerai/life.go` |
| Moods | `hurt` (the wounds' value, while held); `treated` +5 for 750 ticks | `data/lives.json` |
| Treatment bed | 2 wood, 2 cloth, build time 10, Structures order 32, aboard or on the ground | `data/build.json` |

What these make (derived, for the owner's feel): a minor wound is gone in 3
days on its own. A serious one takes 12 days untreated (8 in a bed) and
has a 10% chance a day to turn grave; treated with a medkit, 3 days (2 in
a bed). A grave one keeps a person down 24 days untreated on the floor, 16
in a bed, 3 with a Medic and no medkits in a bed, 2 with medkits in a bed;
then it is serious and heals as above.

### Choices on open points (for the owner)

1. **Being down** (plan "Open for the build"): a grave wound always puts a
   person down; a hit that would kill still kills (no "down and dying"); the
   downed do not fight back, so in a fight they are usually killed (the
   `gate` vmtest script's repairer now dies this way). With no Medic at
   work, anyone with a life who is awake and idle carries them. Prisoners
   still need a way to be downed and not killed.
2. **A grave wound does not worsen in stage 1** and heals slowly untreated
   (rate 0.25), so nobody stays down for ever with no Medic. Its worsening
   (infection, death) is stage 2.
3. **Creatures' natural attacks** (the default `bludgeoning`) leave cuts,
   **bullets** cuts, **explosions** breaks, **acid and electric** burns.
4. **Each hit is its own wound**; an old wound is not made worse by a new
   hit.
5. **The Medic also treats minor wounds** (without a medkit) and treats
   themself. The Medic job draws people only while someone is hurt (a
   score); it is `keep`, so a Medic, once chosen, keeps the job when nobody
   is hurt.
6. **Rivals** get the camp's daily care (above): the simplest rule that
   works without lives or jobs. Their downed are not carried.
7. **The tutorial** needs no step (nobody is wounded in it; it plays
   through). Its Jobs article names the Medic, and a Wounds article joins
   the Field Manual.
8. **The medkit's text** (its item and its recipe in
   `data/crafting_recipes.json`, DRAFT) now says what it does: a Medic's
   treatment of a serious or grave wound, or dressing one's own.

### What differs from the plan, and why

- The dashboard's wound line is in the crew list (its footer and row tags),
  the dashboard tab where the people are, not a separate panel.
- "A treatment bed holds one patient, one Medic tends a few": a bed holds
  one; there is no limit on how many a Medic tends, they go to the nearest
  untreated.
- The mood for being treated is a reason of its own (`treated`), and the
  plan's "a friend or kin being hurt" mood is not built (stage 2 has the
  moods).

### Not built

Infection, death from a wound, lasting marks and Legends (stage 2);
sickness and medicine (stage 3); greys, hive bodies and animals (stage 4);
vacuum and bite wounds, the sick bay and Surgeon (stage 5); the damaged
opening waking people hurt; how a fight off screen counts wounds (frozen
worlds and the campaign's daily step make none). A downed person cannot be
fed by others.

### Known problems

- A downed person eats only what is in their own bag; one down long with an
  empty bag goes hungry (hunger takes about 18 days from fed to hungry, a
  treated grave wound 2 to 3).
- A downed person is drawn standing (no lying-down look); the emotes show
  it.
- A carry in progress is not saved (no current task is): after a load the
  downed lie where they were and are carried again.
- In the ship's crowded start room the pathfinder's known crowd limit can
  make a carry give up (it is tried again after 750 ticks).
- Adding the Medic job moved the disliked-job hash, so who holds which job
  moved for everyone (as the Farmer and the Refiner did): `TestFarmTrayAboard`
  now sets its Farmer, and the `materials` script was adjusted (below).

### Art

Used: the infirmary bed on `colony_structures.png` (0, 192) for the
treatment bed; the existing red-cross emote (`emotes.Cross`) for hurt and
the heart for treated. Still needed: a hurt emote of its own, a downed
(lying) look for a person, and wiring the Medic's job icon
(`assets/interface/icons.png` row 0, the red cross) once the interface
draws job icons. The ship's sick bay row is for stage 5.

### Checks (at the branch's final code, dev ce276e0 merged in)

- `make test`: pass (game 515 tests, campaign 162). New tests:
  `internal/wounds/wounds_test.go`, `internal/game/wounds_test.go` (each
  sets up its own ship and people; passes with `-test.shuffle=on`, three
  times). `TestFarmTrayAboard` now names its Farmer (who chose to farm
  moved with the disliked-job hash, and a Farmer from the start room's
  bottom row cannot path past the crowd to the tray).
- `make vmtest-all`: all 70 scripts pass, `wounds` new; `make
  vmtest-check`: ok. Three scripts failed on this branch alone and pass on
  dev; their causes, and the script changes:
  - `gate`: the repairer is now downed by the mutant brute and killed, and
    the brute lives, so the script kills the brute by debug.
  - `materials`: the reshuffled jobs leave a harvester with algae in the
    bag at the hunger check (`debug strip algae bags`), and put Cael and
    Corda where the smelter's and the reactor's clicks land (both go into
    stasis first).
  - `parts` (materials stage 4's): with the jobs reshuffled, Cress, its
    Crafter, holds the made machine parts and walks back and forth in the
    crowded start room toward the teleporter pad's store for longer than
    the script waits (the drop-off gives up only after 600 turns), so the
    gun bench never gets them. Corda is the Crafter now; with the Medic
    job removed the script passes as it was.
- `make soak` (all eight), on this branch and on dev ce276e0: every soak
  passes on both. Expedition, autonz, hive run, autonz run and grey run
  tables are identical. Moved rows:
  - observer seed 1 (stairs 6 to 4, cancelled 7 to 8), seed 2 (research lab
    and research 3300 to 3900, stairs 4 to 6, mines 8 to 7, cancelled 6 to
    10), seed 3 (techs 1 to 2, stairs 6 to 1, built 9 to 8: no gun bench,
    cancelled 8 to 6), seed 4 (research 2450 to 2500, built at 10k 9 to 8,
    cancelled 8 to 7), seed 5 (techs 1 to 2, cancelled 5 to 6), seed 8
    (lab and research 2500 to 2450);
  - hive seed 2 (resin at 10k 0.21 to 0.20, biomass 37 to 33, chops 215 to
    218, hunts 480 to 441);
  - greyish seed 2 (crew end 1 to 2, a technician alive, alloy 11 to 10,
    hull plating at 16290 not 12060, hold 31 to 30, cancelled 5 to 6).

  Cause: none is a wound. With a log line on every wound, the ten observer
  seeds, the ten expedition seeds, hive seed 2 and greyish seed 2 made no
  wound at all on the merged code (no soak's fight lands a hit of a fifth
  of a colonist's health). With only the Medic job taken out of
  `data/lives.json`, every moved row (observer 1, 2, 3, 4, 5 and 8, hive 2,
  greyish 2) matches dev ce276e0 exactly: the rows moved because a new job
  moves the disliked-job hash and so who holds which job. No threshold was
  touched. So the soaks do not exercise wounds; the expected slowing of
  the wounded is not visible in them.

## Stage 2 (as built)

Built 2026-12-12 on `claude/wounds-2-d9599f` from dev a380da1 (day length
plan and ship stations stage 1 in). Developer reference:
[`docs/developer/wounds.md`](../developer/wounds.md) (stage 2 throughout) and
`docs/developer/lives.md` (the `wound` trait group, two moods); player docs:
`docs/player/colonists.md` ("Wounds and the Medic": infection, lasting
marks, worry); the Field Manual's Wounds article (`data/tutorial.json`
topic `wounds`). `CampaignVersion` stays 21 (the owner's decision): the new
fields read as zero from a version 21 save, which loads (see the checks).
A wound from such a save reads as uninfected and untreated; its worst
severity reads as its present one and its best care as none, since stage 1
saved neither, so an old wound that was worse or treated before the save
weighs its mark as if it had not been (`TestWoundsLoadVersion21Shape`).

### What was built

- **A wound turning** (decision 2). Each untreated day a serious or grave
  wound rolls twice: to worsen a severity (serious to grave, as in stage 1)
  and to turn **infected**. Being hungry, tired (exhaustion at three
  quarters of their most) or old (50 and over) each multiplies both chances.
  A treated day rolls neither: treatment stops the turning.
- **Infection** is a state of a wound (`Wound.Infected`), so stage 3 can
  hang a sickness on it (`wounds.Infected`, `StepResult.Infected`). An
  infected wound does not heal, and the body gets no health back from sleep
  (an infected sleeper gets up once rested, short of health). Each
  untreated day it either clears by itself (a chance) or takes health. A
  treated day takes none and cures it at the treatment's rate (times the
  bed's); a day of curing clears it. An infected serious wound can still
  worsen to grave.
- **Death from a wound.** The infection that takes the last health kills:
  the body is dead as any other (the cleanup's hook), and the wound is the
  cause: the grave reads "Died star date 12 on the ship, of an infected
  cut.", the `person_died` Legends line ends ", of an infected cut", and
  the news says "Ryn has died of an infected cut." Friends and kin grieve as
  for any death.
- **Lasting marks** (decision 2). A wound that heals rolls for a mark: by
  the worst severity it reached, more if it was ever infected, less by the
  best treatment it had. The mark is drawn by the wound's kind (a cut: weak
  arm or scar; a break: limp or scar; a burn: scar or weak lungs), passing
  over marks the person has. Marks are **traits** of a new group, `wound`:
  the trait system fits them (a stat, need or work effect applied once,
  saved with the person, shown in Traits), with two new effect kinds:
  `walk` for the limp (read by the walking's lost steps, as a break is) and
  `none` for the scar. Like a hop's marks they are never rolled at birth
  nor inherited.
- **Legends and history.** A mark is news, a line of the person's Past
  ("Star date 12: a cut from a stalker healed and left its mark: limp.")
  and a Legends event, `marked_by_wound`. A death is in the Legends and on
  the grave with its cause (above).
- **The mood reasons.** `hurt` holds the infection too (its own extra
  value). New: `friend_hurt` and `kin_hurt`, felt by a person's friends
  (a friend tie or better) and kin when someone goes down, and again when a
  wound turns infected, labelled with who it is for ("Worried for Ryn, their
  sibling"). Each is worried for once a step: those on the same level at the time, and one
  elsewhere when they share a level again while a wound is still held (the
  owner's decision); nobody once every wound has healed. Being treated well stays stage 1's `treated`. A
  friend or kin dying of a wound is stage 2 of the lives plan's grief
  (`grief`, `kin_grief`), as any death.
- **What the player sees.** A wound's line ends ", infected"
  ("Cut, serious, infected: a stalker, star date 12, untreated"), in the
  unit modal's Who tab, the entity inspector and the crew list; the crew
  row's tag `[hurt, infected]`; the crew footer counts the infected; news
  of a wound turning, an infection clearing, a mark, a death. A mark is
  shown apart from the wounds held, as an old wound (the owner asked for a
  permanent wounds signifier; this is a text draft): its own "Old wounds"
  section in the Who tab and the inspector ("Limp: An old wound slows their
  walk."), "Old wounds: Limp" in the crew list's detail, a crew row tag
  `[old wound]`; and among their traits.
- **The pod's pause** covers an infection with no code of its own: its
  clocks are the person's turns, which a sleeper does not take.
- **Rivals** (and an observer run's people) keep the camp's daily care: a
  plain treatment of every wound each day. So their wounds never turn
  infected, and they take no marks and no worry (they have no life to hold
  them). The owner's decision: so until stage 4.
- **Debug and vmtest.** `debug infect <name>`, `debug mark <name> <mark>`;
  state `infected` (crew rows and `hurt`), `marks` (crew rows); script
  `wounds_infection`.

### The numbers (all DRAFT)

A day is 18,000 ticks: 5 minutes at default speed.

| What | Value | Real time at default speed | File |
|---|---|---|---|
| Daily chance an untreated wound turns infected | serious 5%, grave 15% (minor never) | | `data/wounds.json` `severities[].infect` |
| Daily chance an untreated serious wound worsens to grave | 10% (stage 1's, unchanged) | | `severities[].worsen` |
| Odds multipliers | hungry 1.5, tired 1.5 (exhaustion at 0.75 of their most), old 1.5 (age 50 and over; ages are rolled 20 to 60); all three: 3.4 | | `turning` |
| Health an untreated infected day takes | 3 (a colonist has 20) | a full-health person dies in 7 days, 35 minutes, unless it clears; one fresh from a grave hit (10 or less) in 4 days, 20 minutes | `infection.damage` |
| Daily chance an untreated infection clears by itself | 15% | dies anyway: 32% from full health, 52% from 10 | `infection.clear_untreated` |
| Curing a treated infection | 1 day of curing at the treatment's rate | medkit 0.5 day (2.5 min), in a bed 0.33 (100 s); plain 0.8 (4 min); self 0.67 (3.3 min); camp 0.8 | `infection.cure_days`, `rates` |
| Hurt mood while infected | -5 more | | `infection.mood` |
| Chance a healed wound leaves a mark | serious 10%, grave 30%, +20% if ever infected | | `marks.chance` |
| Care's effect on the mark | none 1, camp 0.8, plain 0.8, self 0.7, medkit 0.5 (the best treatment it had) | | `marks.care` |
| Which mark | cut: weak arm 1, scar 2; break: limp 2, scar 1; burn: scar 2, weak lungs 1 | | `marks.by_kind` |
| Limp | walks at 0.85 (a step in seven lost) | | `data/lives.json` trait `limp` |
| Weak arm | works at 0.9 | | trait `weak_arm` |
| Weak lungs | most exhaustion 0.85 (tires sooner) | | trait `weak_lungs` |
| Scar | nothing | | trait `scar` |
| Worry | friend -5, kin -10, for 2 days | 10 minutes | `data/lives.json` `friend_hurt`, `kin_hurt` |

What these make (derived; `TestNoMedicResolves` logs the odds from 2,000
runs of an untreated grave wound, health 10 after the hit):

- **A colony with no Medic still resolves.** An untreated grave wound on
  the floor turns infected in 67% of cases and kills in 45%; down 8.5 days
  on average (42 minutes). Carried to a bed (anyone idle does, with no
  Medic), where sleep restores health while it is not infected: 54%
  infected, 21% dead, 7.9 days down (40 minutes). No run stayed down: every
  one ended healed to serious or dead within 200 days, and most within two
  weeks. A serious wound, untreated, heals in 4 days (20 minutes) with a 5%
  a day chance of infection and 10% of turning grave.
- **Marks:** an untreated grave wound that was infected leaves a mark half
  the time; treated with medkits throughout, 15% (25% if it was infected
  first). A serious one, untreated: 10%; with medkits, 5%.

### Choices on open points (for the owner)

1. **Infection is a second daily roll**, beside stage 1's worsening, not a
   step after grave: a serious wound can turn infected without turning
   grave. A grave wound has no worse severity; untreated, it turns infected
   instead (stage 1's slow untreated healing, 0.25, is kept, so the grave
   wound can heal before it turns).
2. **An infection can clear by itself** (15% a day). Without that, a
   colony with no Medic and no medkits would only see a person in a bed
   heal or die: with it, every case ends, and some recover untreated.
3. **An infection stops sleep giving health back**: otherwise a bed (a
   health a sleep cycle, about 180 a day) would cancel any daily damage and
   nobody in a bed could die of it.
4. **An infection does not heal the wound under it**: the wound's healing
   waits until it clears.
5. **The odds multipliers multiply**, each 1.5: hungry, tired, old. "Old"
   is 50 and over (adults do not age, so it is who they are).
6. **Marks are traits** of a new group; a person can hold each mark once,
   so a second limp is passed over for the kind's other mark, or none.
   "Good treatment" is the best treatment the wound ever had, not a count
   of treated days.
7. **Worry, decided by the owner:** felt when someone goes down and again
   when a wound turns infected, by friends and kin on the same level (the
   ship, or the site), and by one elsewhere when they next share a level
   while a wound is still held; once a step each. The step is the worst
   since they were last whole, so going down a second time before healing
   is not worried for again. Grief stays the mood for a death of any
   cause.
8. **The death's line in a person's history** is the grave's "Died ...,
   of an infected cut" and the Legends; no Past line is added at death (the
   grave shows the Past below it, so it would say it twice).
9. **Rivals' camp care meets infection by preventing it**: their wounds
   are tended every day, so none turns. The simplest rule; rivals' own
   Medics are stage 4.

### What differs from the plan, and why

- The plan's mood "a friend or kin dying of a wound" is the existing grief
  (lives stage 2), not a reason of its own: the grief already names who it
  is for and lasts weeks for kin.
- "Being treated well" is stage 1's flat `treated`, whatever the care (a
  medkit, a treatment bed); the owner kept it so for now.
- An infection is a state of a wound, not a sickness: stage 3 hangs one on
  it.

### Not built

Sickness (stage 3; an infected wound is ready to be one of its causes);
greys, hive bodies and animals (stage 4); vacuum and bite wounds, the sick
bay and Surgeon, wounds off screen (stage 5 and later). Stage 1's known
problems are unchanged (the downed person's standing look, feeding the
downed, a carry in progress not saved). An icon or emote for an old wound
(art).

### The owner's answers (2026-12-12)

1. The death rates with no Medic: kept for now.
2. Rivals keep the camp's care, with no infection, until stage 4.
3. "Treated well": keep stage 1's flat `treated` (+5 for a day, whatever
   the care) for now.
4. Worry for someone elsewhere: only if they are still wounded when they
   see them again. Built (choice 7).
5. A mark under "Wounds": a permanent wounds signifier wanted. Drafted as
   a section and a crew tag of their own (What was built); an icon needs
   art.
6. The save version stays 21 (see the checks).

### Known problems

- With no Medic, a downed person left on the floor dies of an infection
  about twice as often as one carried to a bed; the carry's known crowd
  limit in the start room (stage 1) now matters more.
- An infected person who is not down, once rested, gets up short of health
  and goes back to work; their health only comes back when it clears.
- The soaks make no wounds (stage 1 found none; see the checks), so they
  do not exercise infection or marks.
- A crew row with a wound tag or `[old wound]` can run past the list's
  width, pushing its "· Ship" or site out of sight.

### Art

None new. Drawn and wired 2026-12-17, on `assets/emotes/emotes.png`
(16x16 cells): **hurt**, a red drop, at (32, 32), which was a blank bubble
no emote used; **infected**, a green germ, at (80, 0). The sheet grew from
80x96 to 96x96 for the second, and is now saved as RGBA (it was
paletted). They are `emotes.Hurt` (a new wound, and over the downed) and
`emotes.Infected` (a wound turning, and over the downed while one is
infected); the red cross is no longer used for wounds. Still needed: a lying look for a downed
person (a person is drawn from layers, so this is a turn of the whole
figure in the drawing code and not a sprite), and wiring the Medic's job
icon.

### Checks

- `make test`: pass (game 553 tests, campaign 162; about 105 s). New
  tests: `internal/wounds/wounds_test.go` (turning infected, treatment
  curing, the odds' multiplier, a mark's chance and pick, the no-Medic
  odds), `internal/game/wounds2_test.go` (8 tests: infected with its news,
  page and crew list; treatment stopping it, with the treated mood; an
  infection killing, with the news, the Legends, the grave and a friend's
  grief; a mark, its limp, Past line, Legends and page; the marks'
  effects; the worry of friends and kin and the hurt mood's infection;
  the pod's pause; the save of an infected wound, its care, the worry and
  a mark with its effect). The lives test of marks now covers the wound
  group. The wound and lives tests pass with `-test.shuffle=on`, three
  times. Of five full runs at the final code, one showed two FAIL lines
  whose output was not kept; the other four, before and after, passed.
  The cause is not known; it may be the build-time tests under load.
- The save version stays 21 (the owner's decision). `TestWoundsLoadVersion21Shape`
  strips the six stage 2 fields from a saved level's JSON, loads it, and
  checks the wound is uninfected, untreated, with no worry, an untreated
  serious wound's mark odds, and that a sure untreated day then worsens and
  infects it. `make test` again in full after the revert: pass;
  `make vmtest SCRIPT=save_load` and `SCRIPT=wounds_infection`: pass.
- After the owner's answers (worry on meeting again, the old wounds shown
  apart): `TestWoundWorryOnMeetingAgain` new; `make test` in full: pass
  (game 555, campaign 162); `make vmtest-all`: all 76 pass;
  `make vmtest-check`: ok; `make soak` again: all eight pass, every table
  still identical to dev a380da1.
- `make vmtest-all`: all 76 scripts pass (about 135 s), `wounds_infection`
  new; `make vmtest-check`: ok. Run again after the Field Manual's text
  changed: all pass.
- `make soak` (all eight), on this branch and on dev a380da1 from a
  worktree, about 8 minutes each: every soak passes on both, and every
  table is identical, row for row. Nothing moved: as stage 1 found, no
  soak's fight lands a hit of a fifth of a colonist's health, so no soak
  makes a wound, and with no wound nothing of stage 2 runs (the only code
  on every body's path, the limp in `WalkSlowed` and the sleep cycle's
  infection check, changes nothing for a body with no mark or infection).
  The new traits are never rolled, so no one's traits moved. The soaks
  still do not exercise wounds.

## Stage 3: sickness (design note)

Written 2026-12-23 on `claude/sickness-note-0eaf1c` against dev 2f53462
(`CampaignVersion` 15). Docs only: nothing here is built. It was made by
reading the code, not by playing it. **Every number and every name here is a
DRAFT.** Only what is quoted or cited as a decision is the owner's; every
recommendation, and every reading of the code, is this note's own. The odds
given come from a throwaway simulation of the draft numbers (20,000 runs
each, for people who are fed and get no health back from sleep), not from
the game.

### In short

- **Five sicknesses and one condition.** Landing fever, Spore lung, Blood
  fever, Radiation sickness and Gut rot, each with one cause; and Underfed,
  for long hunger, which food cures and not the Medic.
- **About one world in six is sick.** A scan warns of it. The full enviro
  outfit keeps it out.
- **One of the five passes between people:** Landing fever.
- **Medicine is made at the workbench from feverwort,** a plant that grows
  wild in forests and in a grow tray aboard.
- **People off screen need nothing new:** they are either played in full or
  they stand still.
- **One thing should be mended first.** Someone who is down is fed by
  nobody, and hunger now kills them in about a day.

### What is true today, and where the plan or the brief is wrong

1. **Hunger is not slow any more.** "Open for the build" says about 3.75 a
   day; stage 1's known problems say 18 days from fed to hungry. Both date
   from the 750-tick day. Hunger still rises a point every 200 ticks, so
   with the 18,000-tick day (`day_length_plan.md`) it is **90 a day**, on a
   scale of 100. From full:

   | Point | Hunger | Time from full | At default speed |
   |---|---|---|---|
   | Hungry | over 70 | 0.8 of a day | 4 minutes |
   | Starving | over 90 | 1 day | 5 minutes |
   | Dead | starving takes 1 health a turn | 200 ticks later | about 3 seconds |

   So nobody is ever hungry for days on end: they eat within a quarter of a
   day of getting hungry, or they die. "Long hunger" has to be added up
   over many meals (point 5).
2. **Someone who is down starves.** They eat only from their own bag
   (`lieDown`, `eatFromBag` in `internal/workerai/wounds.go`). Nobody brings
   them food, though prisoners and children are both fed from the stores. A
   grave wound with no Medic keeps a person down for more than five days
   even in a bed, so with an empty bag hunger kills them before the wound
   does. Stage 2's odds for a colony with no Medic (21% dead in a bed) leave
   hunger out, so they read better than play would be. A sickness that puts
   people down makes this matter more.
3. **Long exposure to radiation cannot happen.** The plan's cause is "long
   exposure". A radiated tile takes 1 to 3 health a turn from anyone
   unprotected, so a full-health person dies in 7 to 20 turns: one to three
   seconds. Radiation sickness has to be about a crossing survived.
4. **The outfit is worn by default and costs nothing.** Landing parties
   beam down in it (`enviro_outfit_plan.md`, decision 4), wearing it has no
   cost "for now" (decision 7), and nobody takes it off on the ground by
   themselves. With "sickness needs the full set" (decision 3), a party the
   player leaves alone never catches a world's sickness. Point 3 says who
   does, and question 5 asks about it.
5. **There is no water need,** so bad water cannot be a cause.
6. **Smaller things out of date in this plan:** stage 1's table gives wound
   days of 3, 6 and 6, and a day of 75 turns (`data/wounds.json` has 1, 2
   and 2, and 1,800); a wound kind, vacuum, was added since.
   `starvingReportTicks` (750) is longer than a full-health person takes to
   starve (200), so by the numbers the ship's "X is starving" alert may come
   too late or never. That is not this stage's work, and it was not run.

Facts that help:

- **Infection already behaves like a sickness:** daily rolls, health lost on
  an untreated day, a cure by treatment, no health back from sleep, a death
  with a named cause. All its clocks count the person's own turns.
- **Being short of air already names a wound by the health lost**
  (`AirSystem`). Radiation can do the same.
- **A crop is data:** a row in `farm.crops` with its climate, a wild plant,
  a seed and an item. Farming's stage 4 says a medicinal one can be added so.
- **The game already hints at one:** the `toxic_bloom` event puts spore pods
  on alien, ocean and temperate worlds, and its text says "anything that
  brushes them sickens". Today a pod only hits for health.
- **A site can be described from its seed, before it is built or saved**
  (`internal/game/site_condition.go`, the Star Map's "From orbit" line).

### 1. What a sickness is

**Exists:** the wound: a severity, clocks in the person's turns, treatment
that lasts a day, the odds raised by hunger, tiredness and age, being down,
the Medic, the bed, the pod's pause, worry, marks, a named death.

**Missing:** anything that belongs to the whole body, that starts mild and
gets worse before it gets better, that can be caught, or that a person is
safe from afterwards.

**Recommendation: a sickness is its own thing beside a wound, run by the
same rules where they fit.**

| | A wound | A sickness |
|---|---|---|
| Starts | at its worst, by a hit | mild, by a cause (radiation: by the dose) |
| Runs | eases a step at a time | each untreated day it may climb a step; otherwise it eases |
| Acts on | what its kind slows | the whole person |
| Treated with | a medkit | medicine |
| Afterwards | perhaps a mark | perhaps a mark; Landing fever and Spore lung are never caught twice |
| How many | several | one of each kind |

- **Severities are the wound's words:** minor, serious, grave.
  - *Minor:* works at 0.9. Up and about.
  - *Serious:* works at 0.75 when they work at all, and keeps to a bed
    (point 7).
  - *Grave:* down, as with a grave wound: carried, laid in a bed, fed. Each
    untreated day either takes 3 health or, 15 times in 100, breaks and
    eases to serious. That is stage 2's infection, number for number.
- **No health back from sleep while it is serious or grave,** for stage 2's
  reason: otherwise a bed cancels any daily loss.
- **Hungry, tired and old** raise an untreated day's chance of getting
  worse, by the multipliers wounds have (1.5 each).
- **Mood:** a reason of its own, "Sick" (-3, -6, -10). Friends and kin worry
  when someone is down with it, by the worry that exists.
- **Death** reads "of Landing fever" in the news, on the grave and in the
  Legends.
- **On the person's page:** a "Sickness" section above Wounds, a line each:
  "Landing fever, serious: Kestrel, star date 12, treated with medicine".
  "Has had: Landing fever" goes under Old wounds.
- **On the crew list:** the row tag `[sick]`, or `[down, sick]`; the footer
  gains "sick 2" and "medicine 4". Rows with tags already run past the
  list's width (stage 2's known problem), so one tag carries both words.
- **Above them:** the drawn green germ (`emotes.Infected`) stands in.

*Why its own thing:* a sickness put in the list of wounds would use up
medkits, slow by wound kind and show under Wounds, and every reader of that
list would need an exception. *Main alternative:* a new wound kind; less
code, and it reads wrong to the player.

**Whose:** how it runs and reads, the owner's. Where it lives in the code,
the build's (suggested: a `Sickness` component and `data/sickness.json`,
with one "is this person a patient" question asked by the Medic, the beds
and the carrying).

### 2. The kinds

**Recommendation: five.** Decision 6 names the causes; each has one or two.

| Name | Cause | What it does | Worst | Passes on | Player's line (DRAFT) |
|---|---|---|---|---|---|
| **Landing fever** | the air of some temperate worlds | slow work; the one that can sweep a crew | grave | yes | "Every crew brings home a story about it. Not every crew brings home everyone." |
| **Spore lung** | the air of some alien and ocean worlds; a spore pod's burst | slow work, tires sooner; untreated, can leave weak lungs | serious | no | "A cough that starts under strange trees and stays." |
| **Blood fever** | an infected wound left untreated | slow work, health lost daily | grave | no | "The wound is not the trouble now. The blood is." |
| **Radiation sickness** | crossing radiated ground unprotected | slow work, set by the dose | grave | no | "They walked out. It walked out with them." |
| **Gut rot** | raw algae, raw beans or raw lichen | gets hungry half again as fast, slow work | serious | no | "Eat it cooked." |

How each runs:

- **Landing fever.** Three days a step. Each untreated day it climbs from
  minor 25% of the time and from serious 15%. It shows half a day after it
  is caught, and passes on only once it shows. By the simulation:

  | From the first day | Turns serious | Turns grave | Dies | Ends in |
  |---|---|---|---|---|
  | Nothing, on the floor | 44% | 30% | 21% | 9 days |
  | Nothing, in a bed | 25% | 11% | 6% | 4 days |
  | Medic, no medicine, in a bed | 25% | 3% | 0% | 2.7 days |
  | Medic and medicine, in a bed | 25% | 0% | 0% | 1.9 days |

  Treatment starts a day after it shows in these runs. A day is five minutes
  at default speed.
- **Spore lung.** Three days a step, 20% a day to turn serious, never grave.
  About seven days untreated, two with medicine. A serious case never
  treated leaves weak lungs 15 times in 100.
- **Blood fever.** An infected wound's first bad day starts it, at serious.
  From then on **it takes the infection's 3 health a day instead of the
  infection, not as well,** so stage 2's death rates stay where the owner
  kept them. For the same reason any treatment at all stops the loss, as it
  does for an infection now (not the halving of point 4). What is new is that
  they work slowly and keep to bed. It ends when the infection clears. A
  medkit still cures it through the wound; medicine does as well as a medkit.
- **Radiation sickness.** The health one crossing takes sets it, by the
  wounds' own shares: a fifth, minor; 35%, serious; half, grave. Two days a
  step. A grave one left untreated on the floor kills about 6 in 10; with
  medicine in a bed, none, in two days.
- **Gut rot.** Each such meal is a chance: 2% for raw algae, 5% for raw
  beans or lichen. Fruit, grain, tuber, gourd, milk and bloompods are safe
  raw. A day and a half a step; it passes by itself in about two days.
  Cooking always makes food safe.

**Left out, and why:**

- **Stale air and crowding aboard.** Stale air is already a mood and a slow
  refill, and a crew cannot help being crowded in the opening, so a sickness from it
  would punish every run's first days.
- **A desert, frozen or moon sickness.** The moon has no air and plenty of
  radiation. The other two can have one with content variety's new worlds.
- **A sickness in an animal's bite:** wounds stage 4.
- **The growth's sickness:** with `derelicts_corruption_plan.md`, stage 5.
- **Anything from FTL.** Its marks are deliberately not explained away as
  illness (`setting_lore.md`).

*Main alternative:* three kinds (Landing fever, Blood fever, Radiation
sickness), leaving Spore lung and Gut rot for later. Each is a row of data
once the rest works, so little is saved, and alien worlds and raw food would
have no sickness.

**Whose:** the owner's.

### 3. Which worlds, how the player learns, what protects

**Exists:** a site's map type and biomes, its archetype's tags, its story
event, its seed. There is no "sick" tag, and none of the tags (`biomass`,
`hostile`, `radioactive`, ...) means it.

**Recommendation: the map type gives the chance, the site's seed decides.**

| Map type | Sickness | Chance |
|---|---|---|
| Earth-like | Landing fever | 30% |
| Alien | Spore lung | 50% |
| Ocean | Spore lung | 35% |
| Any of these with the `toxic_bloom` story | Spore lung | always |
| Desert, frozen, moon, asteroids, stations | none | 0 |

By the archetypes' weights that is about one site in six: some 14 of a
medium galaxy's 80 systems, before the exceptions. **Never sick:** worlds within the safe start
radius of a landfall (the rule that already keeps threats off a first
landing), the Training Ground, and a mission's own world.

*Why the seed:* nothing new is saved, a scan can know before anyone lands,
and the odds are one table to tune. *Main alternative:* by biome under the
person's feet, so the forest is sick and the plains beside it are not; finer,
but the player cannot see biome edges as a health risk, and the Star Map
could not say it in a line.

**How the player learns:**

1. **The scan.** An identified world's pane on the Star Map gets a line with
   "Grows:" and "From orbit:": "Air: carries a sickness. Enviro gear
   advised." It does not name it.
2. **The landing.** Beaming down someone without the full set there says so
   on the Star Map: "Down without the full enviro outfit: the air here
   carries a sickness."
3. **The first case.** News: "Ryn has Landing fever, the first on Kestrel."
   From then on the world's line names it.

*Main alternative:* the scan says nothing and the first case is the news. A
better story once; after that it is a trap the player could not have seen.

**What protects:**

- **The full enviro outfit, or a space suit,** completely: the vacuum check
  (`ResistsVacuum`) is the full-set rule decision 3 asks for.
- **Having had it.** Never caught again.
- **Staying aboard,** and a pod.
- **Nothing built, in this stage.**

**Who catches it.** Each day on the ground without the full set is a 10%
chance, so half an unsuited party has it within a week. Because the outfit
is on by default, that means: people wearing armour in place of a piece;
teens, who grow into a uniform with no outfit; people joined or found; and
anyone the player sends down in uniform. That is a small group on purpose:
the outfit is how you live on a sick world, and a colony that means to stay
must make outfits for its children or let them have the fever once.

*Main alternative:* a cost to living in the outfit (a mood of -3 for a day
sealed in it on the ground), so that a settled colony wants to take it off.
It makes sickness matter more, and it reopens decision 7 ("no cost for now,
watched in play"), so it is question 5.

**Whose:** the owner's.

### 4. Treatment, the crop and medicine

**Exists:** the Medic, the treatment bed, one treatment a day, medkits from
cloth and biomass at the workbench (a Crafter's work), and a farm that
takes a new crop as data. No medicinal item. The hold starts with
no medkits, and with the cloth and biomass to make them.

**Recommendation: feverwort.**

- **The plant:** feverwort, a bitter grey-green herb. Wild in forest and
  alien forest, a few to a map, so the cure grows where the sickness does.
- **Growing it:** a farm plot on temperate soil in the light (forest,
  plains, alien forest), or **a grow tray aboard,** whose climate it suits.
  Four days, 20 leaves a harvest, 2 seed back. Not food.
- **Medicine:** 2 feverwort at the **workbench, by the Crafter,** as a
  medkit is. One harvest is ten medicine; a crew of six who all caught
  Landing fever would use most of that. No research needed.
- **Found:** in the `medical` lockers of old stations beside the medkits (1
  to 3, half the time), and **4 in the hold at the start,** so the first
  case can be treated before there is a crop.
- **The Medic** treats a sickness as a wound: fetches medicine as they fetch
  medkits, works beside the patient, once a day, one medicine each. Gut
  rot gets none unless it turns serious, to save it.
- **What medicine changes.** With it a day neither gets worse nor takes
  health, and healing runs at 2. **Without it the Medic halves the harm:**
  half the chance of getting worse, 1 health a day and not 3 at grave,
  healing at 1.25.

*Why the workbench and not a Refiner's machine:* the materials plan's rule
is that the Refiner turns raw things into materials and a bench makes the
thing itself. The sick bay's pharmacy cabinet can take it over later.

*Why plain treatment is weaker here than for a wound:* a Medic without a
medkit already stops a wound from worsening. If that held here, medicine
would save a third of the time and nothing else, and nobody would plant the
crop. Decision 8's "still helps, slowly" holds.

*Main alternative:* no crop: medicine from biomass, as the medkit is. Two
rows of data fewer, and no reason to look for a plant or give a tray to it.

**The medkit stays cloth and biomass.** The materials plan leaves "something
medicinal" open. Feverwort in it would take treatment for wounds away from
every crew until they find a forest. *Alternative:* 1 cloth and 1 feverwort,
once medicine has been played with.

**Art wanted (stand-ins until drawn):** a wild feverwort plant, its leaf and
seed, a medicine item, a row on `crops.png`, an emote for sick.

**Whose:** the owner's; the wild plant's counts, the build's.

### 5. Long hunger

**Exists:** hungry and starving as thresholds, the hungry mood (-10 while it
lasts), hunger raising a wound's odds.

**Missing:** any memory of it. Someone fed just enough to live, day after
day, is as strong as anyone the moment they eat.

**Recommendation: Underfed, a condition and not a sickness.** Every turn
spent hungry adds one; every four turns fed takes one off.

- **Underfed at half a day's worth** (900): works at 0.9, "Underfed" -5.
- **Badly underfed at a day's worth** (1,800): works at 0.75, -10, no health
  back from sleep, and a sickness or wound worsens as for the hungry even
  when they have just eaten.
- **It never kills.** Starving does that already.
- **Food cures it,** over a day or more; the Medic cannot.

By the draft numbers, a crew that eats when hungry never reaches it. One
living on a single raw mouthful each time they are about to starve is
underfed in a day and a half and badly so in two and a half.

It reads on the person's page beside Hunger ("Hunger: 40 / 100, underfed")
and on the crew row as `[underfed]`.

*Why not a sickness:* its cure is food, so a Medic at its bedside would do
nothing. *Main alternative:* a sixth sickness, "Wasting", that medicine
slows: it gives decision 6's "bad food and hunger" one name, and tells the
player to do the wrong thing about it.

**Whose:** the owner's.

### 6. People off screen

**What each does today:**

| Who | What runs |
|---|---|
| A ship of the player's, seen or not | every step, in full |
| A loaded world with the player's people, not in view | every step, a little behind when several are loaded |
| A frozen world (past the 3 kept loaded) | nothing; the Star Map says it "stands still until you open it" |
| A sleeper in a pod | nothing; decision 7 pauses them |
| A long journey, fast-forwarded | every step, faster |
| Rivals' crews off screen | a head count a day; no bodies |

**Recommendation: build nothing for it.** Sickness counts the person's own
turns, as wounds do. Where people are played they sicken and mend in full;
where they stand still, so does the sickness. The daily step makes and
changes none. What they have, have had and are owed in hunger goes with them
into a pod or a frozen world's file.

**Rivals and an observer run's people** catch nothing, by stage 2's rule for
their wounds ("their camp tends them"), until stage 4 gives them Medics.
**Prisoners** can fall sick and are the Medic's patients, as with wounds.

*Why:* it is true to what the player sees, and costs nothing. *Main
alternative:* a daily roll for frozen worlds and rival camps, so that a
colony left alone can come back smaller. That is a death the player could
not see or prevent, on a world where hunger and wounds stand still.

**Whose:** the owner's.

### 7. Quarantine and the ship

**Exists:** Beam Up takes anyone open to the sky and asks nothing about their
health. Coming aboard stows the outfit. Pods, treatment beds, rooms with
doors, Suit up. No order keeps a person in one room.

**Recommendation:**

- **Yes, a sick person brought aboard can sicken the crew.** Landing fever
  passes to someone who spent an hour (75 turns) of the day within 2 tiles
  of a person who has it and shows it: a 15% chance that day. Walls stop it.
  The full outfit stops it. Sleepers in pods are safe.
- **The serious keep to bed by themselves.** They go to a treatment bed
  (today only the hurt may use one), or their own with none free, get up to eat, and go back to work when it eases
  to minor. This is the quarantine: where the treatment beds stand is where
  the sick are.
- **Beam Up warns and does not refuse:** "Ryn has Landing fever. It passes
  to people nearby." The half day before it shows is the risk that is left.
- **What the player can do:** put treatment beds in a room off the way; leave
  the sick below; put them on ice; suit up the Medic; hold a party on the
  ground for a day before bringing them home.

*Main alternative:* nobody lies down unless ordered. It keeps more hands at
work, and leaves the player to hunt for whoever is coughing at the stove.

**What waits, and what this stage leaves for it:**

- **Ship stations stage 3 (sick bay, Surgeon):** the Surgeon is the Medic's
  work with better rates, so rates stay in data by who treats and with what;
  the quarantine tube is a bed that nothing passes out of; the pharmacy
  cabinet, a store for medicine and perhaps where it is made; the diagnostic
  arch could show a fever in the half day before it shows.
- **Wounds stage 4 (greys, hive, animals, rivals):** each kind lists the
  bodies it takes; a bite can start one.
- **Wounds stage 5 (the growth):** one more row, its cause a tile or a plant.

**Whose:** the owner's; how the hour near someone is counted, the build's.

### 8. Feeding someone who is down

**Exists:** see "What is true today", 2.

**Recommendation: mend it first, as a piece of its own.** Whoever would
carry the downed brings food: the Medic on shift, else anyone idle, takes a
meal from the stores to a person who is down and hungry. It helps wounds as
they are now, whatever is decided about sickness.

*Main alternative:* food reaches a person in a bed from the stores by
itself, as it reaches a prisoner. Less work and less to see.

**Whose:** the owner's, as a player notices it.

### 9. What it would move

- **The save version: no change needed, by my reading.** Everything new is an
  added field or component that reads as empty from an older save, the case
  in which the owner kept the version in stage 2. One effect to accept: in a
  campaign under way, a world already settled may turn out to be sick.
  *Alternative:* raise it. Ship combat is changing the number on its own
  branch, so the build would take the next one free when it merges.
- **The soaks** (`make soak`, eight):
  - *A world's sickness reaches none of them, by my reading.* The observer
    soak lands at the campaign's start system, inside the safe radius, and
    its people beam down in the full set. The other soaks' people are rivals,
    an observer run's or other races, with at most one colonist of the
    player's beamed down to watch, in the full set.
  - *Hunger and raw food do reach the observer soak:* its people have lives
    and eat what they find. Underfed is counted only for people with a life,
    so the hive's and the rivals' bodies skip it.
  - *A new wild plant reaches any soak on a forest map.* It is placed from
    its own random stream, as farming's stage 4 plants are, so nothing else
    on the map moves. But if the hive, the autonz and the greys may forage it
    for biomass, as they do farming's wild plants, their rows can.
  - *No new job,* so nobody's job moves (the cause of every moved row in
    stage 1).
  - *Every sickness roll draws from its own source,* seeded by the person
    and the day, and never the shared one. Then a run in which nobody falls
    sick or goes hungry is the same run, row for row, and any row that moves
    has a cause that can be named.
  - *To show it:* the observer table gains three columns (sick, underfed,
    died of it). The thresholds stay as they are. If a seed loses people to
    Gut rot or Underfed, the draft numbers are wrong and they change, not
    the thresholds.
- **Work speed, needs and beds** are code every colony runs. Each reads
  nothing for a body with no sickness.
- **The tutorial:** no step. The Field Manual's Wounds article gets a sister
  page.

### Build order, in pieces

The stage's build order (see "The owner's answers (2026-12-23)"). Each can be played and merged alone. Long checks once per piece, on its last
commit.

1. **Feeding the downed.** Small. Play: wound someone gravely with an empty
   bag and watch them be fed.
2. **Sickness, with the causes already in the game:** the component, how it
   runs, the page, the crew list, news and Legends; Radiation sickness and
   Blood fever; the Medic treating without medicine; the serious keeping to
   bed; the pod's pause. Play: order someone unsuited across radiated
   ground.
3. **Medicine:** feverwort wild, in plots and in trays; the recipe; the
   Medic using it; the four in the hold and the old stations' lockers. Moves
   the map content, so its soaks are read alone. Needs the art, or
   stand-ins.
4. **Sick worlds:** Landing fever and Spore lung, the scan's line, the
   outfit, having had it, passing it on, the Beam Up warning, spore pods.
   Play: land on a sick world in uniform and bring someone home.
5. **Food:** Gut rot and Underfed. Last, because it touches needs and the
   observer soak.

Pieces 1 and 2 do not touch ship combat's files, as far as I can tell. Its
2b may wound people through `internal/wounds`, so whichever is second should
merge `dev` first.

### Questions for the owner

All twelve are answered: see "The owner's answers (2026-12-23)" below.

The four the plan has waited on:

1. **The sicknesses and their worlds.** Five: Landing fever (3 in 10
   temperate worlds, the only one that passes between people), Spore lung
   (half of alien worlds, a third of ocean ones), Blood fever (an infected
   wound left alone), Radiation sickness (crossing radiated ground) and Gut
   rot (raw algae, beans or lichen). Never on a first landing.
   *Recommended:* yes, with these names. *Alternative:* only Landing fever,
   Blood fever and Radiation sickness for now.
2. **The crop and medicine.** Feverwort, wild in forests, grown in plots and
   in trays aboard; two leaves make one medicine at the workbench; four
   medicine in the hold at the start. The medkit stays as it is.
   *Recommended:* yes. *Alternative:* no crop; medicine from biomass.
3. **Long hunger.** Time spent hungry adds up and good meals pay it off. At
   half a day's worth a person is Underfed: slower and unhappy; at a day's
   worth, much slower, and sleep gives no health back. Food cures it, and it
   never kills by itself. *Recommended:* yes. *Alternative:* a sickness,
   Wasting, that the Medic treats.
4. **People off screen.** Nothing new: sleepers and frozen worlds stand
   still, ships and loaded worlds run in full, and rivals catch nothing
   until stage 4. *Recommended:* yes. *Alternative:* a daily roll for them,
   so a colony left alone can sicken.

Others a player would notice:

5. **The outfit makes a sick world safe, and it is on by default.** Keep
   that, so only the unsuited (armour in place of a piece, grown children,
   people who joined, anyone sent down in uniform) are at risk?
   *Recommended:* yes, and watch it in play. *Alternative:* a small mood
   cost for a day sealed in it on the ground, so colonies want to take it
   off.
6. **Feeding the downed,** first and on its own: the Medic, or anyone idle,
   brings a meal. *Recommended:* yes. *Alternative:* food reaches them in a
   bed by itself, as it does a prisoner.
7. **Do the seriously sick go to bed by themselves,** and stay off work until
   it eases? *Recommended:* yes. *Alternative:* they work on, slowly, until
   ordered.
8. **Does the scan warn that a world is sick,** without naming the sickness
   until the first case? *Recommended:* yes. *Alternative:* no warning.
9. **Does Beam Up warn about a catching case and still allow it?**
   *Recommended:* yes. *Alternative:* it refuses until the case has passed.
10. **The Medic without medicine only halves the harm** (without a medkit
    they stop a wound getting worse). *Recommended:* yes, or medicine is
    hardly worth growing. *Alternative:* the same as for wounds.
11. **Do babies and children fall sick?** They take no wounds today, and have
    8 and 12 health. *Recommended:* no, for now; teens do. *Alternative:*
    they catch it and cannot die of it.
12. **The save version stays,** so a campaign under way goes on, and a world
    already settled may turn out to be sick. *Recommended:* yes.
    *Alternative:* raise it, and start fresh.

### The owner's answers (2026-12-23)

Shown the twelve questions with their recommendations and alternatives, and
asked by the coordinating session "Do you approve the twelve
recommendations, or want the outfit to carry a cost on question 5?", the
owner answered: "Approve all twelve".

So questions 1 to 12 are decided as recommended above. This is the owner's
approval of the recommendations, not their own wording for any of them. The
names and numbers stay DRAFT. The build order is the five pieces above;
nothing is built, and piece 1 (feeding the downed) starts on the owner's
word.

**On question 5, a note of the coordinator's, not the owner's:** with the
outfit on by default, free, and keeping a sick world out completely, the two
world sicknesses (Landing fever and Spore lung) do nothing unless the player
lands in uniform. The owner was offered a cost on the outfit and kept the
recommendation, which says to watch it in play.

## As built (stage 3, piece 1: feeding the downed)

Built 2026-12-23 on `claude/feeding-the-downed-4f5872` from dev 4efb24b
(`CampaignVersion` 17, unchanged: nothing new is saved). Question 6 as
approved: someone brings food to the downed. Developer reference:
[`docs/developer/wounds.md`](../developer/wounds.md) ("Feeding the downed");
player docs: `docs/player/colonists.md`. Every number and string is DRAFT.

### What was built

- **Who brings it.** The Medic, while one is at work on the level; else the
  nearest person awake with nothing to do, as with carrying. When it is
  urgent, anyone who can come: the free first, then someone at work they can
  put down, then a sleeper, and last someone called to a post in a fight or
  hungry themselves. Never the drafted, those keeping to themselves, someone
  the player sent somewhere or is controlling, or a robot.
- **What and from where.** What a person would eat: a food item from the
  bringer's bag, else from the nearest store on the level. With no such food
  anywhere there, raw food, enough of it for a meal (`meal_worth`).
- **When.** Past hunger 60, unless they have food of their own (they eat that
  when hungry, over 70). Raw food in their own bag is now eaten too, when
  there is no other.
- **How.** The bringer walks to them, in a bed or on the floor, works three
  turns beside them, and they eat it. The meal counts as any meal does (its
  mood, the food line).
- **What the player sees.** The bringer's task, `bring_food`, and "Fed Ryn"
  in the log; a "Food:" line under "Down" on the downed person's page, in the
  inspector and in the crew list's detail; an alert when it is urgent and
  nothing is on its way, once each time they go hungry, with the reason.
  Aboard a ship the alert is in the ship's log and stops a fast forward.
- **Who gets it.** The player's people aboard and on a site; rival human
  camps and an observer run's expedition too (the same code, with no Medic,
  by day and night, and no alert). The hive, the autonz and the greys take no
  wounds, so nobody of theirs is ever down. A prisoner who is down is fed
  from the stores as before.

### The numbers (all DRAFT, `data/wounds.json` `feeding`)

| What | Value | Why |
|---|---|---|
| A meal is brought past hunger | 60 | under "hungry" (70): a meal of 40 eaten in the evening then lasts the night's 6 hours |
| Urgent, and the alert | 80 | 2,000 ticks (about 33 seconds at default speed) before starving at 90 |
| Work beside them | 3 turns | |

A failed bringing is tried again after 750 ticks, and gives up after 600
turns: the carry's own numbers.

### Choices the note did not cover (approved)

1. **Sleepers are woken when it is urgent.** Hunger goes from hungry to dead
   in under six hours and the night is six, so a rule of "anyone awake" would
   let people die in bed at night. *Alternative:* only those awake.
2. **People at work are fetched only when it is urgent.** *Alternative:*
   never; they come when their task ends.
3. **Robots do not bring food,** as they do not carry. A ship with only
   robots awake lets a downed person starve, with the alert. *Alternative:*
   robots do, when no person can.
4. **The bringer gives the food in their own bag first,** even their own
   ration, and eats from the stores later. *Alternative:* the stores first.
5. **Rival camps feed their downed.** *Alternative:* leave them to starve as
   before, until stage 4.

**The owner's answer (2026-12-23).** Asked "Keep the five feeding choices as
built?", the owner answered: "Keep all five". This approves the five
recommendations above; it is not the owner's own wording for any of them. The
numbers and strings stay DRAFT.

### Where the note was wrong or thin

- "Whoever would carry the downed" is people awake and idle: see 1 above.
- Its table of hunger holds: run in a test, a healthy person with no food
  died 200 ticks after they began to starve. The ship's "X is starving" alert
  waits 750 ticks (`shipStarvingReportTicks`), so it did not come before the
  death, and by these numbers never can. Not changed: outside this piece.

### Known problems

- The downed person's page is written when it is opened, so its "Food:" line
  can be a moment old.
- The Field Manual's Wounds article does not mention feeding (another branch
  was editing the manual).

### Checks (ready to look at)

Build, vet, the packages changed, `make vmtest-check`; new tests in
`internal/game/feed_downed_test.go` with the wounds and prisoners tests,
shuffled, three times; scripts `feed_downed` (new), `wounds`,
`wounds_infection` and `prisoners_surrender`. Not run: `make test` in full,
`make vmtest-all`, the soaks. `TestNobodyDownRunsTheSame` runs a ship for
4,000 ticks with and without the feeding and finds no difference; all of it
starts from a downed person's own turn, so only a soak row in which a person
goes down should move.

## As built (stage 3, piece 2: sickness)

Built 2026-12-23 on `claude/sickness-piece2-352b94` from dev 7fb255f
(`CampaignVersion` 17, unchanged). Developer reference:
[`docs/developer/wounds.md`](../developer/wounds.md) ("Sickness"); player docs:
`docs/player/colonists.md`; the Field Manual's new "Sickness" page. Every number
and string is DRAFT.

### What was built

- **Sickness is its own thing beside a wound** (`Sickness` component,
  `internal/sickness`, `data/sickness.json`), with the wounds' three severities.
  Minor: works at 0.9. Serious: works at 0.75 if at all, keeps to bed, no health
  back from sleep. Grave: down.
- **Radiation sickness.** Health lost on radiated ground is added up; ten turns
  off it end the crossing, and the total says how sick they are, by the shares a
  hit is judged by (4, 7 and 10 of a colonist's 20). Under a fifth, nothing.
- **Blood fever.** An infected wound's first untreated day starts it, at
  serious. It takes no health of its own: the infection's 3 a day goes on, and
  the death is named for the fever. It is grave while the infected wound is, and
  over when the infection is. A treatment of the wound is its treatment.
- **The Medic without medicine** treats a sickness once a day: half the chance of
  getting worse, 1 health a day and not 3 when grave, healing at 1.25. Medicine
  is one more row in the data (piece 3).
- **The serious go to bed by themselves,** by day too: a treatment bed first, then
  their own, then the floor where they are. They get up to eat and go back, and
  work again at minor.
- **The grave** are carried, laid down, fed and treated by the code for the
  gravely wounded, whether or not they were ever hurt.
- **The pod** stops it, and a crossing not yet counted, with no code of its own.
- **Who.** People with a life (teens too) and prisoners the player holds. Not
  babies or children, rival camps or an observer run's people.
- **What the player sees.** A Sickness section above Wounds; "Has had:" under Old
  wounds; `[sick]`, `[down, sick]`, `[hurt, sick]` on the crew row; "sick 1" in
  the footer; news; the green germ; a "Sick" mood; friends' worry; a death "of
  Radiation sickness" in the news, on the grave and in the Legends.

### In play: ordering someone unsuited across radiated ground

The hover warns, as before. They lose 1 health a tile at radiation 80. About a
second and a half after they are clear, the news: "Idris has Radiation sickness
from radiated ground: serious, and is keeping to bed." They walk to the
treatment bed in the working day and stay there. Twenty tiles kill outright.

### The numbers (all DRAFT, `data/sickness.json`)

| What | Minor | Serious | Grave |
|---|---|---|---|
| Work | 0.9 | 0.75 | down |
| Mood | -3 | -6 | -10 |
| Healing rate untreated | 1 | 0.5 | 0 |
| Health an untreated day takes | 0 | 0 | 3, or 15% it breaks and eases |
| Radiation sickness: chance a day of a step worse | 10% | 10% | |

Radiation sickness: 2 days a step. A bed: 1.5 times the healing. The Medic
without medicine: rate 1.25, half the chance of worse, 1 health a grave day.
Hungry, tired and old raise the chance of worse by the wounds' 1.5 each. The
note gave no chance of getting worse for Radiation sickness: 10% is what makes
an untreated grave case kill the "about 6 in 10" it asked for.

**By the rules** (1,500 runs each; `TestRadiationSicknessOdds`). "Medic" is a bed
and the Medic from half a day in:

| Dose | On the floor | In a bed, no Medic | Medic, no medicine |
|---|---|---|---|
| Minor | 2.7 days, 2% die | 1.9 days, 2% | 1.3 days, 0% |
| Serious | 7.4 days, 17% | 5.0 days, 11% | 2.6 days, 0% |
| Grave | 6.3 days, 63% | 5.3 days, 60% | 3.8 days, 0% |

**In the game** (a crew aboard, ten seeds each, one person sick, food in the
hold; run before the two fixes found in play, below, which do not touch how a
sickness runs):

| Case | Days sick | Died |
|---|---|---|
| Radiation sickness, minor, no Medic | 1.8 | 0 of 10 |
| serious, no Medic | 4.4 (two of them 8.4) | 0 of 10 |
| serious, Medic | 2.6 | 0 of 10 |
| grave, no Medic | 4 to 9.4 | 6 of 10 |
| grave, Medic | 3.6 | 0 of 10 |
| Infected serious wound, no Medic (Blood fever) | 0 to 5 | 6 of 10 |
| Infected grave wound, no Medic (Blood fever) | 0 to 4 | 6 of 10 |
| Infected serious wound, Medic | none: cured before the first untreated day | 0 of 10 |

Nobody else aboard died in any of them. By stage 2's numbers alone an infected
serious wound at 13 health kills 44% and a grave one at 10 health 52%: the fever
adds nothing to them.

### Choices the note did not cover (approved)

Choices 1 to 10 are built as recommended here.

1. **Blood fever is as bad as its wound:** serious, or grave while the infected
   wound is grave. The note says only "at serious" and "worst: grave".
   *Alternative:* it climbs by itself, which would put more people down and move
   stage 2's death rates.
2. **With no bed they lie down where they are.** *Alternative:* they stay up and
   work slowly until there is a bed.
3. **Hungry with nothing to eat, they get up and work for food,** so bed starves
   nobody. *Alternative:* they stay in bed.
4. **Drafted, or called to a post in an emergency, they get up,** as anyone
   asleep does. *Alternative:* left alone, as the downed are.
5. **The Medic does not cross radiated ground unprotected for someone on their
   feet,** hurt or sick, and does for someone down. Found in play: the Medic
   walked over it and back to treat the first patient, and was left with 4 of 20
   health. *Alternative:* never cross, and the downed beyond it are lost; or
   always, as before.
6. **The sick do not cross it to reach a bed.** *Alternative:* they go home by it
   and take a second dose.
7. **A second dose does not add to the first:** the worse of the two stands, and
   healing begins again. *Alternative:* doses add up while they are sick.
8. **A crossing ends after 10 turns off radiated ground** (about a second and a
   half), so patches close together are one crossing. *Alternative:* each patch
   counts alone, and patchy ground never makes anyone sick.
9. **A sick Medic gets up once a day to treat themself.** *Alternative:* a sick
   Medic goes untreated.
10. **Blood fever's mood is on top of the infected wound's** (-6 with the wound's
    -11). *Alternative:* one or the other.
11. **Someone who dies on the radiated ground itself** still has only "has died",
    as before. *Suggested:* "of radiation". Built since, see the owner's answer.

**The owner's answer (2026-12-23).** Asked by the coordinating session "Is piece 2
right as built, with its ten choices as they are?", the owner answered: "Yes, run
full set". This approves the build and the ten recommendations it was built to
(1 to 10 above); it is not the owner's own wording for any of them. The numbers
and strings stay DRAFT.

**Choice 11 (2026-12-23).** Asked by the coordinating session "Do you want deaths
on radiated ground to say 'of radiation'?", the owner answered: "Yes, add it".
Built: the news ("Dax has died of radiation."), the grave and the Legends say so
for whoever can fall sick, when the ground took the last of their health. Who
dies, when, and what the ground takes are unchanged. On a site such a death had
no news line at all before, only the grave and the Legends; now it has this one.

### Where the note or the brief was wrong or thin

- "They go to a treatment bed" needed more than sending the idle: someone already
  asleep on the floor as it turned serious stayed there, beside a free treatment
  bed. They now get up for one (the second fix found in play, with choice 5).
- "Medic treats at a bed": the Medic treats the sick where they are, as the
  wounded.
- The brief's line in the Wounds article: with sickness in it the article ran off
  the bottom of the page, which does not scroll, so sickness has the "sister
  page" the note asked for. The line on feeding the downed is in the Wounds
  article.

### Mended on the way (each a commit of its own)

- **The ship's "X is starving" alert** (e754229) waited 750 ticks, and starving
  kills in about 200. It now comes at the first look that finds someone
  starving, within 30 ticks: about 170 ticks, three seconds at default speed,
  before a healthy person dies. It stops a fast forward. That is time to pause,
  not to cook: *alternative,* say it at hunger 80, some 2,000 ticks before, as
  the downed's alert does, and in other words than "starving". *The
  coordinator's note, not the owner's:* three seconds is enough to pause and not
  to cook; the earlier warning at hunger 80, in other words, is left for piece 5,
  which is about food.
- **A crash** (e3a64d2), older than this piece and on `dev`: when the last wound
  of someone who had been down, or infected, healed, the game ended. The worry
  for them read the first wound of an empty list. *The coordinator's note, not
  the owner's:* confirmed on `dev`: the new test panics on `dev`'s
  `internal/workerai/wounds.go` and passes with e3a64d2; the line dates from
  2026-12-12.

### The save, and the soaks

- **The version stays 17.** A person never sick has no `Sickness` component, so
  nothing is saved for them and an older save loads with nobody sick; an infected
  wound in it turns to Blood fever on its next untreated day
  (`TestSaveFromBeforeSicknessLoads`).
- **Which colonies can catch it:** the player's own people only. In the soaks that
  is the observer and the expedition soak's colonies. They land in the full
  outfit, one piece of which stops the dose, and earlier soaks made no wounds
  there. The rivals, the hive, the autonz and the greys cannot.
- **Expected:** no row moves. With nobody sick a ship runs the same, tick for
  tick, with sickness in the data or out of it (`TestNobodySickRunsTheSame`), and
  the rolls have a source of their own. Two things could move a row, and either
  should be traced: a person really falling sick, or an unprotected Medic with a
  patient beyond radiated ground.
- **A colony cannot be wiped by it:** neither kind passes between people, and the
  game sends no unprotected person onto radiated ground by itself.

### Known problems

- In a crowded start room a downed person can block the only way out for whoever
  is carrying them: the carry gives up and is tried again for ever. The same for
  the wounded, on dev as well (stage 1's crowd limit).
- A person's Day section says "Now: working" in their working hours while they
  lie sick in bed; the Sickness section above it says why they are not.
- The crew row's place name is cut off by a tag, as with the wounds' tags.
- Someone on the far side of radiated ground with no food there will still cross
  back to eat, as anyone would.

### Art

None needed to play. Stand-in: the green germ of an infected wound for sick. Still
wanted (the note's list): an emote of its own for sick.

### Checks

The full set, run by the coordinating session on 1fc8052 (logs in
`.claude/checks/1fc8052/`): `make test` passes (857 game tests, 183 campaign);
`make vmtest-all` 119 of 119; `make vmtest-check` ok; `make soak`, all eight pass,
every row identical to the baseline `.claude/checks/51b390f/soak.log`.

Choice 11 came after it, with the quick checks: build, vet, the `workerai`,
`systems`, `sickness` and `wounds` tests, the game's wounds, sickness, radiation,
Legends and air tests shuffled (124), and the scripts `sickness_radiation` (two
new frames: a death on the site, its Legends line) and `radiation`.

The quick checks before the full set:

Build and vet; the tests of `sickness`, `wounds`, `workerai`, `systems`, `lives`,
`path`, `components` and `tutorial`; the game's tests narrowed to people, wounds,
beds, needs, prisoners, posts, air, radiation, days and the tutorial (205); the
new tests with the wounds', shuffled, three times. Scripts: `sickness_radiation`
and `sickness_blood_fever` (new), `wounds`, `wounds_infection`, `feed_downed`,
`radiation`, `prisoners_surrender`; `make vmtest-check` (`vmhook.go` changed).
Not run by the build session: `make test` in
full, `make vmtest-all`, the soaks (all eight are wanted: shared worker code).

## As built (stage 3, piece 3: medicine)

Built 2026-12-24 on `claude/sickness-piece3-da43e4` from dev cc7a274
(`CampaignVersion` 17, unchanged). Approved by the owner 2026-12-25, with the two
answers below; merged as d4b9377. Developer reference:
[`docs/developer/wounds.md`](../developer/wounds.md) ("Sickness") and
[`docs/developer/farming.md`](../developer/farming.md) ("Feverwort"); player
docs: `docs/player/colonists.md`, `farming.md`, `crafting.md`; the Field Manual's
"Sickness" page. Every number and string is DRAFT.

### What was built

- **The Medic uses medicine on the sick** as they use medkits on wounds: fetches
  it from the nearest store on the level, works beside the patient, once a day,
  one for each sickness, at any severity. That day the sickness neither gets worse
  nor takes health, and heals at 2. With none, piece 2's weaker care stands.
- **Medicine stands in for a medkit on Blood fever** (added after the owner's
  answer): on the infected serious or grave wound of someone with it, when there
  is no medkit, and as well as one. A medkit goes first; no other wound takes
  medicine, nor an infected one before the fever starts.
- **Feverwort** grows wild in forest and alien forest, in a farm plot on temperate
  soil in the light, and in a grow tray. Plots and trays need Agronomy, as for any
  crop. It is not food.
- **Medicine** is 2 feverwort at the workbench, a Crafter's work, no research.
- **Found:** 4 in every vessel's hold (the guided landing's too), and 1 to 3 in
  half of the old stations' `medical` lockers, and in the cryo bay lockers of crashed
  colony ships, which use the same loot table. Decay and looting thin it as they
  do the rest.
- **What the player sees:** "treated with medicine" on the page, the inspector and
  the crew list; "medicine 4" at the crew list's foot, beside the medkits; the
  plant, leaf and seed wherever crops are listed; the Field Manual.
- **Nobody else** grows, forages or uses it: not the settlement director, the
  rivals, the hive, the autonz or the greys.

### The numbers (all DRAFT)

| What | Value | Where |
|---|---|---|
| Healing with medicine; chance of worse; health a grave day takes | 2; 0; 0 | `data/sickness.json` |
| On Blood fever's wound: healing; odds of a lasting mark | 2; 0.5 (the medkit's) | `data/wounds.json` |
| Medicine a Medic takes from the stores at once | 3 (the medkits' number) | same |
| Feverwort: days, harvest, seed back | 4, 20, 2 | `data/lives.json` |
| Wild: scattered in each biome, and the most standing | 4 | `data/biomes/` |
| Wild: how fast it comes back up to that | 0.4 a day | same |
| A wild plant gives | 2 seed, 2 leaves (one medicine); regrows in 4 days | `flora.json` |
| Medicine: cost, work | 2 feverwort, 15 (the medkit's work) | `crafting_recipes.json` |
| In the hold at the start | 4 | `expeditions.json`, `startingMedicine` |
| In a `medical` locker | 1 to 3, 50% | `loot.json` |

The note gives all but the carry, the wild counts, what a wild plant gives and
the work.

**By the rules** (1,500 runs each, `TestRadiationSicknessOdds`; a bed, and the
Medic from half a day in):

| Dose | Medic, no medicine | Medic and medicine |
|---|---|---|
| Minor | 1.3 days, 0% die | 0.9 days, 0% |
| Serious | 2.6 days, 0% (5% turn grave) | 1.7 days, 0% (none) |
| Grave | 3.8 days, 0% | 2.5 days, 0% |

### The owner's answers (2026-12-25)

Shown the two questions with their recommendations and alternatives, and asked
by the coordinating session "Do you approve the build with both recommendations,
so the session adds Blood fever and I then run the full set?", the owner
answered: "Approve both". This approves the build and the two recommendations; it
is not the owner's own wording for either. The numbers and strings stay DRAFT.

1. **Medicine treats Blood fever:** it stands in for a medkit on the infected
   wound of someone with Blood fever, when there is no medkit. Built.
   (*Alternative offered:* leave it to medkits.)
2. **The hive, the autonz and the greys do not forage feverwort:** with a few to a
   map they would strip it. Nothing to build; they never did.
   (*Alternative offered:* they do, as the other wild crops.)

### Where the note was wrong or thin

- "No research needed" is the recipe's: growing needs Agronomy, as any crop does.
  Without it, wild plants are the supply.
- **A Medic with medicine saves time more than lives.** Piece 2's care without it
  already brings deaths under a Medic to none in these runs. It should matter more
  with Landing fever.
- Gut rot's "none unless it turns serious" has its place in
  `sickness.takesMedicine`; piece 5 fills it.

### Known problems

- **A locker holds one of an item that does not stack,** whatever its loot entry
  says: "2 to 5 medkits" has always been one, and so are rations. Found here, not
  changed (medkits were to be left alone); a loot entry can now say `each`, and
  medicine's does.
- Medicine is not carried between ship and site by itself; the player beams it, as
  medkits.

### The save, and the soaks

- **The version stays 17.** An older save loads. Its hold gains no medicine;
  worlds not yet visited have the plant from the start, and on a world already
  settled it comes up in the forest at 0.4 a day. Old stations not yet visited may
  hold medicine, and are otherwise what they were: its rolls (in the locker, and
  whether it survived the place's decay) have sources of their own, and the
  derelict goldens hold with only medicine left out of what they compare
  (`TestDerelictLayoutUnchanged`).
- **The wild plant is placed from its own stream,** so no other plant of a new map
  moves (`TestWildFeverwortMovesNoOtherPlant`). In play it stands on a tile, which
  a spawn, a build or a path may then have to miss.
- **Expected to move, a little:** any soak played on the start system's world,
  which is earth-like or alien and has forest on either: observer, hive, autonz,
  greyish and the three runs. Not the expedition soak at its quick length, whose
  ship does not land. A moved row is to be traced to a plant in the way.

### Art

Wanted: the wild plant and its picked look (`flora.png`), leaf, seed and medicine
(`items.png`), a row of eight looks on `crops.png`, and the emote for sick from
piece 2. Stand-ins, all tinted: a white-flowered stalk no blueprint used, sedge's
picked look, the bean pod, sedge's seed packet, the hydration gel, sedge's row.

### Checks

The full set, run by the coordinating session on 3faeec0 (logs in
`.claude/checks/3faeec0/`): `make test` passes (864 game tests, 183 campaign);
`make vmtest-all` 120 of 120; `make vmtest-check` ok; `make soak`, all eight pass,
every row identical to the run before.

The quick checks before it:

Build and vet (`vmhook.go`'s build tag too); the tests of `sickness`,
`sitescript`, `generation`, `workerai`, `wounds`, `lives`, `director`,
`expedition`, `history`, `tutorial`, `components` and `campaign`; the game's tests
narrowed to medicine, sickness, wounds, farming, spawnables, doctrines, holds,
derelicts, stations, saves, prisoners, the tutorial and the Star Map's yields,
shuffled (208); the new tests, shuffled, three times. New tests:
`internal/game/medicine_test.go`, `internal/sitescript/loot_medical_test.go`,
`TestSicknessMedicine`. Scripts: `medicine` (new), and `sickness_radiation`,
`sickness_blood_fever`, `wounds`, `wounds_infection`, `feed_downed`, `farming`,
`farming_pens`, `farming_species`, `director_farming`, `starmap_yield`,
`materials`, `expedition_setup`, `expedition_hulls`, `lore_station`, `derelicts`,
`derelicts_decay`, `derelicts_max`, `derelict_adrift`, `lore_ship`, `tutorial`,
`storage_beam`, `prisoners_surrender`; `make vmtest-check`.

After the owner's answers, the quick checks again for what Blood fever touches:
build and vet, the tests of `wounds`, `sickness` and `workerai`, the game's tests
narrowed to medicine, sickness, wounds and wild crops, shuffled, the new
`TestMedicineStandsInForBloodFever` three times, and the scripts `medicine` (a new
frame), `sickness_blood_fever`, `wounds` and `wounds_infection`.

## As built (stage 3, piece 4: sick worlds)

Built 2026-12-26 on `claude/sickness-piece4-ff1d61` from dev d4b9377
(`CampaignVersion` 17, unchanged). Approved by the owner 2026-12-26, with its eight
choices; the full set passed on 033df56. Not merged: shown that, and that piece 5
waited on their word, the owner answered (2026-12-26) "Let's do 5 in the same
branch", so pieces 4 and 5 merge together.
Developer reference: [`docs/developer/wounds.md`](../developer/wounds.md)
("Sickness"); player docs: `docs/player/colonists.md` ("Sick worlds"),
`star_map.md`, `dangers_and_ruins.md`; the Field Manual's "Sickness" page. Every
number and string is DRAFT.

### What was built

- **Which worlds.** Worked out from the map type, the story and the seed each time
  it is asked; nothing saved. Over 12 galaxies 161 of 960 sites (17%) are sick.
  Never by a landfall, on the Training Ground or on a mission's own world.
- **Landing fever and Spore lung,** two rows of data beside the two kinds there
  were. The Medic, medicine, the bed and the pod treat them with no change.
- **Catching it from the air,** a tenth a day without the whole outfit or a space
  suit; part of a day is part of the chance.
- **Passing it on** (Landing fever): each person's turns near someone who shows it
  are counted for the day, and the turn that makes the hour is their one chance.
- **A spore pod's burst** that lands can give Spore lung.
- **What the player sees:** the Star Map's line, which names the sickness after the
  first case; the notice on beaming down; the first case's news and its line in
  the Legends; "caught from Ryn"; the warning as a catching person is picked to
  beam up, and again as they arrive (on the site, by B, as they arrive only).

### The numbers (all DRAFT, `data/sickness.json`)

| What | Landing fever | Spore lung |
|---|---|---|
| Worlds | earth-like 30% | alien 50%, ocean 35%, `toxic_bloom` always |
| Days a step | 3 | 3 |
| Worse, an untreated day: from minor, from serious | 25%, 15% | 20%, never |
| Shows after | half a day | at once |
| Tires sooner | no | 1.4 times |
| Leaves weak lungs | no | 15%, a serious case never treated |
| Caught twice | no | no |

The air: 10% a day. Near: 2 tiles, 1 hour, 15% that day. A pod's burst: 25%. The
note gives all but the 1.4 and the 25%.

**By the rules** (1,500 runs each from the day it shows, 20 health, treatment from
a day in; `TestWorldSicknessOdds`). The note's table, met:

| | Turns serious | Grave | Dies | Ends in |
|---|---|---|---|---|
| Landing fever, on the floor | 42% | 30% | 21% | 9.0 days |
| in a bed | 25% | 11% | 6% | 4.2 days |
| Medic, no medicine | 25% | 3% | 0% | 2.6 days |
| Medic and medicine | 25% | 0% | 0% | 1.9 days |
| Spore lung, on the floor | 35% | 0% | 0% | 7.0 days |
| Medic and medicine | 20% | 0% | 0% | 1.8 days |

**In the game** (a crew of six aboard with food, one brings Landing fever, six
days, eight seeds; a throwaway run): 34 of 48 had it with no Medic, 29 of 48 with
one; nobody had died by then. A crew that sleeps and eats in one room spends the
hour together every day, so the 15% is met daily by nearly everyone.

### Choices the note did not cover (approved)

1. **The outfit works both ways:** someone sick in the whole outfit passes nothing
   on. *Alternative:* it protects only its wearer.
2. **One chance a day, however many are sick.** *Alternative:* one for each sick
   person, which sweeps a crew faster.
3. **A pod's burst is a 25% chance.** *Alternative:* certain, or lower.
4. **Medicine does not stop it passing on;** only getting over it does.
   *Alternative:* no passing on while treated with medicine.
5. **Indoors on a sick world is as risky as outdoors.** The note builds nothing that
   protects. *Alternative:* a later stage's room.
6. **A world with a gate's controls can be sick,** though no threat is put there:
   the note spares only the three kinds of world above.
7. **The warning shows as the person is picked,** so it comes before Beam Up as
   well as after. *Alternative:* after only, or a second click.
8. **A prisoner's case is told only when it is a world's first.**

**The owner's answer (2026-12-26).** Shown the eight choices with their
alternatives, and asked by the coordinating session "Do you approve the build with
the eight choices as they are, so I run the full set?", the owner answered:
"Approve, run full set". This approves the build and the eight choices as built; it
is not the owner's own wording for any of them. The numbers and strings stay DRAFT.
*A note of the coordinator's, not the owner's:* choice 2 (one chance a day, however
many are sick) is the one to watch in play, since the spread is already about two in
three.

### Where the note was wrong or thin

- "Nothing new saved" holds for which worlds are sick. That the player knows a
  world's sickness is kept as the first case's event in the Legends, read back.
- On an earth-like world the Star Map's pane had no room for one more line. On a
  sick world the line and the crops are set smaller and closer, and both fit. The
  story summary under them does not, as it did not before on such a world.
- The trait Weak lungs spoke of "an old burn"; it says "old harm to the lungs" now.

### Known problems

- Someone who takes the outfit off on a sick world is not warned of: only beaming
  down is.
- The Star Map's pane is too short for all it holds (older than this).

### The save, and the soaks

- **The version stays 17.** The `Sickness` component gains fields that read as empty
  from an older save. A campaign under way goes on; a world already settled may
  turn out to be sick, and its people out of the outfit may catch it.
- **The soaks: no row is expected to move.** Seeds 1 to 10 were looked at
  (`TestSoakSitesAndSickness`). Seven of the eight either run at the start system,
  which is never sick, or have only people who catch nothing: an observer run's
  (the expedition soak's, wherever they land), the races'. The greyish soak plays
  on an ore world: on seed 7 that is `sys_72`, with Landing fever. Its one colonist
  was beamed down there in a test and wears the whole outfit, so catches nothing.
  No roll here draws from the shared source.

### Art

None needed to play. Still wanted, from piece 2: an emote of its own for sick (the
green germ stands in).

### Checks

The full set, run by the coordinating session on 033df56 (logs in
`.claude/checks/033df56/`): `make test` passes (873 game tests, 185 campaign);
`make vmtest-all` 121 of 121; `make vmtest-check` ok; `make soak`, all eight pass,
every row identical to the run on 3faeec0.

The quick checks before it:

Build and vet of the changed packages; all the tests of `sickness`, `workerai`,
`systems`, `components`, `world`, `lives`, `wounds`, `tutorial`, `history`,
`sitescript`, `generation` and `campaign`; the game's tests narrowed to sickness,
medicine, wounds, beds, needs, prisoners, the outfit, beaming, radiation, saves, the
Star Map, lore, content and the tutorial, shuffled; the new tests shuffled three
times. New tests: `internal/sickness/catching_test.go`,
`internal/campaign/sickness_test.go`, `internal/game/sick_worlds_test.go`. Scripts:
`sick_worlds` (new), `sickness_radiation`, `sickness_blood_fever`, `medicine`,
`wounds`, `enviro_outfit`, `starmap_yield`, `lore_hazard`, `lore_legends`,
`derelicts`, `radiation`, `storage_beam`; `make vmtest-check` (`vmhook.go` changed).

**A flaky test, found and mended 2026-12-29** (47efef1, on
`claude/ship-combat-no-ship-790b0e`). `TestSickAirCatches` failed about one run
in twelve (16 of 200 alone). The game is right; the test was not. The air's
chance is a day's, spread over the day's 1,800 turns, so the 0.999999 a day the
test took for certain is 0.8% a turn, and the turn depends on the person's
random ID: 4.75% of people caught it too late to show by the test's end
(measured over 4,000). The test now sets 1, caught on the first turn, which also
makes `TestFirstCaseNamesTheWorld` certain. `TestSickAirChanceADay` rolled by a
random ID too, with about one failure in 750 to be expected; its ID is now
fixed. After: 300 fresh runs of the first alone, 40 of the last, and 24
shuffled with the other sickness tests, all pass.

## As built (stage 3, piece 5: food)

Built 2026-12-26 on `claude/sickness-piece4-ff1d61`, on top of piece 4 (the owner:
"Let's do 5 in the same branch"; `CampaignVersion` 17, unchanged). Approved by
the owner 2026-12-26 with the four recommendations below, two of them built since; the
full set passed on 3eb3901. Stage 3 is built, ready to merge, waiting on the owner. Developer reference:
[`docs/developer/wounds.md`](../developer/wounds.md) ("Sickness", "Underfed"); player
docs: `docs/player/colonists.md`, `farming.md`; the Field Manual's "Sickness" and
"Needs" pages. Every number and string is DRAFT.

### What was built

- **Gut rot,** a fifth row of data: from a meal of raw algae, beans or lichen. They
  get hungry half again as fast and work slowly. It can turn serious, never grave,
  does not pass on, and can come again.
- **No medicine on it unless it is serious.** The Medic treats a minor case without.
- **Underfed,** a count of hungry turns kept with a person's hunger, and two steps of
  what it does. Food pays it off; the Medic has nothing for it; it kills nobody.
- **What the player sees:** "Ryn has Gut rot from raw algae."; "Hunger: 40 / 100,
  underfed" on the Status tab, the inspector and the crew list's detail; `[underfed]`
  on the crew row; an "Underfed" mood.

### Who

| | Gut rot | Underfed |
|---|---|---|
| The player's grown people, teens too | yes | yes |
| Babies and children | no (question 11) | no, the same |
| Prisoners | could, from raw food; the stores give them none | no: the note counts people with a life |
| Rivals, an observer run's people, the other races, robots | no | no |

### The numbers (all DRAFT, `data/sickness.json`)

| Gut rot | |
|---|---|
| A meal of raw algae; of raw beans or lichen | 2%; 5% |
| Days a step; chance a day a minor case turns serious | 1.5; 10% |
| Hungry | 1.5 times as fast (13 turns a point, not 20) |

| Underfed | From | Work | Mood | Also |
|---|---|---|---|---|
| underfed | half a day hungry, in all (900 turns) | 0.9 | -5 | |
| badly underfed | a day (1,800) | 0.75 | -10 | no health back from sleep; worsens as the hungry |

Four turns fed take off one hungry; the count stops at a day and a half's worth. The
note gives all but the 10% and the stop. By the rules an untreated Gut rot lasts 2.0
days and 10% turn serious.

**The note's two lives, met** (`TestUnderfedLives`): a crew that eats when hungry is
never underfed; one that eats a single raw algae each time it is about to starve is
underfed after 1.6 days and badly after 2.6.

**In the game** (a crew of six aboard, four days, two seeds each, one food in the
hold; a throwaway run): nobody was ever hungry for more than 10 turns of the 900. On
rations, no Gut rot; on raw algae alone, 2 cases a run; on raw beans alone, 5 and 6.
Nobody died.

### Choices the note did not cover (approved)

1. **Each unit eaten is a meal.** A raw bean feeds 10 and an algae 30, so someone
   living on beans eats three times as often, at more than twice the chance: about 1
   in 3 a day, against 1 in 17 on algae. *Alternative:* the chance by the food's worth.
2. **A minor case turns serious 10% of days,** which makes it last the note's "about
   two days". *Alternative:* never, and "unless it turns serious" has no use.
3. **The count stops at a day and a half's worth,** so nobody takes more than four
   days of good meals to be over it. *Alternative:* no stop.
4. **The outfit does not help** against food.
5. **The hungry mood and the underfed one are both felt** while someone underfed is
   hungry (-10 with -5 or -10). *Alternative:* the worse alone.
6. **No news when someone becomes underfed:** the row's tag and the mood say it.

### The owner's answers (2026-12-26)

Shown the build, the four questions with their recommendations and alternatives and
the smaller choices above, and asked by the coordinating session "Do you approve piece
5 with the four recommendations, so the session builds 2 and 3 and I then run the full
set?", the owner answered: "Approve all four". This approves the build, the choices and
the four recommendations; it is not the owner's own wording for any of them. The
numbers and strings stay DRAFT.

1. **Raw beans stay riskier** than their size: each unit eaten is a meal. Nothing to
   build. (*Alternative offered:* the chance by how much the food feeds.)
2. **Safe raw food first.** Built, below. (*Alternative offered:* leave the order.)
3. **A warning at hunger 80,** only when there is no food they can reach. Built, below.
   (*Alternative offered:* only the warning there was.)
4. **No news when someone becomes underfed.** Nothing to build. (*Alternative offered:*
   a line the first time.)

**Safe raw food first.** For someone who can fall sick:

| | Before | Now |
|---|---|---|
| In one store | the first with no mood of its own (fruit, beans, lichen, crops, milk), algae last | the first that cannot give Gut rot; then the first of beans and lichen; then algae |
| Which store | the nearest with any raw food | the nearest with safe raw food, else the nearest with any |
| In their bag | the first in it | the first safe one in it, else the first |

As before: cooked food and rations go before anything raw, and what they carry before
what is stored (so beans in the bag are still eaten with fruit in the hold). The
downed are brought food by the same order.
*Who:* the player's grown people and their prisoners. Anyone who catches nothing (an
observer run's colonists, rivals, robots, children) chooses exactly as before, and the
other races have a diet of their own (`TestSafeRawFoodFirst` holds both orders).

**The warning before starving.** "Ryn is very hungry and will starve: there is nothing
left to eat.", or "there is no way to any food." Aboard the player's ships, as the
"is starving" alert is; at hunger 80, about 2,000 ticks before starving; once until
they have eaten; it stops a fast forward. The later alert is unchanged. Someone down
keeps the warning they had.

### Where the note was wrong or thin

- People with no cooked food reached for raw beans and lichen before algae, so for the
  riskier food first. Answered by 2 above for safe food; between the risky ones the
  order is still that.

### The save, and the soaks

- **The version stays 17.** Hunger gains one count, left out while it is 0; an older
  save loads with nobody underfed (`TestUnderfedSaveRoundTrip`).
- **Cannot move:** the expedition soak and the three race runs. All their people are an
  observer run's, rivals or other races, who catch nothing, are never underfed and
  choose food as before (`TestWhoIsUnderfed`, `TestGutRotFromRawFood`,
  `TestSafeRawFoodFirst`).
- **The observer soak could.** Its four colonists have lives, and go down with 48 raw
  algae. If they ate nothing else for the soak's day that would be some 2 cases of Gut
  rot over its ten seeds; they have rations and a stove, so expect none to one. Safe raw
  food first moves a row if they have it and algae, beans or lichen in different
  stores, or beans or lichen stored ahead of it, with nothing cooked left.
- **The hive, autonz and greyish soaks could, but it is less likely.** Their rows are
  the factions', but each also has one of the player's colonists on the ground and a
  crew aboard, with raw algae in the hold once the rations and the fruit are gone. One
  of them falling sick lives their day differently, and draws from the source the
  factions share.
- Until someone falls sick or has such a choice of raw food, a run is the same tick for
  tick (`TestRawFoodCrewRunsTheSame`). A moved row is to be traced to "has Gut rot", or
  to a colonist's meal, in that seed. Nobody should be underfed.
- **The warning moves none:** it only reports. It looks for a route only for someone
  aboard a ship at hunger 80 with food in the stores.

### Art

None needed.

### Checks

The full set, run by the coordinating session on 3eb3901, pieces 4 and 5 together (logs
in `.claude/checks/3eb3901/`): `make test` passes (883 game tests, 185 campaign);
`make vmtest-all` 123 of 123; `make vmtest-check` ok; `make soak`, all eight pass,
every row identical to the run on 033df56: no Gut rot case or changed meal moved one.

The quick checks before it:

Build and vet; all the tests of `sickness`, `workerai`, `systems`, `components`,
`gui`, `lives`, `wounds`, `tutorial`, `factory` and `history`; the game's tests
narrowed to sickness, medicine, food, foraging, the vat, needs, the downed,
prisoners, beds, lives, wounds and the crew list, shuffled (148); the new tests
shuffled twice more. New tests: `internal/sickness/food_test.go`,
`internal/game/underfed_test.go`. Scripts: `food_sickness` (new), `sick_worlds`,
`medicine`, `sickness_radiation`, `sickness_blood_fever`, `feed_downed`, `farming`,
`wounds`, `lives_day`, `starmap_yield`, `tutorial`, `enviro_outfit`; `make
vmtest-check` (`vmhook.go` changed).

After the owner's answers, the quick checks again: build and vet; all the tests of
`workerai` and `systems`; the game's tests narrowed to food, foraging, hunger, reports,
the downed, prisoners, sickness and journeys, shuffled; the new tests, shuffled, three
times. New tests: `internal/workerai/raw_food_test.go`,
`internal/game/unfed_warning_test.go`. Scripts: `hungry_warning` (new),
`food_sickness`, `feed_downed`, `farming`, `ftl_journey`, `ships_two`, `tutorial`,
`life_support`.
