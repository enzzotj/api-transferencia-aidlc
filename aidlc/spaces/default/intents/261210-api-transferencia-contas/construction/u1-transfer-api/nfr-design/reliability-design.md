# Reliability Design (u1-transfer-api)

> Source: `reliability-requirements.md` REL-1–3; `functional-spec.md`

## Pattern: Mutex + Defer + Pre-check

| Controle | Implementação |
|----------|---------------|
| REL-1: atomicidade | `mu.Lock(); defer mu.Unlock()` em `TransferService.Transfer()` — unlock garantido mesmo em panic |
| REL-2: saldo nunca negativo | `if from.balance < amount { return ErrInsufficientBalance }` antes de qualquer modificação |
| REL-3: race condition | `go test ./... -race` + teste funcional de concorrência com N goroutines verificando `balance >= 0` ao final |

## Teste funcional de concorrência (REL-3)

```go
// Exemplo de estrutura do teste (implementação em Code Generation)
// Dispara 50 goroutines tentando transferir 100 centavos de conta "A"
// Verifica ao final que nenhum saldo ficou negativo
```
