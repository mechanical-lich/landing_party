#!/usr/bin/env python3
"""Scale the pixel numbers in data/ JSON from one cell size to another.

Companion to cmd/resample-sheets: after the sheets are scaled by to/from, the
sprite coordinates that index them must be scaled too. Only the numbers change;
each file keeps its own formatting. It does not know whether a file was already
scaled, so run it once, on 24px data (for instance after merging 24px data in):

    python3 scripts/scale_sprite_data.py --from 24 --to 32 data
    python3 scripts/scale_sprite_data.py --dry-run data   # list what would change

What it scales (key names compared case-insensitively):
  - SpriteX/SpriteY, Closed/OpenedSpriteX/Y, BlockOriginX/Y, ProjectileX/Y,
    SpriteOffsetX/Y, SpriteWidth/SpriteHeight, sprite_dx/sprite_dy: by to/from,
    except in an object whose Resource (its own or an enclosing object's) is an
    item sheet (16px icons, unscaled).
  - SpriteSize, CellSize, tileSizeW/H, spriteSizeW/H: only when equal to
    `from` (SpriteSize 16 is an item icon and stays).
It refuses a value that does not scale to a whole number, and warns about a
scaled coordinate that is not on the `from` grid.
"""
import argparse
import os
import sys

SCALED = {
    "spritex", "spritey", "closedspritex", "closedspritey",
    "openedspritex", "openedspritey", "blockoriginx", "blockoriginy",
    "projectilex", "projectiley", "spriteoffsetx", "spriteoffsety",
    "spritewidth", "spriteheight", "sprite_dx", "sprite_dy",
}
SIZES = {"spritesize", "cellsize", "tilesizew", "tilesizeh", "spritesizew", "spritesizeh"}
UNSCALED_SHEETS = {"scifi_items", "fantasy_items", "emotes"}


class Obj:
    def __init__(self, parent):
        self.parent = parent
        self.strings = {}  # lowercased key -> string value
        self.numbers = []  # (key, start, end, text)


def scan(text):
    """Yield every object with its string fields and numeric field positions."""
    objs = []
    i, n = 0, len(text)
    stack = []  # Obj or None (array)
    key = None
    expect_key = False

    def skip_ws(i):
        while i < n and text[i] in " \t\r\n":
            i += 1
        return i

    def read_string(i):
        j = i + 1
        out = []
        while text[j] != '"':
            if text[j] == "\\":
                out.append(text[j:j + 2])
                j += 2
            else:
                out.append(text[j])
                j += 1
        return "".join(out), j + 1

    while True:
        i = skip_ws(i)
        if i >= n:
            break
        c = text[i]
        top = stack[-1] if stack else None
        if c == "{":
            o = Obj(next((x for x in reversed(stack) if x is not None), None))
            objs.append(o)
            stack.append(o)
            expect_key = True
            i += 1
        elif c == "[":
            stack.append(None)
            expect_key = False
            i += 1
        elif c in "}]":
            stack.pop()
            i += 1
        elif c == ",":
            expect_key = isinstance(top, Obj)
            i += 1
        elif c == ":":
            expect_key = False
            i += 1
        elif c == '"':
            s, i = read_string(i)
            if expect_key:
                key = s
            elif isinstance(top, Obj) and key is not None:
                top.strings[key.lower()] = s
        else:
            j = i
            while j < n and text[j] not in ",}] \t\r\n":
                j += 1
            tok = text[i:j]
            if isinstance(top, Obj) and key is not None and tok not in ("true", "false", "null"):
                top.numbers.append((key, i, j, tok))
            i = j
    return objs


def sheet_of(o):
    """The Resource of the object or its nearest enclosing object (a tile
    variant's sheet is named on its tile definition)."""
    while o is not None:
        if "resource" in o.strings:
            return o.strings["resource"]
        o = o.parent
    return ""


def plan(text, frm, to, path):
    edits, warnings = [], []
    for o in scan(text):
        res = sheet_of(o)
        for key, start, end, tok in o.numbers:
            k = key.lower()
            try:
                v = int(tok)
            except ValueError:
                continue
            if k in SIZES:
                if v == frm:
                    edits.append((start, end, str(to), key, v))
                continue
            if k not in SCALED or res in UNSCALED_SHEETS:
                continue
            if (v * to) % frm:
                raise SystemExit(f"{path}: {key}={v} does not scale to a whole pixel")
            if v % frm:
                warnings.append(f"{path}: {key}={v} is off the {frm}px grid (resource {res or '?'})")
            edits.append((start, end, str(v * to // frm), key, v))
    return edits, warnings


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--from", dest="frm", type=int, default=24)
    ap.add_argument("--to", type=int, default=32)
    ap.add_argument("--dry-run", action="store_true")
    ap.add_argument("paths", nargs="+")
    a = ap.parse_args()
    files = []
    for p in a.paths:
        if os.path.isdir(p):
            for root, _, names in os.walk(p):
                files += [os.path.join(root, f) for f in names if f.endswith(".json")]
        else:
            files.append(p)
    total = 0
    for path in sorted(files):
        with open(path) as f:
            text = f.read()
        edits, warnings = plan(text, a.frm, a.to, path)
        for w in warnings:
            print("warning:", w, file=sys.stderr)
        if not edits:
            continue
        total += len(edits)
        print(f"{path}: {len(edits)} values")
        if a.dry_run:
            continue
        for start, end, new, _, _ in sorted(edits, reverse=True):
            text = text[:start] + new + text[end:]
        with open(path, "w") as f:
            f.write(text)
    print(f"{total} values {'would change' if a.dry_run else 'changed'}")


if __name__ == "__main__":
    main()
