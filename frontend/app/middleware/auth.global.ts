export default defineNuxtRouteMiddleware(async (to) => {
  const auth = useAuthStore();

  // if (to.meta.requiresInitialization && !auth.initialized) {
  //   return navigateTo("/bootstrap");
  // }

  const { $getRouteName, $i18nStrategy, $localePath } = useNuxtApp();
  const routeName = $getRouteName(to);
  if (routeName !== "admin" && !routeName.startsWith("admin-")) return;

  await auth.fetchUser();

  if (!auth.isAuthenticated) {
    const locale = $i18nStrategy.resolveLocaleFromPath(to.path) ?? undefined;
    return navigateTo($localePath("/auth/login", locale));
  }
});
