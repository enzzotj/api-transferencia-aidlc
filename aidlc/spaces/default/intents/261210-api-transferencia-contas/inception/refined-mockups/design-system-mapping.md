# Design System Mapping — API de Transferência entre Contas Bancárias

> Referenciado de: wireframes, requirements

## Nota

Esta iniciativa é **API-only** — não há interface de usuário. Este artefato documenta as convenções de design da API em vez de um mapeamento de sistema de design visual.

## Convenções de API

### Nomenclatura de campos (snake_case)

Todos os campos JSON usam `snake_case`, seguindo a convenção idiomática para APIs REST em Go e compatível com a maioria dos clientes.

### Tipos de dados

| Conceito | Tipo JSON | Exemplo |
|---|---|---|
| Identificador de conta | string | `"conta-123"` |
| Valor monetário | number (int64) | `10000` (= R$ 100,00) |
| Timestamp | string (RFC3339 UTC) | `"2026-12-10T19:05:00Z"` |
| ID de transferência | string | `"txn-001"` |

### Códigos HTTP

| Código | Semântica |
|---|---|
| 200 OK | Operação bem-sucedida (transferência realizada) |
| 400 Bad Request | Erro do chamador — campos inválidos, mesma conta, valor inválido |
| 404 Not Found | Recurso não encontrado — conta inexistente |
| 422 Unprocessable Entity | Regra de negócio violada — saldo insuficiente |

### Resposta de erro

Formato uniforme: `{"error": "<string descritiva>"}`. Nenhuma estrutura aninhada no MVP.
