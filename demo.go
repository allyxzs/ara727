package main

import (
	"fmt"
	"io"
)

// Demo fixa e determinística: checkout novo (B) contra o atual (A).
func DemoAnalise() Analise {
	r, _ := Analisar(
		Grupo{Nome: "A", Visitas: 12000, Conversoes: 612},
		Grupo{Nome: "B", Visitas: 11980, Conversoes: 684},
		0.5,
	)
	return r
}

func pct(x float64) string { return fmt.Sprintf("%.2f%%", x*100) }

func imprimirAnalise(w io.Writer, r Analise) {
	fmt.Fprintf(w, "Braço A (controle):   %d visitas, %d conversões, taxa %s (IC95 Wilson %s–%s)\n",
		r.A.Visitas, r.A.Conversoes, pct(r.TaxaA), pct(r.WilsonAInf), pct(r.WilsonASup))
	fmt.Fprintf(w, "Braço B (tratamento): %d visitas, %d conversões, taxa %s (IC95 Wilson %s–%s)\n",
		r.B.Visitas, r.B.Conversoes, pct(r.TaxaB), pct(r.WilsonBInf), pct(r.WilsonBSup))
	fmt.Fprintf(w, "Diferença B−A: %+.2f p.p. (%+.1f%% relativo), IC95 [%+.2f, %+.2f] p.p.\n",
		r.Diferenca*100, r.DiferencaRel*100, r.ICDiffInf*100, r.ICDiffSup*100)
	fmt.Fprintf(w, "Teste z de duas proporções: z=%.3f, qui-quadrado=%.3f, p=%.4f (bilateral)\n",
		r.Z, r.QuiQuadrado, r.PValor)
	fmt.Fprintf(w, "SRM (divisão de tráfego): qui-quadrado=%.4f, p=%.4f\n", r.SRMQui, r.SRMP)
	fmt.Fprintf(w, "Veredito: %s\n", r.Veredito)
	for _, aviso := range r.Avisos {
		fmt.Fprintf(w, "  aviso: %s\n", aviso)
	}
}

func rodarDemo(w io.Writer) {
	fmt.Fprintln(w, "ARA 727 Experimentos — demo (checkout novo B contra atual A, dados fictícios fixos)")
	imprimirAnalise(w, DemoAnalise())
	n, _ := TamanhoAmostra(0.051, 0.10, 0.05, 0.80)
	fmt.Fprintf(w, "Planejamento: para detectar +10%% relativo sobre 5,10%% (alfa 5%%, poder 80%%) são %d visitas por braço.\n", n)
}
