package handler

import (
	"net/http"
	"path/filepath"
	"strconv"
	"strings"

	"hospita-link/backend/internal/modules/exames/domain"
	"hospita-link/backend/internal/modules/exames/service"

	"github.com/labstack/echo/v4"
)

type ExamesHandler struct {
	service *service.ExameService
}

func NovoExamesHandler(s *service.ExameService) *ExamesHandler {
	return &ExamesHandler{service: s}
}

func (h *ExamesHandler) RegistrarRotas(g *echo.Group) {
	exames := g.Group("/exames")

	// Prescrições
	exames.POST("/prescricoes", h.CriarPrescricao)
	exames.GET("/prescricoes", h.ListarPrescricoes)
	exames.GET("/prescricoes/:id", h.BuscarPrescricaoPorID)
	exames.PUT("/prescricoes/:id", h.AtualizarPrescricao)

	// Exames
	exames.POST("/exames", h.CriarExame)
	exames.GET("/exames", h.ListarExames)
	exames.GET("/exames/:id", h.BuscarExamePorID)

	// Faturas
	exames.POST("/faturas", h.CriarFatura)
	exames.POST("/faturas/importar", h.ImportarFatura)
	exames.GET("/faturas", h.ListarFaturas)
	exames.GET("/faturas/:id", h.BuscarFaturaPorID)

	// Auditoria
	exames.POST("/auditoria/reconciliar", h.ReconciliarFatura)
	exames.GET("/auditoria", h.ListarAuditorias)
	exames.GET("/auditoria/:id", h.BuscarAuditoriaPorID)
}

// Prescrições
func (h *ExamesHandler) CriarPrescricao(c echo.Context) error {
	var prescricao domain.Prescricao
	if err := c.Bind(&prescricao); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"erro": "Dados inválidos"})
	}

	if err := h.service.CriarPrescricao(&prescricao); err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"erro": err.Error()})
	}

	return c.JSON(http.StatusCreated, prescricao)
}

func (h *ExamesHandler) ListarPrescricoes(c echo.Context) error {
	limit, _ := strconv.Atoi(c.QueryParam("limit"))
	offset, _ := strconv.Atoi(c.QueryParam("offset"))

	prescricoes, err := h.service.ListarPrescricoes(limit, offset)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"erro": err.Error()})
	}

	return c.JSON(http.StatusOK, prescricoes)
}

func (h *ExamesHandler) BuscarPrescricaoPorID(c echo.Context) error {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"erro": "ID inválido"})
	}

	prescricao, err := h.service.BuscarPrescricaoPorID(id)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"erro": err.Error()})
	}

	if prescricao == nil {
		return c.JSON(http.StatusNotFound, map[string]string{"erro": "Prescrição não encontrada"})
	}

	return c.JSON(http.StatusOK, prescricao)
}

func (h *ExamesHandler) AtualizarPrescricao(c echo.Context) error {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"erro": "ID inválido"})
	}

	var prescricao domain.Prescricao
	if err := c.Bind(&prescricao); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"erro": "Dados inválidos"})
	}

	prescricao.ID = id
	if err := h.service.AtualizarPrescricao(&prescricao); err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"erro": err.Error()})
	}

	return c.JSON(http.StatusOK, prescricao)
}

// Exames
func (h *ExamesHandler) CriarExame(c echo.Context) error {
	var exame domain.Exame
	if err := c.Bind(&exame); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"erro": "Dados inválidos"})
	}

	if err := h.service.CriarExame(&exame); err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"erro": err.Error()})
	}

	return c.JSON(http.StatusCreated, exame)
}

func (h *ExamesHandler) ListarExames(c echo.Context) error {
	limit, _ := strconv.Atoi(c.QueryParam("limit"))
	offset, _ := strconv.Atoi(c.QueryParam("offset"))

	exames, err := h.service.ListarExames(limit, offset)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"erro": err.Error()})
	}

	return c.JSON(http.StatusOK, exames)
}

func (h *ExamesHandler) BuscarExamePorID(c echo.Context) error {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"erro": "ID inválido"})
	}

	exame, err := h.service.BuscarExamePorID(id)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"erro": err.Error()})
	}

	if exame == nil {
		return c.JSON(http.StatusNotFound, map[string]string{"erro": "Exame não encontrado"})
	}

	return c.JSON(http.StatusOK, exame)
}

// Faturas
func (h *ExamesHandler) CriarFatura(c echo.Context) error {
	var fatura domain.Fatura
	if err := c.Bind(&fatura); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"erro": "Dados inválidos"})
	}

	if err := h.service.CriarFatura(&fatura); err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"erro": err.Error()})
	}

	return c.JSON(http.StatusCreated, fatura)
}

func (h *ExamesHandler) ListarFaturas(c echo.Context) error {
	limit, _ := strconv.Atoi(c.QueryParam("limit"))
	offset, _ := strconv.Atoi(c.QueryParam("offset"))

	faturas, err := h.service.ListarFaturas(limit, offset)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"erro": err.Error()})
	}

	return c.JSON(http.StatusOK, faturas)
}

func (h *ExamesHandler) BuscarFaturaPorID(c echo.Context) error {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"erro": "ID inválido"})
	}

	fatura, err := h.service.BuscarFaturaPorID(id)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"erro": err.Error()})
	}

	if fatura == nil {
		return c.JSON(http.StatusNotFound, map[string]string{"erro": "Fatura não encontrada"})
	}

	return c.JSON(http.StatusOK, fatura)
}

func (h *ExamesHandler) ImportarFatura(c echo.Context) error {
	// Obter arquivo do formulário
	arquivo, err := c.FormFile("arquivo")
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"erro": "Arquivo não fornecido"})
	}

	// Obter parâmetros do formulário
	laboratorio := c.FormValue("laboratorio")
	mesReferencia := c.FormValue("mes_referencia")

	if laboratorio == "" || mesReferencia == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{"erro": "Laboratório e mês de referência são obrigatórios"})
	}

	// Abrir arquivo
	src, err := arquivo.Open()
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"erro": "Erro ao abrir arquivo"})
	}
	defer src.Close()

	// Determinar tipo de arquivo pela extensão
	extensao := strings.ToLower(filepath.Ext(arquivo.Filename))
	var fatura interface{}
	var erroImport error

	switch extensao {
	case ".csv":
		fatura, erroImport = h.service.ImportarFaturaCSV(src, laboratorio, mesReferencia)
	case ".xlsx", ".xls":
		fatura, erroImport = h.service.ImportarFaturaExcel(src, laboratorio, mesReferencia)
	default:
		return c.JSON(http.StatusBadRequest, map[string]string{"erro": "Formato de arquivo não suportado. Use CSV ou Excel (.xlsx, .xls)"})
	}

	if erroImport != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"erro": erroImport.Error()})
	}

	return c.JSON(http.StatusCreated, fatura)
}

// Auditoria
func (h *ExamesHandler) ReconciliarFatura(c echo.Context) error {
	var req struct {
		FaturaID int `json:"fatura_id"`
	}
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"erro": "Dados inválidos"})
	}

	auditoria, err := h.service.ReconciliarFatura(req.FaturaID)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"erro": err.Error()})
	}

	return c.JSON(http.StatusOK, auditoria)
}

func (h *ExamesHandler) ListarAuditorias(c echo.Context) error {
	limit, _ := strconv.Atoi(c.QueryParam("limit"))
	offset, _ := strconv.Atoi(c.QueryParam("offset"))

	auditorias, err := h.service.ListarAuditorias(limit, offset)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"erro": err.Error()})
	}

	return c.JSON(http.StatusOK, auditorias)
}

func (h *ExamesHandler) BuscarAuditoriaPorID(c echo.Context) error {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"erro": "ID inválido"})
	}

	auditoria, err := h.service.BuscarAuditoriaPorID(id)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"erro": err.Error()})
	}

	if auditoria == nil {
		return c.JSON(http.StatusNotFound, map[string]string{"erro": "Auditoria não encontrada"})
	}

	return c.JSON(http.StatusOK, auditoria)
}

