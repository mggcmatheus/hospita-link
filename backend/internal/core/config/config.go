package config

import (
	"log"
	"os"
	"path/filepath"
	"strings"

	"github.com/joho/godotenv"
)

type Config struct {
	DatabaseURL string
	Port        string
	JWTSecret   string
}

func Carregar() *Config {
	// Tentar carregar arquivo .env
	// Procura em múltiplos caminhos possíveis
	envPaths := []string{
		".env",         // Se executado de dentro de backend/
		"../.env",      // Se executado da raiz
		"backend/.env", // Caminho relativo da raiz
	}

	var envLoaded bool
	var loadedPath string
	for _, path := range envPaths {
		if err := godotenv.Load(path); err == nil {
			absPath, _ := filepath.Abs(path)
			loadedPath = absPath
			envLoaded = true
			break
		}
	}

	if envLoaded {
		log.Printf("✅ Arquivo .env carregado de: %s", loadedPath)
	} else {
		log.Println("⚠️  Arquivo .env não encontrado, usando variáveis de ambiente do sistema ou valores padrão")
	}

	cfg := &Config{
		DatabaseURL: obterEnv("DATABASE_URL", "postgres://postgres:postgres@localhost:5432/hospita_link?sslmode=disable"),
		Port:        obterEnv("PORT", "8080"),
		JWTSecret:   obterEnv("JWT_SECRET", "secreto-desenvolvimento-alterar-em-producao"),
	}

	// Log da DATABASE_URL (sem senha) para debug
	dbURL := cfg.DatabaseURL
	if len(dbURL) > 0 {
		// Ocultar senha no log
		if idx := strings.Index(dbURL, "@"); idx > 0 {
			if colonIdx := strings.LastIndex(dbURL[:idx], ":"); colonIdx > 0 {
				maskedURL := dbURL[:colonIdx+1] + "***" + dbURL[idx:]
				log.Printf("📊 DATABASE_URL carregada: %s", maskedURL)
			}
		}
	}

	return cfg
}

func obterEnv(chave, padrao string) string {
	valor := os.Getenv(chave)
	if valor == "" {
		return padrao
	}
	return valor
}
