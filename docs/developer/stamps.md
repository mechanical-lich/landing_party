# Stamps — Developer Guide

The `stamp` feature kind runs an existing structure script at a location found during world generation. This lets maps and scenarios place procedurally generated structures — bunkers, ruins, wrecks — as part of the normal generation pipeline, without requiring a quest fixture.

Structure scripts live in `data/scripts/structures/`. See [Structure Scripts](structure_scripts.md) for the full authoring guide.

---

## Usage

Add a `stamp` entry to the `features` array of any map or scenario:

```json
"features": [
  {
    "kind": "stamp",
    "count": 1,
    "params": {
      "script": "bunker",
      "w": 11,
      "h": 9
    }
  }
]
```

| Param | Type | Default | Description |
|-------|------|---------|-------------|
| `script` | string | required | Name of the structure script (no path, no `.basic` extension) |
| `w` | int | `9` | Footprint width passed to `generate(x, y, w, h)` |
| `h` | int | `7` | Footprint height passed to `generate(x, y, w, h)` |

The `biome`, `in_region`, `count`, and `jitter` fields work the same as all other feature kinds.

---

## How Placement Works

1. The placer samples up to 20 anchors `(cx, cy)` per stamp using the standard feature center logic, skipping columns with no surface.
2. Each footprint's top-left is set to `(cx - w/2, cy - h/2)`, clamped so the footprint stays inside the map.
3. A footprint is unusable if it overlaps the landing reserve (the `landing_zone` box generation picks before any feature) or lies within the size class's `spacing` (`lore_budget` in `data/generation.json`: 20 / 24 / 32 tiles) of an earlier stamp's footprint. Two stamps anchored on the same origin may share ground (a meltdown restamps its reactor).
4. Each usable footprint is scored by its share of open surface (not water, rock, lava or a column with an ore deposit). The first at 90% or above is taken; otherwise the best one sampled is used.
5. With no usable sample, an anchored (history) stamp searches rings around its origin out to the spacing plus its size, and is dropped with a `stamp <script>: dropped` log line if nothing fits; an unanchored (scenario) stamp takes its best sample regardless of spacing, so a scenario's structure is never dropped.
6. `generate(x, y, w, h)` is called on the named script — exactly as quest fixture dispatch calls it. Quest fixtures choose their position separately and don't use this scoring.

The script has full access to all structure script builtins: `carve_room`, `clear_middle`, `spawn_entity`, `spawn_entity_named`, `add_epithet`, `mark_quest_target`, `gen_structure`, etc.

---

## Example — crashed ship on a moon scenario

In `data/scenarios/grey_contact.json`:

```json
"features": [
  {
    "kind": "stamp",
    "count": 1,
    "biome": "regolith",
    "params": { "script": "crashed_ship", "w": 13, "h": 9 }
  }
]
```

Then create `data/scripts/structures/crashed_ship.basic` using the standard structure script contract.

---

## Relationship to Quest Fixtures

Quest fixtures and stamps both call the same script dispatcher (`internal/sitescript`: `RunStructure`, `RunStructureWith`). The difference is:

| | Quest fixture | Stamp |
|---|---|---|
| Triggered by | Player landing at a quest-bound location | World generation |
| `quest_id` param | Set automatically | Empty (not quest-backed) |
| `mark_quest_target` | Wires up the bounty target | No-op |
| Location | Chosen by the campaign generator | Chosen by the feature placer |

A script written for a quest fixture works as a stamp without modification — `mark_quest_target` just silently no-ops when there's no quest context.
