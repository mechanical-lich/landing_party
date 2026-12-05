package game

import "testing"

// The Star Map's resource hint is read from the map type's data: a world
// whose biomes place no trees shows no wood, the alien biosphere is the
// fibre world (materials stage 2: alien flora drops fibre), and every planet
// or rock with ore veins shows metal.
func TestWorldYieldEstimate(t *testing.T) {
	if err := LoadPlanetLabData(); err != nil {
		t.Fatalf("load map data: %v", err)
	}
	get := func(id string) worldYield {
		t.Helper()
		y, ok := yieldFor(id)
		if !ok {
			t.Fatalf("no yield for map %q", id)
		}
		for _, v := range []float64{y.Wood, y.Fibre, y.Metal} {
			if v < 0 || v > 1 {
				t.Fatalf("map %q: value %v outside 0..1 (%+v)", id, v, y)
			}
		}
		return y
	}

	earth, alien, ocean, moon, belt := get("earth_like"), get("alien"), get("ocean_planet"), get("moon"), get("asteroid")

	// Treeless worlds: no wood.
	for id, y := range map[string]worldYield{"ocean_planet": ocean, "moon": moon, "asteroid": belt} {
		if y.Wood != 0 {
			t.Errorf("%s has no trees but shows wood %v", id, y.Wood)
		}
	}
	// The temperate world's four tree biomes make it the wood world.
	if earth.Wood != 1 {
		t.Errorf("earth_like wood = %v, want 1 (the most wood)", earth.Wood)
	}
	if alien.Wood <= 0 || alien.Wood >= earth.Wood {
		t.Errorf("alien wood = %v, want some but less than earth_like's %v", alien.Wood, earth.Wood)
	}
	// Alien flora is the fibre.
	if alien.Fibre != 1 || earth.Fibre <= 0 || earth.Fibre >= alien.Fibre {
		t.Errorf("fibre: alien %v, earth_like %v; want alien 1, earth_like some", alien.Fibre, earth.Fibre)
	}
	if moon.Fibre != 0 || ocean.Fibre != 0 {
		t.Errorf("moon %v / ocean %v fibre, want none", moon.Fibre, ocean.Fibre)
	}
	// Ore veins are metal; crystal veins are glass and are not counted.
	for id, y := range map[string]worldYield{"earth_like": earth, "moon": moon, "asteroid": belt, "ocean_planet": ocean} {
		if y.Metal <= 0 {
			t.Errorf("%s has ore veins but shows no metal", id)
		}
	}
	if st := get("abandoned_station"); st != (worldYield{}) {
		t.Errorf("abandoned_station places no flora or ore, got %+v", st)
	}
	if _, ok := yieldFor("no_such_map"); ok {
		t.Error("unknown map should have no yield")
	}
}

func TestYieldWord(t *testing.T) {
	for v, want := range map[float64]string{0: "none", 0.2: "scarce", 0.5: "some", 1: "rich"} {
		if got := yieldWord(v); got != want {
			t.Errorf("yieldWord(%v) = %q, want %q", v, got, want)
		}
	}
}
