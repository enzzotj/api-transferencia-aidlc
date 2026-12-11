# Delivery Planning — Questions

## Sources

- requirements (`requirements.md`)
- components (`components.md`)
- unit-of-work (`unit-of-work.md`)
- unit-of-work-dependency (`unit-of-work-dependency.md`)
- unit-of-work-story-map (`unit-of-work-story-map.md`)
- contract-summary (`contract-summary.md`)

---

## Q1. O que construir primeiro?

A. Uma fatia fina ponta-a-ponta que prove que tudo se encaixa (walking skeleton — menor fatia funcional que demonstra o endpoint real funcionando com request → lógica → resposta)
B. A parte mais arriscada
C. A parte mais valiosa
X. Other (please specify)

[Answer]: A

---

## Q2. Scoring formal?

A. Não — com apenas 1 Unit, ranking não é necessário
B. Sim — WSJF
X. Other (please specify)

[Answer]: A

---

## Q3. Tamanho do Bolt?

Um Bolt (passe completo de Construction = design + código + testes) é a unidade de entrega da fase de Construction.

A. 1 Bolt = 1 Unit (todo o escopo em um único Bolt)
B. Múltiplos Bolts menores
X. Other (please specify)

[Answer]: A

---

## Q4. Execução paralela?

A. Serial — 1 Bolt, execução sequencial
B. Paralela
X. Other (please specify)

[Answer]: A

---

## Q5. Dependências externas?

A. Nenhuma — a API é autossuficiente (memória, sem banco, sem serviços externos)
B. Sim, existem dependências externas
X. Other (please specify)

[Answer]: A

---

## Q6. Maior preocupação?

A. Consistência sob concorrência (mutex global — NFR2) — endereçado por design; prioridade de teste
B. Cobertura de testes >= 80%
C. Outra
X. Other (please specify)

[Answer]: A

---

## Q7. Verification command

Qual comando executar para verificar cada Unit/Bolt concluído?

A. `go test ./... -race -coverprofile=coverage.out && go tool cover -func=coverage.out`
B. Outro comando
X. Other (please specify)

[Answer]: A

---

## Consolidated Summary Confirmation

Resumo antes de gerar os artefatos de Delivery Planning:

- **Q1:** Walking skeleton — 1 Bolt cobrindo U1 completo
- **Q2:** Sem scoring formal (1 Unit)
- **Q3:** 1 Bolt = U1 inteiro
- **Q4:** Serial
- **Q5:** Nenhuma dependência externa
- **Q6:** Foco em concorrência (NFR2) e cobertura 80%
- **Q7:** `go test ./... -race -coverprofile=coverage.out && go tool cover -func=coverage.out`

Does this all look correct before I generate the artifact?

- Looks correct
- Request changes

[Answer]: Looks correct
