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
| Frontend | **Vue.js 3 + Vite + Tailwind CSS 4**, componentes com **Nuxt UI** (plugin Vite, **sem Nuxt**) | C-04, C-44 |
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
| Ordem do build do frontend | `vite build` **antes** de `vue-tsc` (F-01: as declarações automáticas só existem depois do build) |

## 4. Vue puro + Nuxt UI (decidido: **sem Nuxt**)

O **Nuxt UI v4** funciona em projeto Vue comum via plugin do Vite — Nuxt é **opcional**
(fonte: [guia oficial de instalação em Vue](https://ui.nuxt.com/docs/getting-started/installation/vue),
consultado em 2026-11-03). É o caminho mais simples para este projeto: **um `vite.config.ts`, sem
`nuxt.config.ts`, sem SSR, sem `nuxi generate`**.

Configuração canônica (as três peças mínimas):

```ts
// vite.config.ts
import { defineConfig } from 'vite'
import vue from '@vitejs/plugin-vue'
import ui from '@nuxt/ui/vite'
export default defineConfig({ plugins: [vue(), ui()] })
```
```ts
// src/main.ts
import './styles/main.css'
import { createApp } from 'vue'
import ui from '@nuxt/ui/vue-plugin'
createApp(App).use(router).use(ui).mount('#app')
```
```css
/* src/styles/main.css */
@import "tailwindcss";
@import "@nuxt/ui";
```

**Três armadilhas conhecidas (viram requisito de build, não de gosto):**

| # | Armadilha | Requisito |
|---|---|---|
| F-01 | `unplugin-auto-import`/`unplugin-vue-components` geram `auto-imports.d.ts` e `components.d.ts` **só quando o Vite roda** | `.gitignore` nesses dois arquivos + incluí-los no `tsconfig` + **type-check depois do build** (senão `Cannot find name 'useToast'` em checkout limpo) |
| F-02 | `UApp` é obrigatório para Toast/Tooltip/overlays | envolver a raiz: `<UApp><RouterView /></UApp>` |
| F-03 | overlays/stacking quebram sem contexto de isolamento | `<div id="app" class="isolate">` no `index.html` |

Roteamento: **`vue-router`** com history do navegador. Como o binário serve a SPA, o servidor Go
precisa de fallback para `index.html` em rotas de navegação (nunca em `/api`, `/ws`, `/assets`).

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

**Nada mais está aberto aqui.** As decisões de arquitetura estão fechadas (Go, Vue/Nuxt UI, embed,
porta, descoberta, ciclo de vida, fluxo do jogador, resultado em MD). O que falta são escolhas de
detalhe, todas concentradas em [`21-v0-decisions.md`](21-v0-decisions.md).

Escolhas de biblioteca que ainda vou registrar como ADR quando o primeiro código existir:

| ⏳ | Questão | Default que vou adotar se não houver objeção |
|---|---|---|
| — | roteador HTTP | **`net/http`** com o roteador por padrão de método do Go 1.22+ (sem framework) |
| — | YAML | **`gopkg.in/yaml.v3`** (única dependência de terceiro do servidor) |
| — | WebSocket | **`nhooyr.io/websocket`** (ou `gorilla/websocket` se o primeiro falhar no build) |
| — | QR code no servidor | gerado no **frontend** (`qrcode` npm) — o servidor não precisa saber desenhar QR |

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
