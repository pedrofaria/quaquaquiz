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

## Modo de trabalho (acordado com o dono do produto)

**Incremental, mensagem por mensagem.** A cada fala do dono:

1. Registro literal em `CAPTURE` com `C-nn` + tag.
2. Se o assunto já estiver concreto o suficiente, **atualizo/crio o doc numerado correspondente no
   mesmo turno** (não espero "consolidar tudo").
3. Se o assunto é novo e não cabe em nenhum doc `00..15`, **crio um doc novo** com o próximo número
   livre e registro no `INDEX.md`.
4. Respondo sempre com: **o que mudei** (arquivo por arquivo, em uma linha cada) + **o que ficou em
   aberto**. Sem resumo longo do que já está escrito.
5. Contradições aparecem nas duas pontas (`C-nn` ↔ `CS-nn`); o draft cede.

Regra de ouro: **nunca inventar detalhe que não foi dito.** Lacuna fica marcada como `⏳ pendente`
na tabela do doc, não preenchida por dedução.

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
