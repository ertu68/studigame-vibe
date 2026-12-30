package web

import (
	"fmt"
	"html/template"
	"strings"
)

// Avatars are drawn, not uploaded: nothing to moderate, nothing to store, and
// everybody keeps the same face. The pixels follow from the character id.
var faceRows = []string{
	"............",
	"............",
	"............",
	"...SSSSSS...",
	"..SSSSSSSS..",
	"..SESSSSES..",
	"..SSSSSSSS..",
	"..SSSMMSSS..",
	"...SSSSSS...",
	".....SS.....",
	"..TTTTTTTT..",
	".TTTTTTTTTT.",
}

// hairs overlay the face; "." keeps the pixel below.
var hairs = [][]string{
	{"............", "...HHHHHH...", "..HHHHHHHH..", "..HH....HH..", "..H......H.."},
	{"............", "..HHHHHHHH..", ".HHHHHHHHHH.", ".HHHH..HHHH.", ".HH......HH.", ".H........H.", ".H........H.", ".HH......HH.", ".HH......HH."},
	{"..HH.HH.HH..", ".HHHHHHHHHH.", ".HHHHHHHHHH.", ".HHH.HH.HHH.", ".HH......HH."},
	{".....HH.....", "....HHHH....", "...HHHHHH...", "..HHHHHHHH..", "..H......H.."},
	{"............", "...CCCCCC...", "..CCCCCCCC..", "..CCCCCCCC..", "..H......H.."},
	{"............", "......HHHH..", "..HHHHHHHHH.", "..HHHHHHH...", "..HH........"},
}

var extras = [][]string{
	nil,
	{"", "", "", "", "..GGG..GGG..", "..GEGGGGEG..", "..GGG..GGG.."},
	{"", "", "", "", "", "", "..H......H..", "..HHHMMHHH..", "...HHHHHH..."},
	nil,
}

var (
	skins  = []string{"#f3cfae", "#e2ae83", "#c38a5c", "#94623d", "#6a4329"}
	colors = []string{"#2b2320", "#5d3a22", "#a5672c", "#d7ae5c", "#8c2f20", "#7d8587"}
	caps   = []string{"#1f4aa3", "#b3261e", "#d8a400", "#4b5560"}
	shirts = map[string]string{"Informatik": "#1f4aa3", "BWL": "#6f8f9f", "Jura": "#1d1f24", "Geisteswissenschaften": "#8a3d6b"}
)

// avatar draws a 12x12 pixel student. The shirt shows the subject.
func avatar(id int64, subject string) template.HTML {
	// Knuth's multiplicative hash spreads neighbouring ids over all variants.
	h := uint32(id) * 2654435761 // #nosec G115 -- wrapping is the point of a hash
	pick := func(n int) int {
		v := int(h>>8) % n
		h = h*1664525 + 1013904223
		return v
	}
	palette := map[byte]string{
		'S': skins[pick(len(skins))], 'H': colors[pick(len(colors))], 'C': caps[pick(len(caps))],
		'T': shirts[subject], 'E': "#17191c", 'M': "#7a3328", 'G': "#3a3f45",
	}
	if palette['T'] == "" {
		palette['T'] = "#4b5560"
	}
	layers := [][]string{faceRows, hairs[pick(len(hairs))], extras[pick(len(extras))]}

	var b strings.Builder
	b.WriteString(`<svg class="avatar" viewBox="0 0 12 12" shape-rendering="crispEdges" aria-hidden="true">`)
	for y := range 12 {
		for x := range 12 {
			var c byte = '.'
			for _, layer := range layers {
				if y < len(layer) && x < len(layer[y]) && layer[y][x] != '.' {
					c = layer[y][x]
				}
			}
			if c != '.' {
				fmt.Fprintf(&b, `<path fill="%s" d="M%d %dh1v1h-1z"/>`, palette[c], x, y)
			}
		}
	}
	b.WriteString(`</svg>`)
	// #nosec G203 -- built from constants and integers only.
	return template.HTML(b.String())
}

// containers are the outlines of the five money containers on a 48x48 grid:
// the closed body that fills up, then details drawn on top.
var containers = [5][2]string{
	{"M5 14h38v25H5z", "M5 14l28-6v6M33 23h12v7H33zM37 26.500h.1"},
	{"M9 17h30l3 27H6z", "M16 22v-9a8 8 0 0 1 16 0v9"},
	{"M10 18a14 12 0 0 1 28 0v26H10z", "M19 7V4h10v3M15 28h18v10H15zM21 28v4h6v-4"},
	{"M3 17h42l-5 26H8z", "M13 25V11h7v14M28 25V11h7v14M6 32h36"},
	{"M9 4h22l8 8v32H9z", "M31 4v8h8M16 30l8-7 8 7M18 29v8h12v-8M15 16h12"},
}

// container draws the money container of a level, filled to have/capacity.
func container(level, have, capacity int) template.HTML {
	if level < 0 || level >= len(containers) || capacity <= 0 {
		return ""
	}
	top := 46 - 44*min(have, capacity)/capacity
	id := fmt.Sprintf("c%d", level)
	c := containers[level]
	// #nosec G203 -- built from constants and integers only.
	return template.HTML(fmt.Sprintf(
		`<svg class="container" viewBox="0 0 48 48" aria-hidden="true"><clipPath id="%s"><path d="%s"/></clipPath>`+
			`<path class="container-body" d="%s"/><path class="container-fill" clip-path="url(#%s)" d="M0 %dh48v48H0z"/>`+
			`<path class="container-line" d="%s"/><path class="container-line" d="%s"/></svg>`,
		id, c[0], c[0], id, top, c[0], c[1]))
}
