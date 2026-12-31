<script setup lang="ts" generic="T extends object">
interface Props {
  data: T[];
  rowKey: keyof T | ((row: T) => PropertyKey);
  columns?: number | "auto";
  minCardWidth?: string | number;
  gap?: string | number;
  emptyText?: string;
}

const {
  data,
  columns = "auto",
  rowKey,
  minCardWidth = 280,
  gap = 16,
  emptyText = undefined,
} = defineProps<Props>();

const { $ts } = useI18n();

type Slots = {
  default?: (props: { row: T; index: number }) => unknown;

  empty?: () => unknown;
};

defineSlots<Slots>();

function getRowKey(row: T): PropertyKey {
  if (typeof rowKey === "function") {
    return rowKey(row);
  }

  const value = row[rowKey];
  return typeof value === "number" || typeof value === "symbol" ? value : String(value);
}

function toCssSize(value: string | number) {
  if (typeof value === "number") {
    return `${value}px`;
  }
  return value;
}

const gridStyle = computed(() => ({
  gap: toCssSize(gap),
  gridTemplateColumns:
    columns === "auto"
      ? `repeat(auto-fill,
minmax(min(100%, ${toCssSize(minCardWidth)}),1fr))`
      : `repeat(${columns}, minmax(0, 1fr))`,
}));
</script>

<template>
  <div class="data-cards">
    <div v-if="data.length" class="data-cards-grid" :style="gridStyle">
      <div v-for="(row, index) in data" :key="getRowKey(row)" class="data-cards-item">
        <slot :row="row" :index="index"></slot>
      </div>
    </div>
    <div v-else class="data-cards-empty">
      <slot name="empty">
        {{ emptyText ?? $ts("common.noData") }}
      </slot>
    </div>
  </div>
</template>

<style lang="less" scoped>
.data-cards {
  width: 100%;
  min-width: 0;
}

.data-cards-grid {
  display: grid;
  width: 100%;
}

.data-cards-item {
  min-width: 0;
}
</style>
