# 10 — Segurança

> 🗄️ **APOSENTADO (2026-11-03).** Não há login, sessão de usuário, upload de imagem nem CSRF neste
> produto. As regras de segurança vigentes estão em [`17`](17-server-and-admin.md) §1 (token de boot,
> comparação constant-time, `Referrer-Policy`), [`05`](05-api-rest.md) §2/§8 (auth, cabeçalhos, CSP)
> e [`20`](20-player-flow.md) §4 (cookie do jogador). A regra **não vazar gabarito** é a
> [`05`](05-api-rest.md) §7 + teste `T-SEC-1`. **Não implemente nada daqui.**


Modelo de ameaça: instância **single-tenant** exposta na internet, com dados de menores de idade
(nomes/apelidos em contexto escolar/religioso) — tratar como dado pessoal sensível quanto à
minimização. Não há dado financeiro nem senha de terceiros.

## 1. Ameaças priorizadas

| # | Ameaça | Impacto | Controle no MVP |
|---|---|---|---|
| A1 | Vazamento de gabarito pelo cliente (aluno lê `isCorrect` antes de responder) | Integridade do jogo | Sanitização server-side + teste que varre frames (`specs/06` §4) |
| A2 | Alguém entra na sala e responde em nome de outro / vota 50× | Integridade | `participantToken` opaco hasheado; unique `(participant, question)`; 1 resposta por pergunta |
| A3 | Enumeração de PIN e sala alheia | Privacidade | PIN 6 dígitos + rate limit por IP; expiração ao encerrar; sem listagem pública |
| A4 | Host de uma conta acessa quiz/sessão de outro (IDOR) | Privacidade | Checagem de posse em **toda** rota (não só na UI) |
| A5 | XSS via enunciado/apelido | Execução de script no navegador do host | React escapa por padrão; **proibido** `dangerouslySetInnerHTML`; validação rejeita `<script>`? Não — escapes bastam; CSP |
| A6 | Upload de arquivo malicioso (SVG com script, polyglot) | XSS/RCE | Whitelist de mime + magic bytes + re-encode com `sharp` → WebP; SVG **proibido** |
| A7 | CSRF em rotas de escrita | Ação indevida | SameSite=Lax + double-submit `qq_csrf` + checagem de `Origin` |
| A8 | Brute force de login | Account takeover | Argon2id + rate limit + mensagem genérica + audit log |
| A9 | Path traversal em `/uploads` | Leitura de arquivo | Serve por lista branca de `storageKey` (`/^[a-f0-9-]{36}\.webp$/`), nunca por path do usuário |
| A10 | DoS no WS (conexões/respostas em massa) | Queda | Limite por IP (20), frame ≤ 64 KB, 1 resposta/pergunta, backpressure |
| A11 | Segredo vazado em log/erro | Comprometimento | Redação no logger; resposta de erro nunca com stack |
| A12 | Dependência comprometida | RCE | Lockfile commitado, `pnpm audit` no CI, sem postinstall binário |

## 2. Autenticação

| Requisito | Regra |
|---|---|
| Hash de senha | Argon2id, `m=19456 KiB, t=2, p=1` (`@node-rs/argon2` defaults OWASP) |
| Política de senha | ≥ 10 chars, ≤ 200; bloqueia top-1000 comuns (`COMMON_PASSWORDS`); sem exigir símbolo |
| Sessão de usuário | token 32 bytes `base64url`, guardado como `sha256` em `user_sessions`; cookie `qq_session` httpOnly, `Secure` (prod), `SameSite=Lax`, `Path=/`, 30 dias deslizantes |
| Renovação | `last_used_at` atualizado no máx 1×/hora (evita write por request) |
| Logout | `revoked_at` na sessão atual + limpa cookie |
| Troca de senha | revoga todas as outras sessões |
| Token de participante | 32 bytes aleatórios, `sha256` no banco, enviado ao cliente em `POST /play/:pin/join`; usado em header `x-participant-token` e no `hello` WS |
| Comparação de token | `timingSafeEqual` (nunca `===`) |
| Papéis | `admin` > `host` > `player`; verificação em middleware `requireRole` + checagem de posse no recurso |
| Bootstrapping do admin | no boot: se não existe `admin`, cria com `ADMIN_EMAIL`/`ADMIN_PASSWORD` do env e **exige troca no primeiro login** (`mustChangePassword`) |

## 3. Segredos e configuração

- `SESSION_SECRET` (≥ 32 bytes) obrigatório; servidor **não inicia** sem ele em produção.
- Nenhum segredo no repositório; `.env` no `.gitignore`; `.env.example` só com placeholders.
- Falha de config = falha de boot com mensagem clara (Zod em `config.ts`), nunca fallback inseguro.
- Log de config no boot: **lista de chaves**, nunca valores.

## 4. Autorização — matriz de acesso

| Recurso / ação | admin | host (dono) | host (não dono) | player | anônimo |
|---|---|---|---|---|---|
| CRUD quiz | ✅ | ✅ | ❌ 403 | ❌ | ❌ 401 |
| Ver quiz incl. gabarito | ✅ | ✅ | ❌ | ❌ | ❌ |
| Criar sessão | ✅ | ✅ do seu quiz | ❌ | ❌ | ❌ |
| Controlar sessão (start/next/end) | ✅ | ✅ | ❌ | ❌ | ❌ |
| Entrar na sala (join) | ✅ | — | — | ✅ | ✅ (com PIN) |
| Responder | — | — | — | ✅ (próprio) | ✅ (com token) |
| Ver resultados | ✅ | ✅ | ❌ | ❌ | ❌ |
| Exportar CSV | ✅ | ✅ | ❌ | ❌ | ❌ |
| Listar usuários / criar host | ✅ | ❌ | ❌ | ❌ | ❌ |

Implementação obrigatória: função `assertCan(user, action, resource)` em
`apps/server/src/http/plugins/auth.ts`, com testes de **cada célula ❌** (matriz → testes em
`specs/11` §4, T-SEC-1).

## 5. Regras anti-vazamento de gabarito (repetição deliberada)

1. `GET /quizzes/:id` retorna `isCorrect` **apenas** se o solicitante é o dono/admin. Rota pública
   de quiz **não existe**.
2. `sanitizeQuestion()` é o **único** caminho de serialização de `question`/`choice` para
   `play/*`, `a/*` e para o WS. Nenhuma rota dessas áreas monta DTO manualmente.
3. Teste de varredura: durante uma partida de integração, todo frame emitido antes de
   `question_closed` é serializado em JSON e o teste falha se contiver `isCorrect`,
   `correctChoiceIds` ou `explanation` (explicação também entrega a resposta).
4. `explanation` só é enviada em `question_closed` / `/a/:code/finish`.

## 6. Cabeçalhos e transporte

- `@fastify/helmet`: `X-Content-Type-Options: nosniff`, `Referrer-Policy: no-referrer`,
  `X-Frame-Options: DENY`, `Cross-Origin-Opener-Policy: same-origin`.
- CSP (produção):
  `default-src 'self'; script-src 'self'; style-src 'self' 'unsafe-inline'; img-src 'self' data: blob:; connect-src 'self' ws: wss:; font-src 'self'; object-src 'none'; base-uri 'none'; frame-ancestors 'none'; form-action 'self'`
  → sem `unsafe-eval`, sem CDN. `style-src 'unsafe-inline'` só porque o Tailwind emite style inline em
  alguns componentes do Radix; documentar se puder remover.
- TLS: terminado no proxy (Caddy/compose); cookie `Secure` em prod; `trustProxy: true` no Fastify
  **somente** atrás de proxy (`TRUST_PROXY=true`).

## 7. Uploads (detalhe)

```
1. multipart com limite de 2 MB (@fastify/multipart, limits.fileSize)
2. ler primeiros 12 bytes → magic bytes: PNG (89 50 4E 47), JPEG (FF D8 FF), WEBP (RIFF....WEBP)
3. rejeitar se `file.mimetype` não ∈ {image/png,image/jpeg,image/webp} (415) — junto com (2)
4. decodificar com sharp; erros → 422 INVALID_IMAGE
5. limites sharp: 4096x4096; rejeitar bombas (pixels > 16 M)
6. re-encode WebP q=82, sem metadados (.withMetadata({})) → strip EXIF/GPS
7. gravar em /data/uploads/<uuidv4>.webp com permissões 0644
8. servir por GET /uploads/:key com whitelist de regex + Cache-Control: public, max-age=31536000, immutable
9. registrar em `uploads`; apagar arquivo órfão se o quiz/pergunta for excluído (job no boot)
```

## 8. Privacidade e dados pessoais

- Minimização: em partida ao vivo guardamos apenas `nickname` (não IP, não e-mail).
- `ip_hash` = `sha256(ip + SESSION_SECRET)`, só para rate limit/auditoria — IP em claro nunca é
  persistido.
- Direito ao esquecimento: `DELETE /sessions/:id` (host/admin) apaga participantes e respostas;
  `PATCH /admin/users/:id {isActive:false}` + anonimização opcional (`nickname → "Participante"`).
- Sem analytics/telemetria de terceiros, sem cookies além dos dois funcionais.
- Retenção: sessões nunca expiram no MVP; documentar política ao cliente no deploy.

## 9. CI e supply chain

- `pnpm audit --prod` no CI (falha em `high`/`critical`).
- `pnpm install --frozen-lockfile` sempre; lockfile commitado.
- Dependabot/renovação manual; toda atualização passa por `pnpm verify` + e2e.
- Build reprodutível: imagem Docker com `pnpm install --frozen-lockfile` e Node pinado.

## 10. Checklist de revisão de segurança (por PR que toca servidor)

- [ ] Toda entrada nova passa por Zod?
- [ ] Toda rota nova tem checagem de autenticação **e** autorização?
- [ ] Algum DTO novo vaza `isCorrect`, `explanation`, `passwordHash`, `tokenHash`?
- [ ] Algum log novo imprime token, senha, IP em claro ou gabarito?
- [ ] Query SQL parametrizada (Drizzle/`sql` com placeholders)? Sem concatenação?
- [ ] Novo endpoint público tem rate limit?
- [ ] Erros novos usam `problem+json` com `code` estável?
