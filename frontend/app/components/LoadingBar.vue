<script setup lang="ts">
const { isVisible = true } = defineProps<{ isVisible?: boolean }>();
</script>

<template>
  <Transition name="loading-bar">
    <div v-if="isVisible" class="loading">
      <span class="bar" />
    </div>
  </Transition>
</template>

<style lang="less" scoped>
.loading {
  position: fixed;
  top: 0;
  z-index: var(--z-toast);
  height: 3px;
  width: 100%;
  animation: change-bar 2.25s infinite 0.75s;
  will-change: transform;

  .bar {
    position: absolute;
    width: 100%;
    height: 0;
    text-indent: -9999px;
    background: var(--color-accent);
    animation: change-bar 2.25s infinite;

    &::before {
      position: absolute;
      height: 3px;
      background-color: inherit;
      content: "";
      left: 0;
      right: 0;
      width: 100%;
      transform: scaleX(0);
      animation: moving-bar 0.75s infinite;
    }
  }
}

.loading-bar-enter-active,
.loading-bar-leave-active {
  transition: opacity var(--duration-normal) var(--ease-standard);
}

.loading-bar-enter-from,
.loading-bar-leave-to {
  opacity: 0;
}

@keyframes change-bar {
  0% {
    background-color: var(--color-accent);
  }

  33.3% {
    background-color: var(--color-accent);
  }

  33.33% {
    background-color: var(--color-status-info);
  }

  66.6% {
    background-color: var(--color-status-info);
  }

  66.66% {
    background-color: var(--color-status-success);
  }

  99.9% {
    background-color: var(--color-status-success);
  }
}

@keyframes moving-bar {
  0% {
    transform: scaleX(0);
  }

  99.9% {
    transform: scaleX(1);
  }

  100% {
    transform: scaleX(0);
  }
}

@media (prefers-reduced-motion: reduce) {
  .loading,
  .loading .bar,
  .loading .bar::before {
    animation: none;
  }

  .loading .bar::before {
    transform: scaleX(1);
  }
}
</style>
