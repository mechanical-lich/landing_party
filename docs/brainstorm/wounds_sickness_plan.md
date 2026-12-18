# Wounds and sickness plan

Status: plan, first decisions settled (see Decisions); stages 1 and 2 built (see "Stage 1 (as built)" and "Stage 2 (as built)" at the end). Written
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
