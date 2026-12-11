# Performance Requirements (u1-transfer-api)

> Source: `requirements.md` NFR1

| ID | Requisito | Meta | Verificação |
|----|-----------|------|-------------|
| PERF-1 | Taxa de erro < 0,5% / 24h | < 0,5% de respostas 5xx sobre total | Monitoramento manual ou go test de carga |

Sem SLA de latência definido para o MVP (API interna, baixa concorrência esperada).
