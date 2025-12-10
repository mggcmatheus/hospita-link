import { useState, useEffect } from 'react'
import cliente from '../../../core/api/cliente'
import {
  Prescricao,
  Exame,
  Fatura,
  Auditoria,
} from '../types'

// Prescrições
export function usePrescricoes(limit = 50, offset = 0) {
  const [prescricoes, setPrescricoes] = useState<Prescricao[]>([])
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState<string | null>(null)

  const buscar = async () => {
    try {
      setLoading(true)
      const response = await cliente.get('/exames/prescricoes', {
        params: { limit, offset },
      })
      setPrescricoes(Array.isArray(response.data) ? response.data : [])
      setError(null)
    } catch (err: any) {
      setError(err.erro || 'Erro ao buscar prescrições')
      setPrescricoes([]) // Garantir que sempre seja um array
    } finally {
      setLoading(false)
    }
  }

  useEffect(() => {
    buscar()
  }, [limit, offset])

  return { prescricoes, loading, error, refetch: buscar }
}

export function useCriarPrescricao() {
  const [loading, setLoading] = useState(false)
  const [error, setError] = useState<string | null>(null)

  const criar = async (prescricao: Omit<Prescricao, 'id' | 'created_at' | 'updated_at'>) => {
    try {
      setLoading(true)
      setError(null)
      const response = await cliente.post('/exames/prescricoes', prescricao)
      return response.data
    } catch (err: any) {
      setError(err.erro || 'Erro ao criar prescrição')
      throw err
    } finally {
      setLoading(false)
    }
  }

  return { criar, loading, error }
}

// Exames
export function useExames(limit = 50, offset = 0) {
  const [exames, setExames] = useState<Exame[]>([])
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState<string | null>(null)

  useEffect(() => {
    const buscar = async () => {
      try {
        setLoading(true)
        const response = await cliente.get('/exames/exames', {
          params: { limit, offset },
        })
        setExames(Array.isArray(response.data) ? response.data : [])
        setError(null)
      } catch (err: any) {
        setError(err.erro || 'Erro ao buscar exames')
        setExames([]) // Garantir que sempre seja um array
      } finally {
        setLoading(false)
      }
    }
    buscar()
  }, [limit, offset])

  return { exames, loading, error }
}

export function useCriarExame() {
  const [loading, setLoading] = useState(false)
  const [error, setError] = useState<string | null>(null)

  const criar = async (exame: Omit<Exame, 'id' | 'created_at' | 'updated_at'>) => {
    try {
      setLoading(true)
      setError(null)
      const response = await cliente.post('/exames/exames', exame)
      return response.data
    } catch (err: any) {
      setError(err.erro || 'Erro ao criar exame')
      throw err
    } finally {
      setLoading(false)
    }
  }

  return { criar, loading, error }
}

// Faturas
export function useFaturas(limit = 50, offset = 0) {
  const [faturas, setFaturas] = useState<Fatura[]>([])
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState<string | null>(null)

  const buscar = async () => {
    try {
      setLoading(true)
      const response = await cliente.get('/exames/faturas', {
        params: { limit, offset },
      })
      setFaturas(Array.isArray(response.data) ? response.data : [])
      setError(null)
    } catch (err: any) {
      setError(err.erro || 'Erro ao buscar faturas')
      setFaturas([]) // Garantir que sempre seja um array
    } finally {
      setLoading(false)
    }
  }

  useEffect(() => {
    buscar()
  }, [limit, offset])

  return { faturas, loading, error, refetch: buscar }
}

export function useCriarFatura() {
  const [loading, setLoading] = useState(false)
  const [error, setError] = useState<string | null>(null)

  const criar = async (fatura: Omit<Fatura, 'id' | 'created_at' | 'updated_at'>) => {
    try {
      setLoading(true)
      setError(null)
      const response = await cliente.post('/exames/faturas', fatura)
      return response.data
    } catch (err: any) {
      setError(err.erro || 'Erro ao criar fatura')
      throw err
    } finally {
      setLoading(false)
    }
  }

  return { criar, loading, error }
}

// Auditoria
export function useAuditorias(limit = 50, offset = 0) {
  const [auditorias, setAuditorias] = useState<Auditoria[]>([])
  const [loading, setLoading] = useState(true)
  const [error, setError] = useState<string | null>(null)

  useEffect(() => {
    const buscar = async () => {
      try {
        setLoading(true)
        const response = await cliente.get('/exames/auditoria', {
          params: { limit, offset },
        })
        setAuditorias(Array.isArray(response.data) ? response.data : [])
        setError(null)
      } catch (err: any) {
        setError(err.erro || 'Erro ao buscar auditorias')
        setAuditorias([]) // Garantir que sempre seja um array
      } finally {
        setLoading(false)
      }
    }
    buscar()
  }, [limit, offset])

  return { auditorias, loading, error }
}

export function useReconciliarFatura() {
  const [loading, setLoading] = useState(false)
  const [error, setError] = useState<string | null>(null)

  const reconciliar = async (faturaId: number) => {
    try {
      setLoading(true)
      setError(null)
      const response = await cliente.post('/exames/auditoria/reconciliar', {
        fatura_id: faturaId,
      })
      return response.data
    } catch (err: any) {
      setError(err.erro || 'Erro ao reconciliar fatura')
      throw err
    } finally {
      setLoading(false)
    }
  }

  return { reconciliar, loading, error }
}

