# Performance Design (u1-transfer-api)

> Source: `performance-requirements.md` PERF-1; `tech-stack-decisions.md`; `contract-summary.md`

## Pattern: Default net/http

Nenhum caching ou middleware de performance adicional para o MVP. A latência de `POST /transfers` é dominada pelo mutex lock — operação de microsegundos em memória.

| Decisão | Valor |
|---------|-------|
| HTTP server | `net/http` stdlib com `http.ListenAndServe` |
| Read/write timeout | Configurável via `READ_TIMEOUT` / `WRITE_TIMEOUT` env vars (padrão: sem timeout explícito no MVP) |
| Keep-alive | Habilitado por padrão no net/http |
| Body size limit | Sem limite explícito no MVP (payloads são pequenos: ~100 bytes) |

## Medição

PERF-1 (taxa de erro < 0,5%) não tem gate de CI. Verificação pós-deploy por análise manual de logs.
