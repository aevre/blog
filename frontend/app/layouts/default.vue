<script setup lang="ts">
useHead({
  bodyAttrs: {
    class: "with-bg",
  },
});

const isSticky = ref(false);
useScrollHandler(100, (over) => (isSticky.value = over));

const toolbar = useToolbar();

toolbar.setItems(["back-top", "rss", "contact", "theme", "to-admin"]);
</script>

<template>
  <div class="default-layout">
    <ReadProgress />
    <BaseHeader :is-sticky="isSticky" />
    <main class="main">
      <slot />
    </main>
    <BaseFooter />
  </div>
</template>

<style lang="less" scoped>
.default-layout {
  --radius-lg: 18px;
  --shadow-sm: 0 4px 14px rgb(68 49 91 / 8%);
  --shadow-md: 0 10px 28px rgb(68 49 91 / 13%);
  --shadow-lg: 0 18px 46px rgb(68 49 91 / 16%);

  min-height: 100vh;
  display: flex;
  flex-direction: column;
}

.main {
  margin: 0;
  flex: 1;
}
</style>
