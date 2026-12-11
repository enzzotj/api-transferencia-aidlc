# Monitoring Design (u1-transfer-api)

> Source: `observability-design.md` OBS-1, OBS-2

## MVP: stderr logging only

| Item | Implementação |
|------|---------------|
| Erros 5xx | `log.Printf` em stderr via recover middleware |
| Startup failure | `log.Fatalf` em stderr → exit code não-zero |
| Métricas | Nenhuma no MVP (Prometheus fora do escopo) |
| Alertas | Manual — operador verifica logs em stderr |

Monitoramento avançado (Prometheus, Grafana, AWS CloudWatch) é pós-MVP.
