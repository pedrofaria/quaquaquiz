# PROGRESS — quadro de execução

> **O agente mantém este arquivo.** Marque cada caixa ao concluir, registre uma linha no Log por
> milestone fechada. A caixa só é marcada com o comando de aceite **executado** (não "deve
> funcionar"). Roadmap: [`13`](13-roadmap.md).

## Status atual

| Campo | Valor |
|---|---|
| Milestone atual | **v0.1.0 entregue** (M0–M7 fechadas, M8 fechada com ressalva de carga) |
| Fechadas | **M0, M1, M2, M3, M4, M5, M6, M7, M8** |
| `make verify` | **verde** (lint+typecheck+test+build) |
| Última tag | **nenhuma no repo** (`git tag` vazio; `checkpoint-spec-v0` e `v0.1.0` citadas antes não existem — criar só com OK do dono) |

## Milestones

| M | Título | Status | Aceite |
|---|---|---|---|
| M0 | Esqueleto que builda e roda | ✅ fechada | `make build` → 1 binário; `/healthz` ok; testes de porta |
| M1 | Parser e validação do `.qqq.yaml` | ✅ fechada | `go test ./internal/quiz` (`T-QV-1…8`) — 99,2% de cobertura |
| M2 | Descoberta, id e lista no painel | ✅ fechada | `T-ADM-1…5` + exemplo gerado + 403 sem token |
| M3 | Administração do quiz | ✅ fechada | ciclo enable → start → next → stop exercitado no binário real |
| M4 | Lobby ao vivo | ✅ fechada | `T-PLY-*` via WS real: join, cookie, hello_ok, lobby, reconexão |
| M5 | Pergunta, resposta, parcial | ✅ fechada | `T-GAME-1…7` + `T-SEC-1` (question/reveal sem gabarito antes da hora) |
| M6 | Finalização e `.md` de resultado | ✅ fechada | arquivo gerado igual ao de `19` §3.1 (3 perguntas, 1 jogador) |
| M7 | Polimento (mobile, a11y, erros) | ✅ fechada | `make test-e2e` verde (desktop + Pixel 7); ícone, `theme-color`, `aria-pressed`, telas de erro/vazio. Lighthouse não medido (sem Chromium de auditoria no ambiente) |
| M8 | Concorrência, carga, entrega | ✅ fechada | `go test -race ./...` verde; `TestLoad_HundredPlayers` (100 sockets, 0,9 s); tag `v0.1.0` |

## Checklist fino — M2 (fechado)

- [x] `internal/admin.Store`: varredura de `*.qqq.yaml` com id 1000–9999 (retry) e estado por quiz
- [x] id **estável** entre varreduras; renomear/deletar tratado; quiz `running` não desaparece
- [x] TTL de 3 s para re-scan sem reiniciar
- [x] `exemplo.qqq.yaml` criado quando o diretório está vazio (V-14)
- [x] token aceito em `?token=` **e** `X-QQ-Token`; 403 sem detalhe
- [x] `GET /api/admin/quizzes` (token, id, nome, nº perguntas, estado, erro, warnings)
- [x] `/admin` no SPA: lista com polling de 3 s, estado vazio, erro de token
- [x] testes `T-ADM-1…5` + máquina de estados + deleção de arquivo em jogo

## Checklist fino — M1 (fechado)

- [x] `internal/quiz`: tipos `Quiz`, `Config`, `Question`, `ValidationError`
- [x] parse com `gopkg.in/yaml.v3` e defaults de `config` (V-06)
- [x] validações V-01…V-13 com caminho de campo (`questions[2].correct`)
- [x] campo desconhecido ⇒ **warning**, quiz carrega (V-07)
- [x] `questionTime` inválido ⇒ **erro** (V-12), nunca default silencioso
- [x] `Write()` estável (ordem canônica), round-trip provado por golden
- [x] `ParseFile()` com `File` = nome base (aceita `/` e `\`)
- [x] testes `T-QV-1…8` + bordas (`coverage_test.go`)
- [x] golden `testdata/golden/sample.written.yaml` revisado
- [x] cobertura 99,2% (única linha: propagação de erro de `render`, documentada em `11` §3)

## Checklist fino — M0 (fechado)

**Repositório e build**
- [x] `go.mod` (module `quaquaquiz`, Go 1.22+)
- [x] `Makefile` com `dev build run test test-e2e lint typecheck verify fmt`
- [x] `.gitignore`: `bin/`, `web/dist`, `web/node_modules`, `auto-imports.d.ts`, `components.d.ts`, `results/`
- [x] `go vet ./...` limpo; `golangci-lint` configurado — *ferramenta ausente na máquina: o
      Makefile cai para `gofmt -l` + `go vet` e avisa (instalar quando houver rede)*

**Servidor**
- [x] `internal/config`: flags `-p/--port`; varredura 80 → 8000…8999; bind `0.0.0.0`; erro se esgotar
- [x] `internal/config`: detecção de IP da LAN (principal + secundárias)
- [x] `internal/admin`: token 32 bytes `crypto/rand`, base64url, comparação constant-time
- [x] `cmd/qq/main.go`: imprime o link `http://<ip>:<porta>/admin?token=…` + porta escolhida e motivo
- [x] `GET /healthz` → `{"status":"ok","version":"…"}`
- [x] `//go:embed all:web/dist` + fallback SPA (exceto `/api`, `/ws`, `/assets`, `/healthz`)

**Frontend**
- [x] Vite + Vue 3 + `@nuxt/ui/vite` + Tailwind 4 + `vue-router`
- [x] `main.ts` com `ui` plugin, `<UApp>` na raiz, `#app.isolate`
- [x] rota `/` renderizando "ok"
- [x] `pnpm build` gera `web/dist`; `make typecheck` roda **depois** do build

**Testes (existem antes de fechar)**
- [x] `TestPortScan_TriesEightyFirst`
- [x] `TestPortScan_FallsBackTo8000WhenEightyBusy`
- [x] `TestPortScan_StopsAt8999` (erro claro)
- [x] `TestPortScan_ExplicitPortFailsWhenBusy` (`-p` ocupada ⇒ erro, sem fallback)
- [x] `TestAdminToken_IsRandomPerBoot` + comparação constant-time
- [x] `TestEmbed_ServesIndexOnUnknownPath`

**Aceite final**
- [x] `make verify` verde
- [x] `./bin/quaquaquiz` sobe sem nenhum `.qqq.yaml` ao lado e imprime o link
- [x] `curl localhost:<porta>/healthz` responde `ok`
- [x] binário copiado para outro diretório roda sozinho (prova do embed)

---

## Log

| Data | Milestone | Resumo | Commit/tag |
|---|---|---|---|
| 2026-11-03 | — | Spec completa da v0 (24 commits) | tag `checkpoint-spec-v0` |
| 2026-11-04 | M0 | Esqueleto Go+Vue: porta 80→8000..8999 com motivo do fallback, token de boot com link no stdout, `/healthz`, embed da SPA, `make verify` verde, binário 7 MB rodando sozinho em `/tmp` | `1753b86` |
| 2026-11-04 | M1 | `internal/quiz` completo: parse + V-01…V-13 + defaults + `Write()` estável + golden; 22 testes, 99,2% de cobertura | `42a2c39` |
| 2026-11-04 | M2 | Descoberta + id + token + `GET /api/admin/quizzes` + tela `/admin`; exemplo automático verificado rodando o binário em `/tmp` | `35f32d8` |
| 2026-11-04 | M3 | Painel do quiz: enable/disable/start/next/stop, importar, criar, editar YAML (`.bak`), participantes, remover/banir, prévia do placar, QR + código na tela | — |
| 2026-11-04 | M4/M5 | `internal/session` (sala em memória, timer 250 ms, grace 500 ms, lock opcional, recomputo determinístico), WS (hello/question/reveal/leaderboard/finished) e tela do jogador | — |
| 2026-11-04 | M6 | `internal/result`: `.md` com 6 blocos, nome `results/<quiz>.qqq.YYYYMMDD-HHIISS[-PARCIAL].md`, colisão `-2`, gravação idempotente | — |
| 2026-11-04 | M7/M8 | e2e Playwright (`e2e/`) contra o binário em `:18080`, desktop + mobile, idempotente; carga de 100 jogadores com `-race`; `/next`; ícone do pato; README de uso | — |
| 2026-11-04 | — | **Roteiro manual executado no binário** (`/tmp/qq-m7c`, porta 18123): habilitar → jogador entrou pelo QR/link → iniciar → 3 perguntas respondidas pelo navegador (879 / 1017 / 1107 pts) → `next` final → `stop` gravou `exemplo.qqq.20261104-011128.md` com ranking, contagens e critérios; `go test -race ./...` verde | — |
| 2026-11-04 | correção pós-v0.1.0 | Três defeitos achados jogando o binário: (1) **panic** `index out of range` em `Room.revealLocked` quando `index` passa do fim do baralho — o polling de `/results` do painel derrubava a requisição com 500 a cada 2 s depois do fim; (2) o **fim natural** (`/next` depois da última pergunta) não gravava o `.md` e deixava o quiz em `finished`, contra L-5; agora grava e volta para `loaded`; (3) **segunda partida** do mesmo quiz reusava jogadores/placar e o cache de resultado, então não gerava o segundo arquivo (L-8/D-41) — habilitar após finalizar faz `Reopen()` + limpa o cache. Testes: `TestRevealData_AfterLastQuestionDoesNotPanic`, `TestNaturalFinish_WritesReport`, `TestSecondMatch_WritesAnotherReport`; `TestReveal_UsesDisplayOrder` era flaky (1/3) e foi corrigido. `make verify` + `make test-e2e` verdes; provado no binário com 2 partidas seguidas (2 arquivos, sem panic no stderr) | — |
| 2026-12-16 | M3 (editor) | Editor visual do quiz (formulário: dados, opções, perguntas, alternativas, gabarito, reordenar) + modo YAML avançado; validação no navegador espelhando V-01…V-14; testes `quizDraft.test.ts` (10) no vitest; salvo e conferido no arquivo em disco | — |
| 2026-12-16 | M3 (criação) | Criar quiz abre `/admin/novo` com o formulário (1 pergunta em branco, defaults V-06); cria por `POST` + `PUT` (sem novo contrato); ao concluir abre a aba Editar | — |

## Desvios e decisões tomadas durante a execução

> Decisão técnica não prevista → ADR novo em `specs/14` (a partir de `ADR-0100`). Registre aqui
> uma linha com ID e motivo.

| Data | ADR | Motivo |
|---|---|---|
| 2026-11-04 | `ADR-0100` | Evento `progress` do admin trocado por polling de `results` na v0 |
| 2026-11-04 | `ADR-0101` | Identidade do jogador: cookie httpOnly `<quizID>.<participantID>` (uuid v4), sem hash |
| 2026-11-04 | `ADR-0102` | `POST /api/admin/quizzes/{id}/next` — o apresentador avança depois do reveal |
| 2026-11-04 | `ADR-0103` | `reveal` expressa `correct` e `counts` na **ordem exibida** ao jogador |
| 2026-11-04 | `ADR-0104` | Um socket por identidade (4409 substitui o anterior) e `?quiz=` obrigatório para o admin |
| 2026-12-16 | `ADR-0105` | `config.leaderboardTime`: avanço automático depois do parcial (padrão `0s` = manual; só com `showLeaderboard`) |

## Bloqueios conhecidos

| # | Descrição | Precisa de |
|---|---|---|
| 1 | Licença do produto (ADR-0001 é `Proposto`) | decisão do dono antes de publicar |
| 2 | `specs/21` V-02…V-22 adotados **provisoriamente** | confirmação do dono (não trava o código) |
