# CLAUDE.md

Ver **[`AGENTS.md`](./AGENTS.md)** — é o contrato de execução deste repositório (missão, regras,
loop de trabalho, comandos, DoD). A especificação detalhada está em
**[`specs/INDEX.md`](./specs/INDEX.md)**.

Resumo operacional:

1. Leia `AGENTS.md` inteiro e `specs/INDEX.md`.
2. Abra `specs/PROGRESS.md` e `specs/13-roadmap.md`; trabalhe a milestone aberta, em ordem.
3. TDD sempre; `pnpm verify` verde antes de cada commit.
4. Nunca exponha o gabarito (`isCorrect`) ao cliente antes de `question_closed`.
5. Decisão nova não prevista na spec → ADR em `specs/14-decisions-adr.md`.
