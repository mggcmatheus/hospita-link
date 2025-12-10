import { useState } from 'react'
import { useFaturas, useCriarFatura } from '../hooks/useExames'
import { ItemFatura } from '../types'
import ImportadorFatura from '../components/ImportadorFatura'
import './FaturasPage.css'

export default function FaturasPage() {
  const { faturas, loading, error, refetch } = useFaturas()
  const { criar, loading: criando } = useCriarFatura()
  const [mostrarForm, setMostrarForm] = useState(false)
  const [formData, setFormData] = useState({
    laboratorio: '',
    mes_referencia: '',
    itens: [] as Omit<ItemFatura, 'id' | 'fatura_id' | 'created_at'>[],
  })
  const [novoItem, setNovoItem] = useState({
    tipo_exame: '',
    quantidade: '1',
    valor_unitario: '0',
    data_exame: '',
  })

  const adicionarItem = () => {
    if (!novoItem.tipo_exame || !novoItem.quantidade || !novoItem.valor_unitario) {
      alert('Preencha todos os campos do item')
      return
    }

    const item: Omit<ItemFatura, 'id' | 'fatura_id' | 'created_at'> = {
      tipo_exame: novoItem.tipo_exame,
      quantidade: parseInt(novoItem.quantidade),
      valor_unitario: parseFloat(novoItem.valor_unitario),
      valor_total: parseFloat(novoItem.valor_unitario) * parseInt(novoItem.quantidade),
      data_exame: novoItem.data_exame || undefined,
    }

    setFormData({
      ...formData,
      itens: [...formData.itens, item],
    })

    setNovoItem({
      tipo_exame: '',
      quantidade: '1',
      valor_unitario: '0',
      data_exame: '',
    })
  }

  const removerItem = (index: number) => {
    setFormData({
      ...formData,
      itens: formData.itens.filter((_, i) => i !== index),
    })
  }

  const handleSubmit = async (e: React.FormEvent) => {
    e.preventDefault()
    if (formData.itens.length === 0) {
      alert('Adicione pelo menos um item à fatura')
      return
    }

    try {
      const valorTotal = formData.itens.reduce((sum, item) => sum + item.valor_total, 0)
      await criar({
        laboratorio: formData.laboratorio,
        mes_referencia: formData.mes_referencia,
        data_recebimento: new Date().toISOString(),
        valor_total: valorTotal,
        status: 'pendente',
        itens: formData.itens,
      })
      setMostrarForm(false)
      setFormData({
        laboratorio: '',
        mes_referencia: '',
        itens: [],
      })
      alert('Fatura criada com sucesso!')
    } catch (err) {
      alert('Erro ao criar fatura')
    }
  }

  if (loading) {
    return <div className="page-loading">Carregando...</div>
  }

  return (
    <div className="page">
      <div className="page-header">
        <h1>Faturas</h1>
        <button className="btn btn-primary" onClick={() => setMostrarForm(!mostrarForm)}>
          {mostrarForm ? 'Cancelar' : 'Nova Fatura'}
        </button>
      </div>

      <ImportadorFatura onImportado={refetch} />

      {mostrarForm && (
        <form className="form-card" onSubmit={handleSubmit}>
          <h2>Nova Fatura</h2>
          <div className="form-grid">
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
              <label>Mês de Referência (YYYY-MM)</label>
              <input
                type="text"
                value={formData.mes_referencia}
                onChange={(e) => setFormData({ ...formData, mes_referencia: e.target.value })}
                placeholder="2024-01"
                required
              />
            </div>
          </div>

          <div className="itens-section">
            <h3>Itens da Fatura</h3>
            <div className="form-grid">
              <div className="form-group">
                <label>Tipo de Exame</label>
                <input
                  type="text"
                  value={novoItem.tipo_exame}
                  onChange={(e) => setNovoItem({ ...novoItem, tipo_exame: e.target.value })}
                />
              </div>
              <div className="form-group">
                <label>Quantidade</label>
                <input
                  type="number"
                  value={novoItem.quantidade}
                  onChange={(e) => setNovoItem({ ...novoItem, quantidade: e.target.value })}
                  min="1"
                />
              </div>
              <div className="form-group">
                <label>Valor Unitário</label>
                <input
                  type="number"
                  step="0.01"
                  value={novoItem.valor_unitario}
                  onChange={(e) => setNovoItem({ ...novoItem, valor_unitario: e.target.value })}
                  min="0"
                />
              </div>
              <div className="form-group">
                <label>Data do Exame (opcional)</label>
                <input
                  type="date"
                  value={novoItem.data_exame}
                  onChange={(e) => setNovoItem({ ...novoItem, data_exame: e.target.value })}
                />
              </div>
            </div>
            <button type="button" className="btn btn-secondary" onClick={adicionarItem}>
              Adicionar Item
            </button>

            {formData.itens.length > 0 && (
              <div className="itens-list">
                <table className="data-table">
                  <thead>
                    <tr>
                      <th>Tipo de Exame</th>
                      <th>Quantidade</th>
                      <th>Valor Unitário</th>
                      <th>Valor Total</th>
                      <th>Ações</th>
                    </tr>
                  </thead>
                  <tbody>
                    {formData.itens.map((item, index) => (
                      <tr key={index}>
                        <td>{item.tipo_exame}</td>
                        <td>{item.quantidade}</td>
                        <td>R$ {item.valor_unitario.toFixed(2)}</td>
                        <td>R$ {item.valor_total.toFixed(2)}</td>
                        <td>
                          <button
                            type="button"
                            className="btn btn-danger"
                            onClick={() => removerItem(index)}
                          >
                            Remover
                          </button>
                        </td>
                      </tr>
                    ))}
                  </tbody>
                </table>
                <div className="total-section">
                  <strong>
                    Total: R${' '}
                    {formData.itens
                      .reduce((sum, item) => sum + item.valor_total, 0)
                      .toFixed(2)}
                  </strong>
                </div>
              </div>
            )}
          </div>

          <button type="submit" className="btn btn-primary" disabled={criando || formData.itens.length === 0}>
            {criando ? 'Criando...' : 'Criar Fatura'}
          </button>
        </form>
      )}

      {error && <div className="error-message">{error}</div>}

      <div className="table-container">
        <table className="data-table">
          <thead>
            <tr>
              <th>ID</th>
              <th>Laboratório</th>
              <th>Mês Referência</th>
              <th>Data Recebimento</th>
              <th>Valor Total</th>
              <th>Status</th>
            </tr>
          </thead>
          <tbody>
            {faturas.length === 0 ? (
              <tr>
                <td colSpan={6} className="empty-cell">
                  Nenhuma fatura encontrada
                </td>
              </tr>
            ) : (
              faturas.map((f) => (
                <tr key={f.id}>
                  <td>{f.id}</td>
                  <td>{f.laboratorio}</td>
                  <td>{f.mes_referencia}</td>
                  <td>{new Date(f.data_recebimento).toLocaleDateString('pt-BR')}</td>
                  <td>R$ {f.valor_total.toFixed(2)}</td>
                  <td>
                    <span className={`badge badge-${f.status}`}>{f.status}</span>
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

