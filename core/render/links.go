package render

import (
	"bytes"
	"encoding/base64"
	"encoding/xml"
	"io"
	"math"
	"net/url"
	"strconv"
	"strings"
)

// Link is a link of a page's SVG: where it goes and its box, in the units
// of the SVG's viewBox (typst's points).
type Link struct {
	Href       string
	X, Y, W, H float64
}

// Anchor tells a link to a place of the page (#ancora, a heading) from
// one that goes somewhere: its Href is "typlore-anchor:" and the name.
const Anchor = "typlore-anchor:"

// Picture is an image of a page's SVG, typst's <image> of a data: URL:
// its bytes (PNG, JPEG, GIF, WebP, SVG) and its box, as a Link's.
type Picture struct {
	Data       []byte
	X, Y, W, H float64
}

// Links is the links typst wrote in svg (<a href> around a <rect>, under
// the transforms of the groups holding it) and the width and height of
// the SVG's viewBox.
func Links(svg []byte) (links []Link, vw, vh float64) {
	links, _, vw, vh = Scan(svg)
	return links, vw, vh
}

// Scan is Links and the images of svg too, which MyGO's SVG does not draw:
// the app draws them over the page where they are.
func Scan(svg []byte) (links []Link, pictures []Picture, vw, vh float64) {
	d := xml.NewDecoder(bytes.NewReader(svg))
	type frame struct {
		m    affine
		href string
	}
	stack := []frame{{m: identity}}
	for {
		tok, err := d.Token()
		if err == io.EOF || err != nil {
			break
		}
		switch t := tok.(type) {
		case xml.StartElement:
			top := stack[len(stack)-1]
			f := frame{m: top.m, href: top.href}
			var tr, href string
			var x, y, w, h float64
			for _, a := range t.Attr {
				switch a.Name.Local {
				case "transform":
					tr = a.Value
				case "href":
					href = a.Value
				case "viewBox":
					if p := numbers(a.Value); len(p) == 4 {
						vw, vh = p[2], p[3]
					}
				case "x":
					x = number(a.Value)
				case "y":
					y = number(a.Value)
				case "width":
					w = number(a.Value)
				case "height":
					h = number(a.Value)
				}
			}
			if tr != "" {
				f.m = f.m.mul(parseTransform(tr))
			}
			switch t.Name.Local {
			case "a":
				f.href = href
			case "rect":
				if f.href != "" && !strings.HasPrefix(f.href, "#") && w > 0 && h > 0 {
					links = append(links, f.m.box(f.href, x, y, w, h))
				}
			case "image":
				if data, ok := dataURL(href); ok && w > 0 && h > 0 {
					b := f.m.box("", x, y, w, h)
					pictures = append(pictures, Picture{Data: data, X: b.X, Y: b.Y, W: b.W, H: b.H})
				}
			}
			stack = append(stack, f)
		case xml.EndElement:
			if len(stack) > 1 {
				stack = stack[:len(stack)-1]
			}
		}
	}
	return links, pictures, vw, vh
}

// dataURL is the bytes of a "data:…;base64," URL.
func dataURL(s string) ([]byte, bool) {
	rest, ok := strings.CutPrefix(s, "data:")
	if !ok {
		return nil, false
	}
	meta, payload, ok := strings.Cut(rest, ",")
	if !ok {
		return nil, false
	}
	if !strings.HasSuffix(meta, ";base64") {
		u, err := url.PathUnescape(payload)
		return []byte(u), err == nil
	}
	b, err := base64.StdEncoding.DecodeString(strings.TrimSpace(payload))
	return b, err == nil
}

// affine is the SVG matrix (a b c d e f): x' = a x + c y + e, y' = b x + d y + f.
type affine [6]float64

var identity = affine{1, 0, 0, 1, 0, 0}

func (m affine) mul(n affine) affine {
	return affine{
		m[0]*n[0] + m[2]*n[1], m[1]*n[0] + m[3]*n[1],
		m[0]*n[2] + m[2]*n[3], m[1]*n[2] + m[3]*n[3],
		m[0]*n[4] + m[2]*n[5] + m[4], m[1]*n[4] + m[3]*n[5] + m[5],
	}
}

func (m affine) apply(x, y float64) (float64, float64) {
	return m[0]*x + m[2]*y + m[4], m[1]*x + m[3]*y + m[5]
}

// box is the rectangle x, y, w, h under m, as the box holding its corners.
func (m affine) box(href string, x, y, w, h float64) Link {
	minX, minY, maxX, maxY := math.Inf(1), math.Inf(1), math.Inf(-1), math.Inf(-1)
	for _, p := range [][2]float64{{x, y}, {x + w, y}, {x, y + h}, {x + w, y + h}} {
		px, py := m.apply(p[0], p[1])
		minX, minY = math.Min(minX, px), math.Min(minY, py)
		maxX, maxY = math.Max(maxX, px), math.Max(maxY, py)
	}
	return Link{Href: href, X: minX, Y: minY, W: maxX - minX, H: maxY - minY}
}

// parseTransform reads the transforms typst writes: translate, scale,
// matrix, in a list.
func parseTransform(s string) affine {
	m := identity
	for s = strings.TrimSpace(s); s != ""; s = strings.TrimSpace(s) {
		open := strings.IndexByte(s, '(')
		end := strings.IndexByte(s, ')')
		if open < 0 || end < open {
			break
		}
		name, p := strings.TrimSpace(s[:open]), numbers(s[open+1:end])
		s = strings.TrimLeft(s[end+1:], ", ")
		var n affine
		switch {
		case name == "translate" && len(p) >= 1:
			ty := 0.0
			if len(p) > 1 {
				ty = p[1]
			}
			n = affine{1, 0, 0, 1, p[0], ty}
		case name == "scale" && len(p) >= 1:
			sy := p[0]
			if len(p) > 1 {
				sy = p[1]
			}
			n = affine{p[0], 0, 0, sy, 0, 0}
		case name == "matrix" && len(p) == 6:
			n = affine{p[0], p[1], p[2], p[3], p[4], p[5]}
		default:
			continue
		}
		m = m.mul(n)
	}
	return m
}

func numbers(s string) []float64 {
	var out []float64
	for _, f := range strings.FieldsFunc(s, func(r rune) bool { return r == ' ' || r == ',' || r == '\t' || r == '\n' }) {
		if v, err := strconv.ParseFloat(f, 64); err == nil {
			out = append(out, v)
		}
	}
	return out
}

func number(s string) float64 {
	v, _ := strconv.ParseFloat(strings.TrimSuffix(strings.TrimSpace(s), "pt"), 64)
	return v
}
