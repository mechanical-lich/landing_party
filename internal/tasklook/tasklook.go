// Package tasklook is how a task square and the cursor look: each task's
// family (its colour), short name and optional icon, and each cursor mode's
// look (data/task_looks.json; docs/developer/task_looks.md). The map's task
// squares, the drag box, the hover reticle and the label by the cursor all
// read it, so a task and the mode that orders it share one colour.
package tasklook

import (
	"encoding/json"
	"fmt"
	"image/color"
	"log"
	"os"
	"sync"
)

// Path is the data file (tests point it at the repository's copy).
var Path = "data/task_looks.json"

// Look is how one task (or one cursor mode) is drawn.
type Look struct {
	Family string     // the family id, "" for none (the fallback, Cancel)
	Name   string     // the short name: "Mine", "Build"
	Color  color.RGBA // opaque; the family's unless the entry sets its own
	// Icon is the 16x16 cell on Sheet; HasIcon is false when the entry
	// names none (draw nothing).
	IconX, IconY int
	HasIcon      bool
	Fallback     bool // no entry: the visible fallback
}

// Family is one colour group of tasks.
type Family struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Color [3]int `json:"color"`
}

// entry is one look as the file writes it.
type entry struct {
	Task   string  `json:"task,omitempty"` // a mode's: the task look it starts from
	Family string  `json:"family,omitempty"`
	Name   string  `json:"name,omitempty"`
	Color  *[3]int `json:"color,omitempty"`
	Icon   *[2]int `json:"icon,omitempty"`
}

// Data is data/task_looks.json.
type Data struct {
	IconSheet string           `json:"icon_sheet"`
	IconSize  int              `json:"icon_size"`
	Families  []Family         `json:"families"`
	Fallback  entry            `json:"fallback"`
	Tasks     map[string]entry `json:"tasks"`
	Modes     map[string]entry `json:"modes"`

	families map[string]Family
}

var (
	once sync.Once
	data *Data
	mu   sync.Mutex
)

// Get returns the data, loading Path once. A missing or bad file leaves an
// empty table: every task draws with the fallback.
func Get() *Data {
	once.Do(func() {
		d, err := Load(Path)
		if err != nil {
			log.Printf("tasklook: %v", err)
			d = &Data{}
			d.index()
		}
		mu.Lock()
		data = d
		mu.Unlock()
	})
	mu.Lock()
	defer mu.Unlock()
	return data
}

// Set replaces the data (tests); it returns a func restoring the old.
func Set(d *Data) (restore func()) {
	Get()
	mu.Lock()
	old := data
	if d != nil {
		d.index()
	}
	data = d
	mu.Unlock()
	return func() {
		mu.Lock()
		data = old
		mu.Unlock()
	}
}

// Load reads and checks a task looks file.
func Load(path string) (*Data, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var d Data
	if err := json.Unmarshal(raw, &d); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	d.index()
	if err := d.Check(); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return &d, nil
}

func (d *Data) index() {
	d.families = map[string]Family{}
	for _, f := range d.Families {
		d.families[f.ID] = f
	}
}

// Check validates the data: every family a look names exists, every mode's
// task exists, and every look has a name and a colour.
func (d *Data) Check() error {
	if d.IconSheet == "" || d.IconSize <= 0 {
		return fmt.Errorf("icon_sheet and icon_size are needed")
	}
	for _, f := range d.Families {
		if f.ID == "" || f.Name == "" {
			return fmt.Errorf("a family needs an id and a name")
		}
	}
	if d.Fallback.Color == nil || d.Fallback.Name == "" {
		return fmt.Errorf("fallback needs a name and a colour")
	}
	check := func(kind, id string, e entry) error {
		if e.Family != "" {
			if _, ok := d.families[e.Family]; !ok {
				return fmt.Errorf("%s %q: unknown family %q", kind, id, e.Family)
			}
		}
		if e.Family == "" && e.Color == nil && e.Task == "" {
			return fmt.Errorf("%s %q: needs a family, a colour or a task", kind, id)
		}
		return nil
	}
	for id, e := range d.Tasks {
		if e.Task != "" {
			return fmt.Errorf("task %q: a task cannot name a task", id)
		}
		if e.Name == "" {
			return fmt.Errorf("task %q: needs a name", id)
		}
		if err := check("task", id, e); err != nil {
			return err
		}
	}
	for id, e := range d.Modes {
		if e.Task != "" {
			if _, ok := d.Tasks[e.Task]; !ok {
				return fmt.Errorf("mode %q: unknown task %q", id, e.Task)
			}
		} else if e.Name == "" {
			return fmt.Errorf("mode %q: needs a name or a task", id)
		}
		if err := check("mode", id, e); err != nil {
			return err
		}
	}
	return nil
}

// FamilyList is the family table in file order (the legend).
func (d *Data) FamilyList() []Family { return d.Families }

// RGBA is the family's colour, opaque.
func (f Family) RGBA() color.RGBA { return rgb(f.Color) }

func rgb(c [3]int) color.RGBA {
	return color.RGBA{R: uint8(c[0]), G: uint8(c[1]), B: uint8(c[2]), A: 255}
}

// resolve turns an entry into a Look, base first (a mode's task).
func (d *Data) resolve(e entry, base *Look) Look {
	var l Look
	if base != nil {
		l = *base
	}
	if e.Family != "" {
		l.Family = e.Family
		l.Color = rgb(d.families[e.Family].Color)
	}
	if e.Color != nil {
		l.Color = rgb(*e.Color)
	}
	if e.Name != "" {
		l.Name = e.Name
	}
	if e.Icon != nil {
		l.IconX, l.IconY, l.HasIcon = e.Icon[0], e.Icon[1], true
	}
	return l
}

// fallback is the look of a task with no entry: grey, named "Task".
func (d *Data) fallback() Look {
	if d.Fallback.Color == nil {
		return Look{Name: "Task", Color: color.RGBA{128, 128, 128, 255}, Fallback: true}
	}
	l := d.resolve(d.Fallback, nil)
	l.Fallback = true
	return l
}

// Task is the look of the task id (an action, or "patch", "move_here").
func (d *Data) Task(id string) Look {
	e, ok := d.Tasks[id]
	if !ok {
		return d.fallback()
	}
	return d.resolve(e, nil)
}

// HasTask reports whether id has an entry of its own.
func (d *Data) HasTask(id string) bool {
	_, ok := d.Tasks[id]
	return ok
}

// Mode is the look of a cursor mode; ok is false for a mode with no entry
// (the default cursor), which draws as it always has.
func (d *Data) Mode(mode string) (Look, bool) {
	e, ok := d.Modes[mode]
	if !ok {
		return Look{}, false
	}
	var base *Look
	if e.Task != "" {
		b := d.Task(e.Task)
		base = &b
	}
	return d.resolve(e, base), true
}

// HasMode reports whether mode has an entry.
func (d *Data) HasMode(mode string) bool {
	_, ok := d.Modes[mode]
	return ok
}
