# Bolt Plan

> Baseado em: `unit-of-work.md`, `unit-of-work-dependency.md`, `components.md`, `requirements.md`, `contract-summary.md`

Um Bolt é um passe completo de Construction sobre um ou mais Units de Trabalho — design funcional, design de NFR, infraestrutura, geração de código e testes, terminando em algo que roda.

## Bolt 1 — u1-transfer-api (Walking Skeleton)

**Units incluídos:** U1 `u1-transfer-api`

**Walking skeleton:** Sim. Este Bolt entrega a menor fatia funcional integrada ponta-a-ponta: a API HTTP recebendo `POST /transfers`, executando a lógica de negócio e retornando a resposta. Prova que a cadeia `TransferHandler → TransferService → AccountRepository` funciona de ponta a ponta em uma chamada HTTP real.

**Definition of Done:**
- `go build ./...` limpo
- `go test ./... -race` verde
- Cobertura de linhas ≥ 80% (`go tool cover`)
- `gofmt -l .` retorna saída vazia
- `POST /transfers` com payload válido retorna 200 e body correto
- Todas as respostas de erro (400, 404, 422) verificadas por testes

**Confidence hypothesis:** "O mutex global serializa corretamente as transferências concorrentes; saldo nunca fica negativo mesmo com 50 goroutines simultâneas sobre a mesma conta."

**Expected demo:** `go test ./... -race -coverprofile=coverage.out && go tool cover -func=coverage.out` verde, cobertura ≥ 80%.

**Mob:** aidlc-developer-agent (AI, solo MVP)
