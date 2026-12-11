# Contract Summary

> Baseado em: `unit-of-work.md`, `unit-of-work-dependency.md`, `components.md`, `requirements.md`

## Contracts

| # | Provider Unit | Consumer | Mechanism | Owner |
|---|---|---|---|---|
| C1 | U1 `u1-transfer-api` | External: sistemas internos chamadores | REST/HTTP síncrono, JSON | U1 |

Não há fronteiras inter-unit (apenas 1 unit). O único contrato é a API pública `POST /transfers`.

---

## C1 — POST /transfers

**Provider:** U1 `u1-transfer-api`
**Consumer:** External — sistemas backend internos
**Mechanism:** REST/HTTP 1.1, `Content-Type: application/json`
**Base URL:** `http://localhost:{PORT}` (PORT via variável de ambiente, padrão 8080)

```yaml
openapi: "3.0.3"
info:
  title: Transfer API
  version: "1.0.0"
paths:
  /transfers:
    post:
      summary: Realizar transferência entre contas
      requestBody:
        required: true
        content:
          application/json:
            schema:
              type: object
              required: [from_account_id, to_account_id, amount_cents]
              properties:
                from_account_id:
                  type: string
                  minLength: 1
                to_account_id:
                  type: string
                  minLength: 1
                amount_cents:
                  type: integer
                  format: int64
                  minimum: 1
      responses:
        "200":
          description: Transferência realizada com sucesso
          content:
            application/json:
              schema:
                type: object
                properties:
                  id: { type: string }
                  from_account_id: { type: string }
                  to_account_id: { type: string }
                  amount_cents: { type: integer, format: int64 }
                  timestamp: { type: string, format: date-time }
        "400":
          description: Requisição inválida (campo ausente, vazio, valor zero/negativo, ou from==to)
          content:
            application/json:
              schema:
                type: object
                properties:
                  error: { type: string }
        "404":
          description: Conta de origem ou destino não encontrada
          content:
            application/json:
              schema:
                type: object
                properties:
                  error: { type: string }
        "422":
          description: Saldo insuficiente
          content:
            application/json:
              schema:
                type: object
                properties:
                  error: { type: string }
```

---

## Contract Ownership Rules

- **C1** é de propriedade exclusiva de U1. Não há outros units consumidores internos.
- **Breaking changes** exigem incremento de major version (SemVer). No MVP, sem prefixo de versão no path; breaking changes requerem coordenação com os chamadores antes do deploy.
- **Additive changes** (novos campos opcionais na resposta) são compatíveis com versões anteriores; consumidores devem ignorar campos desconhecidos.

## Error Behaviour

| Situação | HTTP Status | Body |
|---|---|---|
| Campo ausente, string vazia, `amount_cents` ≤ 0, `from == to` | 400 | `{"error": "<mensagem>"}` |
| Conta não encontrada | 404 | `{"error": "account not found: <id>"}` |
| Saldo insuficiente | 422 | `{"error": "insufficient balance"}` |
| Erro interno (inesperado) | 500 | `{"error": "internal server error"}` |

**Retry e timeout:** sem retry automático na API. Timeouts são responsabilidade do chamador. Sem circuit breaker no MVP.

## Open Questions

| Contract | Question | Blocks |
|---|---|---|
| — | Nenhuma questão em aberto | — |
