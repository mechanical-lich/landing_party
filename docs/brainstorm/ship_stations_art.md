# Ship stations: art catalogue

Status (corrected 2026-12-23): drawn 2026-12-01 ahead of any plan, and wired
since. The stations and their dark, derelict and corrupt looks are
registered in `data/assets.json` and are blueprints
(`data/blueprints/structures/ship_stations.json`), by
`ship_stations_plan.md` stage 1. Of the ship jobs whose icons are listed
here, Pilot, Navigator, Sensors, Engineer, Life support and Gunner exist
(`data/lives.json`). Not wired: the shuttle, the hull on the slip and
the open cell door. This page records where each sprite is. Generator (local, not in the repo):
`scripts/art/ship_stations.py`.

The owner's intent (2026-12-01): parts of the ship that crew jobs are
done at.

## Stations

`assets/structures/ship_stations.png` (256x512), 32x32 sprites in the
colony's style, colour baked in. Sprite at column c of a row is at
SpriteX = c * 32.

| SpriteY | Department | c = 0 | 1 | 2 | 3 | 4 | 5 | 6 | 7 |
|---|---|---|---|---|---|---|---|---|---|
| 0 | bridge | helm | captain's chair | navigation table | comms console | sensor console | tactical console | flight engineer's console | viewscreen |
| 32 | computing, transport | computer terminal | mainframe core | databank core | server rack | AI core | teleporter pad | teleporter console | cargo beam console |
| 64 | cryo, sick bay | cryo console | coolant tank | revival bed | diagnostic arch | surgery table | specimen analyzer | quarantine tube | pharmacy cabinet |
| 96 | engineering, ops | power board | life support unit | water reclaimer | damage control locker | airlock console | security console | duty roster | armoury locker |
| 128 | science bay | microscope bench | sample fridge | holo globe | containment field | telescope | centrifuge | fume hood | probe rack |
| 160 | shuttle bay | fuel cart | tool cart | cargo loader | bay control | suit rack | landing light | pad marking (flat, no outline) | launch rail |
| 192 | living | bunk | footlocker | mess table | galley unit | rec table | wash unit | brig field | view port |
| 224 | engine room | engine console | plasma conduit | coolant pump | fuel injector | thruster | capacitor bank | turbine | engineer's bench |
| 256 | hydroponics bay | grow rack | nutrient tank | hydro console | seed vault | vine tower | mushroom rack | composter | pollinator dock |
| 288 | cargo hold | shipping container | barrel pallet | netted load | manifest terminal | cargo lift | gantry crane | storage shelves | weigh station |
| 320 | armoury | gun rack | ammo crates | armour stand | weapons bench | target dummy | explosives safe | charging rack | issue window |
| 352 | brig | cell door | cell cot | restraint chair | guard desk | cell control | evidence locker | cell fixture | interview table |
| 384 | crew quarters | crew bed | personal desk | clothes locker | keepsake shelf | privacy curtain | lounge chair | photo board | captain's bed |
| 416 | mess hall | serving counter | long table | bench seat | drinks dispenser | tray return | pantry shelves | ship's range | brew station |
| 448 | rec room | arcade cabinet | pool table | card table | treadmill | weights bench | music player | bookshelf | media couch |
| 480 | gunnery, yard (added 2026-12-04) | autocannon | beam lance | torpedo tube | munitions rack | magazine | shipyard console | welding arm | cell door (open) |

Already in the game or drawn elsewhere, on `colony_structures.png`: the
stasis pod, the transit shield, the FTL drive, the reactor, the
infirmary bed, the research lab, the teleporter (the colony's own, at
(32, 32)) and the station console.

The mess hall's tables and benches and the whole rec room row are where
people eat and spend free time (`colonist_lives_plan.md`: meals at a
table, free time at places), not where a job is done.

The crew quarters row is furniture, not places of work: beds and personal
things for colonist lives (sleep, free time, keepsakes). The cell door
is closed at (0, 352) and open at (224, 480); the brig field on the living
row is the open-fronted kind.

## Other looks of the same sprites

Same size and layout, so a station keeps its SpriteX and SpriteY and
swaps texture:

- `ship_stations_dark.png`: unpowered, every light out. For the damaged
  opening and auxiliary power (`expedition_setup_plan.md`).
- `ship_stations_derelict.png`: decayed.
- `ship_stations_corrupt.png`: the growth in it.

## Added for the plans of 2026-12-02 to 12-04

Drawn 2026-12-04; generators (local) `scripts/art/ship_combat.py` and
`scripts/art/space_suit.py`. None of it is wired.

> **Note, 2026-12-23:** most of it is wired now: the guns, munitions stores
> and shipyard pieces as stations; the munitions and space suit items; the
> worn space suit (in `data/colonist_layers.json` as `space_suit`); and part
> of `ship_damage.png`, by ship combat. The hull on the slip and the open
> cell door are not: the cell door is one solid fixture with no open state.

- **Row y = 480 above** (`ship_combat_plan.md`, `multiple_ships_plan.md`):
  three ship guns as fixtures, two munitions stores, two shipyard pieces
  and the open cell door. All eight have the dark, derelict and corrupt
  looks. A draft of what each gun is good against, for the owner: the
  autocannon against a hull, the beam lance against systems, the torpedo
  tube against armour.
- **A hull on the slip:** `assets/structures/shipyard.png` (192x64), three
  64x64 sprites (two tiles by two) for a ship being built: keel (0, 0),
  framed (64, 0), plated (128, 0).
- **Damage and fire:** `assets/structures/ship_damage.png` (256x64), 32x32.

  | SpriteY | c = 0 | 1 | 2 | 3 | 4 | 5 | 6 | 7 |
  |---|---|---|---|---|---|---|---|---|
  | 0 (flat, no outline, to lie over a floor) | scorch | scorch, small | cracked plating | cracked plating | hit, glowing | hit, cold | sparks 1 | sparks 2 |
  | 32 | small fire 1 | small fire 2 | small fire 3 | large fire 1 | large fire 2 | large fire 3 | smoke 1 | smoke 2 |

- **Fight panel icons:** 16x16 on `assets/interface/icons.png`, row
  y = 80 from x = 32: hull, guns, engines, sensors, armour, munitions,
  breach, fire.
- **Items:** 16x16 on `assets/items/items.png`: space suit (176, 128),
  munitions (192, 128).
- **The space suit, worn** (`hull_breach_plan.md`): column 17 of
  `Armor_Head`, `Armor_Torso`, `Armor_Legs` and `Armor_Feet` in all four
  builds (the sheets are now 576 wide). The four pieces together are the
  one suit; the helmet is a pixel larger than the head and covers hair.
  The column is not in `data/colonist_layers.json`.

Not drawn: an automated version of any station (the plan has not said
which stations get one), and the fight panel itself.

## The shuttle

`assets/structures/shuttle.png` (128x64): one 64x64 sprite (two tiles by
two), lit at (0, 0) and powered down at (64, 0). `Appearance` takes
`SpriteWidth` and `SpriteHeight`; how a 64x64 structure is anchored and
blocks tiles has not been tried.

## Job icons

16x16 on `assets/interface/icons.png`:

- Row y = 64, x = 16 * its place: pilot, captain, navigator, comms,
  sensors, gunner, systems, transporter, cryo tech, engineer, life
  support, security, quartermaster, surgeon, scientist, shuttle pilot.
- Row y = 80: deckhand (0), steward (16).

## A draft of which job works where

For the plan to accept or change; nothing depends on it.

| Job | Stations |
|---|---|
| Pilot | helm, flight engineer's console |
| Captain | captain's chair, viewscreen, duty roster |
| Navigator | navigation table |
| Comms | comms console |
| Sensors | sensor console, probe rack |
| Gunner | tactical console |
| Systems | computer terminal, mainframe core, databank core, server rack, AI core |
| Transporter | teleporter pad and console, cargo beam console |
| Cryo tech | cryo console, coolant tank, revival bed |
| Surgeon, Medic | diagnostic arch, surgery table, pharmacy cabinet, quarantine tube |
| Scientist | microscope bench, sample fridge, centrifuge, fume hood, holo globe, containment field, telescope, specimen analyzer |
| Engineer | engine console, plasma conduit, coolant pump, fuel injector, thruster, capacitor bank, turbine, engineer's bench, power board, damage control locker, FTL drive, reactor |
| Life support | life support unit, water reclaimer |
| Security, Armourer | security console, brig field, airlock console; the brig row (guard desk, cell control, cell door, evidence locker, interview table); gun rack, ammo crates, armour stand, weapons bench, target dummy, explosives safe, charging rack, issue window, armoury locker |
| Shuttle pilot, Deckhand | shuttle, bay control, fuel cart, tool cart, cargo loader, launch rail |
| Quartermaster, Deckhand | manifest terminal, cargo lift, gantry crane, weigh station, storage shelves, shipping container, barrel pallet, netted load |
| Cook, Steward | ship's range, serving counter, pantry shelves, tray return, brew station, drinks dispenser, galley unit |
| Farmer | grow rack, nutrient tank, hydro console, seed vault, vine tower, mushroom rack, composter, pollinator dock; the grow tray and algae vat already drawn |
