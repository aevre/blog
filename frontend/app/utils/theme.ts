import tinycolor from "tinycolor2";
import { nextTick } from "vue";
import type { ThemeColors } from "~/types/theme";

interface BrandScale {
  brand50: string;
  brand100: string;
  brand200: string;
  brand300: string;
  brand400: string;
  brand500: string;
  brand600: string;
  brand700: string;
  brand800: string;
  brand900: string;
}

function generateBrandScale(baseColor: string): BrandScale {
  const parsed = tinycolor(baseColor);
  const base = parsed.isValid() ? parsed : tinycolor("#99a2ff");
  const { h, s, l } = base.toHsl();

  // Tight scale: narrow saturation, fixed lightness targets
  const sMin = Math.max(s * 0.7, 0.15);
  const sMax = Math.min(s * 1.15, 1);

  return {
    brand50: tinycolor({ h, s: sMin, l: 0.96 }).toHexString(),
    brand100: tinycolor({ h, s: sMin, l: 0.92 }).toHexString(),
    brand200: tinycolor({ h, s: Math.max(s * 0.8, 0.2), l: 0.86 }).toHexString(),
    brand300: tinycolor({ h, s: Math.max(s * 0.85, 0.25), l: 0.78 }).toHexString(),
    brand400: tinycolor({ h, s: Math.max(s * 0.9, 0.3), l: 0.72 }).toHexString(),
    brand500: base.toHexString(),
    brand600: tinycolor({
      h,
      s: Math.min(s * 1.05, sMax),
      l: Math.max(l - 0.1, 0.3),
    }).toHexString(),
    brand700: tinycolor({
      h,
      s: Math.min(s * 1.1, sMax),
      l: Math.max(l - 0.18, 0.22),
    }).toHexString(),
    brand800: tinycolor({
      h,
      s: Math.min(s * 1.12, sMax),
      l: Math.max(l - 0.28, 0.15),
    }).toHexString(),
    brand900: tinycolor({
      h,
      s: Math.min(s * 1.15, sMax),
      l: Math.max(l - 0.38, 0.08),
    }).toHexString(),
  };
}

export function generateThemeColorMap(
  baseColor: string,
  mode: ThemeMode,
): Map<keyof ThemeColors, string> {
  const scale = generateBrandScale(baseColor);
  const primary = tinycolor(scale.brand500);
  const lightness = primary.toHsl().l;

  const direction =
    mode === "light"
      ? lightness <= 0.1
        ? "lighten"
        : "darken"
      : lightness >= 0.9
        ? "darken"
        : "lighten";

  const actionHover = primary.clone()[direction](5).toHexString();
  const actionActive = primary.clone()[direction](10).toHexString();
  const actionDisabled = tinycolor.mix(scale.brand500, "#b0b0b0", 60).toHexString();

  const textOn = (background: string): string => {
    if (tinycolor.readability(background, "#ffffff") >= 4.5) {
      return "#ffffff";
    }
    if (tinycolor.readability(background, "#131317") >= 4.5) {
      return "#131317";
    }
    return "#000000";
  };

  const actionPrimary = scale.brand500;

  const linkBackground = mode === "light" ? "#e8e7eb" : "#2a2a2f";

  const link =
    tinycolor.readability(actionPrimary, linkBackground) >= 4.5
      ? actionPrimary
      : mode === "light"
        ? "#222226"
        : "#f0f0f0";

  return new Map<keyof ThemeColors, string>([
    ...(Object.entries(scale) as [keyof ThemeColors, string][]),
    ["actionDisabled", actionDisabled],
    ["accentHover", actionHover],
    ["actionPrimary", actionPrimary],
    ["actionPrimaryHover", actionHover],
    ["actionPrimaryActive", actionActive],
    ["actionOnPrimary", textOn(actionPrimary)],
    ["actionOnPrimaryHover", textOn(actionHover)],
    ["actionOnPrimaryActive", textOn(actionActive)],
    ["textLink", link],
    ["scrollbarThumbHover", actionHover],
    ["scrollbarThumbActive", actionActive],
  ]);
}

export function applyThemeColorsToCSSVars(colors: Map<keyof ThemeColors, string>): void {
  const root = document.documentElement;

  for (const [key, value] of colors) {
    root.style.setProperty(themeColorToCSSVar(key), value);
  }
}

export function themeColorToCSSVar(key: keyof ThemeColors): string {
  const name = key.replace(/[A-Z]/g, (char) => `-${char.toLowerCase()}`);

  return key.startsWith("brand") ? `--brand-${key.slice(5)}` : `--color-${name}`;
}

export function applyBaseThemeMode(mode: ThemeMode) {
  const root = document.documentElement;
  root.setAttribute("data-theme", mode);
  document.documentElement.style.colorScheme = mode;
}

export interface TransitionOption {
  direction?: boolean;
  x?: number;
  y?: number;
}

export function withViewTransition(
  applyFn: () => void,
  option: TransitionOption = { direction: true, x: 0, y: 0 },
) {
  if (typeof document !== "undefined" && document.startViewTransition) {
    const transition = document.startViewTransition(async () => {
      applyFn();
      await nextTick();
    });

    transition.ready
      .then(() => {
        const innerHeight = window.innerHeight;
        const innerWidth = window.innerWidth;

        const x = option.x ?? 0;
        const y = option.y ?? 0;

        const radius = Math.max(
          Math.hypot(x, y),
          Math.hypot(innerWidth - x, y),
          Math.hypot(x, innerHeight - y),
          Math.hypot(innerWidth - x, innerHeight - y),
        );

        const clipPath = [`circle(0 at ${x}px ${y}px)`, `circle(${radius}px at ${x}px ${y}px)`];

        const animation = document.documentElement.animate(
          {
            clipPath: option.direction ? clipPath : [...clipPath].reverse(),
          },
          {
            duration: 400,
            easing: "ease-in",
            fill: "both",
            pseudoElement: option.direction
              ? "::view-transition-new(root)"
              : "::view-transition-old(root)",
          },
        );

        const cleanup = () => animation.cancel();
        void transition.finished.then(cleanup, cleanup);
      })
      .catch(console.warn);
  } else {
    applyFn();
  }
}

export function getThemeMode(): ThemeMode {
  const themeMode = useCookie<ThemeMode>("theme-mode");
  return themeMode.value === "system" ? "system" : themeMode.value === "light" ? "light" : "dark";
}
