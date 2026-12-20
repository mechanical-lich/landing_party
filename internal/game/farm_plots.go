package game

import (
	"fmt"
	"sort"
	"strings"

	"github.com/mechanical-lich/landing_party/internal/components"
	"github.com/mechanical-lich/landing_party/internal/generation"
	"github.com/mechanical-lich/landing_party/internal/lives"
	"github.com/mechanical-lich/landing_party/internal/mapdef"
	"github.com/mechanical-lich/landing_party/internal/settlement"
	"github.com/mechanical-lich/landing_party/internal/storage"
	"github.com/mechanical-lich/landing_party/internal/workerai"
	"github.com/mechanical-lich/landing_party/internal/world"
	"github.com/mechanical-lich/ml-rogue-lib/pkg/rlcomponents"
	"github.com/mechanical-lich/mlge/ecs"
	"github.com/mechanical-lich/mlge/message"
)

// Farming, stage 2 (docs/brainstorm/farming_plan.md, docs/developer/
// farming.md): farm plots on a site and grow trays aboard, sown with crops
// whose seed is foraged from wild plants. A crop grows where its needs
// (lives.CropSpecies.Needs) are met: a plot by its biome's climate, a tray
// by the farm rules' tray_climate.

// climateOf is what a plot or tray at (x, y) on level gives a crop: a
// tray's own climate, else the biome's under it (none off any biome: the
// ship, a station).
func climateOf(level *world.Level, v *components.VatComponent, x, y int) lives.Climate {
	if v.Tray {
		return lives.Get().Farm.TrayClimate
	}
	if level == nil {
		return nil
	}
	if b := generation.GetBiome(level.GetBiome(x, y)); b != nil {
		return lives.Climate(b.Climate)
	}
	return nil
}

// growerPos is a grower's tile.
func growerPos(e *ecs.Entity) (int, int, int) {
	pc := e.GetComponent(rlcomponents.Position).(*rlcomponents.PositionComponent)
	return pc.GetX(), pc.GetY(), pc.GetZ()
}

// cropName is a crop's name for the player: its own, else its harvest
// item's.
func cropName(c *lives.CropSpecies) string {
	if c == nil {
		return ""
	}
	if c.Name != "" {
		return c.Name
	}
	return displayMaterialName(c.Item)
}

// seedHeld is the seed of each crop in the settlement's stores on level.
func seedHeld(level *world.Level, settlementName string) map[string]int {
	out := map[string]int{}
	if level == nil || settlementName == "" {
		return out
	}
	var names []string
	for _, c := range lives.Get().Farm.Crops {
		names = append(names, c.Seed)
	}
	counts := storage.CountAll(storage.LevelProvider{Level: level}, []string{settlementName}, names)
	for _, c := range lives.Get().Farm.Crops {
		out[c.ID] = counts[c.Seed]
	}
	return out
}

// pickCrop chooses a crop for a plot with none: the first crop (in data
// order) held as seed in the stores that grows there. A plot with nothing
// it can grow stays tilled.
func pickCrop(level *world.Level, st *settlement.Settlement, plot *ecs.Entity) {
	v := components.VatOf(plot)
	if v == nil || !v.Plot || v.Crop != "" || v.Sown || st == nil {
		return
	}
	x, y, _ := growerPos(plot)
	cl := climateOf(level, v, x, y)
	held := seedHeld(level, st.Name)
	for i := range lives.Get().Farm.Crops {
		c := &lives.Get().Farm.Crops[i]
		if held[c.ID] > 0 && c.GrowsIn(cl) {
			v.Crop = c.ID
			return
		}
	}
}

// whyNot is why crop c will not grow at a plot with climate cl, in words
// (DRAFT), "" when it grows there.
func whyNot(c *lives.CropSpecies, cl lives.Climate) string {
	unmet := c.Unmet(cl)
	if len(unmet) == 0 {
		return ""
	}
	var parts []string
	for _, axis := range unmet {
		here := cl[axis]
		if here == "" {
			here = "none"
		}
		parts = append(parts, needText(c, axis, here))
	}
	return strings.Join(parts, ", ")
}

// needText is one unmet need in words (DRAFT): "needs a cold climate
// (here: temperate)".
func needText(c *lives.CropSpecies, axis, here string) string {
	want := c.NeedText(axis)
	switch axis {
	case "temp":
		return fmt.Sprintf("needs a %s climate (here: %s)", want, here) // DRAFT
	case "ground":
		return fmt.Sprintf("needs %s ground (here: %s)", want, here) // DRAFT
	case "air":
		return fmt.Sprintf("needs %s air (here: %s)", want, here) // DRAFT
	}
	return fmt.Sprintf("needs %s (here: %s)", want, here) // DRAFT
}

// climateText is a climate in words (DRAFT): "light, temperate, soil,
// breathable air".
func climateText(cl lives.Climate) string {
	if len(cl) == 0 {
		return "no ground to grow in" // DRAFT
	}
	var parts []string
	for _, axis := range lives.NeedAxes {
		v := cl[axis]
		if v == "" {
			v = "none"
		}
		switch axis {
		case "temp":
			parts = append(parts, v)
		case "light":
			parts = append(parts, v)
		case "ground":
			parts = append(parts, v+" ground") // DRAFT
		case "air":
			parts = append(parts, v+" air") // DRAFT
		}
	}
	return strings.Join(parts, ", ")
}

// sowPlot is the player's sow order on a plot or tray (the inspector's
// Sow): crop id chosen for it. It returns why it is refused (DRAFT), ""
// when the crop is chosen; the Farmer sows it once its seed is in the
// stores.
func sowPlot(level *world.Level, st *settlement.Settlement, plot *ecs.Entity, id string) string {
	v := components.VatOf(plot)
	c := lives.Get().Farm.CropByID(id)
	switch {
	case v == nil || !v.Plot:
		return "Only a farm plot or a grow tray is sown." // DRAFT
	case c == nil:
		return "No such crop." // DRAFT
	}
	x, y, z := growerPos(plot)
	if why := whyNot(c, climateOf(level, v, x, y)); why != "" {
		return fmt.Sprintf("%s will not grow here: %s.", cropName(c), why) // DRAFT
	}
	switch {
	case v.Sown && v.Crop == id:
		return cropName(c) + " is already growing here." // DRAFT
	case v.Sown:
		return fmt.Sprintf("%s is growing here; choose again after the harvest.", cropName(lives.CropOf(v))) // DRAFT
	}
	if v.Crop != id {
		workerai.CancelSowing(st, x, y, z)
	}
	v.Crop = id
	return ""
}

// plotLines is the entity inspector's section for a plot or tray (DRAFT):
// its crop and how it grows, what the ground gives, and each crop's
// chance there with the seed held.
func plotLines(level *world.Level, e *ecs.Entity) []string {
	v := components.VatOf(e)
	if v == nil || !v.Plot {
		return nil
	}
	now := 0
	if lives.Now != nil {
		now = lives.Now()
	}
	x, y, _ := growerPos(e)
	cl := climateOf(level, v, x, y)
	var out []string
	c := lives.CropOf(v)
	switch {
	case c == nil:
		out = append(out, "Crop: none chosen. A plot is sown with a crop held as seed that grows here.") // DRAFT
	case !v.Sown:
		out = append(out, fmt.Sprintf("Crop: %s, waiting to be sown (one %s from the stores).", cropName(c), displayMaterialName(c.Seed))) // DRAFT
	default:
		out = append(out, fmt.Sprintf("Crop: %s, %d%% grown (ripe in %d days of tending; %d %s and %d seed a harvest).", cropName(c), lives.VatPercent(v), c.GrowDays, c.Yield, c.Item, c.SeedBack)) // DRAFT
		switch {
		case lives.VatRipe(v):
			out = append(out, "Ripe: waiting for a Farmer to harvest it.") // DRAFT
		case lives.VatTended(v, now):
			out = append(out, "Tended: growing.") // DRAFT
		default:
			out = append(out, "Untended: not growing until a Farmer tends it.") // DRAFT
		}
	}
	if v.Tray {
		out = append(out, "A tray gives: "+climateText(cl)) // DRAFT
	} else {
		out = append(out, "The ground here gives: "+climateText(cl)) // DRAFT
	}
	name := ""
	if level != nil {
		name = levelSettlement(level)
	}
	crew := v.Owner != "" && strings.Contains(v.Owner, ":") // a faction settlement's (farming stage 4)
	if crew {
		name = v.Owner
	}
	held := seedHeld(level, name)
	for i := range lives.Get().Farm.Crops {
		sp := &lives.Get().Farm.Crops[i]
		if why := whyNot(sp, cl); why != "" {
			out = append(out, fmt.Sprintf("%s: will not grow here: %s.", cropName(sp), why)) // DRAFT
		} else {
			out = append(out, fmt.Sprintf("%s: grows here (seed in the stores: %d).", cropName(sp), held[sp.ID])) // DRAFT
		}
	}
	if crew {
		out = append(out, "Its crew have no jobs: any of them farms.") // DRAFT
	} else if level != nil {
		if n := farmersOn(level); n == 0 {
			out = append(out, "Nobody here is a Farmer.") // DRAFT
		} else {
			out = append(out, fmt.Sprintf("Farmers here: %d", n)) // DRAFT
		}
	}
	return out
}

// mapCrops is the crops a map type can grow outdoors (in a farm plot on any
// of its biomes), by name in data order: the Star Map's hint.
func mapCrops(mapID string) []string {
	md := mapdef.ByID(mapID)
	if md == nil {
		return nil
	}
	ids := append([]string(nil), md.BiomeMap.Biomes...)
	if md.BiomeMap.Single != "" {
		ids = append(ids, md.BiomeMap.Single)
	}
	var climates []lives.Climate
	for _, id := range ids {
		if b := generation.GetBiome(id); b != nil && len(b.Climate) > 0 {
			climates = append(climates, lives.Climate(b.Climate))
		}
	}
	var out []string
	for i := range lives.Get().Farm.Crops {
		c := &lives.Get().Farm.Crops[i]
		for _, cl := range climates {
			if c.GrowsIn(cl) {
				out = append(out, cropName(c))
				break
			}
		}
	}
	return out
}

// trayCrops is the crops a grow tray can grow, by name in data order.
func trayCrops() []string {
	var out []string
	cl := lives.Get().Farm.TrayClimate
	for i := range lives.Get().Farm.Crops {
		if c := &lives.Get().Farm.Crops[i]; c.GrowsIn(cl) {
			out = append(out, cropName(c))
		}
	}
	return out
}

// growerKind is "vat", "plot" or "tray".
func growerKind(v *components.VatComponent) string {
	switch {
	case !v.Plot:
		return "vat"
	case v.Tray:
		return "tray"
	}
	return "plot"
}

// growerPhrase is a count of growers by kind in words (DRAFT): "a vat", "2
// plots", "a vat and 2 trays"; one says whether the count is one.
func growerPhrase(counts map[string]int) (string, bool) {
	var parts []string
	total := 0
	for _, k := range []string{"vat", "plot", "tray"} {
		n := counts[k]
		total += n
		switch {
		case n == 1:
			parts = append(parts, "a "+k)
		case n > 1:
			parts = append(parts, fmt.Sprintf("%d %ss", n, k))
		}
	}
	return strings.Join(parts, " and "), total == 1
}

// cropsHeldText lists the seed held, for a line (DRAFT): "Grain 6, Tuber 2".
func cropsHeldText(held map[string]int) string {
	ids := make([]string, 0, len(held))
	for id, n := range held {
		if n > 0 {
			ids = append(ids, id)
		}
	}
	sort.Strings(ids)
	var parts []string
	for _, id := range ids {
		parts = append(parts, fmt.Sprintf("%s %d", cropName(lives.Get().Farm.CropByID(id)), held[id]))
	}
	return strings.Join(parts, ", ")
}

// sowFromInspector is the inspector's Sow: the crop chosen for the plot
// (sowPlot), its refusal posted as a message too.
func (s *MainState) sowFromInspector(plot *ecs.Entity, crop string) string {
	why := sowPlot(s.level, s.MainSettlement, plot, crop)
	if why != "" {
		message.PostMessage("Farm", why)
	} else {
		message.PostMessage("Farm", cropName(lives.Get().Farm.CropByID(crop))+" will be sown here.") // DRAFT
	}
	return why
}

// cropsHint is the Star Map's line of what a kind of world grows in a farm
// plot (DRAFT), "" for a map type with no ground (a station, a boarding).
func cropsHint(mapID string) string {
	md := mapdef.ByID(mapID)
	if md == nil || len(md.BiomeMap.Biomes) == 0 && md.BiomeMap.Single == "" {
		return ""
	}
	crops := mapCrops(mapID)
	if len(crops) == 0 {
		return "Grows: nothing we know" // DRAFT
	}
	return "Grows: " + strings.Join(crops, ", ") // DRAFT
}
