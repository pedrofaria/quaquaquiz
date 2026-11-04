# 02 — Arquitetura (pivot: binário único)

> **Status:** reescrito em 2026-11-03 após o pivot. Só contém o que foi **decidido pelo dono do
> produto** + as decorrências obrigatórias. O que ainda não foi dito está marcado `⏳ P-nn`
> (lista completa em [`16-project-constraints.md`](16-project-constraints.md) §5).
> Restrições duras: [`16-project-constraints.md`](16-project-constraints.md).
> Rascunho anterior (Postgres/Fastify), preservado como histórico:
> [`archive/02-architecture-draft-postgres.md`](archive/02-architecture-draft-postgres.md).

## 1. Decidido

| Camada | Decisão | Origem |
|---|---|---|
| Servidor | **Go (GoLang)** | C-04 |
| Frontend | **Vue.js**, componentes com **Nuxt UI** | C-04 |
| Quiz | arquivo **YAML** editado à mão | C-02 (R4) |
| Resultado | arquivo **MD**, apenas registro | C-02 (R5) |
| Estado de execução | **memória do processo**, sem banco | C-02 (R3) |
| Distribuição | **um único binário** com o frontend embutido | C-03 (R7) |
| Público do frontend | **celular** | C-02 (R6) |
| Porta | tenta **80**, depois **8000…8999** até conseguir o bind; bind sempre em `0.0.0.0`; flag `-p`/`--port` opcional (ver `17` §1.1) | C-16…C-21 |

## 2. Forma do sistema (decorrência de R3 + R7)

```
┌─────────────────────────────────────────────────────────────┐
│  quaquaquiz  (1 binário Go, 0 dependência externa)          │
│                                                             │
│  ┌───────────────────────────┐   ┌───────────────────────┐  │
│  │ servidor HTTP (Go)        │   │ frontend Vue embutido  │  │
│  │  • serve os assets        │◄──│ (go:embed do build)    │  │
│  │  • API mínima ⏳ P-06      │   └───────────────────────┘  │
│  │  • estado da partida: RAM │                              │
│  └─────────────┬─────────────┘                              │
│                │                                            │
│      lê   ─────┴─────► quiz.yaml        (entrada)           │
│      escreve ────────► resultado.md     (registro)          │
└─────────────────────────────────────────────────────────────┘
```

Nada mais existe: sem banco, sem cache externo, sem fila, sem container obrigatório, sem
`node_modules` em runtime, sem arquivo de configuração além do YAML do quiz.

## 3. Consequências de build (R7)

| Consequência | Detalhe |
|---|---|
| Build em duas etapas | frontend compilado (Node só em *buildtime*) → artefato estático → embutido no binário via `//go:embed` |
| Runtime | **só Go**: o binário não precisa de Node, Go, nem `dist/` ao lado |
| Cross-compile | `GOOS`/`GOARCH` geram linux/darwin/windows; não é preciso CI matricial para publicar |
| Assets sempre em sincronia | o binário é imutável: não há "front foi atualizado e o binário não" |
| Sem `dist/` órfão | o embed impede o clássico erro de servir assets velhos de um diretório |

## 4. Implicações da escolha Vue + Nuxt UI (atenção, não é bloqueio)

**Nuxt UI é um módulo do Nuxt** — não é uma biblioteca "plug-and-play" em qualquer projeto Vue.
Usar Nuxt UI implica adotar o **Nuxt** como meta-framework do frontend. Para um binário único isso
funciona bem, desde que o app seja construído como **SPA estática** (renderização no cliente), porque
não existe servidor Node em runtime para SSR.

> ⏳ **P-13** — confirmar a forma: **Nuxt (SPA, `ssr:false`, `nuxt generate`)** ou **Vue + Nuxt UI no
> modo suportado** (se/quando houver). A primeira é a que casa com binário único hoje.
> Consequência de decidir por Nuxt: o projeto passa a ter `nuxt.config.ts`, `package.json` e lockfile
> versionados, e o build do frontend se torna um passo explícito antes do `go build`.

## 5. Regras de dependência (valem a partir de agora)

```
server/            (Go)
  cmd/qq/main.go            ── ponto de entrada: flags, boot, shutdown
  internal/quiz             ── parse + validação do YAML (puro)
  internal/session          ── estado da partida em memória (puro, testável)
  internal/result           ── render/append do MD (puro o máximo possível)
  internal/httpapi          ── handlers: valida entrada, chama domínio, serializa
  web/                      ── assets compilados (embutidos; NÃO editado à mão)
frontend/          (Vue)
```

- **`internal/quiz`, `internal/session`, `internal/result` não fazem I/O de rede** → 100% testáveis
  sem subir servidor.
- Nenhum pacote de domínio importa `internal/httpapi` (a dependência aponta para dentro).
- O frontend **não** lê o YAML: todo dado passa pelo servidor (fonte única de regra e de gabarito).

## 6. Ainda não decidido — não invente

| ⏳ | Questão | Onde |
|---|---|---|
| ~~P-01~~ | ~~linguagem do servidor~~ | **resolvida: Go** (C-04) |
| ~~P-02~~ | ~~como achar o YAML~~ | **resolvida: varre o diretório do binário por `*.qqq.yaml`** (C-06) |
| ~~P-07~~ | ~~lista de quizzes~~ | **resolvida: vários quizzes coexistindo** (C-06) |
| ~~P-09~~ | ~~login/admin~~ | **resolvida: sem contas; admin = token por boot na querystring** (C-05) |
| P-03 | schema exato do YAML | 16 §5 |
| P-04 | formato exato do MD de resultado | 16 §5 |
| P-05 | uma partida por quiz ao mesmo tempo? (vários quizzes rodando juntos?) | 16 §5 |
| P-06 | tempo real (lista de conectados/placar) → WS, SSE ou polling? | 16 §5 |
| P-08 | onde o MD é gravado | 16 §5 |
| P-13 | forma do frontend (Nuxt SPA vs Vue puro) | §4 acima |
| P-14…P-26 | ban, token em cookie, importação, re-scan do diretório, edição com partida rodando… | [`17-server-and-admin.md`](17-server-and-admin.md) §8 |
| — | roteador HTTP (`net/http` do Go 1.22+, Chi, Echo…) | a decidir junto com P-06 |
| — | biblioteca YAML em Go (`gopkg.in/yaml.v3` vs outra) | a decidir junto com P-03 |

## 7. Superfície de URLs e administração

O painel de administração, o token de acesso, a descoberta de `*.qqq.yaml`, a edição/criação de quiz
e a importação estão especificados em [`17-server-and-admin.md`](17-server-and-admin.md). Resumo da
forma:

```
GET /admin?token=…            lista de quizzes        (só com token)
GET /admin/q/{id}?token=…     administra um quiz     (só com token; {id} = 1000..9999)
GET /q/{id}                   entrada do jogador     (pública, celular)
```

O `{id}` é o inteiro de 4 dígitos sorteado **em memória** a cada boot (`18` §2.4) — reiniciar
invalida link/QR já compartilhado (P-41).

O token nasce a cada boot e é impresso no stdout — não há persistência de identidade de admin.
