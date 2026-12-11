# Developer Experience Specification — API de Transferência entre Contas Bancárias

> Referenciado de: wireframes, user-flow, stories, requirements

*Esta iniciativa é API-only. Este artefato define a experiência do desenvolvedor que consome a API — o equivalente de um mockup refinado para uma API REST.*

---

## Visão Geral da API

| Atributo | Valor |
|---|---|
| Protocolo | HTTP/1.1 |
| Formato | JSON (Content-Type: application/json) |
| Autenticação | Nenhuma no MVP — responsabilidade do chamador |
| Base URL | `http://localhost:{PORT}` (PORT configurável via variável de ambiente) |
| Versão | v1 (sem prefixo de versão no MVP) |

---

## Endpoint: POST /transfers

### Request

```
POST /transfers HTTP/1.1
Content-Type: application/json

{
  "from_account_id": "conta-A",
  "to_account_id":   "conta-B",
  "amount_cents":    10000
}
```

**Campos obrigatórios:**

| Campo | Tipo | Descrição | Restrições |
|---|---|---|---|
| `from_account_id` | string | Identificador da conta de origem | Não-vazia; qualquer string arbitrária |
| `to_account_id` | string | Identificador da conta de destino | Não-vazia; diferente de `from_account_id` |
| `amount_cents` | int64 | Valor em centavos | Maior que 0 |

### Response — Sucesso (200 OK)

```json
{
  "id":              "transfer-uuid-ou-sequencial",
  "from_account_id": "conta-A",
  "to_account_id":   "conta-B",
  "amount_cents":    10000,
  "timestamp":       "2026-12-10T19:05:00Z"
}
```

**Campos de resposta:**

| Campo | Tipo | Descrição |
|---|---|---|
| `id` | string | Identificador único da transferência |
| `from_account_id` | string | Conta de origem |
| `to_account_id` | string | Conta de destino |
| `amount_cents` | int64 | Valor transferido em centavos |
| `timestamp` | string | RFC3339 UTC — momento em que a transferência foi registrada |

### Response — Erros

Todos os erros retornam um objeto com o campo `error` (string descritiva em inglês).

| HTTP Status | Condição | Exemplo de corpo |
|---|---|---|
| 400 Bad Request | Campo ausente, string vazia, valor zero/negativo, ou `from == to` | `{"error": "amount must be greater than zero"}` |
| 404 Not Found | Conta de origem ou destino não encontrada | `{"error": "account not found: conta-X"}` |
| 422 Unprocessable Entity | Saldo insuficiente | `{"error": "insufficient balance"}` |

**Ordem de precedência de validação** (primeira falha retorna imediatamente):
1. Campos obrigatórios ausentes ou inválidos → 400
2. `from_account_id == to_account_id` → 400
3. `amount_cents` ≤ 0 → 400
4. Conta de origem ou destino inexistente → 404
5. Saldo insuficiente → 422

---

## Estados da API

```
Chamador           POST /transfers        API
   |                                       |
   |-- request valido ------------------>  |
   |                           [mutex lock]|
   |                           [validar]   |
   |                           [debitar]   |
   |                           [creditar]  |
   |                           [registrar] |
   |                           [mutex unlock]
   |<-- 200 OK + transfer object --------  |

   |-- request invalido (ex: same account) |
   |<-- 400 Bad Request + error ---------- |

   |-- request com saldo insuficiente --->  |
   |<-- 422 Unprocessable Entity --------- |
```

<!-- Text fallback: Fluxo principal: chamador envia requisição válida, API adquire mutex, valida, debita origem, credita destino, registra e retorna 200. Fluxo de erro: campos inválidos retornam 400, conta inexistente retorna 404, saldo insuficiente retorna 422. -->

---

## Configuração

| Variável de Ambiente | Padrão | Descrição |
|---|---|---|
| `PORT` | `8080` | Porta HTTP da API |
| (seed de contas) | A definir em Domain Design | Contas iniciais em memória |

---

## Exemplo de Integração (Go)

```go
// Chamador envia transferência
req, _ := http.NewRequest("POST", "http://localhost:8080/transfers",
    strings.NewReader(`{"from_account_id":"A","to_account_id":"B","amount_cents":10000}`))
req.Header.Set("Content-Type", "application/json")
resp, err := http.DefaultClient.Do(req)
// resp.StatusCode == 200 indica sucesso
```
