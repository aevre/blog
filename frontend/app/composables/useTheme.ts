export const THEME_MODES = ["dark", "light", "system"] as const;
export type ThemeMode = (typeof THEME_MODES)[number];
export type ResolvedTheme = Exclude<ThemeMode, "system">;

export function useTheme(initialize = false) {
  const timezone = useCookie<string>("timezone");

  if (import.meta.client) {
    timezone.value = Intl.DateTimeFormat().resolvedOptions().timeZone;
  }

  const mode = useCookie<ThemeMode>("theme", {
    default: () => "system",
    maxAge: 60 * 60 * 24 * 365,
    sameSite: "lax",
    path: "/",
  });

  const systemDark = useState("system-dark", () => false);

  const resolvedTheme = computed<ResolvedTheme>(() => {
    if (mode.value !== "system") {
      return mode.value;
    }
    return systemDark.value ? "dark" : "light";
  });

  const isDark = computed(() => resolvedTheme.value === "dark");

  const transition = useState("theme-transition", () => ({ x: 0, y: 0, animate: false }));

  function setTheme(theme: ThemeMode, x = 0, y = 0) {
    const nextTheme = theme === "system" ? (systemDark.value ? "dark" : "light") : theme;
    transition.value = { x, y, animate: nextTheme !== resolvedTheme.value };
    mode.value = theme;
  }

  if (initialize && import.meta.client) {
    const mediaQuery = window.matchMedia("(prefers-color-scheme: dark)");
    const syncSystemMode = () => {
      systemDark.value = mediaQuery.matches;
    };

    onMounted(() => {
      syncSystemMode();
      mediaQuery.addEventListener("change", syncSystemMode);
    });
    onBeforeUnmount(() => mediaQuery.removeEventListener("change", syncSystemMode));
  }

  const primaryColor = useCookie<string>("theme-primary-color");

  function setPrimaryColor(color: string) {
    if (color === primaryColor.value) return;
    primaryColor.value = color;
    if (import.meta.client) {
      withViewTransition(() => {
        applyThemeColorsToCSSVars(generateThemeColorMap(color, resolvedTheme.value));
      });
    }
  }

  if (initialize && import.meta.client) {
    systemDark.value = window.matchMedia("(prefers-color-scheme: dark)").matches;
    watch(
      resolvedTheme,
      (theme, previousTheme) => {
        const newColors = generateThemeColorMap(primaryColor.value, theme);
        const apply = () => {
          applyBaseThemeMode(theme);
          applyThemeColorsToCSSVars(newColors);
        };

        if (previousTheme === undefined || !transition.value.animate) apply();
        else withViewTransition(apply, { direction: theme === "light", ...transition.value });
        transition.value = { x: 0, y: 0, animate: false };
      },
      { immediate: true },
    );
  }

  return {
    mode,
    resolvedTheme,
    isDark,
    setTheme,
    setPrimaryColor,
  };
}
