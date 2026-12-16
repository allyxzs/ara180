package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHealth(t *testing.T) {
	rec := httptest.NewRecorder()
	NovoMux().ServeHTTP(rec, httptest.NewRequest("GET", "/api/health", nil))
	var corpo map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &corpo); err != nil {
		t.Fatal(err)
	}
	if corpo["ok"] != true || corpo["agente"] != "ara180" || corpo["porta"] != float64(1800) {
		t.Fatalf("health inesperado: %v", corpo)
	}
}

func TestDemoEndpoint(t *testing.T) {
	rec := httptest.NewRecorder()
	NovoMux().ServeHTTP(rec, httptest.NewRequest("GET", "/api/demo", nil))
	var pl Plano
	if err := json.Unmarshal(rec.Body.Bytes(), &pl); err != nil || pl.Pontos != 252 {
		t.Fatalf("demo endpoint: %v %+v", err, pl)
	}
}

func TestPlanejarEndpoint(t *testing.T) {
	corpo := strings.NewReader(`{"reparo":"remendo","tecido":"jeans","medida_cm":12,"experiencia":"intermediario"}`)
	req := httptest.NewRequest("POST", "/api/planejar", corpo)
	rec := httptest.NewRecorder()
	NovoMux().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d: %s", rec.Code, rec.Body)
	}
	var pl Plano
	if err := json.Unmarshal(rec.Body.Bytes(), &pl); err != nil || pl.Reparo != "remendo" {
		t.Fatalf("plano inesperado: %+v", pl)
	}
}

func TestPlanejarInvalido(t *testing.T) {
	req := httptest.NewRequest("POST", "/api/planejar", strings.NewReader(`{"reparo":"x"}`))
	rec := httptest.NewRecorder()
	NovoMux().ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("esperava 400, veio %d", rec.Code)
	}
}

func TestPagina(t *testing.T) {
	rec := httptest.NewRecorder()
	NovoMux().ServeHTTP(rec, httptest.NewRequest("GET", "/", nil))
	html := rec.Body.String()
	for _, trecho := range []string{"Costura Básica", "fita", "#ff2e88", "Monte seu plano"} {
		if !strings.Contains(html, trecho) {
			t.Fatalf("página sem %q", trecho)
		}
	}
}
