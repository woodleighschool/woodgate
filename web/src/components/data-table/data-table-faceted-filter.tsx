import * as React from "react";

import type { DataTableColumn, DataTableRowData } from "@components/data-table/types";
import { FacetedFilter, type FacetedFilterOption } from "@components/faceted-filter";

interface DataTableFacetedFilterProps<TData extends DataTableRowData, TValue> {
  column?: DataTableColumn<TData, TValue>;
  title?: string;
  options: FacetedFilterOption[];
  multiple: boolean;
}

export function DataTableFacetedFilter<TData extends DataTableRowData, TValue>({
  column,
  title,
  options,
  multiple,
}: DataTableFacetedFilterProps<TData, TValue>) {
  const columnFilterValue = column?.getFilterValue();
  const value = React.useMemo(
    () => (Array.isArray(columnFilterValue) ? columnFilterValue.map(String) : []),
    [columnFilterValue],
  );

  function setFilter(next: string[]) {
    column?.setFilterValue(next.length > 0 ? next : undefined);
  }
  return (
    <FacetedFilter
      title={title}
      options={options}
      value={value}
      multiple={multiple}
      onValueChange={setFilter}
    />
  );
}
