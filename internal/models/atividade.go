package models

import "time"

// PontoGPS representa uma coordenada enviada pelo app Flutter
type PontoGPS struct {
	Latitude  float64   `json:"latitude"`
	Longitude float64   `json:"longitude"`
	Altitude  float64   `json:"altitude"`
	DataHora  time.Time `json:"data_hora"`
}

// Atividade representa um treino ou percurso gravado
type Atividade struct {
	ID        int        `json:"id"`
	Titulo    string     `json:"titulo"`
	Tipo      string     `json:"tipo"` // ex: "corrida", "ciclismo"
	Distancia float64    `json:"distancia_metros"`
	Pontos    []PontoGPS `json:"pontos,omitempty"`
}