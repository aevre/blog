export interface DataTableColumn<T extends object, K extends string = never> {
  key: keyof T | K;
  title: string;
  hidden?: boolean;

  width?: string | number;
  minWidth?: string | number;
  align?: "start" | "center" | "end";
  nowrap?: boolean;

  // only symbol column.
  slotName?: `symbol-${string}`;
}
