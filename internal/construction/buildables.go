package construction

import (
	"encoding/json"
	"io"
	"log"
	"os"
	"sort"
)

type Buildable struct {
	Name          string         `json:"name"`
	Type          string         `json:"type"`
	Description   string         `json:"description"`
	BuildTime     int            `json:"build_time"`
	IsEntity      bool           `json:"is_entity"`
	Hidden        bool           `json:"hidden"`
	RequiredTech  string         `json:"required_tech"`
	AllowMultiple bool           `json:"allow_multiple"`
	Cost          map[string]int `json:"cost"`
	// Category groups this buildable in the build menu (e.g. "walls", "floors",
	// "doors"). Empty = not menu-listed. Order sorts within a category; ties
	// fall back to Name. Together they make new buildables show up in the
	// menu by editing build.json alone, no Go change required.
	Category string `json:"category,omitempty"`
	Order    int    `json:"order,omitempty"`
	// RequiredFloor: every tile of the footprint must have one of these
	// floors (the hive's structures stand on resin, the autonz' on wire;
	// a string or a list in the file). Checked by the build order path the
	// player's cursor and every director share, and by the director's site
	// pick.
	RequiredFloor FloorList `json:"required_floor,omitempty"`
	// DeployOnly: never ordered built; a unit deploys into it (the autonz'
	// relay pylon: a relay drone; autonz_plan.md). The build order path
	// refuses it.
	DeployOnly bool `json:"deploy_only,omitempty"`
	// ModuleOnly: a rival never orders it built; it comes with a ship's hull
	// tier (the greys' vat and console; greyish_plan.md, "Structures"). A
	// faction director's build order path refuses it; the player's does not
	// (phase F builds them for a grey player).
	ModuleOnly bool `json:"module_only,omitempty"`
	// ShipOnly: the player builds it only aboard the ship (the greys' vat,
	// console and array: a grey player's planets get support structures
	// only; greyish_plan.md, "The rest of the player's side").
	ShipOnly bool `json:"ship_only,omitempty"`
	// SiteOnly: the player builds it only on a site, never aboard (the
	// farm plot: tilled ground; farming stage 2).
	SiteOnly bool `json:"site_only,omitempty"`
	// Patch: the build closes a hull breach at its tile instead of placing
	// its type (hull_breach_plan.md, stage 1: floor where it was floor, a
	// wall where the breach was the hull's edge). Ordered with the Patch
	// order, on a breach tile only.
	Patch bool `json:"patch,omitempty"`
	// Mend: the build mends the ship's hull and places nothing (the Repair
	// Hull order: game/hull_repair.go).
	Mend bool `json:"mend,omitempty"`
	// Force: the build forces open the dead door at its tile instead of
	// placing its type (derelicts_corruption_plan.md, stage 2). Ordered by a
	// click on a dead door; its work is derelicts.json decay.force_work.
	Force bool `json:"force,omitempty"`
	// Yard: the build lays out a shipyard of this many tiles (width,
	// height) instead of placing its type (getting_a_ship_plan.md, stage
	// 4): its yard floor is ordered tile by tile.
	Yard []int `json:"yard,omitempty"`
	// YardPiece: a piece of a ship the player may also build on a
	// shipyard's yard at a site (the helm), whatever else limits where it
	// is built.
	YardPiece bool `json:"yard_piece,omitempty"`
	// Hatch: the build cuts through the wall at its tile before placing its
	// type (a door): a station's gantry yard's way out to its plates
	// (getting_a_ship_plan.md, decision 24). Ordered with the gantry only.
	Hatch bool `json:"hatch,omitempty"`
}

// YardSize is the yard a shipyard build lays out; ok false for any other
// build.
func (b Buildable) YardSize() (w, h int, ok bool) {
	if len(b.Yard) != 2 || b.Yard[0] <= 0 || b.Yard[1] <= 0 {
		return 0, 0, false
	}
	return b.Yard[0], b.Yard[1], true
}

// FloorList is a required floor: one tile name or a list of them.
type FloorList []string

// UnmarshalJSON reads a string or a list.
func (f *FloorList) UnmarshalJSON(b []byte) error {
	var one string
	if err := json.Unmarshal(b, &one); err == nil {
		*f = nil
		if one != "" {
			*f = FloorList{one}
		}
		return nil
	}
	var many []string
	if err := json.Unmarshal(b, &many); err != nil {
		return err
	}
	*f = many
	return nil
}

// Has reports whether name is one of the floors.
func (f FloorList) Has(name string) bool {
	for _, v := range f {
		if v == name {
			return true
		}
	}
	return false
}

// FloorOK reports whether a build of b covering tiles may go there: b has no
// RequiredFloor, or floorAt names one of them on every tile.
func (b Buildable) FloorOK(tiles [][2]int, floorAt func(x, y int) string) bool {
	if len(b.RequiredFloor) == 0 {
		return true
	}
	for _, t := range tiles {
		if !b.RequiredFloor.Has(floorAt(t[0], t[1])) {
			return false
		}
	}
	return true
}

var buildables map[string]Buildable

func init() {
	if err := Load("data/build.json"); err != nil {
		log.Print("Failed to load build.json:", err)
	}
}

// Load replaces the buildable table with path's (empty when it cannot be
// read; Load("") clears it). init loads data/build.json relative to the cwd.
func Load(path string) error {
	buildables = make(map[string]Buildable)
	if path == "" {
		return nil
	}
	file, err := os.OpenFile(path, os.O_RDONLY, 0644)
	if err != nil {
		return err
	}
	defer file.Close()
	data, err := io.ReadAll(file)
	if err != nil {
		return err
	}
	return json.Unmarshal(data, &buildables)
}

// FindBuildable is key's entry and whether there is one. Use it to ask about
// something that may well have none (whatever is under the cursor); a missing
// entry is no mistake there, so nothing is logged.
func FindBuildable(key string) (Buildable, bool) {
	b, ok := buildables[key]
	return b, ok
}

// GetBuildable is the entry for a key that should have one: a missing one is
// logged.
func GetBuildable(key string) Buildable {
	if b, ok := buildables[key]; ok {
		return b
	}
	log.Print("Buildable not found:", key)
	return Buildable{}
}

func ListBuildables() map[string]Buildable {
	return buildables
}

// BuildableTypesInCategory returns the build-type keys (map keys, i.e. the
// build IDs callers pass to GetBuildable) for every non-hidden buildable in
// category, sorted by Order ascending and Name as tiebreaker. Build-menu code
// uses this to render a category's items without listing them in Go.
func BuildableTypesInCategory(category string) []string {
	type entry struct {
		key      string
		order    int
		name     string
	}
	var in []entry
	for key, b := range buildables {
		if b.Hidden || b.DeployOnly || b.Category != category {
			continue
		}
		in = append(in, entry{key: key, order: b.Order, name: b.Name})
	}
	sort.Slice(in, func(i, j int) bool {
		if in[i].order != in[j].order {
			return in[i].order < in[j].order
		}
		return in[i].name < in[j].name
	})
	out := make([]string, len(in))
	for i, e := range in {
		out[i] = e.key
	}
	return out
}

// ListBuildablesForTechs returns buildables that are available given the known tech keys.
// Entries with RequiredTech set are only included if that tech is in knownTechs.
func ListBuildablesForTechs(knownTechs []string) []Buildable {
	techSet := make(map[string]bool, len(knownTechs))
	for _, t := range knownTechs {
		techSet[t] = true
	}
	var result []Buildable
	for _, b := range buildables {
		if b.Hidden || b.DeployOnly {
			continue
		}
		if b.RequiredTech != "" && !techSet[b.RequiredTech] {
			continue
		}
		result = append(result, b)
	}
	sort.Slice(result, func(i, j int) bool { return result[i].Name < result[j].Name })
	return result
}
