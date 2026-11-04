# specs/ — Índice da especificação

Esta pasta é a **fonte da verdade** do quaquaquiz. `AGENTS.md` na raiz é o contrato de execução;
aqui está o conteúdo. Numeração = ordem de leitura sugerida.

## Mapa "pergunta → documento"

> ⚠️ **Pivot de 2026-11-03:** o projeto é **um binário único, tudo em memória, quiz em YAML,
> resultado em MD, frontend mobile**. As restrições duras estão em
> [16-project-constraints](16-project-constraints.md) — **leia antes de tudo**. Os docs marcados
> `SUPERADO` são o draft anterior (arquitetura de Postgres) e **não devem ser implementados**.

> **Conjunto vigente da v0:** `16` (restrições) · `02` (arquitetura) · `18` (YAML) · `17`
> (servidor/admin) · `19` (ciclo de vida + resultado MD) · `20` (fluxo do jogador) · `05` + `openapi`
> (HTTP/WS) · `07` (pontuação) · `09` (design) · `11` (testes) · `13` (roadmap) · `21` (decisões).
> **Aposentados** (não implementar): `00`, `01`, `03`, `04`, `06`, `08`, `10`, `12`, `14` (parcial),
> `15` (parcial) e tudo em `archive/`.

| Se você quer saber… | Leia |
|---|---|
| **As restrições duras do projeto (comece aqui)** | [16-project-constraints](16-project-constraints.md) |
| Servidor, painel de admin (token), descoberta de quiz, edição/importação | [17-server-and-admin](17-server-and-admin.md) |
| Formato do arquivo `.qqq.yaml` (schema v0) | [18-quiz-yaml-format](18-quiz-yaml-format.md) |
| Ciclo de vida do quiz (habilitar/iniciar/finalizar) e fluxo do admin | [19-quiz-lifecycle](19-quiz-lifecycle.md) |
| Fluxo do jogador (entrada, lobby, pergunta, placar) | [20-player-flow](20-player-flow.md) |
| **O que falta decidir para construir a v0** | [21-v0-decisions](21-v0-decisions.md) |
| O que é o produto, para quem (draft, aposentado) | ~~00-vision-and-goals~~ |
| Escopo do draft (aposentado) | ~~01-mvp-scope~~ |
| Stack, processos, pastas, deploy | [02-architecture](02-architecture.md) |
| Entidades do draft (aposentado) | ~~03-domain-model~~ |
| DDL do draft (aposentado — sem banco) | ~~04-data-model~~ |
| Endpoints HTTP, payloads, erros | [05-api-rest](05-api-rest.md) + [openapi.yaml](openapi.yaml) |
| Eventos WS vigentes | [05-api-rest](05-api-rest.md) §7 |
| Como os pontos são calculados | [07-scoring](07-scoring.md) |
| Estados de UI (aposentado; ver `20` §3 e `09` §6) | ~~08-ux-flows~~ |
| Tokens de design, componentes, layout | [09-design-system](09-design-system.md) |
| Token de boot, cabeçalhos, anti-vazamento | [17](17-server-and-admin.md) §1 + [05](05-api-rest.md) §2/§7 |
| Estratégia e catálogo de testes | [11-testing](11-testing.md) |
| Build local e CI | [02](02-architecture.md) §3–§4 + [13](13-roadmap.md) §0 |
| Milestones M0–M8 com critérios de aceite | [13-roadmap](13-roadmap.md) |
| ADRs (draft revogado; novos a partir de ADR-0100) | [14-decisions-adr](14-decisions-adr.md) |
| Vocabulário (quiz, run, participant…) | [15-glossary](15-glossary.md) |
| Seu checklist de progresso | [PROGRESS](PROGRESS.md) |
| Referência executável de scoring | [reference/scoring.reference.ts](reference/scoring.reference.ts) (`node specs/reference/verify.ts`) |
| Template de ADR / PR | [templates/adr.md](templates/adr.md) · `.github/pull_request_template.md` |
| Ideias ainda em descoberta (**não normativo**) | [CAPTURE](CAPTURE.md) |

> `CAPTURE.md` é caderno de campo. Nada é implementável até virar `R-xx` num doc numerado.

## Regras de manutenção da spec

1. **Spec e código mudam no mesmo commit.** Mudou comportamento → mudou doc.
2. **Não crie documento novo** se o assunto cabe num existente; prefira estender.
3. Toda decisão arquitetural relevante vira **ADR** numerado em [14](14-decisions-adr.md) —
   formato: contexto, decisão, alternativas, consequências.
4. `openapi.yaml` é **verdade executável**: o servidor é validado contra ele nos testes
   (`specs/11-testing` §4). Divergência = bug.
5. Tabelas SQL em [04](04-data-model.md) são a referência legível; a verdade executável é
   `packages/db/src/schema/*.ts`. Divergência = bug de doc, corrija o doc.

## Convenções de escrita

- Idioma dos docs: **pt-BR**. Identificadores, nomes de coluna, rotas e código: **inglês**.
- Valores travados (números, nomes, portas) aparecem **uma vez** no doc dono e são referenciados
  pelos outros — não duplique números mágicos.
- Todo requisito tem ID (`R-xx`) para ser citável em testes e PRs.
