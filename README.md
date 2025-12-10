# Hospita-Link - Hub Gerencial Modular

Sistema modular de gestão hospitalar focado em resolver problemas reais e específicos. Não é um ERP completo, mas um hub gerencial que permite adicionar módulos independentes conforme necessário.

## Stack Tecnológica

- **Backend**: Golang + Echo Framework
- **Frontend**: React + Vite + TypeScript
- **Banco de Dados**: PostgreSQL
- **Nomenclatura**: Tudo em português (arquivos, funções, endpoints)

## Estrutura do Projeto

```
hospita-link/
├── backend/          # API em Golang
├── frontend/         # Interface em React
└── docs/             # Documentação
```

## Módulo 1: Auditoria de Exames Laboratoriais

### Funcionalidades

- **Prescrições**: Gerenciar prescrições médicas de exames
- **Exames Realizados**: Registrar exames realizados pelos laboratórios
- **Faturas**: Importar e gerenciar faturas dos laboratórios
- **Auditoria**: Reconciliar faturas com exames realizados e identificar discrepâncias

### Endpoints da API

- `POST /api/v1/exames/prescricoes` - Criar prescrição
- `GET /api/v1/exames/prescricoes` - Listar prescrições
- `GET /api/v1/exames/prescricoes/:id` - Obter prescrição
- `PUT /api/v1/exames/prescricoes/:id` - Atualizar prescrição

- `POST /api/v1/exames/exames` - Registrar exame realizado
- `GET /api/v1/exames/exames` - Listar exames
- `GET /api/v1/exames/exames/:id` - Obter exame

- `POST /api/v1/exames/faturas` - Criar fatura
- `GET /api/v1/exames/faturas` - Listar faturas
- `GET /api/v1/exames/faturas/:id` - Obter fatura

- `POST /api/v1/exames/auditoria/reconciliar` - Reconciliar fatura
- `GET /api/v1/exames/auditoria` - Listar auditorias
- `GET /api/v1/exames/auditoria/:id` - Obter auditoria

## Como Executar

### Backend

1. Certifique-se de ter o PostgreSQL rodando
2. Configure a variável de ambiente `DATABASE_URL` ou use o padrão:
   ```
   postgres://postgres:postgres@localhost:5432/hospita_link?sslmode=disable
   ```
3. Execute:
   ```bash
   cd backend
   go run cmd/api/main.go
   ```

O servidor iniciará na porta 8080 (ou a porta definida na variável `PORT`).

### Frontend

1. Instale as dependências:
   ```bash
   cd frontend
   yarn install
   ```

2. Execute o servidor de desenvolvimento:
   ```bash
   yarn dev
   ```

O frontend estará disponível em `http://localhost:3000`.

## Próximos Passos

- Implementar autenticação e autorização
- Adicionar funcionalidade de importação de faturas via CSV/Excel
- Melhorar algoritmo de reconciliação
- Adicionar mais módulos conforme necessário

