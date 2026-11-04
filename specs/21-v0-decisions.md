# 21 — Decisões pendentes para fechar a v0 (defaults propostos)

> **Status:** aberto para aprovação/veto. Cada item aqui é uma escolha que **eu proponho** para
> destravar a implementação da v0. Aprovado = vira decisão e sai da lista; vetado = eu troco pelo que
> você disser.
>
> Se tudo for aprovado (ou corrigido), a spec está **completa para construir a v0**.

## 1. O que já está fechado (não é mais pergunta)

| Área | Estado |
|---|---|
| Restrições (binário único, memória, YAML, MD, mobile) | ✅ `16` |
| Stack (Go + Vue/Nuxt UI + `go:embed`) | ✅ `02` |
| Boot (porta 80→8000…8999, `0.0.0.0`, `-p/--port`, token por boot) | ✅ `17` §1 |
| Quiz (descoberta `*.qqq.yaml`, id 1000–9999 em memória) | ✅ `17` §2 / `18` §2.4 |
| Ciclo de vida (loaded/enabled/running/finished, parcial, reuso) | ✅ `19` |
| Fluxo do jogador (cookie, WS, toque alterável, parcial, timer) | ✅ `20` |
| Pontuação (fórmula verificada) | ✅ `07` (referência executável) |
| Nome/caminho do `.md` de resultado + layout de 6 blocos | ✅ `19` §3/§3.1 (proposto) |
| Fora da v0: `points` por pergunta, tempo por pergunta, múltiplas corretas, imagens, explicação | ✅ `18` §5 |

## 2. Defaults propostos — **preciso do seu OK**

| # | Pendência | Proposta para a v0 | Por quê |
|---|---|---|---|
| ~~V-01~~ | ~~P-13 forma do frontend~~ | **RESOLVIDA (C-44): Vue 3 + Vite, Nuxt UI pelo plugin `@nuxt/ui/vite` — SEM Nuxt** (caminho mais simples; `02` §4) | verificado na doc oficial em 2026-11-03 |
| V-02 | P-17 importar | **upload de arquivo** `.qqq.yaml` no painel, validado antes de gravar | é o caminho mais óbvio para "arquivo", e não exige mexer no servidor de arquivos |
| V-03 | P-14 ban | **por quiz**, só em memória; `remover` = desconecta; `banir` = desconecta **+** bloqueia reentrada naquele quiz até reiniciar | coerente com estado em RAM (R3) |
| V-04 | P-15 token | token **obrigatório na URL** na 1ª entrada; o front guarda em `sessionStorage` e envia em header nas chamadas seguintes | navegação interna sem repetir token, sem criar login |
| V-05 | P-30 pontos | **1000 fixo por pergunta**, sem campo no YAML | a fórmula já existe; campo novo fica para a v1 |
| V-06 | P-28 defaults de `config` | `randomizeQuestions=false`, `randomizeChoices=true`, `showLeaderboard=true`, `allowLateJoin=false`, `speedScoring=true`, `questionTime=30s`, `lockOnFirstTap=false` | permite YAML mínimo (só `name` + `questions`) |
| V-07 | P-34 campo desconhecido | **warning** (quiz carrega, aviso na lista), nunca erro | deixa evoluir o formato sem quebrar quiz antigo |
| V-08 | P-56 nome duplicado | **permitido**; se repetir, o app exibe sufixo automático (`Ana`, `Ana (2)`) na lista/ranking | bloquear é hostil; o resultado precisa ser legível |
| V-09 | P-66 | `showLeaderboard:false` esconde a parcial **e** o placar final **do jogador**; admin e `.md` continuam completos | coerência: a config é sobre o que o jogador vê |
| V-10 | P-65 nome do campo | **`lockOnFirstTap`** | descreve exatamente o comportamento |
| V-11 | P-68 estado no MD | o `.md` marca `conectado` / `desconectado` / `removido` por jogador | sem isso a lista final fica inexplicável |
| V-12 | P-19 re-scan do diretório | recalcula ao abrir a lista **e** a cada **3 s** enquanto a lista estiver aberta, por **polling HTTP** (`GET /api/admin/quizzes`) — o WS é só da sala | evita um canal de eventos para dado que muda raramente |
| V-13 | P-43 tela projetor | **não** na v0: código + QR em destaque no painel do quiz | menos telas para a v0; projetor vira backlog |
| V-14 | P-11 exemplo no 1º run | se o diretório **não tiver nenhum** `.qqq.yaml`, o binário grava um `exemplo.qqq.yaml` | zero config de verdade: roda e já tem o que testar |
| V-15 | P-23 link antes de iniciar | link/QR válidos já em `enabled`; o jogador vê "aguardando o início" | é o lobby |
| V-16 | P-21 editar com partida | só com quiz em `loaded` (nunca `enabled`/`running`) | evita mutação no meio da partida |
| V-17 | P-22 backup do YAML | ao gravar, copia o anterior para `<nome>.qqq.yaml.bak` | barato e salva de erro de edição |
| V-18 | P-29 alternativas | máximo **6** (mantém 2–6) | cabe no celular |
| V-19 | P-42 raiz | `/` é a **tela de entrada por código** (campo de 4 dígitos) | já implícito no fluxo descrito |
| V-20 | P-36 nome na URL | **fechada**: a URL usa o **id** (P-38) | já decidido em C-13 |
| V-21 | P-20 diretório vazio | tela vazia com explicação do padrão `*.qqq.yaml` + botões [Importar] [Criar] | evita "não funciona?" |
| V-22 | P-25 "parar" | **fechada**: parar = finalizar e gravar (parcial) | já decidido em C-25/P-51 |

## 3. Fora da v0 (confirmado, sem discussão nova)

`points` por pergunta · tempo por pergunta · múltiplas respostas corretas · imagens ·
explicação por pergunta · tela de projetor dedicada · resultados históricos consultáveis na UI ·
env var para porta · login/contas.

## 4. Depois do OK, o que eu faço

1. Reescrever `13-roadmap.md` para a arquitetura real (Go + Nuxt), com milestones e critérios de
   aceite verificáveis (comandos + saída esperada).
2. Reescrever `05-api-rest.md` como a superfície mínima real (rotas do painel + jogador + WS) e
   regenerar o `openapi.yaml` enxuto.
3. Reescrever `11-testing.md` sem Postgres (Go `testing` + vitest/Playwright), mantendo o catálogo
   de testes de segurança (não vazar gabarito, código inexistente, cookie).
4. Aposentar com banner os docs que sobraram do draft (`03`, `06`, `10`, `12`) e limpar as
   pendências já resolvidas que ainda aparecem em `02`.
