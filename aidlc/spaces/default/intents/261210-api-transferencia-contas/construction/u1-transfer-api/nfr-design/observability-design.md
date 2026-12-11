# Observability Design (u1-transfer-api)

> Source: `observability-requirements.md` OBS-1–2; `contract-summary.md`

## Pattern: Structured stderr logging

| Controle | Implementação |
|----------|---------------|
| OBS-1: log de erros | `log.Printf("error: %v", err)` em stderr para erros de decode JSON e erros inesperados; recover middleware HTTP para panics → log + 500 |
| OBS-2: startup failure | `log.Fatalf("failed to start server: %v", err)` → exit code não-zero |

## Recover middleware

`TransferHandler` é envolvido por um recover middleware que captura panics, loga o stack trace e retorna `{"error":"internal server error"}` com status 500. Implementado como `http.HandlerFunc` wrapper.
