package repository

import (
	"database/sql"
	"hospita-link/backend/internal/modules/exames/domain"
)

type AuditoriaRepository struct {
	db *sql.DB
}

func NovoAuditoriaRepository(db *sql.DB) *AuditoriaRepository {
	return &AuditoriaRepository{db: db}
}

func (r *AuditoriaRepository) Criar(a *domain.Auditoria) error {
	tx, err := r.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	query := `
		INSERT INTO auditorias (fatura_id, data_auditoria, status, total_itens_fatura, total_exames_encontrados, total_discrepancias, valor_total_faturado, valor_total_validado)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		RETURNING id, created_at
	`
	err = tx.QueryRow(
		query,
		a.FaturaID,
		a.DataAuditoria,
		a.Status,
		a.TotalItensFatura,
		a.TotalExamesEncontrados,
		a.TotalDiscrepancias,
		a.ValorTotalFaturado,
		a.ValorTotalValidado,
	).Scan(&a.ID, &a.CreatedAt)
	if err != nil {
		return err
	}

	// Inserir discrepâncias
	for i := range a.Discrepancias {
		disc := &a.Discrepancias[i]
		discQuery := `
			INSERT INTO discrepancias (auditoria_id, tipo, severidade, detalhes, item_fatura_id, exame_id, valor_divergencia)
			VALUES ($1, $2, $3, $4, $5, $6, $7)
			RETURNING id, created_at
		`
		err = tx.QueryRow(
			discQuery,
			a.ID,
			disc.Tipo,
			disc.Severidade,
			disc.Detalhes,
			disc.ItemFaturaID,
			disc.ExameID,
			disc.ValorDivergencia,
		).Scan(&disc.ID, &disc.CreatedAt)
		if err != nil {
			return err
		}
		disc.AuditoriaID = a.ID
	}

	return tx.Commit()
}

func (r *AuditoriaRepository) BuscarPorID(id int) (*domain.Auditoria, error) {
	a := &domain.Auditoria{}
	query := `
		SELECT id, fatura_id, data_auditoria, status, total_itens_fatura, total_exames_encontrados, total_discrepancias, valor_total_faturado, valor_total_validado, created_at
		FROM auditorias
		WHERE id = $1
	`
	err := r.db.QueryRow(query, id).Scan(
		&a.ID,
		&a.FaturaID,
		&a.DataAuditoria,
		&a.Status,
		&a.TotalItensFatura,
		&a.TotalExamesEncontrados,
		&a.TotalDiscrepancias,
		&a.ValorTotalFaturado,
		&a.ValorTotalValidado,
		&a.CreatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	// Buscar discrepâncias
	discrepancias, err := r.buscarDiscrepanciasPorAuditoriaID(id)
	if err != nil {
		return nil, err
	}
	a.Discrepancias = discrepancias

	return a, nil
}

func (r *AuditoriaRepository) BuscarPorFaturaID(faturaID int) (*domain.Auditoria, error) {
	a := &domain.Auditoria{}
	query := `
		SELECT id, fatura_id, data_auditoria, status, total_itens_fatura, total_exames_encontrados, total_discrepancias, valor_total_faturado, valor_total_validado, created_at
		FROM auditorias
		WHERE fatura_id = $1
		ORDER BY created_at DESC
		LIMIT 1
	`
	err := r.db.QueryRow(query, faturaID).Scan(
		&a.ID,
		&a.FaturaID,
		&a.DataAuditoria,
		&a.Status,
		&a.TotalItensFatura,
		&a.TotalExamesEncontrados,
		&a.TotalDiscrepancias,
		&a.ValorTotalFaturado,
		&a.ValorTotalValidado,
		&a.CreatedAt,
	)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	// Buscar discrepâncias
	discrepancias, err := r.buscarDiscrepanciasPorAuditoriaID(a.ID)
	if err != nil {
		return nil, err
	}
	a.Discrepancias = discrepancias

	return a, nil
}

func (r *AuditoriaRepository) Listar(limit, offset int) ([]*domain.Auditoria, error) {
	query := `
		SELECT id, fatura_id, data_auditoria, status, total_itens_fatura, total_exames_encontrados, total_discrepancias, valor_total_faturado, valor_total_validado, created_at
		FROM auditorias
		ORDER BY data_auditoria DESC
		LIMIT $1 OFFSET $2
	`
	rows, err := r.db.Query(query, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var auditorias []*domain.Auditoria
	for rows.Next() {
		a := &domain.Auditoria{}
		err := rows.Scan(
			&a.ID,
			&a.FaturaID,
			&a.DataAuditoria,
			&a.Status,
			&a.TotalItensFatura,
			&a.TotalExamesEncontrados,
			&a.TotalDiscrepancias,
			&a.ValorTotalFaturado,
			&a.ValorTotalValidado,
			&a.CreatedAt,
		)
		if err != nil {
			return nil, err
		}
		auditorias = append(auditorias, a)
	}
	return auditorias, rows.Err()
}

func (r *AuditoriaRepository) buscarDiscrepanciasPorAuditoriaID(auditoriaID int) ([]domain.Discrepancia, error) {
	query := `
		SELECT id, auditoria_id, tipo, severidade, detalhes, item_fatura_id, exame_id, valor_divergencia, created_at
		FROM discrepancias
		WHERE auditoria_id = $1
		ORDER BY created_at
	`
	rows, err := r.db.Query(query, auditoriaID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var discrepancias []domain.Discrepancia
	for rows.Next() {
		disc := domain.Discrepancia{}
		var itemFaturaID, exameID sql.NullInt64
		var valorDivergencia sql.NullFloat64
		err := rows.Scan(
			&disc.ID,
			&disc.AuditoriaID,
			&disc.Tipo,
			&disc.Severidade,
			&disc.Detalhes,
			&itemFaturaID,
			&exameID,
			&valorDivergencia,
			&disc.CreatedAt,
		)
		if err != nil {
			return nil, err
		}
		if itemFaturaID.Valid {
			val := int(itemFaturaID.Int64)
			disc.ItemFaturaID = &val
		}
		if exameID.Valid {
			val := int(exameID.Int64)
			disc.ExameID = &val
		}
		if valorDivergencia.Valid {
			val := valorDivergencia.Float64
			disc.ValorDivergencia = &val
		}
		discrepancias = append(discrepancias, disc)
	}
	return discrepancias, rows.Err()
}

