// Package paperdoll draws a character as stacked pieces: a body, its hair and
// clothes, the armour it wears and the weapon it holds. Each kind of piece is
// a sheet of its own, one row of cells, and the manifest names the cells.
//
// There is a set of sheets for each build (mid, slim). The same name is the
// same column in every build: a build's sheets are the same pieces drawn to
// fit that body. Every piece is drawn in place on the full cell, so stacking
// is drawing cell over cell: nothing is moved, and nothing is recoloured.
//
// A cell is CellW by CellH pixels, taller than a tile: the character stands
// on its tile and its head rises into the tile above.
package paperdoll

import (
	"encoding/json"
	"os"
	"sort"
	"sync"
)

// ManifestPath is where the manifest is read from on first use.
var ManifestPath = "data/colonist_layers.json"

// Manifest says where each piece sits. Every table maps a name to its column
// on its sheet, the same column in every build.
type Manifest struct {
	CellW, CellH int

	// Builds are the body builds, each with its own set of sheets.
	Builds map[string]Sheets
	// YoungBuilds are the builds of the young (colonist lives, stage 4:
	// child, teen): never rolled for an adult (AdultBuilds).
	YoungBuilds []string `json:",omitempty"`

	// Bodies are bare bodies by skin tone, face and all.
	Bodies map[string]int
	Hair   map[string]int
	Hats   map[string]Hat
	Shirts map[string]int
	Pants  map[string]int
	Shoes  map[string]int

	// Armour is by tag, the tag armour items carry. A set is one column on
	// all four armour sheets; a set with no piece for a slot (a harness
	// with no greaves) leaves that cell empty.
	Armour map[string]int

	// Backs are capes and packs. Each is a column on two sheets: Back,
	// drawn behind the body (a cape hanging down), and BackFront, drawn
	// over the torso (its clasp, a pack's straps). A build without the
	// sheets draws nothing on the back.
	Backs map[string]int `json:",omitempty"`

	// Weapons are by item: the blueprint name, or failing that the
	// weapon's Display. Each is drawn in the hands of the body's pose.
	Weapons map[string]int

	// Outfits are clothes by name: the hat, shirt, pants and shoes worn
	// where no armour covers them.
	Outfits map[string]Outfit
}

// Sheets are the texture names of one build's sheets, as data/assets.json
// lists them.
type Sheets struct {
	Body, Hair, Hats, Shirts, Pants, Shoes          string
	ArmourHead, ArmourTorso, ArmourLegs, ArmourFeet string
	Back, BackFront                                 string `json:",omitempty"`
	Weapons                                         string
}

// Hat is cosmetic headwear, worn under no helmet.
type Hat struct {
	Col int
	// HidesHair is for a hat that covers the head (a helmet); a cap sits on
	// the hair instead.
	HidesHair bool `json:",omitempty"`
}

// Outfit is a set of clothes. Any of them may be empty.
type Outfit struct {
	Hat   string `json:",omitempty"`
	Shirt string `json:",omitempty"`
	Pants string `json:",omitempty"`
	Shoes string `json:",omitempty"`
	// Issued is for an outfit the game puts on someone (a prisoner's): it
	// is never rolled for a new person.
	Issued bool `json:",omitempty"`
}

// PrisonerOutfit is the outfit a held prisoner is drawn in.
const PrisonerOutfit = "prisoner"

// RolledOutfits are the names of the outfits a new person may be rolled
// in, in order: every outfit but the issued ones.
func (m *Manifest) RolledOutfits() []string {
	names := make([]string, 0, len(m.Outfits))
	for name, o := range m.Outfits {
		if !o.Issued {
			names = append(names, name)
		}
	}
	sort.Strings(names)
	return names
}

// Look names the pieces a character is drawn from. An empty name draws
// nothing there. Armour is by tag, one per slot; head armour hides the hair
// and hat.
type Look struct {
	Build, Body, Hair        string
	Hat, Shirt, Pants, Shoes string
	Head, Torso, Legs, Feet  string // armour tags
	Back                     string
	Weapon                   string
}

// Wear returns the look with the outfit's clothes on.
func (l Look) Wear(o Outfit) Look {
	l.Hat, l.Shirt, l.Pants, l.Shoes = o.Hat, o.Shirt, o.Pants, o.Shoes
	return l
}

var (
	loadOnce sync.Once
	current  *Manifest
)

// Load reads a manifest file.
func Load(path string) (*Manifest, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	m := &Manifest{}
	if err := json.Unmarshal(data, m); err != nil {
		return nil, err
	}
	return m, nil
}

// Get returns the manifest, reading ManifestPath the first time. It returns
// nil when there is none, and callers then draw the character the old way.
func Get() *Manifest {
	loadOnce.Do(func() {
		if current == nil {
			current, _ = Load(ManifestPath)
		}
	})
	return current
}

// Use replaces the manifest Get returns. Tests use it.
func Use(m *Manifest) {
	loadOnce.Do(func() {})
	current = m
}

// AdultBuilds is the build names an adult may roll, sorted: every build but
// the young ones.
func (m *Manifest) AdultBuilds() []string {
	young := map[string]bool{}
	for _, b := range m.YoungBuilds {
		young[b] = true
	}
	var out []string
	for name := range m.Builds {
		if !young[name] {
			out = append(out, name)
		}
	}
	sort.Strings(out)
	return out
}
