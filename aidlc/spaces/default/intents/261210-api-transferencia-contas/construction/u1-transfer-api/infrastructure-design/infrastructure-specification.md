# Infrastructure Specification (u1-transfer-api)

> Source: `performance-design.md`, `reliability-design.md`, `security-design.md`, `scalability-design.md`, `logical-components.md`, `components.md`, `functional-spec.md`, `contract-summary.md`

## Runtime

| Item | Valor |
|------|-------|
| Linguagem | Go 1.21+ |
| Executável | `go build -o api .` → binário estático |
| Porta | `PORT` env var, padrão `8080` |
| Armazenamento | In-memory map — estado zerado a cada restart |
| Dependências externas | `github.com/google/uuid` (único módulo externo) |

## Execução local

```bash
go mod tidy
go build -o api .
PORT=8080 ./api
```

## Variáveis de ambiente

| Variável | Padrão | Descrição |
|----------|--------|-----------|
| `PORT` | `8080` | Porta HTTP |
| `READ_TIMEOUT` | (não definido) | Timeout de leitura HTTP — sem limite explícito no MVP |
| `WRITE_TIMEOUT` | (não definido) | Timeout de escrita HTTP — sem limite explícito no MVP |

## Sem infraestrutura de nuvem no MVP

Nenhum recurso AWS, container, Kubernetes ou banco de dados é necessário para este MVP.
