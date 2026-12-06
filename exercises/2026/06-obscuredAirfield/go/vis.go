package exercises

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

const (
	svgCell    = 48  // pixels per world unit
	svgNodeW   = 34  // node box width
	svgNodeH   = 20  // node box height
	svgLeft    = 56  // room for the y-axis labels
	svgTop     = 84  // room for the title and x-axis labels
	svgBottom  = 120 // room for the legend
	svgRight   = 40
	svgSquare  = 34 // center light square side
	svgDiamond = 26 // light 2026 diamond half-diagonal

	okBlue       = "#0072B2" // anchors 1-3
	okVermillion = "#D55E00" // Part One center light
	okPurple     = "#CC79A7" // Part Two light 2026
	svgWire      = "#8c8c8c"
	svgText      = "#1a1a1a"
)

// markKind is the class of a highlighted light.
type markKind int

const (
	markAnchor markKind = iota
	markCenter
	markTarget
)

// highlight describes how one class of special light is drawn.
type highlight struct {
	color  string
	legend string
}

var highlights = [...]highlight{
	markAnchor: {okBlue, "anchor light 1-3"},
	markCenter: {okVermillion, "center light, Part One"},
	markTarget: {okPurple, "light 2026, Part Two"},
}

// wiring is the manual placed in world coordinates.
type wiring struct {
	g      *graph
	world  []point // indexed by light ID
	at     map[point]int32
	lo, hi point
}

// px returns the pixel center of world position p.
func (w wiring) px(p point) (float64, float64) {
	return float64(svgLeft + (p.x-w.lo.x)*svgCell + svgCell/2),
		float64(svgTop + (p.y-w.lo.y)*svgCell + svgCell/2)
}

// Vis writes wiring.svg: every light at its recovered world position with its
// ID, every wire listed in the manual drawn between them, and any orthogonal
// neighbor pair the manual does not wire drawn as a dashed gap. The anchors,
// the center light and light 2026 are marked by shape and outline pattern.
func (e Exercise) Vis(instr, outdir string) error {
	g, err := parse(instr)
	if err != nil {
		return err
	}
	l, err := g.layout()
	if err != nil {
		return err
	}
	anchors, target := anchorsFor(l.n)
	for _, id := range []int32{1, 2, 3, target} {
		if int(id) >= len(l.pos) || !l.placed[id] {
			return fmt.Errorf("light %d not in manual", id)
		}
	}
	t, err := fit([3]point{l.pos[1], l.pos[2], l.pos[3]}, anchors)
	if err != nil {
		return err
	}

	w := place(g, l, t)
	mid := (l.n - 1) / 2
	center, ok := w.at[t.apply(point{mid, mid})]
	if !ok {
		return errors.New("no center light found")
	}
	marks := map[int32]markKind{1: markAnchor, 2: markAnchor, 3: markAnchor, center: markCenter, target: markTarget}

	cols, rows := w.hi.x-w.lo.x+1, w.hi.y-w.lo.y+1
	width := int(svgLeft + cols*svgCell + svgRight)
	height := int(svgTop + rows*svgCell + svgBottom)

	var b strings.Builder
	fmt.Fprintf(&b, `<svg xmlns="http://www.w3.org/2000/svg" width="%d" height="%d" viewBox="0 0 %d %d" `+
		`font-family="DejaVu Sans Mono, Menlo, Consolas, monospace">`+"\n", width, height, width, height)
	fmt.Fprintf(&b, `<rect width="%d" height="%d" fill="#ffffff"/>`+"\n", width, height)
	fmt.Fprintf(&b, `<text x="%d" y="28" font-size="20" font-weight="bold" fill="%s">`+
		`Day 6: Obscured Airfield - %dx%d grid</text>`+"\n",
		svgLeft, svgText, l.n, l.n)

	w.writeAxes(&b)
	wired, missing := w.writeWires(&b)
	w.writeLights(&b, marks)
	writeLegend(&b, svgLeft, int(svgTop+rows*svgCell)+30, wired, missing)
	b.WriteString("</svg>\n")

	return os.WriteFile(filepath.Join(outdir, "wiring.svg"), []byte(b.String()), 0o644)
}

// place maps every light to its world position and finds the bounds.
func place(g *graph, l layout, t transform) wiring {
	w := wiring{g: g, world: make([]point, len(l.pos)), at: make(map[point]int32, len(g.ids))}
	w.lo, w.hi = t.apply(l.pos[g.ids[0]]), t.apply(l.pos[g.ids[0]])
	for _, v := range g.ids {
		p := t.apply(l.pos[v])
		w.world[v] = p
		w.at[p] = v
		w.lo = point{min(w.lo.x, p.x), min(w.lo.y, p.y)}
		w.hi = point{max(w.hi.x, p.x), max(w.hi.y, p.y)}
	}

	return w
}

// writeAxes labels world x across the top and world y down the left; every
// fifth value is bold.
func (w wiring) writeAxes(b *strings.Builder) {
	fmt.Fprintf(b, `<g font-size="11" fill="%s" text-anchor="middle">`+"\n", svgText)
	for x := w.lo.x; x <= w.hi.x; x++ {
		cx, _ := w.px(point{x, w.lo.y})
		fmt.Fprintf(b, `<text x="%.0f" y="%d"%s>%d</text>`+"\n", cx, svgTop-10, boldEvery5(x), x)
	}
	fmt.Fprintf(b, `</g>`+"\n"+`<g font-size="11" fill="%s" text-anchor="end">`+"\n", svgText)
	for y := w.lo.y; y <= w.hi.y; y++ {
		_, cy := w.px(point{w.lo.x, y})
		fmt.Fprintf(b, `<text x="%d" y="%.0f"%s>%d</text>`+"\n", svgLeft-8, cy+4, boldEvery5(y), y)
	}
	fmt.Fprintf(b, `</g>`+"\n"+`<text x="%d" y="%d" font-size="11" fill="%s">x &#8594;</text>`+"\n",
		svgLeft-40, svgTop-26, svgText)
	fmt.Fprintf(b, `<text x="%d" y="%d" font-size="11" fill="%s">y &#8595;</text>`+"\n",
		svgLeft-40, svgTop-10, svgText)
}

// writeWires draws every listed wire, then any orthogonal neighbor pair with
// no listed wire as a dashed line, and returns both counts.
func (w wiring) writeWires(b *strings.Builder) (int, int) {
	seg := func(v, u int32) {
		x1, y1 := w.px(w.world[v])
		x2, y2 := w.px(w.world[u])
		fmt.Fprintf(b, `<line x1="%.0f" y1="%.0f" x2="%.0f" y2="%.0f"/>`+"\n", x1, y1, x2, y2)
	}

	wired := 0
	fmt.Fprintf(b, `<g stroke="%s" stroke-width="2">`+"\n", svgWire)
	for _, v := range w.g.ids {
		for _, u := range w.g.neighbors(v) {
			if u > v {
				seg(v, u)
				wired++
			}
		}
	}
	b.WriteString("</g>\n")

	missing := 0
	fmt.Fprintf(b, `<g stroke="%s" stroke-width="2" stroke-dasharray="4 4">`+"\n", okVermillion)
	for _, v := range w.g.ids {
		for _, d := range []point{{1, 0}, {0, 1}} {
			u, ok := w.at[point{w.world[v].x + d.x, w.world[v].y + d.y}]
			if ok && !slices.Contains(w.g.neighbors(v), u) {
				seg(v, u)
				missing++
			}
		}
	}
	b.WriteString("</g>\n")

	return wired, missing
}

// writeLights draws plain lights as ID boxes, then the highlighted lights with
// their shapes and a coordinate caption below each.
func (w wiring) writeLights(b *strings.Builder, marks map[int32]markKind) {
	fmt.Fprintf(b, `<g font-size="11" text-anchor="middle" fill="%s">`+"\n", svgText)
	for _, v := range w.g.ids {
		if _, ok := marks[v]; ok {
			continue
		}
		cx, cy := w.px(w.world[v])
		fmt.Fprintf(b, `<rect x="%.0f" y="%.0f" width="%d" height="%d" rx="4" fill="#ffffff" stroke="%s"/>`+
			`<text x="%.0f" y="%.0f">%d</text>`+"\n",
			cx-svgNodeW/2, cy-svgNodeH/2, svgNodeW, svgNodeH, svgText, cx, cy+4, v)
	}
	b.WriteString("</g>\n")

	ids := make([]int32, 0, len(marks))
	for v := range marks {
		ids = append(ids, v)
	}
	slices.Sort(ids)
	fmt.Fprintf(b, `<g font-weight="bold" text-anchor="middle" fill="%s">`+"\n", svgText)
	for _, v := range ids {
		k := marks[v]
		cx, cy := w.px(w.world[v])
		b.WriteString(highlightShape(k, cx, cy))
		fmt.Fprintf(b, `<text x="%.0f" y="%.0f" font-size="12">%d</text>`+"\n", cx, cy+4, v)
		fmt.Fprintf(b, `<text x="%.0f" y="%.0f" font-size="11" stroke="#ffffff" stroke-width="4" `+
			`paint-order="stroke">(%d,%d)</text>`+"\n",
			cx, cy+captionOffset(k), w.world[v].x, w.world[v].y)
	}
	b.WriteString("</g>\n")
}

func boldEvery5(n int32) string {
	if n%5 == 0 {
		return ` font-weight="bold" font-size="13"`
	}

	return ""
}

// captionOffset is the baseline offset of a coordinate caption below a shape.
func captionOffset(k markKind) float64 {
	switch k {
	case markAnchor:
		return (svgNodeH+8)/2 + 13
	case markCenter:
		return svgSquare/2 + 13
	case markTarget:
		return svgDiamond + 11
	}

	return 0
}

// highlightShape draws a special light's outline, sized larger than a node
// box so the ID still fits inside it.
func highlightShape(k markKind, cx, cy float64) string {
	c := highlights[k].color
	switch k {
	case markAnchor:
		const pw, ph = svgNodeW + 8, svgNodeH + 8
		return fmt.Sprintf(`<rect x="%.0f" y="%.0f" width="%d" height="%d" rx="14" fill="#ffffff" `+
			`stroke="%s" stroke-width="4"/>`+"\n", cx-pw/2, cy-ph/2, pw, ph, c)
	case markCenter:
		return fmt.Sprintf(`<rect x="%.0f" y="%.0f" width="%d" height="%d" fill="#ffffff" `+
			`stroke="%s" stroke-width="4" stroke-dasharray="7 4"/>`+"\n",
			cx-svgSquare/2, cy-svgSquare/2, svgSquare, svgSquare, c)
	case markTarget:
		const r = svgDiamond
		return fmt.Sprintf(`<polygon points="%.0f,%.0f %.0f,%.0f %.0f,%.0f %.0f,%.0f" fill="#ffffff" `+
			`stroke="%s" stroke-width="4.5" stroke-dasharray="0.5 5" stroke-linecap="round"/>`+"\n",
			cx, cy-r, cx+r, cy, cx, cy+r, cx-r, cy, c)
	}

	return ""
}

// writeLegend explains the encodings below the grid.
func writeLegend(b *strings.Builder, x, y, wired, missing int) {
	fmt.Fprintf(b, `<g font-size="13" fill="%s">`+"\n", svgText)
	lx := float64(x + 24)
	for k, h := range highlights {
		b.WriteString(highlightShape(markKind(k), lx, float64(y)))
		fmt.Fprintf(b, `<text x="%.0f" y="%d">%s</text>`+"\n", lx+36, y+5, h.legend)
		lx += 36 + 8*float64(len(h.legend)) + 40
	}
	b.WriteString("</g>\n")
}
