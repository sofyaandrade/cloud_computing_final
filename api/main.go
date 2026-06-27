package main

import (
	"encoding/json"
	"log"
	"net/http"
	"os"
)

const (
	appName    = "Plataforma de Treinos Online"
	appVersion = "0.1.0"
)

type Treino struct {
	ID             int    `json:"id"`
	Nome           string `json:"nome"`
	Categoria      string `json:"categoria"`
	Nivel          string `json:"nivel"`
	DuracaoMinutos int    `json:"duracao_minutos"`
	Instrutor      string `json:"instrutor"`
	Objetivo       string `json:"objetivo"`
}

type APIResponse struct {
	Success bool        `json:"success"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}

func main() {
	router := NewRouter("data/treinos.json")

	log.Println("API iniciada na porta 8080")
	if err := http.ListenAndServe(":8080", router); err != nil {
		log.Fatal(err)
	}
}

func NewRouter(dataPath string) http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /status", statusHandler)
	mux.HandleFunc("GET /treino", getTreinosHandler(dataPath))

	return mux
}

func statusHandler(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, APIResponse{
		Success: true,
		Message: "Aplicação em funcionamento",
		Data: map[string]string{
			"nome":   appName,
			"versao": appVersion,
			"status": "ok",
		},
	})
}

func getTreinosHandler(dataPath string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		treinos, err := loadTreinos(dataPath)
		if err != nil {
			writeJSON(w, http.StatusInternalServerError, APIResponse{
				Success: false,
				Message: "Erro ao carregar os dados de treinso",
			})
			return
		}

		writeJSON(w, http.StatusOK, APIResponse{
			Success: true,
			Message: "Treinos encontrados com sucesso",
			Data:    treinos,
		})
	}
}

func loadTreinos(dataPath string) ([]Treino, error) {
	file, err := os.Open(dataPath)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	var treinos []Treino
	if err := json.NewDecoder(file).Decode(&treinos); err != nil {
		return nil, err
	}

	return treinos, nil
}

func writeJSON(w http.ResponseWriter, statusCode int, response APIResponse) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	json.NewEncoder(w).Encode(response)
}
