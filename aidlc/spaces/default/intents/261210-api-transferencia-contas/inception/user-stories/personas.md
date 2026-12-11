# Personas — API de Transferência entre Contas Bancárias

> Referenciado de: requirements

## Persona 1: Sistema Chamador Interno

**Nome:** Sistema Chamador Interno
**Papel:** Serviço backend da organização que consome a API de transferência para executar operações financeiras internas em nome de um fluxo de negócio.

**Objetivos:**
- Executar transferências entre contas de forma confiável e com resposta determinística
- Receber erros claros e específicos quando a transferência não puder ser realizada
- Operar sem gerenciar autenticação com esta API (isso é responsabilidade do chamador)

**Dores atuais:**
- Não existe mecanismo de transferência entre contas — o produto dependente está bloqueado
- Sem uma API clara, o chamador não sabe qual erro retornar ao usuário final quando a transferência falha

**Contexto técnico:**
- Backend Go ou outra linguagem; chama a API via HTTP REST
- Envia requisições com `from_account_id`, `to_account_id` e `amount_cents`
- Espera respostas JSON com status HTTP padrão e mensagens de erro legíveis

**Frequência de uso:** Conforme necessidade do produto dependente — pode ser uma chamada por transação do usuário final

**Prioridade:** Única persona do MVP (todos os requisitos são para esta persona)
