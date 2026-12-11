# Reliability Requirements (u1-transfer-api)

> Source: `requirements.md` NFR1, NFR2; `functional-spec` (workflow POST /transfers); `rules` (BR4.1, BR5.1)

| ID | Requisito | Implementação |
|----|-----------|---------------|
| REL-1 | Atomicidade de débito/crédito — sem estado parcial visível | mutex.Lock() antes, mutex.Unlock() depois (defer) |
| REL-2 | Saldo nunca negativo | BR4.1 verifica saldo antes de qualquer alteração |
| REL-3 | Race condition nunca resulta em saldo negativo (NFR2) | go test -race valida; mutex garante serialização |
