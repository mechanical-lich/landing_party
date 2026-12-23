package game

import (
	"image"
	"image/color"
	"strings"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
	"github.com/mechanical-lich/landing_party/internal/config"
	"github.com/mechanical-lich/landing_party/internal/construction"
	"github.com/mechanical-lich/landing_party/internal/factory"
	"github.com/mechanical-lich/landing_party/internal/gui"
	"github.com/mechanical-lich/landing_party/internal/task_requests"
	"github.com/mechanical-lich/landing_party/internal/tasklook"
	"github.com/mechanical-lich/landing_party/internal/world"
	"github.com/mechanical-lich/mlge/resource"
	"github.com/mechanical-lich/mlge/task"
	mlge_text "github.com/mechanical-lich/mlge/text"
)

// taskLookID is the task looks entry of t (data/task_looks.json): its
// action, except a Patch (a build of hull_patch), a Repair Hull and the player's ground
// click (no action).
func taskLookID(t *task.Task) string {
	switch {
	case isPatchTask(t):
		return "patch"
	case isForceTask(t):
		return "force"
	case isRepairTask(t):
		return "repair_hull"
	case t.Action == task_requests.MoveHereAction:
		return "move_here"
	}
	return string(t.Action)
}

// isForceTask reports whether t forces a dead door (derelicts stage 2).
func isForceTask(t *task.Task) bool {
	if t == nil || t.Action != task_requests.BuildAction {
		return false
	}
	br, ok := t.Data.(task_requests.BuildRequest)
	return ok && construction.GetBuildable(br.Type).Force
}

// isRepairTask reports whether t is a Repair Hull order (hull_repair.go).
func isRepairTask(t *task.Task) bool {
	if t == nil || t.Action != task_requests.BuildAction {
		return false
	}
	br, ok := t.Data.(task_requests.BuildRequest)
	return ok && construction.GetBuildable(br.Type).Mend
}

// taskLook is how t's square is drawn.
func taskLook(t *task.Task) tasklook.Look {
	return tasklook.Get().Task(taskLookID(t))
}

// taskLabel names t for the tile hover: its look's name, with what a build
// builds ("Build: Bed").
func taskLabel(t *task.Task) string {
	l := taskLook(t)
	if t.Action == task_requests.BuildAction && !isPatchTask(t) && !isForceTask(t) && !isRepairTask(t) {
		if br, ok := t.Data.(task_requests.BuildRequest); ok {
			if name := buildableName(br.Type); name != "" {
				return l.Name + ": " + name
			}
		}
	}
	return l.Name
}

// buildableName is a buildable's player-facing name, the key when it has
// none.
func buildableName(kind string) string {
	if kind == "" {
		return ""
	}
	if n := construction.GetBuildable(kind).Name; n != "" {
		return n
	}
	return kind
}

// taskNamesAt names the open tasks whose squares cover (x, y, z) for the
// tile hover, joined; "" when there are none.
func (s *MainState) taskNamesAt(x, y, z int) string {
	if s.MainSettlement == nil {
		return ""
	}
	var names []string
	for _, t := range s.MainSettlement.Tasks.GetTasks() {
		if t.Completed || t.Z != z || !taskCovers(t, x, y) {
			continue
		}
		n := taskLabel(t)
		dup := false
		for _, have := range names {
			dup = dup || have == n
		}
		if !dup {
			names = append(names, n)
		}
	}
	return strings.Join(names, ", ")
}

// taskCovers reports whether t's square covers (x, y): its tile, or for a
// build of a sized structure its whole footprint (centred on the task, as
// drawTasks draws it).
func taskCovers(t *task.Task, x, y int) bool {
	if t.X == x && t.Y == y {
		return true
	}
	if t.Action != task_requests.BuildAction {
		return false
	}
	br, ok := t.Data.(task_requests.BuildRequest)
	if !ok {
		return false
	}
	sc := factory.GetSize(br.Type)
	if sc == nil || sc.Width <= 0 || sc.Height <= 0 {
		return false
	}
	sx, sy := t.X-sc.Width/2, t.Y-sc.Height/2
	return x >= sx && x < sx+sc.Width && y >= sy && y < sy+sc.Height
}

// cursorLook is the current cursor mode's look and its label ("Mine",
// "Build: Bed"); ok is false in the default mode and any mode the table
// does not list, which draw as they always have.
func (s *MainState) cursorLook() (tasklook.Look, string, bool) {
	if s.CursorMode == gui.CursorModeDefault {
		return tasklook.Look{}, "", false
	}
	l, ok := tasklook.Get().Mode(string(s.CursorMode))
	if !ok {
		return l, "", false
	}
	label := l.Name
	if s.CursorMode == gui.CursorModeBuild {
		if name := buildableName(s.buildMode); name != "" {
			label += ": " + name
		}
	}
	return l, label, true
}

// taskIconMinTile is the smallest tile that still takes a task icon; at the
// 16px zoom-out step the icon would hide the tile.
const taskIconMinTile = 24

// drawTaskIcon draws a look's icon in the top-left corner of the tile at
// (sx, sy), half a tile across, on a dark backing so it reads on any
// ground. Nothing for a look with no icon or a tile too small.
func drawTaskIcon(screen *ebiten.Image, l tasklook.Look, sx, sy, tw, th float32) {
	if !l.HasIcon || tw < taskIconMinTile {
		return
	}
	size := tw / 2
	drawLookIcon(screen, l, sx+1, sy+1, size, 1)
}

// drawLookIcon draws l's icon at (x, y), size pixels across, over a dark
// square; alpha scales both. It reports whether it drew.
func drawLookIcon(screen *ebiten.Image, l tasklook.Look, x, y, size float32, alpha float32) bool {
	d := tasklook.Get()
	sheet := resource.Textures[d.IconSheet]
	if !l.HasIcon || sheet == nil || d.IconSize <= 0 {
		return false
	}
	n := d.IconSize
	r := image.Rect(l.IconX, l.IconY, l.IconX+n, l.IconY+n)
	if !r.In(sheet.Bounds()) {
		return false
	}
	vector.DrawFilledRect(screen, x, y, size, size, color.NRGBA{0, 0, 0, uint8(150 * alpha)}, false)
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Scale(float64(size)/float64(n), float64(size)/float64(n))
	op.GeoM.Translate(float64(x), float64(y))
	op.ColorScale.ScaleAlpha(alpha)
	screen.DrawImage(sheet.SubImage(r).(*ebiten.Image), op)
	return true
}

// cursorLabelSize is the text size of the label by the cursor.
const cursorLabelSize = 12

// drawCursorLabel draws the mode's icon and name just below and right of
// the pointer, on a dark plate edged in the mode's colour, while the
// pointer is over the map in a mode the table lists. DRAFT look.
func (s *MainState) drawCursorLabel(screen *ebiten.Image) {
	if !s.hoverActive {
		return
	}
	l, label, ok := s.cursorLook()
	if !ok || label == "" {
		return
	}
	cx, cy := ebiten.CursorPosition()
	const pad, icon = 3, 16
	tw, th := mlge_text.Measure(label, cursorLabelSize)
	w := float32(tw) + 2*pad
	if l.HasIcon {
		w += icon + pad
	}
	h := float32(max(int(th), icon)) + 2*pad
	x := float32(cx + 14)
	y := float32(cy + 14)
	// Keep the plate on the screen: flip it to the pointer's other side at
	// the right and bottom edges.
	if b := screen.Bounds(); x+w > float32(b.Max.X) {
		x = float32(cx) - 6 - w
	}
	if b := screen.Bounds(); y+h > float32(b.Max.Y) {
		y = float32(cy) - 6 - h
	}
	vector.DrawFilledRect(screen, x, y, w, h, color.NRGBA{10, 12, 18, 200}, false)
	vector.StrokeRect(screen, x, y, w, h, 1, l.Color, false)
	tx := x + pad
	if drawLookIcon(screen, l, x+pad, y+(h-icon)/2, icon, 1) {
		tx += icon + pad
	}
	mlge_text.Draw(screen, label, cursorLabelSize, int(tx), int(y+(h-float32(th))/2), color.RGBA{235, 235, 235, 255})
}

// buildGhostLook is where a buildable's sprite is on its sheet, for the
// build cursor's ghost; ok false when it has none.
type buildGhostLook struct {
	sheet      string
	x, y, w, h int
	tint       color.RGBA
	ok         bool
}

// buildGhosts caches each buildable's ghost look: finding an entity's
// appearance builds the entity, too dear for every frame.
var buildGhosts = map[string]buildGhostLook{}

// buildGhost is kind's ghost look.
func buildGhost(kind string) buildGhostLook {
	if g, ok := buildGhosts[kind]; ok {
		return g
	}
	g := findBuildGhost(kind)
	buildGhosts[kind] = g
	return g
}

func findBuildGhost(kind string) buildGhostLook {
	b := construction.GetBuildable(kind)
	name := b.Type
	if name == "" {
		name = kind
	}
	if b.IsEntity {
		ac := factory.GetAppearance(name)
		if ac == nil || ac.Resource == "" {
			return buildGhostLook{}
		}
		w, h := ac.Size(config.Global().SpriteSizeW)
		g := buildGhostLook{sheet: ac.Resource, x: ac.SpriteX, y: ac.SpriteY, w: w, h: h, ok: true,
			tint: color.RGBA{255, 255, 255, 255}}
		if ac.R != 0 || ac.G != 0 || ac.B != 0 {
			g.tint = color.RGBA{ac.R, ac.G, ac.B, 255}
		}
		return g
	}
	idx, ok := world.TileNameToIndex[name]
	if !ok || idx < 0 || idx >= len(world.TileDefinitions) {
		return buildGhostLook{}
	}
	def := world.TileDefinitions[idx]
	if def.Resource == "" || len(def.Variants) == 0 {
		return buildGhostLook{}
	}
	w, h := def.SpriteWidth, def.SpriteHeight
	if w <= 0 {
		w = config.Global().SpriteSizeW
	}
	if h <= 0 {
		h = config.Global().SpriteSizeH
	}
	v := def.Variants[0]
	return buildGhostLook{sheet: def.Resource, x: v.SpriteX, y: v.SpriteY, w: w, h: h, ok: true,
		tint: color.RGBA{255, 255, 255, 255}}
}

// ghostBlocked is the tint of a build ghost where the click would not
// place it. DRAFT colour.
var ghostBlocked = color.RGBA{255, 60, 60, 255}

// drawBuildGhost draws the build cursor's structure at the hovered tile
// (its top-left corner, as addBuildTask places it): the sprite at half
// strength over its footprint, edged in the build colour, all red where the
// click would place nothing.
func (s *MainState) drawBuildGhost(screen *ebiten.Image, l tasklook.Look) {
	kind := s.buildMode
	fw, fh := 1, 1
	b := construction.GetBuildable(kind)
	if yw, yh, ok := b.YardSize(); ok {
		fw, fh = yw, yh // a shipyard: its whole yard
	} else if b.IsEntity {
		if sc := factory.GetSize(kind); sc != nil && sc.Width > 0 && sc.Height > 0 {
			fw, fh = sc.Width, sc.Height
		}
	}
	tw := float32(s.camera.TileW)
	th := float32(s.camera.TileH)
	sx, sy := s.camera.WorldToScreenF(s.hoverTileX, s.hoverTileY)
	w, h := tw*float32(fw), th*float32(fh)

	edge := l.Color
	fill := color.NRGBA{l.Color.R, l.Color.G, l.Color.B, 40}
	blocked := !s.canPlaceBuild(kind, s.hoverTileX, s.hoverTileY)
	if blocked {
		edge = ghostBlocked
		fill = color.NRGBA{ghostBlocked.R, ghostBlocked.G, ghostBlocked.B, 70}
	}
	vector.DrawFilledRect(screen, sx, sy, w, h, fill, false)

	if g := buildGhost(kind); g.ok {
		if tex := resource.Textures[g.sheet]; tex != nil {
			r := image.Rect(g.x, g.y, g.x+g.w, g.y+g.h)
			if r.In(tex.Bounds()) {
				// Fit the footprint's width; a tall sprite stands up from
				// its bottom edge, as the world draws it.
				scale := float64(w) / float64(g.w)
				op := &ebiten.DrawImageOptions{}
				op.GeoM.Scale(scale, scale)
				op.GeoM.Translate(float64(sx), float64(sy+h)-float64(g.h)*scale)
				tint := g.tint
				if blocked {
					tint = ghostBlocked
				}
				op.ColorScale.ScaleWithColor(tint)
				op.ColorScale.ScaleAlpha(0.55)
				screen.DrawImage(tex.SubImage(r).(*ebiten.Image), op)
			}
		}
	}
	vector.StrokeRect(screen, sx, sy, w, h, 1, edge, false)
}

// canPlaceBuild reports whether a build click at (x, y) (the footprint's
// top-left, the hovered tile) would order kind: the same checks the click
// runs (addBuildTask, queueBuild, orderBuild).
func (s *MainState) canPlaceBuild(kind string, x, y int) bool {
	if s.MainSettlement == nil || !s.ordersHere() {
		return false
	}
	b := construction.GetBuildable(kind)
	if s.techLocked(kind) {
		return false
	}
	if w, h, ok := b.YardSize(); ok {
		return !s.aboardShip() && yardClearWhy(s.level, x, y, s.camera.Z, w, h) == ""
	}
	if b.IsEntity {
		if sc := factory.GetSize(kind); sc != nil {
			x += sc.Width / 2
			y += sc.Height / 2
		}
	}
	onYard := b.YardPiece && s.onYard(x, y, s.camera.Z)
	if b.ShipOnly && !s.shipOnlyHere(kind) && !onYard || b.SiteOnly && s.aboardShip() || b.YardPiece && !b.ShipOnly && !onYard {
		return false
	}
	return buildAllowed(s.MainSettlement, s.level, kind, x, y, s.camera.Z)
}

// lookFill and lookEdge are the drag box's colours for a look:
// non-premultiplied, so alpha is real opacity.
func lookFill(l tasklook.Look) color.NRGBA {
	return color.NRGBA{l.Color.R, l.Color.G, l.Color.B, 45}
}

func lookEdge(l tasklook.Look) color.NRGBA {
	return color.NRGBA{l.Color.R, l.Color.G, l.Color.B, 160}
}
