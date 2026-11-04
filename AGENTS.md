# AGENTS.md — Contrato de execução do quaquaquiz

> **Leia este arquivo inteiro antes de escrever qualquer linha de código.**
> Você é o agente de implementação deste repositório. Este arquivo é o contrato:
> ele diz *o que construir*, *em que ordem*, *com que regras* e *como provar que ficou pronto*.
> Toda especificação detalhada vive em [`specs/`](./specs/INDEX.md). **A spec é a fonte da verdade —
> não esteja com ela; em caso de dúvida, ela ganha do seu instinto.**

---

## 1. Missão

Construir **quaquaquiz**: uma plataforma de quiz *all-in-one* single-tenant, self-hosted, que
permite (a) criar quizzes, (b) rodar partidas **ao vivo** estilo Kahoot (host + jogadores, PIN de
entrada, placar em tempo real) e (c) aplicar quizzes **assíncronos** por link, com relatórios e
exportação de resultados.

Não é um SaaS multi-tenant. Não é um app desktop. É **uma instância web por cliente** (escola,
igreja, empresa), distribuída como uma imagem Docker.

## 2. Ordem de leitura obrigatória

| # | Documento | Por que ler |
|---|-----------|-------------|
| **0** | [`specs/16-project-constraints.md`](./specs/16-project-constraints.md) | **As restrições duras: binário único, tudo em memória, quiz em YAML, resultado em MD, frontend mobile.** Em conflito, este doc vence todos os outros. |
| 1 | [`specs/INDEX.md`](./specs/INDEX.md) | Mapa de tudo que existe e qual doc responde qual pergunta |
| 2 | [`specs/00-vision-and-goals.md`](./specs/00-vision-and-goals.md) · [`specs/01-mvp-scope.md`](./specs/01-mvp-scope.md) | O que entra, o que **não** entra |
| 3 | [`specs/02-architecture.md`](./specs/02-architecture.md) | Stack travada, layout de pastas, processos |
| 4 | [`specs/03-domain-model.md`](./specs/03-domain-model.md) · [`specs/04-data-model.md`](./specs/04-data-model.md) | Entidades, invariantes, schema SQL |
| 5 | [`specs/05-api-rest.md`](./specs/05-api-rest.md) + [`specs/openapi.yaml`](./specs/openapi.yaml) | Contrato HTTP |
| 6 | [`specs/06-realtime-protocol.md`](./specs/06-realtime-protocol.md) | Contrato WebSocket (crítico: não vazar gabarito) |
| 7 | [`specs/07-scoring.md`](./specs/07-scoring.md) | Regra de pontuação — implemente como função pura testada |
| 8 | [`specs/08-ux-flows.md`](./specs/08-ux-flows.md) · [`specs/09-design-system.md`](./specs/09-design-system.md) | Telas, estados, tokens visuais |
| 9 | [`specs/10-security.md`](./specs/10-security.md) | Requisitos não negociáveis |
| 10 | [`specs/11-testing.md`](./specs/11-testing.md) · [`specs/12-dev-environment.md`](./specs/12-dev-environment.md) | Como testar e como rodar |
| 11 | [`specs/13-roadmap.md`](./specs/13-roadmap.md) | **Sua fila de trabalho** (M0 → M9) |
| 12 | [`specs/14-decisions-adr.md`](./specs/14-decisions-adr.md) · [`specs/PROGRESS.md`](./specs/PROGRESS.md) | Decisões já tomadas (não reabra) e seu checklist de progresso |

## 3. Regras de ouro (invioláveis)

1. **Spec primeiro.** Se a spec não cobre algo, você decide — mas **registra** em `specs/14-decisions-adr.md` (ADR numerado) antes de codar. Se a lacuna impedir trabalho (ex.: escolha que muda o schema), pare e pergunte ao humano.
2. **Nunca reabra decisão marcada como `Aceito`** nos ADRs. Reabrir = reescrever a spec inteira.
3. **TDD de verdade.** Para cada milestone: escreva o teste que falha → veja falhar → implemente → veja passar. Não escreva teste depois para "cobrir".
4. **Nunca vaze gabarito.** Nenhuma resposta correta (`isCorrect`, `correctChoiceIds`) pode sair do servidor antes do evento `question_closed`. Isso é bug de segurança, não de UX. Ver `specs/06` §4 e `specs/10` §5.
5. **Servidor é a autoridade de tempo e pontuação.** Cliente só envia `choiceIds` + o servidor mede `elapsedMs` com seu próprio relógio. Nunca confie em timestamp do cliente.
6. **Valide em toda borda** com Zod (`packages/shared`). Tipos TS não são validação.
7. **Migrações são forward-only.** Nunca edite uma migração já commitada; crie uma nova.
8. **Sem segredos no repo.** Nada de chave, senha ou token em código, teste ou fixture. Use `.env` (nunca commitado) e `.env.example`.
9. **Sem dependência nova sem justificativa.** Toda dependência precisa de linha no ADR (o que resolve, por que não stdlib). Prefira o que já está em `specs/02` §3.
10. **Escopo é lei.** Se não está em `specs/01-mvp-scope.md`, não implemente. Anote como ideia em `specs/01` §6 ("backlog pós-MVP").
11. **Deixe o repo sempre verde.** `pnpm verify` precisa passar antes de cada commit. Nunca commite estado quebrado.
12. **Uma milestone por vez.** Não comece M(n+1) com checklist de M(n) incompleto.

## 4. Loop de trabalho (siga sempre)

```
1. Abra specs/PROGRESS.md → ache a primeira milestone com caixas abertas.
2. Leia os docs citados na milestone (não invente; leia).
3. Escreva/atualize o checklist fino da milestone dentro de PROGRESS.md.
4. Para cada item: teste falhando → implementação mínima → refactor.
5. Rode `pnpm verify` (lint + typecheck + test + build).
6. Rode a verificação funcional da milestone (comando descrito nela).
7. Commit Conventional Commits escopado: `feat(scoring): pontos por velocidade`.
8. Marque os checkboxes em PROGRESS.md e registre 1 linha em "Log".
9. Repita até a milestone fechar. Só então vá para a próxima.
```

> ⚠️ **A tabela da §5 é do draft (pnpm/Node) e está em revisão** enquanto a linguagem do binário
> (P-01) não for decidida. O contrato que não muda: existir **um** comando de build que gera **um
> arquivo binário** e um alvo de teste que roda tudo local — sem serviço externo, sem banco.

**Branching:** `main` é protegida por convenção. Trabalhe em `feat/m<N>-<slug>`; merge em `main` só com `pnpm verify` verde e revisão (humano ou agente revisor).

## 5. Comandos (contrato de interface com o dev humano)

Estes comandos **devem existir e funcionar** a partir da raiz — a milestone M0 os cria.
Não renomeie, não mude a semântica:

| Comando | Efeito |
|---|---|
| `pnpm install` | Instala todo o workspace |
| `pnpm dev` | Sobe Postgres (docker) + server (3000) + web (5173) com hot reload |
| `pnpm build` | Build de produção (web → `apps/web/dist`, server → `apps/server/dist`) |
| `pnpm start` | Roda o build de produção (server serve API + SPA + WS em :3000) |
| `pnpm test` | Testes unitários e de integração (Vitest) |
| `pnpm test:e2e` | Playwright (partida ao vivo com 3 jogadores) |
| `pnpm lint` | ESLint + Prettier check |
| `pnpm typecheck` | `tsc --noEmit` em todos os pacotes |
| `pnpm verify` | `lint && typecheck && test && build` — **o portão** |
| `pnpm db:migrate` | Aplica migrações Drizzle |
| `pnpm db:generate` | Gera migração a partir do schema |
| `pnpm db:seed` | Seed de dev (1 admin, 1 host, 2 quizzes demo) |
| `pnpm db:reset` | Drop + migrate + seed (só dev) |

## 6. Definição de Pronto (DoD) — vale para *qualquer* item

Um item só está pronto quando **todos** são verdadeiros:

- [ ] Existe teste automatizado que falharia se a funcionalidade fosse removida (unitário ou integração).
- [ ] A funcionalidade foi exercitada de ponta a ponta (e2e ou script manual registrado no Log do PROGRESS.md).
- [ ] Entrada validada com Zod; erros retornam o formato `problem+json` de `specs/05` §3.
- [ ] Autorização checada no servidor (não só escondida na UI) — ver `specs/10` §4.
- [ ] Nenhum dado sensível em log, resposta ou mensagem WS.
- [ ] `pnpm verify` verde.
- [ ] Docs tocadas foram atualizadas (se você mudou comportamento, a spec muda junto no mesmo commit).
- [ ] PROGRESS.md atualizado.

## 7. Layout do repositório (destino — M0 cria)

```
quaquaquiz/
├── AGENTS.md                 # ESTE arquivo — o único contrato (fonte de verdade de processo)
├── CLAUDE.md                 # ponteiro de 6 linhas para AGENTS.md (harness do Claude Code)
├── README.md                # visão humana + quickstart
├── IDEA.md                  # ideia original (não editar)
├── specs/                   # ← a fonte da verdade
├── apps/
│   ├── server/              # Fastify: REST + WS + estáticos em prod
│   │   └── src/{http,realtime,domain,infra,config}
│   └── web/                 # React 19 + Vite (SPA)
│       └── src/{routes,features,components,lib,styles}
├── packages/
│   ├── shared/              # Zod schemas, tipos WS, scoring puro, constantes
│   └── db/                  # schema Drizzle + migrações + seed
├── e2e/                     # Playwright
├── docker/                  # Dockerfile, compose, Caddyfile
└── scripts/                 # utilitários (reset, load-test k6)
```

## 8. Guardrails de segurança do agente (o que você NÃO faz)

- Não roda `git push --force`, `git reset --hard` em branch compartilhada, nem apaga migrações.
- Não desativa testes, `skip`, `only`, nem afrouxa thresholds de cobertura para "passar".
- Não instala pacote com postinstall suspeito, nem baixa binário de URL não oficial.
- Não cria seed com dados reais de pessoas.
- Não faz chamada de rede externa obrigatória em runtime do app (sem telemetria, sem CDN de fonte, sem Google Fonts) — o alvo é self-hosted possivelmente offline.
- Não imprime `.env` em log/PR.
- Não implementa pagamento, multi-tenant, SSO, app mobile, IA de geração de perguntas (fora do MVP).

## 9. Quando travar

1. Releia a spec do tópico (a resposta quase sempre está lá).
2. Procure em `specs/14-decisions-adr.md` — talvez já foi decidido.
3. **Não bloqueante** → decida, escreva o ADR, siga.
4. **Bloqueante** (muda contrato público, schema ou segurança) → pare e pergunte ao humano com uma pergunta fechada e sua recomendação.
5. Nunca "finja" que passou: se um teste falha por motivo ambiental, reporte o erro exato.

---

## 10. `specs/CAPTURE.md` não é spec

`specs/CAPTURE.md` é o caderno de descoberta (falas do dono do produto, ainda sem requisito).
**Você não implementa nada a partir dele** e não o considera fonte de verdade. Uma ideia só é
acionável quando aparece como `R-xx` num documento numerado de `specs/`. Se encontrar algo lá que
precisa existir, pare e pergunte — não "adiante" a decisão por conta própria.

---

**Comece agora por:** `specs/13-roadmap.md` → milestone **M0**.
