import type { UseQueryResult } from "@tanstack/react-query";
import type { ReactNode } from "react";

import { DataTable } from "@components/data-table/data-table";
import { DataTableEmpty } from "@components/data-table/data-table-empty";
import type { DataTableExportOptions } from "@components/data-table/data-table-export";
import { DataTableSearchInput } from "@components/data-table/data-table-search-input";
import { DataTableSkeleton } from "@components/data-table/data-table-skeleton";
import type { DataTableColumnDef, DataTableRowData } from "@components/data-table/types";
import { useDataTable } from "@components/data-table/use-data-table";
import type { DataTableQuery } from "@components/data-table/use-data-table-search";
import { QueryError } from "@components/query-error";
import type { ApiError, Page } from "@lib/api";

export function ResourceDataTable<T extends DataTableRowData>({
  query,
  columns,
  tableSearch,
  icon,
  emptyTitle,
  emptyDescription,
  filters,
  exportOptions,
  onRowClick,
}: {
  query: UseQueryResult<Page<T>, ApiError>;
  columns: DataTableColumnDef<T>[];
  tableSearch: DataTableQuery;
  icon: ReactNode;
  emptyTitle: string;
  emptyDescription: string;
  filters?: ReactNode;
  exportOptions?: DataTableExportOptions<T>;
  onRowClick?: (row: T) => void;
}) {
  const table = useDataTable({
    tableState: tableSearch,
    data: query.data?.items ?? [],
    columns,
    rowCount: query.data?.count,
  });

  if (query.isLoadingError) {
    return (
      <QueryError
        title={`Failed to Load ${emptyTitle}`}
        error={query.error}
        onRetry={() => void query.refetch()}
      />
    );
  }
  if (query.isPending)
    return <DataTableSkeleton columnCount={columns.length} withExport={!!exportOptions} />;

  return (
    <DataTable
      table={table}
      pending={query.isPlaceholderData}
      exportOptions={exportOptions}
      onRowClick={onRowClick}
      empty={
        <DataTableEmpty
          icon={icon}
          filtered={tableSearch.isFiltered}
          title={`No ${emptyTitle}`}
          description={emptyDescription}
        />
      }
    >
      <DataTableSearchInput
        loading={query.isPlaceholderData}
        value={tableSearch.q ?? ""}
        onValueChange={tableSearch.onQueryChange}
      />
      {filters}
    </DataTable>
  );
}
