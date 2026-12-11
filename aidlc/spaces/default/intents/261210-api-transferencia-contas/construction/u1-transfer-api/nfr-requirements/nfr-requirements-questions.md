# NFR Requirements — Questions (u1-transfer-api)

## Sources

- requirements (`requirements.md`)
- functional-spec (`functional-spec.md`)
- contract-summary (`contract-summary.md`)

---

## Q1. Performance: taxa de erro

A. Taxa de erro < 0,5% por 24h (NFR1) — medida por testes de carga ou monitoramento manual
X. Other (please specify)

[Answer]: A

---

## Q2. Consistência sob concorrência

A. mutex global via sync.Mutex (NFR2, BR5.1) — go test -race valida ausência de race conditions
X. Other (please specify)

[Answer]: A

---

## Q3. Cobertura de testes

A. >= 80% de cobertura de linhas; go test ./... -coverprofile (NFR3)
X. Other (please specify)

[Answer]: A

---

## Q4. Linting e formatação

A. gofmt -l . retorna vazia; golangci-lint run passa (NFR4)
X. Other (please specify)

[Answer]: A

---

## Q5. Stack tecnológico

A. Go stdlib (net/http, encoding/json, sync); uuid externo (github.com/google/uuid); sem banco de dados
X. Other (please specify)

[Answer]: A

---

## Consolidated Summary Confirmation

Resumo antes de gerar os artefatos de NFR Requirements para u1-transfer-api:

- **Q1:** Taxa de erro < 0,5% / 24h (NFR1)
- **Q2:** Mutex global + go test -race (NFR2)
- **Q3:** Cobertura >= 80% linhas (NFR3)
- **Q4:** gofmt + golangci-lint (NFR4)
- **Q5:** Go stdlib + uuid, sem banco

Does this all look correct before I generate the artifact?

- Looks correct
- Request changes

[Answer]: Looks correct
