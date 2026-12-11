# Requirements — API de Transferência entre Contas Bancárias

> Referenciado de: intent-statement, scope-document, team-practices

## Intent Analysis

O objetivo da iniciativa é viabilizar o lançamento de um produto interno que depende de transferências entre contas bancárias. A API expõe um endpoint REST que sistemas internos (backend-to-backend) consomem para debitar uma conta de origem e creditar uma conta de destino, garantindo que o saldo seja suficiente e que origem e destino sejam contas distintas.

---

## Functional Requirements

### FR1 — Realizar transferência entre contas

O sistema deve permitir que um chamador realize uma transferência de valor entre duas contas bancárias internas.

- **FR1.1** — O sistema deve receber uma requisição com: identificador da conta de origem (`from_account_id`), identificador da conta de destino (`to_account_id`) e valor da transferência em centavos (`amount_cents` como `int64`).
  - **Critério de aceite:** dado um chamador com `from_account_id="A"`, `to_account_id="B"` e `amount_cents=10000`, quando envia POST /transfers, então o sistema responde com 200 OK e retorna um objeto com `id`, `from_account_id`, `to_account_id`, `amount_cents` e `timestamp`.
- **FR1.2** — O sistema deve debitar o valor da conta de origem e creditar na conta de destino de forma atômica (protegida por mutex para consistência sob concorrência).
  - **Critério de aceite:** dado saldo da conta A = 15000 e transferência de 10000 para B, quando a operação é concluída, então saldo(A) = 5000 e saldo(B) = saldo_anterior(B) + 10000.

### FR2 — Validar saldo suficiente

O sistema deve rejeitar a transferência quando o saldo da conta de origem for insuficiente.

- **FR2.1** — Quando o saldo da conta de origem for menor que `amount_cents`, o sistema deve retornar 422 Unprocessable Entity com mensagem de erro descritiva.
  - **Critério de aceite:** dado saldo(A) = 5000 e `amount_cents` = 10000, quando envia POST /transfers, então o sistema responde 422 e não altera nenhum saldo.

### FR3 — Bloquear transferência para a mesma conta

O sistema deve rejeitar transferências em que conta de origem e conta de destino são idênticas.

- **FR3.1** — Quando `from_account_id` == `to_account_id`, o sistema deve retornar 400 Bad Request com mensagem de erro descritiva.
  - **Critério de aceite:** dado `from_account_id="A"` e `to_account_id="A"`, quando envia POST /transfers, então o sistema responde 400.

### FR4 — Validar conta existente

O sistema deve rejeitar a transferência quando a conta de origem ou de destino não existir.

- **FR4.1** — Quando a conta de origem não existir, o sistema deve retornar 404 Not Found.
  - **Critério de aceite:** dado `from_account_id="INEXISTENTE"`, quando envia POST /transfers, então o sistema responde 404.
- **FR4.2** — Quando a conta de destino não existir, o sistema deve retornar 404 Not Found.
  - **Critério de aceite:** dado `to_account_id="INEXISTENTE"` com origem válida e saldo suficiente, quando envia POST /transfers, então o sistema responde 404.

### FR5 — Validar campos obrigatórios e valor mínimo

O sistema deve rejeitar requisições com campos ausentes ou valor inválido.

- **FR5.1** — Quando qualquer campo obrigatório (`from_account_id`, `to_account_id`, `amount_cents`) estiver ausente ou vazio, o sistema deve retornar 400 Bad Request.
  - **Critério de aceite:** dado uma requisição sem `amount_cents`, quando envia POST /transfers, então o sistema responde 400.
- **FR5.2** — Quando `amount_cents` for zero ou negativo, o sistema deve retornar 400 Bad Request.
  - **Critério de aceite:** dado `amount_cents` = 0, quando envia POST /transfers, então o sistema responde 400.

---

## Non-Functional Requirements

### NFR1 — Taxa de erro

A taxa de erro da API deve ser inferior a 0,5% por janela de 24 horas, medida sobre o total de requisições recebidas.

- **Critério de aceite:** em uma janela de 24 horas com volume representativo de requisições válidas, o número de respostas 5xx não deve superar 0,5% do total.

### NFR2 — Consistência de dados sob concorrência

Duas requisições simultâneas sobre a mesma conta de origem não devem resultar em saldo negativo.

- **Critério de aceite:** dado 100 requisições concorrentes de transferência de 100 centavos da mesma conta com saldo inicial de 5000 centavos, quando todas terminam, o saldo deve ser exatamente 0 (50 aprovadas) ou o valor correto compatível com as aprovadas, nunca negativo.

### NFR3 — Cobertura de testes

O código deve atingir 80% de cobertura de linhas, executado em CI antes do merge.

- **Critério de aceite:** `go test ./... -coverprofile=coverage.out` seguido de `go tool cover -func=coverage.out` retorna cobertura total >= 80%.

### NFR4 — Linting e formatação

O código deve passar em `gofmt` e `golangci-lint` sem erros antes do merge.

- **Critério de aceite:** `gofmt -l .` retorna saída vazia; `golangci-lint run` retorna código de saída 0.

---

## Constraints

| ID | Restrição | Fonte |
|---|---|---|
| C1 | Linguagem: Go (Golang) | project.md Tech Stack |
| C2 | Armazenamento em memória — sem banco de dados no MVP | project.md Tech Stack |
| C3 | Apenas transferências internas (mesma instituição) | scope-document |
| C4 | Apenas API REST — sem interface web ou mobile | scope-document |
| C5 | Valor monetário representado em centavos como `int64` | requirements-analysis-questions.md Q2 |
| C6 | Identificador de conta é string arbitrária não-vazia | requirements-analysis-questions.md Q1 |
| C7 | Mutex/lock simples para serializar operações na mesma conta | requirements-analysis-questions.md Q4 |

---

## Out of Scope

- Estorno ou cancelamento de transferências realizadas
- Consulta de saldo de conta (GET /accounts/{id}/balance)
- Histórico de transferências (GET /transfers)
- Autenticação de chamadores (API keys, JWT, mTLS) — responsabilidade do chamador
- Persistência em banco de dados
- Transferências externas (TED, DOC, Pix, câmbio)
- Interface web ou mobile

---

## Assumptions

- O conjunto inicial de contas e saldos é pré-carregado em memória na inicialização; o mecanismo de seed (hardcoded, arquivo de configuração, endpoint de setup) será decidido em Domain Design.
- A API não requer autenticação no MVP; chamadores internos são confiáveis por definição.
- O mutex protege operações por conta individualmente ou sobre todo o store — a granularidade será decidida em Domain Design.
- O ambiente de produção desta API não está provisionado para o MVP; o deploy é manual pelo desenvolvedor.

---

## Open Questions

- Nenhuma questão em aberto — todas resolvidas nas etapas anteriores.
