package service

import (
	"encoding/csv"
	"fmt"
	"io"
	"strconv"
	"strings"
	"time"

	"hospita-link/backend/internal/modules/exames/domain"

	"github.com/xuri/excelize/v2"
)

// ProcessarCSV processa um arquivo CSV e retorna uma fatura
func ProcessarCSV(reader io.Reader, laboratorio, mesReferencia string) (*domain.Fatura, error) {
	csvReader := csv.NewReader(reader)
	csvReader.Comma = ';' // Usar ponto e vírgula como separador (padrão brasileiro)
	csvReader.LazyQuotes = true

	// Ler cabeçalho
	cabecalho, err := csvReader.Read()
	if err != nil {
		return nil, fmt.Errorf("erro ao ler cabeçalho do CSV: %w", err)
	}

	// Normalizar cabeçalho (remover espaços, converter para minúsculas)
	cabecalhoMap := make(map[int]string)
	for i, col := range cabecalho {
		colNormalizada := strings.ToLower(strings.TrimSpace(col))
		cabecalhoMap[i] = colNormalizada
	}

	fatura := &domain.Fatura{
		Laboratorio:     laboratorio,
		MesReferencia:  mesReferencia,
		DataRecebimento: time.Now(),
		Status:          domain.StatusFaturaPendente,
		Itens:          []domain.ItemFatura{},
		ValorTotal:     0,
	}

	// Ler linhas
	linhaNum := 1
	for {
		linha, err := csvReader.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("erro ao ler linha %d: %w", linhaNum, err)
		}

		linhaNum++

		// Pular linhas vazias
		if len(linha) == 0 || (len(linha) == 1 && strings.TrimSpace(linha[0]) == "") {
			continue
		}

		item := domain.ItemFatura{}

		// Mapear colunas para campos
		for i, valor := range linha {
			coluna := cabecalhoMap[i]
			valor = strings.TrimSpace(valor)

			switch coluna {
			case "tipo_exame", "tipo de exame", "exame", "tipo":
				item.TipoExame = valor
			case "quantidade", "qtd", "qtd.":
				if qtd, err := strconv.Atoi(valor); err == nil {
					item.Quantidade = qtd
				}
			case "valor_unitario", "valor unitário", "valor unitario", "preço", "preco", "valor":
				if val, err := strconv.ParseFloat(strings.Replace(valor, ",", ".", -1), 64); err == nil {
					item.ValorUnitario = val
				}
			case "valor_total", "valor total", "total":
				if val, err := strconv.ParseFloat(strings.Replace(valor, ",", ".", -1), 64); err == nil {
					item.ValorTotal = val
				}
			case "data_exame", "data de exame", "data", "data exame":
				if data, err := time.Parse("02/01/2006", valor); err == nil {
					item.DataExame = &data
				} else if data, err := time.Parse("2006-01-02", valor); err == nil {
					item.DataExame = &data
				}
			}
		}

		// Validar item
		if item.TipoExame == "" {
			continue // Pular itens sem tipo de exame
		}

		// Calcular valores se não fornecidos
		if item.ValorTotal == 0 && item.Quantidade > 0 && item.ValorUnitario > 0 {
			item.ValorTotal = item.ValorUnitario * float64(item.Quantidade)
		} else if item.ValorUnitario == 0 && item.Quantidade > 0 && item.ValorTotal > 0 {
			item.ValorUnitario = item.ValorTotal / float64(item.Quantidade)
		}

		if item.Quantidade == 0 {
			item.Quantidade = 1
		}

		fatura.Itens = append(fatura.Itens, item)
		fatura.ValorTotal += item.ValorTotal
	}

	return fatura, nil
}

// ProcessarExcel processa um arquivo Excel e retorna uma fatura
func ProcessarExcel(reader io.Reader, laboratorio, mesReferencia string) (*domain.Fatura, error) {
	f, err := excelize.OpenReader(reader)
	if err != nil {
		return nil, fmt.Errorf("erro ao abrir arquivo Excel: %w", err)
	}
	defer f.Close()

	// Obter primeira planilha
	sheetName := f.GetSheetName(0)
	if sheetName == "" {
		return nil, fmt.Errorf("arquivo Excel não contém planilhas")
	}

	rows, err := f.GetRows(sheetName)
	if err != nil {
		return nil, fmt.Errorf("erro ao ler planilha: %w", err)
	}

	if len(rows) == 0 {
		return nil, fmt.Errorf("planilha está vazia")
	}

	fatura := &domain.Fatura{
		Laboratorio:     laboratorio,
		MesReferencia:   mesReferencia,
		DataRecebimento: time.Now(),
		Status:          domain.StatusFaturaPendente,
		Itens:          []domain.ItemFatura{},
		ValorTotal:     0,
	}

	// Primeira linha é o cabeçalho
	cabecalho := rows[0]
	cabecalhoMap := make(map[int]string)
	for i, col := range cabecalho {
		colNormalizada := strings.ToLower(strings.TrimSpace(col))
		cabecalhoMap[i] = colNormalizada
	}

	// Processar linhas de dados
	for linhaNum := 1; linhaNum < len(rows); linhaNum++ {
		linha := rows[linhaNum]

		// Pular linhas vazias
		if len(linha) == 0 || (len(linha) == 1 && strings.TrimSpace(linha[0]) == "") {
			continue
		}

		item := domain.ItemFatura{}

		// Mapear colunas para campos
		for i := 0; i < len(linha) && i < len(cabecalho); i++ {
			coluna := cabecalhoMap[i]
			valor := strings.TrimSpace(linha[i])

			switch coluna {
			case "tipo_exame", "tipo de exame", "exame", "tipo":
				item.TipoExame = valor
			case "quantidade", "qtd", "qtd.":
				if qtd, err := strconv.Atoi(valor); err == nil {
					item.Quantidade = qtd
				}
			case "valor_unitario", "valor unitário", "valor unitario", "preço", "preco", "valor":
				if val, err := strconv.ParseFloat(strings.Replace(valor, ",", ".", -1), 64); err == nil {
					item.ValorUnitario = val
				}
			case "valor_total", "valor total", "total":
				if val, err := strconv.ParseFloat(strings.Replace(valor, ",", ".", -1), 64); err == nil {
					item.ValorTotal = val
				}
			case "data_exame", "data de exame", "data", "data exame":
				if data, err := time.Parse("02/01/2006", valor); err == nil {
					item.DataExame = &data
				} else if data, err := time.Parse("2006-01-02", valor); err == nil {
					item.DataExame = &data
				} else if data, err := time.Parse("01/02/2006", valor); err == nil {
					item.DataExame = &data
				}
			}
		}

		// Validar item
		if item.TipoExame == "" {
			continue // Pular itens sem tipo de exame
		}

		// Calcular valores se não fornecidos
		if item.ValorTotal == 0 && item.Quantidade > 0 && item.ValorUnitario > 0 {
			item.ValorTotal = item.ValorUnitario * float64(item.Quantidade)
		} else if item.ValorUnitario == 0 && item.Quantidade > 0 && item.ValorTotal > 0 {
			item.ValorUnitario = item.ValorTotal / float64(item.Quantidade)
		}

		if item.Quantidade == 0 {
			item.Quantidade = 1
		}

		fatura.Itens = append(fatura.Itens, item)
		fatura.ValorTotal += item.ValorTotal
	}

	return fatura, nil
}
