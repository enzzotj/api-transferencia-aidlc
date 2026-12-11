# Functional Design — Questions (u1-transfer-api)

## Sources

- unit-of-work (`unit-of-work.md`)
- requirements (`requirements.md`)
- components (`components.md`)

---

## Q1. Modelos de entidade necessários

A. Account (id, balance_cents) e TransferRecord (id, from, to, amount, timestamp)
X. Other (please specify)

[Answer]: A

---

## Q2. Regras de negócio e ordem de validação

A. BR1.1 campos, BR1.2 amount>0, BR2.1 from!=to, BR3.1 origem existe, BR3.2 destino existe, BR4.1 saldo, BR5.1 atomicidade (mutex), BR6.1 ordem obrigatória
X. Other (please specify)

[Answer]: A

---

## Q3. Comportamento de erro por regra

A. 400 para BR1.1/BR1.2/BR2.1, 404 para BR3.1/BR3.2, 422 para BR4.1
X. Other (please specify)

[Answer]: A

---

## Consolidated Summary Confirmation

Resumo antes de gerar os artefatos de Functional Design para u1-transfer-api:

- **Q1:** Entidades Account e TransferRecord
- **Q2:** 8 regras de negócio com ordem de validação obrigatória
- **Q3:** 400/404/422 mapeados por categoria de erro

Does this all look correct before I generate the artifact?

- Looks correct
- Request changes

[Answer]: Looks correct
