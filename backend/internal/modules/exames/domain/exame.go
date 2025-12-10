package domain

import "time"

type StatusExame string

const (
	StatusExameRealizado StatusExame = "realizado"
	StatusExamePendente  StatusExame = "pendente"
	StatusExameCancelado StatusExame = "cancelado"
)

type Exame struct {
	ID              int         `json:"id"`
	PrescricaoID    *int        `json:"prescricao_id,omitempty"`
	DataRealizacao  time.Time   `json:"data_realizacao"`
	Laboratorio     string      `json:"laboratorio"`
	TipoExame       string      `json:"tipo_exame"`
	Status          StatusExame `json:"status"`
	Resultado       string      `json:"resultado,omitempty"`
	CreatedAt       time.Time   `json:"created_at"`
	UpdatedAt       time.Time   `json:"updated_at"`
}

