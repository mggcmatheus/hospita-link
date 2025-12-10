package database

import (
	"database/sql"
	"fmt"

	_ "github.com/lib/pq"
)

func NovaConexao(databaseURL string) (*sql.DB, error) {
	db, err := sql.Open("postgres", databaseURL)
	if err != nil {
		return nil, fmt.Errorf("erro ao abrir conexão: %w", err)
	}

	if err := db.Ping(); err != nil {
		return nil, fmt.Errorf("erro ao fazer ping no banco: %w", err)
	}

	return db, nil
}

func ExecutarMigrations(db *sql.DB) error {
	// Criar tabelas básicas
	queries := []string{
		`CREATE TABLE IF NOT EXISTS prescricoes (
			id SERIAL PRIMARY KEY,
			data_prescricao TIMESTAMP NOT NULL DEFAULT NOW(),
			medico_id INTEGER NOT NULL,
			medico_nome VARCHAR(255) NOT NULL,
			paciente_id INTEGER NOT NULL,
			paciente_nome VARCHAR(255) NOT NULL,
			tipo_exame VARCHAR(255) NOT NULL,
			status VARCHAR(50) NOT NULL DEFAULT 'solicitado',
			observacoes TEXT,
			created_at TIMESTAMP NOT NULL DEFAULT NOW(),
			updated_at TIMESTAMP NOT NULL DEFAULT NOW()
		)`,
		`CREATE TABLE IF NOT EXISTS exames (
			id SERIAL PRIMARY KEY,
			prescricao_id INTEGER REFERENCES prescricoes(id),
			data_realizacao TIMESTAMP NOT NULL,
			laboratorio VARCHAR(255) NOT NULL,
			tipo_exame VARCHAR(255) NOT NULL,
			status VARCHAR(50) NOT NULL DEFAULT 'realizado',
			resultado TEXT,
			created_at TIMESTAMP NOT NULL DEFAULT NOW(),
			updated_at TIMESTAMP NOT NULL DEFAULT NOW()
		)`,
		`CREATE TABLE IF NOT EXISTS faturas (
			id SERIAL PRIMARY KEY,
			laboratorio VARCHAR(255) NOT NULL,
			mes_referencia VARCHAR(7) NOT NULL,
			data_recebimento TIMESTAMP NOT NULL DEFAULT NOW(),
			valor_total DECIMAL(10,2) NOT NULL DEFAULT 0,
			status VARCHAR(50) NOT NULL DEFAULT 'pendente',
			created_at TIMESTAMP NOT NULL DEFAULT NOW(),
			updated_at TIMESTAMP NOT NULL DEFAULT NOW()
		)`,
		`CREATE TABLE IF NOT EXISTS itens_fatura (
			id SERIAL PRIMARY KEY,
			fatura_id INTEGER NOT NULL REFERENCES faturas(id) ON DELETE CASCADE,
			tipo_exame VARCHAR(255) NOT NULL,
			quantidade INTEGER NOT NULL DEFAULT 1,
			valor_unitario DECIMAL(10,2) NOT NULL,
			valor_total DECIMAL(10,2) NOT NULL,
			data_exame DATE,
			created_at TIMESTAMP NOT NULL DEFAULT NOW()
		)`,
		`CREATE TABLE IF NOT EXISTS auditorias (
			id SERIAL PRIMARY KEY,
			fatura_id INTEGER NOT NULL REFERENCES faturas(id),
			data_auditoria TIMESTAMP NOT NULL DEFAULT NOW(),
			status VARCHAR(50) NOT NULL DEFAULT 'processando',
			total_itens_fatura INTEGER NOT NULL DEFAULT 0,
			total_exames_encontrados INTEGER NOT NULL DEFAULT 0,
			total_discrepancias INTEGER NOT NULL DEFAULT 0,
			valor_total_faturado DECIMAL(10,2) NOT NULL DEFAULT 0,
			valor_total_validado DECIMAL(10,2) NOT NULL DEFAULT 0,
			created_at TIMESTAMP NOT NULL DEFAULT NOW()
		)`,
		`CREATE TABLE IF NOT EXISTS discrepancias (
			id SERIAL PRIMARY KEY,
			auditoria_id INTEGER NOT NULL REFERENCES auditorias(id) ON DELETE CASCADE,
			tipo VARCHAR(50) NOT NULL,
			severidade VARCHAR(20) NOT NULL DEFAULT 'media',
			detalhes TEXT NOT NULL,
			item_fatura_id INTEGER REFERENCES itens_fatura(id),
			exame_id INTEGER REFERENCES exames(id),
			valor_divergencia DECIMAL(10,2),
			created_at TIMESTAMP NOT NULL DEFAULT NOW()
		)`,
		`CREATE INDEX IF NOT EXISTS idx_prescricoes_paciente ON prescricoes(paciente_id)`,
		`CREATE INDEX IF NOT EXISTS idx_prescricoes_medico ON prescricoes(medico_id)`,
		`CREATE INDEX IF NOT EXISTS idx_exames_prescricao ON exames(prescricao_id)`,
		`CREATE INDEX IF NOT EXISTS idx_exames_laboratorio ON exames(laboratorio)`,
		`CREATE INDEX IF NOT EXISTS idx_itens_fatura_fatura ON itens_fatura(fatura_id)`,
		`CREATE INDEX IF NOT EXISTS idx_auditorias_fatura ON auditorias(fatura_id)`,
		`CREATE INDEX IF NOT EXISTS idx_discrepancias_auditoria ON discrepancias(auditoria_id)`,
	}

	for _, query := range queries {
		if _, err := db.Exec(query); err != nil {
			return fmt.Errorf("erro ao executar migration: %w", err)
		}
	}

	return nil
}

