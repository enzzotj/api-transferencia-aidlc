# Security Design (u1-transfer-api)

> Source: `security-requirements.md` SEC-1–4; `contract-summary.md`

## Pattern: Input Validation at Boundary

Toda validação ocorre em `TransferHandler` antes de qualquer lógica de negócio (SEC-2).

| Controle | Implementação |
|----------|---------------|
| SEC-1: sem autenticação | Nenhum middleware de auth; documentado como out-of-scope |
| SEC-2: validação de input | Handler rejeita campos ausentes, vazios, `amount_cents <= 0` antes de chamar TransferService |
| SEC-3: sem credentials hardcoded | Nenhuma credencial necessária; seed de contas é dado de negócio, não secret |
| SEC-4: PORT via env | `port := os.Getenv("PORT"); if port == "" { port = "8080" }` |

## Escopo de autenticação futuro

Quando autenticação for necessária (pós-MVP), adicionar middleware antes do `TransferHandler` sem alterar a lógica de negócio.
