# Scope Definition & Prioritization — Questions

## Sources

- [desc] Initial description: "Construir uma API de transferência entre contas bancárias"
- [scope] Workflow-selected scope: `mvp`.

---

## Q1. [Produto] Qual é a sequência de prioridade para as capacidades do MVP?

As capacidades identificadas até agora são:
- **C1:** Endpoint para realizar transferência entre contas (origem → destino, valor)
- **C2:** Validação de saldo suficiente antes de processar a transferência
- **C3:** Rejeição de transferência quando conta origem = conta destino
- **C4:** Consulta de saldo de uma conta
- **C5:** Listagem de transferências realizadas (histórico em memória)

A. C1 + C2 + C3 são must-have; C4 e C5 são nice-to-have para o MVP
B. Apenas C1 + C2 + C3 — o mínimo para uma transferência válida
C. Todas as 5 capacidades são must-have para o MVP
D. Prioridade diferente — especifique em Other
X. Other (please specify)

[Answer]: B

---

## Q2. [Produto] Há capacidades explicitamente fora do MVP que devem ser documentadas?

Além do já confirmado (sem interface web/mobile, sem transferências externas):

A. Estorno/cancelamento de transferências — fora do MVP
B. Autenticação de chamadores (API keys, JWT) — fora do MVP (implementada pelo chamador)
C. Persistência em banco de dados — fora do MVP
D. Todas as três acima estão fora do MVP
E. Apenas algumas — especifique em Other
X. Other (please specify)

[Answer]: D

---

## Consolidated Summary Confirmation

Resumo das respostas antes de gerar os artefatos:

- **Q1 — Prioridade de capacidades:** Apenas C1 (realizar transferência) + C2 (validar saldo) + C3 (rejeitar mesma conta) são must-have no MVP; consulta de saldo e histórico ficam fora
- **Q2 — Fora do MVP:** Estorno/cancelamento, autenticação de chamadores e persistência em banco de dados estão todos explicitamente fora do MVP

Does this all look correct before I generate the artifact?

- Looks correct
- Request changes

[Answer]: Looks correct

