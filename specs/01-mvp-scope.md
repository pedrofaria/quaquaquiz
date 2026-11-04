# 01 — Escopo do MVP

> ⚠️ **SUPERADO pelo pivot de 2026-11-03** (`specs/16-project-constraints.md`): binário único,
> tudo em memória, quiz em YAML, resultado em MD. Não implemente este documento; ele será
> reescrito. Ver `CAPTURE` C-02…C-07.


Regra: **se não está na §2, não implemente.** Ideias novas vão para a §6.

## 1. Definição do MVP

> Uma instituição consegue: criar um quiz com perguntas de múltipla escolha, rodar uma partida ao
> vivo com até **200 participantes simultâneos**, ver placar em tempo real, encerrar com pódio,
> consultar o relatório da sessão, exportar CSV — e também aplicar o mesmo quiz por link assíncrono.

## 2. Requisitos funcionais (IDs citáveis em testes e PRs)

### 2.1 Contas e acesso

| ID | Requisito | Prioridade |
|---|---|---|
| R-AUTH-01 | Login com e-mail + senha; sessão por cookie httpOnly (30 dias, renovação deslizante) | Must |
| R-AUTH-02 | Papéis: `admin`, `host`, `player`. `admin` criado no primeiro boot via env; `admin` cria `host` por convite/registro controlado | Must |
| R-AUTH-03 | Logout invalida a sessão no servidor | Must |
| R-AUTH-04 | Troca de senha exigindo a senha atual | Must |
| R-AUTH-05 | Participante de partida ao vivo **não** precisa de conta (PIN + apelido) | Must |
| R-AUTH-06 | Recuperação de senha por e-mail | **Out** (depende de SMTP; backlog) |

### 2.2 Autoria de quiz (`host`/`admin`)

| ID | Requisito | Prioridade |
|---|---|---|
| R-QUIZ-01 | CRUD de quiz: título (3–120), descrição (≤ 500), capa opcional | Must |
| R-QUIZ-02 | CRUD de perguntas: enunciado (1–300), imagem opcional, 2–6 alternativas, ≥1 correta | Must |
| R-QUIZ-03 | Tipos de pergunta: `single_choice`, `multi_choice`, `true_false` | Must |
| R-QUIZ-04 | Por pergunta: `timeLimitSec` (5–120, default 20) e `points` (0–2000, default 1000) | Must |
| R-QUIZ-05 | Reordenar perguntas e alternativas (drag-and-drop) | Must |
| R-QUIZ-06 | Duplicar quiz inteiro | Should |
| R-QUIZ-07 | "Quiz publicável" só com ≥ 1 pergunta e todas válidas; bloqueia publicar incompleto com lista de erros | Must |
| R-QUIZ-08 | Upload de imagem (png/jpeg/webp, ≤ 2 MB) para pergunta/capa | Must |
| R-QUIZ-09 | Explicação opcional por pergunta, exibida no fim (`explanation`, ≤ 500) | Should |
| R-QUIZ-10 | Importar quiz de CSV | **Out** (backlog) |

### 2.3 Partida ao vivo (`live`)

| ID | Requisito | Prioridade |
|---|---|---|
| R-LIVE-01 | Host abre sessão a partir de um quiz → gera **PIN de 6 dígitos** único entre sessões abertas | Must |
| R-LIVE-02 | Participante entra com PIN + apelido (2–20 chars, único na sala, moderado) | Must |
| R-LIVE-03 | Lobby mostra jogadores entrando em tempo real; host vê contagem | Must |
| R-LIVE-04 | Host controla o fluxo: iniciar → próxima pergunta → fechar pergunta → ver placar → encerrar | Must |
| R-LIVE-05 | Contagem regressiva sincronizada; servidor fecha a pergunta ao fim do tempo | Must |
| R-LIVE-06 | Pontuação por acerto + velocidade + streak (`specs/07`) | Must |
| R-LIVE-07 | Placar parcial entre perguntas (top 10 + posição do próprio jogador) | Must |
| R-LIVE-08 | Pódio final (top 3) + lista completa | Must |
| R-LIVE-09 | Host pode expulsar participante e reiniciar sessão | Should |
| R-LIVE-10 | Reconexão: jogador que cai volta para o mesmo estado, sem perder score | Must |
| R-LIVE-11 | Host vê, por pergunta, quantos já responderam | Must |
| R-LIVE-12 | Chat/reações entre jogadores | **Out** (backlog) |
| R-LIVE-13 | Modo equipe (times) | **Out** (backlog) |

### 2.4 Partida assíncrona (`async`)

| ID | Requisito | Prioridade |
|---|---|---|
| R-ASYNC-01 | Host gera link compartilhável com código curto (8 chars) para um quiz | Must |
| R-ASYNC-02 | Participante abre o link, informa apelido (conta opcional) e responde no seu ritmo | Must |
| R-ASYNC-03 | Resultado final imediato ao participante (acertos/total, tempo) | Must |
| R-ASYNC-04 | Prazo opcional (`expiresAt`) e limite de respostas por link | Should |
| R-ASYNC-05 | Pontuação no assíncrono: acerto conta, velocidade **não** pontua | Must |

### 2.5 Resultados e relatórios

| ID | Requisito | Prioridade |
|---|---|---|
| R-REP-01 | Lista de sessões do host com data, quiz, nº de participantes, status | Must |
| R-REP-02 | Detalhe da sessão: ranking, acerto por pergunta, distribuição por alternativa, tempo médio | Must |
| R-REP-03 | Exportação CSV da sessão (participante × pergunta) | Must |
| R-REP-04 | Dashboard do host na home: quizzes, sessões recentes | Must |
| R-REP-05 | Gráficos históricos / comparativo entre sessões | **Out** (backlog) |

### 2.6 Administração

| ID | Requisito | Prioridade |
|---|---|---|
| R-ADM-01 | `admin` lista usuários e cria/desativa hosts | Must |
| R-ADM-02 | `admin` vê todas as sessões (auditoria) | Should |
| R-ADM-03 | Configurações da instância (nome, logo) | Should |
| R-ADM-04 | SSO / OAuth | **Out** |

### 2.7 Plataforma

| ID | Requisito | Prioridade |
|---|---|---|
| R-PLAT-01 | UI 100% em pt-BR | Must |
| R-PLAT-02 | Acessível: teclado navegável, contraste AA, ARIA nos componentes Radix | Must |
| R-PLAT-03 | Deploy com 1 imagem Docker + compose; healthcheck `/health` | Must |
| R-PLAT-04 | Sem chamada externa obrigatória (fontes, CDN, telemetria) | Must |
| R-PLAT-05 | Responsivo: jogador mobile 360 px+, host desktop 1280 px+ | Must |

## 3. Limites numéricos do MVP (fonte única)

| Item | Valor |
|---|---|
| Participantes por sessão ao vivo | **200** (testado a 200 em `scripts/load`) |
| Sessões ativas simultâneas na instância | 20 |
| Perguntas por quiz | 100 |
| Alternativas por pergunta | 2–6 |
| PIN | 6 dígitos, único entre sessões `lobby|running` |
| Apelido | **até 64 caracteres** (C-30 substitui o 2–20 do draft) |
| Tamanho de upload | 2 MB |
| Rate limit de resposta | 1 por pergunta por participante |

## 4. Critérios de aceite do MVP (demo roteirizada)

Um humano, numa instância limpa, consegue:

1. Logar como host e criar um quiz de 5 perguntas com imagens em < 10 min.
2. Entrar como `admin`, criar um host novo, e esse host logar.
3. Abrir sessão ao vivo, 3 celulares entrarem no PIN, e a partida rodar do lobby ao pódio.
4. Derrubar a rede de um celular no meio e, ao voltar, ele retomar com o score correto.
5. Encerrar e baixar o CSV com as respostas.
6. Gerar link assíncrono do mesmo quiz e responder do início ao fim em outro navegador.
7. `docker compose up` numa máquina limpa sobe tudo funcionando com dados persistentes.

## 5. Fora do MVP — resumo

Multi-tenant, cobrança, SSO/OAuth, app mobile nativo, chat/reações, times, importação CSV,
recuperação de senha por e-mail, editor colaborativo, geração de perguntas por IA, integração LMS,
notificações push, temas avançados, i18n além de pt-BR (estrutura preparada, sem traduções).

## 6. Backlog pós-MVP (ideias aceitas, não implementar agora)

- B-01 Times/equipes com placar agregado.
- B-02 Chat e reações (emoji) durante o lobby.
- B-03 Tipos de pergunta: resposta curta, ordenação, "nuvem de palavras", enquetes sem resposta certa.
- B-04 Importação/exportação de quiz em CSV/JSON (portabilidade).
- B-05 Recuperação de senha por SMTP configurável.
- B-06 Webhooks/API pública com token para integrações.
- B-07 Modo "apresentação" com tela cheia e QR code grande para entrada.
- B-08 Cache de estado de sala em Redis para escalar horizontalmente.
- B-09 Notificações por e-mail ao fim da sessão (relatório para o host).
