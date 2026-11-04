# 11 — Estratégia de testes

> ⚠️ **SUPERADO pelo pivot de 2026-11-03** (`specs/16-project-constraints.md`): binário único,
> tudo em memória, quiz em YAML, resultado em MD. Não implemente este documento; ele será
> reescrito. Ver `CAPTURE` C-02…C-07.


Princípio: **teste o comportamento, não a implementação**; e todo bug corrigido nasce com um teste
que falharia antes do fix (regressão).

## 1. Pirâmide adotada

| Camada | Ferramenta | O que cobre | Onde vive |
|---|---|---|---|
| Unitário puro | Vitest | `packages/shared` (scoring, schemas), validação de quiz, PIN, sanitização | `packages/shared/**/*.test.ts`, `apps/server/src/**/*.test.ts` |
| Integração de API | Vitest + `app.inject` | rotas REST contra Postgres real | `apps/server/src/http/routes/*.test.ts` |
| Integração realtime | Vitest + `ws` client | protocolo WS, máquina de estados, tempo | `apps/server/src/realtime/*.test.ts` |
| Componente | Vitest + Testing Library | componentes de UI, estados | `apps/web/src/**/*.test.tsx` |
| E2E | Playwright | jornadas reais com 1 host + 3 jogadores | `e2e/*.spec.ts` |
| Carga | k6 | 200 jogadores | `scripts/load/live-200.js` (manual/CI nightly) |
| Contrato | Vitest + OpenAPI | resposta real vs `specs/openapi.yaml` | `apps/server/src/http/contract.test.ts` |

## 2. Comandos

```bash
pnpm test                # unit + integração (todos os pacotes)
pnpm test --watch        # modo dev
pnpm test --coverage     # com relatório
pnpm test:e2e            # Playwright (sobe app + db efêmero)
pnpm test:contract       # valida OpenAPI
pnpm test:load           # k6 200 jogadores (precisa da instância no ar)
```

`pnpm test` **exige** Postgres de teste em `DATABASE_URL_TEST` (porta 55432, ver
`docker-compose.test.yml`); o runner cria um schema por arquivo de teste e derruba no fim
(`vitest globalSetup`). Testes de integração são `*.it.test.ts`; puros `*.test.ts`.

## 3. Metas de cobertura (gate no CI)

| Escopo | Linhas | Branches |
|---|---|---|
| `packages/shared` (scoring, schemas) | **100%** | 100% |
| `apps/server/src/domain` | **100%** | ≥ 95% |
| `apps/server/src` (geral) | ≥ 85% | ≥ 80% |
| `apps/web/src` | ≥ 70% | ≥ 60% |

`coverage.thresholds` no `vitest.config.ts`. **Proibido** baixar threshold para passar; se um
arquivo "impossível" derruba a média, escreva o teste ou isole com `/* v8 ignore */` **justificado
em ADR**.

## 4. Testes obrigatórios (catálogo nomeado — implemente todos)

### 4.1 Scoring (`specs/07` §4)
`scoring.test.ts` → as 15 linhas da tabela de referência, mais:
- `T-SC-1` property-based: `points >= 0` e `points <= basePoints + 300` (500 casos).
- `T-SC-2` monotonicidade: `elapsedMs` maior ⇒ `points <=` anterior (mesmas condições).
- `T-SC-3` `isAnswerCorrect` para os 3 tipos, incluindo multi_choice parcial (deve ser **false**).

### 4.2 Segurança
- `T-SEC-1` matriz de autorização (`specs/10` §4): um teste por célula ❌ → 403/401.
- `T-SEC-2` `POST /auth/login` com e-mail inexistente e com senha errada devolvem resposta
  **idêntica** (status + corpo + timing ~) → `401 INVALID_CREDENTIALS`.
- `T-SEC-3` **varredura de gabarito**: partida completa de 3 perguntas; captura todos os frames WS e
  todas as respostas REST do jogador; falha se aparecer `isCorrect`/`correctChoiceIds`/`explanation`
  antes de `question_closed`.
- `T-SEC-4` upload de `.php` renomeado para `.png` (mime mentiroso) → 422; SVG → 415.
- `T-SEC-5` CSRF: POST de escrita sem header `x-qq-csrf` → 403.
- `T-SEC-6` path traversal: `GET /uploads/../../.env` → 400/404, nunca conteúdo.
- `T-SEC-7` quiz de outro host → 403/404 (nunca 200).

### 4.3 Domínio / máquina de estados
- `T-ST-1` transições inválidas → `409 INVALID_STATE_TRANSITION` (tabela completa de `specs/03` §3).
- `T-ST-2` `question_started` emitido só após commit; simular falha de banco → estado não muda.
- `T-ST-3` snapshot: editar o quiz durante a sessão não altera as perguntas da sessão.
- `T-ST-4` 1 resposta por participante/pergunta (unique + idempotência da rota).
- `T-ST-5` `Σ answers.points_awarded === participants.score` após sessão (`SC-7`).

### 4.4 Validação de quiz
- `T-QV-1` `true_false` com 3 alternativas ou 2 corretas → inválido.
- `T-QV-2` `multi_choice` com 1 correta → inválido; com todas corretas → inválido.
- `T-QV-3` quiz sem perguntas → `publishable:false` com `errors[]` não vazio.
- `T-QV-4` `timeLimitSec` fora de 5–120 e `points` fora de 0–2000 → 422 com `path` correto.

### 4.5 Realtime
- Todos os `T-WS-1..8` de `specs/06` §9, com `Clock` fake (nenhum `sleep` real; testes < 2 s).

### 4.6 E2E (Playwright)
| ID | Jornada |
|---|---|
| `E2E-1` | host cria quiz de 3 perguntas e inicia sessão; 3 contextos de jogador entram, jogam, veem pódio |
| `E2E-2` | reconexão: jogador fecha a aba no meio, reabre pelo PIN, mantém score |
| `E2E-3` | relatório + download do CSV com 3 participantes |
| `E2E-4` | assíncrono: gerar link, responder em outro contexto, ver revisão |
| `E2E-5` | host tenta acessar quiz de outro host via URL → tela de erro 403 |

E2E usa um usuário seed e banco efêmero (`pnpm db:reset`). Sem `page.waitForTimeout` — use
`expect(...).toBeVisible()` e `waitFor` de eventos (se aparecer `waitForTimeout`, o PR é rejeitado).

## 5. Testes de consistência e "leis do sistema"

Rodar no fim de cada suíte de integração (podem ser um único `consistency.it.test.ts`):

1. `participants.score == SUM(answers.points_awarded)` para todas as sessões.
2. `COUNT(answers) <= COUNT(participants) * COUNT(questions)` por sessão.
3. Nenhum `answer.question_id` fora de `session.question_order`.
4. `sessions.pin` único entre sessões com status ativo.
5. `questions.position` contíguo por quiz; `choices.position` contíguo por pergunta.
6. `isCorrect` recalculado por `computeScore` bate com o armazenado (amostra de 50 respostas).

## 6. Qualidade de teste (regras de revisão)

- Nome do teste descreve comportamento: `rejects answer after deadline plus grace` ✅ /
  `test2` ❌.
- Arrange-Act-Assert visível; um motivo de falha por teste.
- Sem dependência de ordem entre testes; sem estado global mutável entre arquivos.
- Fixtures em `apps/server/src/test/factories.ts` (`makeQuiz()`, `makeQuestion()`, `makeUser()`),
  com valores válidos por padrão e override por parâmetro.
- Nenhum teste usa `Date.now()` direto: injete `Clock`.
- Não mocke o banco em teste de integração (mock de banco esconde o bug que importa).
- Mock só em: e-mail/SMTP (não existe no MVP), `sharp` (teste de upload pode usar imagem real de
  1×1), rede externa.

## 7. CI (GitHub Actions) — jobs

1. `install` → `pnpm install --frozen-lockfile`
2. `lint` → `pnpm lint`
3. `typecheck` → `pnpm typecheck`
4. `test` (com service Postgres 16) → `pnpm test --coverage` + gate de cobertura
5. `contract` → `pnpm test:contract`
6. `build` → `pnpm build`
7. `e2e` (needs build) → `pnpm test:e2e` (artefatos: trace + screenshots em falha)
8. `audit` → `pnpm audit --prod`

`main` só recebe merge com 1–7 verdes. Job de carga roda semanal (não bloqueia PR).

## 8. Depuração (quando algo quebra)

1. Reproduza com o menor teste possível (unitário, não e2e).
2. Leia o erro real — não reformule o código no escuro.
3. `git bisect` se o comportamento mudou sem teste novo.
4. Corrija a causa, não o sintoma; adicione teste de regressão com o nome do bug.
