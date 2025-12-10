import { useState } from 'react'
import { usePrescricoes, useCriarPrescricao } from '../hooks/useExames'
import './PrescricoesPage.css'

export default function PrescricoesPage() {
  const { prescricoes, loading, error } = usePrescricoes()
  const { criar, loading: criando } = useCriarPrescricao()
  const [mostrarForm, setMostrarForm] = useState(false)
  const [formData, setFormData] = useState({
    medico_id: '',
    medico_nome: '',
    paciente_id: '',
    paciente_nome: '',
    tipo_exame: '',
    status: 'solicitado' as const,
    observacoes: '',
  })

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault()
    try {
      await criar({
        ...formData,
        medico_id: parseInt(formData.medico_id),
        paciente_id: parseInt(formData.paciente_id),
        data_prescricao: new Date().toISOString(),
      })
      setMostrarForm(false)
      setFormData({
        medico_id: '',
        medico_nome: '',
        paciente_id: '',
        paciente_nome: '',
        tipo_exame: '',
        status: 'solicitado',
        observacoes: '',
      })
      alert('Prescrição criada com sucesso!')
    } catch (err) {
      alert('Erro ao criar prescrição')
    }
  }

  if (loading) {
    return <div className="page-loading">Carregando...</div>
  }

  return (
    <div className="page">
      <div className="page-header">
        <h1>Prescrições</h1>
        <button className="btn btn-primary" onClick={() => setMostrarForm(!mostrarForm)}>
          {mostrarForm ? 'Cancelar' : 'Nova Prescrição'}
        </button>
      </div>

      {mostrarForm && (
        <form className="form-card" onSubmit={handleSubmit}>
          <h2>Nova Prescrição</h2>
          <div className="form-grid">
            <div className="form-group">
              <label>ID Médico</label>
              <input
                type="number"
                value={formData.medico_id}
                onChange={(e) => setFormData({ ...formData, medico_id: e.target.value })}
                required
              />
            </div>
            <div className="form-group">
              <label>Nome do Médico</label>
              <input
                type="text"
                value={formData.medico_nome}
                onChange={(e) => setFormData({ ...formData, medico_nome: e.target.value })}
                required
              />
            </div>
            <div className="form-group">
              <label>ID Paciente</label>
              <input
                type="number"
                value={formData.paciente_id}
                onChange={(e) => setFormData({ ...formData, paciente_id: e.target.value })}
                required
              />
            </div>
            <div className="form-group">
              <label>Nome do Paciente</label>
              <input
                type="text"
                value={formData.paciente_nome}
                onChange={(e) => setFormData({ ...formData, paciente_nome: e.target.value })}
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
                <option value="solicitado">Solicitado</option>
                <option value="autorizado">Autorizado</option>
                <option value="realizado">Realizado</option>
                <option value="cancelado">Cancelado</option>
              </select>
            </div>
            <div className="form-group full-width">
              <label>Observações</label>
              <textarea
                value={formData.observacoes}
                onChange={(e) => setFormData({ ...formData, observacoes: e.target.value })}
                rows={3}
              />
            </div>
          </div>
          <button type="submit" className="btn btn-primary" disabled={criando}>
            {criando ? 'Criando...' : 'Criar Prescrição'}
          </button>
        </form>
      )}

      {error && <div className="error-message">{error}</div>}

      <div className="table-container">
        <table className="data-table">
          <thead>
            <tr>
              <th>ID</th>
              <th>Data</th>
              <th>Paciente</th>
              <th>Médico</th>
              <th>Tipo de Exame</th>
              <th>Status</th>
            </tr>
          </thead>
          <tbody>
            {prescricoes.length === 0 ? (
              <tr>
                <td colSpan={6} className="empty-cell">
                  Nenhuma prescrição encontrada
                </td>
              </tr>
            ) : (
              prescricoes.map((p) => (
                <tr key={p.id}>
                  <td>{p.id}</td>
                  <td>{new Date(p.data_prescricao).toLocaleDateString('pt-BR')}</td>
                  <td>{p.paciente_nome}</td>
                  <td>{p.medico_nome}</td>
                  <td>{p.tipo_exame}</td>
                  <td>
                    <span className={`badge badge-${p.status}`}>{p.status}</span>
                  </td>
                </tr>
              ))
            )}
          </tbody>
        </table>
      </div>
    </div>
  )
}

