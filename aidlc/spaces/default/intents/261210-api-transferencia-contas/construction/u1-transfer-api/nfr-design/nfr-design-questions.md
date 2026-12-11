# NFR Design — Questions (u1-transfer-api)

## Sources

- performance-requirements (`performance-requirements.md`)
- security-requirements (`security-requirements.md`)
- scalability-requirements (`scalability-requirements.md`)
- reliability-requirements (`reliability-requirements.md`)
- observability-requirements (`observability-requirements.md`)
- tech-stack-decisions (`tech-stack-decisions.md`)
- functional-spec (`functional-spec.md`)
- contract-summary (`contract-summary.md`)

---

## Q1. Padrão de performance

A. Comportamento padrão do net/http sem caching; timeout configurável via variável de ambiente (opcional)
X. Other (please specify)

[Answer]: A

---

## Q2. Padrão de segurança

A. Validação completa na boundary HTTP (TransferHandler); sem auth no MVP; PORT via os.Getenv
X. Other (please specify)

[Answer]: A

---

## Q3. Padrão de confiabilidade

A. defer mu.Unlock() garante release do mutex mesmo em panic; verificação de saldo antes do débito
X. Other (please specify)

[Answer]: A

---

## Consolidated Summary Confirmation

Resumo antes de gerar os artefatos de NFR Design para u1-transfer-api:

- **Q1:** net/http padrão sem caching
- **Q2:** Validação na boundary; sem auth; PORT via env
- **Q3:** defer mu.Unlock(); saldo verificado antes do débito

Does this all look correct before I generate the artifact?

- Looks correct
- Request changes

[Answer]: Looks correct
