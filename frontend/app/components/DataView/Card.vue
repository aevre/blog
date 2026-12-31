<script setup lang="ts">
import type { DataCardPadding } from "./types";

interface Props {
  bordered?: boolean;
  padding?: DataCardPadding;
}

const { bordered = true, padding = "md" } = defineProps<Props>();
</script>

<template>
  <article
    class="data-card"
    :class="[
      `data-card-${padding}`,
      {
        'data-card-bordered': bordered,
      },
    ]"
  >
    <header v-if="$slots.header" class="data-card-header">
      <slot name="header" />
    </header>

    <div class="data-card-content">
      <slot />
    </div>

    <footer v-if="$slots.footer" class="data-card-footer">
      <slot name="footer" />
    </footer>
  </article>
</template>

<style lang="less" scoped>
.data-card {
  display: flex;
  flex-direction: column;
  min-width: 0;
  background: var(--color-surface-default);
  border-radius: var(--radius-lg);
}

.data-card-bordered {
  border: 1px solid var(--color-border-default);
}

.data-card-none {
  padding: 0;
}

.data-card-sm {
  padding: 0.75rem;
}

.data-card-md {
  padding: 1rem;
}

.data-card-lg {
  padding: 1.5rem;
}

.data-card-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 0.75rem;
}

.data-card-content {
  min-width: 0;
  flex: 1;
}

.data-card-footer {
  display: flex;
  align-items: center;
  justify-content: flex-end;
  gap: 0.5rem;
}
</style>
