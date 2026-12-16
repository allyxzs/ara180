package main

import (
	"encoding/json"
	"fmt"
	"net/http"
)

const Porta = 1800

func escreverJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

// NovoMux monta as rotas locais do agente.
func NovoMux() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/health", func(w http.ResponseWriter, r *http.Request) {
		escreverJSON(w, http.StatusOK, map[string]any{"ok": true, "agente": "ara180", "porta": Porta})
	})
	mux.HandleFunc("GET /api/demo", func(w http.ResponseWriter, r *http.Request) {
		escreverJSON(w, http.StatusOK, Demo())
	})
	mux.HandleFunc("POST /api/planejar", func(w http.ResponseWriter, r *http.Request) {
		var p Pedido
		if err := json.NewDecoder(r.Body).Decode(&p); err != nil {
			escreverJSON(w, http.StatusBadRequest, map[string]string{"erro": "JSON inválido: " + err.Error()})
			return
		}
		plano, err := Planejar(p)
		if err != nil {
			escreverJSON(w, http.StatusBadRequest, map[string]string{"erro": err.Error()})
			return
		}
		escreverJSON(w, http.StatusOK, plano)
	})
	mux.HandleFunc("GET /", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprint(w, PaginaHTML())
	})
	return mux
}

func Servir() error {
	fmt.Printf("ARA 180 Costura Básica em http://127.0.0.1:%d (só local, Ctrl+C para sair)\n", Porta)
	return http.ListenAndServe(fmt.Sprintf("127.0.0.1:%d", Porta), NovoMux())
}
