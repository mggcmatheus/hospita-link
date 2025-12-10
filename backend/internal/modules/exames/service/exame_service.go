package service

import (
	"fmt"
	"io"

	"hospita-link/backend/internal/modules/exames/domain"
	"hospita-link/backend/internal/modules/exames/repository"
	"time"
)

type ExameService struct {
	prescricaoRepo *repository.PrescricaoRepository
	exameRepo      *repository.ExameRepository
	faturaRepo     *repository.FaturaRepository
	auditoriaRepo  *repository.AuditoriaRepository
}

func NovoExameService(
	prescricaoRepo *repository.PrescricaoRepository,
	exameRepo *repository.ExameRepository,
	faturaRepo *repository.FaturaRepository,
	auditoriaRepo *repository.AuditoriaRepository,
) *ExameService {
	return &ExameService{
		prescricaoRepo: prescricaoRepo,
		exameRepo:      exameRepo,
		faturaRepo:     faturaRepo,
		auditoriaRepo:  auditoriaRepo,
	}
}

// Prescrições
func (s *ExameService) CriarPrescricao(p *domain.Prescricao) error {
	if p.Status == "" {
		p.Status = domain.StatusSolicitado
	}
	if p.DataPrescricao.IsZero() {
		p.DataPrescricao = time.Now()
	}
	return s.prescricaoRepo.Criar(p)
}

func (s *ExameService) BuscarPrescricaoPorID(id int) (*domain.Prescricao, error) {
	return s.prescricaoRepo.BuscarPorID(id)
}

func (s *ExameService) ListarPrescricoes(limit, offset int) ([]*domain.Prescricao, error) {
	if limit <= 0 {
		limit = 50
	}
	return s.prescricaoRepo.Listar(limit, offset)
}

func (s *ExameService) AtualizarPrescricao(p *domain.Prescricao) error {
	return s.prescricaoRepo.Atualizar(p)
}

// Exames
func (s *ExameService) CriarExame(e *domain.Exame) error {
	if e.Status == "" {
		e.Status = domain.StatusExameRealizado
	}
	if e.DataRealizacao.IsZero() {
		e.DataRealizacao = time.Now()
	}
	return s.exameRepo.Criar(e)
}

func (s *ExameService) BuscarExamePorID(id int) (*domain.Exame, error) {
	return s.exameRepo.BuscarPorID(id)
}

func (s *ExameService) ListarExames(limit, offset int) ([]*domain.Exame, error) {
	if limit <= 0 {
		limit = 50
	}
	return s.exameRepo.Listar(limit, offset)
}

// Faturas
func (s *ExameService) CriarFatura(f *domain.Fatura) error {
	if f.Status == "" {
		f.Status = domain.StatusFaturaPendente
	}
	if f.DataRecebimento.IsZero() {
		f.DataRecebimento = time.Now()
	}
	// Calcular valor total se não fornecido
	if f.ValorTotal == 0 && len(f.Itens) > 0 {
		for _, item := range f.Itens {
			f.ValorTotal += item.ValorTotal
		}
	}
	return s.faturaRepo.Criar(f)
}

func (s *ExameService) BuscarFaturaPorID(id int) (*domain.Fatura, error) {
	return s.faturaRepo.BuscarPorID(id)
}

func (s *ExameService) ListarFaturas(limit, offset int) ([]*domain.Fatura, error) {
	if limit <= 0 {
		limit = 50
	}
	return s.faturaRepo.Listar(limit, offset)
}

// Auditoria e Reconciliação
func (s *ExameService) ReconciliarFatura(faturaID int) (*domain.Auditoria, error) {
	// Buscar fatura
	fatura, err := s.faturaRepo.BuscarPorID(faturaID)
	if err != nil {
		return nil, fmt.Errorf("erro ao buscar fatura: %w", err)
	}
	if fatura == nil {
		return nil, fmt.Errorf("fatura não encontrada")
	}

	// Criar auditoria
	auditoria := &domain.Auditoria{
		FaturaID:               faturaID,
		DataAuditoria:          time.Now(),
		Status:                 domain.StatusAuditoriaProcessando,
		TotalItensFatura:       len(fatura.Itens),
		ValorTotalFaturado:     fatura.ValorTotal,
		TotalExamesEncontrados: 0,
		TotalDiscrepancias:     0,
		ValorTotalValidado:     0,
		Discrepancias:          []domain.Discrepancia{},
	}

	// Parse do mês de referência para obter período
	mesRef, err := time.Parse("2006-01", fatura.MesReferencia)
	if err != nil {
		return nil, fmt.Errorf("erro ao parsear mês de referência: %w", err)
	}
	dataInicio := time.Date(mesRef.Year(), mesRef.Month(), 1, 0, 0, 0, 0, time.UTC)
	dataFim := dataInicio.AddDate(0, 1, 0).Add(-time.Second)

	// Processar cada item da fatura
	examesEncontrados := make(map[string]int) // tipo_exame -> quantidade
	valorValidado := 0.0

	for _, item := range fatura.Itens {
		// Buscar exames correspondentes
		exames, err := s.exameRepo.BuscarPorTipoExameEData(
			item.TipoExame,
			fatura.Laboratorio,
			dataInicio,
			dataFim,
		)
		if err != nil {
			return nil, fmt.Errorf("erro ao buscar exames: %w", err)
		}

		// Verificar se encontrou exames suficientes
		quantidadeEncontrada := len(exames)
		examesEncontrados[item.TipoExame] = quantidadeEncontrada

		if quantidadeEncontrada < item.Quantidade {
			// Exames faturados mas não encontrados
			faltantes := item.Quantidade - quantidadeEncontrada
			severidade := domain.SeveridadeMedia
			if faltantes == item.Quantidade {
				severidade = domain.SeveridadeAlta
			}

			disc := domain.Discrepancia{
				AuditoriaID:  auditoria.ID,
				Tipo:         domain.TipoExameNaoEncontrado,
				Severidade:   severidade,
				Detalhes:     fmt.Sprintf("Foram faturados %d exames do tipo '%s', mas apenas %d foram encontrados no sistema", item.Quantidade, item.TipoExame, quantidadeEncontrada),
				ItemFaturaID: &item.ID,
			}
			auditoria.Discrepancias = append(auditoria.Discrepancias, disc)
		} else if quantidadeEncontrada > item.Quantidade {
			// Exames realizados mas não faturados
			disc := domain.Discrepancia{
				AuditoriaID:  auditoria.ID,
				Tipo:         domain.TipoExameNaoFaturado,
				Severidade:   domain.SeveridadeMedia,
				Detalhes:     fmt.Sprintf("Foram realizados %d exames do tipo '%s', mas apenas %d foram faturados", quantidadeEncontrada, item.TipoExame, item.Quantidade),
				ItemFaturaID: &item.ID,
			}
			auditoria.Discrepancias = append(auditoria.Discrepancias, disc)
		}

		// Verificar valores (assumindo que o valor unitário é o mesmo)
		// Em um cenário real, seria necessário comparar valores individuais
		valorItemValidado := float64(quantidadeEncontrada) * item.ValorUnitario
		if valorItemValidado != item.ValorTotal {
			divergencia := item.ValorTotal - valorItemValidado
			disc := domain.Discrepancia{
				AuditoriaID:      auditoria.ID,
				Tipo:             domain.TipoValorDivergente,
				Severidade:       domain.SeveridadeAlta,
				Detalhes:         fmt.Sprintf("Divergência de valor no exame '%s': faturado R$ %.2f, esperado R$ %.2f", item.TipoExame, item.ValorTotal, valorItemValidado),
				ItemFaturaID:     &item.ID,
				ValorDivergencia: &divergencia,
			}
			auditoria.Discrepancias = append(auditoria.Discrepancias, disc)
		}

		// Somar ao valor validado apenas os exames encontrados
		valorValidado += valorItemValidado
		auditoria.TotalExamesEncontrados += quantidadeEncontrada
	}

	// Buscar exames realizados no período que não foram faturados
	// (buscar todos os exames do laboratório no período e verificar se estão na fatura)
	todosExames, err := s.exameRepo.Listar(10000, 0) // Limite alto para buscar todos
	if err == nil {
		examesNaoFaturados := make(map[string]int)
		for _, exame := range todosExames {
			if exame.Laboratorio == fatura.Laboratorio &&
				exame.DataRealizacao.After(dataInicio) &&
				exame.DataRealizacao.Before(dataFim) {
				examesNaoFaturados[exame.TipoExame]++
			}
		}

		// Verificar quais exames não estão na fatura
		for tipoExame, quantidade := range examesNaoFaturados {
			encontradoNaFatura := false
			for _, item := range fatura.Itens {
				if item.TipoExame == tipoExame {
					encontradoNaFatura = true
					break
				}
			}
			if !encontradoNaFatura {
				disc := domain.Discrepancia{
					AuditoriaID: auditoria.ID,
					Tipo:        domain.TipoExameNaoFaturado,
					Severidade:  domain.SeveridadeMedia,
					Detalhes:    fmt.Sprintf("Foram realizados %d exames do tipo '%s' que não aparecem na fatura", quantidade, tipoExame),
				}
				auditoria.Discrepancias = append(auditoria.Discrepancias, disc)
			}
		}
	}

	// Atualizar totais
	auditoria.TotalDiscrepancias = len(auditoria.Discrepancias)
	auditoria.ValorTotalValidado = valorValidado
	auditoria.Status = domain.StatusAuditoriaConcluida

	// Salvar auditoria
	if err := s.auditoriaRepo.Criar(auditoria); err != nil {
		return nil, fmt.Errorf("erro ao salvar auditoria: %w", err)
	}

	// Atualizar status da fatura
	if err := s.faturaRepo.AtualizarStatus(faturaID, domain.StatusFaturaAuditada); err != nil {
		return nil, fmt.Errorf("erro ao atualizar status da fatura: %w", err)
	}

	return auditoria, nil
}

func (s *ExameService) BuscarAuditoriaPorID(id int) (*domain.Auditoria, error) {
	return s.auditoriaRepo.BuscarPorID(id)
}

func (s *ExameService) BuscarAuditoriaPorFaturaID(faturaID int) (*domain.Auditoria, error) {
	return s.auditoriaRepo.BuscarPorFaturaID(faturaID)
}

func (s *ExameService) ListarAuditorias(limit, offset int) ([]*domain.Auditoria, error) {
	if limit <= 0 {
		limit = 50
	}
	return s.auditoriaRepo.Listar(limit, offset)
}

// ImportarFaturaCSV importa uma fatura a partir de um arquivo CSV
func (s *ExameService) ImportarFaturaCSV(reader io.Reader, laboratorio, mesReferencia string) (*domain.Fatura, error) {
	fatura, err := ProcessarCSV(reader, laboratorio, mesReferencia)
	if err != nil {
		return nil, err
	}

	// Salvar fatura no banco
	if err := s.faturaRepo.Criar(fatura); err != nil {
		return nil, err
	}

	return fatura, nil
}

// ImportarFaturaExcel importa uma fatura a partir de um arquivo Excel
func (s *ExameService) ImportarFaturaExcel(reader io.Reader, laboratorio, mesReferencia string) (*domain.Fatura, error) {
	fatura, err := ProcessarExcel(reader, laboratorio, mesReferencia)
	if err != nil {
		return nil, err
	}

	// Salvar fatura no banco
	if err := s.faturaRepo.Criar(fatura); err != nil {
		return nil, err
	}

	return fatura, nil
}
