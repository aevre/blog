function getTimeBasedTheme(timezone: string): ResolvedTheme {
  const hour = Number(
    new Intl.DateTimeFormat("en-US", {
      timeZone: timezone,
      hour: "2-digit",
      hourCycle: "h23",
    }).format(new Date()),
  );

  return hour >= 6 && hour < 18 ? "light" : "dark";
}

export default defineNuxtPlugin(() => {
  const theme = useCookie<ThemeMode>("theme", {
    default: () => "system",
  });

  const primaryColor = useCookie<string>("theme-primary-color", {
    default: () => "#99a2ff",
  });

  const timezone = useCookie<string>("timezone", {
    default: () => "Asia/Shanghai",
  });

  const resolvedTheme: ResolvedTheme =
    theme.value === "system" ? getTimeBasedTheme(timezone.value) : theme.value;

  const colors = generateThemeColorMap(primaryColor.value, resolvedTheme);

  const styleStr = [...colors]
    .map(([key, value]) => `  ${themeColorToCSSVar(key)}: ${value};`)
    .join("\n");

  useHead({
    htmlAttrs: {
      "data-theme": resolvedTheme,
      style: styleStr,
    },
  });
});
