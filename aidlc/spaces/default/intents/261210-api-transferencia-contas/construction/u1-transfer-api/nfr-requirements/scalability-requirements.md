# Scalability Requirements (u1-transfer-api)

> Source: `requirements.md` NFR2

Escopo MVP: instância única, baixa concorrência. Escalabilidade horizontal não está no escopo.

| ID | Requisito | Implementação |
|----|-----------|---------------|
| SCALE-1 | Suportar múltiplas requisições concorrentes sem corrida de dados | sync.Mutex global serializa operações de transferência |
| SCALE-2 | Sem estado externo (stateless exceto store em memória) | Restart zera o estado; aceitável para MVP |
