package handlers

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"

	"backend-gps/internal/database"
	"backend-gps/internal/models"
)

// CriarAtividade insere um novo treino e sua rota GPS no PostgreSQL com PostGIS
func CriarAtividade(w http.ResponseWriter, r *http.Request) {
	var novaAtividade models.Atividade

	err := json.NewDecoder(r.Body).Decode(&novaAtividade)
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		w.Write([]byte(`{"erro": "Corpo da requisição inválido"}`))
		return
	}

	// Monta a string WKT (Well-Known Text) para o PostGIS se houver pontos de GPS
	var wktLine interface{} = nil
	if len(novaAtividade.Pontos) > 0 {
		var pontosStr string
		for i, p := range novaAtividade.Pontos {
			if i > 0 {
				pontosStr += ", "
			}
			// Atenção ao padrão WKT do PostGIS: primeiro a Longitude (X) e depois a Latitude (Y)
			pontosStr += fmt.Sprintf("%f %f", p.Longitude, p.Latitude)
		}
		wktLine = fmt.Sprintf("LINESTRING(%s)", pontosStr)
	}

	// Query SQL incluindo a conversão da rota para geometria PostGIS (SRID 4326)
	query := `
		INSERT INTO atividades (titulo, tipo, distancia_metros, rota)
		VALUES ($1, $2, $3, ST_GeomFromText($4, 4326))
		RETURNING id;
	`

	var idGerado int
	err = database.Pool.QueryRow(
		context.Background(),
		query,
		novaAtividade.Titulo,
		novaAtividade.Tipo,
		novaAtividade.Distancia,
		wktLine,
	).Scan(&idGerado)

	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte(fmt.Sprintf(`{"erro": "Falha ao salvar no banco: %s"}`, err.Error())))
		return
	}

	novaAtividade.ID = idGerado

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"mensagem": "Atividade e rota salvas com sucesso",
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
