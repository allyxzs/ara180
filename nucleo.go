package main

import (
	"fmt"
	"math"
	"sort"
)

// Pedido de reparo informado pela pessoa usuária.
type Pedido struct {
	Reparo      string  `json:"reparo"`
	Tecido      string  `json:"tecido"`
	MedidaCm    float64 `json:"medida_cm"`
	Experiencia string  `json:"experiencia"`
}

// Plano é o resultado calculado: ponto, quantidades, tempo e passos.
type Plano struct {
	Reparo      string   `json:"reparo"`
	Nome        string   `json:"nome"`
	Tecido      string   `json:"tecido"`
	Ponto       string   `json:"ponto"`
	Pontos      int      `json:"pontos"`
	LinhaMetros float64  `json:"linha_metros"`
	TempoMin    int      `json:"tempo_min"`
	Dificuldade string   `json:"dificuldade"`
	Agulha      string   `json:"agulha"`
	Materiais   []string `json:"materiais"`
	Passos      []string `json:"passos"`
	Dicas       []string `json:"dicas"`
}

type reparoInfo struct {
	nome         string
	ponto        string
	pontosPorCm  float64
	linhaPorCm   float64 // metros de linha por cm costurado
	tempoBaseMin float64
	tempoPorCm   float64
	dificuldade  int // 1 fácil .. 3 difícil
	materiais    []string
	passos       []string
}

var catalogo = map[string]reparoInfo{
	"barra": {
		nome: "Barra de calça ou saia", ponto: "ponto invisível (slip stitch)",
		pontosPorCm: 3, linhaPorCm: 0.03, tempoBaseMin: 10, tempoPorCm: 0.33, dificuldade: 1,
		materiais: []string{"linha poliéster 120 na cor do tecido", "agulha de mão nº 7", "alfinetes", "fita métrica", "ferro de passar"},
		passos: []string{
			"Vista a peça e marque a altura desejada com alfinetes, conferindo os dois lados.",
			"Dobre a barra para dentro deixando 3 cm de margem e passe o ferro para vincar.",
			"Prenda com alfinetes a cada 8 cm, sem esticar o tecido.",
			"Costure com ponto invisível: pegue 2–3 fios do tecido externo e avance 1 cm por dentro da dobra.",
			"Arremate com três pontinhos no mesmo lugar, esconda o nó e passe o ferro de novo.",
		},
	},
	"botao": {
		nome: "Pregar botão", ponto: "ponto cruzado com pé de linha",
		pontosPorCm: 8, linhaPorCm: 0.08, tempoBaseMin: 6, tempoPorCm: 1.2, dificuldade: 1,
		materiais: []string{"botão reserva ou igual ao original", "linha dupla na cor da peça", "agulha de mão nº 7", "palito ou alfinete grosso"},
		passos: []string{
			"Marque o ponto exato fechando a peça e alinhando com a casa do botão.",
			"Entre com a agulha por dentro e saia no centro da marca, deixando um nó firme.",
			"Passe pelos furos 6–8 vezes; deixe um palito sob o botão para criar folga (o pé).",
			"Retire o palito, enrole a linha 4 voltas sob o botão formando o pé e arremate por dentro.",
		},
	},
	"ziper": {
		nome: "Trocar zíper", ponto: "ponto atrás (backstitch) ou máquina, ponto reto 2,5 mm",
		pontosPorCm: 4, linhaPorCm: 0.04, tempoBaseMin: 25, tempoPorCm: 0.9, dificuldade: 3,
		materiais: []string{"zíper novo do mesmo comprimento", "abridor de casas (desmanchador)", "alfinetes", "linha poliéster 120", "giz de alfaiate"},
		passos: []string{
			"Fotografe o zíper antigo montado: a foto é seu mapa de remontagem.",
			"Desmanche só os pontos que prendem o zíper, sem cortar o tecido da abertura.",
			"Alfinete o zíper novo fechado, dentes alinhados ao centro da abertura.",
			"Alinhave à mão antes de costurar de vez; abra e feche para testar o caimento.",
			"Costure os dois lados de baixo para cima e reforce as extremidades com ponto de segurança.",
		},
	},
	"remendo": {
		nome: "Remendo em rasgo ou furo", ponto: "ponto alinhavo reforçado / cerzido",
		pontosPorCm: 5, linhaPorCm: 0.05, tempoBaseMin: 12, tempoPorCm: 1.4, dificuldade: 2,
		materiais: []string{"retalho de tecido parecido (2 cm maior que o furo em cada lado)", "linha na cor da peça", "agulha nº 7", "alfinetes", "tesoura pequena"},
		passos: []string{
			"Apare os fios soltos do rasgo sem aumentar o buraco.",
			"Posicione o retalho por dentro, alfinete e confira pelo lado direito.",
			"Costure ao redor do furo em quadrados concêntricos, do centro para fora.",
			"Em jeans, use linhas paralelas (sashiko) sobre o rasgo: reforça e vira detalhe.",
			"Arremate por dentro e passe o ferro com um pano úmido por cima.",
		},
	},
	"ajuste": {
		nome: "Ajuste de cintura ou lateral", ponto: "ponto atrás firme ou máquina, ponto reto 2,5 mm",
		pontosPorCm: 4, linhaPorCm: 0.04, tempoBaseMin: 18, tempoPorCm: 0.7, dificuldade: 2,
		materiais: []string{"alfinetes", "giz de alfaiate", "fita métrica", "linha poliéster 120", "abridor de casas"},
		passos: []string{
			"Vista a peça do avesso e alfinete o excesso dos dois lados, dividindo por igual.",
			"Marque com giz a linha nova e confira sentado e em pé antes de costurar.",
			"Alinhave, prove de novo e só então costure a linha definitiva.",
			"Não corte o excesso na primeira prova: use a peça um dia e ajuste se precisar.",
			"Passe o ferro abrindo a costura para assentar o caimento.",
		},
	},
}

var tecidos = map[string]struct {
	agulha     string
	dificExtra int
	dica       string
}{
	"algodao": {"agulha universal 80/12 (máquina) ou nº 7 (mão)", 0, "Algodão é o tecido-escola: marque, alinhave e costure sem medo."},
	"jeans":   {"agulha jeans 100/16 (máquina) ou nº 5 reforçada (mão)", 1, "Jeans pede agulha grossa e paciência nas dobras; gire o volante à mão nos trechos mais espessos."},
	"malha":   {"agulha ponta bola 75/11 (máquina) ou nº 9 (mão)", 1, "Malha estica: use ponto zigue-zague estreito ou costure sem puxar, senão a costura ondula."},
	"seda":    {"agulha microtex 60/8 (máquina) ou nº 10 fina (mão)", 1, "Seda escorrega e marca: alfinete só na margem de costura e teste a tensão num retalho."},
	"linho":   {"agulha universal 80/12 (máquina) ou nº 7 (mão)", 0, "Linho desfia fácil: faça o acabamento das bordas (chuleado) antes de montar."},
}

var experiencias = map[string]float64{"iniciante": 1.5, "intermediario": 1.0, "avancado": 0.75}

func dificuldadeNome(n int) string {
	switch {
	case n <= 1:
		return "fácil"
	case n == 2:
		return "média"
	default:
		return "difícil — vale treinar num retalho antes"
	}
}

// Planejar valida o pedido e calcula o plano de reparo.
func Planejar(p Pedido) (Plano, error) {
	info, ok := catalogo[p.Reparo]
	if !ok {
		return Plano{}, fmt.Errorf("reparo desconhecido %q (use barra, botao, ziper, remendo ou ajuste)", p.Reparo)
	}
	tec, ok := tecidos[p.Tecido]
	if !ok {
		return Plano{}, fmt.Errorf("tecido desconhecido %q (use algodao, jeans, malha, seda ou linho)", p.Tecido)
	}
	fator, ok := experiencias[p.Experiencia]
	if !ok {
		return Plano{}, fmt.Errorf("experiência desconhecida %q (use iniciante, intermediario ou avancado)", p.Experiencia)
	}
	if p.MedidaCm <= 0 || p.MedidaCm > 400 {
		return Plano{}, fmt.Errorf("medida_cm deve ficar entre 0 e 400 (veio %.1f)", p.MedidaCm)
	}
	pontos := int(math.Ceil(p.MedidaCm * info.pontosPorCm))
	linha := math.Round(p.MedidaCm*info.linhaPorCm*100) / 100
	if linha < 0.3 {
		linha = 0.3 // mínimo prático para enfiar, costurar e arrematar
	}
	tempo := int(math.Round((info.tempoBaseMin + p.MedidaCm*info.tempoPorCm) * fator))
	dif := info.dificuldade + tec.dificExtra
	if dif > 3 {
		dif = 3
	}
	dicas := []string{tec.dica, "Alinhavar antes da costura definitiva economiza desmanche: 2 minutos de alinhavo, zero arrependimento."}
	if p.Experiencia == "iniciante" {
		dicas = append(dicas, "Primeira vez? Faça o mesmo reparo num retalho ou peça velha antes da peça boa.")
	}
	return Plano{
		Reparo: p.Reparo, Nome: info.nome, Tecido: p.Tecido, Ponto: info.ponto,
		Pontos: pontos, LinhaMetros: linha, TempoMin: tempo,
		Dificuldade: dificuldadeNome(dif), Agulha: tec.agulha,
		Materiais: info.materiais, Passos: info.passos, Dicas: dicas,
	}, nil
}

// ReparoResumo alimenta o gráfico e a demo.
type ReparoResumo struct {
	Chave    string
	Nome     string
	TempoMin int // referência: 40 cm, intermediário
}

func ResumoCatalogo() []ReparoResumo {
	chaves := make([]string, 0, len(catalogo))
	for k := range catalogo {
		chaves = append(chaves, k)
	}
	sort.Strings(chaves)
	out := make([]ReparoResumo, 0, len(chaves))
	for _, k := range chaves {
		info := catalogo[k]
		out = append(out, ReparoResumo{k, info.nome,
			int(math.Round(info.tempoBaseMin + 40*info.tempoPorCm))})
	}
	return out
}

// Demo determinística: barra em jeans, 84 cm, iniciante (data de referência fixa).
func Demo() Plano {
	plano, _ := Planejar(Pedido{Reparo: "barra", Tecido: "jeans", MedidaCm: 84, Experiencia: "iniciante"})
	return plano
}

func FormatarPlano(pl Plano) string {
	s := fmt.Sprintf("ARA 180 · Costura Básica — %s\n", pl.Nome)
	s += fmt.Sprintf("tecido: %s · ponto: %s\n", pl.Tecido, pl.Ponto)
	s += fmt.Sprintf("pontos estimados: %d · linha: %.2f m · tempo: %d min · dificuldade: %s\n",
		pl.Pontos, pl.LinhaMetros, pl.TempoMin, pl.Dificuldade)
	s += fmt.Sprintf("agulha: %s\nmateriais:\n", pl.Agulha)
	for _, m := range pl.Materiais {
		s += "  - " + m + "\n"
	}
	s += "passos:\n"
	for i, p := range pl.Passos {
		s += fmt.Sprintf("  %d. %s\n", i+1, p)
	}
	s += "dicas:\n"
	for _, d := range pl.Dicas {
		s += "  * " + d + "\n"
	}
	return s
}
