package main

import (
	"fmt"
	"html"
	"sort"
	"strings"
)

func GraficoSVG() string {
	r, _ := Curate(5, Demo, "en")
	items := append([]Item(nil), r.Items...)
	sort.Slice(items, func(i, j int) bool { return items[i].Score > items[j].Score })
	const W, rowH = 880, 44
	H := 96 + len(items)*rowH
	var b strings.Builder
	fmt.Fprintf(&b, "<svg xmlns=\"http://www.w3.org/2000/svg\" viewBox=\"0 0 %d %d\" font-family=\"sans-serif\" role=\"img\" aria-label=\"ARA 1320 exhibition scores\">\n", W, H)
	fmt.Fprintf(&b, "<rect width=\"%d\" height=\"%d\" rx=\"24\" fill=\"#14110d\"/>\n", W, H)
	b.WriteString("<text x=\"24\" y=\"42\" font-size=\"22\" font-weight=\"700\" fill=\"#f4f1ea\">ARA 1320 · Exhibition score on the wall</text>\n")
	for i, it := range items {
		y := 76 + i*rowH
		w := 460 * it.Score / 100
		fmt.Fprintf(&b, "<text x=\"24\" y=\"%d\" font-size=\"15\" fill=\"#e8e2d4\">%s</text>", y+17, html.EscapeString(it.Title))
		fmt.Fprintf(&b, "<rect x=\"330\" y=\"%d\" width=\"460\" height=\"22\" rx=\"11\" fill=\"#ffffff22\"/>", y)
		fmt.Fprintf(&b, "<rect x=\"330\" y=\"%d\" width=\"%d\" height=\"22\" rx=\"11\" fill=\"#d8c7a3\"/>", y, w)
		fmt.Fprintf(&b, "<text x=\"806\" y=\"%d\" font-size=\"15\" font-weight=\"700\" fill=\"#d8c7a3\">%d</text>\n", y+17, it.Score)
	}
	b.WriteString("</svg>\n")
	return b.String()
}
