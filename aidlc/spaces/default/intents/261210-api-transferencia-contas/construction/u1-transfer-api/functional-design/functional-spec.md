# Functional Design — Functional Spec (u1-transfer-api)

Implementa: US1.1, US1.2, US1.3, US1.4, US1.5

## Workflow: POST /transfers

1. TransferHandler recebe a requisição HTTP
2. Decodifica o payload JSON em TransferRequest
3. Valida BR1.1 (campos obrigatórios) → 400 se falhar
4. Valida BR2.1 (from != to) → 400 se falhar
5. Valida BR1.2 (amount > 0) → 400 se falhar
6. Chama TransferService.Transfer(from, to, amount)
7. TransferService adquire mutex global
8. Valida BR3.1 (origem existe) → 404 se falhar, libera mutex
9. Valida BR3.2 (destino existe) → 404 se falhar, libera mutex
10. Valida BR4.1 (saldo suficiente) → 422 se falhar, libera mutex
11. Aplica BR5.1: debita origem, credita destino
12. Cria TransferRecord com UUID, timestamp UTC
13. Libera mutex
14. TransferHandler serializa TransferRecord → 200 OK

## Inicialização (startup)

AccountRepository é criado com seed hardcoded (ADR-001):
`{"A": 10000, "B": 10000, "C": 10000}` (centavos)

## ER Diagram (derivado de entities.md)

```mermaid
erDiagram
    Account {
        string id PK
        int64 balance_cents
    }
    TransferRecord {
        string id PK
        string from_account_id FK
        string to_account_id FK
        int64 amount_cents
        datetime timestamp
    }
    TransferRecord }o--|| Account : "from"
    TransferRecord }o--|| Account : "to"
```

## Rules Summary (derivado de rules.md)

| ID | Trigger | Resultado de violação |
|----|---------|----------------------|
| BR1.1 | campos ausentes/vazios | 400 |
| BR1.2 | amount <= 0 | 400 |
| BR2.1 | from == to | 400 |
| BR3.1 | origem não existe | 404 |
| BR3.2 | destino não existe | 404 |
| BR4.1 | saldo insuficiente | 422 |
| BR5.1 | operação não-atômica | nunca ocorre (mutex) |
| BR6.1 | ordem incorreta | nunca ocorre (ordem hard-coded) |
