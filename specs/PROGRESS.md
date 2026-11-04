# PROGRESS — quadro de execução

> **Você (agente) mantém este arquivo.** Marque cada caixa ao concluir. Registre uma linha no Log
> por milestone fechada. Nunca marque por "achar que está pronto": a caixa exige o comando da
> coluna verificação executado com sucesso.

## Status atual

- Milestone atual: **M0**
- Fechadas: —
- `pnpm verify`: não aplicável (repo sem código ainda)

## Milestones

| M | Título | Status | Verificação |
|---|---|---|---|
| M0 | Fundação do repositório | ⬜ aberta | `pnpm verify` + `/health` |
| M1 | Auth, usuários, autorização | ⬜ | `pnpm test` (T-SEC-1/2/5) |
| M2 | CRUD de quiz e editor | ⬜ | `pnpm test` (T-QV-1..4) |
| M3 | Sessão ao vivo: lobby/entrada | ⬜ | `pnpm test` (T-WS-1,2) |
| M4 | Partida ao vivo: jogo | ⬜ | `pnpm test:e2e` (E2E-1,2) |
| M5 | Relatórios e CSV | ⬜ | CSV válido + consistência |
| M6 | Modo assíncrono | ⬜ | `pnpm test:e2e` (E2E-4) |
| M7 | Admin e auditoria | ⬜ | `pnpm test` (audit log) |
| M8 | Polimento, a11y, i18n | ⬜ | axe 0 violações + Lighthouse ≥ 90 |
| M9 | Docker, carga, entrega | ⬜ | `pnpm test:load` (200 jogadores) |

## Checklist detalhado — M0

- [ ] `pnpm-workspace.yaml` + `package.json` raiz com os scripts de `specs/12` §4
- [ ] `tsconfig.base.json` strict + tsconfig por pacote
- [ ] ESLint flat config + Prettier + `.editorconfig` + `.gitignore`
- [ ] `.env.example` completo (`specs/12` §3)
- [ ] `packages/shared`: `constants.ts`, `problem.ts`, `scoring/` + testes (100% cobertura)
- [ ] `packages/db`: config drizzle + `migrate.ts` + `seed.ts` (vazios funcionais)
- [ ] `apps/server`: Fastify + `/health` + error handler `problem+json` + config Zod
- [ ] `apps/web`: Vite + React + TanStack Router (`/` renderiza "ok")
- [ ] `docker/docker-compose.dev.yml` (5432) e `docker-compose.test.yml` (55432)
- [ ] Vitest nos 4 pacotes + `globalSetup` de banco
- [ ] CI GitHub Actions (8 jobs)
- [ ] `pnpm verify` verde

### Checklist fino — M0 (quebre em passos menores conforme trabalhar)

- [ ] (escreva aqui os passos atômicos da sessão atual, um por linha)

---

## Log

| Data | Milestone | Resumo | Commit/tag |
|---|---|---|---|
| 2026-11-03 | — | Especificação inicial criada (spec-kit completo) | — |

## Desvios e decisões tomadas durante a execução

> Toda decisão não prevista vira ADR em `specs/14-decisions-adr.md`. Registre aqui o link/ID e o
> motivo em uma linha.

| Data | ADR | Motivo |
|---|---|---|
| — | — | — |

## Bloqueios conhecidos

| # | Descrição | Precisa de |
|---|---|---|
| 1 | Licença do produto (ADR-0001 está `Proposto`) | decisão do dono antes de publicar o repo |
