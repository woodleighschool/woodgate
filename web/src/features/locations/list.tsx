import { getRouteApi } from "@tanstack/react-router";
import { MapPin, Plus } from "lucide-react";

import { BooleanIndicator } from "@components/boolean-indicator";
import type { DataTableColumnDef } from "@components/data-table/types";
import { useDataTableSearch } from "@components/data-table/use-data-table-search";
import { PageHeader, PageShell } from "@components/layout/page-layout";
import { Link, TextLink } from "@components/link";
import { ResourceDataTable } from "@components/resource-data-table";
import { Button } from "@components/ui/button";
import { useCan } from "@features/authz/access";
import { useLocations } from "@features/resources/queries";
import type { Location } from "@lib/api";
import { nonEmpty } from "@lib/utils";

const routeApi = getRouteApi("/_authenticated/locations/");

const columns: DataTableColumnDef<Location>[] = [
  {
    id: "name",
    accessorKey: "name",
    header: "Name",
    cell: ({ row }) => (
      <TextLink to="/locations/$id" params={{ id: row.original.id }} className="font-medium">
        {row.original.name}
      </TextLink>
    ),
  },
  {
    id: "description",
    accessorKey: "description",
    header: "Description",
    cell: ({ row }) => nonEmpty(row.original.description) ?? "-",
  },
  {
    id: "enabled",
    accessorKey: "enabled",
    header: "Enabled",
    cell: ({ row }) => <BooleanIndicator value={row.original.enabled ?? true} />,
  },
];

export function LocationListPage() {
  const search = routeApi.useSearch();
  const navigate = routeApi.useNavigate();
  const tableSearch = useDataTableSearch({
    search,
    onSearchChange: (updater) => void navigate({ search: updater, replace: true }),
  });
  const query = useLocations(tableSearch);
  const canEdit = useCan({ resource: "locations", access: "edit" });
  return (
    <PageShell>
      <PageHeader
        title="Locations"
        description="Manage the places where people check in."
        actions={
          canEdit ? (
            <Button size="sm" render={<Link to="/locations/new" />} nativeButton={false}>
              <Plus data-icon="inline-start" />
              Create
            </Button>
          ) : null
        }
      />
      <ResourceDataTable
        query={query}
        columns={columns}
        tableSearch={tableSearch}
        icon={<MapPin />}
        emptyTitle="Locations"
        emptyDescription="Locations appear here once they are configured."
      />
    </PageShell>
  );
}
