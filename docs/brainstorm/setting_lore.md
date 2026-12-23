# Setting lore

Status: owner's notes, 2026-11-28. Premise and tone for the universe, not a
build plan. Much of what the decisions ask for is in the game now (corrected
2026-12-23): the two ways to travel, reusable pods, the shield and what an
awake hop does (`ftl_travel_plan.md`), the gates as a safe road
(`gate_network_plan.md`), and ships adrift (`getting_a_ship_plan.md`). Not
in the game: cults and possessed ships as actors, and the gods.
`lore_plan.md` and
`lore_content_plan.md` describe the history system; this page is what that
history is about.

## Tone

A hard science fiction setting where most things can be explained in some
way. Under it is a supernatural layer that cannot be explained. People in the
setting try to explain it in scientific or reasonable terms anyway.

Faster-than-light travel is where the two meet. Travellers walk a thin line
where the supernatural becomes more obvious and harder to explain away.

The recurring shape: **something leaves, and then comes back wrong.**

## FTL

- **FTL exists and is unreliable.** A ship slips out of our reality into
  another, more supernatural one, where the laws of physics and time are
  different.
- **The travel is faster than light, but when a ship comes out varies.**
- **Cryosleep is required.** Being awake in that reality can cause mutation,
  de-evolution, and over generations the formation of inbred subhumans.
- **Things live there:** demons, ghosts, cosmic deities. A ship does not
  usually attract their attention. If it does while people are awake, the
  result can reach the real world: incursions, possessions, cults forming,
  hauntings of the ship.
- **A possible origin of the plantz/hive.** Possible, not settled.

## Cosmic gods

Some cosmic gods exist. **Their existence is independent of humans.** They
are not made by human emotion, belief or souls, they were there before
anyone travelled, and they would be there if nobody did. (This is the
opposite of the 40k model, where the gods exist because of mortal minds.)

What follows from that, as notes:

- Attention from one is an accident of being noticed, not a response to
  what people feel or do.
- A cult is people making meaning of something that did not ask for it.
- They are not humanity's gods in particular: other races crossed the same
  reality and may have met the same things.

## What this means for scenarios

- **Haunted ships.**
- **Possessed ships and cult-controlled ships,** and their effect on the
  galaxy as actors, not only as wrecks.
- **Ships where cryosleep failed,** leading to any of the outcomes above:
  mutated or degenerate descendants of the crew, a possession, a cult.

## References

For tone and shape, not for names or designs:

- *Pandorum*: a sleeper ship where waking goes wrong; the crew's descendants
  as the monsters; not knowing how long you were under.
- *Event Horizon*: a ship that went somewhere, came back empty, and brought
  something with it.
- The Warhammer 40,000 universe: for the **corrupting nature** of the other
  reality, what exposure to it does to people and ships. Not for its gods
  (see Cosmic gods).
- *Ghost Ship*: a derelict found adrift that is not empty.

## How it fits what exists

Notes from discussion, not decisions:

- **Everyone starts asleep in pods** (colonist lives). This is the reason.
- **Sleepers from an earlier crossing or a forgotten world** (the origins in
  `data/lives.json`): unreliable exit times explain them, replacing the draft
  line "taken aboard at the rim". Ships that left together arrive decades
  apart; a world can forget an expedition that came out centuries late.
- **Rival expeditions arriving at different times,** and old wrecks of the
  player's own civilisation in a newly reached galaxy.
- **Mutants and zombies** already exist as threat sets, and ship scripts
  already have a cryo bay section and a `cryo` occupant state.
- **Mood, breaking points, feuds and ties** (colonist lives) are the hooks a
  haunting, a possession or a cult would use.

## Decisions (owner, 2026-11-28)

1. **Two ways to travel inside the galaxy.** The player chooses between
   FTL and regular speed for a journey. How long either takes depends on
   the distance.
2. **An FTL hop is only safe if everyone is asleep.** A hop made with
   anyone awake can cause hauntings and other trouble.
3. **People can go back into pods freely.** Anyone aboard can be put in an
   empty pod and woken again later. Waking is no longer permanent, and the
   number of pods limits how many can cross safely.
4. **The ship flies itself** through a hop. Nobody needs to stay awake; the
   player chooses who to wake on arrival.
5. **A hop's length varies a little.** Duration follows distance, plus or
   minus a small amount, and occasionally runs noticeably long. The galaxy
   keeps moving meanwhile.
6. **Ships carry a shield that can fail.** Besides sleep, a device keeps the
   other reality out. It can be damaged or run down, a second way for a hop
   or a crossing to go wrong.
7. **The gates are a safe road.** The builders solved it: gate travel is
   clean, with no time slip and no supernatural risk. The gates are the one
   reliable thing in the setting.
8. **The game's own voice never confirms the supernatural.** The interface,
   Legends and the encyclopedia record what people saw, reported and
   believed, with their rational explanations. They never say "a demon".
9. **Threats from the other reality are a minority, kept rare.** Most
   dangers stay mundane (wildlife, robots, rivals, the greys, the autonz).
   The hive's origin stays only "possible".

## What the decisions change in the game

Notes for future plans; none of this is built or planned in detail.

> **Note, 2026-12-23:** built since, by `ftl_travel_plan.md` (stages 1 to 6)
> and `gate_network_plan.md`; those plans also answer most of "Still open"
> below.

- **Travel gets a mode.** Today a journey costs fuel equal to its distance
  and days in proportion. Regular speed and FTL need their own costs in
  days and fuel; the numbers are open.
- **Pods become reusable** (colonist lives made waking permanent), with a
  way to send someone back to a pod and a check before an FTL hop of who is
  still awake.
- **A hop with people awake needs consequences:** hauntings, mood effects,
  and rarer, worse outcomes.
- **The ship gains a shield** with a condition that can fall.
- **Gate travel becomes the safe choice,** which gives lighting gates more
  value than speed alone.
- **Rival ships** face the same rules off screen, which is where ships that
  "came back wrong" can come from.

## Still open

- What regular speed costs against FTL (days, fuel), and whether some
  distances are only practical by FTL.
- What happens to people on board during a long regular-speed journey.
- What exactly an awake FTL hop can do, and how likely each outcome is.
- How the shield is damaged, repaired and shown to the player.
- Whether a first-run player is warned before their first awake hop.

## Possible order, if built

1. Text only: the premise in datapads, wreck descriptions, the gate vault
   fragments.
2. Derelict scenarios from existing pieces: the failed-cryo ship, the silent
   ship with everyone dead in their pods, the cult ship as a small
   off-screen faction.
3. Mechanics: risk for awake crew in travel, hauntings as mood effects
   aboard, possession as a breaking-point behaviour.
