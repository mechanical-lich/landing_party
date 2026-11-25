package paperdoll

import "testing"

func count(p *Pixels, c [3]uint8) int {
	n := 0
	for y := 0; y < p.H; y++ {
		for x := 0; x < p.W; x++ {
			if px := p.At(x, y); px[3] != 0 && px[0] == c[0] && px[1] == c[1] && px[2] == c[2] {
				n++
			}
		}
	}
	return n
}

// Clothes are drawn with human hands. On an alien body those hands, and the
// generic arm's, must take the alien's skin.
func TestClothesTakeTheBodysSkin(t *testing.T) {
	m := loadManifest(t)
	sheets := loadSheets(t, m)
	look := Look{Body: "man", Torso: "crew ginger", Legs: "crew ginger", Feet: "crew ginger", Weapon: "pistol"}

	human := m.Compose(sheets, look)
	if count(human, humanSkin[1]) == 0 {
		t.Fatal("the human in uniform shows no skin to recolour")
	}

	look.Body = "blue fin"
	alien := m.Compose(sheets, look)
	if alien == nil {
		t.Fatal("no blue fin body")
	}
	if n := count(alien, humanSkin[1]); n != 0 {
		t.Errorf("%d pixels of human skin are left on the blue fin body", n)
	}
	if count(alien, m.Bodies["blue fin"].Skin[1]) == 0 {
		t.Error("the blue fin body shows none of its own skin")
	}
}

// An open helmet shows the wearer's face, so the same helmet on two bodies
// must differ, and a closed one must not.
func TestOpenHelmetsShowTheWearersFace(t *testing.T) {
	m := loadManifest(t)
	sheets := loadSheets(t, m)
	differ := func(head string) bool {
		if _, ok := m.Heads[head]; !ok {
			t.Fatalf("no head called %q", head)
		}
		a := m.Compose(sheets, Look{Body: "man", Head: head})
		b := m.Compose(sheets, Look{Body: "man dark", Head: head})
		size := m.CellSize
		// Compare the head rows only; the bare bodies differ below.
		for y := 0; y < size/2; y++ {
			for x := 0; x < size; x++ {
				if a.At(x, y) != b.At(x, y) {
					return true
				}
			}
		}
		return false
	}
	if !differ("trooper") {
		t.Error("the trooper's open helmet hides the wearer's face")
	}
	if differ("scout") {
		t.Error("the scout's closed helmet lets the wearer show through")
	}
}

func TestUnknownBodyDoesNotCompose(t *testing.T) {
	m := loadManifest(t)
	if got := m.Compose(loadSheets(t, m), Look{Body: "nobody"}); got != nil {
		t.Error("composed a body that is not on the sheet")
	}
}

func TestBounce(t *testing.T) {
	p := NewPixels(1, 5)
	for y := 0; y < 5; y++ {
		p.set(0, y, [4]byte{byte(y + 1), 0, 0, 255})
	}
	got := Bounce(p)
	// Rows drop one, the top clears, the row above the feet is covered and
	// the two feet rows stay.
	want := []byte{0, 1, 2, 4, 5}
	for y, w := range want {
		if got.At(0, y)[0] != w {
			t.Errorf("row %d: got %d, want %d", y, got.At(0, y)[0], w)
		}
	}
}

// The window colour is a marker on the heads sheet. It must never reach the
// screen, whatever head is worn on whatever body.
func TestWindowColourNeverShows(t *testing.T) {
	m := loadManifest(t)
	sheets := loadSheets(t, m)
	if m.Window == ([3]uint8{}) {
		t.Fatal("the manifest names no window colour")
	}
	windows := 0
	for head, h := range m.Heads {
		if n := countCell(sheets.Heads, m.CellSize, h.Col, h.Row, m.Window); n > 0 {
			windows++
		}
		for body := range m.Bodies {
			got := m.Compose(sheets, Look{Body: body, Head: head})
			if n := count(got, m.Window); n > 0 {
				t.Errorf("%s on %s: %d window pixels showing", head, body, n)
			}
		}
	}
	if windows == 0 {
		t.Error("no head on the sheet has a face window")
	}
}

func countCell(p *Pixels, size, col, row int, c [3]uint8) int {
	n := 0
	for y := 0; y < size; y++ {
		for x := 0; x < size; x++ {
			if px := p.At(col*size+x, row*size+y); px[3] != 0 && px[0] == c[0] && px[1] == c[1] && px[2] == c[2] {
				n++
			}
		}
	}
	return n
}

// A torso has no front arm of its own: with empty hands the outfit's resting
// arm is drawn, and a weapon brings the arm for its grip instead. So drawing
// a character armed must change it beyond just adding the weapon.
func TestHoldingAWeaponChangesTheArm(t *testing.T) {
	m := loadManifest(t)
	sheets := loadSheets(t, m)
	for _, outfit := range []string{"scout", "crew ginger", "viking"} {
		if _, ok := m.Outfits[outfit]; !ok {
			t.Fatalf("no outfit called %q", outfit)
		}
		look := Look{Body: "man", Torso: outfit, Legs: outfit, Feet: outfit}
		rest := m.Compose(sheets, look)
		look.Weapon = "rifle"
		armed := m.Compose(sheets, look)

		arm := cell{sheets.Outfits, m.OutfitColumns.Arm, m.Outfits[outfit].Row}
		gone := 0
		for y := 0; y < m.CellSize; y++ {
			for x := 0; x < m.CellSize; x++ {
				p := sheets.Outfits.At(arm.col*m.CellSize+x, arm.row*m.CellSize+y)
				if p[3] != 0 && rest.At(x, y) != armed.At(x, y) {
					gone++
				}
			}
		}
		if opaque(sheets.Outfits, m.CellSize, arm.col, arm.row) == 0 {
			t.Errorf("%s has no resting arm", outfit)
		}
		if gone == 0 {
			t.Errorf("%s: the resting arm is still there with a rifle held", outfit)
		}
	}
}

// Arms mark their cloth in pure red. None of it may reach the screen:
// wherever a marked pixel is drawn it must come out in the outfit's sleeve
// colour. (A weapon may itself be red, so only the marked pixels are looked
// at.)
func TestArmClothIsPainted(t *testing.T) {
	m := loadManifest(t)
	sheets := loadSheets(t, m)
	marker := func(p [4]byte) bool { return p[3] != 0 && p[0] > 0 && p[1] == 0 && p[2] == 0 }
	marked := 0
	for _, outfit := range []string{"crew ginger", "scout", "enviro", "heavy", "radiation"} {
		if _, ok := m.Outfits[outfit]; !ok {
			t.Fatalf("no outfit called %q", outfit)
		}
		for weapon, w := range m.Weapons {
			got := m.Compose(sheets, Look{Body: "man", Torso: outfit, Legs: outfit, Feet: outfit, Weapon: weapon})
			front := (2*w.Grip + 1) * m.CellSize
			for y := 0; y < m.CellSize; y++ {
				for x := 0; x < m.CellSize; x++ {
					if !marker(sheets.Arms.At(front+x, y)) {
						continue
					}
					marked++
					if marker(got.At(x, y)) {
						t.Errorf("%s with %s: sleeve marker left unpainted at %d,%d", outfit, weapon, x, y)
					}
				}
			}
		}
	}
	if marked == 0 {
		t.Fatal("the arms have no cloth marked to paint")
	}
}

// The arms are drawn bare-handed. An outfit that covers the hands must show
// no skin when armed, and one that leaves them bare must.
func TestGlovedOutfitsHideTheHands(t *testing.T) {
	m := loadManifest(t)
	sheets := loadSheets(t, m)
	armed := func(outfit string) *Pixels {
		if _, ok := m.Outfits[outfit]; !ok {
			t.Fatalf("no outfit called %q", outfit)
		}
		if _, ok := m.Heads[outfit]; !ok {
			t.Fatalf("no head called %q", outfit)
		}
		return m.Compose(sheets, Look{Body: "man", Head: outfit, Torso: outfit, Legs: outfit, Feet: outfit, Weapon: "rifle"})
	}
	// Both wear closed helmets, so any skin showing is on the hands.
	if !m.Outfits["enviro"].Gloved {
		t.Error("the enviro suit is not marked gloved")
	}
	if n := count(armed("enviro"), humanSkin[1]); n != 0 {
		t.Errorf("the gloved enviro suit shows %d pixels of skin holding a rifle", n)
	}
	if m.Outfits["scout"].Gloved {
		t.Error("the scout armour is marked gloved")
	}
	if count(armed("scout"), humanSkin[1]) == 0 {
		t.Error("the bare-handed scout shows no skin holding a rifle")
	}
}

// A cape is whole, in the back piece, and the back is its own slot: taking it
// off must remove the cape and nothing else, and it can go on another torso.
func TestBackIsItsOwnPiece(t *testing.T) {
	m := loadManifest(t)
	sheets := loadSheets(t, m)
	if !m.Outfits["viking"].Back {
		t.Fatal("the viking has no back piece")
	}
	back := cell{sheets.Outfits, m.OutfitColumns.Back, m.Outfits["viking"].Row}
	clasp := cell{sheets.Outfits, m.OutfitColumns.Clasp, m.Outfits["viking"].Row}
	torso := cell{sheets.Outfits, m.OutfitColumns.Torso, m.Outfits["viking"].Row}

	look := Look{Body: "man", Torso: "viking", Legs: "viking", Feet: "viking"}
	without := m.Compose(sheets, look)
	look.Back = "viking"
	with := m.Compose(sheets, look)

	changed, outside := 0, 0
	for y := 0; y < m.CellSize; y++ {
		for x := 0; x < m.CellSize; x++ {
			if with.At(x, y) == without.At(x, y) {
				continue
			}
			changed++
			// The cape is its back piece and, in front, its clasp.
			if sheets.Outfits.At(back.col*m.CellSize+x, back.row*m.CellSize+y)[3] == 0 &&
				sheets.Outfits.At(clasp.col*m.CellSize+x, clasp.row*m.CellSize+y)[3] == 0 {
				outside++
			}
		}
	}
	if changed == 0 {
		t.Error("wearing the cape changes nothing")
	}
	if outside > 0 {
		t.Errorf("wearing the cape changes %d pixels that are not cape", outside)
	}
	// The cape runs from the shoulder to the hem in the one piece, so it
	// starts above the torso's own bottom row.
	top := func(c cell) int {
		for y := 0; y < m.CellSize; y++ {
			for x := 0; x < m.CellSize; x++ {
				if sheets.Outfits.At(c.col*m.CellSize+x, c.row*m.CellSize+y)[3] != 0 {
					return y
				}
			}
		}
		return m.CellSize
	}
	bottom := func(c cell) int {
		for y := m.CellSize - 1; y >= 0; y-- {
			for x := 0; x < m.CellSize; x++ {
				if sheets.Outfits.At(c.col*m.CellSize+x, c.row*m.CellSize+y)[3] != 0 {
					return y
				}
			}
		}
		return -1
	}
	if top(back) > bottom(torso) || bottom(back) < m.CellSize-2 {
		t.Errorf("the cape runs from row %d to %d; the torso ends at %d", top(back), bottom(back), bottom(torso))
	}

	onUniform := m.Compose(sheets, Look{Body: "man", Torso: "crew ginger", Legs: "crew ginger", Feet: "crew ginger", Back: "viking"})
	plain := m.Compose(sheets, Look{Body: "man", Torso: "crew ginger", Legs: "crew ginger", Feet: "crew ginger"})
	same := true
	for i := range onUniform.Pix {
		if onUniform.Pix[i] != plain.Pix[i] {
			same = false
		}
	}
	if same {
		t.Error("the viking's cape does not show on the crew uniform")
	}
}

// A robe is whole, as legs, down to the hem, and is drawn over the feet. So
// its legs piece reaches the bottom row, where trousers stop at the ankle,
// and boots worn under it show less than they do under trousers.
func TestRobesHangOverTheShoes(t *testing.T) {
	m := loadManifest(t)
	sheets := loadSheets(t, m)
	lastRow := func(outfit string) int {
		o, ok := m.Outfits[outfit]
		if !ok {
			t.Fatalf("no outfit called %q", outfit)
		}
		n := 0
		for x := 0; x < m.CellSize; x++ {
			if sheets.Outfits.At(m.OutfitColumns.Legs*m.CellSize+x, o.Row*m.CellSize+m.CellSize-1)[3] != 0 {
				n++
			}
		}
		return n
	}
	if lastRow("wizard") == 0 {
		t.Error("the wizard's robe stops short of the hem")
	}
	if lastRow("scout") != 0 {
		t.Error("the scout's trousers reach the bottom row")
	}

	// The scout's boots, by one of their colours, under trousers and a robe.
	boot := [3]uint8{0xb8, 0x96, 0x00}
	under := func(legs string) int {
		got := m.Compose(sheets, Look{Body: "man", Legs: legs, Feet: "scout"})
		n := 0
		for y := m.CellSize - 4; y < m.CellSize; y++ {
			for x := 0; x < m.CellSize; x++ {
				if p := got.At(x, y); p[3] != 0 && is(p, boot) {
					n++
				}
			}
		}
		return n
	}
	trousers, robe := under("scout"), under("wizard")
	if trousers == 0 {
		t.Fatal("the scout's boots do not show under its own trousers")
	}
	if robe >= trousers {
		t.Errorf("the scout's boots show as much under the robe (%d pixels) as under trousers (%d)", robe, trousers)
	}
}

// A hood is the top of a cloak. Wearing one brings the cape down the back
// and the clasp across the chest with it, on whatever torso is worn; and the
// outfit it came from no longer has them once the hood is off.
func TestHoodBringsItsCloak(t *testing.T) {
	m := loadManifest(t)
	sheets := loadSheets(t, m)
	h, ok := m.Heads["ranger"]
	if !ok || h.Cape == nil || h.Clasp == nil {
		t.Fatal("the ranger's hood has no cape and clasp")
	}
	if m.Outfits["ranger"].Back {
		t.Error("the ranger's outfit still has a back piece of its own")
	}
	// Below the head, the hood must add something: cape or clasp.
	uniform := Look{Body: "man", Torso: "crew ginger", Legs: "crew ginger", Feet: "crew ginger"}
	bare := m.Compose(sheets, uniform)
	uniform.Head = "ranger"
	hooded := m.Compose(sheets, uniform)
	below := 0
	for y := 15; y < m.CellSize; y++ {
		for x := 0; x < m.CellSize; x++ {
			if bare.At(x, y) != hooded.At(x, y) {
				below++
			}
		}
	}
	if below == 0 {
		t.Error("the ranger's hood brings no cape below the shoulders")
	}
	for _, c := range []*Cell{h.Cape, h.Clasp} {
		if opaque(sheets.Heads, m.CellSize, c.Col, c.Row) == 0 {
			t.Errorf("the ranger's cloak has an empty cell at column %d row %d", c.Col, c.Row)
		}
	}
}
