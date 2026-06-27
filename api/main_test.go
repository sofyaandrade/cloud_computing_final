package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

const testDataPath = "data/treinos.json"

func TestGetTreinosReturnsHTTP200(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/treinos", nil)
	res := httptest.NewRecorder()

	NewRouter(testDataPath).ServeHTTP(res, req)

	if res.Code != http.StatusOK {
		t.Fatalf("esperado status 200, recebido %d", res.Code)
	}
}

func TestGetTreinosJSONStructure(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/treinos", nil)
	res := httptest.NewRecorder()

	NewRouter(testDataPath).ServeHTTP(res, req)

	var body struct {
		Success bool     `json:"success"`
		Message string   `json:"message"`
		Data    []Treino `json:"data"`
	}

	if err := json.Unmarshal(res.Body.Bytes(), &body); err != nil {
		t.Fatalf("erro ao converter JSON: %v", err)
	}

	if !body.Success || body.Message == "" || len(body.Data) == 0 {
		t.Fatalf("estrutura JSON inválida ou dados ausentes")
	}

	first := body.Data[0]
	if first.ID == 0 || first.Nome == "" || first.Categoria == "" || first.Nivel == "" || first.DuracaoMinutos == 0 || first.Instrutor == "" || first.Objetivo == "" {
		t.Fatalf("campos obrigatórios do treino não foram retornados corretamente")
	}
}

func TestGetTreinoByIDReturnsHTTP404WhenNotFound(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/treino/999", nil)
	res := httptest.NewRecorder()

	NewRouter(testDataPath).ServeHTTP(res, req)

	if res.Code != http.StatusNotFound {
		t.Fatalf("esperado status 404, recebido %d", res.Code)
	}
}

func TestStatusRouteReturnsApplicationHealth(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/status", nil)
	res := httptest.NewRecorder()

	NewRouter(testDataPath).ServeHTTP(res, req)

	if res.Code != http.StatusOK {
		t.Fatalf("esperado status 200, recebido %d", res.Code)
	}

	var body struct {
		Success bool `json:"success"`
		Data    struct {
			Nome   string `json:"nome"`
			Versao string `json:"versao"`
			Status string `json:"status"`
		} `json:"data"`
	}

	if err := json.Unmarshal(res.Body.Bytes(), &body); err != nil {
		t.Fatalf("erro ao converter JSON: %v", err)
	}

	if !body.Success || body.Data.Nome == "" || body.Data.Versao == "" || body.Data.Status != "ok" {
		t.Fatalf("rota /status não retornou informações de saúde válidas")
	}
}
