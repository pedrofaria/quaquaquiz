import { describe, expect, it } from "vitest";
import {
  contrastRatio,
  parseColor,
  readableForeground,
  relativeLuminance,
} from "./color";

// T-DS-CONTRAST (ADR-0106): o estado `selected` da alternativa precisa ser
// VISÍVEL (WCAG 1.4.11 pede >= 3:1 para indicador de estado) e legível.
// Os hex abaixo são os valores reais do app: --ui-primary é injetada em runtime
// pelo plugin do Nuxt UI (green-500, #00c950) e o véu antigo era essa cor a 10%
// sobre o branco — composto à mão aqui para o teste não depender de oklch.
const OLD_FILL_ON_WHITE = "#e6faee"; // bg-primary/10 do estado antigo
const OLD_BORDER = "#00c950"; // border-primary / green-500 do estado antigo
const APP_TEXT = "#4b5563"; // texto herdado do app (--ui-text)

const NEW_FILL = "#ecfdf5"; // emerald-50
const NEW_BORDER = "#009966"; // emerald-600
const NEW_BADGE = "#007a55"; // emerald-700
const NEW_TEXT = "#1e2939"; // gray-800
const MUTED = "#6a7282"; // gray-500 — alternativas não marcadas
const WHITE = "#ffffff";
const CARD_DARK = "#0f172a";

describe("parseColor", () => {
  it("lê hex de 6 e de 3 dígitos e rgb()", () => {
    expect(parseColor("#22c55e")).toEqual({ r: 0x22, g: 0xc5, b: 0x5e });
    expect(parseColor("#fff")).toEqual({ r: 255, g: 255, b: 255 });
    expect(parseColor("rgb(34, 197, 94)")).toEqual({ r: 34, g: 197, b: 94 });
    expect(parseColor("oklch(72.3% .219 149.579)")).toBeNull();
  });
});

describe("estado antigo (a regressão que motivou o ADR-0106)", () => {
  it("o véu de 10% era indistinguível do card branco", () => {
    const fill = parseColor(OLD_FILL_ON_WHITE)!;
    expect(contrastRatio(fill, parseColor(WHITE)!)).toBeLessThan(1.2);
  });

  it("a borda da marca reprovava nos 3:1 de indicador de estado", () => {
    const border = parseColor(OLD_BORDER)!;
    expect(contrastRatio(border, parseColor(WHITE)!)).toBeLessThan(3);
  });

  it("o texto herdado do app era legível — o defeito era VER a seleção", () => {
    expect(
      contrastRatio(parseColor(APP_TEXT)!, parseColor(OLD_FILL_ON_WHITE)!),
    ).toBeGreaterThanOrEqual(4.5);
  });
});

describe("estado novo (par emerald, independente do tema)", () => {
  const fill = parseColor(NEW_FILL)!;
  const border = parseColor(NEW_BORDER)!;
  const badge = parseColor(NEW_BADGE)!;

  it("a borda passa 1.4.11 como indicador de estado (>= 3:1)", () => {
    expect(contrastRatio(border, parseColor(WHITE)!)).toBeGreaterThanOrEqual(3);
  });

  it("texto sobre o fundo de seleção passa AAA (>= 7:1)", () => {
    expect(contrastRatio(parseColor(NEW_TEXT)!, fill)).toBeGreaterThanOrEqual(
      7,
    );
  });

  it("a pílula A–F inverte para branco sobre o verde escuro", () => {
    expect(contrastRatio(parseColor(WHITE)!, badge)).toBeGreaterThanOrEqual(
      4.5,
    );
    expect(readableForeground(badge)).toBe("white");
  });

  it("o cinza da alternativa não marcada não serve sob o realce", () => {
    // O cinza das não marcadas fica no limite do AA (4,6:1) sobre o realce: para
    // quem marcou, o texto tem que ser o tom forte (AAA), não o cinza.
    expect(contrastRatio(parseColor(MUTED)!, fill)).toBeLessThan(7);
    expect(contrastRatio(parseColor(NEW_TEXT)!, fill)).toBeGreaterThan(
      contrastRatio(parseColor(MUTED)!, fill),
    );
  });

  it("verde-500 não serve como fundo de pílula com letra branca", () => {
    expect(
      contrastRatio(parseColor(WHITE)!, parseColor(OLD_BORDER)!),
    ).toBeLessThan(3);
  });

  it("no tema escuro o realce salta contra o card", () => {
    const card = parseColor(CARD_DARK)!;
    expect(contrastRatio(fill, card)).toBeGreaterThanOrEqual(7);
  });

  it("luminância relativa é coerente nos extremos", () => {
    expect(relativeLuminance(parseColor(WHITE)!)).toBeCloseTo(1, 5);
    expect(relativeLuminance({ r: 0, g: 0, b: 0 })).toBeCloseTo(0, 5);
  });
});
