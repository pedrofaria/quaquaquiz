# 12 — Ambiente de desenvolvimento e operação

> 🗄️ **APOSENTADO (2026-11-03).** Não há Docker, Postgres, pnpm workspace nem migrações. Build e
> execução estão em [`02`](02-architecture.md) §3–§4 e os comandos em
> [`13`](13-roadmap.md) §0 (`make dev/build/test/verify`). **Não implemente nada daqui.**


## 1. Pré-requisitos

| Ferramenta | Versão | Verificação |
|---|---|---|
| Node.js | 22 LTS | `node -v` |
| pnpm | 9+ | `pnpm -v` (`corepack enable` se faltar) |
| Docker + Compose | 24+ | `docker compose version` |
| Git | 2.40+ | `git --version` |

Windows: use **WSL2** (caminho dentro do WSL, não `C:\...`) — watchers e symlinks do pnpm quebram
em disco NTFS montado. macOS/Linux: nativo.

## 2. Primeira execução

```bash
git clone git@github.com:<org>/quaquaquiz.git
cd quaquaquiz
pnpm install
cp .env.example .env
# gere um segredo forte:
node -e "console.log(require('crypto').randomBytes(32).toString('base64url'))"
# cole em SESSION_SECRET no .env
docker compose -f docker/docker-compose.dev.yml up -d      # postgres :5432
pnpm db:migrate
pnpm db:seed
pnpm dev                                                    # :3000 api  · :5173 web
```

Usuários do seed (dev apenas): `admin@qq.local` / `host@qq.local` com senha em `SEED_PASSWORD`
(default `dev-password-123`; **recusa rodar em produção**).

## 3. Variáveis de ambiente (`.env.example`)

```dotenv
# --- obrigatórias ---
NODE_ENV=development
DATABASE_URL=postgres://qq:qq@localhost:5432/quaquaquiz
SESSION_SECRET=            # >= 32 bytes, base64url
# --- opcionais (default entre parênteses) ---
PORT=3000                  # (3000)
HOST=0.0.0.0               # (0.0.0.0)
PUBLIC_ORIGIN=http://localhost:5173   # base de links/QR; em prod: https://quiz.suaescola.org
TRUST_PROXY=false          # (false) true atrás de proxy TLS
ALLOW_REGISTER=true        # (true em dev, false em prod)
ADMIN_EMAIL=               # cria admin no 1º boot se não houver admin
ADMIN_PASSWORD=            # idem; exige troca no 1º login
UPLOAD_DIR=./.data/uploads # (/data em docker)
MAX_UPLOAD_BYTES=2097152   # (2 MB)
LOG_LEVEL=info             # (info)
DATABASE_URL_TEST=postgres://qq:qq@localhost:55432/quaquaquiz_test
SEED_PASSWORD=dev-password-123
```

`config.ts` valida tudo com Zod e **falha o boot** com mensagem listando as chaves inválidas.
Produção (`NODE_ENV=production`) exige: `SESSION_SECRET` ≥ 32 bytes, `PUBLIC_ORIGIN` https,
`ALLOW_REGISTER` explícito.

## 4. Scripts do workspace (raiz `package.json`)

```json
{
  "scripts": {
    "dev": "concurrently -n api,web -c blue,magenta \"pnpm --filter @qq/server dev\" \"pnpm --filter @qq/web dev\"",
    "build": "pnpm --filter @qq/web build && pnpm --filter @qq/server build",
    "start": "node apps/server/dist/main.js",
    "test": "vitest run --coverage",
    "test:watch": "vitest",
    "test:e2e": "playwright test",
    "test:contract": "vitest run contract",
    "test:load": "k6 run scripts/load/live-200.js",
    "lint": "eslint . && prettier --check .",
    "format": "prettier --write .",
    "typecheck": "pnpm -r exec tsc --noEmit",
    "verify": "pnpm lint && pnpm typecheck && pnpm test && pnpm build",
    "db:generate": "drizzle-kit generate --config packages/db/drizzle.config.ts",
    "db:migrate": "tsx packages/db/src/migrate.ts",
    "db:seed": "tsx packages/db/src/seed.ts",
    "db:reset": "tsx scripts/reset.ts"
  }
}
```

`pnpm verify` é o portão. Se demora > 4 min em máquina decente, otimize (não remova testes).

## 5. Fluxo dev do frontend

- Vite em `:5173` com proxy `/api` e `/ws` para `:3000` (`server.proxy` + `ws: true`).
- Em produção o servidor Fastify serve `apps/web/dist` com fallback SPA (exceto `/api`, `/ws`,
  `/uploads`, `/health`).
- Hot reload do servidor: `tsx watch src/main.ts` com restart; estado de sala em memória **é
  perdido** — normal em dev (documente no README).

## 6. Docker

`docker/Dockerfile` (multi-stage):

```dockerfile
FROM node:22-bookworm-slim AS base
RUN corepack enable
WORKDIR /app
COPY pnpm-lock.yaml package.json pnpm-workspace.yaml ./
COPY apps/*/package.json packages/*/package.json ./   # (via cópia explícita por diretório)
RUN pnpm install --frozen-lockfile

FROM base AS build
COPY . .
RUN pnpm build

FROM node:22-bookworm-slim AS runtime
RUN corepack enable && apt-get update && apt-get install -y --no-install-recommends \
    dumb-init && rm -rf /var/lib/apt/lists/*
ENV NODE_ENV=production
WORKDIR /app
COPY --from=build /app/apps/server/dist ./dist
COPY --from=build /app/apps/web/dist ./public
COPY --from=build /app/packages/db/src/migrations ./migrations
COPY --from=build /app/package.json /app/pnpm-lock.yaml ./
RUN pnpm install --prod --frozen-lockfile
EXPOSE 3000
USER node
ENTRYPOINT ["dumb-init","--"]
CMD ["sh","-c","node dist/migrate.js && node dist/main.js"]
```

`docker/docker-compose.yml`:

```yaml
services:
  db:
    image: postgres:16-alpine
    environment:
      POSTGRES_USER: qq
      POSTGRES_PASSWORD: ${POSTGRES_PASSWORD:?defina POSTGRES_PASSWORD}
      POSTGRES_DB: quaquaquiz
    volumes: [qq_pg:/var/lib/postgresql/data]
    healthcheck:
      test: ["CMD-SHELL","pg_isready -U qq -d quaquaquiz"]
      interval: 5s
  app:
    build: { context: .., dockerfile: docker/Dockerfile }
    environment:
      NODE_ENV: production
      DATABASE_URL: postgres://qq:${POSTGRES_PASSWORD}@db:5432/quaquaquiz
      SESSION_SECRET: ${SESSION_SECRET}
      PUBLIC_ORIGIN: ${PUBLIC_ORIGIN}
      TRUST_PROXY: "true"
    ports: ["3000:3000"]
    volumes: [qq_data:/data]
    depends_on: { db: { condition: service_healthy } }
    healthcheck:
      test: ["CMD","node","-e","fetch('http://127.0.0.1:3000/health').then(r=>process.exit(r.ok?0:1)).catch(()=>process.exit(1))"]
      interval: 10s
volumes: { qq_pg: {}, qq_data: {} }
```

## 7. Operação (para quem instala)

| Tarefa | Comando |
|---|---|
| Subir | `docker compose up -d` (primeiro boot roda migrações) |
| Ver logs | `docker compose logs -f app` |
| Backup | `docker compose exec -T db pg_dump -U qq quaquaquiz \| gzip > backup-$(date +%F).sql.gz` |
| Restore | `gunzip -c backup.sql.gz \| docker compose exec -T db psql -U qq quaquaquiz` |
| Backup de uploads | `docker run --rm -v qq_data:/data -v $PWD:/out alpine tar czf /out/uploads.tgz -C /data .` |
| Atualizar | `git pull && docker compose build && docker compose up -d` |
| Reset total (⚠️ apaga dados) | `docker compose down -v` |

TLS: colocar Caddy/Traefik na frente (ver `docker/Caddyfile`), com `PUBLIC_ORIGIN=https://…` e
`TRUST_PROXY=true`.

## 8. Troubleshooting

| Sintoma | Causa provável | Ação |
|---|---|---|
| `SESSION_SECRET` inválido no boot | < 32 bytes / ausente | gerar com o comando da §2 |
| WS não conecta em dev | proxy do Vite sem `ws: true` | corrigir `vite.config.ts` |
| `ECONNREFUSED 5432` | Postgres dev não subiu | `docker compose -f docker/docker-compose.dev.yml up -d` |
| Testes de integração lentos | criando schema por teste | reutilizar schema por arquivo + truncate |
| PIN sempre colidindo | índice parcial não criado | conferir migração de `sessions_pin_active_uq` |
| Upload 413 | limite do Fastify ≠ 2 MB | alinhar `limits.fileSize` e `MAX_UPLOAD_BYTES` |
| `pnpm dev` no Windows lento | projeto em disco NTFS | mover para o WSL |

## 9. Convenções de Git

- Branches: `feat/m<N>-slug`, `fix/slug`, `docs/slug`, `chore/slug`.
- Commits: Conventional Commits (`feat`, `fix`, `docs`, `test`, `refactor`, `perf`, `chore`),
  escopo = área (`feat(scoring)`, `fix(ws)`, `test(auth)`).
- Um commit = uma intenção; nunca commitar `pnpm verify` vermelho.
- PR: descrição com "o que / por quê / como testei", link para milestone e requisitos (`R-xx`).
- Tag de release: `v0.x.y` ao fechar milestones M3, M5, M7, M9.
