<script setup lang="ts" generic="T extends object, K extends string = never">
import { toDisplayString, type VNode } from "vue";
import type { DataTableColumn } from "./types";

interface Props {
  data: T[];
  columns: DataTableColumn<T, K>[];
  rowKey: keyof T | ((row: T) => PropertyKey);
  emptyText?: string;
}

const { data, columns, rowKey, emptyText = undefined } = defineProps<Props>();
const { $ts } = useI18n();

type CellSlotProps<V> = {
  value: V;
  row: T;
  column: DataTableColumn<T, K>;
};

type Slots = {
  [P in Extract<keyof T, string> as `cell-${P}`]?: (props: CellSlotProps<T[P]>) => unknown;
} & {
  [P in Exclude<K, keyof T> as `cell-${P}`]:
    | ((props: CellSlotProps<unknown>) => unknown)
    | undefined;
} & {
  [name: `symbol-${string}`]: ((props: CellSlotProps<unknown>) => unknown) | undefined;
  empty?: () => unknown;
};

const slots = defineSlots<Slots>();

const visibleColumns = computed(() => {
  return columns.filter((column) => !column.hidden);
});

function getRowKey(row: T): PropertyKey {
  if (typeof rowKey === "function") {
    return rowKey(row);
  }

  const value = row[rowKey];
  return typeof value === "number" || typeof value === "symbol" ? value : String(value);
}

function getCellValue(row: T, column: DataTableColumn<T, K>): unknown {
  return row[column.key as keyof T];
}

function CellContent(props: { row: T; column: DataTableColumn<T, K> }) {
  const { row, column } = props;
  const value = getCellValue(row, column);

  const slot = (slots as Record<string, ((p: CellSlotProps<unknown>) => unknown) | undefined>)[
    typeof column.key === "symbol" ? (column.slotName ?? "") : `cell-${String(column.key)}`
  ];

  return (slot ? slot({ value, row, column }) : toDisplayString(value)) as VNode | string;
}

function getColumnWidth(width?: string | number) {
  if (typeof width === "number") {
    return `${width}px`;
  }
  return width;
}

function getColumnStyle(column: DataTableColumn<T, K>) {
  return {
    width: getColumnWidth(column.width),
    minWidth: getColumnWidth(column.minWidth),
    textAlign: column.align ?? "start",
    whiteSpace: column.nowrap ? ("nowrap" as const) : undefined,
  };
}
</script>

<template>
  <div class="data-table">
    <table>
      <thead>
        <tr>
          <th
            v-for="column in visibleColumns"
            :key="column.key"
            :style="getColumnStyle(column)"
            scope="col"
          >
            {{ column.title }}
          </th>
        </tr>
      </thead>
      <tbody>
        <template v-if="data.length > 0">
          <tr v-for="row in data" :key="getRowKey(row)">
            <td v-for="column in visibleColumns" :key="column.key" :style="getColumnStyle(column)">
              <CellContent :row="row" :column="column" />
            </td>
          </tr>
        </template>
        <tr v-else>
          <td :colspan="Math.max(visibleColumns.length, 1)" :style="{ textAlign: 'center' }">
            <slot name="empty">{{ emptyText ?? $ts("common.noData") }}</slot>
          </td>
        </tr>
      </tbody>
    </table>
  </div>
</template>

<style lang="less" scoped>
.data-table {
  width: 100%;
  overflow-x: auto;
}

table {
  width: 100%;
  border-collapse: collapse;
}

th,
td {
  padding: 12px 16px;
  text-align: start;
}

th {
  font-weight: 600;
}
</style>
