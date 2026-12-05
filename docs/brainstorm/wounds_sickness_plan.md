# Wounds and sickness plan

Status: plan, first decisions settled (see Decisions), not built. Written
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
