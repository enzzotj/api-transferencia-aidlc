# Contract Design — Questions

## Sources

- unit-of-work (`unit-of-work.md`)
- unit-of-work-dependency (`unit-of-work-dependency.md`)
- components (`components.md`)
- requirements (`requirements.md`)

---

## Q1. API externa exposta

Qual unit expõe uma API consumida fora do sistema?

A. U1 `u1-transfer-api` expõe `POST /transfers` consumida por sistemas internos chamadores (backend-to-backend)
B. Nenhum unit expõe API externa
X. Other (please specify)

[Answer]: A

---

## Q2. Mecanismo de integração

A. REST/HTTP síncrono com JSON
B. Eventos assíncronos
C. gRPC
X. Other (please specify)

[Answer]: A

---

## Q3. Ownership da especificação

A. U1 `u1-transfer-api` é dono da especificação (único unit, único dono)
X. Other (please specify)

[Answer]: A

---

## Q4. Política de breaking changes

A. SemVer implícito — sem prefixo de versão no path no MVP; breaking changes requerem novo major
B. Versionamento explícito no path (ex: /v1/transfers)
X. Other (please specify)

[Answer]: A

---

## Q5. Comportamento de erro e timeout

A. Sem retry na API (responsabilidade do chamador); timeouts definidos pelo chamador; sem circuit breaker no MVP
B. Retry automático com backoff
X. Other (please specify)

[Answer]: A

---

## Consolidated Summary Confirmation

Resumo antes de gerar o Contract Summary:

- **Q1:** U1 expõe `POST /transfers` para consumidores externos (backend-to-backend)
- **Q2:** REST/HTTP síncrono com JSON
- **Q3:** U1 é dono da especificação
- **Q4:** SemVer implícito, sem versão no path no MVP
- **Q5:** Sem retry/circuit breaker no MVP; timeouts sob responsabilidade do chamador

Does this all look correct before I generate the artifact?

- Looks correct
- Request changes

[Answer]: Looks correct
