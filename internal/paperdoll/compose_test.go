package paperdoll

import "testing"

func same(a, b *Pixels) bool {
	if a.W != b.W || a.H != b.H {
		return false
	}
	for i := range a.Pix {
		if a.Pix[i] != b.Pix[i] {
			return false
		}
	}
	return true
}

func TestUnknownBodyDoesNotCompose(t *testing.T) {
	m := loadManifest(t)
	if got := m.Compose(loadSheets(t, m, "mid"), Look{Build: "mid", Body: "nobody"}); got != nil {
		t.Error("composed a body that is not on the sheet")
	}
}

// A character is one cell: CellW by CellH.
func TestComposeIsOneCell(t *testing.T) {
	m := loadManifest(t)
	got := m.Compose(loadSheets(t, m, "mid"), Look{Build: "mid", Body: "pale"})
	if got == nil || got.W != m.CellW || got.H != m.CellH {
		t.Fatalf("composed %v, want %dx%d", got, m.CellW, m.CellH)
	}
}

// A helmet hides the hair and hat: with one on, the hair and hat make no
// difference.
func TestHelmetHidesHairAndHat(t *testing.T) {
	m := loadManifest(t)
	for _, b := range builds(m) {
		s := loadSheets(t, m, b)
		for set := range m.Armour {
			bare := m.Compose(s, Look{Build: b, Body: "tan", Head: set})
			dressed := m.Compose(s, Look{Build: b, Body: "tan", Head: set, Hair: "hair 6", Hat: "crew hat"})
			if !same(bare, dressed) {
				t.Errorf("%s: hair or hat shows with the %s helmet on", b, set)
			}
		}
	}
}

// A hat that covers the head hides the hair; a cap sits on it.
func TestHatsAndHair(t *testing.T) {
	m := loadManifest(t)
	s := loadSheets(t, m, "mid")
	for name, h := range m.Hats {
		bald := m.Compose(s, Look{Build: "mid", Body: "pale", Hat: name})
		haired := m.Compose(s, Look{Build: "mid", Body: "pale", Hat: name, Hair: "hair 6"})
		if h.HidesHair != same(bald, haired) {
			t.Errorf("hat %q: HidesHair is %v but the hair shows=%v", name, h.HidesHair, !same(bald, haired))
		}
	}
}

// Armour is drawn over clothes, the torso over the legs, and the weapon over
// everything: wherever the top piece has a pixel, the character shows it.
func TestLayerOrder(t *testing.T) {
	m := loadManifest(t)
	s := loadSheets(t, m, "slim")
	look := Look{Build: "slim", Body: "dark", Hair: "hair 1", Shirt: "lab coat", Pants: "scrubs", Shoes: "work boots",
		Torso: "heavy", Legs: "heavy", Weapon: "rifle"}
	got := m.Compose(s, look)
	onTop := func(what string, sheet *Pixels, col int) {
		for y := 0; y < m.CellH; y++ {
			for x := 0; x < m.CellW; x++ {
				p := sheet.At(col*m.CellW+x, y)
				if p[3] == 255 && got.At(x, y) != p {
					t.Errorf("%s pixel (%d,%d) is covered", what, x, y)
					return
				}
			}
		}
	}
	onTop("weapon", s.Weapons, m.Weapons["rifle"])
	// Under the weapon, the torso armour is on top of the shirt.
	noWeapon := look
	noWeapon.Weapon = ""
	got = m.Compose(s, noWeapon)
	onTop("torso armour", s.ArmourTorso, m.Armour["heavy"])
	// The torso hangs over the top of the legs; without it, the leg armour
	// is on top of the trousers.
	noTorso := noWeapon
	noTorso.Torso = ""
	got = m.Compose(s, noTorso)
	onTop("leg armour", s.ArmourLegs, m.Armour["heavy"])
}

// The builds are the same pieces fitted to different bodies: the same look
// on each composes, and they differ.
func TestBuildsDiffer(t *testing.T) {
	m := loadManifest(t)
	look := Look{Body: "olive", Hair: "hair 3", Shirt: "crew shirt", Pants: "uniform trousers", Shoes: "crew shoes"}
	var drawn []*Pixels
	for _, b := range builds(m) {
		look.Build = b
		p := m.Compose(loadSheets(t, m, b), look)
		if p == nil {
			t.Fatalf("%s did not compose", b)
		}
		drawn = append(drawn, p)
	}
	for i := 1; i < len(drawn); i++ {
		if same(drawn[0], drawn[i]) {
			t.Error("two builds draw the same character")
		}
	}
}

func TestBlend(t *testing.T) {
	under := [4]byte{0, 0, 200, 255}
	half := [4]byte{200, 0, 0, 128}
	got := blend(under, half)
	if got[3] != 255 || got[0] < 90 || got[0] > 110 || got[2] < 90 || got[2] > 110 {
		t.Errorf("half red over blue = %v, want an even mix", got)
	}
	if got := blend([4]byte{}, half); got != half {
		t.Errorf("over nothing = %v, want %v", got, half)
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

// A cape hangs behind the body: wherever the body has a pixel it shows over
// the cape, and the cape still shows somewhere (around the body). Its front,
// the clasp, is over the shirt.
func TestCapeHangsBehind(t *testing.T) {
	m := loadManifest(t)
	for _, b := range builds(m) {
		s := loadSheets(t, m, b)
		bare := Look{Build: b, Body: "pale", Shirt: "crew shirt"}
		caped := bare
		caped.Back = "red cape"
		without, with := m.Compose(s, bare), m.Compose(s, caped)
		body := m.Bodies["pale"]
		behind, front := 0, 0
		for y := 0; y < m.CellH; y++ {
			for x := 0; x < m.CellW; x++ {
				onBody := s.Body.At(body*m.CellW+x, y)[3] == 255
				fronted := s.BackFront.At(m.Backs["red cape"]*m.CellW+x, y)[3] > 0
				switch {
				case fronted:
					front++
				case onBody && with.At(x, y) != without.At(x, y):
					t.Errorf("%s: the cape covers the body at (%d,%d)", b, x, y)
					return
				case !onBody && with.At(x, y) != without.At(x, y):
					behind++
				}
			}
		}
		if behind == 0 || front == 0 {
			t.Errorf("%s: the cape shows %d pixels behind and %d in front; want both", b, behind, front)
		}
	}
}
