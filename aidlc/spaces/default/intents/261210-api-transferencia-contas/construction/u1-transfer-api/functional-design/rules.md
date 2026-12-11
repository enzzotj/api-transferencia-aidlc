# Functional Design — Business Rules (u1-transfer-api)

```yaml
rules:
  - id: BR1.1
    statement: Campos obrigatórios devem estar presentes e não-vazios.
    category: validation
    applies_to: TransferRequest
    trigger: POST /transfers
    logic: IF from_account_id is empty OR to_account_id is empty OR amount_cents is missing THEN reject
    violation: 400 Bad Request, {"error": "<field> is required"}
    source: FR5.1

  - id: BR1.2
    statement: amount_cents deve ser maior que zero.
    category: validation
    applies_to: TransferRequest
    trigger: POST /transfers
    logic: IF amount_cents <= 0 THEN reject
    violation: 400 Bad Request, {"error": "amount must be greater than zero"}
    source: FR5.2

  - id: BR2.1
    statement: Conta de origem e destino devem ser distintas.
    category: constraint
    applies_to: TransferRequest
    trigger: POST /transfers
    logic: IF from_account_id == to_account_id THEN reject
    violation: 400 Bad Request, {"error": "source and destination accounts must differ"}
    source: FR3.1

  - id: BR3.1
    statement: Conta de origem deve existir.
    category: validation
    applies_to: Account
    trigger: POST /transfers
    logic: IF AccountRepository.find(from_account_id) == nil THEN reject
    violation: 404 Not Found, {"error": "account not found: <id>"}
    source: FR4.1

  - id: BR3.2
    statement: Conta de destino deve existir.
    category: validation
    applies_to: Account
    trigger: POST /transfers
    logic: IF AccountRepository.find(to_account_id) == nil THEN reject
    violation: 404 Not Found, {"error": "account not found: <id>"}
    source: FR4.2

  - id: BR4.1
    statement: Saldo da conta de origem deve ser suficiente.
    category: constraint
    applies_to: Account
    trigger: POST /transfers
    logic: IF from_account.balance_cents < amount_cents THEN reject
    violation: 422 Unprocessable Entity, {"error": "insufficient balance"}
    source: FR2.1

  - id: BR5.1
    statement: Débito e crédito são atômicos sob mutex global.
    category: constraint
    applies_to: AccountRepository
    trigger: POST /transfers (after all validations pass)
    logic: acquire mutex; debit from_account; credit to_account; release mutex
    violation: operação nunca parcialmente aplicada
    source: FR1.2, NFR2

  - id: BR6.1
    statement: Ordem de validação obrigatória.
    category: policy
    applies_to: TransferService
    trigger: POST /transfers
    logic: validate BR1.1 -> BR2.1 -> BR1.2 -> BR3.1 -> BR3.2 -> BR4.1 -> BR5.1
    violation: primeira regra violada encerra o processamento
    source: stories.md (Dependências e Ordem de Validação)
```

## Rules Summary

| ID | Categoria | Violação |
|----|-----------|---------|
| BR1.1 | validation | 400 — campo ausente/vazio |
| BR1.2 | validation | 400 — amount <= 0 |
| BR2.1 | constraint | 400 — mesma conta |
| BR3.1 | validation | 404 — origem não encontrada |
| BR3.2 | validation | 404 — destino não encontrado |
| BR4.1 | constraint | 422 — saldo insuficiente |
| BR5.1 | constraint | atomicidade garantida por mutex |
| BR6.1 | policy | ordem: campos → from!=to → amount>0 → conta existe → saldo |
