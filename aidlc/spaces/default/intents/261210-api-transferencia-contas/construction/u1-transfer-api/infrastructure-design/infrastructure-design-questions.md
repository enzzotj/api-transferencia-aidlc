# Infrastructure Design — Questions (u1-transfer-api)

## Sources

- performance-design (`performance-design.md`)
- security-design (`security-design.md`)
- scalability-design (`scalability-design.md`)
- reliability-design (`reliability-design.md`)
- observability-design (`observability-design.md`)
- logical-components (`logical-components.md`)
- components (`components.md`)
- functional-spec (`functional-spec.md`)
- contract-summary (`contract-summary.md`)

---

## Q1. Ambiente de execução

A. Local — binário Go compilado; sem containers, sem cloud no MVP
X. Other (please specify)

[Answer]: A

---

## Q2. Pipeline de CI

A. go build, go vet, gofmt -l ., golangci-lint run, go test ./... -race -coverprofile
X. Other (please specify)

[Answer]: A

---

## Q3. Deploy

A. Manual pelo desenvolvedor; sem staging/produção provisionado no MVP
X. Other (please specify)

[Answer]: A

---

## Consolidated Summary Confirmation

Resumo antes de gerar os artefatos de Infrastructure Design para u1-transfer-api:

- **Q1:** Binário Go local sem containers
- **Q2:** CI pipeline com build, vet, lint, test -race e cobertura
- **Q3:** Deploy manual no MVP

Does this all look correct before I generate the artifact?

- Looks correct
- Request changes

[Answer]: Looks correct
