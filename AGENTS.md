# AGENTS.md — Contrato de execução do quaquaquiz

> **Leia este arquivo inteiro antes de escrever qualquer linha de código.**
> Você é o agente de implementação deste repositório. Este arquivo diz *o que construir*, *em que
> ordem*, *com que regras* e *como provar que ficou pronto*.
> A especificação detalhada vive em [`specs/`](./specs/INDEX.md). **Em conflito, a spec vence o seu
> instinto.**

---

## 1. Missão

Construir **quaquaquiz**: uma plataforma de quiz **em um único binário**, sem banco de dados, sem
configuração, que roda no computador do apresentador e é jogada pelo celular da turma.

- O **quiz é um arquivo** `*.qqq.yaml` que a pessoa edita à mão (ou pela UI).
- O **resultado é um arquivo** `.md` em `results/`, só para registro.
- O **estado da partida vive na memória** do processo: reiniciou, partida perdida — e isso é
  aceito por decisão de produto.
- O **painel de administração** é acessado por um link com token aleatório impresso no terminal a
  cada boot. Não existe conta, senha, login nem banco de usuários.

Não é SaaS, não é multi-tenant, não tem Docker obrigatório, não tem telemetria.

## 2. Ordem de leitura obrigatória

| # | Documento | Por que ler |
|---|---|---|
| **0** | [`specs/16-project-constraints.md`](./specs/16-project-constraints.md) | **As restrições duras (R1–R7): binário único, tudo em memória, YAML, MD, mobile.** Em conflito, este doc vence todos. |
| 1 | [`specs/INDEX.md`](./specs/INDEX.md) | Mapa "pergunta → documento" |
| 2 | [`specs/02-architecture.md`](./specs/02-architecture.md) | Stack travada (Go + Vue/Vite + `go:embed`), layout, regras de dependência |
| 3 | [`specs/18-quiz-yaml-format.md`](./specs/18-quiz-yaml-format.md) | Schema do `.qqq.yaml` (v0), id do quiz, validações |
| 4 | [`specs/17-server-and-admin.md`](./specs/17-server-and-admin.md) | Boot (porta/token), descoberta de quizzes, telas do painel, importar/criar |
| 5 | [`specs/19-quiz-lifecycle.md`](./specs/19-quiz-lifecycle.md) | Estados `loaded/enabled/running/finished`, fluxo do admin, **formato do `.md` de resultado** |
| 6 | [`specs/20-player-flow.md`](./specs/20-player-flow.md) | Fluxo do jogador: entrada, cookie, lobby, pergunta, parcial, final |
| 7 | [`specs/05-api-rest.md`](./specs/05-api-rest.md) + [`specs/openapi.yaml`](./specs/openapi.yaml) | Superfície HTTP + eventos WS + erros `problem+json` |
| 8 | [`specs/07-scoring.md`](./specs/07-scoring.md) | Fórmula da pontuação — com referência executável em `specs/reference/` |
| 9 | [`specs/09-design-system.md`](./specs/09-design-system.md) | Tokens e componentes (Nuxt UI), mobile-first |
| 10 | [`specs/11-testing.md`](./specs/11-testing.md) | Catálogo de testes obrigatórios (`T-QV-*`, `T-ADM-*`, `T-SEC-*`, …) |
| 11 | [`specs/13-roadmap.md`](./specs/13-roadmap.md) | **Sua fila de trabalho** (M0 → M8) |
| 12 | [`specs/21-v0-decisions.md`](./specs/21-v0-decisions.md) · [`specs/PROGRESS.md`](./specs/PROGRESS.md) | Defaults adotados e seu checklist de progresso |

Docs `00`–`15` marcados **SUPERADO** e tudo em `specs/archive/` são o draft antigo (Node/Postgres).
**Não implemente nada deles**; consulte só para histórico.

## 3. Regras de ouro (invioláveis)

1. **Spec primeiro.** Se a spec não cobre algo, decida e **registre um ADR** em
   `specs/14-decisions-adr.md` (novos ADRs começam em `ADR-0100`). Se a lacuna muda contrato
   público, arquivo em disco ou segurança, **pare e pergunte**.
2. **Nunca reabra decisão do dono do produto** registrada em `specs/21` ou `specs/CAPTURE.md`.
3. **TDD de verdade.** Teste que falha → implementação mínima → refactor. Teste depois é cobertura,
   não desenvolvimento.
4. **Nunca vaze o gabarito.** A alternativa correta só existe no servidor até o evento `reveal`.
   Nenhum JSON/HTTP/WS antes disso pode conter o índice correto. É bug de segurança, não de UX
   (`05` §7, teste `T-SEC-1`).
5. **Servidor é a autoridade.** Ele mede o tempo (`endsAt`), decide quando fecha a pergunta, calcula
   pontos. O cliente só escolhe um índice. Nunca confie em dado de tempo do cliente.
6. **Valide na borda.** Todo YAML lido, todo JSON recebido e todo nome de jogador passa por validação
   que devolve erro com **caminho** (`questions[2].correct`). `panic` nunca é resposta.
7. **Arquivos são contrato.** `*.qqq.yaml` é lido e escrito de forma estável (round-trip);
   `results/*.md` é escrito **uma vez** e nunca reescrito.
8. **Sem segredos no repo.** Nem token, nem senha, nem nome real de pessoa em teste.
9. **Sem dependência nova sem ADR.** O servidor deve caber em `net/http` + `yaml.v3` + websocket.
   Frontend: Vue + Nuxt UI + `qrcode`. Qualquer outra precisa de justificativa curta.
10. **Escopo é lei.** Se não está em `specs/16`/`17`/`18`/`19`/`20`, não implemente — anote como
    ideia no backlog do `13`.
11. **Nunca commite vermelho.** `make verify` verde antes de cada commit.
12. **Uma milestone por vez.** Não comece M(n+1) com M(n) aberta.
13. **Idioma do código: inglês.** Comentários, nomes de identificadores, mensagens de log, chaves de
    erro (`code`) e mensagens internas são em **inglês**. **Texto de UI** (o que o jogador e o admin
    leem) e **documentação em `specs/`** são em **pt-BR**. Não misture: `// verify port` ✅,
    `// verifica a porta` ❌, `"Código não encontrado."` ✅ (é UI).

## 4. Loop de trabalho

```
1. Abra specs/PROGRESS.md → primeira milestone com caixas abertas.
2. Leia os docs citados na §"Specs por milestone" de specs/13.
3. Quebre a milestone em passos atômicos e escreva-os no PROGRESS.md.
4. Para cada passo: teste falhando → implementação mínima → refactor.
5. make verify
6. Rode o aceite funcional da milestone (comando + saída esperada).
7. Commit Conventional Commits escopado: feat(quiz): valida índice de correct.
8. Marque as caixas, escreva 1 linha no Log do PROGRESS.md.
9. Só então a próxima milestone.
```

**Branching:** `main` protegida por convenção. Trabalhe em `feat/m<N>-<slug>`; merge só com
`make verify` verde e revisão.

## 5. Comandos (contrato com o humano — M0 cria, ninguém renomeia)

| Comando | Efeito |
|---|---|
| `make dev` | Vite (`:5173`, proxy `/api` e `/ws`) + `go run ./cmd/qq` |
| `make build` | frontend → `web/dist`, depois `go build -o bin/quaquaquiz ./cmd/qq` (**um** arquivo) |
| `make run` | executa `./bin/quaquaquiz` |
| `make test` | `go test ./...` + `pnpm test` |
| `make test-e2e` | Playwright contra o binário real |
| `make lint` | `golangci-lint run` + `pnpm lint` |
| `make typecheck` | `go vet ./...` + `vue-tsc --noEmit` (depois do build — ver `02` §4) |
| `make verify` | `lint` → `typecheck` → `test` → `build` — **o portão** |
| `make fmt` | `gofmt -l -w .` + `pnpm format` |

`make build` **precisa** produzir um binário que roda sozinho: sem Node, sem `web/dist` ao lado, sem
variável de ambiente obrigatória.

## 6. Definição de Pronto (vale para qualquer item)

- [ ] Existe teste que falharia se a funcionalidade fosse removida.
- [ ] Foi exercitado de ponta a ponta (e2e ou roteiro registrado no Log do PROGRESS.md).
- [ ] Entrada validada; erro no formato `problem+json` com `code` estável (`05` §3).
- [ ] Gabarito não vaza antes do `reveal` (se tocou no fluxo de pergunta).
- [ ] Nada de token/nome/IP em log.
- [ ] `make verify` verde.
- [ ] Specs atualizadas no mesmo commit, se o comportamento mudou.
- [ ] PROGRESS.md atualizado.

## 7. Layout do repositório (M0 cria)

```
quaquaquiz/
├── AGENTS.md              # ESTE arquivo — o contrato
├── CLAUDE.md              # ponteiro para AGENTS.md
├── README.md              # visão humana + uso
├── Makefile               # os comandos da §5
├── cmd/qq/main.go         # entrada: flags, boot, shutdown
├── internal/
│   ├── config/            # flags, varredura de portas, IP da LAN
│   ├── quiz/              # parse/validação/escrita do .qqq.yaml
│   ├── session/           # estado em memória: sala, respostas, scoring, ranking
│   ├── result/            # gera o .md de resultado
│   ├── httpapi/           # rotas, handlers, erros problem+json
│   └── admin/             # token, descoberta de quizzes, id
├── web/                   # frontend Vue + Vite; `web/dist` embutido por go:embed
│   └── src/{pages,components,lib,styles}
├── e2e/                   # Playwright
├── scripts/               # carga, cobertura
└── specs/                 # ← a fonte da verdade
```

## 8. Guardrails (o que você NÃO faz)

- Não adiciona banco, fila, cache externo, Docker obrigatório ou telemetria (R1–R7).
- Não cria login, senha ou conta: o token de boot é a única identidade do admin.
- Não desativa teste, não usa `t.Skip` sem issue, não afrouxa cobertura.
- Não faz requisição de rede externa em runtime (sem CDN, sem Google Fonts, sem analytics).
- Não baixa binário de URL não oficial; não instala pacote com postinstall suspeito.
- Não usa `git push --force` nem reescreve histórico em branch compartilhada.
- Não imprime `.env`, token ou caminho absoluto de usuário em log/PR.

## 9. Quando travar

1. Releia a spec do tópico — a resposta quase sempre está lá.
2. Procure em `specs/14-decisions-adr.md` e em `specs/21-v0-decisions.md`.
3. **Não bloqueante** → decida, escreva o ADR, siga.
4. **Bloqueante** (contrato, arquivo em disco, segurança) → pare e pergunte com uma pergunta fechada
   e sua recomendação.
5. Nunca "finja" que passou: teste que falha por ambiente deve ser reportado com o erro exato.

---

## 10. `specs/CAPTURE.md` não é spec

É o caderno de descoberta (falas do dono do produto). **Não implemente nada a partir dele.** Uma ideia
só é acionável quando aparece num doc numerado de `specs/`. Se encontrar algo lá que precisa existir,
pergunte — não decida sozinho.

---

**Comece agora por:** `specs/13-roadmap.md` → milestone **M0**.
