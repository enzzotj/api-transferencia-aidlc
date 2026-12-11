# Units of Work

> Baseado em: `components.md` (domain-design) e `requirements.md` (requirements-analysis)

## Summary

| Unit ID | Directory | Kind | Complexity | Deployment |
|---------|-----------|------|------------|------------|
| U1 | u1-transfer-api | service | M | standalone |

---

## U1 — Transfer API

**Directory:** `u1-transfer-api`
**Kind:** service
**Complexity:** M
**Deployment:** standalone — binário Go único, servidor HTTP iniciado por `main.go`

### Responsibilities

- Implementar `AccountRepository`: store em memória com seed hardcoded (contas A, B, C com 10 000 centavos cada — ADR-001)
- Implementar `TransferService`: lógica de transferência com mutex global (ADR-002), validação na ordem de precedência definida em stories.md
- Implementar `TransferHandler`: handler HTTP `POST /transfers`, mapeamento de erros para 400/404/422, body de erro `{"error":"<mensagem>"}` (alinhado com mockups.md)
- Implementar `main.go`: inicialização do servidor HTTP, leitura de `PORT` do ambiente
- Escrever testes unitários e de integração: cobertura ≥ 80% de linhas (`go test ./... -coverprofile=coverage.out`)

### Implementation Notes

- Linguagem: Go (stdlib apenas — `net/http`, `encoding/json`, `sync`, `github.com/google/uuid`)
- Sem banco de dados; estado inteiramente em memória
- Nenhuma dependência de outros units
- Ordem de validação obrigatória: campos obrigatórios → mesma conta → valor inválido → conta inexistente → saldo insuficiente
- Seed hardcoded: `{"A": 10000, "B": 10000, "C": 10000}` (centavos)
