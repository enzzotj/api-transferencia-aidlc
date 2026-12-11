# Logical Components — NFR Layer (u1-transfer-api)

> Source: `performance-design.md`, `security-design.md`, `reliability-design.md`, `observability-design.md`

Os componentes existentes do domain design absorvem todos os requisitos NFR sem adição de novos componentes lógicos, exceto o recover middleware.

| Componente | NFR adicionado |
|-----------|---------------|
| `TransferHandler` | SEC-2 (validação), OBS-1 (recover middleware wrapper) |
| `TransferService` | REL-1 (defer unlock), REL-2 (pre-check saldo), REL-3 (testável com race) |
| `AccountRepository` | SCALE-1 (protegido pelo mutex de TransferService) |
| `main` | SEC-4 (PORT env), OBS-2 (log.Fatalf), PERF (net/http setup) |

**Novo:** `RecoverMiddleware` — wrapper de `http.HandlerFunc` que captura panics e retorna 500. Sem estado; sem dependências além de `net/http` e `log`.
