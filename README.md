# ARA 727 · Experimentos

![demo](assets/demo.gif)

<img src="assets/logo.svg" width="96" alt="logo: balança de laboratório com pratos A e B">

**A/B com estatística honesta — a balança que não deixa você se enganar.**

Ferramenta local e privada (Go, só stdlib) para analisar testes A/B de
conversão sem mandar dado nenhum para a nuvem: teste z de duas
proporções, intervalos de confiança de Wilson, checagem SRM da divisão
de tráfego e cálculo de tamanho de amostra antes de começar.

## O que faz

- **Análise completa**: taxas A/B com IC95 de Wilson, diferença absoluta
  (p.p.) e relativa, IC95 da diferença, z, qui-quadrado e p-valor bilateral.
- **SRM (sample ratio mismatch)**: confere se a divisão de tráfego bate
  com o esperado — se não bate, o veredito manda investigar a alocação
  antes de acreditar em qualquer "vitória".
- **Planejamento**: visitas por braço para detectar um efeito mínimo
  (MDE) com alfa e poder definidos — para não parar no primeiro p<0,05.
- **CSV diário**: agrega `dia,variante,visitas,conversoes` e analisa.
- **Avisos honestos**: p-valor não é probabilidade de B ser melhor;
  espiar todo dia infla o erro; poucas conversões fragilizam a aproximação.

## Demo (valores reais, determinística e offline)

```console
$ ./bin/ara727 demo
ARA 727 Experimentos — demo (checkout novo B contra atual A, dados fictícios fixos)
Braço A (controle):   12000 visitas, 612 conversões, taxa 5.10% (IC95 Wilson 4.72%–5.51%)
Braço B (tratamento): 11980 visitas, 684 conversões, taxa 5.71% (IC95 Wilson 5.31%–6.14%)
Diferença B−A: +0.61 p.p. (+12.0% relativo), IC95 [+0.04, +1.18] p.p.
Teste z de duas proporções: z=2.087, qui-quadrado=4.356, p=0.0369 (bilateral)
SRM (divisão de tráfego): qui-quadrado=0.0167, p=0.8972
Veredito: B vence A com significância de 5% (bilateral). Confira o IC da diferença antes de lançar.
Planejamento: para detectar +10% relativo sobre 5,10% (alfa 5%, poder 80%) são 30588 visitas por braço.
```

![print da balança](assets/print.png)

![gráfico das taxas com IC95](assets/grafico.svg)

## Como rodar

Requer Go 1.22+ (o lançador compila na primeira chamada).

```bash
./bin/ara727 demo
./bin/ara727 analisar --a-visitas 12000 --a-conversoes 612 --b-visitas 11980 --b-conversoes 684
./bin/ara727 tamanho --base 0.051 --mde 0.10 --alfa 0.05 --poder 0.80
./bin/ara727 csv exemplo/experimento.csv
./bin/ara727 grafico assets/grafico.svg
./bin/ara727 serve            # http://127.0.0.1:7270
```

O `exemplo/experimento.csv` soma exatamente os números da demo
(7 dias, A 12000/612, B 11980/684).

## Interface web

Uma **balança de laboratório**: o travessão de latão inclina conforme a
diferença B−A, os pratos mostram as taxas e os pesos de confiança
(IC95, z, p, SRM) ficam sobre a bancada. Edite visitas/conversões no
caderno de pesagem e clique em "Pesar na balança".

## API JSON (só localhost)

- `GET /api/health` → `{"status":"ok","agente":"ara727","porta":7270}`
- `GET /api/demo` → análise da demo em JSON
- `POST /api/analisar` com
  `{"a_visitas":12000,"a_conversoes":612,"b_visitas":11980,"b_conversoes":684,"esperado_a":0.5}`

## Testes

```bash
make test    # go vet + go test ./... (núcleo, CSV, gráfico, CLI e servidor)
make check   # testes + gráfico byte a byte + demo + CSV de exemplo
```

## Privacidade

Tudo roda na sua máquina, só em `127.0.0.1:7270`, sem rede externa, sem
dependências além da stdlib do Go. Números do seu experimento nunca
saem daqui.

## Licença

MIT — veja [LICENSE](LICENSE).
