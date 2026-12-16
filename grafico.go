package main

import (
	"fmt"
	"strings"
)

// graficoSVG desenha o checklist de materiais da demo (conseguido ×
// necessário), determinístico byte a byte.
func graficoSVG() string {
	r := demo()
	altura := 110 + 64*len(r.Materiais)
	var b strings.Builder
	fmt.Fprintf(&b, "<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"880\" height=\"%d\" viewBox=\"0 0 %d %d\">\n", altura, 880, altura)
	b.WriteString("<rect width=\"100%\" height=\"100%\" fill=\"#0a1128\"/>\n")
	b.WriteString("<text x=\"36\" y=\"48\" font-family=\"sans-serif\" font-size=\"24\" font-weight=\"bold\" fill=\"#e8eefc\">Materiais do mutirão — conseguido × necessário (demo)</text>\n")
	for i, m := range r.Materiais {
		y := 84 + i*64
		frac := 0.0
		if m.Necessario > 0 {
			frac = float64(m.Conseguido) / float64(m.Necessario)
			if frac > 1 {
				frac = 1
			}
		}
		cor := "#ff7a1a"
		if m.Completo {
			cor = "#ffd166"
		}
		fmt.Fprintf(&b, "<text x=\"36\" y=\"%d\" font-family=\"sans-serif\" font-size=\"18\" fill=\"#c7d2fe\">%s</text>\n", y+22, m.Item)
		fmt.Fprintf(&b, "<rect x=\"330\" y=\"%d\" width=\"420\" height=\"26\" rx=\"9\" fill=\"#1e2a4a\"/>\n", y)
		fmt.Fprintf(&b, "<rect x=\"330\" y=\"%d\" width=\"%.1f\" height=\"26\" rx=\"9\" fill=\"%s\"/>\n", y, 420*frac, cor)
		fmt.Fprintf(&b, "<text x=\"766\" y=\"%d\" font-family=\"sans-serif\" font-size=\"18\" fill=\"%s\">%d/%d</text>\n", y+22, cor, m.Conseguido, m.Necessario)
	}
	b.WriteString("</svg>\n")
	return b.String()
}
