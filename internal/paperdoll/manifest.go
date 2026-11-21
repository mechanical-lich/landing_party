// Package paperdoll draws a character as stacked pieces: a body, what it
// wears on its head, torso, legs and feet, and what it holds. The pieces come
// from a layer sheet cut by cmd/gear-layers, which also writes the manifest
// saying where each piece sits.
package paperdoll

import (
	"encoding/json"
	"os"
	"sync"
)

// ManifestPath is where the manifest is read from on first use.
var ManifestPath = "data/colonist_layers.json"

// Manifest says where each piece sits on the layer sheet. Columns and rows
// are in cells.
type Manifest struct {
	CellSize int
	Columns  Columns
	// Bodies have head, torso, legs and feet side by side from Col.
	Bodies    map[string]Body
	WeaponRow int
	// Weapons maps a weapon look to its column on WeaponRow. The same number
	// indexes a set's sleeve and erase columns.
	Weapons map[string]int
	Sets    map[string]Set
}

// Columns are the columns of a set's row. From FirstWeapon each weapon takes
// PerWeapon columns: its sleeves, then the body pixels it removes.
type Columns struct{ Head, Torso, Legs, Feet, Back, FirstWeapon, PerWeapon int }

// Body is a bare body.
type Body struct{ Row, Col, ChinX int }

// Set is one outfit cut into pieces.
type Set struct {
	Row int
	// ChinX is the column the chin sits in. A head is slid sideways to meet
	// the neck of whatever torso it is put on.
	ChinX    int
	Kind     string // scifi, fantasy or modern
	HeadOnly bool   // only the head piece is usable
	Sleeves  bool   // has sleeve and erase cells for every weapon
}

// Look names the pieces a character is drawn from. An empty Head, Torso, Legs
// or Feet shows the body there; an empty Weapon shows empty hands.
type Look struct {
	Sheet  string // texture name of the layer sheet
	Body   string
	Head   string
	Torso  string
	Legs   string
	Feet   string
	Weapon string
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

// Wearable reports whether name is a set with a torso, legs and feet.
func (m *Manifest) Wearable(name string) bool {
	s, ok := m.Sets[name]
	return ok && !s.HeadOnly
}
