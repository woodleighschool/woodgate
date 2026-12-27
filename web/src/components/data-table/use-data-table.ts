import { useTable } from "@tanstack/react-table";
import * as React from "react";

import { DATA_TABLE_DEFAULT_COLUMN } from "@components/data-table/data-table-sizing";
import {
  dataTableFeatures,
  type DataTableOptions,
  type DataTableRowData,
} from "@components/data-table/types";
import type { DataTableQuery } from "@components/data-table/use-data-table-search";

interface UseDataTableProps<TData extends DataTableRowData> extends Pick<
  DataTableOptions<TData>,
  "data" | "columns" | "getRowId"
> {
  tableState: DataTableQuery;
  rowCount: number | undefined;
}

export function useDataTable<TData extends DataTableRowData>({
  tableState,
  rowCount,
  ...options
}: UseDataTableProps<TData>) {
  const { pagination, onPaginationChange } = tableState;

  // Wait for the server's count before clamping a page restored from the URL.
  const pageCount =
    rowCount === undefined ? -1 : Math.max(1, Math.ceil(rowCount / pagination.pageSize));

  React.useEffect(() => {
    if (pageCount < 0 || pagination.pageIndex < pageCount) return;
    onPaginationChange({ ...pagination, pageIndex: pageCount - 1 });
  }, [pageCount, onPaginationChange, pagination]);

  return useTable({
    features: dataTableFeatures,
    ...options,
    pageCount,
    rowCount: rowCount ?? 0,
    state: {
      pagination,
      sorting: tableState.sorting,
      columnFilters: tableState.columnFilters,
    },
    defaultColumn: { ...DATA_TABLE_DEFAULT_COLUMN, enableColumnFilter: false },
    enableColumnResizing: true,
    columnResizeMode: "onChange",
    onPaginationChange,
    onSortingChange: tableState.onSortingChange,
    onColumnFiltersChange: tableState.onColumnFiltersChange,
    enableMultiSort: false,
    manualPagination: true,
    manualSorting: true,
    manualFiltering: true,
  });
}
