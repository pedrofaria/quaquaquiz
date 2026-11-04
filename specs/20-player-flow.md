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
| Campo nome | **máximo 64 caracteres** (C-30) |
| Botão | **Entrar** — só habilita com nome não vazio |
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
   └─ vê o enunciado + TODAS as opções
   └─ escolhe uma e aperta [Enviar]
7. quando o tempo acaba OU todos responderam:
   └─ PLACAR PARCIAL: os 5 primeiros, depois "…", e a SUA posição
8. repete 6–7 até acabarem as perguntas
9. FIM: placar geral com TODOS os usuários ativos e suas pontuações
```

**Estados de tela do jogador:**

| Estado | Tela |
|---|---|
| `entering` | digitação do nome |
| `connecting` | conectando (WS) — com indicação visível |
| `lobby` | nomes conectados por ordem de chegada |
| `question` | pergunta + opções + botão Enviar |
| `answered` | resposta enviada, aguardando fechamento |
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
| D-53 | O botão **[Enviar]** é ação explícita: escolher a opção **não** envia sozinha (o jogador precisa confirmar) |
| D-54 | O jogador precisa saber **que a resposta foi aceita** (`answered`) antes do fechamento — silêncio = ansiedade e duplo toque |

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
| P-57 | Se `showLeaderboard: false`, o jogador **ainda** vê o placar parcial? (a fala do dono não condiciona) | semântica da config |
| P-58 | Na parcial, o jogador descobre se **acertou** e qual era a resposta certa? (a fala não diz) | pedagogia vs suspense |
| P-59 | No placar final, "usuários ativos" = conectados no fim? que responderam ≥1? que não foram expulsos? | quem aparece na lista |
| P-60 | Quem entra com `allowLateJoin: true` **no meio**: cai direto na pergunta atual ou espera a próxima? | UX de entrada tardia |
| P-61 | Duas abas no mesmo celular compartilham o cookie ⇒ mesmo jogador ou dois? | identidade |
| P-62 | Depois de **[Enviar]**, pode **mudar** a resposta? | integridade |
| P-63 | Tempo esgotado **sem** resposta: qual mensagem/tela? | UX |
| P-64 | O jogador vê o **tempo restante** (barra/contagem)? A fala não menciona. | UI da pergunta |
