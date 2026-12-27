import { useTable } from "@tanstack/react-table";
import * as React from "react";

import {
  DATA_TABLE_DEFAULT_COLUMN,
  DataTableCellContent,
  DataTableResizeHandle,
  getDataTableColumnStyle,
} from "@components/data-table/data-table-sizing";
import { TableSurface } from "@components/data-table/table-surface";
import {
  dataTableFeatures,
  type DataTableColumnDef,
  type DataTableRowData,
} from "@components/data-table/types";
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@components/ui/table";

interface DataTableStaticProps<
  TData extends DataTableRowData,
> extends React.ComponentProps<"section"> {
  columns: DataTableColumnDef<TData>[];
  data: TData[];
  empty?: React.ReactNode;
  heading?: React.ReactNode;
}

// Presentational table for nested/local row sets (no pagination, no URL state).
// Use this for detail-page tables and pickers; the server DataTable is only for
// top-level paginated lists.
export function DataTableStatic<TData extends DataTableRowData>({
  columns,
  data,
  empty,
  heading,
  ...props
}: DataTableStaticProps<TData>) {
  const table = useTable({
    features: dataTableFeatures,
    data,
    columns,
    defaultColumn: DATA_TABLE_DEFAULT_COLUMN,
    enableColumnResizing: true,
    columnResizeMode: "onChange",
  });

  return (
    <TableSurface
      heading={heading}
      empty={table.getRowModel().rows.length ? undefined : empty}
      {...props}
    >
      <Table className="block" style={{ width: `max(100%, ${table.getTotalSize()}px)` }}>
        <TableHeader className="block">
          {table.getHeaderGroups().map((headerGroup) => (
            <TableRow key={headerGroup.id} className="flex w-full">
              {headerGroup.headers.map((header) => (
                <TableHead
                  key={header.id}
                  colSpan={header.colSpan}
                  style={getDataTableColumnStyle(header.column)}
                  className="group/table-head relative flex min-w-0 items-center overflow-visible"
                >
                  {header.isPlaceholder ? null : (
                    <div className="w-full min-w-0 truncate">
                      <table.FlexRender header={header} />
                    </div>
                  )}
                  <DataTableResizeHandle header={header} />
                </TableHead>
              ))}
            </TableRow>
          ))}
        </TableHeader>
        <TableBody className="block">
          {table.getRowModel().rows.map((row) => (
            <TableRow key={row.id} className="group/row flex w-full">
              {row.getVisibleCells().map((cell) => (
                <TableCell
                  key={cell.id}
                  style={getDataTableColumnStyle(cell.column)}
                  className="flex min-h-9 min-w-0 items-center overflow-hidden py-0"
                >
                  <DataTableCellContent>
                    <table.FlexRender cell={cell} />
                  </DataTableCellContent>
                </TableCell>
              ))}
            </TableRow>
          ))}
        </TableBody>
      </Table>
    </TableSurface>
  );
}
