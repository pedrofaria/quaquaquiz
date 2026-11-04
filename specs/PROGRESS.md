# PROGRESS — quadro de execução

> **O agente mantém este arquivo.** Marque cada caixa ao concluir, registre uma linha no Log por
> milestone fechada. A caixa só é marcada com o comando de aceite **executado** (não "deve
> funcionar"). Roadmap: [`13`](13-roadmap.md).

## Status atual

| Campo | Valor |
|---|---|
| Milestone atual | **M0 — esqueleto que builda e roda** |
| Fechadas | — |
| `make verify` | não existe ainda (M0 cria) |
| Última tag | `checkpoint-spec-v0` (spec pronta, código não iniciado) |

## Milestones

| M | Título | Status | Aceite |
|---|---|---|---|
| M0 | Esqueleto que builda e roda | ⬜ aberta | `make build` → 1 binário; `/healthz` ok; testes de porta |
| M1 | Parser e validação do `.qqq.yaml` | ⬜ | `go test ./internal/quiz` (`T-QV-1…8`) |
| M2 | Descoberta, id e lista no painel | ⬜ | `T-ADM-1…5` |
| M3 | Administração do quiz | ⬜ | `T-ADM-6…10` + ciclo enable/start/stop |
| M4 | Lobby ao vivo | ⬜ | `T-PLY-1…7`, `T-WS-1` |
| M5 | Pergunta, resposta, parcial | ⬜ | `T-SC-*`, `T-SEC-1`, `T-GAME-1…7` |
| M6 | Finalização e `.md` de resultado | ⬜ | `T-RES-1…7` + arquivo igual ao de `19` §3.1 |
| M7 | Polimento (mobile, a11y, erros) | ⬜ | `make test-e2e` + Lighthouse ≥ 90 |
| M8 | Concorrência, carga, entrega | ⬜ | `go test -race`, 100 WS, tag `v0.1.0` |

## Checklist fino — M0

**Repositório e build**
- [ ] `go.mod` (module `quaquaquiz`, Go 1.22+)
- [ ] `Makefile` com `dev build run test test-e2e lint typecheck verify fmt`
- [ ] `.gitignore`: `bin/`, `web/dist`, `web/node_modules`, `auto-imports.d.ts`, `components.d.ts`, `results/`
- [ ] `go vet ./...` limpo; `golangci-lint` configurado

**Servidor**
- [ ] `internal/config`: flags `-p/--port`; varredura 80 → 8000…8999; bind `0.0.0.0`; erro se esgotar
- [ ] `internal/config`: detecção de IP da LAN (principal + secundárias)
- [ ] `internal/admin`: token 32 bytes `crypto/rand`, base64url, comparação constant-time
- [ ] `cmd/qq/main.go`: imprime o link `http://<ip>:<porta>/admin?token=…` + porta escolhida e motivo
- [ ] `GET /healthz` → `{"status":"ok","version":"…"}`
- [ ] `//go:embed all:web/dist` + fallback SPA (exceto `/api`, `/ws`, `/assets`, `/healthz`)

**Frontend**
- [ ] Vite + Vue 3 + `@nuxt/ui/vite` + Tailwind 4 + `vue-router`
- [ ] `main.ts` com `ui` plugin, `<UApp>` na raiz, `#app.isolate`
- [ ] rota `/` renderizando "ok"
- [ ] `pnpm build` gera `web/dist`; `make typecheck` roda **depois** do build

**Testes (existem antes de fechar)**
- [ ] `TestPortScan_TriesEightyFirst`
- [ ] `TestPortScan_FallsBackTo8000WhenEightyBusy`
- [ ] `TestPortScan_StopsAt8999` (erro claro)
- [ ] `TestPortScan_ExplicitPortFailsWhenBusy` (`-p` ocupada ⇒ erro, sem fallback)
- [ ] `TestAdminToken_IsRandomPerBoot` + comparação constant-time
- [ ] `TestEmbed_ServesIndexOnUnknownPath`

**Aceite final**
- [ ] `make verify` verde
- [ ] `./bin/quaquaquiz` sobe sem nenhum `.qqq.yaml` ao lado e imprime o link
- [ ] `curl localhost:<porta>/healthz` responde `ok`
- [ ] binário copiado para outro diretório roda sozinho (prova do embed)

---

## Log

| Data | Milestone | Resumo | Commit/tag |
|---|---|---|---|
| 2026-11-03 | — | Spec completa da v0 (24 commits) | tag `checkpoint-spec-v0` |

## Desvios e decisões tomadas durante a execução

> Decisão técnica não prevista → ADR novo em `specs/14` (a partir de `ADR-0100`). Registre aqui
> uma linha com ID e motivo.

| Data | ADR | Motivo |
|---|---|---|
| — | — | — |

## Bloqueios conhecidos

| # | Descrição | Precisa de |
|---|---|---|
| 1 | Licença do produto (ADR-0001 é `Proposto`) | decisão do dono antes de publicar |
| 2 | `specs/21` V-02…V-22 adotados **provisoriamente** | confirmação do dono (não trava o código) |
