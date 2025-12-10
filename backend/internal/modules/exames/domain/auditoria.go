package domain

import "time"

type StatusAuditoria string

const (
	StatusAuditoriaProcessando StatusAuditoria = "processando"
	StatusAuditoriaConcluida   StatusAuditoria = "concluida"
	StatusAuditoriaErro        StatusAuditoria = "erro"
)

type TipoDiscrepancia string

const (
	TipoExameNaoEncontrado TipoDiscrepancia = "exame_nao_encontrado"
	TipoExameNaoFaturado   TipoDiscrepancia = "exame_nao_faturado"
	TipoValorDivergente    TipoDiscrepancia = "valor_divergente"
)

type SeveridadeDiscrepancia string

const (
	SeveridadeBaixa   SeveridadeDiscrepancia = "baixa"
	SeveridadeMedia   SeveridadeDiscrepancia = "media"
	SeveridadeAlta    SeveridadeDiscrepancia = "alta"
)

type Auditoria struct {
	ID                    int                `json:"id"`
	FaturaID              int                `json:"fatura_id"`
	DataAuditoria         time.Time          `json:"data_auditoria"`
	Status                StatusAuditoria    `json:"status"`
	TotalItensFatura      int                `json:"total_itens_fatura"`
	TotalExamesEncontrados int                `json:"total_exames_encontrados"`
	TotalDiscrepancias    int                `json:"total_discrepancias"`
	ValorTotalFaturado    float64            `json:"valor_total_faturado"`
	ValorTotalValidado    float64            `json:"valor_total_validado"`
	Discrepancias         []Discrepancia     `json:"discrepancias,omitempty"`
	CreatedAt             time.Time          `json:"created_at"`
}

type Discrepancia struct {
	ID              int                   `json:"id"`
	AuditoriaID     int                   `json:"auditoria_id"`
	Tipo            TipoDiscrepancia      `json:"tipo"`
	Severidade      SeveridadeDiscrepancia `json:"severidade"`
	Detalhes        string                `json:"detalhes"`
	ItemFaturaID    *int                  `json:"item_fatura_id,omitempty"`
	ExameID         *int                  `json:"exame_id,omitempty"`
	ValorDivergencia *float64             `json:"valor_divergencia,omitempty"`
	CreatedAt       time.Time             `json:"created_at"`
}

