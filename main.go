package main

import (
	"flag"
	"fmt"
	"io"
	"os"
)

const versao = "1.0.0"

const ajuda = `ARA 727 Experimentos — A/B com estatística honesta (local e privado)

Uso: ara727 <comando> [opções]

Comandos:
  demo                      análise fixa determinística (offline)
  grafico [arquivo]         SVG das taxas com IC95 de Wilson (padrão: stdout)
  serve [--porta 7270]      interface web em 127.0.0.1
  analisar --a-visitas N --a-conversoes N --b-visitas N --b-conversoes N [--esperado-a 0.5]
  tamanho --base 0.051 --mde 0.10 [--alfa 0.05] [--poder 0.80]
                            visitas por braço para detectar o efeito mínimo
  csv <arquivo.csv>         agrega dia,variante,visitas,conversoes e analisa
  --version | --help
`

func run(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		fmt.Fprint(stdout, ajuda)
		return 0
	}
	switch args[0] {
	case "--version", "version":
		fmt.Fprintf(stdout, "ara727 %s\n", versao)
	case "--help", "-h", "help":
		fmt.Fprint(stdout, ajuda)
	case "demo":
		rodarDemo(stdout)
	case "grafico":
		svg := GraficoSVG(DemoAnalise())
		if len(args) > 1 {
			if err := os.WriteFile(args[1], []byte(svg), 0o644); err != nil {
				fmt.Fprintln(stderr, "erro:", err)
				return 1
			}
			fmt.Fprintf(stdout, "gráfico escrito em %s\n", args[1])
		} else {
			fmt.Fprint(stdout, svg)
		}
	case "serve":
		fs := flag.NewFlagSet("serve", flag.ContinueOnError)
		porta := fs.Int("porta", 7270, "porta local")
		if err := fs.Parse(args[1:]); err != nil {
			return 2
		}
		if err := servir(*porta); err != nil {
			fmt.Fprintln(stderr, "erro:", err)
			return 1
		}
	case "analisar":
		fs := flag.NewFlagSet("analisar", flag.ContinueOnError)
		av := fs.Int("a-visitas", 0, "")
		ac := fs.Int("a-conversoes", 0, "")
		bv := fs.Int("b-visitas", 0, "")
		bc := fs.Int("b-conversoes", 0, "")
		esp := fs.Float64("esperado-a", 0.5, "")
		if err := fs.Parse(args[1:]); err != nil {
			return 2
		}
		r, err := Analisar(Grupo{"A", *av, *ac}, Grupo{"B", *bv, *bc}, *esp)
		if err != nil {
			fmt.Fprintln(stderr, "erro:", err)
			return 1
		}
		imprimirAnalise(stdout, r)
	case "tamanho":
		fs := flag.NewFlagSet("tamanho", flag.ContinueOnError)
		base := fs.Float64("base", 0, "")
		mde := fs.Float64("mde", 0, "")
		alfa := fs.Float64("alfa", 0.05, "")
		poder := fs.Float64("poder", 0.80, "")
		if err := fs.Parse(args[1:]); err != nil {
			return 2
		}
		n, err := TamanhoAmostra(*base, *mde, *alfa, *poder)
		if err != nil {
			fmt.Fprintln(stderr, "erro:", err)
			return 1
		}
		fmt.Fprintf(stdout, "%d visitas por braço (base %.4f, efeito mínimo %+.1f%% relativo, alfa %.3f, poder %.2f)\n",
			n, *base, *mde*100, *alfa, *poder)
	case "csv":
		if len(args) < 2 {
			fmt.Fprintln(stderr, "uso: ara727 csv <arquivo.csv>")
			return 2
		}
		f, err := os.Open(args[1])
		if err != nil {
			fmt.Fprintln(stderr, "erro:", err)
			return 1
		}
		defer f.Close()
		a, b, dias, err := LerCSV(f)
		if err != nil {
			fmt.Fprintln(stderr, "erro:", err)
			return 1
		}
		r, err := Analisar(a, b, 0.5)
		if err != nil {
			fmt.Fprintln(stderr, "erro:", err)
			return 1
		}
		fmt.Fprintf(stdout, "CSV agregado: %d dias\n", dias)
		imprimirAnalise(stdout, r)
	default:
		fmt.Fprintf(stderr, "comando desconhecido: %s\n\n%s", args[0], ajuda)
		return 2
	}
	return 0
}

func main() { os.Exit(run(os.Args[1:], os.Stdout, os.Stderr)) }
