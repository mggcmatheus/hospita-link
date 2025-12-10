export type StatusPrescricao = 'solicitado' | 'autorizado' | 'realizado' | 'cancelado'
export type StatusExame = 'realizado' | 'pendente' | 'cancelado'
export type StatusFatura = 'pendente' | 'processada' | 'auditada'
export type StatusAuditoria = 'processando' | 'concluida' | 'erro'
export type TipoDiscrepancia = 'exame_nao_encontrado' | 'exame_nao_faturado' | 'valor_divergente'
export type SeveridadeDiscrepancia = 'baixa' | 'media' | 'alta'

export interface Prescricao {
  id: number
  data_prescricao: string
  medico_id: number
  medico_nome: string
  paciente_id: number
  paciente_nome: string
  tipo_exame: string
  status: StatusPrescricao
  observacoes?: string
  created_at: string
  updated_at: string
}

export interface Exame {
  id: number
  prescricao_id?: number
  data_realizacao: string
  laboratorio: string
  tipo_exame: string
  status: StatusExame
  resultado?: string
  created_at: string
  updated_at: string
}

export interface ItemFatura {
  id: number
  fatura_id: number
  tipo_exame: string
  quantidade: number
  valor_unitario: number
  valor_total: number
  data_exame?: string
  created_at: string
}

export interface Fatura {
  id: number
  laboratorio: string
  mes_referencia: string
  data_recebimento: string
  valor_total: number
  status: StatusFatura
  itens?: ItemFatura[]
  created_at: string
  updated_at: string
}

export interface Discrepancia {
  id: number
  auditoria_id: number
  tipo: TipoDiscrepancia
  severidade: SeveridadeDiscrepancia
  detalhes: string
  item_fatura_id?: number
  exame_id?: number
  valor_divergencia?: number
  created_at: string
}

export interface Auditoria {
  id: number
  fatura_id: number
  data_auditoria: string
  status: StatusAuditoria
  total_itens_fatura: number
  total_exames_encontrados: number
  total_discrepancias: number
  valor_total_faturado: number
  valor_total_validado: number
  discrepancias?: Discrepancia[]
  created_at: string
}

