package game

import (
	"strings"
	"testing"

	"github.com/mechanical-lich/mlge/event"
	"github.com/mechanical-lich/mlge/message"
)

// A cell whose cot nobody can reach (its open side walled off) is passed
// over for a free cell that can be reached; with none left, the prisoner
// stays in the makeshift cell, their page says why, and nobody is sent to
// try it again and again (no "Could not take them to the brig").
func TestUnreachableCellPassedOver(t *testing.T) {
	_, wm, loc, ms, party := colonyDeckScene(t, 2, 3)
	wm.forceSurrender = "yes"
	crew := presenceBodies(ms.level, "fp778")
	sh := claimNow(t, wm, loc, ms, party[0])
	cots := brigOn(t, sh, 2)
	level := sh.level()

	// Wall the first cot in with one open tile beside it, cut off too.
	ax, ay, az, _ := entityXYZ(cots[0])
	px, py, ok := besideOpen(level, ax, ay, az)
	if !ok {
		t.Fatal("the first cot has no open side")
	}
	// Walls all round the cot and that tile, so neither can be walked to
	// nor stood beside.
	pocket := map[[2]int]bool{{ax, ay}: true, {px, py}: true}
	for c := range pocket {
		for _, d := range besideOrder {
			x, y := c[0]+d[0], c[1]+d[1]
			if !pocket[[2]int{x, y}] {
				level.SetMiddle(x, y, az, "hull_wall", 0)
			}
		}
	}
	if _, _, open := besideOpen(level, ax, ay, az); !open {
		t.Fatal("the walled cot has no open side left: the test needs one")
	}
	bx, by, bz, _ := entityXYZ(cots[1])
	if _, _, open := besideOpen(level, bx, by, bz); !open {
		t.Fatal("the second cot has no open side")
	}

	// The prisoners lie on open floor a few steps from the second cot,
	// out of any doorway.
	spots := 0
	for r := 2; r < 12 && spots < len(crew); r++ {
		for y := by - r; y <= by+r && spots < len(crew); y++ {
			for x := bx - r; x <= bx+r && spots < len(crew); x++ {
				if absI(x-bx) != r && absI(y-by) != r || pocket[[2]int{x, y}] || !isStandable(level, x, y, bz) || level.GetTilePtr(x, y, bz).Floor.IsEmpty() {
					continue
				}
				level.PlaceEntity(x, y, bz, crew[spots])
				spots++
			}
		}
	}
	for _, e := range crew {
		x, y, z, ok := wm.freeCell(level, e)
		if !ok || x != bx || y != by || z != bz {
			t.Fatalf("%s's free cell (%d,%d,%d) %v, want the reachable one (%d,%d,%d)", colonistName(e), x, y, z, ok, bx, by, bz)
		}
	}

	saved := message.MessageLog
	t.Cleanup(func() { message.MessageLog = saved })
	message.MessageLog = nil
	setHour(wm, 10)
	inCell := func() int {
		n := 0
		for _, e := range crew {
			if wm.inCell(level, e) {
				n++
			}
		}
		return n
	}
	for tick := 0; tick < 4000 && inCell() == 0; tick++ {
		stepRun(wm, sh.ms, 1)
	}
	if inCell() != 1 {
		t.Fatalf("%d prisoners in a cell, want 1 (in the reachable one)", inCell())
	}
	// The other: no cell they can be brought to. Nobody keeps trying.
	stepRun(wm, sh.ms, 3*prisonerHour)
	event.GetQueuedInstance().HandleQueue()
	if inCell() != 1 {
		t.Errorf("%d prisoners in a cell after the hours, want 1", inCell())
	}
	for _, line := range message.MessageLog {
		if strings.Contains(line, "Could not take them to the brig") {
			t.Errorf("an escort was tried and given up: %q", line)
		}
	}
	for _, e := range crew {
		if wm.inCell(level, e) {
			continue
		}
		page := strings.Join(wm.prisonerLines(level, e), "\n")
		if !strings.Contains(page, "no free cell of the brig can be reached") {
			t.Errorf("the page of the prisoner out of a cell does not say why:\n%s", page)
		}
	}
}
