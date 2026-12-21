# Controls

## Camera

| Key | Action |
|-----|--------|
| W | Pan camera north |
| S | Pan camera south |
| A | Pan camera west |
| D | Pan camera east |

## Time

| Key | Action |
|-----|--------|
| Space | Pause or resume the world |
| 1 | Normal speed: a day is 5 minutes |
| 2 | Twice as fast: a day is 2.5 minutes |
| 3 | Four times as fast: a day is 75 seconds |
| 4 | Twelve times as fast: a day is 25 seconds |

A faster speed runs the whole world faster: the clock, your people, the
ship, every world you have people on and a journey under way. Your people
get the same done in a day at every speed; a day just passes sooner. Above
normal speed the marker by the message log shows it (SPEED x12). The speed
carries over to the Star Map. Each person keeps a day of work, free time and
six hours of sleep; a planet's own daylight keeps its own hours.

## Z-Levels

| Key | Action |
|-----|--------|
| Q | Move up one Z-level |
| E | Move down one Z-level |

## Map

| Key / Input | Action |
|-------------|--------|
| M | Toggle the full-screen minimap modal |
| ESC (modal open) | Close the minimap modal |
| ← / → (modal open) | Browse to the previous / next Z-level |
| Drag (modal open) | Pan the map viewport |
| Double-click tile (modal open) | Move the camera to that tile and close the modal |

A smaller **minimap widget** is always visible in the top-right corner of the screen. It shows the current Z-level centered on the camera view. Click it to open the full minimap modal.

Entity dots on the minimap use the following color coding:

| Color | Entity type |
|-------|-------------|
| Green | Colonist |
| Red | Hostile creature |
| Yellow | Other entity |

## Expedition / Star Map

| Input | Action |
|-------|--------|
| O | Open the **Dashboard** — star map, crew, inventory, quests, encyclopedia (parks the current location; nothing is lost) |
| Dashboard button | Same as O — top-right of the screen, just left of Follow |
| B | Beam the selected colonist up to the ship roster (must be open to the sky; not on a colony the ship is not over) |
| Tab | Cycle the ship and each world you have colonists on (see [Commanding your colonies from afar](star_map.md#commanding-your-colonies-from-afar)) |

On the Dashboard's **Star Map** tab: select a location and **Travel Here** to move the ship there
(spends fuel), **Beam Down >** / **< Beam Up** to move the selected colonist
between the ship and the loaded location, **Resume / Land** (or `Esc`) to enter
the location and play, and **Save Expedition** to save. See
[The Ship & the Star Map](star_map.md).

## Default Mode

When no order is selected the cursor is in Default mode.

| Input | Action |
|-------|--------|
| Left click entity | Select / open detail panel |
| Left click tile with pending task | Escalate task (higher priority) |
| Right click tile with pending task | Cancel and remove the task |

## Orders (Dig, Build, Mine, etc.)

Select an order from the Build menu. The active order is shown in the tooltip near the top of the screen beside the sidebar, and beside the cursor on the map: its name ("Mine", "Build: Bed", "Cancel"), its icon where it has one, and the tile under the cursor outlined in its colour. Building shows the structure where it will stand, red where it cannot be placed.

<!-- DRAFT: task colours (docs/developer/task_looks.md). -->
Queued tasks are marked on the map in the colour of their kind, with a small icon for the exact task: blue for construction, orange for digging and mining, green for gathering and farming, yellow for hauling, red for combat, white for personal tasks (sleep, treatment, moving), violet for making and repair (patching, crafting, research). A drag box takes the order's colour. Hover over a marked tile to see its task named ("Task: Mine") above what it still needs.

| Input | Action |
|-------|--------|
| Left click | Perform the order at that tile |
| Left click + drag | Paint the order across multiple tiles (Build / Dig) |
| Right click | Cancel the active order and return to Default mode |

### Forage and Mine

<!-- DRAFT: materials stages 1 and 2. -->
Orders → **Forage** gathers wild plants (trees give wood, fruit trees
fruit, alien flora fibre, lichen blooms resin): drag a box, or click a plant in the default mode. Labourers do
it. Orders → **Mine** takes ore, crystal and rocks and leaves plants
alone; Miners do it. See [Materials and Foraging](materials.md).

### Patch

<!-- DRAFT: hull breach stage 1 (hull_breach_plan.md). -->
Orders → **Patch** closes hull breaches, tiles of the ship open to space:
click one, or drag over several. Each tile costs 2 metal and is
floor again when patched. A Labourer does it: in the whole enviro outfit
as they are, or, without it (the crew wake in uniform), in a space suit
they take from a suit rack by themselves and hang back after.
Hover over a waiting Patch to see why it waits (no suit free, no rack,
nobody to do it). See [Colonists → Space suits](colonists.md#space-suits).

<!-- DRAFT: dismantling plan, stage 1. -->
Orders → **Take apart** takes one of your fixtures apart: click it, or drag
over several (walls and floors are never picked). Hover first to see what it
would give, or why it cannot be taken apart. A Labourer does it, and some of
what it cost lands on its tile. See [Buildings → Taking apart](buildings.md#taking-apart).

### Store order

Orders → **Store** is a two-click order for placing a specific loose item into a specific container:

1. Left click an item on the ground to pick it.
2. Left click a storage container that accepts it.

A colonist will retrieve the item and deliver it to that exact container. The mode resets after each pair of clicks so you can keep issuing Store orders. Right click cancels back to Default. See [Storage & Materials](storage.md#store) for tag-acceptance rules.

### Relocate (from the Storage Inspector)

Relocate isn't in the Orders menu — it's launched from the **Storage Inspector** of a site container. Select a material, enter an amount, click **Relocate**, then click a destination — another container that accepts the material, or any walkable tile (the worker drops it on the ground). See [Storage & Materials → Relocate](storage.md#relocate).

## Rogue Mode

You can take direct control of a single colonist. Open a colonist's detail
panel and click **[ Take Control (Rogue) ]**, or click **→ Take Control** next
to a colonist in the Population (Pop) sidebar tab.

While controlling a colonist:

- The colonist stops pulling tasks and obeys your input directly.
- The camera follows the controlled colonist automatically.
- The left sidebar is hidden, and an **Exit Control Mode (X)** button appears.
- The game becomes **turn-based**: the world only advances when you act, and
  each of your actions advances it by one of the colonist's turns (faster
  entities still get proportionally more turns).

| Input | Action |
|-------|--------|
| W / A / S / D | Move one tile. Bump a hostile to attack it; bump rock/ore to dig or mine it |
| Q | Go up stairs (only while standing on a staircase) |
| E | Go down stairs (only while standing on a staircase) |
| P | Pick up an item on the current tile |
| Left click tile | Fire an equipped ranged weapon at that tile |
| X / Exit Control Mode button | Leave Rogue mode; the colonist resumes normal work |

Moving into a friendly colonist swaps places with them, so you are never
blocked in by your own settlers. If the controlled colonist dies, Rogue mode
ends automatically.

## Pause Menu

Press **Escape** when no modal is open to bring up the pause menu.

| Option | What it does |
|--------|-------------|
| Save | Save the whole expedition (freezes the current location, then writes the campaign) |
| Load | Load a saved expedition: it opens where you last were when you saved, aboard the ship or on a planet |
| New Game | Return to the title screen |
| Quit | Exit the application |

You can also save from the Star Map via **Save Expedition**.
