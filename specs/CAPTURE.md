# CAPTURE — descoberta bruta (NÃO NORMATIVO)

> **Este arquivo não é spec.** O agente implementador **não** constrói nada a partir daqui.
> É o caderno de campo: o que o humano disse, na ordem em que disse, antes de virar requisito.
>
> Fluxo: `CAPTURE` → consolidação → promove para `specs/00..15` (com ID `R-xx`) → vira contrato.
> Uma entrada só morre daqui quando existe um documento numerado que a contém (ou um ADR que a
> rejeita).

## Fase atual

**Fase 1 — Descoberta abstrata.** O dono do produto fala em alto nível; ninguém escreve requisito
ainda. Objetivo desta fase: entender *o problema, o público e o formato* — não a solução.

## Convenções de captura

- Cada ideia recebe `C-nn` (sequencial), com a data e uma tag de área.
- Tags: `[visão]` `[público]` `[escopo]` `[fora]` `[stack]` `[ux]` `[dados]` `[negócio]` `[risco]`.
- Ideia **não** é requisito: só vira `R-xx` na consolidação.
- Se uma fala contradiz o draft atual, registre nos dois lados ("CS-nn" = contradição/estado a
  revisar do draft) — o draft cede, a fala mais recente vence.
- Nada de "eu acho que você quis dizer" — a captura é literal, com minhas perguntas de
  esclarecimento separadas em `Perguntas em aberto`.

## Captura

| # | Data | Tag | Fala / ideia |
|---|---|---|---|
| C-01 | 2026-11-03 | [visão] | Projeto "quaquaquiz": "All in one quiz platform" (IDEA.md). |

## Draft atual — o que está sendo questionado

O `specs/` como está é um **draft de organização**. Estas escolhas foram tomadas por delegação
("proponha") e ficam em revisão durante esta fase:

| ID | Assunção do draft | Status |
|---|---|---|
| CS-01 | MVP = quiz ao vivo (Kahoot-like) + assíncrono + relatórios | a validar |
| CS-02 | Stack TypeScript/Fastify/React/Postgres, 1 processo | a validar |
| CS-03 | Single-tenant, self-hosted, Docker | a validar |
| CS-04 | Sem contas para jogador (PIN + apelido); login só host/admin | a validar |
| CS-05 | pt-BR apenas; acessibilidade AA | a validar |
| CS-06 | Licença AGPL-3.0 | **bloqueio aberto** |

## Perguntas em aberto

> Só o que realmente muda o rumo. Não interrompo a fala para perguntar coisas que o próprio
> discurso vai responder.

_(nenhuma ainda)_
