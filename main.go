package main

import (
	"encoding/json"
	"fmt"
	"os"
)

const versao = "1.0.0"

func uso() {
	fmt.Println("ARA 180 · Costura Básica — pontos, ajustes e reparos em roupas")
	fmt.Println("uso: ara180 <demo|planejar <arquivo.json>|grafico <saida.svg>|serve|--version>")
}

func main() {
	if len(os.Args) < 2 {
		uso()
		os.Exit(2)
	}
	switch os.Args[1] {
	case "--version", "version":
		fmt.Println("ara180 " + versao)
	case "demo":
		fmt.Print(FormatarPlano(Demo()))
		fmt.Println("\ncatálogo (tempo de referência, 40 cm, intermediário):")
		for _, r := range ResumoCatalogo() {
			fmt.Printf("  %-8s %3d min  %s\n", r.Chave, r.TempoMin, r.Nome)
		}
	case "planejar":
		if len(os.Args) < 3 {
			fmt.Fprintln(os.Stderr, "uso: ara180 planejar <arquivo.json>")
			os.Exit(2)
		}
		dados, err := os.ReadFile(os.Args[2])
		if err != nil {
			fmt.Fprintln(os.Stderr, "erro:", err)
			os.Exit(1)
		}
		var p Pedido
		if err := json.Unmarshal(dados, &p); err != nil {
			fmt.Fprintln(os.Stderr, "JSON inválido:", err)
			os.Exit(1)
		}
		plano, err := Planejar(p)
		if err != nil {
			fmt.Fprintln(os.Stderr, "erro:", err)
			os.Exit(1)
		}
		fmt.Print(FormatarPlano(plano))
	case "grafico":
		if len(os.Args) < 3 {
			fmt.Fprintln(os.Stderr, "uso: ara180 grafico <saida.svg>")
			os.Exit(2)
		}
		if err := os.WriteFile(os.Args[2], []byte(GraficoSVG()), 0o644); err != nil {
			fmt.Fprintln(os.Stderr, "erro:", err)
			os.Exit(1)
		}
		fmt.Println("gráfico gravado em", os.Args[2])
	case "serve":
		if err := Servir(); err != nil {
			fmt.Fprintln(os.Stderr, "erro:", err)
			os.Exit(1)
		}
	default:
		uso()
		os.Exit(2)
	}
}
