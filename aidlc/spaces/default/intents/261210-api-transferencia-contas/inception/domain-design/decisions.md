# Architecture Decision Records

## ADR-001 — Inicialização de contas hardcoded

**Contexto:** A API precisa de contas com saldos disponíveis no startup. Nenhum banco de dados está no escopo do MVP.

**Decisão:** Contas e saldos iniciais são hardcoded no `AccountRepository` como um mapa `map[string]int64` inicializado na função `NewAccountRepository()`.

**Consequências:** Simples de implementar e testar; saldos reiniciam a cada restart. Aceitável para MVP interno sem persistência.

**Alternativas rejeitadas:** Arquivo de configuração JSON (complexidade desnecessária para MVP); endpoint de setup (exige coordenação de ordem de chamadas).

---

## ADR-002 — Mutex global para controle de concorrência

**Contexto:** FR1.2 e NFR2 exigem atomicidade nas operações de débito/crédito.

**Decisão:** Um único `sync.Mutex` global no `TransferService` serializa todas as transferências.

**Consequências:** Implementação trivial; elimina race conditions; throughput reduzido sob alta concorrência (aceitável dado uso de baixa concorrência esperado — NFR2).

**Alternativas rejeitadas:** Mutex por conta de origem (paralelismo maior, porém complexidade de deadlock); sem mutex (inconsistência inaceitável).
