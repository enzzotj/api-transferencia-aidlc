# Scalability Design (u1-transfer-api)

> Source: `scalability-requirements.md` SCALE-1–2; `reliability-requirements.md`

## Pattern: Single-instance with Global Mutex

Escopo MVP: instância única. Nenhuma escalabilidade horizontal prevista.

| Decisão | Valor |
|---------|-------|
| Concorrência | `sync.Mutex` global em `TransferService`; serializa todas as transferências |
| Estado compartilhado | `map[string]int64` protegido pelo mutex |
| Escalabilidade futura | Para múltiplas instâncias, substituir por banco de dados com transações; mutex global não é adequado para escala horizontal |
