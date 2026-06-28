package main

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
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
	dataPath := resolveDataPath()
	router := NewRouter(dataPath)

	log.Println("API iniciada na porta 8080")
	if err := http.ListenAndServe(":8080", router); err != nil {
		log.Fatal(err)
	}
}

func resolveDataPath() string {
	_, sourceFile, _, ok := runtime.Caller(0)
	if !ok {
		return filepath.Join("api", "data", "treinos.json")
	}

	return filepath.Join(filepath.Dir(sourceFile), "data", "treinos.json")
}

func NewRouter(dataPath string) http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /status", statusHandler)
	mux.HandleFunc("GET /treinos", getTreinosHandler(dataPath))
	mux.HandleFunc("GET /treino/{id}", getTreinoByIDHandler(dataPath))

	return mux
}

func writeJSON(w http.ResponseWriter, statusCode int, response APIResponse) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	json.NewEncoder(w).Encode(response)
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

func getTreinoByIDHandler(dataPath string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, err := strconv.Atoi(r.PathValue("id"))
		if err != nil {
			writeJSON(w, http.StatusNotFound, APIResponse{
				Success: false,
				Message: "Identificador inválido",
			})
			return
		}

		treino, err := findTreinoByID(dataPath, id)
		if err != nil {
			writeJSON(w, http.StatusNotFound, APIResponse{
				Success: false,
				Message: "Treino não encontrado",
			})
			return
		}

		writeJSON(w, http.StatusOK, APIResponse{
			Success: true,
			Message: "Treino encontrado com sucesso",
			Data:    treino,
		})
	}
}

func findTreinoByID(dataPath string, id int) (Treino, error) {
	treinos, err := loadTreinos(dataPath)
	if err != nil {
		return Treino{}, err
	}

	for _, treino := range treinos {
		if treino.ID == id {
			return treino, nil
		}
	}

	return Treino{}, errors.New("treino não encontrado")
}
