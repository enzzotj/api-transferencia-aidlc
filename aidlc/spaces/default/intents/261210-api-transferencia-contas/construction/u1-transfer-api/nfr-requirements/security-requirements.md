# Security Requirements (u1-transfer-api)

> Source: `requirements.md` constraints, `contract-summary.md`

| ID | Requisito | Implementação |
|----|-----------|---------------|
| SEC-1 | Sem autenticação no MVP (chamadores internos confiáveis) | Sem middleware de auth; documentado como out-of-scope |
| SEC-2 | Validar e sanitizar todas as entradas na boundary HTTP | TransferHandler valida todos os campos antes de delegar |
| SEC-3 | Sem credenciais hardcoded no código | Nenhuma credencial necessária (store em memória) |
| SEC-4 | PORT via variável de ambiente | `os.Getenv("PORT")`, default 8080 |
