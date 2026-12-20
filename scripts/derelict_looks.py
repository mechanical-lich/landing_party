#!/usr/bin/env python3
"""Writes the derelict looks' data (derelicts_corruption_plan.md, stage 1):
the hull and station tile definitions, the style doors and the growths, from
the drawn sheets recorded in content_variety_plan.md ("More variety, drawn
ahead"). Run from the repository root; it overwrites

  data/tiledefinitions/zzzz_derelicts.json
  data/blueprints/structures/derelicts.json

Every label and description is a DRAFT for the owner."""
import json

SHIPS = ["standard", "liner", "warship", "freighter", "science", "builder", "scrap"]
SHIP_LABEL = {"standard": "Standard", "liner": "Liner", "warship": "Warship",
              "freighter": "Freighter", "science": "Science", "builder": "Pale",
              "scrap": "Scrap"}
SHELLS = ["industrial", "research", "bastion", "habitat"]
SHELL_LABEL = {"industrial": "Industrial", "research": "Research",
               "bastion": "Bastion", "habitat": "Habitat"}
# Suffix of each state's label: ships 0..3 (clean, then corruption);
# stations 0..6 (clean, decay 1..3, corruption 1..3).
CORRUPT = ["", ", violet growth", ", overgrown", ", buried in growth"]
DECAY = ["", ", stained", ", corroded", ", decayed"]
SHIP_STATES = CORRUPT
STATION_STATES = DECAY + CORRUPT[1:]
STATE_WORD = ["clean", "creeping", "spreading", "consuming"]
STATION_WORD = ["clean", "stained", "failing", "derelict", "creeping", "spreading", "consuming"]

# Walls and floors of every style join each other and the hull's own wall
# (mixId), so a wall's shape is drawn as it always was whatever its look.
HULL_MIX = 2


def wall(name, label, res, row_y, word):
    return {"name": name, "label": label, "base": "hull_wall", "solid": True,
            "autoTile": 2, "mixId": HULL_MIX, "material": "metal",
            "description": f"DRAFT. A hull wall, {word} (derelicts_corruption_plan.md, stage 1). {res} row y = {row_y}.",
            "variants": [{"variant": m, "spriteX": m * 32, "spriteY": row_y} for m in range(16)],
            "resource": res}


def floor(name, label, res, x0, y, word, block):
    """Nine variants, so no one mark repeats often: 0 to 2 at (x0, y) and the two right of it, 3 to 5 and 6 to 8 the
    same three columns one and two blocks of rows down (block: the sheet's styles times 32)."""
    return {"name": name, "label": label, "base": "hull_floor", "layer": "floor",
            "description": f"DRAFT. A hull floor, {word} (derelicts_corruption_plan.md, stage 1). Nine variants: {res} ({x0}, {y}) and the two right of it, and the same three {block} and {block * 2} down.",
            "variants": [{"variant": v, "spriteX": x0 + (v % 3) * 32, "spriteY": y + (v // 3) * block} for v in range(9)],
            "resource": res}


def door(name, label, res, x, y, word):
    return {"Appearance": {"R": 255, "G": 255, "B": 255, "Resource": res, "SpriteX": x, "SpriteY": y},
            "Description": {"Name": label, "Faction": "",
                            "LongDescription": f"DRAFT. A door of the same make, {word} (derelicts_corruption_plan.md, stage 1)."},
            "Door": {"ClosedSpriteX": x, "ClosedSpriteY": y, "OpenedSpriteX": x + 32, "OpenedSpriteY": y,
                     "OwnedBy": "", "AllowedFactions": []},
            "Solid": {}}


GROWTHS = [
    ("pustules", "Pustules", "A cluster of swollen violet blisters on the deck."),
    ("tendril", "Tendril", "A violet tendril lying across the deck, thick as an arm."),
    ("eye_stalk", "Stalk", "A stalk of the growth ending in something like an eye."),
    ("flesh_mound", "Mound", "A soft mound of the growth, veined and warm-looking."),
    ("maw", "Maw", "An opening in the growth, ringed with something like teeth."),
    ("spore_sac", "Spore sac", "A taut sac of the growth, dusted with fine powder."),
    ("vein_node", "Vein knot", "A knot where the growth's veins meet, thicker than the rest."),
    ("taken_console", "Overgrown console", "A console the growth has grown into and over."),
]


def main():
    tiles, bps = [], {}
    for s, style in enumerate(SHIPS):
        for t in range(4):
            lab = SHIP_LABEL[style]
            tiles.append(wall(f"ship_{style}_wall_{t}", f"{lab} hull wall{SHIP_STATES[t]}", "tiles_ships",
                              (s * 4 + t) * 32, f"{style} make, {STATE_WORD[t]}"))
            tiles.append(floor(f"ship_{style}_floor_{t}", f"{lab} deck{SHIP_STATES[t]}", "tiles_ship_floors",
                               t * 96, s * 32, f"{style} make, {STATE_WORD[t]}", len(SHIPS) * 32))
            bps[f"ship_{style}_door_{t}"] = door(f"ship_{style}_door_{t}", f"{lab} door{SHIP_STATES[t]}", "ship_doors",
                                                 t * 64, s * 32, f"{style} make, {STATE_WORD[t]}")
    for s, shell in enumerate(SHELLS):
        for t in range(7):
            lab = SHELL_LABEL[shell]
            tiles.append(wall(f"station_{shell}_wall_{t}", f"{lab} station wall{STATION_STATES[t]}", "tiles_stations",
                              (s * 7 + t) * 32, f"{shell} shell, {STATION_WORD[t]}"))
            tiles.append(floor(f"station_{shell}_floor_{t}", f"{lab} station floor{STATION_STATES[t]}",
                               "tiles_station_floors", t * 96, s * 32, f"{shell} shell, {STATION_WORD[t]}", len(SHELLS) * 32))
            bps[f"station_{shell}_door_{t}"] = door(f"station_{shell}_door_{t}", f"{lab} station door{STATION_STATES[t]}",
                                                    "station_doors", t * 64, s * 32, f"{shell} shell, {STATION_WORD[t]}")
    for i, (gid, name, text) in enumerate(GROWTHS):
        bps[f"growth_{gid}"] = {
            "Appearance": {"R": 255, "G": 255, "B": 255, "Resource": "corruption_props", "SpriteX": i * 32, "SpriteY": 0},
            "Description": {"Name": name, "Faction": "",
                            "LongDescription": f"DRAFT. {text} It does nothing yet (derelicts_corruption_plan.md, stage 1)."},
            "Inanimate": {}}
    with open("data/tiledefinitions/zzzz_derelicts.json", "w") as f:
        json.dump(tiles, f, indent=1)
        f.write("\n")
    with open("data/blueprints/structures/derelicts.json", "w") as f:
        json.dump(bps, f, indent=1)
        f.write("\n")


if __name__ == "__main__":
    main()
