# User Stories — API de Transferência entre Contas Bancárias

> Referenciado de: requirements, personas

---

## US1.1 — Realizar transferência bem-sucedida

**Como** Sistema Chamador Interno,
**quero** enviar uma requisição de transferência com conta de origem, conta de destino e valor em centavos,
**para que** o valor seja debitado da conta de origem e creditado na conta de destino de forma atômica.

**Prioridade:** Must Have
**Rastreia:** FR1, FR1.1, FR1.2

**Critérios de aceite:**

AC1.1.1 — Transferência válida com saldo suficiente
```
Given conta "A" com saldo 15000 centavos e conta "B" com saldo 0 centavos
When POST /transfers com {"from_account_id": "A", "to_account_id": "B", "amount_cents": 10000}
Then status 200 OK
And response body contém {"id": <uuid-ou-string>, "from_account_id": "A", "to_account_id": "B", "amount_cents": 10000, "timestamp": <RFC3339-UTC>}
And saldo("A") == 5000 e saldo("B") == 10000
```

AC1.1.2 — Idempotência de débito/crédito (atomicidade)
```
Given conta "A" com saldo 10000 e conta "B" com saldo 0
When a transferência de 10000 é concluída com sucesso
Then saldo("A") == 0 e saldo("B") == 10000 (nunca um estado intermediário visível externamente)
```

---

## US1.2 — Rejeitar transferência por saldo insuficiente

**Como** Sistema Chamador Interno,
**quero** receber uma resposta de erro quando o saldo da conta de origem for insuficiente,
**para que** o meu produto possa informar ao usuário final que a operação não pode ser realizada.

**Prioridade:** Must Have
**Rastreia:** FR2, FR2.1

**Critérios de aceite:**

AC1.2.1 — Saldo insuficiente
```
Given conta "A" com saldo 5000 centavos
When POST /transfers com {"from_account_id": "A", "to_account_id": "B", "amount_cents": 10000}
Then status 422 Unprocessable Entity
And response body contém mensagem descritiva (ex: "insufficient balance")
And saldo("A") == 5000 (nenhuma alteração)
```

---

## US1.3 — Rejeitar transferência para a mesma conta

**Como** Sistema Chamador Interno,
**quero** receber um erro quando origem e destino são a mesma conta,
**para que** não haja transferências de uma conta para ela mesma que geram ruído nos registros.

**Prioridade:** Must Have
**Rastreia:** FR3, FR3.1

**Critérios de aceite:**

AC1.3.1 — Mesma conta
```
Given qualquer conta válida "A"
When POST /transfers com {"from_account_id": "A", "to_account_id": "A", "amount_cents": 1000}
Then status 400 Bad Request
And response body contém mensagem descritiva (ex: "source and destination accounts must differ")
```

---

## US1.4 — Rejeitar transferência com conta inexistente

**Como** Sistema Chamador Interno,
**quero** receber um erro 404 quando uma das contas não existir,
**para que** meu produto saiba distinguir entre erro de negócio (saldo) e erro de dados (conta inválida).

**Prioridade:** Must Have
**Rastreia:** FR4, FR4.1, FR4.2

**Critérios de aceite:**

AC1.4.1 — Conta de origem inexistente
```
Given que a conta "INEXISTENTE" não existe no sistema
When POST /transfers com {"from_account_id": "INEXISTENTE", "to_account_id": "B", "amount_cents": 1000}
Then status 404 Not Found
And response body contém mensagem descritiva
```

AC1.4.2 — Conta de destino inexistente
```
Given conta "A" válida com saldo suficiente e conta "INEXISTENTE" não existe
When POST /transfers com {"from_account_id": "A", "to_account_id": "INEXISTENTE", "amount_cents": 1000}
Then status 404 Not Found
```

---

## US1.5 — Rejeitar requisição com campos inválidos

**Como** Sistema Chamador Interno,
**quero** receber um erro 400 imediatamente quando a requisição tiver campos ausentes, vazios ou valor inválido,
**para que** eu detecte bugs de integração o mais cedo possível, sem consumir lógica de negócio.

**Prioridade:** Must Have
**Rastreia:** FR5, FR5.1, FR5.2

**Critérios de aceite:**

AC1.5.1 — Campo obrigatório ausente
```
Given uma requisição sem o campo "amount_cents"
When POST /transfers
Then status 400 Bad Request
And response body identifica o campo ausente
```

AC1.5.2 — Campo com string vazia
```
Given {"from_account_id": "", "to_account_id": "B", "amount_cents": 1000}
When POST /transfers
Then status 400 Bad Request
```

AC1.5.3 — Valor zero
```
Given {"from_account_id": "A", "to_account_id": "B", "amount_cents": 0}
When POST /transfers
Then status 400 Bad Request
And response body contém mensagem descritiva (ex: "amount must be greater than zero")
```

AC1.5.4 — Valor negativo
```
Given {"from_account_id": "A", "to_account_id": "B", "amount_cents": -500}
When POST /transfers
Then status 400 Bad Request
```

---

## Dependências e Ordem de Validação

Quando múltiplas condições de erro se aplicam, a API valida nesta precedência:
1. Campos obrigatórios ausentes ou inválidos (400) — FR5
2. `from_account_id == to_account_id` (400) — FR3
3. Valor zero ou negativo (400) — FR5
4. Conta de origem ou destino inexistente (404) — FR4
5. Saldo insuficiente (422) — FR2

(Esta ordem resolve o finding R-01 do review de requirements-analysis.)

---

## INVEST Compliance

| Story | I | N | V | E | S | T |
|---|---|---|---|---|---|---|
| US1.1 | ✓ | ✓ | ✓ | ✓ | ✓ | ✓ |
| US1.2 | ✓ | ✓ | ✓ | ✓ | ✓ | ✓ |
| US1.3 | ✓ | ✓ | ✓ | ✓ | ✓ | ✓ |
| US1.4 | ✓ | ✓ | ✓ | ✓ | ✓ | ✓ |
| US1.5 | ✓ | ✓ | ✓ | ✓ | ✓ | ✓ |
