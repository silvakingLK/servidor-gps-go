package handlers

import (
	"context"
	"encoding/json"
	"net/http"

	"backend-gps/internal/database"
	"backend-gps/internal/models"
)

// CriarAtividade insere um novo treino no PostgreSQL
func CriarAtividade(w http.ResponseWriter, r *http.Request) {
	var novaAtividade models.Atividade

	err := json.NewDecoder(r.Body).Decode(&novaAtividade)
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte(`{"erro": "Corpo da requisição inválido"}`))
		return
	}

	// Query SQL de inserção retornando o ID gerado pelo banco
	query := `
		INSERT INTO atividades (titulo, tipo, distancia_metros)
		VALUES ($1, $2, $3)
		RETURNING id;
	`

	var idGerado int
	err = database.Pool.QueryRow(
		context.Background(),
		query,
		novaAtividade.Titulo,
		novaAtividade.Tipo,
		novaAtividade.Distancia,
	).Scan(&idGerado)

	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte(`{"erro": "Falha ao salvar no banco de dados"}`))
		return
	}

	// Atribui o ID real do banco
	novaAtividade.ID = idGerado

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"mensagem": "Atividade salva com sucesso",
		"id":       idGerado,
		"titulo":   novaAtividade.Titulo,
		"tipo":     novaAtividade.Tipo,
	})
}

// ListarAtividades busca todos os treinos cadastrados no PostgreSQL
func ListarAtividades(w http.ResponseWriter, r *http.Request) {
	query := `SELECT id, titulo, tipo, distancia_metros FROM atividades ORDER BY id DESC;`

	rows, err := database.Pool.Query(context.Background(), query)
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte(`{"erro": "Falha ao consultar banco"}`))
		return
	}
	defer rows.Close()

	var lista []models.Atividade
	for rows.Next() {
		var a models.Atividade
		if err := rows.Scan(&a.ID, &a.Titulo, &a.Tipo, &a.Distancia); err != nil {
			continue
		}
		lista = append(lista, a)
	}
	if lista == nil {
		lista = []models.Atividade{}
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(lista)
}
