.PHONY: help install-backend install-frontend build-backend build-frontend run-backend run-frontend dev clean test

# Variáveis
BACKEND_DIR = backend
FRONTEND_DIR = frontend
PORT_BACKEND = 8080
PORT_FRONTEND = 3000

help: ## Mostra esta mensagem de ajuda
	@echo "Comandos disponíveis:"
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | awk 'BEGIN {FS = ":.*?## "}; {printf "  \033[36m%-20s\033[0m %s\n", $$1, $$2}'

setup-env: ## Cria arquivo .env a partir do .env.example (se não existir)
	@if [ ! -f $(BACKEND_DIR)/.env ]; then \
		if [ -f $(BACKEND_DIR)/.env.example ]; then \
			cp $(BACKEND_DIR)/.env.example $(BACKEND_DIR)/.env; \
			echo "✅ Arquivo $(BACKEND_DIR)/.env criado a partir do $(BACKEND_DIR)/.env.example"; \
		else \
			echo "⚠️  Arquivo $(BACKEND_DIR)/.env.example não encontrado"; \
		fi; \
	else \
		echo "ℹ️  Arquivo $(BACKEND_DIR)/.env já existe, mantendo o existente"; \
	fi

install-backend: ## Instala dependências do backend
	@echo "📦 Instalando dependências do backend..."
	cd $(BACKEND_DIR) && go mod download && go mod tidy

install-frontend: ## Instala dependências do frontend
	@echo "📦 Instalando dependências do frontend..."
	cd $(FRONTEND_DIR) && yarn install

install: setup-env install-backend install-frontend ## Instala todas as dependências e configura .env

build-backend: ## Compila o backend
	@echo "🔨 Compilando backend..."
	cd $(BACKEND_DIR) && go build -o bin/api ./cmd/api/main.go

build-frontend: ## Compila o frontend para produção
	@echo "🔨 Compilando frontend..."
	cd $(FRONTEND_DIR) && yarn build

build: build-backend build-frontend ## Compila backend e frontend

run-backend: ## Executa o backend
	@echo "🚀 Iniciando backend na porta $(PORT_BACKEND)..."
	cd $(BACKEND_DIR) && go run ./cmd/api/main.go

run-frontend: ## Executa o frontend em modo desenvolvimento
	@echo "🚀 Iniciando frontend na porta $(PORT_FRONTEND)..."
	cd $(FRONTEND_DIR) && yarn dev

dev: ## Executa backend e frontend em paralelo (requer GNU parallel ou similar)
	@echo "🚀 Iniciando desenvolvimento..."
	@echo "Backend: http://localhost:$(PORT_BACKEND)"
	@echo "Frontend: http://localhost:$(PORT_FRONTEND)"
	@trap 'kill 0' EXIT; \
	cd $(BACKEND_DIR) && go run ./cmd/api/main.go & \
	cd $(FRONTEND_DIR) && yarn dev & \
	wait

clean-backend: ## Remove arquivos compilados do backend
	@echo "🧹 Limpando backend..."
	cd $(BACKEND_DIR) && rm -rf bin/ main

clean-frontend: ## Remove arquivos compilados do frontend
	@echo "🧹 Limpando frontend..."
	cd $(FRONTEND_DIR) && rm -rf dist/ node_modules/.vite

clean: clean-backend clean-frontend ## Remove todos os arquivos compilados

test-backend: ## Executa testes do backend
	@echo "🧪 Executando testes do backend..."
	cd $(BACKEND_DIR) && go test ./...

test-frontend: ## Executa testes do frontend
	@echo "🧪 Executando testes do frontend..."
	cd $(FRONTEND_DIR) && yarn test

test: test-backend test-frontend ## Executa todos os testes

lint-backend: ## Executa linter do backend
	@echo "🔍 Verificando código do backend..."
	cd $(BACKEND_DIR) && golangci-lint run || echo "golangci-lint não instalado"

lint-frontend: ## Executa linter do frontend
	@echo "🔍 Verificando código do frontend..."
	cd $(FRONTEND_DIR) && yarn lint

lint: lint-backend lint-frontend ## Executa linters

migrate: ## Executa migrations do banco de dados (via código)
	@echo "🗄️  Migrations são executadas automaticamente ao iniciar o backend"

.DEFAULT_GOAL := help
