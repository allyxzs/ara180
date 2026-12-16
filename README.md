# ARA 180 — Costura Básica

![Demonstração do ARA 180](assets/demo.gif)

<img src="assets/logo.svg" width="96" alt="Logo do ARA 180 Costura Básica">

**O ateliê de bolso de quem está começando: ponto certo, linha na medida e passo a passo sem mistério.**

O ARA 180 transforma um reparo — barra, botão, zíper, remendo ou ajuste — num plano concreto: qual ponto usar, quantos pontos e metros de linha, quanto tempo reservar, qual agulha para o tecido e a sequência de passos. É local e privado, em Go só com a biblioteca padrão, com interface escura premium de ateliê (fita métrica, cartões de tecido e acento rosa/magenta neon).

## O que ele faz

- **Plano de reparo calculado** — pontos, linha (m), tempo e dificuldade a partir de reparo, tecido, medida e experiência.
- **Catálogo de 5 reparos** — barra, botão, zíper, remendo e ajuste, cada um com ponto recomendado, materiais e passo a passo.
- **Guia de tecidos** — algodão, jeans, malha, seda e linho com agulha certa e dica prática de cada um.
- **Interface de ateliê** — seletor de reparo em pílulas, cartões de tecido e números grandes, em 127.0.0.1:1800.
- **Gráfico determinístico** — tempo de referência de cada reparo, gerado pelo próprio código.

## Demonstração (saída real, determinística e offline)

```console
$ ./bin/ara180 demo
ARA 180 · Costura Básica — Barra de calça ou saia
tecido: jeans · ponto: ponto invisível (slip stitch)
pontos estimados: 252 · linha: 2.52 m · tempo: 57 min · dificuldade: média
agulha: agulha jeans 100/16 (máquina) ou nº 5 reforçada (mão)
materiais:
  - linha poliéster 120 na cor do tecido
  - agulha de mão nº 7
  - alfinetes
  - fita métrica
  - ferro de passar
passos:
  1. Vista a peça e marque a altura desejada com alfinetes, conferindo os dois lados.
  2. Dobre a barra para dentro deixando 3 cm de margem e passe o ferro para vincar.
  3. Prenda com alfinetes a cada 8 cm, sem esticar o tecido.
  4. Costure com ponto invisível: pegue 2–3 fios do tecido externo e avance 1 cm por dentro da dobra.
  5. Arremate com três pontinhos no mesmo lugar, esconda o nó e passe o ferro de novo.
dicas:
  * Jeans pede agulha grossa e paciência nas dobras; gire o volante à mão nos trechos mais espessos.
  * Alinhavar antes da costura definitiva economiza desmanche: 2 minutos de alinhavo, zero arrependimento.
  * Primeira vez? Faça o mesmo reparo num retalho ou peça velha antes da peça boa.

catálogo (tempo de referência, 40 cm, intermediário):
  ajuste    46 min  Ajuste de cintura ou lateral
  barra     23 min  Barra de calça ou saia
  botao     54 min  Pregar botão
  remendo   68 min  Remendo em rasgo ou furo
  ziper     61 min  Trocar zíper
```

![Interface do ARA 180](assets/print.png)

![Gráfico do ARA 180](assets/grafico.svg)

## Como rodar

Pré-requisito: Go 1.22+ (o lançador compila na primeira chamada). Zero dependências — só a biblioteca padrão.

```console
./bin/ara180 demo                          # demonstração determinística
./bin/ara180 planejar exemplo/reparo.json   # comando principal no exemplo
./bin/ara180 grafico assets/grafico.svg    # regenera o gráfico (byte a byte)
./bin/ara180 serve                         # interface em http://127.0.0.1:1800
make check                                 # testes + gráfico + demo + exemplo
```

## Formato de entrada (JSON)

```json
{"reparo": "barra", "tecido": "jeans", "medida_cm": 84, "experiencia": "iniciante"}
```

Campos: `reparo` (`barra`, `botao`, `ziper`, `remendo`, `ajuste`), `tecido` (`algodao`, `jeans`, `malha`, `seda`, `linho`), `medida_cm` (comprimento a costurar, até 400) e `experiencia` (`iniciante`, `intermediario`, `avancado`). Veja `exemplo/reparo.json`.

## API local

| Rota | O que devolve |
|---|---|
| `GET /api/health` | `{"ok":true,"agente":"ara180","porta":1800}` |
| `GET /api/demo` | resultado da demo em JSON |
| `POST /api/planejar` | mesmo JSON de entrada do comando `planejar` |

## Testes

```console
make test    # go vet + go test (núcleo, gráfico e servidor)
make check   # testes + diff do gráfico + demo + exemplo
```

## Privacidade

Local e privado: o servidor escuta só em `127.0.0.1:1800`, sem rede
externa, sem CDN, sem telemetria e sem dependências. Nada sai da sua
máquina; os dados de exemplo são fictícios e fixos.

## Licença

MIT — Copyright (c) 2026 allyxzs. Veja [LICENSE](LICENSE).
