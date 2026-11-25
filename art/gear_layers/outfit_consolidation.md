# Outfit consolidation (applied)

The outfit sheet no longer has a row per character. Each column of
`assets/entities/colonist_outfits.png` is a list of its own: torsos, legs,
feet, backs, resting arms and clasps. `data/colonist_layers.json` names the
pieces (`Torsos`, `Legs`, `Feet`, `Backs`) and the characters they make up
(`Presets`).

Pieces now: 52 torsos, 52 legs, 36 feet, 31 backs, 70 presets (from 79 rows).

## Where each old outfit went

| Old outfit | Preset now | Torso | Legs | Feet | Back |
|---|---|---|---|---|---|
| scout | scout | scout | scout | scout | – |
| marine | marine | marine | marine | marine | – |
| tactical | tactical | tactical | tactical | tactical | – |
| stealth | stealth | stealth | stealth | stealth | – |
| enviro | enviro | enviro | enviro | enviro | – |
| heat_resistant | heat_resistant | heat_resistant | heat_resistant | heat_resistant | – |
| heavy | heavy | heavy | heavy | heavy | – |
| super_heavy | super_heavy | super_heavy | super_heavy | super_heavy | – |
| radiation | radiation | radiation | radiation | radiation | – |
| super_radiation | super_radiation | super_radiation | super_radiation | super_radiation | – |
| trooper | trooper | trooper | trooper | trooper | – |
| bandit | bandit | brown tunic | brown trousers | dark shoes | brown cape |
| hood | hood | brown tunic | brown trousers | dark shoes | – |
| peasant | peasant | brown tunic | brown trousers | dark shoes | green cape |
| maiden | maiden | red tunic | red skirt | dark shoes | brown cape |
| hat | hat | brown tunic | dark leggings | grey slippers | grey cape |
| guard | guard | red guard tabard | red-stripe breeches | steel greaves | red cape |
| viking | viking | fur harness | brown breeches | fur boots | fur cape |
| ranger | ranger | brown tunic | dark leggings | grey slippers | – |
| mage red | mage red | brown tunic | dark robe skirt | gold robe toe | – |
| cleric | cleric | white robe top | white robe skirt | red robe toe | white cape |
| shaman | shaman | shaman wrap | shaman kilt | brown fur wraps | – |
| monk | monk | blue sash habit top | blue-sash habit skirt | brown boots | grey travel cloak |
| ranger teal | ranger teal | brown tunic | dark leggings | grey slippers | – |
| mage lilac | mage lilac | brown tunic | dark robe skirt | gold robe toe | – |
| witch | witch | plum robe top | plum robe skirt | red robe toe | plum cape |
| wolf hood | wolf hood | blue fur-trim top | blue fur kilt | grey fur wraps | – |
| raider | raider | leather harness | raider leggings | grey slippers | red-and-gold cape |
| monk plum | monk plum | plum sash habit top | plum-sash habit skirt | brown boots | grey travel cloak |
| barbarian | barbarian | strapped bare chest | loincloth | bare feet | – |
| butcher | butcher | strapped bare chest | apron | plain bare feet | – |
| priest | priest | white robe top | white robe skirt | red robe toe | white cape |
| wizard | wizard | bearded blue robe top | blue robe skirt | red robe toe | royal cape |
| queen | queen | blue robe top | blue robe skirt | red robe toe | royal cape |
| prince | prince | blue doublet | red hose | red shoes | light blue cape |
| princess | princess | blue doublet | red gown skirt | – | long light blue cape |
| guard f | guard f | red guard tabard | red-stripe breeches | steel greaves | red cape |
| guard blue | guard blue | blue guard tabard | blue-stripe breeches | steel greaves | blue cape |
| guard blu f | guard blu f | blue guard tabard | blue-stripe breeches | steel greaves | blue cape |
| nomad | nomad | tan wrap | tan wrap skirt | small dark shoes | – |
| nomad pale | nomad pale | tan wrap | tan wrap skirt | small dark shoes | – |
| villager | villager | tan shirt | tan robe skirt | small dark shoes | small brown cape |
| villager f | villager | tan shirt | tan robe skirt | small dark shoes | small brown cape |
| merchant | merchant | red-and-gold vest | red-and-gold trousers | red boots | merchant cape |
| labourer | labourer | bare chest | pale shorts | pale bare feet | – |
| turban | turban | tan shirt | tan robe skirt | small dark shoes | small brown cape |
| priestess | priestess | yellow robe top | yellow skirt | red slippers | red ceremonial cape |
| pharaoh | pharaoh | gold collar top | gold-trim white skirt | red slippers | white-and-gold cape |
| elder | elder | olive shawl top | gold-trim white skirt | red slippers | gold-trim white cape |
| noble | noble | white shirt | white gown skirt | red slippers | short red cape |
| sun hat | sun hat | white shirt | long white gown skirt | red slippers | gold-clasp red cape |
| hoplite | hoplite | red bronze cuirass | bronze war skirt | grey sandals | red war cape |
| hoplite f | hoplite f | red bronze cuirass | bronze war skirt | grey sandals | red war cape |
| amazon | amazon | pink-and-gold top | gold war skirt | grey slippers | magenta cape |
| amazon f | amazon f | pink-and-gold top | gold war skirt | grey slippers | magenta cape |
| crew brown | crew red | red uniform | black trousers | brown crew shoes | – |
| crew ginger | crew blue | blue uniform | black trousers | brown crew shoes | – |
| crew grey | crew gold | gold uniform | black trousers | brown crew shoes | – |
| crew white | crew red | red uniform | black trousers | brown crew shoes | – |
| crew dark | crew red | red uniform | black trousers | brown crew shoes | – |
| crew bald | crew red | red uniform | black trousers | brown crew shoes | – |
| alien blue | crew red | red uniform | black trousers | brown crew shoes | – |
| crew black | crew red | red uniform | black trousers | brown crew shoes | – |
| alien ridged | crew red | red uniform | black trousers | brown crew shoes | – |
| crew red | crew red shoes | red uniform | black trousers | red crew shoes | – |
| alien tan | crew red shoes | red uniform | black trousers | red crew shoes | – |
| alien tan 2 | crew red | red uniform | black trousers | brown crew shoes | – |
| cowboy | cowboy | neckerchief vest | red-belt trousers | black boots | bedroll pack |
| police | police | blue police shirt | blue striped trousers | black boots | police pack |
| nun | nun | black habit top | black habit skirt | – | grey veil |
| detective | detective | tan trench top | tan trousers | tan shoes | trench coat tail |
| granny | granny | pink cardigan | pink skirt | small grey slippers | pink shawl |
| professor | professor | khaki jacket and tie | khaki trousers | khaki shoes | jacket tail |
| soldier | soldier | green fatigue shirt | green striped trousers | black boots | field pack |
| vicar | vicar | black clerical shirt | black cassock | – | black coat tail |
| duellist | duellist | plum fencing top | plum fencing breeches | small dark shoes | plum half-cape |
| lady | lady | pink dress top | pink gown skirt | dress shoes | – |
| girl | girl | blue-and-green top | green skirt | green-and-red shoes | – |
| old man | old man | black coat top | black cassock | – | black coat tail |

## Not merged, against the draft

These differed too much from the piece they were meant to merge into, so they
kept their own art under their own name:

- `bearded blue robe top` (wizard): the beard is drawn on the torso.
- `small grey slippers` (granny) and `dress shoes` (lady).
- `plain bare feet` (butcher) and `pale bare feet` (labourer).
- `red war cape` (hoplite), separate from the guards' `red cape`.
- `gold-clasp red cape` (sun hat), separate from `short red cape` (noble).
- `long light blue cape` (princess), separate from `light blue cape` (prince).
- `gold-trim white cape` (elder), separate from `white-and-gold cape` (pharaoh).
- `police pack`, separate from `field pack` (soldier).

Resting arms were only merged where pixel-identical (40 remain). They carry
their own cloth colour, so near-identical arms cannot share art until they
are redrawn with the red sleeve marker the weapon arms use.

The hat outfit and the four hooded outfits (ranger, ranger teal, mage red, mage lilac) had slim
"trim" torsos that were the brown tunic with bits of cloak left on. They now
wear the brown tunic, and those torsos and their arms are gone.

The labourer's back piece (17 skin-coloured pixels) was dropped.
