## O que muda

<!-- Uma frase. O que este PR entrega do ponto de vista de quem usa. -->

## Por quê

<!-- Link para milestone/requisito: M4, R-LIVE-06, specs/07 §2 -->

## Como testei

<!-- Comandos executados e resultado real. Não escreva "testado". -->

```bash
pnpm verify
pnpm test:e2e
```

## Checklist (AGENTS.md §6 — Definição de Pronto)

- [ ] Teste automatizado que falharia se a funcionalidade fosse removida
- [ ] Fluxo exercitado ponta a ponta (e2e ou roteiro manual no Log do PROGRESS.md)
- [ ] Entrada validada com Zod; erros no formato `problem+json`
- [ ] Autorização checada no servidor (não só na UI)
- [ ] Nenhum segredo/gabarito em log, resposta ou frame WS
- [ ] `pnpm verify` verde
- [ ] Specs atualizadas no mesmo commit (se o comportamento mudou)
- [ ] `specs/PROGRESS.md` atualizado

## Riscos / como reverter

<!-- Migração irreversível? Feature flag? Nada? -->
