import { useState } from 'react'
import { useAuditorias, useReconciliarFatura, useFaturas } from '../hooks/useExames'
import './AuditoriaPage.css'

export default function AuditoriaPage() {
  const { auditorias, loading, error } = useAuditorias()
  const { faturas } = useFaturas()
  const { reconciliar, loading: reconciliando } = useReconciliarFatura()
  const [faturaId, setFaturaId] = useState('')

  const handleReconciliar = async (e: React.FormEvent) => {
    e.preventDefault()
    if (!faturaId) {
      alert('Selecione uma fatura')
      return
    }

    try {
      await reconciliar(parseInt(faturaId))
      alert('Reconciliação iniciada com sucesso!')
      setFaturaId('')
    } catch (err) {
      alert('Erro ao reconciliar fatura')
    }
  }

  if (loading) {
    return <div className="page-loading">Carregando...</div>
  }

  return (
    <div className="page">
      <div className="page-header">
        <h1>Auditoria de Exames</h1>
      </div>

      <div className="form-card">
        <h2>Reconciliar Fatura</h2>
        <form onSubmit={handleReconciliar} className="reconciliar-form">
          <div className="form-group">
            <label>Selecione uma Fatura</label>
            <select
              value={faturaId}
              onChange={(e) => setFaturaId(e.target.value)}
              required
            >
              <option value="">Selecione...</option>
              {faturas.map((f) => (
                <option key={f.id} value={f.id}>
                  Fatura #{f.id} - {f.laboratorio} - {f.mes_referencia} - R${' '}
                  {f.valor_total.toFixed(2)}
                </option>
              ))}
            </select>
          </div>
          <button type="submit" className="btn btn-primary" disabled={reconciliando}>
            {reconciliando ? 'Reconciliando...' : 'Iniciar Reconciliação'}
          </button>
        </form>
      </div>

      {error && <div className="error-message">{error}</div>}

      <div className="auditorias-list">
        <h2>Histórico de Auditorias</h2>
        {auditorias.length === 0 ? (
          <div className="empty-state">Nenhuma auditoria encontrada</div>
        ) : (
          auditorias.map((a) => (
            <div key={a.id} className="auditoria-card">
              <div className="auditoria-header">
                <div>
                  <h3>Auditoria #{a.id}</h3>
                  <p className="auditoria-meta">
                    Fatura #{a.fatura_id} |{' '}
                    {new Date(a.data_auditoria).toLocaleDateString('pt-BR')}
                  </p>
                </div>
                <span className={`badge badge-${a.status}`}>{a.status}</span>
              </div>

              <div className="auditoria-stats">
                <div className="stat-item">
                  <span className="stat-label">Itens Faturados:</span>
                  <span className="stat-value">{a.total_itens_fatura}</span>
                </div>
                <div className="stat-item">
                  <span className="stat-label">Exames Encontrados:</span>
                  <span className="stat-value">{a.total_exames_encontrados}</span>
                </div>
                <div className="stat-item">
                  <span className="stat-label">Discrepâncias:</span>
                  <span className="stat-value stat-value-error">{a.total_discrepancias}</span>
                </div>
                <div className="stat-item">
                  <span className="stat-label">Valor Faturado:</span>
                  <span className="stat-value">R$ {a.valor_total_faturado.toFixed(2)}</span>
                </div>
                <div className="stat-item">
                  <span className="stat-label">Valor Validado:</span>
                  <span className="stat-value">R$ {a.valor_total_validado.toFixed(2)}</span>
                </div>
              </div>

              {a.discrepancias && a.discrepancias.length > 0 && (
                <div className="discrepancias-section">
                  <h4>Discrepâncias Encontradas</h4>
                  <div className="discrepancias-list">
                    {a.discrepancias.map((d) => (
                      <div
                        key={d.id}
                        className={`discrepancia-item discrepancia-${d.severidade}`}
                      >
                        <div className="discrepancia-header">
                          <span className={`badge badge-${d.severidade}`}>{d.severidade}</span>
                          <span className="badge badge-tipo">{d.tipo}</span>
                        </div>
                        <p className="discrepancia-detalhes">{d.detalhes}</p>
                        {d.valor_divergencia && (
                          <p className="discrepancia-valor">
                            Divergência: R$ {d.valor_divergencia.toFixed(2)}
                          </p>
                        )}
                      </div>
                    ))}
                  </div>
                </div>
              )}
            </div>
          ))
        )}
      </div>
    </div>
  )
}

