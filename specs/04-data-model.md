# 04 — Modelo de dados (PostgreSQL 16)

> ⚠️ **SUPERADO pelo pivot de 2026-11-03** (`specs/16-project-constraints.md`): binário único,
> tudo em memória, quiz em YAML, resultado em MD. Não implemente este documento; ele será
> reescrito. Ver `CAPTURE` C-02…C-07.


> Verdade executável: `packages/db/src/schema/*.ts` (Drizzle). Este documento é a referência legível
> e deve ser mantido em sincronia. Tipos aqui são `snake_case` como no banco.

## 1. Convenções

- PK: `id uuid` gerado no servidor (UUID v7 — ordenável). Nunca `serial`.
- Timestamps: `timestamptz`, sempre UTC. `created_at`/`updated_at` em quase tudo.
- Enums nativos do Postgres (`CREATE TYPE`) para `user_role`, `question_type`, `session_mode`,
  `session_status`.
- Textos com `CHECK (char_length(...))` onde há limite de UI.
- Nada de `ON DELETE CASCADE` em `answers` a partir de `sessions`? **Sim, cascade** — um quiz/sessão
  apagado leva junto respostas (right to erasure). Quiz só apaga de fato se `archivedAt` já setado e
  via `admin`; o caminho normal é arquivar.

## 2. DDL

```sql
CREATE TYPE user_role      AS ENUM ('admin','host','player');
CREATE TYPE question_type  AS ENUM ('single_choice','multi_choice','true_false');
CREATE TYPE session_mode   AS ENUM ('live','async');
CREATE TYPE session_status AS ENUM (
  'lobby','question_open','question_closed','leaderboard','finished','cancelled','running','closed'
);

CREATE TABLE users (
  id            uuid PRIMARY KEY,
  email         citext,                       -- requer extensão citext
  password_hash text NOT NULL,
  display_name  text NOT NULL CHECK (char_length(display_name) BETWEEN 2 AND 60),
  role          user_role NOT NULL DEFAULT 'player',
  is_active     boolean NOT NULL DEFAULT true,
  created_at    timestamptz NOT NULL DEFAULT now(),
  updated_at    timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX users_email_uq ON users (email) WHERE email IS NOT NULL;

CREATE TABLE uploads (
  id          uuid PRIMARY KEY,
  owner_id    uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  kind        text NOT NULL DEFAULT 'image',
  mime        text NOT NULL,
  bytes       integer NOT NULL CHECK (bytes > 0),
  width       integer,
  height      integer,
  storage_key text NOT NULL UNIQUE,
  created_at  timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE quizzes (
  id                   uuid PRIMARY KEY,
  owner_id             uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  title                text NOT NULL CHECK (char_length(title) BETWEEN 3 AND 120),
  description          text CHECK (char_length(description) <= 500),
  cover_image_id       uuid REFERENCES uploads(id) ON DELETE SET NULL,
  default_time_limit_sec integer NOT NULL DEFAULT 20
                       CHECK (default_time_limit_sec BETWEEN 5 AND 120),
  settings             jsonb NOT NULL DEFAULT '{}'::jsonb,
  archived_at          timestamptz,
  created_at           timestamptz NOT NULL DEFAULT now(),
  updated_at           timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX quizzes_owner_idx ON quizzes (owner_id, updated_at DESC) WHERE archived_at IS NULL;

CREATE TABLE questions (
  id             uuid PRIMARY KEY,
  quiz_id        uuid NOT NULL REFERENCES quizzes(id) ON DELETE CASCADE,
  position       integer NOT NULL CHECK (position >= 0),
  type           question_type NOT NULL,
  prompt         text NOT NULL CHECK (char_length(prompt) BETWEEN 1 AND 300),
  image_id       uuid REFERENCES uploads(id) ON DELETE SET NULL,
  explanation    text CHECK (char_length(explanation) <= 500),
  time_limit_sec integer NOT NULL CHECK (time_limit_sec BETWEEN 5 AND 120),
  points         integer NOT NULL DEFAULT 1000 CHECK (points BETWEEN 0 AND 2000),
  created_at     timestamptz NOT NULL DEFAULT now(),
  updated_at     timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX questions_quiz_position_uq ON questions (quiz_id, position)
  DEFERRABLE INITIALLY DEFERRED;

CREATE TABLE choices (
  id          uuid PRIMARY KEY,
  question_id uuid NOT NULL REFERENCES questions(id) ON DELETE CASCADE,
  position    integer NOT NULL CHECK (position >= 0),
  text        text NOT NULL CHECK (char_length(text) BETWEEN 1 AND 120),
  is_correct  boolean NOT NULL DEFAULT false
);
CREATE UNIQUE INDEX choices_question_position_uq ON choices (question_id, position)
  DEFERRABLE INITIALLY DEFERRED;

CREATE TABLE sessions (
  id                     uuid PRIMARY KEY,
  quiz_id                uuid NOT NULL REFERENCES quizzes(id) ON DELETE CASCADE,
  host_id                uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  mode                   session_mode NOT NULL,
  status                 session_status NOT NULL,
  pin                    text CHECK (pin ~ '^[0-9]{6}$'),
  join_code              text CHECK (join_code ~ '^[A-Z0-9]{8}$'),
  current_question_index integer NOT NULL DEFAULT -1,
  question_order         uuid[] NOT NULL DEFAULT '{}',
  settings               jsonb NOT NULL DEFAULT '{}'::jsonb,
  max_responses          integer CHECK (max_responses > 0),
  expires_at             timestamptz,
  started_at             timestamptz,
  ended_at               timestamptz,
  created_at             timestamptz NOT NULL DEFAULT now(),
  CONSTRAINT sessions_mode_channels CHECK (
    (mode = 'live'  AND pin IS NOT NULL AND join_code IS NULL) OR
    (mode = 'async' AND pin IS NULL     AND join_code IS NOT NULL)
  )
);
-- PIN único apenas entre sessões vivas
CREATE UNIQUE INDEX sessions_pin_active_uq ON sessions (pin)
  WHERE pin IS NOT NULL AND status IN ('lobby','question_open','question_closed','leaderboard');
CREATE UNIQUE INDEX sessions_join_code_uq ON sessions (join_code) WHERE join_code IS NOT NULL;
CREATE INDEX sessions_host_idx ON sessions (host_id, created_at DESC);

CREATE TABLE participants (
  id           uuid PRIMARY KEY,
  session_id   uuid NOT NULL REFERENCES sessions(id) ON DELETE CASCADE,
  user_id      uuid REFERENCES users(id) ON DELETE SET NULL,
  nickname     text NOT NULL CHECK (char_length(nickname) BETWEEN 2 AND 20),
  nickname_key text NOT NULL,                -- lower(trim(nickname)), para unicidade
  avatar_seed  text NOT NULL,
  token_hash   text NOT NULL,
  score        integer NOT NULL DEFAULT 0,
  streak       integer NOT NULL DEFAULT 0,
  kicked_at    timestamptz,
  joined_at    timestamptz NOT NULL DEFAULT now(),
  last_seen_at timestamptz NOT NULL DEFAULT now()
);
-- unicidade de apelido só em partidas ao vivo (I-P2)
CREATE UNIQUE INDEX participants_live_nick_uq ON participants (session_id, nickname_key);
CREATE INDEX participants_session_score_idx ON participants (session_id, score DESC);

CREATE TABLE answers (
  id             uuid PRIMARY KEY,
  session_id     uuid NOT NULL REFERENCES sessions(id) ON DELETE CASCADE,
  participant_id uuid NOT NULL REFERENCES participants(id) ON DELETE CASCADE,
  question_id    uuid NOT NULL REFERENCES questions(id) ON DELETE CASCADE,
  choice_ids     uuid[] NOT NULL,
  submitted_at   timestamptz NOT NULL,
  elapsed_ms     integer NOT NULL CHECK (elapsed_ms >= 0),
  is_correct     boolean NOT NULL,
  points_awarded integer NOT NULL CHECK (points_awarded >= 0),
  streak_after   integer NOT NULL DEFAULT 0,
  CONSTRAINT answers_one_per_question UNIQUE (participant_id, question_id)
);
CREATE INDEX answers_session_question_idx ON answers (session_id, question_id);

CREATE TABLE sessions_events (        -- trilha da sessão (auditoria/replay leve)
  id         bigserial PRIMARY KEY,
  session_id uuid NOT NULL REFERENCES sessions(id) ON DELETE CASCADE,
  type       text NOT NULL,
  payload    jsonb NOT NULL DEFAULT '{}'::jsonb,
  created_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX sessions_events_idx ON sessions_events (session_id, id);

CREATE TABLE audit_log (
  id           bigserial PRIMARY KEY,
  actor_user_id uuid REFERENCES users(id) ON DELETE SET NULL,
  action       text NOT NULL,
  target_type  text,
  target_id    uuid,
  ip_hash      text,
  meta         jsonb NOT NULL DEFAULT '{}'::jsonb,
  created_at   timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX audit_log_created_idx ON audit_log (created_at DESC);

CREATE TABLE user_sessions (          -- sessões de login (cookies opacos)
  id         uuid PRIMARY KEY,
  user_id    uuid NOT NULL REFERENCES users(id) ON DELETE CASCADE,
  token_hash text NOT NULL UNIQUE,
  user_agent text,
  ip_hash    text,
  created_at timestamptz NOT NULL DEFAULT now(),
  last_used_at timestamptz NOT NULL DEFAULT now(),
  expires_at timestamptz NOT NULL,
  revoked_at timestamptz
);
CREATE INDEX user_sessions_user_idx ON user_sessions (user_id) WHERE revoked_at IS NULL;
```

## 3. Notas de modelagem

| Tema | Decisão e motivo |
|---|---|
| `citext` | E-mail único case-insensitive sem depender de normalização de app. Requer `CREATE EXTENSION IF NOT EXISTS citext;` na primeira migração. |
| `DEFERRABLE` em `(quiz_id, position)` | Reordenação em transação única troca posições sem violar unique no meio do caminho. |
| `question_order uuid[]` | Snapshot da ordem sorteada; evita junção e mudança retroativa. |
| `settings jsonb` | Poucos campos, variam por versão; validado por Zod, não por check constraint. |
| `participants.score` | Desnormalização com garantia: recálculo por `SUM(answers.points_awarded)`; teste de consistência em `specs/11` §5. |
| `answers.choice_ids uuid[]` | Alternativas escolhidas; integridade garantida no app (não há FK de array). `I-A3` testado. |
| Sem tabela `rooms` | Sala é estado de runtime (memória), não persistido — o durável são `sessions` + `answers`. |
| `token_hash` | Nunca armazenar `participantToken` em claro; mesmo tratamento do cookie de sessão. |

## 4. Índices e performance (alvo: 200 respostas/s)

- `answers` insert ~200/s no pico: `UNIQUE (participant_id, question_id)` cobre o anti-duplicata.
- `participants_session_score_idx` cobre o leaderboard (`ORDER BY score DESC LIMIT 10`).
- `answers_session_question_idx` cobre a estatística por pergunta no relatório.
- Estatística por pergunta pode ser calculada por agregação no relatório (offline do pico) ou
  incrementalmente na sala (memória) — o relatório recalcula do banco (fonte da verdade).
- Nenhum `SELECT *` em rota quente; DTOs explícitos.

## 5. Migrações

- Geradas com `drizzle-kit generate`, **forward-only**, versionadas em `packages/db/src/migrations`.
- Aplicadas no boot do container via advisory lock:
  `SELECT pg_advisory_lock(8241977)` antes de rodar, `pg_advisory_unlock` depois. Isso evita duas
  réplicas migrando ao mesmo tempo.
- Seed (`db:seed`) é **idempotente** e só para dev/demo: 1 admin, 2 hosts, 3 quizzes, e nunca roda
  em `NODE_ENV=production` sem `SEED_ALLOW_PRODUCTION=true`.

## 6. Backup e retenção

- Backup: `pg_dump` diário (documentado em `specs/12` §7); uploads no volume `/data` entram no mesmo
  backup do host.
- Retenção de `answers`/`sessions`: indefinida no MVP (relatórios históricos). Exclusão a pedido via
  `DELETE /api/v1/sessions/:id` (host/admin) apaga participantes e respostas em cascata.
