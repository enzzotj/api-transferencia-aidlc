# Tech Stack Decisions (u1-transfer-api)

> Source: `requirements.md` C1, C2; `nfr-requirements-questions.md`

| Decisão | Escolha | Justificativa |
|---------|---------|---------------|
| Linguagem | Go (Golang) | Definido em project.md |
| HTTP server | net/http stdlib | Sem dependência externa; suficiente para MVP |
| JSON | encoding/json stdlib | Sem dependência externa |
| Concorrência | sync.Mutex stdlib | ADR-002: mutex global simples |
| UUID | github.com/google/uuid | Padrão da indústria; única dependência externa |
| Armazenamento | map[string]int64 em memória | ADR-001: sem banco de dados no MVP |
| Cobertura | go test -coverprofile | NFR3: 80% de cobertura de linhas |
| Linting | gofmt + golangci-lint | NFR4: code style |
