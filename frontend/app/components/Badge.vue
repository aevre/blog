<script setup lang="ts">
interface Props {
  value: string | number;
}

const { value } = defineProps<Props>();
</script>

<template>
  <span class="badge">{{ value }}</span>
</template>

<style lang="less" scoped>
.badge {
  position: absolute;
  top: -6px;
  min-width: 18px;
  height: 18px;
  padding: 0 5px;
  border-radius: var(--radius-pill);
  background: var(--color-status-danger-bg);
  color: var(--color-status-danger);
  font-size: var(--font-size-xs);
  font-weight: var(--font-weight-semibold);
  display: flex;
  align-items: center;
  justify-content: center;
}
</style>
