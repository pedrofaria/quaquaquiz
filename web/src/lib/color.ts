// Contraste WCAG 2.1 calculado em sRGB (specs/09 §2). Usado para escolher o
// primeiro plano de qualquer fundo de destaque sem depender de "achismo":
// na dúvida, o texto é preto ou branco — nunca cinza claro sobre cor clara.

function srgb(channel: number): number {
  const c = channel / 255;
  return c <= 0.04045 ? c / 12.92 : Math.pow((c + 0.055) / 1.055, 2.4);
}

export type Rgb = { r: number; g: number; b: number };

/** Interpreta `#rgb`, `#rrggbb` ou `rgb(r, g, b)`. Devolve null se não souber ler. */
export function parseColor(raw: string): Rgb | null {
  const value = raw.trim();
  const hex = /^#([0-9a-f]{3}|[0-9a-f]{6})$/i.exec(value);
  if (hex) {
    const digits =
      hex[1].length === 3
        ? hex[1]
            .split("")
            .map((d) => d + d)
            .join("")
        : hex[1];
    return {
      r: parseInt(digits.slice(0, 2), 16),
      g: parseInt(digits.slice(2, 4), 16),
      b: parseInt(digits.slice(4, 6), 16),
    };
  }
  const fn = /^rgba?\(\s*(\d+)[,\s]+(\d+)[,\s]+(\d+)/i.exec(value);
  if (fn) {
    return { r: Number(fn[1]), g: Number(fn[2]), b: Number(fn[3]) };
  }
  return null;
}

export function relativeLuminance({ r, g, b }: Rgb): number {
  return 0.2126 * srgb(r) + 0.7152 * srgb(g) + 0.0722 * srgb(b);
}

/** Razão de contraste WCAG entre duas cores (1 = idênticas, 21 = preto x branco). */
export function contrastRatio(a: Rgb, b: Rgb): number {
  const la = relativeLuminance(a);
  const lb = relativeLuminance(b);
  const [hi, lo] = la > lb ? [la, lb] : [lb, la];
  return (hi + 0.05) / (lo + 0.05);
}

/** Primeiro plano legível sobre `background`: o que tiver mais contraste. */
export function readableForeground(
  background: Rgb,
): "white" | "black" | "none" {
  const white = contrastRatio(background, { r: 255, g: 255, b: 255 });
  const black = contrastRatio(background, { r: 0, g: 0, b: 0 });
  if (Math.max(white, black) < 1.2) return "none";
  return black >= white ? "black" : "white";
}
