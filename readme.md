# Landing Party
<!-- DRAFT: the premise paragraph below is a placeholder for the owner. -->
Humans came to this galaxy from another, by a crossing so imperfect that
arrivals are scattered across centuries. Your expedition is the newest to
arrive, in a galaxy in decline where others are already here. There is no
fixed ending: survive, and thrive if you can; the run ends when your people
are gone.

You are a damaged ship's AI.  Lead a group of alien colonist "blanks" aboard a space life-raft.  Blanks are backup bodies for your usual inhabitants, however, due to damage the bioprinter is unable to restore their personalities from backup. 
Every expedition begins adrift at the Wreck Site, an empty point in space with
nothing to land on, so the first act is choosing a destination. From the **Star Map**
you choose where to make planetfall, spend **fuel** to travel between planets,
moons, asteroid fields and stations, and beam a landing party down to gather
resources, build, and refine more fuel to keep exploring. Locations you
establish are paused when you leave and resumed exactly as you left them.

On the ground it is an indirect-control RTS: each colonist has its own needs
that must be met for them to carry out the tasks that build the settlement.
Hostiles and hazards probe your colony; keep your people alive and supplied.

See the [Player Guide](docs/player/README.md) (start with
[The Ship & the Star Map](docs/player/star_map.md)) and the
[Developer Guide](docs/developer/README.md)
([Campaign & Overworld](docs/developer/campaign.md)).


## Setup
This project used ebiten and installation instructions can be found here: https://ebiten.org/documents/install.html

If you are on Ubuntu chances are all you need is:

`sudo apt install libc6-dev libglu1-mesa-dev libgl1-mesa-dev libxcursor-dev libxi-dev libxinerama-dev libxrandr-dev libxxf86vm-dev libasound2-dev pkg-config`


Go modules fetch the Go dependencies automatically the first time you build or run — no separate step is needed. To pre-fetch them: `go mod download`.

## Running/Building
`make run`

`make build`

To experiment with location generation, run the Planet Generator tool: `make run-planet-generator`. See [World Generation](docs/developer/world_generation.md#planet-generator).

To test with a local copy of the mlge library add this to the mod file.  It assumes that game_engine was cloned in the same parent directory as this repo. 

`replace github.com/mechanical-lich/mlge => ../mlge`


## Controls
- **WASD**: Move camera
- **Q/E**: Up/Down Z Level
- **Scroll Wheel/Pinch**: Zoom in/out
- **M**: Minimap hotkey
- **O** / Dashboard button: Open the Dashboard (star map, crew, inventory, quests, encyclopedia)
- **B**: Beam the selected colonist up to the ship
- **Space**: Pause and resume the world
- **1 / 2 / 3 / 4**: Game speed: normal, x2, x4, x12 (a day is 5 minutes at normal speed)
- **Esc**: Open pause menu

See [docs/player/controls.md](docs/player/controls.md) for the full reference.

**Default mode**
- **Left Click**: Select entity / escalate task at tile
- **Right Click**: Cancel task at tile

**With an order selected (Dig, Build, etc.)**
- **Left Click**: Perform the order (drag to paint area)
- **Right Click**: Cancel order, return to Default


## Credits

- [Oryx Design](https://www.oryxdesignlab.com/home)
- [Lotovik's autotiling template](https://lotovik.itch.io/tile47-autotiling)
- [Kenney](https://kenney.nl/)
- [Alexandr Zhelanov](https://soundcloud.com/alexandr-zhelanov) [OpenGameArt](https://opengameart.org/content/undead-cyborg)
- [maxstack](https://opengameart.org/content/nebula)
- bart [creepy scifi synth](https://opengameart.org/content/creepy-sci-fi-synth-loop) [alien ruins](https://opengameart.org/content/alien-ruins)
- [yd](https://opengameart.org/content/another-space-background-track)