<script setup lang="ts"></script>

<template>
  <div class="card">
    <slot />
  </div>
</template>

<style lang="less" scoped>
.card {
  position: relative;
  background: var(--color-surface-default);
  backdrop-filter: blur(var(--blur-surface));
  border: 1px solid var(--color-border-subtle);
  box-shadow: var(--shadow-sm);
  border-radius: var(--radius-lg);
  transition:
    box-shadow 0.3s ease,
    background 0.3s ease,
    border-color 0.3s ease,
    transform 0.3s ease;

  &:hover {
    box-shadow: var(--shadow-md);
    background: var(--color-surface-elevated);
    border-color: var(--color-border-default);
    transform: translateY(-1px);
  }
}
</style>
