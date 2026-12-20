package tasklook

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strconv"
	"testing"
)

const dataFile = "../../data/task_looks.json"

func TestMain(m *testing.M) {
	Path = dataFile // Get reads the repository's copy
	os.Exit(m.Run())
}

func load(t *testing.T) *Data {
	t.Helper()
	d, err := Load(dataFile)
	if err != nil {
		t.Fatal(err)
	}
	return d
}

// constsOfType returns the string values of the constants declared with
// type typ (a selector "task.TaskAction" or a plain "CursorModeType") in the
// Go files matched by glob.
func constsOfType(t *testing.T, glob, typ string) map[string]string {
	t.Helper()
	files, err := filepath.Glob(glob)
	if err != nil || len(files) == 0 {
		t.Fatalf("no files for %s: %v", glob, err)
	}
	out := map[string]string{}
	fs := token.NewFileSet()
	for _, f := range files {
		if filepath.Ext(f) != ".go" || len(f) > 8 && f[len(f)-8:] == "_test.go" {
			continue
		}
		file, err := parser.ParseFile(fs, f, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		for _, decl := range file.Decls {
			gd, ok := decl.(*ast.GenDecl)
			if !ok || gd.Tok != token.CONST {
				continue
			}
			for _, spec := range gd.Specs {
				vs := spec.(*ast.ValueSpec)
				if vs.Type == nil || typeName(vs.Type) != typ {
					continue
				}
				for i, name := range vs.Names {
					lit, ok := vs.Values[i].(*ast.BasicLit)
					if !ok {
						continue
					}
					v, err := strconv.Unquote(lit.Value)
					if err != nil {
						t.Fatal(err)
					}
					out[name.Name] = v
				}
			}
		}
	}
	return out
}

func typeName(e ast.Expr) string {
	switch x := e.(type) {
	case *ast.Ident:
		return x.Name
	case *ast.SelectorExpr:
		return typeName(x.X) + "." + x.Sel.Name
	}
	return ""
}

// TestEveryActionHasALook: every task action in task_requests has its own
// entry, so no task draws with the grey fallback.
func TestEveryActionHasALook(t *testing.T) {
	d := load(t)
	actions := constsOfType(t, "../task_requests/*.go", "task.TaskAction")
	if len(actions) < 20 {
		t.Fatalf("found only %d actions; the parse is wrong", len(actions))
	}
	for name, v := range actions {
		id := v
		if v == "" {
			id = "move_here" // the player's ground click
		}
		if !d.HasTask(id) {
			t.Errorf("%s (%q) has no entry in task_looks.json tasks", name, id)
		}
		if l := d.Task(id); l.Fallback || l.Family == "" {
			t.Errorf("%s: want a family, got %+v", name, l)
		}
	}
	if !d.HasTask("patch") {
		t.Error("patch (a Build of hull_patch) has no entry")
	}
}

// TestEveryModeHasALook: every cursor mode the player can enter has a look,
// so the cursor always shows its mode; only the default cursor and
// take_over (no mode: it opens a panel) go without.
func TestEveryModeHasALook(t *testing.T) {
	d := load(t)
	modes := constsOfType(t, "../gui/*.go", "CursorModeType")
	if len(modes) < 15 {
		t.Fatalf("found only %d modes; the parse is wrong", len(modes))
	}
	skip := map[string]bool{"default": true, "take_over": true}
	for name, v := range modes {
		if skip[v] {
			if d.HasMode(v) {
				t.Errorf("%s (%q) should draw as the default cursor, but has a look", name, v)
			}
			continue
		}
		l, ok := d.Mode(v)
		if !ok {
			t.Errorf("%s (%q) has no entry in task_looks.json modes", name, v)
			continue
		}
		if l.Name == "" {
			t.Errorf("%s: no name", name)
		}
	}
}

// TestModeSharesItsTaskColour: a mode that leaves a task draws in that
// task's colour, so the cursor and the squares match.
func TestModeSharesItsTaskColour(t *testing.T) {
	d := load(t)
	for mode, e := range d.Modes {
		if e.Task == "" || e.Color != nil || e.Family != "" {
			continue
		}
		l, _ := d.Mode(mode)
		if want := d.Task(e.Task).Color; l.Color != want {
			t.Errorf("mode %s: colour %v, its task %s has %v", mode, l.Color, e.Task, want)
		}
	}
	if b, _ := d.Mode("build"); b.Name != "Build" {
		t.Errorf("build mode name %q, want the task's (Build)", b.Name)
	}
	if s, _ := d.Mode("store"); s.Name != "Store" || s.Family != "hauling" {
		t.Errorf("store mode: %+v, want Store in hauling", s)
	}
}

// TestPatchLooksUnlikeBuild: the brief's one hard rule between families.
func TestPatchLooksUnlikeBuild(t *testing.T) {
	d := load(t)
	if d.Task("patch").Color == d.Task("build").Color {
		t.Error("patch and build share a colour")
	}
}

// The Take the helm order and its cursor use the helm icon drawn for
// them (176, 48 on icons.png), not the Move icon they were built on.
func TestHelmHasItsOwnIcon(t *testing.T) {
	d := load(t)
	task := d.Task("helm")
	mode, ok := d.Mode("helm")
	if !ok {
		t.Fatal("no helm mode")
	}
	for name, l := range map[string]Look{"task": task, "mode": mode} {
		if !l.HasIcon || l.IconX != 176 || l.IconY != 48 {
			t.Errorf("helm %s icon %+v, want (176, 48)", name, l)
		}
	}
	if move := d.Task("move"); move.IconX == task.IconX && move.IconY == task.IconY {
		t.Error("helm shares the Move icon")
	}
}

// TestFamiliesAreApart: no two families' colours are close (a sum of
// channel differences under 120 cannot be told apart on a tile).
func TestFamiliesAreApart(t *testing.T) {
	d := load(t)
	fs := d.FamilyList()
	if len(fs) < 6 || len(fs) > 8 {
		t.Errorf("%d families; more than eight cannot be told apart", len(fs))
	}
	abs := func(a int) int {
		if a < 0 {
			return -a
		}
		return a
	}
	for i := range fs {
		for j := i + 1; j < len(fs); j++ {
			a, b := fs[i].Color, fs[j].Color
			if dist := abs(a[0]-b[0]) + abs(a[1]-b[1]) + abs(a[2]-b[2]); dist < 120 {
				t.Errorf("%s and %s are %d apart", fs[i].ID, fs[j].ID, dist)
			}
		}
	}
}

func TestUnknownTaskFallsBack(t *testing.T) {
	d := load(t)
	l := d.Task("no_such_action")
	if !l.Fallback || l.Name == "" || l.Color.A != 255 {
		t.Errorf("fallback %+v, want a visible named look", l)
	}
}

func TestCheckRejectsBadData(t *testing.T) {
	good := func() *Data {
		c := [3]int{1, 2, 3}
		return &Data{
			IconSheet: "icons", IconSize: 16,
			Families: []Family{{ID: "f", Name: "F", Color: c}},
			Fallback: entry{Name: "Task", Color: &c},
			Tasks:    map[string]entry{"dig": {Family: "f", Name: "Dig"}},
			Modes:    map[string]entry{"dig": {Task: "dig"}},
		}
	}
	for name, spoil := range map[string]func(*Data){
		"unknown family": func(d *Data) { d.Tasks["dig"] = entry{Family: "nope", Name: "Dig"} },
		"no name":        func(d *Data) { d.Tasks["dig"] = entry{Family: "f"} },
		"unknown task":   func(d *Data) { d.Modes["dig"] = entry{Task: "nope"} },
		"no colour":      func(d *Data) { d.Tasks["dig"] = entry{Name: "Dig"} },
		"no fallback":    func(d *Data) { d.Fallback = entry{} },
	} {
		d := good()
		d.index()
		if err := d.Check(); err != nil {
			t.Fatalf("good data: %v", err)
		}
		spoil(d)
		if d.Check() == nil {
			t.Errorf("%s: Check passed", name)
		}
	}
}

func TestSetRestores(t *testing.T) {
	before := Get()
	restore := Set(load(t))
	t.Cleanup(restore)
	if Get() == before && before != nil && len(before.Tasks) == 0 {
		t.Error("Set did not replace the data")
	}
	restore()
	if Get() != before {
		t.Error("restore did not put the old data back")
	}
}
