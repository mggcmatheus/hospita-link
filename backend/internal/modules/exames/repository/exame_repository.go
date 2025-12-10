package repository

import (
	"database/sql"
	"hospita-link/backend/internal/modules/exames/domain"
	"time"
)

type ExameRepository struct {
	db *sql.DB
}

func NovoExameRepository(db *sql.DB) *ExameRepository {
	return &ExameRepository{db: db}
}

func (r *ExameRepository) Criar(e *domain.Exame) error {
	query := `
		INSERT INTO exames (prescricao_id, data_realizacao, laboratorio, tipo_exame, status, resultado)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id, created_at, updated_at
	`
	err := r.db.QueryRow(
		query,
		e.PrescricaoID,
		e.DataRealizacao,
		e.Laboratorio,
		e.TipoExame,
		e.Status,
		e.Resultado,
	).Scan(&e.ID, &e.CreatedAt, &e.UpdatedAt)
	return err
}

func (r *ExameRepository) BuscarPorID(id int) (*domain.Exame, error) {
	e := &domain.Exame{}
	query := `
		SELECT id, prescricao_id, data_realizacao, laboratorio, tipo_exame, status, resultado, created_at, updated_at
		FROM exames
		WHERE id = $1
	`
	var prescricaoID sql.NullInt64
	err := r.db.QueryRow(query, id).Scan(
		&e.ID,
		&prescricaoID,
		&e.DataRealizacao,
		&e.Laboratorio,
		&e.TipoExame,
		&e.Status,
		&e.Resultado,
		&e.CreatedAt,
		&e.UpdatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if prescricaoID.Valid {
		val := int(prescricaoID.Int64)
		e.PrescricaoID = &val
	}
	return e, err
}

func (r *ExameRepository) Listar(limit, offset int) ([]*domain.Exame, error) {
	query := `
		SELECT id, prescricao_id, data_realizacao, laboratorio, tipo_exame, status, resultado, created_at, updated_at
		FROM exames
		ORDER BY data_realizacao DESC
		LIMIT $1 OFFSET $2
	`
	rows, err := r.db.Query(query, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var exames []*domain.Exame
	for rows.Next() {
		e := &domain.Exame{}
		var prescricaoID sql.NullInt64
		err := rows.Scan(
			&e.ID,
			&prescricaoID,
			&e.DataRealizacao,
			&e.Laboratorio,
			&e.TipoExame,
			&e.Status,
			&e.Resultado,
			&e.CreatedAt,
			&e.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}
		if prescricaoID.Valid {
			val := int(prescricaoID.Int64)
			e.PrescricaoID = &val
		}
		exames = append(exames, e)
	}
	return exames, rows.Err()
}

func (r *ExameRepository) BuscarPorTipoExameEData(tipoExame string, laboratorio string, dataInicio, dataFim time.Time) ([]*domain.Exame, error) {
	query := `
		SELECT id, prescricao_id, data_realizacao, laboratorio, tipo_exame, status, resultado, created_at, updated_at
		FROM exames
		WHERE tipo_exame = $1 AND laboratorio = $2 AND data_realizacao BETWEEN $3 AND $4
		ORDER BY data_realizacao DESC
	`
	rows, err := r.db.Query(query, tipoExame, laboratorio, dataInicio, dataFim)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var exames []*domain.Exame
	for rows.Next() {
		e := &domain.Exame{}
		var prescricaoID sql.NullInt64
		err := rows.Scan(
			&e.ID,
			&prescricaoID,
			&e.DataRealizacao,
			&e.Laboratorio,
			&e.TipoExame,
			&e.Status,
			&e.Resultado,
			&e.CreatedAt,
			&e.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}
		if prescricaoID.Valid {
			val := int(prescricaoID.Int64)
			e.PrescricaoID = &val
		}
		exames = append(exames, e)
	}
	return exames, rows.Err()
}

