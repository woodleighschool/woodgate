import { useNavigate, useParams } from "@tanstack/react-router";

import { QueryGate } from "@components/query-gate";
import { LocationForm } from "@features/locations/fields";
import { useLocation, useUpdateLocation } from "@features/resources/queries";

export function LocationEditPage() {
  const navigate = useNavigate();
  const { id } = useParams({ from: "/_authenticated/locations/$id/edit" });
  const query = useLocation(id);
  const update = useUpdateLocation(id);
  if (!query.data) {
    return (
      <QueryGate
        title="Failed to Load Location"
        error={query.error}
        onRetry={() => void query.refetch()}
      />
    );
  }
  return (
    <LocationForm
      key={id}
      title="Edit Location"
      initial={query.data}
      onSubmit={update.mutateAsync}
      onSuccess={(savedID) => void navigate({ to: "/locations/$id", params: { id: savedID } })}
      onCancel={() => void navigate({ to: "/locations/$id", params: { id } })}
    />
  );
}
