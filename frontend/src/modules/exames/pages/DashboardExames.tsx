import { usePrescricoes, useExames, useFaturas, useAuditorias } from '../hooks/useExames'
import './DashboardExames.css'

export default function DashboardExames() {
  const { prescricoes, loading: loadingPrescricoes } = usePrescricoes(5, 0)
  const { exames, loading: loadingExames } = useExames(5, 0)
  const { faturas, loading: loadingFaturas } = useFaturas(5, 0)
  const { auditorias, loading: loadingAuditorias } = useAuditorias(5, 0)

  const loading = loadingPrescricoes || loadingExames || loadingFaturas || loadingAuditorias

  // Garantir que sempre sejam arrays (defesa contra null/undefined)
  const prescricoesSafe = Array.isArray(prescricoes) ? prescricoes : []
  const examesSafe = Array.isArray(exames) ? exames : []
  const faturasSafe = Array.isArray(faturas) ? faturas : []
  const auditoriasSafe = Array.isArray(auditorias) ? auditorias : []

  if (loading) {
    return <div className="dashboard-loading">Carregando...</div>
  }

  return (
    <div className="dashboard">
      <h1>Dashboard - Módulo de Exames</h1>

      <div className="stats-grid">
        <div className="stat-card">
          <h3>Prescrições</h3>
          <p className="stat-number">{prescricoesSafe.length}</p>
          <p className="stat-label">Últimas 5</p>
        </div>
        <div className="stat-card">
          <h3>Exames Realizados</h3>
          <p className="stat-number">{examesSafe.length}</p>
          <p className="stat-label">Últimos 5</p>
        </div>
        <div className="stat-card">
          <h3>Faturas</h3>
          <p className="stat-number">{faturasSafe.length}</p>
          <p className="stat-label">Últimas 5</p>
        </div>
        <div className="stat-card">
          <h3>Auditorias</h3>
          <p className="stat-number">{auditoriasSafe.length}</p>
          <p className="stat-label">Últimas 5</p>
        </div>
      </div>

      <div className="dashboard-sections">
        <section className="dashboard-section">
          <h2>Últimas Prescrições</h2>
          {prescricoesSafe.length === 0 ? (
            <p className="empty-state">Nenhuma prescrição encontrada</p>
          ) : (
            <ul className="list">
              {prescricoesSafe.map((p) => (
                <li key={p.id} className="list-item">
                  <div>
                    <strong>{p.tipo_exame}</strong>
                    <span className={`badge badge-${p.status}`}>{p.status}</span>
                  </div>
                  <div className="list-item-meta">
                    Paciente: {p.paciente_nome} | Médico: {p.medico_nome}
                  </div>
                </li>
              ))}
            </ul>
          )}
        </section>

        <section className="dashboard-section">
          <h2>Últimos Exames</h2>
          {examesSafe.length === 0 ? (
            <p className="empty-state">Nenhum exame encontrado</p>
          ) : (
            <ul className="list">
              {examesSafe.map((e) => (
                <li key={e.id} className="list-item">
                  <div>
                    <strong>{e.tipo_exame}</strong>
                    <span className={`badge badge-${e.status}`}>{e.status}</span>
                  </div>
                  <div className="list-item-meta">
                    Laboratório: {e.laboratorio} | {new Date(e.data_realizacao).toLocaleDateString('pt-BR')}
                  </div>
                </li>
              ))}
            </ul>
          )}
        </section>
      </div>
    </div>
  )
}

