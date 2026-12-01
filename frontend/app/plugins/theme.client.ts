import type { ThemeMode } from "~/types/theme";

export default defineNuxtPlugin(() => {
  const mode = useCookie<ThemeMode>("theme-mode");
  if (mode.value !== "light" && mode.value !== "dark") {
    mode.value = mode.value
      ? "light"
      : window.matchMedia && window.matchMedia("(prefers-color-scheme: dark)").matches
        ? "dark"
        : "light";
  }
  applyBaseThemeMode(mode.value);
  const primaryColor = useCookie<string>("theme-primary-color");
  applyThemeColorsToCSSVars(generateThemeColors(primaryColor.value || "#99a2ff", mode.value));
});
