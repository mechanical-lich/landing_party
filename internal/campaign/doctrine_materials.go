package campaign

import (
	"math"
	"sort"
	"strings"

	"github.com/mechanical-lich/landing_party/internal/crafting"
)

// Print materials (docs/brainstorm/autonz_materials_plan.md): a typed
// doctrine whose bodies are printed (the autonz) may print each one from
// its body material, from a substitute, or from both. The material a body is
// made of picks its sheet row and changes its armour and initiative at spawn
// (factory.ApplyMaterial); live only, never read by Tier 1.

// DoctrineMaterials is a doctrine's print materials.
type DoctrineMaterials struct {
	// Body is the part of a type's print_cost that is its body (the
	// autonz' metal_ore): what a substitute replaces. Fittings (crystal,
	// ferrite) are the rest and never change.
	Body string `json:"body"`
	// Substitute replaces Body (biomass), Ratio units of it per unit of
	// Body (0 or 1: one for one).
	Substitute string  `json:"substitute"`
	Ratio      float64 `json:"ratio,omitempty"`
	// Start is the kind a presence with no remembered mix prints (a new
	// node, a signal-founded world, a woken sleeper: the autonz start as
	// flesh); "" for Kinds[0].
	Start string `json:"start,omitempty"`
	// ReforgeWork is a reforge's work as a share of the type's print work
	// (one step toward Kinds[0]: flesh to mixed, mixed to metal); 0: no
	// reforging.
	ReforgeWork float64 `json:"reforge_work,omitempty"`
	// Kinds are the materials in order of rising substitute share; Kinds[0]
	// is the all-body material (metal) and the default for a body with
	// none.
	Kinds []DoctrineMaterial `json:"kinds"`
}

// DoctrineMaterial is one print material.
type DoctrineMaterial struct {
	ID string `json:"id"`
	// Name is the material's word in the unit modal (draft text).
	Name string `json:"name,omitempty"`
	// SpriteDY is its row on the sheet, below the all-body row.
	SpriteDY int `json:"sprite_dy,omitempty"`
	// ShareMax: a body whose substitute share is at or below it (and above
	// the previous kind's) is this material.
	ShareMax float64 `json:"share_max"`
	// PrintShare is the share of the body cost a print of this material
	// pays in the substitute (rounded, at least one unit when above 0).
	PrintShare float64 `json:"print_share,omitempty"`
	// AC is added to the type's armour (floored at 0); Initiative
	// multiplies its initiative (lower acts more often; 0 is 1).
	AC         int     `json:"ac,omitempty"`
	Initiative float64 `json:"initiative,omitempty"`
	// Wreck swaps Share of the From items a destroyed body drops for To
	// (a flesh wreck's biomass for its ferrite); nil keeps the drops.
	Wreck *MaterialWreck `json:"wreck,omitempty"`
}

// MaterialWreck is a material's change to a body's death drops.
type MaterialWreck struct {
	From  string  `json:"from"`
	To    string  `json:"to"`
	Share float64 `json:"share"`
}

// MaterialKind is d's material id, nil for none.
func (d *Doctrine) MaterialKind(id string) *DoctrineMaterial {
	if d == nil || d.Materials == nil {
		return nil
	}
	for i := range d.Materials.Kinds {
		if d.Materials.Kinds[i].ID == id {
			return &d.Materials.Kinds[i]
		}
	}
	return nil
}

// BaseMaterial is d's all-body material ("" for a doctrine without
// materials).
func (d *Doctrine) BaseMaterial() string {
	if d == nil || d.Materials == nil || len(d.Materials.Kinds) == 0 {
		return ""
	}
	return d.Materials.Kinds[0].ID
}

// StartMaterial is the kind a presence with no remembered mix prints.
func (d *Doctrine) StartMaterial() string {
	if d == nil || d.Materials == nil {
		return ""
	}
	if d.Materials.Start != "" {
		return d.Materials.Start
	}
	return d.BaseMaterial()
}

// AvailablePrint is the key of base made of the first kind in the director
// table's print_materials order whose cost free covers with the reserve left
// of every resource the print spends, else the last kind's: as much metal as
// the stock can spare, biomass for the rest (autonz_materials_plan.md, "The
// director"). base itself for a doctrine without print materials.
func (d *Doctrine) AvailablePrint(base string, free map[string]int) string {
	if d == nil || d.Materials == nil || d.Settlement == nil || d.Settlement.Director == nil || d.Settlement.Director.PrintMaterials == nil {
		return base
	}
	pm := d.Settlement.Director.PrintMaterials
	r, ok := crafting.GetRecipe(base)
	if !ok || len(pm.Order) == 0 {
		return base
	}
	for _, m := range pm.Order {
		cost := d.PrintCost(r.Cost, m)
		fits := true
		for k, n := range cost {
			if n > 0 && free[k] < n+pm.Reserve[k] {
				fits = false
			}
		}
		if fits {
			return d.PrintVariant(base, m)
		}
	}
	return d.PrintVariant(base, pm.Order[len(pm.Order)-1])
}

// NextMaterial is the kind one step toward Kinds[0] from id ("" is
// Kinds[0]): flesh to mixed, mixed to metal; "" when id is already
// Kinds[0], unknown, or the doctrine does not reforge.
func (d *Doctrine) NextMaterial(id string) string {
	if d == nil || d.Materials == nil || d.Materials.ReforgeWork <= 0 {
		return ""
	}
	if id == "" {
		id = d.BaseMaterial()
	}
	for i, k := range d.Materials.Kinds {
		if k.ID == id && i > 0 {
			return d.Materials.Kinds[i-1].ID
		}
	}
	return ""
}

// PrintRecipeOf is the unit recipe printing type typ (its station, work and
// cost), false for none.
func (d *Doctrine) PrintRecipeOf(typ string) (crafting.Recipe, bool) {
	if d == nil || d.Settlement == nil {
		return crafting.Recipe{}, false
	}
	for _, key := range d.Settlement.Units {
		if r, ok := crafting.GetRecipe(key); ok && r.KinType == typ {
			return r, true
		}
	}
	return crafting.Recipe{}, false
}

// Reforge is what reforging a body of type typ from material from to to
// takes: cost (what a print of to spends beyond a print of from: the body
// ore), refund (what a print of from spent beyond to: the biomass that comes
// out), work (the reforge share of the print's work, at least 1) and the
// station (the type's print station). ok false when there is no print.
func (d *Doctrine) Reforge(typ, from, to string) (cost, refund map[string]int, work int, station string, ok bool) {
	r, found := d.PrintRecipeOf(typ)
	if !found || d.Materials == nil {
		return nil, nil, 0, "", false
	}
	if from == "" {
		from = d.BaseMaterial()
	}
	a, b := d.PrintCost(r.Cost, from), d.PrintCost(r.Cost, to)
	cost, refund = map[string]int{}, map[string]int{}
	for k, v := range b {
		if v > a[k] {
			cost[k] = v - a[k]
		}
	}
	for k, v := range a {
		if v > b[k] {
			refund[k] = v - b[k]
		}
	}
	work = max(1, int(math.Round(float64(r.BuildTime)*d.Materials.ReforgeWork)))
	return cost, refund, work, r.Station, true
}

// MaterialForShare is the material a body is whose substitute share is
// share (0..1): the first kind whose ShareMax is at or above it.
func (d *Doctrine) MaterialForShare(share float64) string {
	if d == nil || d.Materials == nil || len(d.Materials.Kinds) == 0 {
		return ""
	}
	for _, k := range d.Materials.Kinds {
		if share <= k.ShareMax+1e-9 {
			return k.ID
		}
	}
	return d.Materials.Kinds[len(d.Materials.Kinds)-1].ID
}

// PrintCost is a print's cost made of material: cost with its body part
// split by the material's print share (the substitute rounded, at least one
// when the share is above 0, at most the body; Ratio substitute per body
// unit replaced). The base material, or a doctrine without materials, is
// cost unchanged. A new map.
func (d *Doctrine) PrintCost(cost map[string]int, material string) map[string]int {
	out := make(map[string]int, len(cost)+1)
	for k, v := range cost {
		out[k] = v
	}
	m := d.MaterialKind(material)
	if m == nil || m.PrintShare <= 0 || d.Materials.Body == "" || d.Materials.Substitute == "" {
		return out
	}
	body := cost[d.Materials.Body]
	if body <= 0 {
		return out
	}
	swap := min(body, max(1, int(math.Round(float64(body)*m.PrintShare))))
	ratio := d.Materials.Ratio
	if ratio <= 0 {
		ratio = 1
	}
	out[d.Materials.Body] = body - swap
	if out[d.Materials.Body] == 0 {
		delete(out, d.Materials.Body)
	}
	out[d.Materials.Substitute] += max(1, int(math.Round(float64(swap)*ratio)))
	return out
}

// SubstituteShare is the share of a print's body cost paid in the
// substitute: what decides its material (MaterialForShare).
func (d *Doctrine) SubstituteShare(cost map[string]int) float64 {
	if d == nil || d.Materials == nil {
		return 0
	}
	ratio := d.Materials.Ratio
	if ratio <= 0 {
		ratio = 1
	}
	sub := float64(cost[d.Materials.Substitute]) / ratio
	body := float64(cost[d.Materials.Body])
	if sub+body <= 0 {
		return 0
	}
	return sub / (sub + body)
}

// MaterialSep joins a print recipe's key and a material in a derived
// recipe's key ("print_enforcer@flesh").
const MaterialSep = "@"

// PrintVariant is the recipe key printing base's output made of material:
// base itself for d's base material, for "" and for a doctrine without
// materials.
func (d *Doctrine) PrintVariant(base, material string) string {
	if material == "" || material == d.BaseMaterial() || d.MaterialKind(material) == nil {
		return base
	}
	return base + MaterialSep + material
}

// SplitPrintVariant is a recipe key's base key and material ("" for a
// plain key).
func SplitPrintVariant(key string) (base, material string) {
	if i := strings.LastIndex(key, MaterialSep); i > 0 {
		return key[:i], key[i+1:]
	}
	return key, ""
}

// deriveRecipe answers a derived print key (crafting.Derive): the base
// recipe printed from the material, by the doctrine whose units list the
// base. A typed print only (its kin_type a type of that doctrine).
func deriveRecipe(key string) (crafting.Recipe, bool) {
	base, material := SplitPrintVariant(key)
	if material == "" {
		return crafting.Recipe{}, false
	}
	r, ok := crafting.GetRecipe(base)
	if !ok || r.KinType == "" {
		return crafting.Recipe{}, false
	}
	d := materialDoctrineOf(base)
	m := d.MaterialKind(material)
	if m == nil || material == d.BaseMaterial() {
		return crafting.Recipe{}, false
	}
	r.Key = key
	r.Cost = d.PrintCost(r.Cost, material)
	r.Material = material
	if m.Name != "" {
		r.Name += " (" + m.Name + ")" // DRAFT
	}
	return r, true
}

// materialDoctrineOf is the doctrine with materials whose settlement
// offers unit recipe key, nil for none.
func materialDoctrineOf(key string) *Doctrine {
	fd := LoadFactionData()
	keys := make([]string, 0, len(fd.Doctrines))
	for k := range fd.Doctrines {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		d := fd.Doctrines[k]
		if d == nil || d.Materials == nil || d.Settlement == nil {
			continue
		}
		for _, u := range d.Settlement.Units {
			if u == key {
				return d
			}
		}
	}
	return nil
}

// MaterialDoctrineOfRecipe is materialDoctrineOf for a recipe key, derived
// or not.
func MaterialDoctrineOfRecipe(key string) *Doctrine {
	base, _ := SplitPrintVariant(key)
	return materialDoctrineOf(base)
}

func init() { crafting.Derive = deriveRecipe }
