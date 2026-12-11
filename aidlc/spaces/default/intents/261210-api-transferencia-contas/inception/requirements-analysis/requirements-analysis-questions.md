# Requirements Analysis — Questions

## Sources

- intent-statement
- scope-document
- team-practices

---

## Q1. [Produto] Como as contas bancárias são identificadas na API?

O identificador de conta é o que o chamador envia para especificar origem e destino da transferência.

A. String arbitrária (ex: "conta-123", "acc_abc") — sem formato imposto
B. UUID v4 (ex: "550e8400-e29b-41d4-a716-446655440000")
C. Número inteiro positivo (ex: 1, 2, 42)
D. Número de conta bancária formatado (ex: "0001-2345-6")
E. Não definido — a API deve aceitar qualquer string não-vazia
X. Other (please specify)

[Answer]: A

---

## Q2. [Produto] Qual é a representação do valor monetário nas transferências?

A. Número de ponto flutuante (float64) — ex: 100.50
B. Inteiro em centavos (int64) — ex: 10050 representa R$ 100,50
C. String com até 2 casas decimais — ex: "100.50"
D. Não definido ainda
X. Other (please specify)

[Answer]: B

---

## Q3. [Produto] O que acontece quando o valor da transferência é zero ou negativo?

A. A API rejeita com 400 Bad Request — valor deve ser positivo e maior que zero
B. Zero é rejeitado; negativos são silenciosamente ignorados
C. Ambos são aceitos (a API não valida o valor mínimo)
D. Não definido ainda
X. Other (please specify)

[Answer]: A

---

## Q4. [Produto] Como a API deve se comportar em requisições concorrentes à mesma conta?

Duas transferências simultâneas debitando a mesma conta de origem podem causar race condition com armazenamento em memória.

A. Mutex/lock simples — a API serializa operações que tocam a mesma conta (pode reduzir throughput)
B. Aceitar race condition no MVP — armazenamento em memória não garante consistência sob concorrência
C. Não definido — será decidido em Domain Design
D. Não é relevante para o MVP (uso esperado é de baixa concorrência)
X. Other (please specify)

[Answer]: A

---

## Consolidated Summary Confirmation

Resumo das respostas antes de gerar os requisitos:

- **Q1 — Identificador de conta:** String arbitrária não-vazia, sem formato imposto
- **Q2 — Valor monetário:** Inteiro em centavos (int64) — 10050 representa R$ 100,50
- **Q3 — Valor zero/negativo:** Rejeitado com 400 Bad Request; valor deve ser positivo e maior que zero
- **Q4 — Concorrência:** Mutex/lock simples — a API serializa operações na mesma conta

Does this all look correct before I generate the artifact?

- Looks correct
- Request changes

[Answer]: Looks correct
