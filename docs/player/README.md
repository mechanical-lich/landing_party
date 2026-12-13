# Player Guide

Welcome to Landing Party. Build a colony. Keep your colonists alive. Try not to die.

<!-- DRAFT: the premise lines below are a placeholder for the owner. -->
You play humans. All humans here came from another galaxy, by a crossing so
imperfect that arrivals are scattered across centuries. Your expedition has
only just arrived, in a galaxy in decline where others are already here.
There is no fixed ending: the run goes on for as long as your people last.

## Sections

- [Getting Started](#getting-started) — what the game is and how it works
- [The Guided First Landing](tutorial.md) — the optional tutorial a new expedition can start with
- [The Ship & the Star Map](star_map.md) — expeditions, fuel travel, and beaming colonists
- [Controls](controls.md) — keyboard and camera reference
- [Colonists](colonists.md) — who they are, sleepers and graves, stats, needs, and how workers behave
- [Buildings](buildings.md) — what you can build and what each structure does
- [Storage & Materials](storage.md) — tagged materials, typed containers, beam, store, relocate
- [Crafting](crafting.md) — workbenches, recipes, and gear
- [Farming](farming.md) — the algae vat, the Farmer, eating and cooking algae, the digester, crops, animals and pens
- [Materials and Foraging](materials.md) — what plants and animals drop, the Forage order, furniture of wood, fruit as food, the loom, press and tannery, cloth for sleeping bags and medkits
- [Research](research.md) — the tech tree and how to unlock new structures
- [Encyclopedia](encyclopedia.md) — the campaign-wide bestiary and the Field Manual
- [Legends](legends.md) — the chronicle of each world's history and your expedition's
- [Dangers, Ruins and Relics](dangers_and_ruins.md) — Calm / Hazard / Threat tags, hazards, old structures, relics
- [Scenarios](scenarios.md) — what is happening on a world: base and threat scenarios
- [Factions](factions.md) — the other factions on the map, groups, the New Expedition options, and playing another race
  - [The Hive](the_hive.md) — an invasive plant that fires its seeds at other worlds
  - [Autonz](autonz.md) — machines that wire a world and signal the next
  - [Greys](greys.md) — saucers, a mothership, and a crew you can play
  - [Human Expeditions](rival_colonies.md) — another ship of humans like yours
- [Quests](star_map.md#quests) — contracts and leads, rewards, and star charts

---

## Getting Started

Landing Party is an **indirect-control RTS**. You do not directly control individual colonists — you build structures, issue tasks, and your colonists figure out how to execute them. The game is turn-based and tile-based.

If you want to, you can also take **direct control** of a single colonist (Rogue mode) and pilot them around like a roguelike — see [Controls](controls.md#rogue-mode).

### Expeditions

You command an expedition, not a single colony. Your colonists begin aboard a
ship in space; you choose where to make planetfall from the **Star Map**, spend
fuel to travel, and beam a landing party down. Locations you establish are
paused when you leave and resumed exactly as you left them. See
[The Ship & the Star Map](star_map.md) for the full loop.

### The Colony

Once a landing party beams down, your colony on that location works the same
way it always has. Colonists will:

- Automatically seek out and complete queued tasks
- Eat food when hungry, or starve if none is available
- Defend themselves when attacked, but they are not fighters

You can run any colony with people on it from wherever the ship is: open it
with **View** on the Star Map, the dashboard's **Colonies** tab or the **Tab**
key. Beaming and the ship's hold stay with the ship. See
[Commanding your colonies from afar](star_map.md#commanding-your-colonies-from-afar).

Hostile alien creatures will spawn outside and attempt to push into your colony, and other [factions](factions.md) may already hold the world or land on it later. There is no per-planet "win": a world is as dangerous as what lives on it, and [quests](star_map.md#quests) are work you can take up or leave. Keep your landing party alive; if everyone planetside dies you simply lose that party until you beam more down.

### The World

The world is made up of multiple **Z-levels** organized into altitude bands:

| Band | Description |
|------|-------------|
| Underground | Rock, ore deposits, caverns beneath the surface |
| Surface | Regolith and open terrain where your colony starts |
| Atmosphere | Raised structures, upper platforms |
| Space | Orbital layer (scenario-dependent) |

Use **Q** and **E** to move between Z-levels. A small minimap widget is always visible in the top-right corner — click it or press **M** to open the full-screen map modal.

### Day and Night

Most scenarios use a **day/night cycle**. At night visibility is reduced and hostile spawns become more active. Build `work_light` structures to maintain visibility around your colony at night.

Places with no sun (asteroids and stations) use a **fixed** light level instead, and most of them are dim to dark: you depend on placed work lights and equipped colonist lights to see. See [Scenarios](scenarios.md).

### Biomes

Planet-style scenarios pick from a mix of **biomes** (forest, plains, tundra, desert, alien forest, crystal field, regolith, asteroid rock, crater) based on temperature and humidity. Biome determines the surface tile, what grows there, and which scenario features appear nearby — desert biomes can hide radiation pockets, forest biomes can be peppered with alien flora, crystal fields are studded with crystal veins, and so on.
