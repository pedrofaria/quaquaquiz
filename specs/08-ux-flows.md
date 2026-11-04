# 08 — Fluxos de UX e telas

Duas UIs distintas, não uma responsiva genérica (P-03 do `specs/00`):

- **Host / desktop** (`≥ 1280 px`): área logada em `/app/*` + tela de projeção `/host/:sessionId`.
- **Jogador / mobile** (`360–480 px`): fluxo público em `/play/*`, sem cadastro.

## 1. Mapa de rotas

| Rota | Quem | Propósito |
|---|---|---|
| `/` | público | Landing com "Entrar na sala" (PIN) + "Entrar como host" |
| `/login`, `/register` | público | Credenciais |
| `/app` | host/admin | Dashboard |
| `/app/quizzes` | host | Lista de quizzes |
| `/app/quizzes/:id/edit` | host | Editor de quiz |
| `/app/sessions` | host | Histórico de sessões |
| `/app/sessions/:id/results` | host | Relatório + exportação |
| `/app/admin/users` | admin | Gestão de usuários |
| `/host/:sessionId` | host | **Tela de projeção** (lobby → pergunta → placar → pódio) |
| `/play/:pin` | público | Entrada: apelido |
| `/play/:pin/lobby` | jogador | Sala de espera |
| `/play/:pin/game` | jogador | Pergunta atual |
| `/play/:pin/result` | jogador | Resultado pessoal |
| `/a/:code` | público | Assíncrono: início |
| `/a/:code/quiz` | público | Assíncrono: perguntas |
| `/a/:code/done` | público | Assíncrono: resultado + revisão |

Rotas `app/*` são protegidas por guard (redireciona para `/login?next=`). Rotas `play/*` e `a/*` são
públicas e funcionam com o app em produção sem login.

## 2. Fluxo: host cria e roda uma partida

```
Dashboard ──"Novo quiz"──► Editor (vazio)
Editor: título → 1ª pergunta → alternativas → tempo/pontos → salvar
   │  barra lateral com lista de perguntas (drag), prévia à direita
   │  "Pré-visualizar" (modal, como jogador veria)
   └─ "Iniciar sessão" (só habilitado se /validate = publishable)
        ▼
   Tela de projeção /host/:id
     LOBBY: PIN gigante + URL curta + contagem de jogadores + lista de apelidos entrando
            [Iniciar] (desabilitado com 0 jogadores)
        ▼  host clica Iniciar
     PERGUNTA: enunciado enorme, alternativas em 2x2 com cores, timer circular
               "12 de 27 responderam"
               (host vê gabarito? NÃO na projeção — evita entregar a resposta para a sala)
        ▼  tempo esgota ou host clica "Fechar"
     REVELAÇÃO: alternativa correta destacada (verde) + contagem por alternativa
                + % de acerto; explicação, se houver
                [Ver placar]
        ▼
     PLACAR: top 5 (projetor) com destaque para quem subiu; 8 s ou [Próxima]
        ▼  repete até a última
     PÓDIO: 3 primeiros com animação, total de participantes, [Ver relatório] [Nova sessão]
```

**Decisão de UX:** o host **não** vê o gabarito na tela projetada durante a pergunta (só após
fechar). Motivo: a projeção é pública. A tela de controle do host (`/host/:id?control=1` ou painel
lateral) mostra o gabarito em área não projetada? **Não no MVP** — o host controla por teclado
(`Espaço` = próxima ação) e vê o gabarito só na revelação.

Atalhos da tela de projeção: `Espaço`/`→` avança ação contextual; `Esc` confirma encerrar;
`F` fullscreen.

## 3. Fluxo: jogador entra (mobile)

```
/play (ou leitura de QR na projeção) ─► digita PIN (6 dígitos, teclado numérico, auto-submit)
   ▼
/play/:pin: "Nome de jogador" (input, 20 chars, sugestão aleatória ex. "Raposa Veloz")
   → [Entrar]  ·  se NICKNAME_TAKEN: mensagem inline "Esse nome já está em uso, escolha outro"
   ▼
/play/:pin/lobby: "Você está dentro!" + apelido + nº de jogadores + dica "Deixe esta aba aberta"
   ▼  (question_started chega por WS)
/play/:pin/game:
   cabeçalho: pergunta X/N · pontos atuais · timer em barra
   corpo: enunciado + 2–6 botões grandes (mín. 56 px de altura), um por alternativa
          multi_choice: botões alternam seleção + [Confirmar] fixo no rodapé
          single_choice/true_false: toque = envia imediatamente
   após enviar: feedback "Resposta enviada" + aguardando (sem revelar se acertou)
   ▼  question_closed: mostra ✓/✗, pontos ganhos (+875), streak ("3 seguidas!")
   ▼  placar: posição do jogador (só se showLeaderboard)
   ▼  fim: /play/:pin/result — posição, pontos, acertos, botão "Compartilhar resultado" (Web Share API)
```

Regras de UI do jogador:
- Seleção é **irreversível** após envio (confirmar em `multi_choice`; toque único nas demais).
- Se a pergunta fechar antes do envio: tela "Tempo esgotado" + resultado correto.
- Estado offline: banner "Reconectando…" e os botões ficam desabilitados até o `hello_ok`.
- Nunca mostrar ranking completo no celular (só a própria posição) — evita distração e vazamento.

## 4. Fluxo: editor de quiz (detalhe)

Layout em 3 colunas (`≥ 1280 px`):

```
┌─────────────┬──────────────────────────────┬───────────────┐
│ Perguntas   │  Editor da pergunta atual    │  Prévia       │
│ 1 ▸ (ativa) │  [enunciado]                 │  (como o      │
│ 2           │  [imagem: upload/remover]    │   jogador vê) │
│ 3  +       │  alternativas (2–6)          │               │
│             │   ○ texto        [✓ correta] │               │
│ [Salvar]    │  tempo [20s] pontos [1000]   │               │
│  status:    │  explicação (opcional)       │               │
│  rascunho   │  [Duplicar] [Excluir]        │               │
└─────────────┴──────────────────────────────┴───────────────┘
```

- Autosave com debounce de 800 ms; indicador "Salvando… / Salvo"; erros de validação inline.
- Alternar tipo `true_false` converte para 2 alternativas fixas "Verdadeiro"/"Falso".
- Reordenar perguntas: drag-and-drop com teclado alternativo (`Alt+↑/↓`).
- Aviso ao sair com alterações não salvas.
- O botão "Iniciar sessão" mostra tooltip com os erros de `GET /quizzes/:id/validate` quando bloqueado.

## 5. Fluxo: assíncrono

```
/app/sessions (algum quiz) → [Gerar link] → modal: prazo (opcional), limite (opcional)
   → copia https://<host>/a/ABCD2345 + botão "Copiar" e QR code
Participante: /a/:code → nome → perguntas uma a uma (sem timer visível, com botão Voltar? NÃO: sem voltar)
   → última resposta → /a/:code/done: acertos/total, pontos, tempo, revisão (pergunta, sua resposta, correta, explicação)
Host: /app/sessions/:id/results → quem respondeu, ranking, % por pergunta, [Exportar CSV]
```

No assíncrono a pergunta **só avança** (não há voltar), para preservar integridade das respostas.

## 6. Estados de UI obrigatórios (para cada tela)

| Estado | Requisito |
|---|---|
| `loading` | skeleton (não spinner de tela cheia) para listas; placeholder para conteúdo |
| `empty` | mensagem clara + CTA primário (ex.: "Você ainda não tem quizzes. Criar o primeiro") |
| `error` | mensagem + "Tentar novamente" + `requestId` copiável em letra pequena |
| `offline` | banner fixo "Sem conexão — tentando reconectar" |
| `permission` | 403 → "Você não tem acesso a este recurso" (não fingir 404 quando o usuário é dono) |
| `not-found` | 404 com link para home |
| `disabled` | por que está desabilitado (tooltip), nunca um botão morto sem explicação |

## 7. Microcopy (pt-BR) — usar exatamente

| Contexto | Texto |
|---|---|
| Entrar na sala | "Entrar na sala" |
| PIN inválido | "PIN inválido. Confira os 6 dígitos no telão." |
| Sala não existe | "Não encontramos uma sala com esse PIN." |
| Sala já começou | "Esta partida já começou. Peça ao apresentador para entrar na próxima." |
| Apelido repetido | "Esse nome já está em uso. Escolha outro." |
| Resposta enviada | "Resposta enviada!" |
| Tempo esgotado | "Tempo esgotado" |
| Sem jogadores | "Aguardando jogadores entrarem…" |
| Expulso | "Você foi removido da sala pelo apresentador." |
| Sessão encerrada | "Partida encerrada" |
| Vazio (quizzes) | "Você ainda não tem quizzes." |
| Erro genérico | "Algo deu errado. Tente novamente." |

Tom: direto, sem "por favor", sem exclamação excessiva, sem emoji em texto de sistema.

## 8. Acessibilidade (não negociável)

- Foco visível em tudo (`outline` 2 px, cor `--ring`); ordem de tab lógica.
- Alternativas do jogador são `<button>` reais, com `aria-pressed` em `multi_choice`.
- Timer tem `role="timer"` + `aria-live="off"` (não anunciar a cada segundo); anúncio em 5 s
  restantes via `aria-live="polite"`.
- Não usar cor como única informação: correto = verde **+ ícone ✓ + texto**.
- Contraste mínimo AA (4.5:1) em texto; ver tokens em `specs/09`.
- `prefers-reduced-motion`: desliga animações de contagem/pódio.

## 9. Checklist de aceite visual por tela

Antes de marcar uma tela como pronta:

- [ ] Renderiza em 360 px (jogador) e 1440 px (host) sem scroll horizontal.
- [ ] Todos os estados da §6 implementados (testável por mock de resposta).
- [ ] Todos os textos vêm da §7 (ou do dicionário de i18n) — nada hardcoded em inglês.
- [ ] Navegável por teclado do início ao fim.
- [ ] Nenhuma chamada de rede duplicada em re-render (verificado no painel Network).
