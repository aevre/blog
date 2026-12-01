<script setup lang="ts">
const { text } = defineProps<{ text: string }>();

const { $ts } = useI18n();

const copied = ref(false);

const buttonLabel = computed(() => (copied.value ? $ts("copied") : $ts("copy")));

const copy = async () => {
  try {
    await navigator.clipboard.writeText(text);
    copied.value = true;
    setTimeout(() => {
      copied.value = false;
    }, 1500);
  } catch (error) {
    console.error(error);
  }
};
</script>

<template>
  <button class="btn" @click="copy">{{ buttonLabel }}</button>
</template>

<style lang="less" scoped>
.btn {
  background: var(--color-surface-default);
  padding: 0 var(--space-2);
  color: var(--color-text-primary);
  border-radius: var(--radius-sm);
  font-size: var(--font-size-xs);
  border: 1px solid var(--color-border-default);
  transition: background-color var(--duration-fast) var(--ease-standard);

  &:hover {
    background-color: var(--color-interactive-hover);
  }
}
</style>
