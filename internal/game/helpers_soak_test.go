package game

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/mechanical-lich/ml-rogue-lib/pkg/rlcomponents"
	"github.com/mechanical-lich/mlge/ecs"
)

// Soak plumbing: progress, the rows a parallel soak writes and joins, its
// seeds and lengths from the environment, and the shared run loops.

// soakProgress reports how far one soak run is: the returned func, called
// with the tick just stepped, prints a line at each tenth of the run (not
// more often than every five seconds, so a short run prints only its last
// line) with the time taken and an estimate of what is left. The lines go
// to stderr, or are appended to the file LP_SOAK_PROGRESS names
// (scripts/soak_par.sh follows that file, the seeds' own output being in
// their logs). Wall time only reaches the output, never the simulation.
func soakProgress(label string, ticks int) func(tick int) {
	start := time.Now()
	last := start
	next := 1 // the next tenth to report
	return func(tick int) {
		if ticks <= 0 || tick*10 < next*ticks {
			return
		}
		next = tick*10/ticks + 1
		now := time.Now()
		if tick < ticks && now.Sub(last) < 5*time.Second {
			return
		}
		last = now
		el := now.Sub(start)
		line := fmt.Sprintf("soak %-14s %3d%%  %d/%d ticks  %s", label, tick*100/ticks, tick, ticks, el.Round(time.Second))
		if tick < ticks {
			left := time.Duration(float64(el) * float64(ticks-tick) / float64(tick))
			line += fmt.Sprintf(", about %s left", left.Round(time.Second))
		} else {
			line += ", done"
		}
		if path := os.Getenv("LP_SOAK_PROGRESS"); path != "" {
			if f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o644); err == nil {
				fmt.Fprintln(f, line)
				f.Close()
				return
			}
		}
		fmt.Fprintln(os.Stderr, line)
	}
}

// The parallel soak harness (make soak-autonz, make soak-hive): the soaks
// share package globals (the settlement map, the path budget, the content
// tables), so their seeds cannot run as parallel subtests in one process.
// Instead the Makefile runs one test process per seed (LP_SOAK_ONLY names
// it) side by side, each writing its row as JSON into LP_SOAK_ROWS, and a
// last process joins the rows (the soak's Join test), prints the same table
// and applies the same thresholds as a one-process run.

// soakRowOut writes row into LP_SOAK_ROWS as kind-key.json when this
// process runs one seed of a parallel soak, and reports whether it did.
func soakRowOut(t *testing.T, kind, key string, row any) bool {
	t.Helper()
	dir := os.Getenv("LP_SOAK_ROWS")
	if dir == "" || os.Getenv("LP_SOAK_ONLY") == "" {
		return false
	}
	b, err := json.Marshal(row)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, kind+"-"+key+".json"), b, 0o644); err != nil {
		t.Fatal(err)
	}
	return true
}

// soakRowsIn reads every kind-*.json row in LP_SOAK_ROWS into rows (a
// pointer to a slice); false when there is no such directory set.
func soakRowsIn(t *testing.T, kind string, rows any) bool {
	t.Helper()
	dir := os.Getenv("LP_SOAK_ROWS")
	if dir == "" {
		return false
	}
	files, err := filepath.Glob(filepath.Join(dir, kind+"-*.json"))
	if err != nil || len(files) == 0 {
		t.Fatalf("no %s rows in %s", kind, dir)
	}
	var raw []json.RawMessage
	for _, f := range files {
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		raw = append(raw, b)
	}
	joined, _ := json.Marshal(raw)
	if err := json.Unmarshal(joined, rows); err != nil {
		t.Fatal(err)
	}
	return true
}

func envInt(k string, def int) int {
	if v, err := strconv.Atoi(os.Getenv(k)); err == nil && v > 0 {
		return v
	}
	return def
}

const // More than soakMaxMisses seeds missing any milestone fails the soak.
soakMaxMisses = 2

// soakSeeds is the seeds first.. of a soak, or the one LP_SOAK_ONLY names
// for it ("observer:3", "expedition:3").
func soakSeeds(kind string, n, first int) []int64 {
	if only, ok := strings.CutPrefix(os.Getenv("LP_SOAK_ONLY"), kind+":"); ok {
		if seed, err := strconv.ParseInt(only, 10, 64); err == nil {
			return []int64{seed}
		}
	}
	var out []int64
	for i := 0; i < n; i++ {
		out = append(out, int64(first+i))
	}
	return out
}

// soakFull reports the full soak set (make soak-full: LP_SOAK_FULL=1), whose
// runs cover the days a check needs (a landing, a launch, a stay ending,
// nobody starving over days; day length plan, decision 9).
func soakFull() bool { return os.Getenv("LP_SOAK_FULL") != "" }

// soakRuns is the node seeds then the hub seeds (hub 0: half the node
// count, at least one; -1: none, a soak with one start), or the one
// LP_SOAK_ONLY names ("hub:3", "hive:3").
func soakRuns(nodes, hubs, first int) []soakRun {
	if only := os.Getenv("LP_SOAK_ONLY"); only != "" {
		var start string
		var seed int64
		if _, err := fmt.Sscanf(strings.Replace(only, ":", " ", 1), "%s %d", &start, &seed); err == nil {
			return []soakRun{{seed, start}}
		}
	}
	if hubs < 0 {
		hubs = 0 // a soak with one start (the hive's)
	} else if hubs == 0 {
		hubs = max(1, nodes/2)
	}
	var out []soakRun
	for i := 0; i < nodes; i++ {
		out = append(out, soakRun{int64(first + i), "node"})
	}
	for i := 0; i < hubs; i++ {
		out = append(out, soakRun{int64(first + i), "hub"})
	}
	return out
}

type soakRun struct {
	seed  int64
	start string
}

// soakDied counts the bodies in alive that are gone from now and died (a
// Dead component or no health left: killed, not walked into a core), and
// makes alive now.
func soakDied(alive map[*ecs.Entity]bool, now []*ecs.Entity) int {
	cur := map[*ecs.Entity]bool{}
	for _, e := range now {
		cur[e] = true
	}
	n := 0
	for e := range alive {
		if cur[e] {
			continue
		}
		dead := e.HasComponent(rlcomponents.Dead)
		if e.HasComponent(rlcomponents.Health) && e.GetComponent(rlcomponents.Health).(*rlcomponents.HealthComponent).Health <= 0 {
			dead = true
		}
		if dead {
			n++
		}
		delete(alive, e)
	}
	for e := range cur {
		alive[e] = true
	}
	return n
}

func countLine(m map[string]int) string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	var parts []string
	for _, k := range keys {
		if m[k] > 0 {
			parts = append(parts, fmt.Sprintf("%s %d", k, m[k]))
		}
	}
	return strings.Join(parts, ", ")
}

func tickOr(t int) string {
	if t < 0 {
		return "-"
	}
	return fmt.Sprint(t)
}

func tickCol(t int) string {
	if t < 0 {
		return "-"
	}
	return fmt.Sprint(t)
}
