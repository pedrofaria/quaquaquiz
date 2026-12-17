# 09 — Design system

Objetivo: uma UI que **pareça divertida sem ser infantil** e que funcione bem projetada num telão
(host) e no celular (jogador). Tokens únicos, usados por Tailwind e pelos componentes.

## 1. Identidade

| Item | Decisão |
|---|---|
| Nome exibido | **quaquaquiz** (minúsculo, sempre) |
| Voz | direta, energética, sem emoji em texto de sistema |
| Forma | cantos arredondados generosos (marca "amigável"), sombras suaves, sem gradiente em texto |
| Logo (M0) | wordmark em texto (`quaquaquiz` com o "q" em pílula colorida) — SVG inline, sem arquivo binário externo |
| Ícone | pato abstrato em SVG (formas geométricas) — gerado no `components/brand/DuckMark.tsx` |
| Dark mode | **sim**, `prefers-color-scheme` + toggle; dark é o padrão na tela do host |

## 2. Tokens (fonte única: `apps/web/src/styles/globals.css`)

Formato CSS custom properties, consumido pelo Tailwind v4 via `@theme`.

```css
:root {
  /* superfícies */
  --qq-bg: #f7f7fb;           /* fundo da página */
  --qq-surface: #ffffff;      /* cards */
  --qq-surface-2: #f1f2f7;    /* inputs, zebra */
  --qq-border: #e3e4ee;
  /* texto */
  --qq-fg: #14161f;
  --qq-muted: #5b6070;
  /* marca / ação */
  --qq-primary: #5b4bff;      /* roxo-azulado */
  --qq-primary-fg: #ffffff;
  --qq-primary-hover: #4a3aee;
  --qq-ring: #5b4bff;
  /* semântica */
  --qq-success: #16a34a;
  --qq-danger: #dc2626;
  --qq-warning: #d97706;
  /* cores das alternativas (jogador e projeção) — fixas, não semânticas */
  --qq-choice-1: #e11d48;  /* vermelho */
  --qq-choice-2: #2563eb;  /* azul */
  --qq-choice-3: #d97706;  /* âmbar */
  --qq-choice-4: #16a34a;  /* verde */
  --qq-choice-5: #7c3aed;  /* violeta */
  --qq-choice-6: #0891b2;  /* ciano */
  /* raios e sombras */
  --qq-radius: 14px;
  --qq-radius-lg: 22px;
  --qq-shadow-1: 0 1px 2px rgb(20 22 31 / .06), 0 1px 3px rgb(20 22 31 / .10);
  --qq-shadow-2: 0 8px 24px rgb(20 22 31 / .10);
}

.dark {
  --qq-bg: #0e1016;
  --qq-surface: #171a23;
  --qq-surface-2: #1f2330;
  --qq-border: #2a2f3d;
  --qq-fg: #eef0f6;
  --qq-muted: #9aa1b2;
  --qq-primary: #8b7dff;
  --qq-primary-fg: #0e1016;
  --qq-primary-hover: #a094ff;
  --qq-ring: #8b7dff;
}
```

Regras:
- **Proibido** cor literal em componente (`text-[#5b4bff]` ✗). Só tokens.
- Contraste: `--qq-fg` sobre `--qq-surface` ≥ 12:1; `--qq-muted` ≥ 4.5:1; `--qq-primary` com
  `--qq-primary-fg` ≥ 4.5:1 (verificar em `__tests__/contrast.test.ts`).
- As 6 cores de alternativa têm contraste ≥ 3:1 contra branco **e** são distinguíveis em
  deuteranopia (não dependa só de cor: sempre há letra A–F + forma).

## 3. Tipografia

| Papel | Token | Tamanho (desktop / mobile) | Peso |
|---|---|---|---|
| Display (pergunta no telão) | `text-display` | 56 px / 28 px | 700 |
| Título de página | `text-3xl` | 30 px / 24 px | 650 |
| Corpo | `text-base` | 16 px | 400 |
| UI/label | `text-sm` | 14 px | 500 |
| Micro | `text-xs` | 12 px | 500 |

Família: `ui-sans-serif, system-ui, -apple-system, "Segoe UI", Roboto, "Helvetica Neue", Arial,
"Noto Sans", sans-serif` — **fonte do sistema, zero download** (R-PLAT-04).
Números tabulares (`font-variant-numeric: tabular-nums`) em placar e timer.

## 4. Espaçamento, raio, elevação

- Escala 4 px: `1=4, 2=8, 3=12, 4=16, 5=20, 6=24, 8=32, 10=40, 12=48, 16=64`.
- Raio: `--qq-radius` em botões/inputs, `--qq-radius-lg` em cards e modais, `9999px` em pílulas.
- Elevação: `shadow-1` em cards, `shadow-2` em modais/dropdowns. Nunca 3 níveis.

## 5. Componentes (inventário mínimo do MVP)

Base: **Nuxt UI v4** (componentes `U*`, sobre Reka UI + Tailwind CSS 4) usados direto, com o tema
mapeado pelos tokens acima via `ui.colors` no `vite.config.ts` (`02` §4).
**Não** instalar biblioteca de componentes pronta além disso **e não usar shadcn/ui** (é outro
ecossistema; misturar duplica dependências).

| Componente | Variantes | Regras |
|---|---|---|
| `Button` | `primary`, `secondary`, `ghost`, `danger`; tamanhos `sm/md/lg` | altura mín. 40 px; `lg` = 56 px (jogador); nunca só ícone sem `aria-label` |
| `Input` / `Textarea` | default, invalid | erro abaixo, `aria-describedby`, borda `danger` |
| `Card` | default, interactive | radius-lg + shadow-1 |
| `Dialog` | default, alert | foco preso, `Esc` fecha (exceto alert destrutivo) |
| `Toast` | success, error, info | canto inferior direito (desktop), topo (mobile); 4 s |
| `Badge` | neutral, success, warning, danger | status de sessão |
| `Tabs` | — | dashboard (Quizzes / Sessões) |
| `Table` | default, compact | relatório; header sticky; números alinhados à direita |
| `PinInput` | 6 dígitos | auto-advance, cola de 6 dígitos, teclado numérico (`inputmode="numeric"`) |
| `TimerRing` / `TimerBar` | ring (telão), bar (celular) | `role="timer"`; anima com `transform` (não `width`) |
| `ChoiceButton` | 6 cores, estados: idle/selected/correct/wrong/disabled | 56 px min; letra A–F + texto; `aria-pressed`; **o estado `selected` não usa a cor de marca nem texto cinza** — ver ADR-0106 |
| `LeaderboardRow` | variantes `host`/`player`, destaque `up` | números tabulares; avatar determinístico por `avatarSeed` |
| `Avatar` | gerado | emoji + cor derivados de hash do `avatarSeed` (sem imagem remota) |
| `Skeleton` | text, block, row | shimmer desabilitado em `prefers-reduced-motion` |
| `EmptyState` | icon, title, description, action | usado em toda lista vazia |
| `QuestionEditor` | — | composto, ver `specs/08` §4 |
| `QRCode` | — | `qrcode` lib local (sem serviço externo) |

## 6. Layout e grid

- Container máximo: 1200 px (`max-w-6xl`), padding 24 px.
- Host/projeção: layout full-bleed, sem container, tipografia `display`.
- Jogador: coluna única, 100% de altura, `min-height: 100dvh`, botões no rodapé (área do polegar).
- Telas de espera (lobby): conteúdo centralizado verticalmente; nunca deixar área morta sem
  informação ("N jogadores na sala").

## 7. Movimento

| Interação | Duração | Curva |
|---|---|---|
| Hover/focus | 120 ms | `ease-out` |
| Entrada de card/lista | 180 ms | `cubic-bezier(.2,.8,.2,1)` |
| Revelação da resposta | 260 ms | `ease-out` |
| Contagem no pódio | 600 ms | `ease-in-out` |
| Confete no pódio | 1.2 s | — (desligado em reduced-motion) |

Nada anima por mais de 1.2 s. Nenhuma animação pode bloquear interação.

## 8. Estados de foco e erro

- Foco: `outline: 2px solid var(--qq-ring); outline-offset: 2px` — nunca `outline: none`.
- Erro de formulário: borda `--qq-danger` + mensagem `text-sm` abaixo + `aria-invalid="true"`.
- Erro de rede: toast + botão de retry no componente que falhou; não limpar o formulário.

## 9. Do / Don't

| ✅ Faça | ❌ Não faça |
|---|---|
| Botões grandes, texto curto, cor + ícone | Texto cinza claro sobre branco |
| Mostrar progresso ("12 de 27 responderam") | Tela sem feedback de rede |
| Embaçar/encurtar apelido longo com `…` | Quebrar layout com apelido de 20 chars (testar) |
| Emojis no avatar (determinístico) | Emoji em mensagem de erro de sistema |
| Animar transform/opacity | Animar `width`/`height`/`top` |
| Placeholder de imagem com proporção reservada | Layout shift ao carregar imagem |

## 10. Implementação (passo a passo para o agente)

1. `globals.css` com os tokens §2 + `@theme` do Tailwind mapeando `--color-*`.
2. `lib/cn.ts` (`clsx` + `tailwind-merge`), `lib/cva.ts` se necessário (usar `class-variance-authority`).
3. Componentes da §5, cada um com story de teste em `__tests__` (render + estados).
4. Teste de contraste (§2) rodando no CI.
5. Página de referência `/app/_design` (rota só em dev, `import.meta.env.DEV`) mostrando todos os
   componentes e estados — serve como "manual vivo".
