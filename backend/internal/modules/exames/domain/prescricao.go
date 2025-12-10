package domain

import "time"

type StatusPrescricao string

const (
	StatusSolicitado StatusPrescricao = "solicitado"
	StatusAutorizado StatusPrescricao = "autorizado"
	StatusRealizado  StatusPrescricao = "realizado"
	StatusCancelado  StatusPrescricao = "cancelado"
)

type Prescricao struct {
	ID              int             `json:"id"`
	DataPrescricao  time.Time       `json:"data_prescricao"`
	MedicoID        int             `json:"medico_id"`
	MedicoNome      string          `json:"medico_nome"`
	PacienteID      int             `json:"paciente_id"`
	PacienteNome    string          `json:"paciente_nome"`
	TipoExame       string          `json:"tipo_exame"`
	Status          StatusPrescricao `json:"status"`
	Observacoes     string          `json:"observacoes,omitempty"`
	CreatedAt       time.Time       `json:"created_at"`
	UpdatedAt       time.Time       `json:"updated_at"`
}

