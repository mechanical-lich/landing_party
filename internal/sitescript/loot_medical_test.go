package sitescript_test

import (
	"testing"

	"github.com/mechanical-lich/landing_party/internal/components"
	"github.com/mechanical-lich/landing_party/internal/sitescript"
	"github.com/mechanical-lich/landing_party/internal/sitescript/sitescripttest"
)

// An old station's medical locker holds medicine about half the time, one to
// three of it, each an item of its own.
func TestMedicalLockerHoldsMedicine(t *testing.T) {
	sitescripttest.LoadData(t)
	contentScript(t, "medical_locker", `
function generate(x, y, w, h)
    sz = get_surface_z(x, y)
    spawn_entity("storage_locker", x + 1, y + 1, sz)
    fill_container(x + 1, y + 1, sz, "medical")
endfunction
`)
	const lockers = 200
	found := map[int]int{}
	for seed := int64(1); seed <= lockers; seed++ {
		level := sitescripttest.FlatLevel(t, 12, 12)
		if err := sitescript.RunStructure(level, "medical_locker", 3, 3, 6, 6, nil, seed); err != nil {
			t.Fatal(err)
		}
		for _, e := range level.Entities {
			if st, ok := e.GetComponent(components.Storage).(*components.StorageComponent); ok {
				found[st.CountItem("medicine")]++
			}
		}
	}
	with := found[1] + found[2] + found[3]
	if with+found[0] != lockers || with < lockers*2/5 || with > lockers*3/5 {
		t.Errorf("medicine in the lockers, by how many: %v of %d", found, lockers)
	}
	for n := 1; n <= 3; n++ {
		if found[n] == 0 {
			t.Errorf("never %d: %v", n, found)
		}
	}
}
