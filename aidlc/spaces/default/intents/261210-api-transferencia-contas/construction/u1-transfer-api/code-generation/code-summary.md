# Code Summary — u1-transfer-api

## O que foi construído

API REST de transferência entre contas bancárias em Go, implementada em dois arquivos na raiz do projeto.

## Arquivos criados

| Arquivo | Descrição |
|---------|-----------|
| `main.go` | Toda a lógica da API: tipos, AccountRepository, TransferService, RecoverMiddleware, TransferHandler, main() |
| `main_test.go` | 11 testes (10 casos funcionais + 1 de concorrência) |
| `go.mod` | Módulo Go com dependência `github.com/google/uuid v1.6.0` |

## Como executar

```bash
# Instalar dependências (requer Go 1.21+)
go mod tidy

# Rodar a API
PORT=8080 go run .

# Rodar os testes
go test ./... -race -coverprofile=coverage.out
go tool cover -func=coverage.out
```

## Dependências

- `github.com/google/uuid v1.6.0` — geração de IDs únicos para transferências
- Stdlib Go: `net/http`, `encoding/json`, `sync`, `log`, `os`, `time`, `errors`, `fmt`

## Nota

`go.sum` precisa ser gerado localmente com `go mod tidy` (requer conexão com internet para baixar o módulo uuid). O Go não estava disponível no PATH do ambiente de geração.

## Seed de contas

Contas hardcoded (ADR-001): A=10000, B=10000, C=10000 centavos. Reinicializado a cada restart.
