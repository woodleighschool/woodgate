import { getRouteApi } from "@tanstack/react-router";
import { UsersRound } from "lucide-react";
import { useMemo } from "react";

import { DataTable } from "@components/data-table/data-table";
import { DataTableEmpty } from "@components/data-table/data-table-empty";
import { DataTableSearchInput } from "@components/data-table/data-table-search-input";
import { DataTableSkeleton } from "@components/data-table/data-table-skeleton";
import type { DataTableColumnDef } from "@components/data-table/types";
import { useDataTable } from "@components/data-table/use-data-table";
import { useDataTableSearch } from "@components/data-table/use-data-table-search";
import { PageHeader, PageShell } from "@components/layout/page-layout";
import { TextLink } from "@components/link";
import { QueryError } from "@components/query-error";
import { useGroups } from "@features/directory/groups/queries";
import type { Group } from "@lib/api";
import { countLabel, nonEmpty } from "@lib/utils";

const routeApi = getRouteApi("/_authenticated/directory/groups/");

const groupColumns: DataTableColumnDef<Group>[] = [
  {
    id: "display_name",
    accessorKey: "display_name",
    header: "Name",
    cell: ({ row }) => (
      <TextLink to="/directory/groups/$id" params={{ id: row.original.id }} className="font-medium">
        {row.original.display_name}
      </TextLink>
    ),
    enableHiding: false,
  },
  {
    id: "mail_nickname",
    accessorKey: "mail_nickname",
    header: "Nickname",
    cell: ({ row }) => nonEmpty(row.original.mail_nickname) ?? "-",
  },
  {
    id: "member_count",
    accessorKey: "member_count",
    header: "Members",
    cell: ({ row }) => (
      <TextLink to="/directory/users" search={{ group_id: row.original.id }}>
        {countLabel(row.original.member_count, "member")}
      </TextLink>
    ),
  },
];

export function GroupListPage() {
  const search = routeApi.useSearch();
  const navigate = routeApi.useNavigate();
  const tableSearch = useDataTableSearch({
    search,
    onSearchChange: (updater) => void navigate({ search: updater, replace: true }),
  });

  const query = useGroups({
    q: tableSearch.q,
    page: tableSearch.page,
    per_page: tableSearch.per_page,
    sort: tableSearch.sort,
  });

  const groups = useMemo(() => query.data?.items ?? [], [query.data?.items]);
  const table = useDataTable({
    tableState: tableSearch,
    data: groups,
    columns: groupColumns,
    rowCount: query.data?.count,
    getRowId: (row) => String(row.id),
  });

  return (
    <PageShell>
      <PageHeader title="Groups" description="Browse directory groups." />

      {query.isLoadingError ? (
        <QueryError
          title="Failed to Load Groups"
          error={query.error}
          onRetry={() => void query.refetch()}
        />
      ) : query.isLoading ? (
        <DataTableSkeleton columnCount={3} />
      ) : (
        <DataTable
          table={table}
          pending={query.isPlaceholderData}
          empty={
            <DataTableEmpty
              icon={<UsersRound />}
              filtered={tableSearch.isFiltered}
              title="No Groups"
              description="Groups appear after directory sync."
            />
          }
        >
          <DataTableSearchInput
            loading={query.isPlaceholderData}
            value={tableSearch.q ?? ""}
            onValueChange={tableSearch.onQueryChange}
          />
        </DataTable>
      )}
    </PageShell>
  );
}
