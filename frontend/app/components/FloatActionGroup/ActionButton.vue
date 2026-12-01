<script setup lang="ts">
defineEmits<{
  (e: "click", event: MouseEvent): void;
}>();

const { height = 30, icon } = defineProps<{
  height?: number | string;
  icon: string;
}>();
</script>

<template>
  <button :style="{ height: `${height}px` }" class="action-button" @click="$emit('click', $event)">
    <Icon :name="icon" size="24" class="icon" />
  </button>
</template>

<style lang="less" scoped>
.action-button {
  position: relative;
  display: flex;
  justify-content: center;
  align-items: center;
  background: var(--color-surface-elevated);
  backdrop-filter: blur(var(--blur-elevated));
  border: 1px solid var(--color-border-subtle);
  width: 100%;
  border-radius: var(--radius-lg);
  box-shadow: var(--shadow-nav);
  cursor: pointer;
  transition:
    background-color var(--duration-normal) var(--ease-standard),
    border-color var(--duration-normal) var(--ease-standard);
  overflow: hidden;
}

.icon {
  position: relative;
  color: var(--color-text-primary);
}
</style>
