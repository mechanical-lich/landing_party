# Surrender and the brig

A rival ship's crew can surrender when the player claims the ship, or
fight on; the player's people spare an enemy who is down aboard such a ship
and take them alive. Either way the taken are prisoners: held, they attack
nobody, do no work and eat the player's food. A real brig holds them with
no guard; with none, they are held where they stand, a makeshift cell that
needs one of the player's people awake aboard. The player lets each out,
releases them or keeps them. This page is stage 2 of
[getting_a_ship_plan.md](../brainstorm/getting_a_ship_plan.md) as built
(its "As built (stage 2)" lists every number and choice). Ships only
(decision 32): nothing here applies on a world, a station or a derelict's
deck.

Code: `internal/prisoners` (the data and the rules that need no world),
`internal/components/PrisonerComponent.go`, `internal/workerai/prisoners.go`
(a prisoner's turn, sparing the downed, taking a prisoner to a cell),
`internal/systems/PrisonerSystem.go` (the turn), `internal/game/prisoners.go`
(taking, the claim's decision, cells, guards, break-outs, let out, release,
move, the pages), `internal/game/ship_claim.go` (the claim calls
`decideCrew`). Data: `data/prisoners.json`, the brig's fixture texts in
`data/blueprints/structures/ship_stations.json`, two Legends events in
`data/history/events.json`, the escort's look in `data/task_looks.json`.

## Data: `data/prisoners.json`

Loaded once by `prisoners.Get` from `prisoners.Path` (the game package's
`TestMain` makes it absolute; `prisoners.Set` for tests). A missing file
leaves an empty set: nobody can be held. `Data.Check` validates it. Every
number is DRAFT.

| Field | Meaning |
|---|---|
| `never_surrender` | doctrines whose crews never surrender: `greyish`, `hive` (decision 12) |
| `bodies` | blueprints that can be held: `colonist` (people) |
| `surrender` | the claim's roll: `base + per_odds * (ours / theirs - 1) + per_hurt * hurt share`, divided by the crew's fight back, held in `[min, max]` |
| `fight_back` | for later: trait id to a weight; a person's fight back is the product over their traits, the crew's the mean of those able to fight. Empty: 1 |
| `kill_downed` | for later: `base` plus `traits` adds, the chance one of the player's people kills an enemy who goes down without an order. 0: nobody |
| `refuse` | the chance one taken down fighting refuses to join, rolled when first let out, kept |
| `break_out_per_hour` | the chance an hour (750 ticks) a prisoner able to walk breaks out of an unguarded makeshift cell |
| `cell` | `cot` (the cell's cot, `cell_cot`), `needs` (one of these within `reach` tiles on its deck: `brig_field`, `cell_door`), `reach` (4) |

## The component

`Prisoner` (`components.PrisonerComponent`, registered in the factory,
saved with the level by the generic component path): `Held` (the player's
settlement holding them: the boarding party's on a deck, the ship's once it
is the player's; renamed with the party at the claim by `takeOver`),
`Taken` (`surrendered` or `fought`), `Faction`, `Doctrine` and `Presence`
(what they were, for a break-out), `Ship` (the ship's name when taken),
`Day`, `Asked` and `Refused` (the refusal, decision 31), `KillOrdered` (the
explicit Attack order names them); live only, `NoEscortUntil`.

Taking a prisoner (`takePrisoner`) removes their `ScriptedAI` and clears
their `Kin` presence, so they fight nobody and are not counted as the
crew able to fight (`presenceBodies`, the claim's odds); `boardingAlive`
counts them back as the crew alive on a deck. Their `Description.Faction`
is kept, so the crew still fighting do not turn on them. They are disarmed
(`disarm`): every weapon in hand or bag goes into a container of the holder
on the level that takes it, else onto the floor beside them; their clothes
and suit stay on.

## Who is a target

- `components.IsAttackTarget`: a prisoner only while down after being taken
  down fighting (the explicit Attack order, decision 28); one who
  surrendered never.
- `components.IsDefaultAttackTarget` (a plain click, the guard rung, a
  rogue bump, the map's red dot): never a prisoner.
- `workerai.Spared` (the game's `spared`): an attack under way ends on a
  prisoner no order names, and on one of a boarded crew down aboard a
  boarded or claimed ship (`boardRule`). The data's `kill_downed` chance is
  rolled there, only when above 0.
- `systems.ScriptHeld`: a scripted body down on such a ship takes no turn.
- `orderKill` (the Attack cursor's click): one down is taken prisoner if not
  yet, and `KillOrdered` set; the attack then goes on until they die.

## The claim's decision

`settleClaims` reads the crew (`deckCrew`) and the odds before the claim,
then `decideCrew`: the crew down are taken (`fought`); those able to fight
roll together, unless their doctrine never surrenders or one of them cannot
be held (they fight on). The alert's sentence on the crew is
`crewDecision.line`; the game's log has the chance.

## Each tick: `stepPrisoners`

Over the player's ships and the loaded boarded decks (`prisonLevelsNow`),
after the clock moves (`TickBackground`):

- aboard a boarded or claimed ship, the crew down are taken (`fought`),
  with an alert;
- a prisoner on a ship with no free cell, and a free one on another ship of
  the player's at the place, is beamed across (`sendToBrigs`), to be taken
  to it there;
- a level with a prisoner out of a cell and a free cell is marked
  (`prisonLevels`, the workers' quick gate);
- a makeshift cell's prisoners whose holder has nobody awake aboard
  (`guarded`: alive, not down, not asleep) are said once
  (`unguarded`), and on the hour each one able to walk rolls to break out
  (`breakOut`: their presence and script back, hostile).

`Freeze` frees every prisoner on a boarded deck the player leaves with
none of theirs aboard: the ship goes on with its crew.

## Cells and the escort

A cell (`cellCot`) is a `cell_cot` with a `brig_field` or `cell_door`
within 4 tiles on its deck, on a ship of the player's. No power is needed.
`inCell` is a prisoner lying on one. `freeCell` is the nearest with no
prisoner on it, no escort bound there, and an open tile beside it.

The escort (`EscortAction`, `EscortRequest`) is assigned directly, as the
carry is: an idle worker of the holder on a marked level, after the day's
say (`lifeIdle`), walks to the prisoner, takes them, drags them to the open
tile beside the cot (walked or carried alike) and lays them on it. A walk
that fails waits `carryRetry` ticks before anyone tries again.

## A prisoner's turn

`PrisonerSystem` calls `workerai.TickPrisoner`: their wounds tick
(`TickWounds`, without the rivals' camp care, so a Medic treats them:
`patientNear` and `woundedOn` count the holder's prisoners), they grow
hungry, eat what they carry, then a food item from a container of their
holder on the level (brought to them) while the stores hold more food items
than the holder has people on the level (the crew eat first), and starve as
anyone does with none.

## The player

- **The prisoner's page** (the entity inspector, a click on them): how they
  were taken, where they are held, what letting them out would do; Let out,
  Keep, Release, and Move to another ship's brig when they are in a cell and
  one at the place has a free one (`prisonerAction`).
- **Let out** (`LetOut`): one who surrendered joins (`join`): a worker of
  the holder, the crew's faction, a life rolled in a run of lives (their
  name, look and body kept), a Past line and the `prisoner_joined` Legends
  line. One taken down fighting is asked once (`refuse`).
- **Release** (`Release`): gone from the level at the ship's place, the
  `prisoner_released` Legends line; refused while the ship is under way.
- **The security console**'s page lists the cells and the prisoners aboard.
- **The crew list** lists prisoners after the crew, tagged
  `[prisoner, surrendered, brig]`, with their page's lines; **the Ships
  tab**'s row ends `· 2 prisoners, 1 in the brig`.

## vmtest

State: `prisoners` (each: `name`, `taken`, `held`, `ship`, `in_cell`,
`down`, `asked`, `refused`, `guarded`) and `crew_fighting`, both absent
with none; `entity_inspector.prisoner`, `move_to`. Targets:
`inspect:letout`, `inspect:keep`, `inspect:release`, `inspect:move`. Specs:
`prisoner`, `crew`. Debug: `prisoners ship <crew>` (a rival colony's ship
met at the ship's place), `prisoners surrender|refuse|breakout yes|no|roll`,
`prisoners down <n>`, `prisoners calm`, `prisoners leave`, `brig [n]`.
Scripts: `prisoners_surrender`, `prisoners_fight_on`, `prisoners_break_out`.
