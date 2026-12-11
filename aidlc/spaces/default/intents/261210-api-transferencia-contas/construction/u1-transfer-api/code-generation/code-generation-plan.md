# Code Generation Plan — u1-transfer-api

## Summary

**Unit:** u1-transfer-api  
**Language:** Go 1.21+  
**Files:** `main.go` (toda a lógica da API) + `main_test.go` (todos os testes)  
**Test strategy:** Standard (test-after); cobertura ≥ 80% de linhas  
**Adds:** nenhum — todos os elementos foram decididos em etapas anteriores

## Implementation Steps

### PARTE 1: Módulo Go

- [x] **Step 1 — go.mod** (US1.1–US1.5, C1)  
  Criar `go.mod` com `module api-transferencia` e dependência `github.com/google/uuid`

### PARTE 2: main.go — toda a API em um único arquivo

- [x] **Step 2 — Tipos e constantes**
- [x] **Step 3 — AccountRepository**
- [x] **Step 4 — TransferService**
- [x] **Step 5 — RecoverMiddleware**
- [x] **Step 6 — TransferHandler**
- [x] **Step 7 — main()** (FR1.1, entities.md)  
  - Struct `TransferRequest` (from_account_id string, to_account_id string, amount_cents int64)  
  - Struct `TransferResponse` (id string, from_account_id string, to_account_id string, amount_cents int64, timestamp string)  
  - Struct `ErrorResponse` (error string)

- [ ] **Step 3 — AccountRepository** (FR4.1, FR4.2, ADR-001)  
  - `type AccountRepository struct` com `accounts map[string]int64` e `sync.RWMutex`  
  - `NewAccountRepository() *AccountRepository` — seed hardcoded: A=10000, B=10000, C=10000  
  - `GetBalance(id string) (int64, bool)` — retorna saldo e existência  
  - `UpdateBalance(id string, delta int64)` — aplica débito/crédito (chamado com mutex já adquirido)

- [ ] **Step 4 — TransferService** (FR1.2, FR2.1, FR3.1, FR4.1, FR4.2, FR5.1, FR5.2, BR1.1–BR6.1, NFR2, ADR-002)  
  - `type TransferService struct` com `repo *AccountRepository` e `mu sync.Mutex` global  
  - `Transfer(from, to string, amount int64) (*TransferResponse, error)` — implementa a ordem de validação BR6.1:  
    1. BR1.1: campos não-vazios  
    2. BR2.1: from != to  
    3. BR1.2: amount > 0  
    4. BR3.1 + BR3.2: contas existem  
    5. BR4.1: saldo suficiente  
    6. BR5.1: `mu.Lock(); defer mu.Unlock()` — debitar origem, creditar destino  
    7. Retornar TransferResponse com UUID v4 e timestamp UTC

- [ ] **Step 5 — RecoverMiddleware** (OBS-1)  
  - `func recoverMiddleware(next http.Handler) http.Handler` — captura panics → log + 500

- [ ] **Step 6 — TransferHandler** (FR1.1, SEC-2)  
  - `func transferHandler(svc *TransferService) http.HandlerFunc`  
  - Decodifica JSON → chama `svc.Transfer` → mapeia erros para 400/404/422 → serializa resposta

- [ ] **Step 7 — main()** (SEC-4, OBS-2)  
  - Inicializa repo e service  
  - Registra handler em `POST /transfers` com recover middleware  
  - Lê `PORT` via `os.Getenv`, padrão `8080`  
  - `log.Fatalf` em caso de erro de startup

### PARTE 3: main_test.go — todos os testes (test-after)

- [x] **Step 8 — Testes de TransferService**
- [ ] **Step 9 — Verificação de cobertura**  
  Usando `testing` stdlib + `httptest`:  
  - TestTransfer_Success (AC1.1.1) — transferência válida: saldo débito/crédito correto  
  - TestTransfer_AtomicDebitCredit (AC1.1.2) — atomicidade confirmada  
  - TestTransfer_InsufficientBalance (AC1.2.1) — 422, saldo inalterado  
  - TestTransfer_SameAccount (AC1.3.1) — 400  
  - TestTransfer_SourceNotFound (AC1.4.1) — 404  
  - TestTransfer_DestNotFound (AC1.4.2) — 404  
  - TestTransfer_MissingField (AC1.5.1) — 400  
  - TestTransfer_EmptyString (AC1.5.2) — 400  
  - TestTransfer_ZeroAmount (AC1.5.3) — 400  
  - TestTransfer_NegativeAmount (AC1.5.4) — 400  
  - TestTransfer_ConcurrentSafe (NFR2) — 50 goroutines concorrentes; saldo nunca negativo; go test -race

- [ ] **Step 9 — Verificação de cobertura**  
  `go test ./... -race -coverprofile=coverage.out` deve reportar ≥ 80%

## Traceability

| Step | Stories / Requirements |
|------|----------------------|
| 1 | C1 |
| 2 | FR1.1, US1.1 |
| 3 | FR4.1, FR4.2 |
| 4 | FR1.2, FR2.1, FR3.1, FR4.1, FR4.2, FR5.1, FR5.2, NFR2 |
| 5 | OBS-1 |
| 6 | FR1.1, FR5.1, FR5.2 |
| 7 | SEC-4, OBS-2 |
| 8 | US1.1–US1.5, BR1.1–BR6.1, NFR2 |
| 9 | NFR3 |

## Testing Contract

```json
{
  "version": 1,
  "methodology": "test-after",
  "source": "team",
  "ordering": "Implementar cada camada testável (handlers HTTP, lógica de domínio, repositório em memória) e, em seguida, escrever e executar os testes daquela camada antes de avançar à próxima.",
  "scope": "mvp",
  "test_strategy": "standard",
  "project_type": "greenfield",
  "applicable_notes": [
    {
      "layer": "org",
      "text": "We treat tests as a first-class deliverable in every Bolt. The specific\nmethodology (TDD, BDD, ATDD, or classic test-after) is affirmed at\npractices-discovery and recorded in `team.md` under this heading with explicit\n`Methodology` and `Ordering` fields; Code Generation resolves those fields\nindependently from coverage, tooling, and scope notes.\n\nWhen no posture has been affirmed, our default per scope is:\n- **Methodology**: test-after\n- **Ordering**: implement each applicable testable layer, then write and run\n  that layer's tests.\n- `mvp`, `enterprise`, `feature`, `infra` add an 80% line-coverage\n  floor and CI execution before merge.\n- `bugfix`, `security-patch` add a targeted regression for the specific\n  bug/vulnerability and require the existing suite to remain green.\n- `express` uses the Minimal strategy: requirement-driven unit tests (one per\n  requirement, with a happy-path floor per component); existing tests remain\n  green.\n- `poc`, `refactor`, `workshop`, `classic` add no extra new-test floor and require the\n  existing suite to remain green.\n\nThe active `Test Strategy` still applies in every scope and determines test\nvolume/types. Scope floors are additive; they never reduce or replace the\nselected strategy.\n\nBuild and Test verifies defined coverage floors and affirmed quality targets;\nthey may not be weakened to make a step pass.\n\nAffirm a stricter posture in `team.md` if the team commits to one."
    },
    {
      "layer": "team",
      "text": "Tratamos testes como entregável de primeira classe em cada Bolt.\n\n- **Methodology**: test-after\n- **Methodology evidence**: O projeto é greenfield com time solo em MVP; a abordagem test-after permite validar o comportamento real após a implementação sem a sobrecarga de ciclos TDD em um contexto de baixa complexidade regulatória.\n- **Ordering**: Implementar cada camada testável (handlers HTTP, lógica de domínio, repositório em memória) e, em seguida, escrever e executar os testes daquela camada antes de avançar à próxima.\n- **Coverage floor**: 80% de cobertura de linhas, executado em CI antes do merge (escopo `mvp`).\n- **Tooling**: pacote nativo `testing` do Go; `go test ./...` com flag `-coverprofile` para verificação da cobertura.\n- **Scope floor**: regra aditiva do escopo `mvp` — 80% de cobertura de linhas e execução em CI antes do merge."
    }
  ],
  "obligations": {
    "strategy": "standard",
    "strategy_volume": [
      "Five to eight tests per component.",
      "Unit tests plus integration tests for key boundaries.",
      "Add E2E, performance, or security tests when requirements demand them."
    ],
    "scope_floor": [
      "Meet an 80% line-coverage floor.",
      "Run the selected tests in CI before merge."
    ],
    "combination_rule": "Apply every selected-strategy obligation and every scope-floor obligation; neither replaces the other, and a targeted scope regression may add the narrowest necessary test type beyond the strategy default."
  },
  "plan_profile": {
    "methodology": "test-after",
    "runner_step": "Bootstrap the minimal test runner/configuration and record the exact unit-scoped command.",
    "runner_ready_before_first_test": true,
    "testable_layers": [
      "Data model / database behavior",
      "Repository / data access",
      "Business logic",
      "API / endpoint",
      "Frontend behavior"
    ],
    "steps": [
      "Project structure and production configuration skeleton.",
      "Bootstrap the minimal test runner/configuration and record the exact unit-scoped command.",
      "Data model / database behavior - implement.",
      "Data model / database behavior - write and run its tests after implementation.",
      "Repository / data access - implement.",
      "Repository / data access - write and run its tests after implementation.",
      "Business logic - implement.",
      "Business logic - write and run its tests after implementation.",
      "API / endpoint - implement.",
      "API / endpoint - write and run its tests after implementation.",
      "Frontend behavior - implement.",
      "Frontend behavior - write and run its tests after implementation.",
      "Environment/build configuration.",
      "Documentation and traceability."
    ]
  },
  "input_sha256": "sha256:88ac4493d4151c3ce68a356f9d8a35a5ade1365c7ae9cd0208ed0ff9ff944c89",
  "contract_sha256": "sha256:634eb27a45f36ba6d3e75e5a39aaa90efc290b5e9a797f20b006ac7f8750e4b6"
}
```
