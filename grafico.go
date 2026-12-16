package main

import (
	"fmt"
	"strings"
)

// GraficoSVG gera o gráfico determinístico (byte a byte) do tempo de
// referência de cada reparo: 40 cm costurados, experiência intermediária.
func GraficoSVG() string {
	resumos := ResumoCatalogo()
	max := 1
	for _, r := range resumos {
		if r.TempoMin > max {
			max = r.TempoMin
		}
	}
	var b strings.Builder
	b.WriteString(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 820 460" role="img" aria-label="Tempo de referência por reparo">` + "\n")
	b.WriteString(`<rect width="820" height="460" fill="#0b0f1a"/>` + "\n")
	b.WriteString(`<text x="40" y="52" font-family="sans-serif" font-size="26" font-weight="700" fill="#f8fafc">ARA 180 · tempo por reparo (40 cm, intermediário)</text>` + "\n")
	for i, r := range resumos {
		y := 96 + i*66
		larg := int(float64(r.TempoMin) / float64(max) * 430)
		fmt.Fprintf(&b, `<text x="40" y="%d" font-family="sans-serif" font-size="19" fill="#cbd5e1">%s</text>`+"\n", y+24, r.Chave)
		fmt.Fprintf(&b, `<rect x="190" y="%d" width="430" height="34" rx="17" fill="#1e263a"/>`+"\n", y)
		fmt.Fprintf(&b, `<rect x="190" y="%d" width="%d" height="34" rx="17" fill="#ff2e88"/>`+"\n", y, larg)
		fmt.Fprintf(&b, `<text x="640" y="%d" font-family="sans-serif" font-size="21" font-weight="700" fill="#ff7ab3">%d min</text>`+"\n", y+25, r.TempoMin)
	}
	b.WriteString(`<text x="40" y="438" font-family="sans-serif" font-size="15" fill="#64748b">estimativa local e determinística · 127.0.0.1:1800</text>` + "\n")
	b.WriteString("</svg>\n")
	return b.String()
}
