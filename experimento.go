package main

import (
	"bufio"
	"fmt"
	"io"
	"math"
	"sort"
	"strconv"
	"strings"
)

// Grupo é um braço do experimento (A = controle, B = tratamento).
type Grupo struct {
	Nome       string `json:"nome"`
	Visitas    int    `json:"visitas"`
	Conversoes int    `json:"conversoes"`
}

func (g Grupo) Taxa() float64 {
	if g.Visitas == 0 {
		return 0
	}
	return float64(g.Conversoes) / float64(g.Visitas)
}

// Wilson devolve o intervalo de confiança de Wilson (95%) da taxa,
// bem-comportado mesmo com taxas perto de 0 ou 1.
func Wilson(g Grupo) (inf, sup float64) {
	if g.Visitas == 0 {
		return 0, 0
	}
	const z = 1.959964
	n := float64(g.Visitas)
	p := g.Taxa()
	den := 1 + z*z/n
	centro := (p + z*z/(2*n)) / den
	margem := z * math.Sqrt(p*(1-p)/n+z*z/(4*n*n)) / den
	return math.Max(0, centro-margem), math.Min(1, centro+margem)
}

func normCDF(x float64) float64 { return 0.5 * (1 + math.Erf(x/math.Sqrt2)) }

// invNorm é a inversa da normal padrão (aproximação de Acklam).
func invNorm(p float64) float64 {
	a := []float64{-3.969683028665376e+01, 2.209460984245205e+02, -2.759285984469534e+02, 1.383577518672690e+02, -3.066479806614716e+01, 2.506628277459239e+00}
	b := []float64{-5.447609879822406e+01, 1.615858368580409e+02, -1.556989798598866e+02, 6.680131188771972e+01, -1.328068155288572e+01}
	c := []float64{-7.784894002430293e-03, -3.223964580411365e-01, -2.400758277161838e+00, -2.549732539343734e+00, 4.374664141464968e+00, 2.938163982698783e+00}
	d := []float64{7.784695709041462e-03, 3.224671290700398e-01, 2.445134137142996e+00, 3.754408661907416e+00}
	plow, phigh := 0.02425, 1-0.02425
	var x float64
	switch {
	case p < plow:
		q := math.Sqrt(-2 * math.Log(p))
		x = (((((c[0]*q+c[1])*q+c[2])*q+c[3])*q+c[4])*q + c[5]) / ((((d[0]*q+d[1])*q+d[2])*q+d[3])*q + 1)
	case p > phigh:
		q := math.Sqrt(-2 * math.Log(1-p))
		x = -(((((c[0]*q+c[1])*q+c[2])*q+c[3])*q+c[4])*q + c[5]) / ((((d[0]*q+d[1])*q+d[2])*q+d[3])*q + 1)
	default:
		q := p - 0.5
		r := q * q
		x = (((((a[0]*r+a[1])*r+a[2])*r+a[3])*r+a[4])*r + a[5]) * q / (((((b[0]*r+b[1])*r+b[2])*r+b[3])*r+b[4])*r + 1)
	}
	// Refinamento de Newton com a CDF exata (via Erf): Acklam sozinho erra ~1,8e-4.
	for i := 0; i < 2; i++ {
		cdf := 0.5 * (1 + math.Erf(x/math.Sqrt2))
		pdf := math.Exp(-x*x/2) / math.Sqrt(2*math.Pi)
		x -= (cdf - p) / pdf
	}
	return x
}

// Analise é o resultado completo e honesto de um teste A/B de proporções.
type Analise struct {
	A             Grupo    `json:"a"`
	B             Grupo    `json:"b"`
	TaxaA         float64  `json:"taxa_a"`
	TaxaB         float64  `json:"taxa_b"`
	WilsonAInf    float64  `json:"wilson_a_inf"`
	WilsonASup    float64  `json:"wilson_a_sup"`
	WilsonBInf    float64  `json:"wilson_b_inf"`
	WilsonBSup    float64  `json:"wilson_b_sup"`
	Diferenca     float64  `json:"diferenca"`     // B - A, em proporção
	DiferencaRel  float64  `json:"diferenca_rel"` // (B-A)/A
	ICDiffInf     float64  `json:"ic_diferenca_inf"`
	ICDiffSup     float64  `json:"ic_diferenca_sup"`
	Z             float64  `json:"z"`
	PValor        float64  `json:"p_valor"`
	QuiQuadrado   float64  `json:"qui_quadrado"`
	SRMQui        float64  `json:"srm_qui_quadrado"`
	SRMP          float64  `json:"srm_p_valor"`
	Significativo bool     `json:"significativo"`
	Veredito      string   `json:"veredito"`
	Avisos        []string `json:"avisos"`
}

// Analisar roda o teste z de duas proporções (bilateral), IC da diferença
// (erro-padrão não agrupado) e a checagem SRM (sample ratio mismatch)
// contra a fração esperada de tráfego no braço A.
func Analisar(a, b Grupo, esperadoA float64) (Analise, error) {
	if a.Visitas <= 0 || b.Visitas <= 0 {
		return Analise{}, fmt.Errorf("visitas devem ser positivas (A=%d, B=%d)", a.Visitas, b.Visitas)
	}
	if a.Conversoes < 0 || b.Conversoes < 0 || a.Conversoes > a.Visitas || b.Conversoes > b.Visitas {
		return Analise{}, fmt.Errorf("conversões fora do intervalo [0, visitas]")
	}
	if esperadoA <= 0 || esperadoA >= 1 {
		return Analise{}, fmt.Errorf("fração esperada de A deve estar entre 0 e 1")
	}
	pa, pb := a.Taxa(), b.Taxa()
	na, nb := float64(a.Visitas), float64(b.Visitas)
	agrupada := float64(a.Conversoes+b.Conversoes) / (na + nb)
	seAgrupado := math.Sqrt(agrupada * (1 - agrupada) * (1/na + 1/nb))
	seDiff := math.Sqrt(pa*(1-pa)/na + pb*(1-pb)/nb)
	z := 0.0
	if seAgrupado > 0 {
		z = (pb - pa) / seAgrupado
	}
	p := 2 * (1 - normCDF(math.Abs(z)))
	const z95 = 1.959964
	waInf, waSup := Wilson(a)
	wbInf, wbSup := Wilson(b)
	// SRM: qui-quadrado com 1 grau de liberdade contra a divisão esperada.
	total := na + nb
	espA, espB := total*esperadoA, total*(1-esperadoA)
	srm := (na-espA)*(na-espA)/espA + (nb-espB)*(nb-espB)/espB
	srmP := 2 * (1 - normCDF(math.Sqrt(srm)))
	rel := 0.0
	if pa > 0 {
		rel = (pb - pa) / pa
	}
	r := Analise{
		A: a, B: b, TaxaA: pa, TaxaB: pb,
		WilsonAInf: waInf, WilsonASup: waSup, WilsonBInf: wbInf, WilsonBSup: wbSup,
		Diferenca: pb - pa, DiferencaRel: rel,
		ICDiffInf: (pb - pa) - z95*seDiff, ICDiffSup: (pb - pa) + z95*seDiff,
		Z: z, PValor: p, QuiQuadrado: z * z,
		SRMQui: srm, SRMP: srmP, Significativo: p < 0.05,
	}
	switch {
	case srmP < 0.001:
		r.Veredito = "SRM detectado: a divisão de tráfego foge do esperado — investigue a alocação antes de acreditar no resultado."
	case p < 0.05 && pb > pa:
		r.Veredito = "B vence A com significância de 5% (bilateral). Confira o IC da diferença antes de lançar."
	case p < 0.05:
		r.Veredito = "B perde para A com significância de 5% (bilateral). Não lance."
	default:
		r.Veredito = "Sem significância a 5%: a diferença observada cabe no ruído. Colete mais amostra ou aceite o empate."
	}
	r.Avisos = []string{
		"p-valor não é a probabilidade de B ser melhor; leia o intervalo de confiança da diferença.",
		"Olhar o resultado todo dia e parar no primeiro p<0,05 infla o erro — defina a amostra antes (comando tamanho).",
	}
	if a.Conversoes < 30 || b.Conversoes < 30 {
		r.Avisos = append(r.Avisos, "Menos de 30 conversões em um braço: a aproximação normal fica frágil.")
	}
	return r, nil
}

// TamanhoAmostra devolve visitas por braço para detectar um efeito mínimo
// relativo (mde) sobre a taxa-base, com alfa bilateral e poder dados.
func TamanhoAmostra(base, mdeRel, alfa, poder float64) (int, error) {
	if base <= 0 || base >= 1 || mdeRel == 0 || alfa <= 0 || alfa >= 1 || poder <= 0 || poder >= 1 {
		return 0, fmt.Errorf("parâmetros inválidos: base/mde/alfa/poder fora do intervalo")
	}
	p1 := base
	p2 := base * (1 + mdeRel)
	if p2 <= 0 || p2 >= 1 {
		return 0, fmt.Errorf("taxa-alvo fora do intervalo (%.4f)", p2)
	}
	za := invNorm(1 - alfa/2)
	zb := invNorm(poder)
	pbar := (p1 + p2) / 2
	num := za*math.Sqrt(2*pbar*(1-pbar)) + zb*math.Sqrt(p1*(1-p1)+p2*(1-p2))
	n := num * num / ((p2 - p1) * (p2 - p1))
	return int(math.Ceil(n)), nil
}

// LerCSV agrega um CSV dia,variante,visitas,conversoes nos braços A e B.
func LerCSV(r io.Reader) (a, b Grupo, dias int, err error) {
	a.Nome, b.Nome = "A", "B"
	vistos := map[string]bool{}
	sc := bufio.NewScanner(r)
	linha := 0
	for sc.Scan() {
		linha++
		txt := strings.TrimSpace(sc.Text())
		if txt == "" {
			continue
		}
		partes := strings.Split(txt, ",")
		if linha == 1 && strings.Contains(strings.ToLower(txt), "variante") {
			continue
		}
		if len(partes) != 4 {
			return a, b, 0, fmt.Errorf("linha %d: esperadas 4 colunas (dia,variante,visitas,conversoes)", linha)
		}
		dia := strings.TrimSpace(partes[0])
		variante := strings.ToUpper(strings.TrimSpace(partes[1]))
		vis, e1 := strconv.Atoi(strings.TrimSpace(partes[2]))
		conv, e2 := strconv.Atoi(strings.TrimSpace(partes[3]))
		if e1 != nil || e2 != nil || vis < 0 || conv < 0 || conv > vis {
			return a, b, 0, fmt.Errorf("linha %d: visitas/conversões inválidas", linha)
		}
		vistos[dia] = true
		switch variante {
		case "A":
			a.Visitas += vis
			a.Conversoes += conv
		case "B":
			b.Visitas += vis
			b.Conversoes += conv
		default:
			return a, b, 0, fmt.Errorf("linha %d: variante %q desconhecida (use A ou B)", linha, variante)
		}
	}
	if err := sc.Err(); err != nil {
		return a, b, 0, err
	}
	dias = len(vistos)
	_ = sort.StringSlice{}
	return a, b, dias, nil
}
