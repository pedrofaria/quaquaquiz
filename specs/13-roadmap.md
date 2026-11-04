# 13 — Roadmap de implementação (Go + Vue, binário único)

> **Este roadmap substitui o do draft** (Node/Postgres/Docker), preservado em
> `specs/archive/13-roadmap-draft-node-postgres.md`. Ordem **obrigatória**: não abra uma milestone
> com a anterior incompleta. Cada milestone tem **comando de aceite** e **saída esperada** — não é
> "parece pronto".
>
> Contexto: [`16`](16-project-constraints.md) restrições · [`02`](02-architecture.md) arquitetura ·
> [`21`](21-v0-decisions.md) defaults adotados **provisoriamente** (V-02…V-22 aguardam OK do dono).

## 0. Contrato de comandos (M0 cria; ninguém renomeia)

| Comando | Efeito |
|---|---|
| `make dev` | Vite (`:5173`, proxy `/api` e `/ws` → `:PORT`) + `go run ./cmd/qq` |
| `make build` | `pnpm build` (frontend → `web/dist`) e depois `go build -o bin/quaquaquiz ./cmd/qq` |
| `make run` | executa `./bin/quaquaquiz` |
| `make test` | `go test ./...` + `pnpm test` (vitest) |
| `make test-e2e` | Playwright contra o binário real |
| `make lint` | `golangci-lint run` + `pnpm lint` |
| `make typecheck` | `go vet ./...` + `vue-tsc --noEmit` (**depois** do build — F-01 de `02` §4) |
| `make verify` | `lint` → `typecheck` → `test` → `build` (o portão) |
| `make fmt` | `gofmt -l -w .` + `pnpm format` |

Regra de ouro: **`make build` produz UM arquivo** (`bin/quaquaquiz`) que roda sozinho — sem Node,
sem `web/dist` ao lado, sem variável de ambiente obrigatória.

---

## M0 — Esqueleto que builda e roda

**Objetivo:** o binário existe, sobe, escolhe porta, imprime o link do painel e serve uma SPA vazia.

Escopo:
1. `go.mod` (module `quaquaquiz`) + layout de `02` §5: `cmd/qq`, `internal/{quiz,session,result,httpapi,admin,config}`, `web/` (embed).
2. `internal/httpapi`: `net/http` com roteamento por método (Go 1.22+) + `GET /healthz`.
3. `internal/config`: flags `-p/--port`; varredura **80 → 8000…8999**; bind **`0.0.0.0`**; erro claro se esgotar; imprime `porta N (80 em uso)` no fallback.
4. IP da LAN (principal + lista) para montar as URLs impressas (D-21).
5. Token de admin: `crypto/rand` 32 bytes base64url por boot, impresso **uma vez**; comparação constant-time; `Referrer-Policy: no-referrer` (D-02/D-03).
6. Frontend: Vite + Vue 3 + `@nuxt/ui/vite` + Tailwind 4 + `vue-router`; `<UApp>` e `<div id="app" class="isolate">` (F-02/F-03); rota `/` escrevendo "ok".
7. `//go:embed all:web/dist` + fallback SPA (exceto `/api`, `/ws`, `/assets`).
8. `Makefile` com os comandos da §0; `.gitignore` com `web/dist`, `auto-imports.d.ts`, `components.d.ts`, `bin/`, `results/`.

**Aceite:**
```bash
make verify                          # verde
make build                           # gera bin/quaquaquiz (único arquivo)
./bin/quaquaquiz                     # Painel: http://<ip-lan>:<porta>/admin?token=...
curl -s localhost:<porta>/healthz    # {"status":"ok"}
```
- `go test ./internal/config` prova: 80 ocupada → 8000; 8000+8001 ocupadas → 8002; `-p 8123` ocupada → **falha** explícita.
- Rodar sem nenhum `.qqq.yaml` ao lado **não** quebra (lista vazia).

---

## M1 — Parser e validação do `.qqq.yaml`

Escopo (`internal/quiz`):
- Structs + `gopkg.in/yaml.v3`; `Parse([]byte) (*Quiz, []ValidationError)`.
- Defaults de `config` (V-06); `questionTime` via `time.ParseDuration`.
- Validações **V-01…V-06** de `18` §4; campo desconhecido ⇒ **warning**, não erro (V-07).
- `Write(*Quiz) []byte` estável (ordem canônica de chaves) para a edição gravar legível.
- Fixture: `specs/reference/quiz.sample.qqq.yaml` → `testdata/`.

**Testes:** `T-QV-1`…`T-QV-7` (ver `18` §4 + `11` §4).

**Aceite:** `go test ./internal/quiz -v` verde; a mensagem de erro contém `questions[2].correct`.

---

## M2 — Descoberta, id e lista no painel

Escopo:
- `internal/admin/discovery`: varre o diretório do executável; id **1000–9999** único com retry, **em memória**; re-scan a cada 3 s (V-12); YAML inválido vira item com `error` (D-08/D-09).
- Se não houver nenhum quiz, gera `exemplo.qqq.yaml` (V-14).
- Middleware `requireToken` (query `?token=` ou header `X-QQ-Token`) ⇒ 403 sem detalhe.
- `GET /api/admin/quizzes`; estado inicial `loaded`.
- Frontend `/admin`: lista (id, nome, nº perguntas, estado, erro) + [Importar] [Criar]; estado vazio explicando o padrão de nome.

**Testes:** `T-ADM-1`…`T-ADM-5`.

**Aceite:** `curl -s "localhost:<porta>/api/admin/quizzes?token=$TOKEN"` lista 2 quizzes com ids distintos.

---

## M3 — Administração do quiz (editar, habilitar, compartilhar, importar, criar)

Escopo:
- `GET /api/admin/quizzes/:id` (com gabarito) · `PUT` (grava YAML + `.bak`, V-17) · `POST /api/admin/import` (multipart, valida antes de gravar, V-02) · `POST /api/admin/quizzes`.
- Máquina de estados de `19`: `enable` (loaded→enabled) · `disable` · `start` (exige ≥1 conectado) · `stop` (running→finished, grava resultado).
- Tela do quiz: edição, **compartilhar** (link + QR + **código em destaque**), conectados, iniciar/parar, prévia de placar.
- Edição só em `loaded` (V-16).

**Testes:** `T-ADM-6` idempotência enable/disable · `T-ADM-7` start com 0 jogadores ⇒ 409 · `T-ADM-8` `.bak` + arquivo relido igual · `T-ADM-9` import inválido não grava · `T-ADM-10` editar em `running` ⇒ 409.

**Aceite:** criar quiz pela UI → arquivo `*.qqq.yaml` aparece no diretório e o `cat` mostra YAML válido.

---

## M4 — Lobby ao vivo (entrada do jogador + presença)

Escopo:
- `GET /api/q/:id` (meta pública; `loaded` ⇒ 404 genérico) · `POST /api/q/:id/join` (nome 2–20, cria participante, cookie `qq_participant` httpOnly) · `GET /ws`.
- Hub de salas em memória com **estado por quiz** (mapa + mutex, D-39/D-40) e presença por heartbeat.
- Eventos: `hello`/`hello_ok`, `lobby` (ordem de chegada), `state`, `ping`/`pong`.
- Frontend: `/` (entrada por código) → `/q/:id` (nome + Entrar) → `/q/:id/lobby`; admin vê a lista ao vivo.

**Testes:** `T-PLY-1` cookie sobrevive a reload · `T-PLY-2` quiz `loaded` ⇒ 404 · `T-PLY-3` nome inválido ⇒ 422 · `T-PLY-4` ordem estável após reconexão · `T-WS-1` sem `hello` em 10 s ⇒ fecha.

**Aceite:** 3 navegadores entram e os 3 nomes aparecem no painel em ≤ 1 s.

---

## M5 — A pergunta: responder, fechar, parcial

Escopo:
- Evento `question` (enunciado + alternativas **sem gabarito**) com `endsAt` do servidor; `answer` com **toque alterável** (vale a última seleção, D-53/D-55); `lockOnFirstTap` quando ligado (V-10).
- Fechamento por **tempo** ou **todos responderam** (D-50, tolerante a desconectados).
- `reveal`: contagem por alternativa + correta + pontos do jogador (D-56); leaderboard top 5 + posição **só se `showLeaderboard`** (D-57).
- Pontuação: portar `specs/reference/scoring.reference.ts` para `internal/session/scoring.go` com as 15 linhas da tabela de `07` §4.
- Frontend jogador: timer visível (D-58), seleção destacada, tela de tempo esgotado; admin: prévia.

**Testes:** `T-SC-1…15` · `T-SEC-1` varredura de frames (nunca vazar a correta antes do `reveal`) · `T-GAME-1` troca vale a última · `T-GAME-2` atraso além do grace recusado · `T-GAME-3` todos responderam ⇒ fecha antes.

**Aceite:** `make test` verde com `T-SEC-1`; partida de 3 perguntas no navegador com parcial coerente.

---

## M6 — Finalização e arquivo de resultado

Escopo:
- Finalização automática e manual, **idempotente** (D-42), gravando
  `results/<nome>.qqq.YYYYMMDD-HHIISS[-PARCIAL].md` conforme layout de `19` §3.1.
- Ranking com **todos os participantes** (C-41) + estado (V-11) + desempate de `07` §6.
- Colisão `-2`/`-3` (D-37/D-45); cria `results/` se faltar; erro visível ao admin se a escrita falhar (D-32).
- Frontend: placar final do jogador; no painel, caminho do arquivo gravado.

**Testes:** `T-RES-1` nome completo × parcial · `T-RES-2` idempotência · `T-RES-3` desconectado aparece com pontos e estado · `T-RES-4` nome saneado · `T-RES-5` sem permissão ⇒ erro e quiz **não** finalizado.

**Aceite:** rodar uma partida, finalizar, `cat results/*.md` — formato bate com `19` §3.1.

---

## M7 — Polimento (mobile, acessibilidade, erros)

Escopo:
- Mobile real: 360 px sem scroll horizontal, alvo ≥ 44 px, alternativa ≥ 56 px.
- Estados de UI obrigatórios (vazio/erro/offline/indisponível) em todas as telas.
- a11y: foco visível, `aria-live` no timer/resultado, contraste AA (teste automatizado dos tokens), `prefers-reduced-motion`.
- Microcopy pt-BR revisada.
- Reconexão de verdade: derrubar o Wi-Fi do celular e voltar ao mesmo estado (D-46/D-51).

**Aceite:** `make test-e2e` verde incluindo reconexão; Lighthouse mobile ≥ 90 (Performance/Acessibilidade) no lobby e na pergunta.

---

## M8 — Robustez: concorrência, carga, entrega

Escopo:
- Dois quizzes `enabled`/`running` simultâneos (C-27) com placares independentes.
- Carga: **100 conexões WS** na mesma sala por 5 min; p95 de broadcast < 250 ms em LAN; zero panic.
- `go test -race`, `golangci-lint` limpo, binários linux/amd64 + darwin/arm64 + windows/amd64.
- README de uso (rodar, importar, jogar, onde ficam os resultados).

**Aceite:**
```bash
go test -race ./...        # verde
make verify                # verde
./bin/quaquaquiz -p 9100   # roteiro de 6 passos do README feito do zero
```
Tag **`v0.1.0`**.

---

## Dependências

```
M0 ─► M1 ─► M2 ─► M3 ─► M4 ─► M5 ─► M6 ─► M7 ─► M8
```

## Specs por milestone

| Milestone | Specs |
|---|---|
| M0 | `02`, `17` §1, `16` |
| M1 | `18` |
| M2 | `17` §2–§3, `18` §2.4 |
| M3 | `17` §4–§6, `19` §1–§2 |
| M4 | `20` §1–§3, `19` §1 |
| M5 | `07`, `20` §3–§4, `18` §2.2 |
| M6 | `19` §3 (inclui §3.1), `20` §4 |
| M7 | `09`, `20` §3, `08` §6 |
| M8 | `02` §3–§5, este doc |
