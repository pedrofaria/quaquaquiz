# quaquaquiz

Plataforma de quiz **all-in-one**, single-tenant e self-hosted: crie quizzes, rode partidas
**ao vivo** (estilo Kahoot: host projeta, jogadores entram com PIN pelo celular) e aplique quizzes
**assíncronos** por link — com placar em tempo real, relatórios e exportação CSV.

> Este repositório é **spec-driven**: a implementação é feita por um agente de IA seguindo
> [`AGENTS.md`](./AGENTS.md) e a especificação completa em [`specs/`](./specs/INDEX.md).
> Comece por `AGENTS.md`.

## Status

🚧 **Especificação pronta, implementação não iniciada** (milestone M0 pendente).
Veja [`specs/13-roadmap.md`](./specs/13-roadmap.md) e [`specs/PROGRESS.md`](./specs/PROGRESS.md).

## Em 30 segundos

| Aspecto | Decisão |
|---|---|
| Forma | Web app single-tenant, self-hosted (1 instância por cliente) |
| Stack | TypeScript · Node 22 · Fastify 5 · React 19 + Vite · PostgreSQL 16 · Drizzle |
| Realtime | WebSocket nativo (`ws`) com servidor autoritativo de tempo/score |
| Deploy | 1 imagem Docker (API + WS + SPA) + Postgres, via `docker compose` |
| Idioma da UI | pt-BR (estrutura pronta para i18n) |
| Não é | SaaS multi-tenant, app mobile, marketplace de quizzes |

## Documentos

- [`AGENTS.md`](./AGENTS.md) — contrato de execução para o agente implementador
- [`specs/INDEX.md`](./specs/INDEX.md) — índice completo da especificação
- [`IDEA.md`](./IDEA.md) — a ideia original, em uma linha

## Para humanos

Quando houver código, o quickstart estará aqui:

```bash
pnpm install
cp .env.example .env      # preencha DATABASE_URL e SESSION_SECRET
pnpm dev                  # http://localhost:5173
```

Licença: a definir (ver `specs/14-decisions-adr.md`, ADR-0001).
