package campaign

import (
	"fmt"
	"hash/fnv"
	"math"
	"math/rand"
	"slices"
	"sort"

	"github.com/mechanical-lich/landing_party/internal/derelict"
	"github.com/mechanical-lich/landing_party/internal/history"
)

// Derelicts adrift (getting_a_ship_plan.md, section 4 and stage 3;
// multiple_ships_plan.md, "6. Derelicts adrift"). A derelict adrift is a
// ship in the one list with no owner and no flight, carrying a Derelict
// part (its hull's class, its make, decay and corruption, its seed), at a
// place of its own in space away from every world: a location of kind
// DriftKind, a point with nothing to land on. Its deck is the entry's own
// level, built the first time the player goes there, reached through a
// deck location as a boarded ship's is (faction_intercept.go): kind
// encounter, its ID the ship's, its Boarding marked Derelict.
//
// They come from two places:
//
//   - **History:** a random number up to the campaign's max (the New
//     Expedition box; by default the galaxy size's derelicts_max), rolled
//     when the campaign is made from a source of its own, after everything
//     else, so nothing else moves. Where the galaxy has a star-age people
//     that is gone, died out or fled (the owner, 2026-12-19), they are
//     its ships, in its makes, decayed by how long ago it fell or left.
//   - **Play:** a rival ship whose hop goes wrong (faction_hop.go) is left
//     adrift a little short of where it was going, in its faction's make.
//     These do not count against the max.
//
// A derelict floats unseen until found, by the means a site is found: a
// scan, the scanner's watch as a ship of the player's passes, a quest's
// star charts (the owner: "Floating until found like sites."). Sight on
// arrival does not find one: it is a hull, not a star. Found, its place is
// on the Star Map and a destination; arriving there, the ship goes into
// orbit of its deck. Claiming it is stage 1's rule: nobody is aboard, so
// the helm is enough (ship_claim.go).

// DriftKind is a derelict's place adrift: a point in space with nothing to
// land on. It has no site of its own (HasSite); its deck is its ship's.
const DriftKind = "drift"

// Derelict is a derelict adrift's own part of its ship entry: what its deck
// is built from. Saved with the ship.
type Derelict struct {
	// Class is the hull it is built as (crashed_ship's class: scout,
	// freighter, colony, warship; "saucer" for a grey ship).
	Class string `json:"class"`
	// Make, Decay and Corruption are its look (internal/derelict); Make is
	// "" on a saucer, which keeps its own hull.
	Make       string `json:"make,omitempty"`
	Decay      int    `json:"decay"`
	Corruption int    `json:"corruption,omitempty"`
	// Seed is its own: its deck's layout and decay are built from it.
	Seed int64 `json:"seed"`
	// Occupants is crashed_ship's: "cryo" leaves sleepers in its cryo bay,
	// "none" nobody.
	Occupants string `json:"occupants,omitempty"`
	// Civ is the gone people (extinct or fled) whose ship it was ("" none).
	Civ string `json:"civ,omitempty"`
	// Faction and Doctrine are a rival ship's lost to a hop ("" for one
	// from history).
	Faction  string `json:"faction,omitempty"`
	Doctrine string `json:"doctrine,omitempty"`
}

// Look is the derelict's make and condition.
func (d *Derelict) Look() derelict.Look {
	return derelict.Look{Kind: derelict.Ship, Make: d.Make, Decay: d.Decay, Corruption: d.Corruption}
}

// HasHelm reports whether its hull still has a helm on its bridge: not a
// scrap hull, not one decayed past the rules' no_helm_decay (then it is
// salvage unless the player builds a helm).
func (d *Derelict) HasHelm() bool { return derelict.HasHelm(d.Look()) }

// DerelictsDefault is the New Expedition "Max derelicts" box's default for a
// galaxy of size ("" the default size): its derelicts_max.
func DerelictsDefault(size string) int {
	return genConfig().Galaxy.size(size).DerelictsMax
}

// derelictSalt keeps the derelicts' source apart from the campaign's other
// streams seeded from its seed ("Drift").
const derelictSalt = 0x4472696674

// rollDerelicts adds a random number of derelicts adrift, up to max: each
// at a free point in the galaxy, with its look from its own seed. Drawn
// from a source of its own, after everything else is made.
func (c *Campaign) rollDerelicts(max int) {
	if max <= 0 || c.Galaxy == nil {
		return
	}
	rules := derelict.AdriftData()
	rng := rand.New(rand.NewSource(c.Seed*2_862_933_555_777_941_757 + derelictSalt))
	n := rng.Intn(max + 1)
	gone := c.goneStarAge()
	for i := 0; i < n; i++ {
		seed := rng.Int63()
		x, y, ok := c.driftPoint(rng, rules)
		if !ok {
			continue // the galaxy is too crowded for it: left out
		}
		c.DriftSeq++
		c.addDerelict(fmt.Sprintf("derelict%d", c.DriftSeq), c.rollDerelict(seed, gone, rules), x, y)
	}
}

// driftPoint is a point inside the galaxy's disc at least rules.Clear from
// every place, drawn from rng; ok false when none was found in the tries.
func (c *Campaign) driftPoint(rng *rand.Rand, rules derelict.AdriftRules) (float64, float64, bool) {
	g := c.Galaxy
	for try := 0; try < rules.PlaceAttempts; try++ {
		a := rng.Float64() * 2 * math.Pi
		r := g.Radius * math.Sqrt(rng.Float64())
		x, y := g.CX+math.Cos(a)*r, g.CY+math.Sin(a)*r
		clear := true
		for _, l := range c.Locations {
			if math.Hypot(l.X-x, l.Y-y) < rules.Clear {
				clear = false
				break
			}
		}
		if clear {
			return x, y, true
		}
	}
	return 0, 0, false
}

// rollDerelict is a derelict from history, from its own seed: its class,
// then its look (internal/derelict's roll); a gone people's ship takes one
// of that people's makes and the decay of how long ago it fell or left.
func (c *Campaign) rollDerelict(seed int64, gone []*history.Civ, rules derelict.AdriftRules) Derelict {
	r := rand.New(rand.NewSource(seed))
	class := derelict.Pick(r, rules.ClassWeights)
	look := derelict.RollShip(class, seed)
	d := Derelict{Class: class, Make: look.Make, Decay: look.Decay, Corruption: look.Corruption, Seed: seed, Occupants: "none"}
	cryo := r.Intn(100) < 40
	pick := r.Intn(max(len(gone), 1))
	makeRoll := r.Intn(1 << 30)
	decayRoll := r.Float64()
	if class == "colony" && cryo {
		d.Occupants = "cryo" // its colonists still in their berths
	}
	if len(gone) > 0 {
		civ := gone[pick]
		d.Civ = civ.ID
		if makes := c.civMakes(civ, rules); len(makes) > 0 {
			d.Make = makes[makeRoll%len(makes)]
		}
		d.Decay = c.fellDecay(civ, decayRoll, rules)
	}
	if derelict.Force != nil { // a debug or test override wins, as for any wreck
		l := derelict.Force(d.Look())
		d.Make, d.Decay, d.Corruption = l.Make, l.Decay, l.Corruption
	}
	return d
}

// goneStarAge is the galaxy's star-age peoples that are gone: spacefaring
// civs extinct or fled (the owner, 2026-12-19: a people that fled counts),
// by ID.
func (c *Campaign) goneStarAge() []*history.Civ {
	if c.History == nil {
		return nil
	}
	var out []*history.Civ
	for _, civ := range c.History.Civs {
		if civ.Tech == history.TechSpacefaring && (civ.Fate == history.FateExtinct || civ.Fate == history.FateFled) {
			out = append(out, civ)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out
}

// civMakes is the hull styles a gone people built in: rules.CivMakes of the
// ship makes (never the gate builders'), the same for every derelict of
// theirs, drawn from the campaign seed and the people.
func (c *Campaign) civMakes(civ *history.Civ, rules derelict.AdriftRules) []string {
	var pool []string
	for _, m := range derelict.Get().ShipMakes {
		if m != "builder" {
			pool = append(pool, m)
		}
	}
	if len(pool) == 0 {
		return nil
	}
	h := fnv.New64a()
	h.Write([]byte(civ.ID))
	r := rand.New(rand.NewSource(c.Seed ^ int64(h.Sum64()&0x7fffffffffffffff)))
	r.Shuffle(len(pool), func(i, j int) { pool[i], pool[j] = pool[j], pool[i] })
	return pool[:min(rules.CivMakes, len(pool))]
}

// fellDecay is the decay of a gone people's ship by how long ago the people
// fell or left (leftDate): each of rules.FellDecayDays passed is a level
// worse. roll (0..1) makes one in five a level cleaner than its age, a ship
// sealed well.
func (c *Campaign) fellDecay(civ *history.Civ, roll float64, rules derelict.AdriftRules) int {
	age := -int(min(c.leftDate(civ), 0))
	decay := derelict.Clean
	for _, t := range rules.FellDecayDays {
		if age >= t {
			decay++
		}
	}
	if roll < 0.2 && decay > derelict.Clean {
		decay--
	}
	return min(decay, derelict.Derelict)
}

// leftDate is when a gone people fell or left: its last event on a world
// it died out on or fled, else (a people with no such world) its last
// event. Its later passing through is not staying.
func (c *Campaign) leftDate(civ *history.Civ) history.StarDate {
	var left, last history.StarDate
	seenLeft, seenLast := false, false
	for _, ev := range c.History.Events {
		if !slices.Contains(ev.Civs, civ.ID) {
			continue
		}
		if !seenLast || ev.Date > last {
			last, seenLast = ev.Date, true
		}
		if site := c.History.Sites[ev.Site]; site != nil {
			if o := site.Outcomes[civ.ID]; (o == history.OutcomeFled || o == history.OutcomeDied) && (!seenLeft || ev.Date > left) {
				left, seenLeft = ev.Date, true
			}
		}
	}
	if seenLeft {
		return left
	}
	return last
}

// derelictWord is how a derelict's class reads ("colony ship").
func derelictWord(class string) string {
	switch class {
	case "colony":
		return "colony ship"
	case "":
		return "ship"
	}
	return class
}

// derelictName is a derelict's name on the Star Map: its class and the
// mark on its hull, read off its seed ("Derelict freighter KV-27"), so no
// two places share a name.
func derelictName(d *Derelict, id string) string {
	h := fnv.New32a()
	h.Write([]byte(id))
	v := uint32(d.Seed) ^ h.Sum32()
	mark := fmt.Sprintf("%c%c-%02d", 'A'+v%26, 'A'+(v/26)%26, (v/676)%100)
	return "Derelict " + derelictWord(d.Class) + " " + mark // DRAFT
}

// addDerelict puts a derelict adrift d, ship id, at (x, y): its place and
// its entry, unseen.
func (c *Campaign) addDerelict(id string, d Derelict, x, y float64) *Ship {
	place := &Location{
		ID: "adrift_" + id, Name: derelictName(&d, id), Kind: DriftKind,
		Seed: d.Seed, X: x, Y: y,
		Summary: "A ship adrift, dark and silent. Nobody answers. Go into orbit of it and beam a party across.", // DRAFT
	}
	c.Locations[place.ID] = place
	s := &Ship{ID: id, Owner: OwnerNone, Make: derelictMake(d.Class), LocationID: place.ID, Deck: true}
	s.Derelict = &d
	c.Ships = append(c.Ships, s)
	return s
}

// derelictMake is a derelict entry's make: its class (a claimed ship's make
// names its people's class, as a boarded rival's does), never one of
// data/hulls.json's hulls (a colony ship is not the colony hull).
func derelictMake(class string) string {
	if class == "colony" {
		return "colony ship"
	}
	return class
}

// Derelicts is every derelict adrift (an ownerless entry with a Derelict
// part), in list order.
func (c *Campaign) Derelicts() []*Ship {
	if c == nil {
		return nil
	}
	var out []*Ship
	for _, s := range c.Ships {
		if s.Derelict != nil {
			out = append(out, s)
		}
	}
	return out
}

// DerelictAt is the derelict adrift at place locID, nil for none.
func (c *Campaign) DerelictAt(locID string) *Ship {
	for _, s := range c.Derelicts() {
		if s.LocationID == locID {
			return s
		}
	}
	return nil
}

// DerelictFound reports whether s's place has been found.
func (c *Campaign) DerelictFound(s *Ship) bool {
	if s == nil || s.Derelict == nil {
		return false
	}
	loc := c.Locations[s.LocationID]
	return loc != nil && (loc.Seen || loc.Identified)
}

// FindDerelict makes derelict s found: its place seen and identified, a
// destination, and its deck a location the game can build. It reports
// whether that was news.
func (c *Campaign) FindDerelict(s *Ship) bool {
	if s == nil || s.Derelict == nil {
		return false
	}
	place := c.Locations[s.LocationID]
	if place == nil {
		return false
	}
	news := !place.Seen && !place.Identified
	place.Seen, place.Identified = true, true
	c.derelictDeck(s)
	return news
}

// findDerelictsWithin finds every derelict adrift within r of (x, y),
// returning the places newly found, nearest first.
func (c *Campaign) findDerelictsWithin(x, y, r float64) []*Location {
	var out []*Location
	for _, s := range c.Derelicts() {
		place := c.Locations[s.LocationID]
		if place == nil || math.Hypot(place.X-x, place.Y-y) > r {
			continue
		}
		if c.FindDerelict(s) {
			out = append(out, place)
		}
	}
	sort.SliceStable(out, func(i, j int) bool {
		return math.Hypot(out[i].X-x, out[i].Y-y) < math.Hypot(out[j].X-x, out[j].Y-y)
	})
	return out
}

// derelictDeck is derelict s's deck location, made the first time it is
// asked for: kind encounter, its ID the ship's, at its place, its Boarding
// a ship with no crew (Taken) marked Derelict. The level is built by the
// game when the player first goes aboard.
func (c *Campaign) derelictDeck(s *Ship) *Location {
	if loc := c.Locations[s.ID]; loc != nil {
		return loc
	}
	place := c.Locations[s.LocationID]
	d := s.Derelict
	name := derelictName(d, s.ID)
	if place != nil {
		name = place.Name
	}
	loc := &Location{
		ID: s.ID, Name: name, Kind: EncounterKind, MapID: "boarding", ScenarioID: "boarding",
		Seed: d.Seed, Identified: true,
		Boarding: &Boarding{FleetID: s.ID, Faction: d.Faction, Doctrine: d.Doctrine, Class: d.Class, Taken: true, Derelict: true},
	}
	if place != nil {
		loc.X, loc.Y = place.X, place.Y
	}
	c.Locations[loc.ID] = loc
	return loc
}

// isDerelictPlace reports a derelict's place or its deck: kept out of the
// galaxy's own spacing (tooClose), so placing anything later never moves
// for them.
func (l *Location) isDerelictPlace() bool {
	return l != nil && (l.Kind == DriftKind || l.Boarding != nil && l.Boarding.Derelict)
}

// leaveAdrift marks f's ship, lost to a hop gone wrong on its way to f.ToID,
// to be left adrift a little short of it (rules.HopBack along its flight),
// in its faction's make, with occupants aboard and its look from seed. The
// entry keeps its fleet until the day's walk is done (settleAdrift), so the
// walk sees the fleets it always saw.
func (c *Campaign) leaveAdrift(d *Doctrine, f *Fleet, occupants string, seed int64) {
	s := c.ShipOfFleet(f)
	to := c.Locations[f.ToID]
	if s == nil || to == nil {
		return
	}
	class := c.shipClass(d, f)
	if d != nil && d.Ships != nil && d.Ships.Marker == "saucer" {
		class = "saucer"
	}
	look := derelict.RollShip(class, seed)
	dl := &Derelict{Class: class, Make: look.Make, Decay: look.Decay, Corruption: look.Corruption, Seed: seed,
		Occupants: occupants, Faction: f.Presence.Faction, Doctrine: f.Presence.Doctrine}
	if class == "saucer" {
		dl.Make, dl.Decay, dl.Corruption = "", derelict.Clean, 0 // a saucer keeps its own hull, newly lost
	}
	back := derelict.AdriftData().HopBack
	dx, dy := f.FromX-f.ToX, f.FromY-f.ToY
	x, y := to.X+back, to.Y
	if dist := math.Hypot(dx, dy); dist > 0 {
		k := min(back, dist/2) / dist
		x, y = to.X+dx*k, to.Y+dy*k
	}
	place := &Location{
		ID: "adrift_" + s.ID, Name: derelictName(dl, s.ID), Kind: DriftKind,
		Seed: seed, X: x, Y: y,
		Summary: "A ship that came out of its jump late and silent, adrift short of " + to.Name + ". Nobody answers. Go into orbit of it and beam a party across.", // DRAFT
	}
	c.Locations[place.ID] = place
	s.Derelict, s.LocationID, s.Deck = dl, place.ID, true
}

// settleAdrift ends the fleets of the ships left adrift on the day's walk:
// each stays in the list with no owner and no fleet, where it was left.
// Called before the walk's gone fleets are removed.
func (c *Campaign) settleAdrift() {
	for _, s := range c.Ships {
		if s.Derelict != nil && s.Fleet != nil {
			s.Owner, s.Fleet = OwnerNone, nil
		}
	}
}
