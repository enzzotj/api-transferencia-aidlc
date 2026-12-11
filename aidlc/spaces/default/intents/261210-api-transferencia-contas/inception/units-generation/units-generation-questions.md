# Units Generation — Questions

## Sources

- components
- requirements
- stories

---

## Q1. Estratégia de fronteira de Unit

Como agrupar os componentes em units de trabalho?

A. Por feature/domínio — toda a API de transferência em um único unit (AccountRepository + TransferService + TransferHandler + HTTP server)
B. Por camada — uma unit para lógica de domínio, outra para o handler HTTP
C. Por deployment target — um unit por executável implantável
X. Other (please specify)

[Answer]: A

---

## Q2. Granularidade preferida

A. Coarse-grained — um único unit abrangente (MVP; minimiza overhead de coordenação)
B. Fine-grained — múltiplas units pequenas (maior paralelismo potencial)
X. Other (please specify)

[Answer]: A

---

## Q3. Modelo de deployment

A. Monolítico — um único binário Go com tudo incluído
B. Serviços independentes
X. Other (please specify)

[Answer]: A

---

## Consolidated Summary Confirmation

Resumo antes de gerar os artefatos de Units Generation:

- **Q1 — Estratégia:** Por feature/domínio — toda a API em um único unit
- **Q2 — Granularidade:** Coarse-grained — um único unit abrangente
- **Q3 — Deployment:** Monolítico — binário Go único

Does this all look correct before I generate the artifact?

- Looks correct
- Request changes

[Answer]: Looks correct
