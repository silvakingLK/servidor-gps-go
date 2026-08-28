package main

import (
	"fmt"
	"net/http"

	"backend-gps/internal/database"
	"backend-gps/internal/handlers"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"
)

func main() {
	// Conexão com o banco de dados
	if err := database.Conectar(); err != nil {
		fmt.Println("Erro fatal ao conectar no banco:", err)
		return
	}
	fmt.Println("Banco conectado com sucesso!")

	r := chi.NewRouter()

	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)

	r.Use(cors.Handler(cors.Options{
		AllowedOrigins: []string{"*"},
		AllowedMethods: []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders: []string{"Accept", "Authorization", "Content-Type"},
	}))

	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"status": "ok"}`))
	})

	r.Post("/api/v1/atividades", handlers.CriarAtividade)
	r.Get("/api/v1/atividades", handlers.ListarAtividades) // Nova rota adicionada
	r.Get("/api/v1/hexagonos", handlers.ListarHexagonos)

	fmt.Println("Servidor rodando em http://localhost:8080")
	http.ListenAndServe(":8080", r)
}
