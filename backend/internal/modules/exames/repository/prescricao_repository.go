package repository

import (
	"database/sql"
	"hospita-link/backend/internal/modules/exames/domain"
	"time"
)

type PrescricaoRepository struct {
	db *sql.DB
}

func NovoPrescricaoRepository(db *sql.DB) *PrescricaoRepository {
	return &PrescricaoRepository{db: db}
}

func (r *PrescricaoRepository) Criar(p *domain.Prescricao) error {
	query := `
		INSERT INTO prescricoes (data_prescricao, medico_id, medico_nome, paciente_id, paciente_nome, tipo_exame, status, observacoes)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		RETURNING id, created_at, updated_at
	`
	err := r.db.QueryRow(
		query,
		p.DataPrescricao,
		p.MedicoID,
		p.MedicoNome,
		p.PacienteID,
		p.PacienteNome,
		p.TipoExame,
		p.Status,
		p.Observacoes,
	).Scan(&p.ID, &p.CreatedAt, &p.UpdatedAt)
	return err
}

func (r *PrescricaoRepository) BuscarPorID(id int) (*domain.Prescricao, error) {
	p := &domain.Prescricao{}
	query := `
		SELECT id, data_prescricao, medico_id, medico_nome, paciente_id, paciente_nome, tipo_exame, status, observacoes, created_at, updated_at
		FROM prescricoes
		WHERE id = $1
	`
	err := r.db.QueryRow(query, id).Scan(
		&p.ID,
		&p.DataPrescricao,
		&p.MedicoID,
		&p.MedicoNome,
		&p.PacienteID,
		&p.PacienteNome,
		&p.TipoExame,
		&p.Status,
		&p.Observacoes,
		&p.CreatedAt,
		&p.UpdatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	return p, err
}

func (r *PrescricaoRepository) Listar(limit, offset int) ([]*domain.Prescricao, error) {
	query := `
		SELECT id, data_prescricao, medico_id, medico_nome, paciente_id, paciente_nome, tipo_exame, status, observacoes, created_at, updated_at
		FROM prescricoes
		ORDER BY data_prescricao DESC
		LIMIT $1 OFFSET $2
	`
	rows, err := r.db.Query(query, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var prescricoes []*domain.Prescricao
	for rows.Next() {
		p := &domain.Prescricao{}
		err := rows.Scan(
			&p.ID,
			&p.DataPrescricao,
			&p.MedicoID,
			&p.MedicoNome,
			&p.PacienteID,
			&p.PacienteNome,
			&p.TipoExame,
			&p.Status,
			&p.Observacoes,
			&p.CreatedAt,
			&p.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}
		prescricoes = append(prescricoes, p)
	}
	return prescricoes, rows.Err()
}

func (r *PrescricaoRepository) Atualizar(p *domain.Prescricao) error {
	query := `
		UPDATE prescricoes
		SET data_prescricao = $2, medico_id = $3, medico_nome = $4, paciente_id = $5, paciente_nome = $6, tipo_exame = $7, status = $8, observacoes = $9, updated_at = NOW()
		WHERE id = $1
		RETURNING updated_at
	`
	return r.db.QueryRow(
		query,
		p.ID,
		p.DataPrescricao,
		p.MedicoID,
		p.MedicoNome,
		p.PacienteID,
		p.PacienteNome,
		p.TipoExame,
		p.Status,
		p.Observacoes,
	).Scan(&p.UpdatedAt)
}

func (r *PrescricaoRepository) BuscarPorTipoExameEData(tipoExame string, dataInicio, dataFim time.Time) ([]*domain.Prescricao, error) {
	query := `
		SELECT id, data_prescricao, medico_id, medico_nome, paciente_id, paciente_nome, tipo_exame, status, observacoes, created_at, updated_at
		FROM prescricoes
		WHERE tipo_exame = $1 AND data_prescricao BETWEEN $2 AND $3
		ORDER BY data_prescricao DESC
	`
	rows, err := r.db.Query(query, tipoExame, dataInicio, dataFim)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var prescricoes []*domain.Prescricao
	for rows.Next() {
		p := &domain.Prescricao{}
		err := rows.Scan(
			&p.ID,
			&p.DataPrescricao,
			&p.MedicoID,
			&p.MedicoNome,
			&p.PacienteID,
			&p.PacienteNome,
			&p.TipoExame,
			&p.Status,
			&p.Observacoes,
			&p.CreatedAt,
			&p.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}
		prescricoes = append(prescricoes, p)
	}
	return prescricoes, rows.Err()
}

