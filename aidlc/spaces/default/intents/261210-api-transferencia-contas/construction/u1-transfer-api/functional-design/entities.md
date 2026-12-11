# Functional Design — Entities (u1-transfer-api)

> Derivado de: `unit-of-work` (u1-transfer-api), `components` (TransferHandler, TransferService, AccountRepository, TransferRecord), `requirements` (FR1–FR5, NFR2)

```yaml
entities:
  - name: Account
    description: Conta bancária com saldo em memória.
    attributes:
      - name: id
        type: string
        required: true
        unique: true
        constraints: non-empty
      - name: balance_cents
        type: int64
        required: true
        constraints: ">= 0"
    entity_constraints:
      - balance never goes negative (enforced by TransferService before debit)

  - name: TransferRecord
    description: Registro imutável de uma transferência aprovada.
    attributes:
      - name: id
        type: string
        required: true
        unique: true
        description: UUID v4 gerado no momento da transferência
      - name: from_account_id
        type: string
        required: true
      - name: to_account_id
        type: string
        required: true
      - name: amount_cents
        type: int64
        required: true
        constraints: "> 0"
      - name: timestamp
        type: datetime (RFC3339 UTC)
        required: true

relationships:
  - from: TransferRecord
    to: Account
    cardinality: many-to-one
    direction: TransferRecord -> Account (from_account_id, to_account_id)
```

## Summary

Duas entidades: `Account` (store em memória) e `TransferRecord` (resultado da operação). Nenhuma persistência externa.
