package main

import (
	"fmt"
	"strings"
)

func graficoSVG(items []Item) string {
	var b strings.Builder
	b.WriteString("<svg xmlns=\"http://www.w3.org/2000/svg\" viewBox=\"0 0 900 420\">\n")
	fmt.Fprintf(&b, "<rect width=\"900\" height=\"420\" fill=\"#06121e\"/>\n")
	fmt.Fprintf(&b, "<text x=\"40\" y=\"48\" font-family=\"sans-serif\" font-size=\"28\" font-weight=\"bold\" fill=\"#f0f9ff\">ARA 1276 — Internal Training Consultant</text>\n")
	for i, it := range items {
		y := 84 + i*62
		w := int(it.Score * 5.2)
		if w > 520 {
			w = 520
		}
		name := it.Name
		if len(name) > 44 {
			name = name[:44]
		}
		fmt.Fprintf(&b, "<text x=\"40\" y=\"%d\" font-family=\"sans-serif\" font-size=\"17\" fill=\"#a8c6dd\">%s</text>\n", y, name)
		fmt.Fprintf(&b, "<rect x=\"40\" y=\"%d\" width=\"520\" height=\"16\" rx=\"8\" fill=\"#ffffff22\"/>\n", y+8)
		fmt.Fprintf(&b, "<rect x=\"40\" y=\"%d\" width=\"%d\" height=\"16\" rx=\"8\" fill=\"#7dd3fc\"/>\n", y+8, w)
		fmt.Fprintf(&b, "<text x=\"580\" y=\"%d\" font-family=\"sans-serif\" font-size=\"18\" font-weight=\"bold\" fill=\"#7dd3fc\">%.1f</text>\n", y+22, it.Score)
	}
	b.WriteString("</svg>\n")
	return b.String()
}
