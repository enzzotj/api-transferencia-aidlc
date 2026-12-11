# Unit Test Instructions — u1-transfer-api

## Test Command

```bash
go test ./... -race -coverprofile=coverage.out && go tool cover -func=coverage.out
```

## Coverage Requirement

≥ 80% de cobertura de linhas (NFR3).

## Test Files

- `main_test.go` — todos os testes unitários e de concorrência (package `main`)

## Running Tests

```bash
# Instalar dependências
go mod tidy

# Rodar todos os testes com detector de race conditions
go test ./... -race

# Rodar com cobertura
go test ./... -race -coverprofile=coverage.out
go tool cover -func=coverage.out

# Rodar testes verbosamente
go test ./... -v -race
```

## Test Strategy

**Standard + test-after.** Para cada camada:
1. Implementar a camada (AccountRepository, TransferService, HTTP handler)
2. Escrever os testes daquela camada
3. Verificar cobertura antes de avançar

## Test Cases Required

| Test | AC / NFR | Tipo |
|------|----------|------|
| TestTransfer_Success | AC1.1.1 | unit |
| TestTransfer_AtomicDebitCredit | AC1.1.2 | unit |
| TestTransfer_InsufficientBalance | AC1.2.1 | unit |
| TestTransfer_SameAccount | AC1.3.1 | unit |
| TestTransfer_SourceNotFound | AC1.4.1 | unit |
| TestTransfer_DestNotFound | AC1.4.2 | unit |
| TestTransfer_MissingField | AC1.5.1 | unit |
| TestTransfer_EmptyString | AC1.5.2 | unit |
| TestTransfer_ZeroAmount | AC1.5.3 | unit |
| TestTransfer_NegativeAmount | AC1.5.4 | unit |
| TestTransfer_ConcurrentSafe | NFR2 | concurrency |
