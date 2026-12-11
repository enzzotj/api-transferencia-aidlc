# CI/CD Pipeline (u1-transfer-api)

> Source: `requirements.md` NFR3, NFR4; `tech-stack-decisions.md` (nfr-requirements); `team.md` Testing Posture

## Pipeline de CI (GitHub Actions)

```yaml
name: CI
on: [push, pull_request]
jobs:
  build-and-test:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4

      - name: Set up Go
        uses: actions/setup-go@v5
        with:
          go-version: '>=1.21'

      - name: Install golangci-lint
        run: go install github.com/golangci/golangci-lint/cmd/golangci-lint@v1.57.2

      - name: Build
        run: go build ./...

      - name: Vet
        run: go vet ./...

      - name: Format check
        run: test -z "$(gofmt -l .)"

      - name: Lint
        run: golangci-lint run

      - name: Test with race detector and coverage
        run: go test ./... -race -coverprofile=coverage.out

      - name: Coverage check (>= 80%)
        run: |
          PCT=$(go tool cover -func=coverage.out | tail -1 | awk '{gsub(/%/,"",$NF); print $NF}')
          echo "Total coverage: ${PCT}%"
          if [ "$(echo "${PCT} >= 80" | bc)" != "1" ]; then
            echo "Coverage ${PCT}% is below the 80% threshold"
            exit 1
          fi
```

## Deploy

Deploy manual no MVP: `go build -o api . && PORT=8080 ./api`. Sem pipeline de CD automatizado até que ambiente de staging seja provisionado.
