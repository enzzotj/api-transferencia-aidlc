# Accessibility Checklist — API de Transferência entre Contas Bancárias

> Referenciado de: wireframes, requirements

## Nota

Esta iniciativa é **API-only** — não há interface de usuário para verificar contra critérios WCAG. As diretrizes de acessibilidade tradicionais (WCAG 2.1 AA) não se aplicam diretamente.

## Considerações de Acessibilidade Aplicáveis

As considerações relevantes para uma API REST são de natureza diferente:

### Mensagens de Erro

- As mensagens de erro são escritas em inglês simples, descritivas e acionáveis (ex: "insufficient balance", "account not found").
- O chamador é responsável por traduzir e apresentar essas mensagens ao usuário final de forma acessível.

### Integração com Sistemas Assistivos

- A API retorna JSON puro sem estruturas aninhadas desnecessárias — fácil de processar por qualquer cliente, incluindo aplicações de tecnologia assistiva.

### Status HTTP Semânticos

- O uso de códigos HTTP semânticos (200, 400, 404, 422) permite que o chamador construa experiências de usuário acessíveis com feedback visual e textual adequado.

## Status: N/A (API-only)

Checklist WCAG 2.1 AA não aplicável a esta iniciativa. Quando um produto com UI consumir esta API, a acessibilidade da UI deve ser verificada naquele produto.
