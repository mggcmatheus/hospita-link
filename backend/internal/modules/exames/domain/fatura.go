package domain

import "time"

type StatusFatura string

const (
	StatusFaturaPendente   StatusFatura = "pendente"
	StatusFaturaProcessada StatusFatura = "processada"
	StatusFaturaAuditada   StatusFatura = "auditada"
)

type Fatura struct {
	ID              int          `json:"id"`
	Laboratorio     string       `json:"laboratorio"`
	MesReferencia   string       `json:"mes_referencia"` // formato: YYYY-MM
	DataRecebimento time.Time    `json:"data_recebimento"`
	ValorTotal      float64      `json:"valor_total"`
	Status          StatusFatura `json:"status"`
	Itens           []ItemFatura `json:"itens,omitempty"`
	CreatedAt       time.Time    `json:"created_at"`
	UpdatedAt       time.Time    `json:"updated_at"`
}

type ItemFatura struct {
	ID            int       `json:"id"`
	FaturaID      int       `json:"fatura_id"`
	TipoExame     string    `json:"tipo_exame"`
	Quantidade    int       `json:"quantidade"`
	ValorUnitario float64   `json:"valor_unitario"`
	ValorTotal    float64   `json:"valor_total"`
	DataExame     *time.Time `json:"data_exame,omitempty"`
	CreatedAt     time.Time `json:"created_at"`
}

