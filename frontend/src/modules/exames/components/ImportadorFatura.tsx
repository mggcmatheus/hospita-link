import { useState, useRef, DragEvent } from 'react'
import cliente from '../../../core/api/cliente'
import './ImportadorFatura.css'

interface ImportadorFaturaProps {
  onImportado?: () => void
}

export default function ImportadorFatura({ onImportado }: ImportadorFaturaProps) {
  const [arrastando, setArrastando] = useState(false)
  const [importando, setImportando] = useState(false)
  const [erro, setErro] = useState<string | null>(null)
  const [sucesso, setSucesso] = useState(false)
  const [laboratorio, setLaboratorio] = useState('')
  const [mesReferencia, setMesReferencia] = useState('')
  const fileInputRef = useRef<HTMLInputElement>(null)

  const handleDragEnter = (e: DragEvent) => {
    e.preventDefault()
    e.stopPropagation()
    setArrastando(true)
  }

  const handleDragLeave = (e: DragEvent) => {
    e.preventDefault()
    e.stopPropagation()
    setArrastando(false)
  }

  const handleDragOver = (e: DragEvent) => {
    e.preventDefault()
    e.stopPropagation()
  }

  const handleDrop = (e: DragEvent) => {
    e.preventDefault()
    e.stopPropagation()
    setArrastando(false)

    const arquivos = e.dataTransfer.files
    if (arquivos.length > 0) {
      processarArquivo(arquivos[0])
    }
  }

  const handleFileSelect = (e: React.ChangeEvent<HTMLInputElement>) => {
    const arquivos = e.target.files
    if (arquivos && arquivos.length > 0) {
      processarArquivo(arquivos[0])
    }
  }

  const processarArquivo = async (arquivo: File) => {
    if (!laboratorio || !mesReferencia) {
      setErro('Preencha o laboratório e mês de referência antes de importar')
      return
    }

    // Validar extensão
    const extensao = arquivo.name.split('.').pop()?.toLowerCase()
    if (extensao !== 'csv' && extensao !== 'xlsx' && extensao !== 'xls') {
      setErro('Formato de arquivo não suportado. Use CSV ou Excel (.xlsx, .xls)')
      return
    }

    setImportando(true)
    setErro(null)
    setSucesso(false)

    try {
      const formData = new FormData()
      formData.append('arquivo', arquivo)
      formData.append('laboratorio', laboratorio)
      formData.append('mes_referencia', mesReferencia)

      const response = await cliente.post('/exames/faturas/importar', formData, {
        headers: {
          'Content-Type': 'multipart/form-data',
        },
      })

      setSucesso(true)
      setLaboratorio('')
      setMesReferencia('')
      if (fileInputRef.current) {
        fileInputRef.current.value = ''
      }

      if (onImportado) {
        onImportado()
      }

      setTimeout(() => {
        setSucesso(false)
      }, 3000)
    } catch (err: any) {
      setErro(err.erro || 'Erro ao importar fatura')
    } finally {
      setImportando(false)
    }
  }

  return (
    <div className="importador-fatura">
      <h2>Importar Fatura</h2>

      <div className="form-grid">
        <div className="form-group">
          <label>Laboratório</label>
          <input
            type="text"
            value={laboratorio}
            onChange={(e) => setLaboratorio(e.target.value)}
            placeholder="Nome do laboratório"
            required
          />
        </div>
        <div className="form-group">
          <label>Mês de Referência (YYYY-MM)</label>
          <input
            type="text"
            value={mesReferencia}
            onChange={(e) => setMesReferencia(e.target.value)}
            placeholder="2024-01"
            pattern="\d{4}-\d{2}"
            required
          />
        </div>
      </div>

      <div
        className={`drop-zone ${arrastando ? 'arrastando' : ''} ${importando ? 'importando' : ''}`}
        onDragEnter={handleDragEnter}
        onDragLeave={handleDragLeave}
        onDragOver={handleDragOver}
        onDrop={handleDrop}
        onClick={() => fileInputRef.current?.click()}
      >
        <input
          ref={fileInputRef}
          type="file"
          accept=".csv,.xlsx,.xls"
          onChange={handleFileSelect}
          style={{ display: 'none' }}
        />
        {importando ? (
          <div className="drop-zone-content">
            <div className="spinner"></div>
            <p>Importando fatura...</p>
          </div>
        ) : (
          <div className="drop-zone-content">
            <svg
              width="48"
              height="48"
              viewBox="0 0 24 24"
              fill="none"
              stroke="currentColor"
              strokeWidth="2"
            >
              <path d="M21 15v4a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2v-4" />
              <polyline points="17 8 12 3 7 8" />
              <line x1="12" y1="3" x2="12" y2="15" />
            </svg>
            <p>
              <strong>Arraste e solte</strong> um arquivo CSV ou Excel aqui
            </p>
            <p className="drop-zone-hint">ou clique para selecionar</p>
            <p className="drop-zone-formats">Formatos suportados: .csv, .xlsx, .xls</p>
          </div>
        )}
      </div>

      {erro && <div className="error-message">{erro}</div>}
      {sucesso && (
        <div className="success-message">Fatura importada com sucesso!</div>
      )}
    </div>
  )
}
