package game

import (
	"encoding/json"
	"image"
	_ "image/png"
	"os"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/mechanical-lich/landing_party/internal/components"
	"github.com/mechanical-lich/landing_party/internal/construction"
	"github.com/mechanical-lich/landing_party/internal/expedition"
	"github.com/mechanical-lich/landing_party/internal/factory"
	"github.com/mechanical-lich/landing_party/internal/lives"
	"github.com/mechanical-lich/landing_party/internal/ship"
	"github.com/mechanical-lich/mlge/ecs"
)

// Ship stations, stage 1 (ship_stations_plan.md): the sprites wired as
// blueprints with their four looks, the dark look on auxiliary power, the
// stations in the Build menu aboard and each hull's departments.

// stationBlueprints is every blueprint with a ShipStation.
func stationBlueprints(t *testing.T) map[string]*ecs.Entity {
	t.Helper()
	b, err := os.ReadFile("data/blueprints/structures/ship_stations.json")
	if err != nil {
		t.Fatal(err)
	}
	var raw map[string]any
	if err := json.Unmarshal(b, &raw); err != nil {
		t.Fatal(err)
	}
	out := map[string]*ecs.Entity{}
	for id := range raw {
		e, err := factory.Create(id, 0, 0, 0)
		if err != nil {
			t.Fatalf("%s: %v", id, err)
		}
		out[id] = e
	}
	return out
}

// Every station is a cell of the stations sheet, no two on one cell, and
// every look's sheet is declared, the same size as the sheet.
func TestShipStationBlueprints(t *testing.T) {
	bps := stationBlueprints(t)
	if len(bps) < 120 {
		t.Fatalf("%d station blueprints", len(bps))
	}
	cells := map[[2]int]string{}
	for id, e := range bps {
		ac := e.GetComponent(components.Appearance).(*components.AppearanceComponent)
		if ac.Resource != stationSheet || ac.SpriteX%32 != 0 || ac.SpriteY%32 != 0 || ac.SpriteX >= 256 || ac.SpriteY >= 512 {
			t.Errorf("%s: %s (%d,%d)", id, ac.Resource, ac.SpriteX, ac.SpriteY)
		}
		c := [2]int{ac.SpriteX, ac.SpriteY}
		if o := cells[c]; o != "" {
			t.Errorf("%s and %s on one cell %v", id, o, c)
		}
		cells[c] = id
		if components.ShipStationOf(e) == nil || stationLookOf(e) != LookNormal {
			t.Errorf("%s: not a station in its normal look", id)
		}
	}
	b, _ := os.ReadFile("data/assets.json")
	var assets map[string]any
	if err := json.Unmarshal(b, &assets); err != nil {
		t.Fatal(err)
	}
	size := func(key string) image.Point {
		t.Helper()
		var path string
		for _, v := range assets {
			if m, ok := v.(map[string]any); ok && m[key] != nil {
				path, _ = m[key].(string)
			}
		}
		if path == "" {
			path, _ = assets[key].(string)
		}
		f, err := os.Open(path)
		if err != nil {
			t.Fatalf("%s: %v", key, err)
		}
		defer f.Close()
		cfg, _, err := image.DecodeConfig(f)
		if err != nil {
			t.Fatalf("%s: %v", key, err)
		}
		return image.Pt(cfg.Width, cfg.Height)
	}
	want := size(stationSheet)
	for _, l := range stationLooks[1:] {
		if got := size(lookSheet(stationSheet, l)); got != want {
			t.Errorf("%s look: %v, the sheet %v", l, got, want)
		}
	}
}

// A station's look is its sheet: set, read, saved with it.
func TestStationLooks(t *testing.T) {
	e, err := factory.Create("helm", 0, 0, 0)
	if err != nil {
		t.Fatal(err)
	}
	for _, l := range stationLooks {
		if !setStationLook(e, l) || stationLookOf(e) != l {
			t.Fatalf("look %s: %s", l, stationLookOf(e))
		}
	}
	if setStationLook(e, "rusty") || stationLookOf(e) != LookCorrupt {
		t.Error("an unknown look was set")
	}
	bed, _ := factory.Create("bed", 0, 0, 0) // not a station
	if setStationLook(bed, LookDark) || stationLookOf(bed) != "" {
		t.Error("a look on a bed")
	}
}

// gunneryBuilt is what the Gunnery category builds so far (ship_combat_plan.md,
// stage 1, piece 1): the other guns and the magazine wait for later pieces.
var gunneryBuilt = []string{"autocannon", "munitions_rack"}

// Every station but the guns to come and the shipyard is built aboard, in a
// department's category of the Build menu, and only aboard. The shipyard's
// (its console and welding arm) are built on a site only, in the Shipyard
// category (getting a ship, stage 4).
func TestShipStationsBuildable(t *testing.T) {
	st := colonySettlement(t)
	aboard := map[string]string{}
	for _, c := range st.BuildMenu {
		if c.Aboard {
			aboard[c.ID] = c.Label
		}
	}
	if len(aboard) < 10 {
		t.Fatalf("%d aboard categories", len(aboard))
	}
	for id, e := range stationBlueprints(t) {
		b := construction.GetBuildable(id)
		dept := components.ShipStationOf(e).Department
		if dept == "Gunnery" && !slices.Contains(gunneryBuilt, id) {
			if b.Name != "" && !b.Hidden {
				t.Errorf("%s (%s) is in the Build menu", id, dept)
			}
			continue
		}
		if dept == "Shipyard" {
			if b.Name == "" || b.ShipOnly || !b.SiteOnly || b.Category != "shipyard" || len(b.Cost) == 0 {
				t.Errorf("%s (%s): %+v", id, dept, b)
			}
			continue
		}
		if b.Name == "" || !b.ShipOnly || aboard[b.Category] == "" || len(b.Cost) == 0 {
			t.Errorf("%s: %+v", id, b)
		}
	}
	menu := func(a bool) map[string]int {
		out := map[string]int{}
		for _, c := range buildMenuOf(st, a) {
			out[c.ID] = len(c.Types)
		}
		return out
	}
	on, off := menu(true), menu(false)
	for id := range aboard {
		if on[id] == 0 {
			t.Errorf("%s empty aboard", id)
		}
		if _, ok := off[id]; ok {
			t.Errorf("%s on a site's menu", id)
		}
	}
}

// Each hull starts with its departments (decision 3), the rooms named by
// what stands in them.
func TestHullDepartments(t *testing.T) {
	want := map[string]map[string]int{
		"colony":      {"Bridge": 1, "Cryo": 1, "Engine room": 1, "Hydroponics": 1, "Mess hall": 1, "Sick bay": 1},
		"science":     {"Bridge": 1, "Computing": 1, "Engine room": 1, "Mess hall": 1, "Science bay": 1, "Sick bay": 1},
		"military":    {"Armoury": 1, "Bridge": 1, "Crew quarters": 1, "Engine room": 1, "Mess hall": 1},
		"exploration": {"Bridge": 1, "Engine room": 1, "Mess hall": 1, "Science bay": 1, "Sick bay": 1},
		"transport":   {"Bridge": 1, "Cargo hold": 1, "Engine room": 1, "Mess hall": 1},
	}
	for _, v := range expedition.Get().Vessels {
		_, wm := newSetupRun(t, 9, expedition.Picks{Vessel: v.ID, Crew: "small"})
		got := map[string]int{}
		for _, r := range soleShip(wm).hull().Rooms() {
			if d := departmentOf(soleShip(wm).level(), r, ship.HullDeck); d != "" {
				got[d]++
			}
		}
		if !reflect.DeepEqual(got, want[v.Hull]) {
			t.Errorf("%s: %v, want %v", v.Hull, got, want[v.Hull])
		}
		// The hover panel names the room by its department.
		er := soleShip(wm).hull().EngineRoom()
		if n := soleShip(wm).ms.roomName(er.X, er.Y, ship.HullDeck); n != "Engine room" {
			t.Errorf("%s: the engine room is %q", v.Hull, n)
		}
	}
}

// On auxiliary power the stations dark on it are drawn in their dark look
// (and not under the no-power icon); the rest, and every station once the
// drive is restored, are drawn as they are.
func TestStationsDarkOnAux(t *testing.T) {
	openingOn(t)
	_, wm := newSetupRun(t, 9, expedition.Picks{Vessel: "colony", Crew: "small"})
	if !runShip(wm.Campaign).DriveDown() {
		t.Fatal("the drive is not down")
	}
	st := shipStructures(soleShip(wm).level())
	helm, mess := st["helm"][0], st["galley_unit"][0]
	if !darkLook(soleShip(wm), helm) || darkLook(soleShip(wm), mess) {
		t.Fatalf("dark: helm %v, galley %v", darkLook(soleShip(wm), helm), darkLook(soleShip(wm), mess))
	}
	if !unpoweredEntity(soleShip(wm), helm) {
		t.Error("the helm is not unpowered")
	}
	setStationLook(helm, LookDerelict)
	if darkLook(soleShip(wm), helm) {
		t.Error("a derelict helm drawn dark")
	}
	setStationLook(helm, LookNormal)
	wm.restoreDrive(soleShip(wm))
	if darkLook(soleShip(wm), helm) {
		t.Error("dark after the drive is restored")
	}
	if strings.Contains(stationLookOf(helm), "dark") {
		t.Error("the helm's own look changed")
	}
}

// Free time passes over a seat it has no path to (the colony's mess, behind
// rubble) for the evening, and goes to one it can reach (the owner,
// 2026-12-12).
func TestFreeTimeSkipsUnreachableSeat(t *testing.T) {
	_, wm := livesExpedition(t, 5)
	ms := soleShip(wm).ms
	var mess ship.Room
	for _, r := range soleShip(wm).hull().Rooms() {
		if departmentOf(ms.level, r, ship.HullDeck) == "Mess hall" {
			mess = r
		}
	}
	if mess.W == 0 {
		t.Fatal("no mess hall")
	}
	rec := placeEntity(t, ms, "pool_table", mess.X+3, mess.Y+2, ship.HullDeck)
	setHour(wm, 9)
	shipTicks(wm, 30) // jobs chosen
	e := soleShip(wm).colonists()[1]
	l := components.LifeOf(e)
	free := -1
	for h := 0; h < 24 && free < 0; h++ {
		if lives.PhaseAt(colonistName(e), l, h) == lives.PhaseFree {
			free = h
		}
	}
	setHour(wm, free)
	shipTicks(wm, 300)
	rpc, _ := entityPos(rec)
	if !slices.Contains(l.SeatsOut, [3]int{rpc.GetX(), rpc.GetY(), rpc.GetZ()}) {
		t.Fatalf("the pool table behind rubble is not passed over: %v", l.SeatsOut)
	}
	rx, ry, _ := ship.HullCenter()
	bench := placeEntity(t, ms, "bench", rx-3, ry+2, ship.HullDeck)
	shipTicks(wm, 600)
	pc, _ := entityPos(e)
	bpc, _ := entityPos(bench)
	if d := max(abs(pc.GetX()-bpc.GetX()), abs(pc.GetY()-bpc.GetY())); d > 2 {
		t.Errorf("not at the bench: at %d,%d, the bench %d,%d", pc.GetX(), pc.GetY(), bpc.GetX(), bpc.GetY())
	}
}
