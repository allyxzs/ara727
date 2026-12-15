package main

import (
	"fmt"
	"strings"
)

// GraficoSVG desenha as taxas A/B com bigodes de Wilson e o IC da
// diferença, de forma determinística byte a byte.
func GraficoSVG(r Analise) string {
	var s strings.Builder
	s.WriteString(`<svg xmlns="http://www.w3.org/2000/svg" width="820" height="460" viewBox="0 0 820 460">` + "\n")
	s.WriteString(`<rect width="820" height="460" fill="#f4ead2"/>` + "\n")
	s.WriteString(`<text x="40" y="48" font-family="Georgia,serif" font-size="26" fill="#3a2c14">ARA 727 Experimentos — taxas com IC95 de Wilson</text>` + "\n")
	// Escala: 0 a maxSup*1.25 mapeado para y 380..110.
	maximo := r.WilsonBSup
	if r.WilsonASup > maximo {
		maximo = r.WilsonASup
	}
	maximo *= 1.25
	y := func(v float64) float64 { return 380 - v/maximo*270 }
	barra := func(x float64, taxa, inf, sup float64, cor, rotulo string) {
		fmt.Fprintf(&s, `<rect x="%.1f" y="%.1f" width="150" height="%.1f" fill="%s"/>`+"\n", x, y(taxa), 380-y(taxa), cor)
		fmt.Fprintf(&s, `<line x1="%.1f" y1="%.1f" x2="%.1f" y2="%.1f" stroke="#3a2c14" stroke-width="3"/>`+"\n", x+75, y(inf), x+75, y(sup))
		fmt.Fprintf(&s, `<line x1="%.1f" y1="%.1f" x2="%.1f" y2="%.1f" stroke="#3a2c14" stroke-width="3"/>`+"\n", x+45, y(sup), x+105, y(sup))
		fmt.Fprintf(&s, `<line x1="%.1f" y1="%.1f" x2="%.1f" y2="%.1f" stroke="#3a2c14" stroke-width="3"/>`+"\n", x+45, y(inf), x+105, y(inf))
		fmt.Fprintf(&s, `<text x="%.1f" y="%.1f" font-family="Georgia,serif" font-size="22" fill="#3a2c14" text-anchor="middle">%s</text>`+"\n", x+75, y(sup)-14, pct(taxa))
		fmt.Fprintf(&s, `<text x="%.1f" y="412" font-family="Georgia,serif" font-size="20" fill="#3a2c14" text-anchor="middle">%s</text>`+"\n", x+75, rotulo)
	}
	barra(150, r.TaxaA, r.WilsonAInf, r.WilsonASup, "#8a6d3b", "A controle")
	barra(420, r.TaxaB, r.WilsonBInf, r.WilsonBSup, "#2e6b4f", "B tratamento")
	s.WriteString(`<line x1="90" y1="380" x2="700" y2="380" stroke="#3a2c14" stroke-width="2"/>` + "\n")
	fmt.Fprintf(&s, `<text x="40" y="442" font-family="Georgia,serif" font-size="17" fill="#5a4a28">Diferença %+.2f p.p. (%+.1f%% relativo) · IC95 [%+.2f, %+.2f] p.p. · z=%.3f · p=%.4f</text>`+"\n",
		r.Diferenca*100, r.DiferencaRel*100, r.ICDiffInf*100, r.ICDiffSup*100, r.Z, r.PValor)
	s.WriteString("</svg>\n")
	return s.String()
}
