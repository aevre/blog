<script setup lang="ts" generic="T extends object, K extends string = never">
import { toDisplayString, type VNode } from "vue";
import type { DataTableCellSlotProps, DataTableColumn, DataTableSlots } from "./types";

interface Props {
  data: T[];
  columns: DataTableColumn<T, K>[];
  rowKey: keyof T | ((row: T) => PropertyKey);
  emptyText?: string;
}

const { data, columns, rowKey, emptyText = undefined } = defineProps<Props>();
const { $ts } = useI18n();

const slots = defineSlots<DataTableSlots<T, K>>();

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
  return column.key in row ? row[column.key as keyof T] : undefined;
}

function CellContent(props: { row: T; column: DataTableColumn<T, K> }) {
  const { row, column } = props;
  const value = getCellValue(row, column);

  const slot = (
    slots as Record<string, ((p: DataTableCellSlotProps<T, K>) => unknown) | undefined>
  )[typeof column.key === "symbol" ? (column.slotName ?? "") : `cell-${String(column.key)}`];

  return (
    slot ? slot({ value, row, column }) : toDisplayString(value ?? column.defaultValue ?? "")
  ) as VNode | string;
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
    maxWidth: getColumnWidth(column.maxWidth),
    textAlign: column.align ?? "start",
    whiteSpace: column.nowrap ? ("nowrap" as const) : undefined,
  };
}
</script>

<template>
  <div class="data-table">
    <table>
      <caption v-if="$slots.caption || $slots.description">
        <slot name="caption" />
        <small v-if="$slots.description"><slot name="description" /></small>
      </caption>
      <thead>
        <tr>
          <th
            v-for="column in visibleColumns"
            :key="column.key"
            :style="getColumnStyle(column)"
            scope="col"
          >
            <slot
              :name="`header-${String(column.key)}`"
              :column="column"
              :value="undefined"
              :row="data[0] as T"
            >
              {{ column.title }}
            </slot>
          </th>
        </tr>
      </thead>
      <tbody>
        <template v-if="data.length > 0">
          <tr v-for="row in data" :key="getRowKey(row)">
            <td v-for="column in visibleColumns" :key="column.key" :style="getColumnStyle(column)">
              <slot
                :name="`cell-${String(column.key)}`"
                :value="getCellValue(row, column)"
                :row="row"
                :column="column"
              >
                <CellContent :row="row" :column="column" />
              </slot>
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

caption {
  padding: 0 16px 12px;
  text-align: start;
  caption-side: top;
  font-weight: 600;
}

caption small {
  display: block;
  margin-top: 4px;
  color: var(--color-text-secondary);
  font-weight: 400;
}

th {
  font-weight: 600;
}
</style>
