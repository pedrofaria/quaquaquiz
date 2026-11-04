# 15 — Glossário

Vocabulário canônico. Use estes termos em código, UI e commits — não invente sinônimos.

| Termo | Definição | Não confundir com |
|---|---|---|
| **Quiz** | Conjunto de perguntas de um dono (`ownerId`). Entidade `quizzes`. | "Questionário", "formulário" |
| **Pergunta** / `Question` | Item do quiz, com tipo, tempo e pontos. | "Questão" (sinônimo, use `Question` no código) |
| **Alternativa** / `Choice` | Opção de resposta de uma pergunta. | "Resposta" (resposta = o que o participante escolheu) |
| **Sessão** / `Session` | Uma aplicação de um quiz: partida ao vivo (`live`) ou aplicação por link (`async`). Entidade `sessions`. | "Run", "partida" (use "partida" só na conversa) |
| **Partida ao vivo** | Sessão `mode=live`, síncrona, controlada por um host, com PIN. | Sessão assíncrona |
| **Sessão assíncrona** | Sessão `mode=async`, por link, cada participante no seu ritmo. | Partida ao vivo |
| **Host** | Usuário `role=host` que cria o quiz e controla a partida. | "Apresentador" (sinônimo; `host` no código) |
| **Admin** | Usuário `role=admin`, gerencia hosts e enxerga tudo. | Host |
| **Participante** / `Participant` | Quem responde uma sessão. Anônimo no ao vivo (PIN + apelido) ou identificado no assíncrono. | **Usuário** (conta com login) |
| **Apelido** / `nickname` | Nome exibido do participante (2–20 chars). | `displayName` (do usuário logado) |
| **PIN** | Código de 6 dígitos que abre a partida ao vivo. | `joinCode` (8 chars, link assíncrono) |
| **Join code** | Código de 8 caracteres do link assíncrono (`/a/:code`). | PIN |
| **Sala** / `Room` | Estado em memória de uma sessão ao vivo (conectados, deadline). **Não é tabela.** | Sessão (é o registro durável) |
| **Resposta** / `Answer` | Registro de uma participação numa pergunta: `choiceIds`, tempo, pontos. | Alternativa |
| **Gabarito** | Conjunto de alternativas corretas (`isCorrect`). **Nunca** vai ao cliente antes de `question_closed`. | — |
| **`question_open` / `question_closed`** | Estados da pergunta: aceita / não aceita resposta. | — |
| **Leaderboard** | Ranking parcial ordenado por score com desempate (`specs/07` §6). | Relatório |
| **Pódio** | Top 3 do resultado final. | Leaderboard |
| **Streak** | Acertos consecutivos; gera bônus de até +300. | Score |
| **`basePoints`** | Pontos-base da pergunta (0–2000, default 1000). | Score final (inclui bônus) |
| **`speedFactor`** | Fator 0.5–1.0 aplicado aos pontos conforme o tempo de resposta. | Streak |
| **Grace** | 500 ms de tolerância após o deadline para aceitar resposta atrasada por latência. | Tempo extra |
| **Snapshot da sessão** | Cópia congelada de `settings` e `questionOrder` no início; isola a sessão de edições no quiz. | Configuração do quiz |
| **`participantToken`** | Token opaco que identifica o participante e permite reconexão. Guardado hasheado. | Cookie de sessão de usuário |
| **`qq_session`** | Cookie httpOnly de sessão de usuário logado. | `participantToken` |
| **`qq_csrf`** | Cookie + header de double-submit CSRF. | — |
| **Fora do MVP** | Explicitamente não implementado; ver backlog em `specs/01` §6. | Bug |
| **Milestone (M0…M9)** | Unidade de entrega do roadmap com critério de aceite. | Sprint/ciclo |
| **DoD** | Definition of Done — checklist de `AGENTS.md` §6. | — |
