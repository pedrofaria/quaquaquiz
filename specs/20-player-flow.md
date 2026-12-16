# 20 — Fluxo do jogador

> Capturado de `CAPTURE` C-30 (2026-11-03). É o outro lado de [`19-quiz-lifecycle.md`](19-quiz-lifecycle.md)
> (lado do administrador). O jogador **nunca** vê o painel de administração e nunca recebe o gabarito
> antes da hora.

## 1. Entrada

| Caminho | Como | Detalhe |
|---|---|---|
| Direto | link compartilhado ou **QR code** → `/q/{id}` | pula a digitação do código |
| Manual | página **raiz** (`/`) → digita o **id** (4 dígitos) → segue para o quiz | `17` §7 / D-15 (código inexistente = mensagem genérica) |

Em ambos os casos o jogador cai na **tela de inicialização do quiz**.

## 2. Tela de inicialização

| Elemento | Regra |
|---|---|
| Campo nome | **2 a 20 caracteres** (C-31 — corrige o "até 64" de C-30) |
| Botão | **Entrar** — só habilita com nome válido |
| Ao entrar | **uma sessão de jogador é criada** e os dados vão para um **cookie** |

**Persistência por cookie (decorrência central):** recarregar a página (`F5`, tela bloqueada, celular
que dormiu) **não pode perder o jogador** — nome, sessão e estado são restaurados do cookie.

## 3. Sequência do jogador

```
1. abre a raiz (digita id)  OU  link/QR → /q/{id}
2. tela de inicialização: digita o nome (≤64) → [Entrar]
3. sessão criada + cookie gravado
4. conecta no servidor por WebSocket
5. LOBBY: aguarda o administrador iniciar
   └─ vê os nomes de todos os conectados, EM ORDEM DE CHEGADA
6. administrador inicia → pergunta atual é exibida
   └─ vê o enunciado + TODAS as opções + tempo restante (C-38)
   └─ TOQUE ÚNICO seleciona a opção (não há botão Enviar)
   └─ pode TROCAR a seleção enquanto a pergunta estiver aberta (C-32)
7. quando o tempo acaba OU todos responderam:
   └─ PARCIAL: total de pessoas por opção, com a opção CORRETA em destaque
      + placar parcial top 5 · "…" · sua posição (só se showLeaderboard)
8. repete 6–7 até acabarem as perguntas (com `leaderboardTime` > 0, a próxima pergunta abre sozinha quando o parcial termina; ADR-0105)
9. FIM: placar geral com TODOS os usuários ativos e suas pontuações
```

**Estados de tela do jogador:**

| Estado | Tela |
|---|---|
| `entering` | digitação do nome |
| `connecting` | conectando (WS) — com indicação visível |
| `lobby` | nomes conectados por ordem de chegada |
| `question` | pergunta + opções + tempo restante; seleção tocável |
| `answered` | opção selecionada (editável até fechar), aguardando fechamento |
| `partial_score` | top 5 + "…" + minha posição |
| `finished` | placar geral completo |
| `offline` | reconectando / servidor indisponível |
| `unavailable` | quiz desabilitado, encerrado ou sessão expirada |

## 4. Decorências técnicas

| # | Decorência |
|---|---|
| D-46 | O **servidor** é a autoridade da sessão: o cookie guarda um identificador de jogador + quiz; o servidor valida no handshake do WebSocket (o cliente não envia nome nem posição como verdade) |
| D-47 | O cookie precisa sobreviver a reload ⇒ `Path=/`, persistente o suficiente para a partida, `SameSite=Lax`; pode ser `HttpOnly` (o handshake do WS carrega cookies automaticamente, então o JS não precisa ler nada) |
| D-48 | Nome de até 64 caracteres precisa de **trim**, rejeição de caracteres de controle e escape na renderização (XSS); 64 chars quebram layout se não houver truncamento visual |
| D-49 | O placar parcial **não** pode trafegar a lista completa: só top 5 + a posição do próprio jogador (privacidade + payload pequeno) |
| D-50 | "Todos responderam" precisa ser detectado no **servidor** (contagem de conectados ativos × respostas recebidas), senão um jogador desconectado trava o fechamento |
| D-51 | Reiniciar o servidor **apaga tudo** (memória): o cookie do jogador aponta para uma sessão que não existe mais ⇒ tela `unavailable` com instrução de reentrar, nunca erro cru |
| D-52 | A ordem de chegada exibida no lobby é a ordem de entrada no servidor, não a ordem de conexão do socket (que pode reconectar e ir para o fim) |
| D-53 | **Toque único seleciona** (sem botão Enviar); a seleção **pode ser trocada** enquanto a pergunta está aberta — vale a **última** seleção no instante do fechamento (C-32) |
| D-53b | Se `config.singleTapLock`(nome ⏳ P-65) estiver ligado, o **primeiro toque trava** a resposta: não pode trocar, e a UI precisa deixar isso claro antes do toque |
| D-54 | O jogador precisa ver **qual opção está selecionada** e que ainda pode trocar (texto tipo "toque em outra opção para trocar") — sem confirmação, o jogador não sabe se a resposta contou |
| D-55 | Como não há botão Enviar, o servidor deve **registrar cada seleção** (ou, no mínimo, garantir que a última seleção chegue antes do fechamento — flush no `question_closed`) |
| D-56 | A parcial mostra **contagem por opção** (só números, sem nomes) **e** destaca a opção correta + a escolha do próprio jogador (C-33) |
| D-57 | A parcial **só** inclui o leaderboard se `showLeaderboard: true` (C-34); as contagens por opção aparecem sempre |
| D-58 | Tempo restante **visível** para o jogador (C-38) — é o relógio do servidor, não um contador local |
| D-59 | O placar final e o `.md` listam **todos os que entraram na partida** (C-41), independentemente de conexão no fim ⇒ a lista vem do **registro de participantes**, não do estado de presença. Presença continua existindo, mas só para o lobby e para o fechamento de pergunta (D-50) |
| D-60 | Quem saiu, caiu ou foi banido **aparece na lista com os pontos que fez** — expulsar alguém não apaga a pontuação já registrada |
| D-61 | Como a lista mistura conectados e não conectados, o `.md` e o placar precisam registrar o **estado final** de cada um (conectado / desconectado / removido) para a leitura fazer sentido ⏳ P-68 |
| D-62 | Jogador banido continua **impedido** de reconectar, mas segue no resultado da partida em que entrou |

## 5. Conflitos com o draft anterior (registro honesto)

| Item do draft | Agora | Efeito |
|---|---|---|
| Nome do jogador 2–20 chars (`01`/`03`) | **até 64 chars** | validação e layout mudam |
| Envio por toque na alternativa (`08` §3) | **escolher + apertar Enviar** | um passo a mais |
| Placar parcial "se `showLeaderboard`" | jogador **sempre** vê top 5 + sua posição (C-30) | `showLeaderboard` fica sem efeito óbvio ⇒ P-57 |
| Cookie de participante só por token (`06`) | **cookie de sessão do jogador** | handshake simplificado |

## 6. Pendências deste doc

| # | Questão | Impacto |
|---|---|---|
| P-56 | Nome **duplicado** no mesmo quiz: permitido ou bloqueado? | identificação no lobby/placar |
| ~~P-57~~ | ~~`showLeaderboard:false` mostra parcial?~~ | **RESOLVIDA (C-34): não** — sem leaderboard para o jogador |
| ~~P-58~~ | ~~revelar acerto na parcial~~ | **RESOLVIDA (C-33): mostra contagem por opção + destaca a correta + leaderboard parcial** |
| ~~P-59~~ | ~~quem aparece no placar final~~ | **RESOLVIDA (C-41): TODOS que entraram no quiz** — inclusive quem desconectou no meio ou foi banido (revê C-40) |
| ~~P-60~~ | ~~late join~~ | **RESOLVIDA (C-35): entra e espera a PRÓXIMA pergunta** |
| ~~P-61~~ | ~~duas abas~~ | **RESOLVIDA (C-36): é o mesmo jogador — o cookie resolve** |
| ~~P-62~~ | ~~mudar a resposta~~ | **RESOLVIDA (C-32): pode trocar; config para travar no primeiro toque** |
| ~~P-63~~ | ~~tela de tempo esgotado~~ | **RESOLVIDA (C-37): sim, existe** |
| ~~P-64~~ | ~~tempo restante visível~~ | **RESOLVIDA (C-38): sim** |
| **P-65** | Nome do campo de config que torna a resposta travada no primeiro toque (ex.: `lockOnFirstTap`, `singleTap`) | schema do YAML (`18`) |
| **P-66** | `showLeaderboard: false` esconde também o **placar final** (o "todos os usuários e pontuação" da fala)? | UI final do jogador |
| ~~P-67~~ | ~~desconectados no resultado~~ | **RESOLVIDA (C-41): todos entram na lista** |
| **P-68** | O placar/`.md` marca o **estado final** de cada jogador (conectado / desconectado / removido)? | leitura do resultado: "por que ela tem 4000 pontos e não está online?" |
