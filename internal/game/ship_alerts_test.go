package game

import (
	"fmt"
	"testing"
)

// Ship alerts (ship_alerts.go): the breach and the auxiliary power lines
// aboard, none off the ship; a click on the breach's line centres the
// camera on a breach; a plain click on a breach orders its Patch once and
// its hover says Patch.

func alertKeys(as []shipAlert) []string {
	var out []string
	for _, a := range as {
		out = append(out, a.Key)
	}
	return out
}

func TestShipAlertsBreachAndPower(t *testing.T) {
	c, wm, ms, _ := breachRun(t, "colony", 2)
	if !runShip(c).DriveDown() {
		t.Fatal("the opening's drive is not down")
	}
	got := ms.shipAlerts()
	if fmt.Sprint(alertKeys(got)) != "[breach aux_power]" {
		t.Fatalf("alerts %v, want the breach then the power", alertKeys(got))
	}
	if got[0].Text != "HULL BREACH x2 - NO PATCH" || got[0].At == nil {
		t.Fatalf("breach line %q at %v", got[0].Text, got[0].At)
	}
	orderAllPatches(t, wm, ms)
	if txt := ms.shipAlerts()[0].Text; txt != "HULL BREACH x2 - PATCH ORDERED" {
		t.Fatalf("ordered: %q", txt)
	}

	// Off the ship's level: none.
	if a := (&MainState{wm: wm}).shipAlerts(); a != nil {
		t.Fatalf("a site shows %v", alertKeys(a))
	}

	// A click on the breach's line takes the camera to a breach.
	ms.camera.CenterOn(0, 0, ms.camera.Z)
	lines := ms.alertLayout()
	l := lines[0]
	if !ms.clickAlert(l.x+2, l.y+2) {
		t.Fatal("the click missed the line")
	}
	at := *ms.shipAlerts()[0].At
	if !ms.camera.Contains(at[0], at[1], at[2]) {
		t.Fatalf("the camera at %d,%d does not show the breach %v", ms.camera.X, ms.camera.Y, at)
	}
	if ms.clickAlert(l.x-50, l.y-50) {
		t.Fatal("a click off the lines was taken")
	}
}

// Every line stays right of the tutorial panel and above the message log;
// past alertMaxLines the last says how many more there are.
func TestShipAlertsLayoutStacks(t *testing.T) {
	_, _, ms, _ := breachRun(t, "colony", 1)
	prev := shipAlertSources
	t.Cleanup(func() { shipAlertSources = prev })
	shipAlertSources = nil
	for i := 0; i < 6; i++ {
		i := i
		shipAlertSources = append(shipAlertSources, func(*MainState) (shipAlert, bool) {
			return shipAlert{Key: fmt.Sprint(i), Text: "A VERY LONG ALERT LINE THAT RUNS PAST THE LOG", Order: i}, true
		})
	}
	lines := ms.alertLayout()
	if len(lines) != alertMaxLines {
		t.Fatalf("%d lines, want %d", len(lines), alertMaxLines)
	}
	if last := lines[len(lines)-1]; last.alert != nil || last.text != "+3 MORE ALERTS" {
		t.Fatalf("last line %q", last.text)
	}
	for i, l := range lines {
		if l.x < alertLeft || l.x+l.w > alertRight || l.y+l.h > alertBottom || l.y < 0 {
			t.Fatalf("line %d at %d,%d %dx%d leaves its place", i, l.x, l.y, l.w, l.h)
		}
		if i > 0 && l.y < lines[i-1].y+lines[i-1].h {
			t.Fatalf("line %d overlaps the one above", i)
		}
	}
}

// A plain click on a breach is the Patch: clickPatches says so, the hover
// is the Patch's, and ordering twice leaves one order.
func TestPlainClickPatchesBreach(t *testing.T) {
	wmc, wm, ms, e := breachRun(t, "colony", 1)
	_ = wmc
	at := soleShip(wm).breaches()[0]
	ms.camera.Z = at[2]
	if !ms.clickPatches(nil, at[0], at[1]) {
		t.Fatal("a click on the breach does not patch")
	}
	if ms.clickPatches(e, at[0], at[1]) {
		t.Fatal("a click on our colonist standing there patches")
	}
	if ms.clickPatches(nil, at[0]+1, at[1]+1) && !isBreachAt(ms, at[0]+1, at[1]+1) {
		t.Fatal("a click off the breach patches")
	}
	ms.updateDefaultContext(at[0], at[1])
	if ms.contextTitle != "Patch: Hull breach" {
		t.Fatalf("hover %q", ms.contextTitle)
	}
	ms.addPatchTask(at[0], at[1])
	ms.addPatchTask(at[0], at[1])
	n := 0
	for _, tk := range ms.MainSettlement.Tasks.GetTasks() {
		if !tk.Completed && isPatchTask(tk) {
			n++
		}
	}
	if n != 1 {
		t.Fatalf("%d Patch orders, want 1", n)
	}
}

func isBreachAt(ms *MainState, x, y int) bool {
	for _, b := range soleShip(ms.wm).breaches() {
		if b[0] == x && b[1] == y {
			return true
		}
	}
	return false
}
