# Colonist Layers

Colonists are drawn from stacked pieces: a body, hair, clothes, armour and a
weapon, each from a sheet of its own. The renderer is `internal/paperdoll`;
`data/colonist_layers.json` says where each piece is.

## Cells and the tile

A cell is 32 wide and 48 tall (`CellW`, `CellH`). A tile is 32x32, so a
person stands on their tile with their bottom 32 rows on it and their head
rising 16 pixels into the tile above. The world view draws any sprite taller
than it is wide this way (`drawEntity` in `internal/world/drawing.go`):
the tile's width, standing on the tile. Entities are drawn after all the
tiles, column by column from the top, so a head covers whatever stands on
the tile above it. Selection and clicks stay on the tile the person stands
on. Emotes sit above the head.

## Builds and sheets

There is a set of sheets for each build, `assets/entities/mid/` and
`assets/entities/slim/`. Each sheet is one row of cells:

| Sheet | Pieces |
|---|---|
| `Body.png` | bare bodies by skin tone, face included |
| `Hair.png` | hair styles |
| `Headwear.png` | hats, worn under no helmet |
| `Shirt.png`, `Pants.png`, `Shoes.png` | clothes |
| `Armor_Head.png`, `Armor_Torso.png`, `Armor_Legs.png`, `Armor_Feet.png` | armour, one set per column across all four |
| `Back.png`, `BackFront.png` | capes and packs: the part behind the body, and the part over the torso (a clasp, straps) |
| `Weapons.png` | weapons, drawn in the hands of the body's pose |

The same name is the same column in every build: a build's sheets are the
same pieces drawn to fit that body. Each sheet is a texture in
`data/assets.json` (`people_<build>_<sheet>`), and the manifest's `Builds`
names them.

Pieces are drawn in place on the full cell, so stacking needs no offsets,
and nothing is recoloured: a skin tone is its own body, and sleeves come
with the shirt or armour.

## Drawing order

The back piece behind everything, then body, shoes, pants, shirt, hair,
hat, then armour feet, legs and torso, the back piece's front, armour head,
and the weapon last. Armour goes over the clothes, so
a set with no piece for a slot (the grey field harness has no greaves) shows
the clothes there. Head armour hides the hair and hat; a hat with
`HidesHair` (a helmet) hides the hair.

The second walk frame is not stored: it is the first with everything above
the bottom two rows moved down a pixel (`paperdoll.Bounce`).

## The manifest

Every table maps a name to its column:

- `Bodies`, `Hair`, `Shirts`, `Pants`, `Shoes`, `Weapons`: name to column.
- `Hats`: name to `{"Col": n, "HidesHair": true}`.
- `Armour`: armour tag to column. An armour item shows as the first of its
  `Armor.Tags` that is in this table, on its own slot's sheet.
- `Weapons` are keyed by item blueprint name; an item with no entry of its
  own shows by its weapon `Display` if that is a key.
- `Outfits`: the hat, shirt, pants and shoes worn where no armour covers.
- `Backs`: back item tag to column, on both `Back.png` and `BackFront.png`.
  A back item shows as the first of its tags in this table.

The capes and packs are placeholder art drawn by `go run ./cmd/back-art`,
which fits them to each build's body and shirt sheets. It will not write
over the sheets without `-force`, so hand-drawn replacements are safe.

## Who is drawn this way

An entity whose `EquipmentAppearance` has `"Layers": true`. Its `Build`,
`Body`, `Hair` and `Outfit` are names from the manifest, or `"*"` to roll
one when the entity is made (`RollLook`, called from the factory beside the
name roll). The colonist blueprint rolls the build, body and hair and wears
the `uniform` outfit. The rolled names are on the component, so they are
saved with the colonist.

## Adding a piece

Draw it in its column on the sheet for each build, add its name to the
table, and check it in the viewer:

```bash
go run ./cmd/doll-viewer
```

The viewer reloads when a sheet or the manifest changes. For one frame
without the window:

```bash
go run ./cmd/doll-viewer -shot out.png -look build=slim,body=dark,armour=marine,weapon=rifle
```

`internal/paperdoll` tests check that every named piece is drawn in every
build, that every armour item and hand weapon has a piece, and that the
colonist blueprint names pieces that exist.
