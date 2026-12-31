<script setup lang="ts" generic="T extends object, K extends string = never">
import type { DataTableColumn, DataTableSlots } from "./types";

export interface DataViewProps<T extends object, K extends string = never> {
  data: T[];
  columns: DataTableColumn<T, K>[];
  rowKey: keyof T | ((row: T) => PropertyKey);

  mode?: "auto" | "table" | "cards";
  breakpoint?: number;

  minCardWidth?: string | number;
  cardGap?: string | number;
  cardColumns?: number | "auto";

  emptyText?: string;
}

export type DataViewSlots<T extends object, K extends string = never> = DataTableSlots<T, K> & {
  caption?: () => unknown;
  description?: () => unknown;
  [name: `header-${string}`]: ((props: { column: DataTableColumn<T, K> }) => unknown) | undefined;
  card?: (props: { row: T; index: number }) => unknown;
};

const props = defineProps<DataViewProps<T, K>>();
defineSlots<DataViewSlots<T, K>>();
const isMobile = ref(false);

const viewMode = computed(() => {
  if (props.mode !== "auto") return props.mode ?? "table";
  return isMobile.value ? "cards" : "table";
});

let mediaQuery: MediaQueryList | undefined;
function updateViewport() {
  isMobile.value = mediaQuery?.matches ?? false;
}

onMounted(() => {
  mediaQuery = window.matchMedia(`(max-width: ${props.breakpoint ?? 768}px)`);
  updateViewport();
  mediaQuery.addEventListener("change", updateViewport);
});

onUnmounted(() => mediaQuery?.removeEventListener("change", updateViewport));
</script>

<template>
  <DataViewTable
    v-if="viewMode === 'table'"
    :data="props.data"
    :columns="props.columns"
    :row-key="props.rowKey"
    :empty-text="props.emptyText"
  >
    <template v-for="(_, name) in $slots" #[name]="slotProps">
      <slot :name="name" v-bind="slotProps ?? {}" />
    </template>
  </DataViewTable>
  <DataViewCards
    v-else
    :data="props.data"
    :row-key="props.rowKey"
    :columns="props.cardColumns"
    :min-card-width="props.minCardWidth"
    :gap="props.cardGap"
    :empty-text="props.emptyText"
  >
    <template #default="slotProps">
      <slot name="card" v-bind="slotProps" />
    </template>
    <template #empty>
      <slot name="empty">{{ props.emptyText }}</slot>
    </template>
  </DataViewCards>
</template>
