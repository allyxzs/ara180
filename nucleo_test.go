package main

import (
	"strings"
	"testing"
)

func TestDemoBarraJeans(t *testing.T) {
	pl := Demo()
	if pl.Pontos != 252 || pl.TempoMin != 57 || pl.LinhaMetros != 2.52 {
		t.Fatalf("demo inesperada: %+v", pl)
	}
	if !strings.Contains(pl.Ponto, "invisível") || len(pl.Passos) != 5 {
		t.Fatalf("ponto/passos inesperados: %+v", pl)
	}
}

func TestBotaoMinimoDeLinha(t *testing.T) {
	pl, err := Planejar(Pedido{Reparo: "botao", Tecido: "algodao", MedidaCm: 2, Experiencia: "intermediario"})
	if err != nil {
		t.Fatal(err)
	}
	if pl.LinhaMetros != 0.3 || pl.Pontos != 16 {
		t.Fatalf("botão inesperado: %+v", pl)
	}
}

func TestExperienciaAfetaTempo(t *testing.T) {
	base := Pedido{Reparo: "ziper", Tecido: "algodao", MedidaCm: 20, Experiencia: "iniciante"}
	ini, _ := Planejar(base)
	base.Experiencia = "avancado"
	ava, _ := Planejar(base)
	if !(ini.TempoMin > ava.TempoMin) {
		t.Fatalf("iniciante deveria demorar mais: %d vs %d", ini.TempoMin, ava.TempoMin)
	}
}

func TestValidacoes(t *testing.T) {
	casos := []Pedido{
		{Reparo: "bordado", Tecido: "algodao", MedidaCm: 10, Experiencia: "iniciante"},
		{Reparo: "barra", Tecido: "couro", MedidaCm: 10, Experiencia: "iniciante"},
		{Reparo: "barra", Tecido: "algodao", MedidaCm: 0, Experiencia: "iniciante"},
		{Reparo: "barra", Tecido: "algodao", MedidaCm: 999, Experiencia: "iniciante"},
		{Reparo: "barra", Tecido: "algodao", MedidaCm: 10, Experiencia: "mestre"},
	}
	for _, c := range casos {
		if _, err := Planejar(c); err == nil {
			t.Fatalf("esperava erro para %+v", c)
		}
	}
}

func TestCatalogoCompleto(t *testing.T) {
	if len(ResumoCatalogo()) != 5 {
		t.Fatal("catálogo deveria ter 5 reparos")
	}
	for _, r := range ResumoCatalogo() {
		if r.TempoMin <= 0 {
			t.Fatalf("tempo inválido em %s", r.Chave)
		}
	}
}

func TestGraficoDeterministico(t *testing.T) {
	a, b := GraficoSVG(), GraficoSVG()
	if a != b || !strings.Contains(a, "#ff2e88") || !strings.Contains(a, "ziper") {
		t.Fatal("gráfico não determinístico ou incompleto")
	}
}

func TestFormatarPlano(t *testing.T) {
	txt := FormatarPlano(Demo())
	for _, trecho := range []string{"Costura Básica", "252", "materiais:", "passos:"} {
		if !strings.Contains(txt, trecho) {
			t.Fatalf("texto sem %q", trecho)
		}
	}
}
