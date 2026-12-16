package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHealth(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/api/health", nil)
	rec := httptest.NewRecorder()
	novoMux().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("health status %d", rec.Code)
	}
	var corpo map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &corpo); err != nil {
		t.Fatal(err)
	}
	if corpo["ok"] != true || corpo["agente"] != "ara235" || corpo["porta"] != float64(2350) {
		t.Fatalf("health inesperado: %v", corpo)
	}
}

func TestDemoEPagina(t *testing.T) {
	mux := novoMux()
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/demo", nil))
	var r Resultado
	if err := json.Unmarshal(rec.Body.Bytes(), &r); err != nil {
		t.Fatal(err)
	}
	if r.ProntidaoPct != 55 {
		t.Fatalf("demo prontidão %d", r.ProntidaoPct)
	}
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))
	if !strings.Contains(rec.Body.String(), "Quadro de tarefas") {
		t.Fatal("página sem quadro de tarefas")
	}
}

func TestPostPlanejar(t *testing.T) {
	corpo := `{"mutirao":"Horta","tarefas":[{"titulo":"Cavar","papel":"Solo",
		"responsavel":"Ana","voluntarios_necessarios":1,"voluntarios":["Ana"]}],
		"materiais":[{"item":"Mudas","necessario":10,"conseguido":10}]}`
	req := httptest.NewRequest(http.MethodPost, "/api/planejar", strings.NewReader(corpo))
	rec := httptest.NewRecorder()
	novoMux().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("POST status %d: %s", rec.Code, rec.Body.String())
	}
	var r Resultado
	if err := json.Unmarshal(rec.Body.Bytes(), &r); err != nil {
		t.Fatal(err)
	}
	if r.ProntidaoPct != 100 {
		t.Fatalf("prontidão esperada 100, veio %d", r.ProntidaoPct)
	}
}

func TestPostInvalido(t *testing.T) {
	req := httptest.NewRequest(http.MethodPost, "/api/planejar",
		strings.NewReader(`{"tarefas":[]}`))
	rec := httptest.NewRecorder()
	novoMux().ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("esperava 400, veio %d", rec.Code)
	}
}
