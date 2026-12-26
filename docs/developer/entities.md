# Entities & Blueprints — Developer Guide

All entities are defined as JSON blueprints under `data/blueprints/`. The loader (`factory.FactoryLoadDir`) walks the entire directory tree at startup and merges every `.json` file into a single blueprint registry. The directory layout is convention only — file location does not affect lookup, but blueprint IDs must be globally unique.

```
data/blueprints/
    entities/      # colonists.json, aliens.json, critters.json, flora.json
    items/         # weapons.json, armor.json, consumables.json, resources.json
    structures/    # workbenches.json, doors.json, furniture.json
```

Each file is a JSON object keyed by blueprint ID; each value is a map of component name → component fields.

---

## Blueprint Structure

```json
"mutant_grunt": {
    "Description": {
        "Name": "Alien Grunt",
        "Faction": "alien"
    },
    "Appearance": {
        "R": 120, "G": 220, "B": 120,
        "Bounces": true,
        "Resource": "scifi_entities",
        "SpriteX": 0, "SpriteY": 360
    },
    "Health": { "MaxHealth": 12 },
    "Stats": { "Str": 8, "Int": 4, "Dex": 12, "AC": 8, "BasicAttackDice": "1d6" },
    "FactionAI": { "BehaviorKey": "hostile", "Faction": "alien" },
    "Initiative": { "DefaultValue": 12, "Ticks": 1 },
    "AIMemory": {},
    "Solid": {}
}
```

---

## Core Components

### Description

| Field | Type | Description |
|-------|------|-------------|
| `Name` | string | Display name shown in the HUD |
| `Faction` | string | Faction membership (`"colony"`, `"alien"`, etc.) |

### Appearance

| Field | Type | Description |
|-------|------|-------------|
| `R`, `G`, `B` | int | RGB color tint (0–255) applied to the sprite |
| `Bounces` | bool | Whether the sprite plays a bounce animation |
| `Resource` | string | Sprite sheet asset key (from `data/assets.json`) |
| `SpriteX`, `SpriteY` | int | Pixel offset into the sprite sheet |

### Health

| Field | Type | Description |
|-------|------|-------------|
| `MaxHealth` | int | Maximum (and starting) hit points |

### Stats

| Field | Type | Description |
|-------|------|-------------|
| `Str` | int | Strength — melee damage modifier: `(Str - 10) / 2` added to damage rolls |
| `Dex` | int | Dexterity — attack accuracy modifier: `(Dex - 10) / 2` added to to-hit rolls |
| `Int` | int | Intelligence — minimum value required to qualify for high-tier research tasks |
| `Con` | int | Constitution — no effect currently |
| `AC` | int | Armor class — the target number attackers must beat to land a hit |
| `BasicAttackDice` | string | Dice expression for unarmed attacks (e.g. `"1d4"`) |

### StatProgression

Tracks per-stat XP and level for colonists. Each stat can gain up to 10 levels; each level-up permanently increments that stat's value by 1. Add to any entity that should benefit from the progression system.

```json
"StatProgression": {}
```

Fields are initialized to zero and managed entirely at runtime — no JSON configuration needed.

**XP thresholds**: the XP required to advance from level N to N+1 is `(N+1)² × 100`. For example:

| Level | XP to next |
|-------|-----------|
| 0 | 100 |
| 1 | 400 |
| 5 | 3600 |
| 9 | (cap) |

**Task → stat mapping** (from `internal/progression/progression.go`):

| Task action | Stat awarded |
|-------------|-------------|
| Dig, Mine, Build | Str |
| Research, Craft | Int |
| Pickup, Retrieve | Dex |

To award XP from a new task handler, call `progression.AwardXP(entity, "Str", progression.XPPerTask)` before `CompleteTaskWithMessage`. Con is wired up but no tasks award it yet.

### Worker

Marks an entity as a colonist worker subject to `WorkerSystem`. Required for any entity that should receive and execute tasks.

```json
"Worker": {}
```

### Hunger

| Field | Type | Description |
|-------|------|-------------|
| `Energy` | float | Current energy level |
| `MaxEnergy` | float | Energy cap |
| `DrainRate` | float | Energy lost per turn |
| `HungerThreshold` | float | Energy level at which the worker seeks food |
| `StarveThreshold` | float | Energy level at which the worker takes damage |

When `Energy < HungerThreshold`, the worker interrupts its current task to find food. When `Energy < StarveThreshold`, it takes damage each turn.

### FactionAI

Controls hostile NPC behavior. Used by alien entities.

| Field | Type | Description |
|-------|------|-------------|
| `BehaviorKey` | string | Lookup key into the behavior profile (currently `"hostile"`) |
| `Faction` | string | Faction identifier used for friend/foe resolution |

See [AI Systems](ai.md) for behavior details.

### Initiative

Controls turn order and action rate.

| Field | Type | Description |
|-------|------|-------------|
| `DefaultValue` | int | Base initiative value; higher acts sooner |
| `Ticks` | int | Number of actions per initiative cycle |

### Inventory

| Field | Type | Description |
|-------|------|-------------|
| `StartingInventory` | []string | List of blueprint IDs the entity starts with in its inventory |

Equipped slots: `RightHand`, `LeftHand`, `Head`, `Torso`, `Legs`, `Feet`. Two-handed weapons (see `Weapon.TwoHanded`) occupy both hand slots; equipping one bumps anything in the off-hand to the bag, and a second weapon cannot be added until the two-hander is unequipped.

### Weapon

Added to item blueprints that deal damage in combat.

| Field | Type | Description |
|-------|------|-------------|
| `AttackBonus` | int | Flat bonus added to attack rolls |
| `AttackDice` | string | Damage dice expression (e.g. `"2d6"`) |
| `DamageType` | string | Damage type (`"ballistic"`, `"energy"`, `"fire"`, etc.) |
| `Range` | int | Attack range in tiles (0 = melee) |
| `Ranged` | bool | Whether the weapon fires a projectile |
| `Display` | string | Sprite lookup key for `EquipmentAppearance.WeaponColumns`; defaults to the blueprint ID if empty |
| `TwoHanded` | bool | If true, equipping this weapon clears the off-hand slot and prevents dual-wielding |

### Armor

Added to item blueprints that provide defense.

| Field | Type | Description |
|-------|------|-------------|
| `DefenseBonus` | int | Flat bonus added to defense rolls |
| `StoppingPower` | int | Damage absorbed per hit before the remainder is applied |
| `Resistances` | []string | Damage types this armor resists |
| `Tags` | []string | Labels used by `EquipmentAppearance` row scoring (e.g. `"light_helm"`, `"heavy_chest"`) |

### EquipmentAppearance

An alternative to `Appearance` for entities whose sprite changes based on equipped weapons and armor (i.e. colonists). `ResolveSprite` selects a column and row from a single sprite block at runtime.

| Field | Type | Description |
|-------|------|-------------|
| `Resource` | string | Sprite sheet asset key |
| `SpriteSize` | int | Pixel size of one sprite cell |
| `BlockOriginX`, `BlockOriginY` | int | Pixel offset of the sprite block's top-left corner in the sheet |
| `AnimationFrames` | int | Frames per animation cycle (columns consumed per weapon column) |
| `DefaultWeaponColumn` | int | Column index used when no weapon is equipped |
| `DefaultArmorRow` | int | Row index used when no armor tags match |
| `WeaponColumns` | map[string]int | Maps weapon `Display` key → column index within the block |
| `ArmorRows` | []ArmorRowConfig | Ordered list of `{ Row, Tags }` entries; the row whose tags overlap most with equipped armor tags is selected |

**Column** is determined by the `Display` field of the equipped weapon (right hand first, then left hand). If `Display` is empty the weapon's blueprint ID is used as the key. Column lookup priority:

1. Exact key match in `WeaponColumns`
2. `"*"` wildcard entry in `WeaponColumns` — catches any weapon not explicitly listed
3. `DefaultWeaponColumn` — used when no weapon is equipped at all

**Row** is determined by a best-fit score across all armor tags on equipped head, torso, leg, and foot slots. The row whose `Tags` have the most overlap with the entity's equipped armor tags wins. Ties go to the first matching row. `DefaultArmorRow` is used when no rows are configured or all scores are zero.

```json
"EquipmentAppearance": {
    "Resource": "scifi_entities",
    "SpriteSize": 32,
    "BlockOriginX": 0,
    "BlockOriginY": 256,
    "AnimationFrames": 2,
    "DefaultWeaponColumn": 0,
    "DefaultArmorRow": 0,
    "WeaponColumns": {
        "pistol": 3,
        "rifle": 1,
        "shotgun": 2,
        "*": 1
    },
    "ArmorRows": [
        { "Row": 0, "Tags": [] },
        { "Row": 1, "Tags": ["light_helm"] },
        { "Row": 2, "Tags": ["heavy_helm", "heavy_chest"] }
    ]
}
```

Only one of `Appearance` or `EquipmentAppearance` should be present on an entity. The renderer checks `EquipmentAppearance` first.

### Light

| Field | Type | Description |
|-------|------|-------------|
| `Level` | int | Brightness of emitted light (0–100) |
| `Range` | int | Radius in tiles that the light reaches |

### AIMemory

Empty marker component. Required for entities that use faction AI to track remembered targets.

```json
"AIMemory": {}
```

### Solid

Empty marker component. Makes the entity impassable — other entities cannot move through it.

```json
"Solid": {}
```

---

## Sprite Sheets

Entities draw from sheets of their own, one per group, each a texture in
`data/assets.json` named as below. Cells are 32px (items 16px); a sprite's
walk frame sits beside it (or below, with `"BounceAxis": "y"`), and an
`EquipmentAppearance` block keeps its frames by weapon column in one row.

| Texture | File | What |
|---|---|---|
| `zombies`, `mutants`, `yetis`, `robots`, `critters`, `greyish` | `assets/entities/<name>.png` | creatures and crews |
| `hive_units` | `assets/entities/hive_creatures_32x48.png` | hive creatures, 32x48 |
| `hive_eggs` | `assets/entities/hive_eggs.png` | hive eggs, shells and the larva |
| `autonz_units` | `assets/entities/autonz_creatures_32x48.png` | autonz creatures, 32x48 |
| `builders` | `assets/entities/builders_32x48.png` | the builders' keeper (the gate vaults' guardian), 32x48, two walk frames |
| `colony_structures` | `assets/structures/colony_structures.png` | the colony's buildings: doors, furniture, workbenches, the gate |
| `grey_structures`, `hive_structures`, `autonz_structures` | `assets/structures/<name>.png` | each faction's structures |
| `flora`, `props` | `assets/structures/<name>.png` | plants; hazards and world objects |
| `items` | `assets/items/items.png` | every item icon (16px) |

Colonists are layered (see [Colonist Layers](colonist_layers.md)). Hive and
autonz unit types are blocks a fixed offset apart (`sprite_dx`/`sprite_dy` in
`data/factions.json`, applied by `factory.ApplyType`):

- **Hive:** `hive_creatures_32x48.png` as drawn, two walk frames per
  creature. Each morph's stage 3 sits right after its stage 2: an evolved
  working adult moves from its stage-2 sprite two cells along
  (`factory.ApplyType`). Every type's `sprite_dx` is 0 for now, so all of a
  morph's types draw the same creatures; to give a type creatures of its
  own, draw its stages further along the sheet in the same order and set
  its `sprite_dx` to the distance. Its egg moves by the same `sprite_dx` on
  `hive_eggs.png`, which has one egg and shell per morph and the larva.
- **Autonz:** `autonz_creatures_32x48.png` as drawn: two frames per kind
  along the row, three rows by print material: metal at y 0, mixed at 48,
  flesh at 96 (the doctrine's `materials` kinds' `sprite_dy`;
  autonz_materials_plan.md). Tiles have sheets
of their own too (see [Tile Definitions](tile_definitions.md)).

## Adding a New Entity

1. Pick the appropriate file under `data/blueprints/` (or create a new `.json` file in the relevant subdirectory). The subdirectory is convention; the loader merges all files.
2. Add a new top-level key — this is the **blueprint ID** and must be unique across the entire `data/blueprints/` tree.
3. Add the required components for your entity type:
   - **Hostile NPC** (`data/blueprints/entities/aliens.json`): `Description`, `Appearance`, `Health`, `Stats`, `FactionAI`, `Initiative`, `AIMemory`, `Solid`
   - **Colonist** (`data/blueprints/entities/colonists.json`): `Description`, `EquipmentAppearance`, `Health`, `Stats`, `StatProgression`, `Worker`, `Hunger`, `Initiative`, `Light`, `Inventory`, `Solid`
   - **Item** (`data/blueprints/items/*.json`): `Description`, `Appearance`, `Item`, plus `Weapon` / `Armor` / consumable components. No `Solid` — items are walkable.
   - **Interactive Structure** (`data/blueprints/structures/*.json`): `Description`, `Appearance`, `Solid` (usually), plus role components like `CraftingStation`, `StorageContainer`, `Door`, `Light`. Reference the blueprint from `data/build.json` to make it player-buildable.
   - **Plain Tile Build** (no entity needed): just add an entry to `data/build.json` with a tile `type`.
4. Reference the blueprint ID in `data/build.json` (with `is_entity: true`) if it should be player-buildable, or in a scenario's `spawn_rules` / setup script if it should appear during gameplay.

---

## Existing Entity Categories

| Category | Blueprint IDs |
|----------|--------------|
| Hostile aliens | `mutant_grunt`, `mutant_scout`, `mutant_brute` |
| Ambient creatures | `critter` |
| Colonists | `colonist` |
| Structures (entities) | `airlock`, `blast_door`, `storage_locker`, `research_lab`, `workbench`, `work_light` |
| Items — weapons (one-handed) | `laser_pistol`, `stun_baton`, `plasma_cutter`, `knife`, `pistol_shield`, `energy_sword`, `laser_sword`, `flag_rifle_red`, `flag_rifle_blue` |
| Items — weapons (two-handed) | `rifle`, `shotgun`, `autorifle`, `rocket_launcher`, `flamethrower` |
| Items — armor | `combat_vest`, `enviro_suit`, `helmet` |
| Items — consumables | `ration_pack`, `protein_bar`, `medkit`, `medicine`, `hydration_gel` |
| Resources | `metal_ore`, `metal`, `crystal`, `stone` |
