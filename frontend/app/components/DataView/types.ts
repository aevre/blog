export interface DataTableColumn<T extends object, K extends string = never> {
  key: keyof T | K;
  title: string;
  hidden?: boolean;
  defaultValue?: string;

  width?: string | number;
  minWidth?: string | number;
  maxWidth?: string | number;
  align?: "start" | "center" | "end";
  nowrap?: boolean;

  // only symbol column.
  slotName?: `symbol-${string}`;
}

export type DataTableCellSlotProps<T extends object, K extends string, V = unknown> = {
  value: V;
  row: T;
  column: DataTableColumn<T, K>;
};

export type DataTableSlots<T extends object, K extends string = never> = {
  [P in Extract<keyof T, string> as `cell-${P}`]?: (
    props: DataTableCellSlotProps<T, K, T[P]>,
  ) => unknown;
} & {
  [P in Exclude<K, keyof T> as `cell-${P}`]?: (props: DataTableCellSlotProps<T, K>) => unknown;
} & {
  [name: string]: ((props: DataTableCellSlotProps<T, K>) => unknown) | undefined;
  caption?: () => unknown;
  description?: () => unknown;
  empty?: () => unknown;
};

export type DataCardPadding = "none" | "sm" | "md" | "lg";
