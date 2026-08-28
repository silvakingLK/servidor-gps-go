package handlers

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"

	"backend-gps/internal/database"
	"backend-gps/internal/models"
)

// CriarAtividade insere um novo treino, grava a rota GPS e conquista os territórios correspondentes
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
			// Atenção ao WKT: primeiro Longitude (X), depois Latitude (Y)
			pontosStr += fmt.Sprintf("%f %f", p.Longitude, p.Latitude)
		}
		wktLine = fmt.Sprintf("LINESTRING(%s)", pontosStr)
	}

	// 1. Salva a atividade e a rota no banco
	queryAtividade := `
		INSERT INTO atividades (titulo, tipo, distancia_metros, rota)
		VALUES ($1, $2, $3, ST_GeomFromText($4, 4326))
		RETURNING id;
	`

	var idGerado int
	err = database.Pool.QueryRow(
		context.Background(),
		queryAtividade,
		novaAtividade.Titulo,
		novaAtividade.Tipo,
		novaAtividade.Distancia,
		wktLine,
	).Scan(&idGerado)

	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte(fmt.Sprintf(`{"erro": "Falha ao salvar atividade: %s"}`, err.Error())))
		return
	}

	// 2. MÁGICA DO POSTGIS: Conquista os hexágonos que cruzam com a rota da atividade recém-criada!
	queryConquista := `
		UPDATE hexagonos
		SET dono = 'Lincoln' -- Aqui depois podemos colocar o ID/Nome dinâmico do usuário logado
		WHERE id IN (
			SELECT h.id
			FROM hexagonos h
			JOIN atividades a ON a.id = $1
			WHERE ST_Intersects(h.geometria, a.rota)
		);
	`
	_, err = database.Pool.Exec(context.Background(), queryConquista, idGerado)
	if err != nil {
		// Apenas logamos o erro se houver falha na conquista, mas mantemos a atividade salva
		fmt.Printf("Erro ao conquistar territórios: %v\n", err)
	}

	novaAtividade.ID = idGerado

	// Resposta de sucesso para o app
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]interface{}{
		"mensagem": "Atividade salva e territórios conquistados com sucesso!",
		"id":       idGerado,
		"titulo":   novaAtividade.Titulo,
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
