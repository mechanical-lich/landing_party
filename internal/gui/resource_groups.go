package gui

import (
	"image/color"
	"strconv"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/mechanical-lich/mlge/text"
	"github.com/mechanical-lich/mlge/ui/minui"
)

// The resource bar's groups (materials_plan.md, "What else changes": the
// HUD's material slots grouped raw, made and food). Each group is headed by
// the owner's group icon on icons.png (row y = 32), and each slot shows its
// item's sprite before its count.

// Resource groups, in the order the bar draws them.
const (
	ResourceGroupRaw  = "raw"
	ResourceGroupMade = "made"
	ResourceGroupFood = "food"
)

// resourceGroupIcons is each group's icon on icons.png.
var resourceGroupIcons = map[string][2]int{
	ResourceGroupRaw:  {0, 32},
	ResourceGroupMade: {16, 32},
	ResourceGroupFood: {32, 32},
}

// ResourceIcon returns a slot's own icon (an item's sprite), nil for none.
// The game sets it (it knows the blueprints).
var ResourceIcon func(id string) *minui.Icon

// DefaultResourceGroup is a slot's group when the doctrine names none.
func DefaultResourceGroup(id string) string {
	switch id {
	case "brood", "cap", "larvae", "conversion":
		return "" // counts, not materials: no group icon
	case "food", "fruit", "algae", "meal", "ration_pack", "protein_bar":
		return ResourceGroupFood
	case "fuel", "plastic", "grey_alloy", "ferrite", "machine_parts", "circuits", "seals", "metal", "cloth", "leather":
		return ResourceGroupMade
	}
	return ResourceGroupRaw
}

// groupedResourceBar is the HUD's resource bar: minui's, drawn in groups.
type groupedResourceBar struct {
	*minui.ResourceBar
	groups map[string]string // slot id -> group
}

func newGroupedResourceBar(id string) *groupedResourceBar {
	return &groupedResourceBar{ResourceBar: minui.NewResourceBar(id), groups: map[string]string{}}
}

// groupOf is a slot's group.
func (rb *groupedResourceBar) groupOf(id string) string {
	if g, ok := rb.groups[id]; ok {
		return g
	}
	return DefaultResourceGroup(id)
}

// Draw draws the slots: a group's icon where a group starts, then each
// slot's item icon (when it has one) and its count.
func (rb *groupedResourceBar) Draw(screen *ebiten.Image) {
	if !rb.IsVisible() {
		return
	}
	style := rb.GetComputedStyle()
	theme := rb.GetTheme()
	absX, absY := rb.GetAbsolutePosition()
	b := rb.GetBounds()
	bounds := minui.Rect{X: absX, Y: absY, Width: b.Width, Height: b.Height}
	minui.DrawBackgroundWithTheme(screen, bounds, style, theme)
	content := minui.GetContentBounds(bounds, style)
	fontSize := 14
	if style.FontSize != nil {
		fontSize = *style.FontSize
	}
	textColor := color.RGBA{255, 255, 255, 255}
	if theme != nil {
		r, g, bl, a := theme.Colors.Text.RGBA()
		textColor = color.RGBA{uint8(r >> 8), uint8(g >> 8), uint8(bl >> 8), uint8(a >> 8)}
	}
	rb.walk(content.X, fontSize, func(x int, groupIcon *minui.Icon, icon *minui.Icon, iconX int, value string, valueX int, item *minui.ResourceItem) {
		if groupIcon != nil {
			groupIcon.Draw(screen, x, content.Y+(content.Height-16)/2)
		}
		if icon != nil {
			icon.Draw(screen, iconX, content.Y+(content.Height-icon.ScaledHeight())/2)
		}
		c := textColor
		if item.Color != nil {
			r, g, bl, a := item.Color.RGBA()
			c = color.RGBA{uint8(r >> 8), uint8(g >> 8), uint8(bl >> 8), uint8(a >> 8)}
		}
		text.Draw(screen, value, float64(fontSize), valueX, content.Y+(content.Height-fontSize)/2, c)
	})
}

// Layout sizes the bar to what Draw draws (minui's measures counts only).
func (rb *groupedResourceBar) Layout() {
	rb.ResourceBar.Layout()
	style := rb.GetComputedStyle()
	fontSize := 14
	if style.FontSize != nil {
		fontSize = *style.FontSize
	}
	pad := 0
	if style.Padding != nil {
		pad = style.Padding.Left + style.Padding.Right
	}
	b := rb.GetBounds()
	b.Width = rb.walk(0, fontSize, nil) + pad + 8
	rb.SetBounds(b)
}

// walk lays the slots out from x: for each, the group icon starting there
// (nil when the group goes on), the slot's icon and where it goes, and its
// count and where that goes. It returns the width used.
func (rb *groupedResourceBar) walk(x0, fontSize int, each func(x int, groupIcon, icon *minui.Icon, iconX int, value string, valueX int, item *minui.ResourceItem)) int {
	x := x0
	group := ""
	for i, item := range rb.Items {
		var groupIcon *minui.Icon
		gx := x
		if g := rb.groupOf(item.ID); g != group || i == 0 {
			if i > 0 {
				x += 14 // a wider gap between groups
			}
			group = g
			gx = x
			if at, ok := resourceGroupIcons[g]; ok {
				groupIcon = minui.NewIcon("icons", at[0], at[1], 16, 16)
				x += 16 + 6
			}
		} else {
			x += 10
		}
		icon := item.Icon
		if icon == nil && ResourceIcon != nil {
			icon = ResourceIcon(item.ID)
		}
		iconX := x
		if icon != nil {
			x += icon.ScaledWidth() + 2
		}
		value := strconv.Itoa(item.Value)
		if each != nil {
			each(gx, groupIcon, icon, iconX, value, x, item)
		}
		x += len(value) * fontSize * 6 / 10
	}
	return x - x0
}
