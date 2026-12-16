package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHealthDemoPagina(t *testing.T) {
	h := novoHandler()
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("GET", "/api/health", nil))
	var health map[string]interface{}
	json.Unmarshal(rec.Body.Bytes(), &health)
	if rec.Code != 200 || health["ok"] != true || health["agente"] != "ara156" ||
		health["porta"] != float64(1560) {
		t.Fatalf("health: %d %v", rec.Code, health)
	}
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("GET", "/api/demo", nil))
	if !strings.Contains(rec.Body.String(), "Bonjour") {
		t.Fatalf("demo sem frases: %s", rec.Body.String()[:200])
	}
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("GET", "/", nil))
	if !strings.Contains(rec.Body.String(), "Francês") ||
		!strings.Contains(rec.Body.String(), "flashcard") {
		t.Fatal("página inesperada")
	}
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("GET", "/nada", nil))
	if rec.Code != http.StatusNotFound {
		t.Fatalf("rota desconhecida: %d", rec.Code)
	}
}
func TestPostQuiz(t *testing.T) {
	h := novoHandler()
	corpo := strings.NewReader(`{"respostas":{"1":"Bom dia! / Olá!"}}`)
	req := httptest.NewRequest("POST", "/api/quiz", corpo)
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	var r Resultado
	json.Unmarshal(rec.Body.Bytes(), &r)
	if rec.Code != 200 || r.Acertos != 1 {
		t.Fatalf("POST quiz: %d %+v", rec.Code, r)
	}
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest("POST", "/api/quiz", strings.NewReader("não-json")))
	if rec.Code != 400 {
		t.Fatalf("POST inválido deveria ser 400: %d", rec.Code)
	}
}
