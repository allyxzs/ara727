package main

import (
	"bytes"
	"math"
	"strings"
	"testing"
)

func perto(t *testing.T, nome string, got, want, tol float64) {
	t.Helper()
	if math.Abs(got-want) > tol {
		t.Errorf("%s = %v, esperado %v ± %v", nome, got, want, tol)
	}
}

func TestDemoValores(t *testing.T) {
	r := DemoAnalise()
	perto(t, "taxaA", r.TaxaA, 0.051, 1e-9)
	perto(t, "taxaB", r.TaxaB, 684.0/11980.0, 1e-9)
	if !r.Significativo || r.PValor >= 0.05 {
		t.Errorf("demo deveria ser significativa, p=%v", r.PValor)
	}
	if r.ICDiffInf <= 0 {
		t.Errorf("IC da diferença deveria excluir zero: [%v,%v]", r.ICDiffInf, r.ICDiffSup)
	}
	if r.SRMP < 0.5 {
		t.Errorf("SRM da demo deveria ser tranquilo, p=%v", r.SRMP)
	}
}

func TestWilsonContemTaxa(t *testing.T) {
	g := Grupo{"A", 100, 5}
	inf, sup := Wilson(g)
	if !(inf < 0.05 && 0.05 < sup) {
		t.Errorf("Wilson [%v,%v] não contém 0.05", inf, sup)
	}
	inf0, sup0 := Wilson(Grupo{"A", 100, 0})
	if inf0 != 0 || sup0 <= 0 {
		t.Errorf("Wilson com zero conversões: [%v,%v]", inf0, sup0)
	}
}

func TestEmpateNaoSignificativo(t *testing.T) {
	r, err := Analisar(Grupo{"A", 1000, 50}, Grupo{"B", 1000, 52}, 0.5)
	if err != nil {
		t.Fatal(err)
	}
	if r.Significativo {
		t.Errorf("empate técnico não deveria ser significativo, p=%v", r.PValor)
	}
}

func TestSRMDetectaDivisaoTorta(t *testing.T) {
	r, _ := Analisar(Grupo{"A", 9000, 450}, Grupo{"B", 3000, 150}, 0.5)
	if r.SRMP >= 0.001 {
		t.Errorf("SRM deveria disparar, p=%v", r.SRMP)
	}
	if !strings.Contains(r.Veredito, "SRM") {
		t.Errorf("veredito deveria citar SRM: %q", r.Veredito)
	}
}

func TestAnalisarErros(t *testing.T) {
	for _, par := range [][2]Grupo{
		{{"A", 0, 0}, {"B", 10, 1}},
		{{"A", 10, 11}, {"B", 10, 1}},
	} {
		if _, err := Analisar(par[0], par[1], 0.5); err == nil {
			t.Errorf("esperava erro para %+v", par)
		}
	}
}

func TestTamanhoAmostra(t *testing.T) {
	n10, err := TamanhoAmostra(0.051, 0.10, 0.05, 0.80)
	if err != nil {
		t.Fatal(err)
	}
	n20, _ := TamanhoAmostra(0.051, 0.20, 0.05, 0.80)
	if n20 >= n10 {
		t.Errorf("efeito maior deveria pedir menos amostra: mde10=%d mde20=%d", n10, n20)
	}
	if n10 < 10000 || n10 > 40000 {
		t.Errorf("tamanho implausível para base 5,1%% e mde 10%%: %d", n10)
	}
	if _, err := TamanhoAmostra(0, 0.1, 0.05, 0.8); err == nil {
		t.Error("base zero deveria falhar")
	}
}

func TestInvNorm(t *testing.T) {
	perto(t, "invNorm(0.975)", invNorm(0.975), 1.959964, 1e-4)
	perto(t, "invNorm(0.8)", invNorm(0.8), 0.841621, 1e-4)
	perto(t, "invNorm(0.5)", invNorm(0.5), 0, 1e-9)
}

func TestLerCSV(t *testing.T) {
	csv := "dia,variante,visitas,conversoes\n2026-12-01,A,100,5\n2026-12-01,B,100,7\n2026-12-02,A,120,6\n2026-12-02,B,110,8\n"
	a, b, dias, err := LerCSV(strings.NewReader(csv))
	if err != nil {
		t.Fatal(err)
	}
	if a.Visitas != 220 || a.Conversoes != 11 || b.Visitas != 210 || b.Conversoes != 15 || dias != 2 {
		t.Errorf("agregação errada: A=%+v B=%+v dias=%d", a, b, dias)
	}
	if _, _, _, err := LerCSV(strings.NewReader("dia,variante,visitas,conversoes\nx,C,1,0\n")); err == nil {
		t.Error("variante C deveria falhar")
	}
}

func TestGraficoDeterministico(t *testing.T) {
	g1 := GraficoSVG(DemoAnalise())
	g2 := GraficoSVG(DemoAnalise())
	if g1 != g2 {
		t.Error("gráfico não é determinístico")
	}
	if !strings.Contains(g1, "5.10%") || !strings.Contains(g1, "<svg") {
		t.Error("gráfico sem taxa da demo")
	}
}

func TestCLIDemo(t *testing.T) {
	var out, errb bytes.Buffer
	if codigo := run([]string{"demo"}, &out, &errb); codigo != 0 {
		t.Fatalf("demo retornou %d: %s", codigo, errb.String())
	}
	if !strings.Contains(out.String(), "Veredito:") {
		t.Error("demo sem veredito")
	}
	var out2 bytes.Buffer
	if codigo := run([]string{"tamanho", "--base", "0.051", "--mde", "0.10"}, &out2, &errb); codigo != 0 {
		t.Fatalf("tamanho retornou %d", codigo)
	}
}
