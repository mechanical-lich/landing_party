// Package paperdoll draws a character as stacked pieces: a body, what it
// wears on its head, torso, legs and feet, and what it holds. The pieces are
// on five sheets (bodies, heads, outfits, arms and items) with a manifest
// saying where each sits.
//
// Every piece is placed in its cell on one shared frame, so stacking is just
// drawing cell over cell: nothing is moved.
package paperdoll

import (
	"encoding/json"
	"os"
	"sync"
)

// ManifestPath is where the manifest is read from on first use.
var ManifestPath = "data/colonist_layers.json"

// Manifest says where each piece sits. Columns and rows are in cells, each on
// the sheet for that kind of piece.
type Manifest struct {
	CellSize int
	// Sheets are the texture names of the five sheets.
	Sheets Sheets

	// Bodies sheet: one row each, laid out by BodyColumns.
	Bodies      map[string]Body
	BodyColumns BodyColumns

	// Heads sheet: one cell each. Pixels in the Window colour mark where
	// the wearer's own face shows through.
	Heads  map[string]Head
	Window [3]uint8

	// Outfits sheet: each column is a list of its own, one kind of piece
	// per column (OutfitColumns), and a piece names its row in its column.
	// A torso names its row in the Torso column and its resting arm's row
	// in the Arm column; a back piece's clasp is on its own row in the
	// Clasp column.
	Torsos        map[string]Torso
	Legs          map[string]Piece
	Feet          map[string]Piece
	Backs         map[string]Piece
	OutfitColumns OutfitColumns

	// Presets are whole outfits by name: the pieces a guard or a wizard
	// wears.
	Presets map[string]Preset

	// Arms sheet: one row, the arms every outfit shares, two cells per grip
	// in the order of Grips: the back arm, drawn behind the torso, then the
	// front arm, drawn over the weapon. Arms hold no colour of their own:
	// their cloth is drawn in shades of pure red, which are painted in the
	// sleeve colour of whatever is worn. Their hands are bare, and are
	// painted the same way for a gloved outfit.
	Grips []string

	// Items sheet: each weapon's cell on its one row, and how it is held.
	Weapons map[string]Weapon
}

// Sheets names the texture each kind of piece is on.
type Sheets struct{ Bodies, Heads, Outfits, Arms, Items string }

// BodyColumns are the columns of a body's row.
type BodyColumns struct{ Head, Torso, Legs, Feet int }

// OutfitColumns are the columns of the outfits sheet. The torso has no front
// arm; Arm is that arm at rest, drawn when nothing is held. Back is what is
// worn on the back, drawn behind everything, and Clasp its front, the band
// of a cape that crosses the chest, drawn over the torso.
type OutfitColumns struct{ Torso, Legs, Feet, Back, Arm, Clasp int }

// Body is a bare body: a human, or an alien race.
type Body struct {
	Row  int
	Kind string // human or alien
	// Skin is what the human skin ramp becomes on this body, lightest
	// first. Clothes are drawn with human hands and faces, which are
	// recoloured to it.
	Skin [3][3]uint8
}

// Head is a piece of headgear.
type Head struct {
	Row, Col int
	Kind     string // scifi, fantasy or modern
	// Ornament says the piece is a crown, tiara or cap: it sits on the
	// wearer's own head and hair instead of replacing them.
	Ornament bool
	// Scalp says the piece has bare skin above the face, which is
	// recoloured with the wearer's skin.
	Scalp bool
	// A hooded cloak is one piece in three cells: the hood, the cape down
	// the back and the clasp, the band of it that crosses the chest. Cape
	// is drawn behind everything and Clasp over the torso. Both are on the
	// heads sheet.
	Cape, Clasp *Cell `json:",omitempty"`
}

// Cell is a cell of a sheet.
type Cell struct{ Col, Row int }

// Piece is something worn on the legs, the feet or the back.
type Piece struct {
	Row  int
	Kind string // scifi, fantasy or modern
	// HidesFeet is for legs: a skirt down to the floor, with no gap in its
	// hem. Bare feet do not show under it; shoes worn with it still do.
	HidesFeet bool `json:",omitempty"`
}

// Torso is what is worn on the torso.
type Torso struct {
	Row  int
	Kind string // scifi, fantasy or modern
	// Arm is the row of its resting arm in the Arm column. Torsos share
	// arms.
	Arm int
	// Sleeve is the colour the arms' cloth is painted while this is the
	// torso. Gloved says the hands are covered: they are painted in the
	// sleeve colour too, instead of the body's skin.
	Sleeve [3]uint8
	Gloved bool
}

// Preset is a whole outfit: the pieces that make up a named character. Any
// of them may be empty.
type Preset struct {
	Kind  string // scifi, fantasy or modern
	Head  string `json:",omitempty"`
	Torso string `json:",omitempty"`
	Legs  string `json:",omitempty"`
	Feet  string `json:",omitempty"`
	Back  string `json:",omitempty"`
}

// Look returns the preset's pieces on a body.
func (p Preset) Look(body string) Look {
	return Look{Body: body, Head: p.Head, Torso: p.Torso, Legs: p.Legs, Feet: p.Feet, Back: p.Back}
}

// Weapon is something held.
type Weapon struct {
	Col int
	// Grip indexes Grips: the arm pose it is held in.
	Grip int
}

// Look names the pieces a character is drawn from, each from its own table:
// Heads, Torsos, Legs, Feet and Backs. An empty Head, Torso, Legs or Feet shows
// the body there; an empty Back shows nothing on the back, and an empty
// Weapon empty hands.
type Look struct {
	Body   string
	Head   string
	Torso  string
	Legs   string
	Feet   string
	Back   string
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
