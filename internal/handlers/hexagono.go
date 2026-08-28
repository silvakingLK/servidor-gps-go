package handlers

import (
	"context"
	"encoding/json"
	"net/http"

	"backend-gps/internal/database"
)

// HexagonoResponse estrutura para retornar o hexágono e seu GeoJSON para o app
type HexagonoResponse struct {
	ID        int         `json:"id"`
	Geometria interface{} `json:"geometria"` // Recebe o GeoJSON gerado pelo PostGIS
	Dono      string      `json:"dono"`
}

// ListarHexagonos busca todos os territórios e retorna em formato JSON
func ListarHexagonos(w http.ResponseWriter, r *http.Request) {
	// ST_AsGeoJSON transforma o polígono do banco em um objeto JSON de geometria
	query := `SELECT id, ST_AsGeoJSON(geometria)::json, dono FROM hexagonos;`

	rows, err := database.Pool.Query(context.Background(), query)
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte(`{"erro": "Falha ao buscar hexágonos"}`))
		return
	}
	defer rows.Close()

	var lista []HexagonoResponse
	for rows.Next() {
		var h HexagonoResponse
		var geoBytes []byte

		if err := rows.Scan(&h.ID, &geoBytes, &h.Dono); err != nil {
			continue
		}

		// Decodifica o GeoJSON bruto para ser embutido na resposta
		var geoJson interface{}
		json.Unmarshal(geoBytes, &geoJson)
		h.Geometria = geoJson

		lista = append(lista, h)
	}

	if lista == nil {
		lista = []HexagonoResponse{}
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(lista)
}
