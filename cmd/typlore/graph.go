package main

import (
	"hash/fnv"
	"math"
	"sort"
	"strconv"
	"strings"

	"github.com/egoist/mygo/ui"

	"github.com/Kasull-454/libchiyuki/kirigo"
	"github.com/Kasull-454/typlore/core/wiki"
)

// graph is the wiki's pages and tags as nodes, their links as edges, laid
// out by forces (Fruchterman–Reingold) in the unit square, as Logseq's
// graph view. The layout is made again only when the wiki changes.
type graph struct {
	journals bool // journals are nodes too
	hover    string

	sig   string
	nodes []gnode
	edges [][2]int
}

type gnode struct {
	name string
	x, y float64
	deg  int
	tag  bool // a tag nobody wrote a page of
}

func gkey(s string) string { return strings.ToLower(strings.TrimSpace(s)) }

// update lays the graph out again where the wiki changed.
func (g *graph) update(w *wiki.Wiki) {
	idx := map[string]int{}
	var nodes []gnode
	node := func(name string, tag bool) int {
		k := gkey(name)
		if i, ok := idx[k]; ok {
			return i
		}
		idx[k] = len(nodes)
		nodes = append(nodes, gnode{name: name, tag: tag})
		return len(nodes) - 1
	}
	pages := w.Pages()
	for _, p := range pages {
		if !p.Journal || g.journals {
			node(p.Name, false)
		}
	}
	seen := map[[2]int]bool{}
	var edges [][2]int
	for _, p := range pages {
		if p.Journal && !g.journals {
			continue
		}
		from := node(p.Name, false)
		add := func(to int) {
			e := [2]int{min(from, to), max(from, to)}
			if from != to && !seen[e] {
				seen[e] = true
				edges = append(edges, e)
			}
		}
		for _, l := range p.Links {
			add(node(l, false))
		}
		for _, t := range p.Tags {
			add(node(t, w.Page(t) == nil))
		}
	}
	var sig strings.Builder
	for _, n := range nodes {
		sig.WriteString(n.name + "\x00")
	}
	for _, e := range edges {
		sig.WriteString(string(rune(e[0])) + string(rune(e[1])))
	}
	if sig.String() == g.sig {
		return
	}
	for _, e := range edges {
		nodes[e[0]].deg++
		nodes[e[1]].deg++
	}
	layout(nodes, edges)
	g.sig, g.nodes, g.edges = sig.String(), nodes, edges
}

// layout places the nodes: they push each other away and their edges
// pull them together, from places that depend only on their names, so the
// same wiki always looks the same.
func layout(nodes []gnode, edges [][2]int) {
	n := len(nodes)
	if n == 0 {
		return
	}
	for i := range nodes {
		h := fnv.New64a()
		h.Write([]byte(gkey(nodes[i].name)))
		v := h.Sum64()
		nodes[i].x = float64(v&0xffff)/0xffff*0.8 + 0.1
		nodes[i].y = float64(v>>16&0xffff)/0xffff*0.8 + 0.1
	}
	k := math.Sqrt(1 / float64(n)) // the ideal distance
	temp := 0.1
	dx, dy := make([]float64, n), make([]float64, n)
	for it := 0; it < 300; it++ {
		for i := range dx {
			dx[i], dy[i] = 0, 0
		}
		for i := 0; i < n; i++ {
			for j := i + 1; j < n; j++ {
				x, y := nodes[i].x-nodes[j].x, nodes[i].y-nodes[j].y
				d := math.Max(math.Hypot(x, y), 1e-4)
				f := k * k / d
				dx[i] += x / d * f
				dy[i] += y / d * f
				dx[j] -= x / d * f
				dy[j] -= y / d * f
			}
		}
		for _, e := range edges {
			a, b := e[0], e[1]
			x, y := nodes[a].x-nodes[b].x, nodes[a].y-nodes[b].y
			d := math.Max(math.Hypot(x, y), 1e-4)
			f := d * d / k
			dx[a] -= x / d * f
			dy[a] -= y / d * f
			dx[b] += x / d * f
			dy[b] += y / d * f
		}
		for i := range nodes {
			// a light pull to the middle keeps lone pages near
			dx[i] += (0.5 - nodes[i].x) * k
			dy[i] += (0.5 - nodes[i].y) * k
			d := math.Max(math.Hypot(dx[i], dy[i]), 1e-9)
			step := math.Min(d, temp)
			nodes[i].x += dx[i] / d * step
			nodes[i].y += dy[i] / d * step
		}
		temp *= 0.985
	}
	// fit the unit square
	minX, minY, maxX, maxY := math.Inf(1), math.Inf(1), math.Inf(-1), math.Inf(-1)
	for _, nd := range nodes {
		minX, minY = math.Min(minX, nd.x), math.Min(minY, nd.y)
		maxX, maxY = math.Max(maxX, nd.x), math.Max(maxY, nd.y)
	}
	w, h := math.Max(maxX-minX, 1e-6), math.Max(maxY-minY, 1e-6)
	for i := range nodes {
		nodes[i].x = (nodes[i].x - minX) / w
		nodes[i].y = (nodes[i].y - minY) / h
		if n == 1 {
			nodes[i].x, nodes[i].y = 0.5, 0.5
		}
	}
}

// radius is a node's dot, larger the more it is linked.
func (n gnode) radius() float32 { return float32(4 + 2.2*math.Sqrt(float64(n.deg))) }

func (a *app) graphPage() *kirigo.Page {
	return &kirigo.Page{
		Title: "Vista grafo",
		Bare:  true,
		Content: func(c *ui.Context, pc *kirigo.PageContext) {
			pal := pc.Palette
			g := &a.graph
			g.update(a.w)
			ui.Row(c.Key("graph-bar")).Gap(10).Padding(8, 16).AlignItems(ui.Center).Children(func() {
				ui.Text(c, pluralPages(len(g.nodes), len(g.edges))).TextColor(pal.MutedText).Grow(1)
				ui.Text(c, "Journal").TextColor(pal.Text)
				if ui.Switch(c, &g.journals).Changed() {
					a.invalidate()
				}
			})
			box := ui.Column(c.Key("graph")).Grow(1).MinHeight(0).Clip()
			r := box.Bounds()
			// room for the labels, which hang under the dots
			const padX, padTop, padBottom = 72, 32, 48
			pos := func(n gnode) (float32, float32) {
				return padX + float32(n.x)*(r.W-2*padX), padTop + float32(n.y)*(r.H-padTop-padBottom)
			}
			linked := map[int]bool{}
			hover := -1
			for i, n := range g.nodes {
				if n.name == g.hover {
					hover = i
				}
			}
			for _, e := range g.edges {
				if e[0] == hover || e[1] == hover {
					linked[e[0]], linked[e[1]] = true, true
				}
			}
			box.Draw(func(p *ui.Painter, br ui.Rect) {
				for _, e := range g.edges {
					x0, y0 := pos(g.nodes[e[0]])
					x1, y1 := pos(g.nodes[e[1]])
					col := pal.Text.Alpha(0.18)
					if hover >= 0 && (e[0] == hover || e[1] == hover) {
						col = pal.Accent.Alpha(0.8)
					}
					p.StrokePolyline([][2]float32{{br.X + x0, br.Y + y0}, {br.X + x1, br.Y + y1}}, 1, col)
				}
				for i, n := range g.nodes {
					x, y := pos(n)
					rad := n.radius()
					col := pal.Text.Alpha(0.55)
					switch {
					case i == hover || linked[i]:
						col = pal.Accent
					case n.tag:
						col = pal.Link.Alpha(0.7)
					case hover >= 0:
						col = pal.Text.Alpha(0.25)
					}
					p.Fill(ui.Rect{X: br.X + x - rad, Y: br.Y + y - rad, W: 2 * rad, H: 2 * rad}, col, rad)
				}
			})
			if r.W == 0 {
				a.invalidate() // the box's size is known from the next frame
				return
			}
			box.Children(func() {
				order := make([]int, len(g.nodes))
				for i := range order {
					order[i] = i
				}
				// the hovered node's label over the others
				sort.SliceStable(order, func(i, j int) bool { return order[j] == hover && order[i] != hover })
				g.hover = ""
				for _, i := range order {
					n := g.nodes[i]
					x, y := pos(n)
					rad := n.radius()
					faded := hover >= 0 && i != hover && !linked[i]
					b := ui.ButtonBase(c.Key("node-" + gkey(n.name))).Absolute().Left(x - rad).Top(y - rad).
						Column().AlignItems(ui.Center).Label(n.name).Cursor(ui.CursorPointer)
					if b.Hovered() {
						g.hover = n.name
					}
					b.Children(func() {
						ui.Column(c).Size(2*rad, 2*rad)
						t := ui.Text(c, n.name).FontSize(11.5).SingleLine().TextColor(pal.Text)
						if faded {
							t.TextColor(pal.Text.Alpha(0.35))
						}
					})
					if b.Clicked() {
						if p := a.w.Page(n.name); p != nil {
							a.open(p, false)
						} else {
							a.openName(n.name)
						}
					}
				}
				if prev := hoverName(g, hover); prev != g.hover {
					a.invalidate()
				}
			})
			if len(g.nodes) == 0 {
				kirigo.PlaceholderMessage(c, pc, "distribute-graph", "Nessuna pagina", "Scrivi [[Pagina]] in un journal: le pagine e i loro collegamenti compaiono qui.")
			}
		},
	}
}

func hoverName(g *graph, i int) string {
	if i < 0 {
		return ""
	}
	return g.nodes[i].name
}

func pluralPages(n, e int) string {
	s := "pagine"
	if n == 1 {
		s = "pagina"
	}
	l := "collegamenti"
	if e == 1 {
		l = "collegamento"
	}
	return itoa(n) + " " + s + " · " + itoa(e) + " " + l
}

func itoa(i int) string { return strconv.Itoa(i) }
