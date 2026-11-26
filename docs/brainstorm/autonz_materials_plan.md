# Autonz Materials: Metal, Mixed and Flesh Prints

Status (2026-11-25): **built**, then rebuilt on the owner's answers the
same day (see "The owner's decisions on the first build" and "As built");
the remaining open questions carry the defaults built. It
was written against `dev` at `72fb2c3` (the graphics overhaul), checked
against the code there. All draft text (material names, the selector's
labels, the unit modal's line) is placeholder that the owner rewrites:
new strings are marked `_draft` in data and `// DRAFT` in Go.

Read with: [autonz_plan.md](autonz_plan.md) (types, tiers, the director
table, materialise and reconcile, and its "As built"),
[hive_plan.md](hive_plan.md) (the forage rung, `kill_drops`),
[factions.md](../developer/factions.md) ("The autonz", "The interface
block", "The director") and the lore in
[faction_rules.md](faction_rules.md): the autonz are puppeteered by one
living electricity, and the machines are its hands, so flesh driven by
it is in character.

## Decision

The owner's direction (2026-11-25), taken as given:

- Autonz units can be built from **metal, biomass, or both**.
- **All metal** looks like the sheet's metal row. **Any biomass at all**
  looks like the in-between row. **More than 75% biomass** looks like the
  fleshy row.
- **Metal**: higher defence, slower (initiative takes longer).
  **In-between**: medium defence, average initiative. **Fleshy**: low
  defence, faster initiative.

### The owner's decisions on the first build (2026-11-25)

- **Metal is the buffed version of today's stats.** Today's stats are the
  in-between (mixed) unit; metal is above them (AC +2, initiative ×1.2),
  flesh below (AC −2, initiative ×0.8). Data, not code.
- **Bronze goes away.** "As the autonz naturally find more metal they will
  be able to upgrade by building with more metal and getting the buffed
  versions. They'll start more fragile since there's more biomass
  available." So the steel and bronze tiers, their seven assimilation
  entries and their multipliers are removed; material is the autonz'
  upgrade path, and it is economic, not researched: a network that has
  found metal prints metal bodies. A new node starts as flesh with a
  biomass-heavy stock. Existing bodies never change material (until the
  owner asked for reforging the next day: see "10. Reforging").
- **The hive and the autonz competing for biomass needs no rule**: "they
  can just naturally fight it out."
- **The mixed split is half and half**: half the body cost in biomass,
  half in metal ore ("Half and half is fine").

Constraints carried over: physical storage (workers haul every
ingredient), everything data-driven in the doctrine (no Go names a
material where a doctrine field can carry it), and **the abstract
faction pace does not move**: the pace golden tests and
`make history-dump HFACTIONS=N` stay identical to `dev` apart from
timestamped log lines. (Removing the bronze entries shortens the second
assimilation walk; the owner accepted that the tables may move with it.
They did not: see "As built".)

## Where the code is today

- **The sheet.** `autonz_units` (`assets/entities/autonz_creatures_32x48.png`,
  576×144, 32×48 cells): nine units, two frames each (the second frame is
  `Bounces`, one cell to the right), in three rows. Row y=0 is all metal,
  y=48 metal with flesh, y=96 fleshy. Every crew and scenario blueprint
  in `autonz_crew.json` and `autonz.json` draws from row 0.
- **Tiers.** `tiers` in the doctrine: `steel`, and `bronze` with
  `"sprite_dy": 96, "health": 1.5, "str": 1.25`. `Doctrine.TierOfType`
  picks a type's tier from the assimilation entries known;
  `upgradedType` (`internal/game/faction_types.go`) folds the tier into a
  `factory.UnitType` with `SpriteDY`, and `factory.ApplyType` adds it to
  the body's `SpriteY` and records `Kin.Tier`. **A bronze unit on `dev`
  is drawn on the fleshy row** (0 + 96): the conflict this plan fixes.
- **Prints.** One recipe per type in `data/crafting_recipes.json`
  (`print_wire_placer` … `print_warden`), `kin_type` and
  `deploy_on_craft`, cost equal to the type's `print_cost` (a content
  test holds them equal). A craft order (`task_requests.CraftRequest`)
  carries only the recipe key; the worker looks the recipe up by key to
  haul its cost (`handleCraftTask`), and on completion creates the output
  and calls `factory.ApplyType` with the crafter's presence.
- **The fabricator** (`autonz_fabricator`) is a crafting station: a click
  opens the crafting modal (`StationClickedEvent`), listing
  `craftableAt` the station. A doctrine `interface.panels` entry for a
  blueprint takes the click instead (the Signal Core's panel).
- **Biomass.** The hive gathers it with a `mine: {"biomass": 40}` rung
  (the mine order on a choppable whose `Drops` yield biomass) and a
  `haul: "biomass"` rung, plus `kill_drops` (`grantKillDrops`: a kill by a
  settlement worker puts the drop in the killer's bag). The autonz' wire
  placers and harvesters already have the `mine` task, which is also the
  chop order. The `storage_locker` accepts every item.
- **Wrecks.** Each crew blueprint's `Drops.Items` is its ferrite (one,
  two for the foundry units).
- **Director.** The autonz grow rungs go through `growTyped` with the
  stage's `TypeMix`; `eggRecipe` finds the type's one recipe. The mine
  rung records in `snap.short` a resource it found no face for.
- **Materialise and reconcile** (`faction_autonz_settle.go`):
  `reconcileAutonz` writes `Units`, `Population`, `Built`, `Stockpile`
  and techs; `topUpAutonzBodies` and `spawnAutonzUnit` print bodies to
  the record. Tier 1 reads `Units`, never a body's look.

## Design

### 1. Materials on the doctrine

A `materials` block (an object: `Doctrine.Biomass` was taken) with `body`
(`metal_ore`), `substitute` (`biomass`), `ratio` (1), `start` (the kind a
presence with no remembered mix prints: `flesh`) and `kinds`, in order of
rising biomass share. Each kind: an `id`, a draft `name`, a `sprite_dy`
(the row), a `share_max` (the first kind whose maximum is at or above a
print's biomass share is its kind: metal 0, mixed 0.75, flesh 1), stat
changes (`ac` delta, `initiative` factor), a `print_share` (what a print of
it pays in biomass) and a `wreck` swap.

```json
"materials": {
  "body": "metal_ore", "substitute": "biomass", "ratio": 1, "start": "flesh",
  "kinds": [
    { "id": "metal", "name": "Metal", "share_max": 0, "ac": 2, "initiative": 1.2 },
    { "id": "mixed", "name": "Grafted", "sprite_dy": 48, "share_max": 0.75, "print_share": 0.5,
      "wreck": { "from": "ferrite", "to": "biomass", "share": 0.5 } },
    { "id": "flesh", "name": "Flesh", "sprite_dy": 96, "share_max": 1, "print_share": 1,
      "ac": -2, "initiative": 0.8, "wreck": { "from": "ferrite", "to": "biomass", "share": 1 } }
  ]
}
```

Mixed is each type's own stats (today's). Metal is buffed above them,
flesh below (the owner's decision). Health and strength do not change by
material. The changes are relative to each type's own stats (a flesh
warden is still tougher than a metal wire placer). AC is floored at 0,
initiative at 1.

### 2. What "percent biomass" is measured against

The **body** part of a type's `print_cost`: its `body_material`
(`metal_ore`). Crystal and ferrite are fittings and stay. A print's
biomass share is biomass paid ÷ body cost, biomass replacing metal ore
one for one.

### 3. How a print chooses its mix

Costs are hauled before the work, so the mix is chosen at order time.
A craft order carries only its recipe key, so the material goes in the
key: `print_enforcer@flesh`. A derive hook on the crafting table
(`crafting.Derive`, wired by the campaign package) answers any
`<base>@<material>` key with the base recipe, its body cost split by the
material's `print_share` (mixed: half, rounded, at least one biomass;
flesh: all biomass), its name with the material's, and `Material` set.
The base key is the metal print. Nothing is generated at load, nothing
is hand-written per material, and saves carry the key as they carry any
recipe id.

The player's selector: an `autonz_fabricator` (and `autonz_foundry`)
entry in the doctrine's `interface.panels` with a `material_select` row
(one toggle per material) and an `open_station` action that opens the
crafting modal. The choice is kept on the station
(`CraftingStation.Material`), and the modal lists each print once, as
the chosen material's variant.

### 4. The body records what it is

`Kin.Material`, set by `factory.ApplyMaterial` after `ApplyType` (the
material's sprite row, AC and initiative, and the wreck swap), saved
with the entity. Shown in the unit modal's `type_tier` line and the
inspector. A body with no material (old saves, wild autonz) is the
doctrine's first material, metal.

### 5. Tiers: bronze removed

The sheet's rows are now materials, and the owner removed bronze: the
autonz upgrade by printing with more metal, not by research. The autonz'
`tiers` and the seven `autonz_bronze_*` assimilation entries go, from
`research.json`, the doctrine's `assimilation` walk and the settlement's
`research` list. The generic tier mechanism (`DoctrineTier`,
`TierOfType`, `Kin.Tier`, the tree's `assimilate.tier`) has no other
user; it stays in the shared code, unused. An old save's bronze body loads
as a plain unit: its multiplied stats are kept, and its line shows no
tier.

### 6. Getting biomass

- A forage rung, `mine: {"biomass": 16}` (the mine order on a choppable
  that drops biomass), always walked, under the ore rung, and a
  `haul: "biomass"` rung. Wire placers and harvesters chop.
- `kill_drops: {"biomass": 2}` on the settlement block, as the hive's.
- A mixed or flesh wreck drops biomass in place of its ferrite, in
  proportion (the material's `wreck`).
- No rule for the hive and the autonz competing for a world's biomass
  (the owner: they fight it out).

### 7. The director, and the player's "As available"

`print_materials` on the director table: `{"order": ["metal", "mixed",
"flesh"], "reserve": {"metal_ore": 12}}`. A print is the first kind in
`order` whose cost the free stock covers with the reserve left of every
resource that kind spends, else the last kind (`Doctrine.AvailablePrint`):
for a wire placer (4 ore of body), metal from 16 free ore, mixed (2 ore,
2 biomass) from 14, flesh below. Flesh spends no ore, so it never touches
the reserve; with too little biomass for flesh the rung waits rather than
eat into the ore that wire, structures and research need. The reserve, 12,
is the cogitator's ore and the largest single structure cost a node meets
early. The fabricator's selector gains **As available** (the default: the
station's material empty), which applies the same rule to the stock when
the crafting modal opens; Metal, Grafted and Flesh force a kind.

### 8. The abstract step, freeze and thaw

Tier 1 does not change. `FactionPresence.Materials` (counts by material,
additive, omitempty) is written at reconcile whenever the settlement has
bodies. Materialise prints bodies by that mix (each new body the kind most
under its share). With no mix recorded (a rival node landing, a world
founded by a signal, a woken sleeper, the player's start) every body is
the doctrine's `start` kind, flesh: the autonz start fragile. No cost,
yield, capacity or pace number reads a material.

### 9. Elsewhere and the start

- **The start.** The player's autonz run (`race.start`): 4 wire placers
  and 2 enforcers, flesh, with 12 metal ore, 30 biomass and 6 crystal
  (was 30 metal ore and 6 crystal). A rival node's first stock is the
  settlement's new `start_stock` (12 metal ore, 4 crystal, 24 biomass; was
  20 metal ore and 4 crystal, written in Go), plus 10 ferrite if a foundry
  stands, as before.
- **Relics.** Scenario autonz (`autonz.json`: the incursion's wire placer
  and enforcer, the dormant enforcer in an old hull) are old hardware:
  metal. They have no unit type, so the factory never applies a material
  to them; their blueprints carry metal's stats directly (AC +2,
  initiative ×1.2: enforcer AC 10, initiative 14; wire placer AC 6,
  initiative 12) and they already draw on the metal row.
- **Sleepers.** A dormant node is a structure. When it wakes, its
  presence has no remembered mix, so its first bodies are flesh by the
  same rule as every new presence: one rule for all, no sleeper code.
- Structures are not affected. A playable autonz run gets the selector.

### 10. Reforging (the owner, 2026-11-26)

The owner: "Having an option to reforge an existing unit to replace the
organic parts with metal and move them from flesh to inbetween, to metal
would be cool." So a body steps one kind toward metal, flesh to mixed,
mixed to metal, never back and never two at once:

- **Price and refund** (the owner: "just the difference in biomass to
  metal"): exactly the difference between the two prints' costs
  (`Doctrine.Reforge`): a wire placer's step costs 2 metal ore and
  gives back 2 biomass; a warden's (10 ore of body) 5 and 5. Matter is
  conserved: the biomass comes out.
- **Where and how long**: at the station that prints the type (the
  fabricator, or the foundry for the heavy units), for half the print's
  work (`materials.reforge_work: 0.5`).
- **Who does it**: the unit itself, as a relay drone deploys itself: a
  bound task that fetches the ore from storage, carries it to the station,
  works there, then is re-statted from its type and the new kind
  (`factory.Rematerial`: row, AC, initiative, wreck; health and kit kept)
  and carries the biomass home in its bag.
- **The player**: a **Reforge** order: click a unit of yours.
- **The director** (the owner: rivals reforge "if they have excess
  resources"): a `reforge` rung after the grow rung, so prints come
  first: one reforge out at a time, the fleshiest body first, only from
  ore beyond the `print_materials` reserve, never pulling a unit off a
  deploy, an attack, a print or another reforge. So a network that finds
  ore upgrades the bodies it has, not only the ones it prints next.

## Order of work

- (a) This plan.
- (b) Materials in the doctrine, `Kin`, the factory, sprites and stats,
  the tier fix; tests that each material draws its row and carries its
  stats and survives a save.
- (c) Costs (the derive hook) and the selector; a test that each setting
  hauls and consumes the right ingredients and makes the right body.
- (d) Biomass gathering and drops.
- (e) The director's choice and the remembered mix across freeze and
  thaw.
- (f) Docs (`factions.md`, `docs/player/autonz.md`, `todo.md`), a vmtest
  script showing all three variants of at least two types side by side
  and the selector, and the full checks: `go build ./...`, `go vet ./...`,
  `go test ./...`, `make vmtest-all`, the soaks, the history-dump
  comparison against `dev` for N = 0, 1, 3, 4.

## Open questions

Decided by the owner (2026-11-25): metal is the buffed version (not the
baseline); bronze removed; no rule for the hive and the autonz competing
for biomass; the mixed split is half and half. Still open, each with the
default built:

1. **The stat numbers.** Default: metal AC +2, initiative ×1.2; mixed the
   type's own; flesh AC −2, initiative ×0.8.
2. **Fittings by material.** Default: crystal and ferrite unchanged.
3. **Does flesh need anything metal does not?** Default: no (the autonz
   need no food).
4. **Reforging** (asked for by the owner, 2026-11-26; built, see
   "Reforging"). Decided by the owner the same day: rivals reforge when
   they have excess resources (as built: ore beyond the reserve), and a
   reforge costs just the difference, biomass to metal (as built: the
   print-cost difference, no surcharge), and the work is half a print's
   ("Half the print time is fine").
5. **The director's ore reserve.** Default: 12 metal ore kept back from
   unit prints for wire, structures and research.
6. **The start kits.** Default: a player's node 12 metal ore, 30 biomass,
   6 crystal; a rival node 12 metal ore, 24 biomass, 4 crystal (the ore is
   the director's reserve: see "As built").
7. **Old saves' prints** have no material: they read as metal and are
   drawn on the metal row, but carry today's (now the mixed) stats.
   Default: left as they are.

## Riskiest assumptions

- **That the key carries the material.** Everything that reads a craft
  order looks the recipe up by key, so a derived key works wherever
  `crafting.GetRecipe` is the lookup. A path that lists recipes by
  station (`RecipesByStation`) never sees a derived one, which is what
  the modal wants.
- **That a reserve rule leaves enough ore.** Unit prints are the ladder's
  first rungs; the reserve is what keeps them from eating the cogitator's
  and the core's ore. If it is too low, nodes print and never build; too
  high, they print flesh forever. The soak measures it.
- **That a flesh start survives.** Flesh enforcers are weaker; the soaks
  count bodies killed and wiped nodes against `dev`.

## As built (2026-11-25)

Commits on `claude/autonz-materials-3fc24b`: the plan; materials, the
factory, `Kin.Material` and the tier tint; the selector and derived
recipes; the forage rung, kill drops, the director's choice and the
remembered mix; the vmtest script and the HUD's biomass slot; the docs;
then the second build on the owner's answers (metal buffed, bronze
removed, the flesh start, the reserve rule, As available) and its docs.
The first build's bronze tint, `when_short` gating and "metal = today"
are gone; what follows is as it stands now.

Where the build differs from the plan above:

- **The doctrine block is an object, not a list.** `Doctrine.Biomass` was
  already taken (the hive's tally), so the block is
  `"materials": {"body": "metal_ore", "substitute": "biomass", "ratio": 1,
  "kinds": [...]}`, each kind `id`, `name`, `sprite_dy`, `share_max`,
  `print_share`, `ac`, `initiative`, `wreck` (`campaign.DoctrineMaterials`).
- **Costs: the derive hook, not generated recipes.** A craft order carries
  only a recipe key, and every consumer looks the recipe up by key, so the
  material rides in the key (`print_enforcer@flesh`) and
  `crafting.GetRecipe` falls back to `crafting.Derive` for a key the table
  lacks. This is the plan's first choice (cost derived at order time), not
  the fallback: no recipe is generated at load or written per material, and
  `RecipesByStation` never lists a variant, so the modal shows each type
  once. The test harness's own recipe lookup (`useRealCosts`) gained the
  same fallback.
- **The selector is a panel in front of the crafting modal.** A click on
  the fabricator or the foundry opens its panel (the panel wins over the
  station, as the Signal Core's does): a text row, a `material_select` row
  (a toggle per kind, drawn as the group toggles are) and an
  `open_station` action, Print..., which closes the panel and opens the
  crafting modal with each print as the chosen material's variant. The
  choice is kept on the station (`CraftingStation.Material`, saved). The
  panel's rows act only on a world the player holds (a race run), as every
  panel action does.
- **The director honours a station's choice.** A station whose material
  was set on its panel prints that material through the director too (so
  a playable autonz run whose printing is not taken over still prints what
  the player chose); a rival never sets one.
- **The director's rule is an ore reserve** (`print_materials.reserve`,
  12 metal ore; `Doctrine.AvailablePrint`): the first kind in metal, mixed,
  flesh whose cost the free stock covers with the reserve left of every
  resource that kind spends, else flesh. Flesh spends no ore, so unit
  prints never eat the ore wire, structures and research need. The first
  build's "metal unless no ore face" rule (`when_short`,
  `Director.lastShort`) was removed with it.
- **The forage rung is `mine: {"biomass": 16}`** (the hive's rung: the mine
  order on a choppable that drops biomass), always walked, under the ore
  rung, and a `biomass` haul rung. The wire placers and harvesters already
  had the `mine` task, which is also the chop order.
- **Kill drops** `{"biomass": 2}` on the settlement block (the hive's 3).
- **Wrecks** swap in `factory.ApplyMaterial` by the kind's `wreck`: mixed
  half the ferrite (rounded half up, so a one-ferrite body drops biomass),
  flesh all of it.
- **Bronze before the fix**: on `dev` at `72fb2c3` a bronze unit was drawn
  at `SpriteY` 0 + 96, the sheet's **fleshy row**, with its health ×1.5 and
  str ×1.25. The first build moved bronze to a tint; the owner then removed
  bronze altogether.
- **Removed with bronze**: the autonz' `tiers` (steel, bronze); the seven
  `autonz_bronze_*` entries (`research.json`, the doctrine's
  `assimilation` walk, the settlement's `research` list); the tint code the
  first build added (`DoctrineTier.Tint`, `UnitType.Tint`); the bronze
  parts of `TestAutonzTypesSpawn`, `TestAutonzMaterialsSpawn`,
  `TestAutonzMaterialiseHub` and `TestAutonzTreeTwoWalks`; the bronze
  assert in `factions_autonz_observer.jsonl` (it asserts the flesh start
  now) and the bronze row of `autonz_materials.jsonl` (seekers now); the
  bronze lines in the player and developer docs. Kept, unused, in shared
  code: `DoctrineTier`, `TierOfType`, `Kin.Tier`, `assimilate.tier` (the
  hive and the greys have no print tiers; removing them is not trivial
  across saves and the history dump). An old save's bronze body loads as
  a plain unit (its line shows no tier; its multiplied stats stay).
- **The start**: a player's node 4 wire placers and 2 enforcers, flesh,
  with 12 metal ore, 30 biomass and 6 crystal (was 30 ore, 6 crystal); a
  rival node's `start_stock` 12 metal ore, 4 crystal, 24 biomass (was 20
  ore, 4 crystal in Go). The ore is 12, not "little" as first tried (6
  and 8): with 6, the soak's nodes could not afford Relay Pattern (8 ore)
  on the ore-poor start sites and only 1 of 10 learned it in forty days
  (dev: 10 of 10, by tick 6,750). At the reserve, unit prints still cannot
  touch it, so the first prints are flesh, and all ten nodes learn Relay
  Pattern by tick 5,400.
- **One start rule for every presence**: no remembered mix means the
  doctrine's `start` kind, flesh (a landing, a world a signal founded, a
  woken sleeper, the player's start). Sleepers needed no code of their
  own. Scenario relics carry metal's stats in their blueprints (untyped,
  so no material applies to them).
- **The unit modal and crew groups** show the material's name after the
  type ("Enforcer · Flesh"), so `type_tier` crew groups split by material.
  The inspector adds "Made of:".
- **The HUD** gained a biomass slot; `TestAutonzRunStarts` and
  `race_autonz.jsonl` assert it.
- **The remembered mix** is `FactionPresence.Materials` (counts by kind,
  written whenever there are bodies). `spawnAutonzUnit` picks each new
  body's kind before it stands, the kind most under its share (ties in the
  doctrine's order).
- **Not built**: the harvester and
  wire placer have no new task (the mine task already chops); flesh needs
  nothing metal does not.

### The abstract step

The pace goldens (`TestFactionPaceRivalOne`, the greyish pace golden) and
`make history-dump HFACTIONS=0,1,3,4` are identical to `dev`: nothing
re-pinned. Removing the bronze entries changes only what `HFDETAIL=1`
lists: the second assimilation walk reaches the sentinel and converter
node patterns sooner, so those structures appear in `Built` earlier.
Under `HFACTIONS=4 HFDETAIL=1` five presence lines change, for example
Far Drift (seed 1) at day 100: techs `…, autonz_bronze_enforcer,
autonz_sentinel_pattern` become `…, autonz_sentinel_pattern,
autonz_converter_node`, units lose "bronze", built gains
`converter_node 2`, assimilation points 10 → 20. Population, stage,
conversion, spine techs and presence counts do not move.

### Reforging, as built (2026-11-26)

As designed in "10. Reforging". Details: `task_requests.ReforgeRequest`
carries the cost, refund, delivered tally and work, so the worker AI needs
no doctrine; its cost is in `taskCost`, so the gather state fetches it like
a build's. The director does not count an open reforge's cost against its
stock beyond the pass that ordered it (the bound task is not in the
settlement's queue); the unit takes the ore from storage within a few
turns. The `reforge` order is in the autonz interface block (draft words).

### Soaks (dev at `72fb2c3` against the branch, same instrumentation)

`make soak-autonz` (30,000 ticks, ten nodes, five hubs, neutral):

| | dev | branch |
|---|---|---|
| node crew start / end | 4 / 3–5 | 4 / 3–8 (four seeds 8) |
| node converted share at the end | 0.42–0.58 | 0.52–0.77 |
| node first pattern (relay) | 10 of 10, ticks 6,090–6,750 | 10 of 10, ticks 4,860–5,400 |
| node prints by material | — | all flesh |
| hub crew end | 12–16 | 15–16 |
| hub prints by material | — | each hub 1–2 metal, 0–2 mixed, 1–5 flesh |
| bodies killed (all seeds) | 0 | 0 |
| settlements wiped | 0 | 0 |
| misses (node / hub) | 1 / 1 | 1 / 1 |

`make soak-autonz-run` (ten runs, 30,000 live ticks, Rival factions 1,
Tier 1 to day 150): no run lost and no body killed on either side. Bodies
at the end: dev 4–8, branch 6–10. But four branch runs (seeds 1, 3, 8, 9)
never signalled inside the live forty days (dev: all ten did, ticks
15,750–27,000), and their second world came on days 71–101 (dev 51–52).
The likely cause, not instrumented: 12 starting ore buys Relay Pattern but
not Carrier Gain I (10 ore), so no world is within the signal's range until
more ore is mined. That is the price of the fragile start; the owner's
call whether a run should start with more ore.

**Do early nodes die more often to wildlife or raids?** Not in these
soaks: no body was killed on either side (the autonz soak is neutral, so it
measures wildlife only; the run soak has one rival). A flesh enforcer is
AC 6 against the old 8; nothing reached it in forty days on the start
system. A hostile rival raiding a flesh node was not measured.

Thresholds rewritten (`autonz_soak_test.go`): the three old ones stand
(conversion +0.05, work toward ore, a cogitator by 15,000), with "toward
ore" now counting ore mine orders only (biomass mines are separate). Added:
a node misses when it learned no assimilation entry by 10,000 (the reserve
rule must leave its ore to research: the regression above); a hub misses
when it printed no metal or mixed body (the upgrade path); a wiped neutral
settlement fails outright. None was loosened. The run soak keeps the
owner's rule (no run lost inside the live forty days) and gains a killed
column. The observer soak (`TestObserverSoak`) passes; it has no autonz.

Tests: `TestAutonzMaterialsSpawn` (every type, every material: row, AC,
initiative, health, str, Kin, wreck, and the same after a save round
trip), `TestAutonzOldBronzeIsPlain`, `TestAutonzNoMaterialIsMetal`,
`TestAutonzSheetCells` (all three rows, both frames),
`TestAutonzRunMaterialSelector` (As available, the panel, the modal's one
row per type, each setting hauling and spending exactly its cost and
printing that body), `TestAutonzMaterialsSurviveFreezeAndThaw` (the mix,
and the flesh start with no mix), and in `internal/director`
`TestAutonzPrintMaterialByReserve`, `TestAutonzForages` and
`TestAutonzStationMaterialWins`; for reforging, `TestAutonzReforgeCost`
(campaign), `TestAutonzRematerialMatchesAPrint` (a reforged body equals a
fresh print of its new kind, health kept), `TestAutonzRunReforge` (the
order in a run: flesh to grafted to metal, 2 ore spent and 2 biomass back
each step, refused at metal) and `TestAutonzReforgeRung` (director).
