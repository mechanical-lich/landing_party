package game

import (
	"fmt"
	"sort"
	"strings"

	"github.com/mechanical-lich/landing_party/internal/campaign"
	"github.com/mechanical-lich/landing_party/internal/components"
	"github.com/mechanical-lich/landing_party/internal/generation"
	"github.com/mechanical-lich/landing_party/internal/settlement"
	"github.com/mechanical-lich/mlge/state"
)

// vmHive is the vmtest debug verb "hive" on the site on screen's first hive
// presence (the hive rework's frames: docs/developer/vmtest.md):
//
//	hive roster          one body of every type in a row south of its centre
//	                     (both sprite frames: "hive frame" flips them)
//	hive frame           flips every hive body's sprite to its other frame
//	hive mature <type>   the nearest idle body that may mature into <type>
//	                     goes into a pod where it stands
//	hive node            stands a Hive Node by the centre
//	hive biomass <n>     puts n biomass into its pools
//
// It reports the bodies, the cap and the nodes.
func vmHive(cur state.StateInterface, rest string) (string, error) {
	s, ok := cur.(*MainState)
	if !ok || s.level == nil || s.location() == nil {
		return "", fmt.Errorf("hive needs a site on screen")
	}
	loc := s.location()
	var p *campaign.FactionPresence
	var d *campaign.Doctrine
	for i := range loc.Factions {
		if dd := campaign.LoadFactionData().Doctrine(loc.Factions[i].Doctrine); dd != nil && isHiveDoctrine(dd) {
			p, d = &loc.Factions[i], dd
			break
		}
	}
	if p == nil {
		return "", fmt.Errorf("no hive presence here")
	}
	name := factionSettlementName(p, loc.ID)
	st := settlement.Settlements[name]
	cx, cy, cz, ok := generation.Origin(s.level, factionOriginKey(p.ID))
	if st == nil || !ok {
		return "", fmt.Errorf("presence %s is not built on this level", p.ID)
	}
	f := strings.Fields(rest)
	verb := ""
	if len(f) > 0 {
		verb = f[0]
	}
	switch verb {
	case "roster":
		keys := make([]string, 0, len(d.Types))
		for k := range d.Types {
			keys = append(keys, k)
		}
		sort.Slice(keys, func(i, j int) bool { return d.Types[keys[i]].SpriteDX < d.Types[keys[j]].SpriteDX })
		// On open ground south of the walls' ring, two tiles apart, in
		// sheet order (left to right as on the sheet).
		ry := cy + hiveWallRing(d) + 4
		for i, k := range keys {
			x, y, z := freeLandingTile(s.level, cx-len(keys)+2*i, ry, cz)
			if e := spawnHiveCrew(s.level, d, p, name, k, x, y, z, false); e != nil {
				e.GetComponent(components.Appearance).(*components.AppearanceComponent).Bounce = false
				if wc, ok := e.GetComponent(components.Worker).(*components.WorkerComponent); ok {
					wc.Rooted = true // held in the row for the frames
				}
			}
		}
		s.camera.CenterOn(cx, ry, cz)
	case "frame":
		for _, e := range hiveBodies(s.level, p.ID, name) {
			if a, ok := e.GetComponent(components.Appearance).(*components.AppearanceComponent); ok {
				a.Bounce = !a.Bounce
			}
		}
	case "mature":
		if len(f) != 2 {
			return "", fmt.Errorf("usage: hive mature <type>")
		}
		done := false
		for _, e := range settlementWorkers(s.level, name) {
			pc, _ := entityPos(e)
			if maturingInto(e) == "" && orderMature(s.level, e, f[1], pc.GetX(), pc.GetY(), pc.GetZ()) != nil {
				s.camera.CenterOn(pc.GetX(), pc.GetY(), pc.GetZ())
				done = true
				break
			}
		}
		if !done {
			return "", fmt.Errorf("no body may mature into %s here", f[1])
		}
	case "node":
		x, y, ok := hiveSite(s.level, cx, cy, cz, hiveRadius(d), p.Seed+int64(hiveNodes(s.level, d, st))*7)
		if !ok {
			return "", fmt.Errorf("no lichen site for a node")
		}
		placeHiveThing(s.level, d.Settlement.Spawn.Node, p.ID, name, x, y, cz)
	case "biomass":
		n := 0
		if len(f) == 2 {
			fmt.Sscanf(f[1], "%d", &n)
		}
		fillFactionStock(s.level, name, map[string]int{"biomass": n}, cx, cy, cz)
	case "":
	default:
		return "", fmt.Errorf("usage: hive [roster|frame|mature <type>|node|biomass <n>]")
	}
	b, cap, nodes, state := hiveSpawnState(s.level, d, p, st, crewCap(s.campaign, loc, d, p))
	return fmt.Sprintf("bodies %d cap %d nodes %d %s", b, cap, nodes, state), nil
}
