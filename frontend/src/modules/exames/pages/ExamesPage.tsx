import { useState } from 'react'
import { useExames, useCriarExame } from '../hooks/useExames'
import './ExamesPage.css'

export default function ExamesPage() {
  const { exames, loading, error } = useExames()
  const { criar, loading: criando } = useCriarExame()
  const [mostrarForm, setMostrarForm] = useState(false)
  const [formData, setFormData] = useState({
    prescricao_id: '',
    laboratorio: '',
    tipo_exame: '',
    status: 'realizado' as const,
    resultado: '',
  })

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault()
    try {
      await criar({
        ...formData,
        prescricao_id: formData.prescricao_id ? parseInt(formData.prescricao_id) : undefined,
        data_realizacao: new Date().toISOString(),
      })
      setMostrarForm(false)
      setFormData({
        prescricao_id: '',
        laboratorio: '',
        tipo_exame: '',
        status: 'realizado',
        resultado: '',
      })
      alert('Exame registrado com sucesso!')
    } catch (err) {
      alert('Erro ao registrar exame')
    }
  }

  if (loading) {
    return <div className="page-loading">Carregando...</div>
  }

  return (
    <div className="page">
      <div className="page-header">
        <h1>Exames Realizados</h1>
        <button className="btn btn-primary" onClick={() => setMostrarForm(!mostrarForm)}>
          {mostrarForm ? 'Cancelar' : 'Registrar Exame'}
        </button>
      </div>

      {mostrarForm && (
        <form className="form-card" onSubmit={handleSubmit}>
          <h2>Registrar Exame</h2>
          <div className="form-grid">
            <div className="form-group">
              <label>ID Prescrição (opcional)</label>
              <input
                type="number"
                value={formData.prescricao_id}
                onChange={(e) => setFormData({ ...formData, prescricao_id: e.target.value })}
              />
            </div>
            <div className="form-group">
              <label>Laboratório</label>
              <input
                type="text"
                value={formData.laboratorio}
                onChange={(e) => setFormData({ ...formData, laboratorio: e.target.value })}
                required
              />
            </div>
            <div className="form-group">
              <label>Tipo de Exame</label>
              <input
                type="text"
                value={formData.tipo_exame}
                onChange={(e) => setFormData({ ...formData, tipo_exame: e.target.value })}
                required
              />
            </div>
            <div className="form-group">
              <label>Status</label>
              <select
                value={formData.status}
                onChange={(e) => setFormData({ ...formData, status: e.target.value as any })}
              >
                <option value="realizado">Realizado</option>
                <option value="pendente">Pendente</option>
                <option value="cancelado">Cancelado</option>
              </select>
            </div>
            <div className="form-group full-width">
              <label>Resultado (opcional)</label>
              <textarea
                value={formData.resultado}
                onChange={(e) => setFormData({ ...formData, resultado: e.target.value })}
                rows={3}
              />
            </div>
          </div>
          <button type="submit" className="btn btn-primary" disabled={criando}>
            {criando ? 'Registrando...' : 'Registrar Exame'}
          </button>
        </form>
      )}

      {error && <div className="error-message">{error}</div>}

      <div className="table-container">
        <table className="data-table">
          <thead>
            <tr>
              <th>ID</th>
              <th>Data Realização</th>
              <th>Laboratório</th>
              <th>Tipo de Exame</th>
              <th>Status</th>
              <th>Prescrição ID</th>
            </tr>
          </thead>
          <tbody>
            {exames.length === 0 ? (
              <tr>
                <td colSpan={6} className="empty-cell">
                  Nenhum exame encontrado
                </td>
              </tr>
            ) : (
              exames.map((e) => (
                <tr key={e.id}>
                  <td>{e.id}</td>
                  <td>{new Date(e.data_realizacao).toLocaleDateString('pt-BR')}</td>
                  <td>{e.laboratorio}</td>
                  <td>{e.tipo_exame}</td>
                  <td>
                    <span className={`badge badge-${e.status}`}>{e.status}</span>
                  </td>
                  <td>{e.prescricao_id || '-'}</td>
                </tr>
              ))
            )}
          </tbody>
        </table>
      </div>
    </div>
  )
}

