# 11 — Estratégia de testes (Go + Vue, sem banco)

> Substitui o doc do draft (Vitest/Postgres/Docker), preservado em
> `specs/archive/11-testing-draft-node-postgres.md`. Aqui **não existe banco**: o que precisa de
> teste são arquivos (YAML/MD), estado em memória, o protocolo WS e o binário de verdade.

## 1. Camadas

| Camada | Ferramenta | O que cobre | Onde |
|---|---|---|---|
| Unitário Go | `testing` (table-driven) | parser/validação do YAML, scoring, ranking/desempate, nomes de arquivo de resultado, varredura de portas | `internal/*/**_test.go` |
| Integração HTTP | `httptest` + `http.Client` | rotas, códigos de erro, cookie, token, import multipart | `internal/httpapi/*_test.go` |
| Integração WS | `nhooyr.io/websocket` como cliente | handshake, eventos, fechamento por tempo, reconexão | `internal/session/*_test.go` |
| Componente | Vitest + Testing Library | componentes da pergunta/placar, estados de UI | `web/src/**/*.test.ts` |
| Fim a fim | Playwright | partida real com 1 admin + 3 jogadores; arquivos gerados | `e2e/` |
| Carga | script k6 ou Go | 100 conexões WS, p95 de broadcast | `scripts/load/` |

**Regra:** antes de escrever integração, tente o unitário. Um teste unitário do scoring vale mais que
um e2e do scoring.

## 2. Como rodar

```bash
make test          # go test ./...  +  pnpm test
make test-e2e      # Playwright contra bin/quaquaquiz
go test -race ./...    # obrigatório em M8 e no CI
go test ./internal/quiz -run T_QV_1 -v
```

Sem banco, sem serviço, sem variável de ambiente: cada teste cria seu `t.TempDir()` com os
`*.qqq.yaml` que precisar.

## 3. Metas de cobertura (gate no CI)

| Pacote | Meta | Por quê |
|---|---|---|
| `internal/quiz` | **100%** — *exceção documentada:* a única linha não coberta é a propagação de erro de `render` dentro de `Write` (encode em `bytes.Buffer` de uma struct plana não falha); o ramo de erro está coberto por `TestRender_FailsWithBrokenWriter` | é o contrato do arquivo do usuário |
| `internal/session` (scoring + ranking) | **100%** | erro aqui é injustiça visível na sala |
| `internal/result` | **95%** | o `.md` é o entregável durável |
| `internal/config` (varredura de porta) | **90%** | caminho de boot |
| resto do servidor | ≥ 80% | — |
| `web/src` | ≥ 60% | UI testada de verdade no e2e |

`go test -coverprofile` + `scripts/coverage.sh` (falha abaixo da meta). **Proibido** baixar meta para
passar; se um trecho é intestável, isole e justifique em ADR.

## 4. Catálogo de testes obrigatórios

### 4.1 YAML (`internal/quiz`) — `T-QV-*`
| ID | Caso |
|---|---|
| `T-QV-1` | `correct` fora do intervalo de `choices` ⇒ erro citando `questions[i].correct` |
| `T-QV-2` | `prompt` vazio ⇒ erro |
| `T-QV-3` | 1 alternativa ⇒ erro; 7 alternativas ⇒ erro |
| `T-QV-4` | `questionTime` inválido (`30`, `abc`) ⇒ erro |
| `T-QV-5` | `config` ausente ⇒ defaults de V-06 aplicados |
| `T-QV-6` | campo desconhecido ⇒ **warning** e quiz carregado |
| `T-QV-7` | round-trip `Parse → Write → Parse` idêntico (golden file) |
| `T-QV-8` | acentuação/emoji no enunciado sobrevivem ao round-trip |

### 4.2 Descoberta e id (`internal/admin`) — `T-ADM-*`
| ID | Caso |
|---|---|
| `T-ADM-1` | token ausente/errado ⇒ 403 (em **todas** as rotas admin) |
| `T-ADM-2` | ids únicos com 2 arquivos; gerador mockado força colisão ⇒ retry funciona |
| `T-ADM-3` | YAML inválido não impede os outros de aparecerem |
| `T-ADM-4` | diretório vazio ⇒ `exemplo.qqq.yaml` criado |
| `T-ADM-5` | arquivo novo aparece na lista em ≤ 4 s (re-scan) |
| `T-ADM-6` | `enable`/`disable` idempotentes |
| `T-ADM-7` | `start` sem jogadores ⇒ `409 NO_PLAYERS` |
| `T-ADM-8` | `PUT` grava `.bak` e o arquivo relido é igual ao enviado |
| `T-ADM-9` | import inválido não grava nada; import válido não sobrescreve existente (409) |
| `T-ADM-10` | editar com quiz em `running` ⇒ 409 |
| `T-ADM-11` | id na URL não numérico/fora de 1000–9999 ⇒ 400/404, nunca panic |

### 4.3 Jogador e presença — `T-PLY-*`
| ID | Caso |
|---|---|
| `T-PLY-1` | `join` devolve cookie httpOnly; reload mantém o mesmo participante |
| `T-PLY-2` | quiz `loaded`/`finished` ⇒ `404 QUIZ_NOT_FOUND` (mesma resposta de id inexistente) |
| `T-PLY-3` | nome com 1 char / 21 chars / só espaços ⇒ 422 |
| `T-PLY-4` | ordem de chegada no lobby não muda após reconexão de um jogador |
| `T-PLY-5` | `allowLateJoin:false` + `running` ⇒ 409 |
| `T-PLY-6` | jogador banido não reentra; `kick` permite reentrar |
| `T-PLY-7` | rate limit de `join` (10/min/IP) ⇒ 429 com `Retry-After` |

### 4.4 Partida — `T-WS-*` / `T-GAME-*`
| ID | Caso |
|---|---|
| `T-WS-1` | sem `hello` em 10 s ⇒ socket fechado |
| `T-WS-2` | frame > 64 KB ou não-JSON ⇒ erro + close |
| `T-WS-3` | reconexão no meio da pergunta devolve estado com a seleção atual (`answer` trocável) |
| `T-GAME-1` | trocar resposta antes do fechamento ⇒ vale **a última** |
| `T-GAME-2` | resposta após `endsAt + 500 ms` ⇒ recusada (`answer_rejected`) |
| `T-GAME-3` | todos os conectados responderam ⇒ pergunta fecha antes do tempo |
| `T-GAME-4` | jogador desconectado não impede o fechamento por "todos responderam" (D-50) |
| `T-GAME-5` | `lockOnFirstTap:true` ⇒ segundo `answer` recusado |
| `T-GAME-6` | `showLeaderboard:false` ⇒ nenhum frame `leaderboard` ao jogador, mas `reveal` mantém contagens |
| `T-GAME-7` | dois quizzes `running` ao mesmo tempo: respostas não se misturam (C-27/D-39) |

### 4.5 Segurança — `T-SEC-*`
| ID | Caso |
|---|---|
| `T-SEC-1` | **varredura de gabarito**: partida completa com 3 jogadores; todo frame WS e toda resposta HTTP é serializada e o teste falha se aparecer índice correto antes do `reveal` |
| `T-SEC-2` | `GET /api/q/{id}` de quiz `loaded` não revela nome do quiz (404 genérico) |
| `T-SEC-3` | token comparado em tempo constante (teste unitário com tokens de tamanhos diferentes, sem panic) |
| `T-SEC-4` | `Referrer-Policy: no-referrer` e CSP presentes no painel |
| `T-SEC-5` | origem estranha em rota de escrita ⇒ 403 `WRONG_ORIGIN` |
| `T-SEC-6` | path traversal em `/assets`/`/results` ⇒ 400/404, nunca conteúdo de fora |
| `T-SEC-7` | nome de jogador com `<script>`/`\n` renderiza escapado (teste de componente) e não quebra o `.md` |
| `T-SEC-8` | token/senha de admin **nunca** em log (captura do logger e varredura) |

### 4.6 Resultado — `T-RES-*`
| ID | Caso |
|---|---|
| `T-RES-1` | nome completo × parcial (`-PARCIAL` antes do `.md`) |
| `T-RES-2` | `stop` duas vezes ⇒ **um** arquivo, mesmo `resultFile` (D-42) |
| `T-RES-3` | jogador desconectado aparece com pontos e estado `desconectado` (C-41) |
| `T-RES-4` | nome de arquivo com `/`, `:`, `*`, espaço e acento é saneado |
| `T-RES-5` | sem permissão de escrita em `results/` ⇒ erro ao admin e quiz **não** finalizado |
| `T-RES-6` | duas partidas no mesmo segundo ⇒ sufixo `-2` |
| `T-RES-7` | ranking com empate usa desempate de `07` §6 (tempo das corretas) |

### 4.7 Scoring — `T-SC-*`
As 15 linhas da tabela de [`07`](07-scoring.md) §4 + propriedades:
`points >= 0`, `points <= basePoints + 300`, monotonicidade em `elapsedMs`, determinismo.

## 5. Fixtures e utilidades

| Item | Regra |
|---|---|
| Quiz de teste | `testdata/*.qqq.yaml` versionados (um válido, um inválido, um com campo desconhecido) |
| Diretório de trabalho | sempre `t.TempDir()` — nenhum teste escreve no repo |
| Tempo | interface `Clock` injetada; testes usam clock falso (nada de `time.Sleep`) |
| Socket | cliente WS real contra `httptest.NewServer` (testa o protocolo de verdade) |
| Golden files | `testdata/golden/*` para o `.md` de resultado e para o YAML reescrito — revisão humana no PR |

## 6. E2E (Playwright)

| ID | Jornada |
|---|---|
| `E2E-1` | binário sobe em porta livre, painel lista 1 quiz (exemplo gerado), habilita e inicia; 3 contextos entram, respondem e veem o placar final |
| `E2E-2` | jogador fecha a aba no meio da pergunta e reabre: volta para o mesmo ponto com a seleção anterior |
| `E2E-3` | admin aperta parar no meio ⇒ arquivo `-PARCIAL.md` aparece no `results/` e o conteúdo tem a linha "parcial" |
| `E2E-4` | importar um `.qqq.yaml` pela UI → aparece na lista → código do quiz visível em destaque |
| `E2E-5` | jogador tenta entrar em quiz `loaded` digitando o código ⇒ "código não encontrado" |

Regras: nunca `page.waitForTimeout`; espere por evento/visibilidade. E2E roda contra o **binário real**
(`make build && ./bin/quaquaquiz -p <porta livre>`), não contra o dev server.

## 7. Qualidade de teste (revisão de PR)

- Nome descreve comportamento (`TestPortScan_FallsBackWhenEightyIsTaken`), não `test2`.
- Um motivo de falha por teste; sem dependência de ordem.
- Sem `t.Skip` sem issue; sem mock de arquivo quando `t.TempDir()` resolve.
- Toda invariante de segurança tem teste de **varredura**, não de prosa (T-SEC-1).
- Erro de panic em handler é falha de teste: `recover` não é resposta.

## 8. CI (GitHub Actions)

| Job | Comando |
|---|---|
| `lint` | `golangci-lint run` + `pnpm lint` |
| `test` | `go test -race ./... -coverprofile` + `pnpm test` + gate de cobertura |
| `contract` | `npx @redocly/cli lint specs/openapi.yaml` (0 erros) |
| `build` | `make build` (Linux) + smoke: subir, `curl /healthz`, matar |
| `e2e` | `make test-e2e` (artefatos: trace/print em falha) |
| `security` | `govulncheck ./...` + `pnpm audit --prod` |

`main` só recebe merge com todos verdes.
