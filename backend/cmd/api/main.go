package main

import (
	"log"
	"os"

	"hospita-link/backend/internal/core/config"
	"hospita-link/backend/internal/core/database"
	"hospita-link/backend/internal/core/logger"
	"hospita-link/backend/internal/modules/exames/handler"
	"hospita-link/backend/internal/modules/exames/repository"
	"hospita-link/backend/internal/modules/exames/service"

	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
)

func main() {
	// Carregar configurações
	cfg := config.Carregar()

	// Inicializar logger
	logger := logger.Novo()

	// Inicializar banco de dados
	db, err := database.NovaConexao(cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("Erro ao conectar ao banco de dados: %v", err)
	}
	defer db.Close()

	// Executar migrations
	if err := database.ExecutarMigrations(db); err != nil {
		log.Fatalf("Erro ao executar migrations: %v", err)
	}

	// Criar instância do Echo
	e := echo.New()

	// Middlewares globais
	e.Use(middleware.Logger())
	e.Use(middleware.Recover())
	e.Use(middleware.CORS())

	// Inicializar repositórios
	prescricaoRepo := repository.NovoPrescricaoRepository(db)
	exameRepo := repository.NovoExameRepository(db)
	faturaRepo := repository.NovoFaturaRepository(db)
	auditoriaRepo := repository.NovoAuditoriaRepository(db)

	// Inicializar serviços
	exameService := service.NovoExameService(prescricaoRepo, exameRepo, faturaRepo, auditoriaRepo)

	// Inicializar handlers
	examesHandler := handler.NovoExamesHandler(exameService)

	// Registrar rotas
	api := e.Group("/api/v1")
	examesHandler.RegistrarRotas(api)

	// Iniciar servidor
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	logger.Info("Servidor iniciado na porta " + port)
	if err := e.Start(":" + port); err != nil {
		log.Fatalf("Erro ao iniciar servidor: %v", err)
	}
}

