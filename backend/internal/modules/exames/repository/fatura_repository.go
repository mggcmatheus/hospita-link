package repository

import (
	"database/sql"
	"hospita-link/backend/internal/modules/exames/domain"
)

type FaturaRepository struct {
	db *sql.DB
}

func NovoFaturaRepository(db *sql.DB) *FaturaRepository {
	return &FaturaRepository{db: db}
}

func (r *FaturaRepository) Criar(f *domain.Fatura) error {
	tx, err := r.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	query := `
		INSERT INTO faturas (laboratorio, mes_referencia, data_recebimento, valor_total, status)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id, created_at, updated_at
	`
	err = tx.QueryRow(
		query,
		f.Laboratorio,
		f.MesReferencia,
		f.DataRecebimento,
		f.ValorTotal,
		f.Status,
	).Scan(&f.ID, &f.CreatedAt, &f.UpdatedAt)
	if err != nil {
		return err
	}

	// Inserir itens da fatura
	for i := range f.Itens {
		item := &f.Itens[i]
		itemQuery := `
			INSERT INTO itens_fatura (fatura_id, tipo_exame, quantidade, valor_unitario, valor_total, data_exame)
			VALUES ($1, $2, $3, $4, $5, $6)
			RETURNING id, created_at
		`
		err = tx.QueryRow(
			itemQuery,
			f.ID,
			item.TipoExame,
			item.Quantidade,
			item.ValorUnitario,
			item.ValorTotal,
			item.DataExame,
		).Scan(&item.ID, &item.CreatedAt)
		if err != nil {
			return err
		}
		item.FaturaID = f.ID
	}

	return tx.Commit()
}

func (r *FaturaRepository) BuscarPorID(id int) (*domain.Fatura, error) {
	f := &domain.Fatura{}
	query := `
		SELECT id, laboratorio, mes_referencia, data_recebimento, valor_total, status, created_at, updated_at
		FROM faturas
		WHERE id = $1
	`
	err := r.db.QueryRow(query, id).Scan(
		&f.ID,
		&f.Laboratorio,
		&f.MesReferencia,
		&f.DataRecebimento,
		&f.ValorTotal,
		&f.Status,
		&f.CreatedAt,
		&f.UpdatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	// Buscar itens da fatura
	itens, err := r.buscarItensPorFaturaID(id)
	if err != nil {
		return nil, err
	}
	f.Itens = itens

	return f, nil
}

func (r *FaturaRepository) Listar(limit, offset int) ([]*domain.Fatura, error) {
	query := `
		SELECT id, laboratorio, mes_referencia, data_recebimento, valor_total, status, created_at, updated_at
		FROM faturas
		ORDER BY data_recebimento DESC
		LIMIT $1 OFFSET $2
	`
	rows, err := r.db.Query(query, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var faturas []*domain.Fatura
	for rows.Next() {
		f := &domain.Fatura{}
		err := rows.Scan(
			&f.ID,
			&f.Laboratorio,
			&f.MesReferencia,
			&f.DataRecebimento,
			&f.ValorTotal,
			&f.Status,
			&f.CreatedAt,
			&f.UpdatedAt,
		)
		if err != nil {
			return nil, err
		}
		faturas = append(faturas, f)
	}
	return faturas, rows.Err()
}

func (r *FaturaRepository) buscarItensPorFaturaID(faturaID int) ([]domain.ItemFatura, error) {
	query := `
		SELECT id, fatura_id, tipo_exame, quantidade, valor_unitario, valor_total, data_exame, created_at
		FROM itens_fatura
		WHERE fatura_id = $1
		ORDER BY created_at
	`
	rows, err := r.db.Query(query, faturaID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var itens []domain.ItemFatura
	for rows.Next() {
		item := domain.ItemFatura{}
		var dataExame sql.NullTime
		err := rows.Scan(
			&item.ID,
			&item.FaturaID,
			&item.TipoExame,
			&item.Quantidade,
			&item.ValorUnitario,
			&item.ValorTotal,
			&dataExame,
			&item.CreatedAt,
		)
		if err != nil {
			return nil, err
		}
		if dataExame.Valid {
			item.DataExame = &dataExame.Time
		}
		itens = append(itens, item)
	}
	return itens, rows.Err()
}

func (r *FaturaRepository) AtualizarStatus(id int, status domain.StatusFatura) error {
	query := `
		UPDATE faturas
		SET status = $2, updated_at = NOW()
		WHERE id = $1
	`
	_, err := r.db.Exec(query, id, status)
	return err
}
