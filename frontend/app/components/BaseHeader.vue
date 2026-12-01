<script setup lang="ts">
interface Props {
  isSticky?: boolean;
}

const { isSticky = false } = defineProps<Props>();
</script>

<template>
  <header ref="header" :class="{ header: true }">
    <div class="header-container" :class="{ 'is-sticky': isSticky }">
      <NavbarWrapper />
    </div>
  </header>
</template>

<style lang="less" scoped>
.header {
  position: fixed;
  width: 100%;
  height: 100px;
  z-index: var(--z-sticky);
}

.header-container {
  position: relative;
  max-width: 1120px;
  margin: auto;
  background: var(--color-nav-surface);
  backdrop-filter: blur(var(--blur-elevated)) saturate(140%);
  border: 1px solid var(--color-border-subtle);
  overflow: hidden;
  width: calc(100% - 64px);
  height: 64px;
  top: 20px;
  border-radius: var(--radius-pill);
  transition:
    top 0.5s ease,
    width 0.5s ease,
    max-width 0.5s ease,
    border-radius 0.5s ease,
    background 0.3s ease,
    border-color 0.3s ease,
    box-shadow 0.3s ease;
  animation: scale-in 0.5s ease;
  box-shadow: var(--shadow-md);

  &.is-sticky {
    border-radius: 0 0 var(--radius-lg) var(--radius-lg);
    top: 0;
    max-width: 100%;
    width: 100%;
  }
}

@media (width <= 768px) {
  .header-container {
    max-width: 100%;
    width: 100%;
    height: var(--layout-header-height);
    top: 0;
    border-radius: 0 0 var(--radius-lg) var(--radius-lg);

    &.is-sticky {
      border-radius: 0;
    }
  }
}
</style>
