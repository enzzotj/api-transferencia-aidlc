# Observability Requirements (u1-transfer-api)

> Source: MVP scope — observabilidade mínima

| ID | Requisito | Implementação |
|----|-----------|---------------|
| OBS-1 | Log de erros inesperados (5xx) em stderr | log.Printf para erros de decode e panics recuperados |
| OBS-2 | Código de saída não-zero em falha de startup | log.Fatalf quando porta não disponível |

Métricas avançadas (Prometheus, tracing) fora do escopo do MVP.
