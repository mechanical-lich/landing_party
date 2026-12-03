# Ship stations: art catalogue

Status: art only, drawn 2026-12-01 ahead of any plan. Nothing here is in
`data/assets.json`, a blueprint or the job list. It records where each
sprite is so a plan and a wiring thread can use them. Generator (local,
not in the repo): `scripts/art/ship_stations.py`.

The owner's intent (2026-12-01): parts of the ship that crew jobs are
done at.

## Stations

`assets/structures/ship_stations.png` (256x480), 32x32 sprites in the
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

Already in the game or drawn elsewhere, on `colony_structures.png`: the
stasis pod, the transit shield, the FTL drive, the reactor, the
infirmary bed, the research lab, the teleporter (the colony's own, at
(32, 32)) and the station console.

The mess hall's tables and benches and the whole rec room row are where
people eat and spend free time (`colonist_lives_plan.md`: meals at a
table, free time at places), not where a job is done.

The crew quarters row is furniture, not places of work: beds and personal
things for colonist lives (sleep, free time, keepsakes). The cell door is
drawn closed only; the brig field on the living row is the open-fronted
kind.

## Other looks of the same sprites

Same size and layout, so a station keeps its SpriteX and SpriteY and
swaps texture:

- `ship_stations_dark.png`: unpowered, every light out. For the damaged
  opening and auxiliary power (`expedition_setup_plan.md`).
- `ship_stations_derelict.png`: decayed.
- `ship_stations_corrupt.png`: the growth in it.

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
