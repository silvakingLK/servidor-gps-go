-- Garante que a extensão PostGIS está ativada no banco
CREATE EXTENSION IF NOT EXISTS postgis;

-- Tabela de atividades com suporte a rotas espaciais (GPS)
CREATE TABLE IF NOT EXISTS atividades (
    id SERIAL PRIMARY KEY,
    titulo VARCHAR(100) NOT NULL,
    tipo VARCHAR(50) NOT NULL,
    distancia_metros DOUBLE PRECISION NOT NULL,
    rota GEOMETRY(LineString, 4326)
);