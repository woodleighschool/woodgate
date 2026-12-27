import { useNavigate } from "@tanstack/react-router";

import { LocationForm } from "@features/locations/fields";
import { useCreateLocation } from "@features/resources/queries";

export function LocationCreatePage() {
  const navigate = useNavigate();
  const create = useCreateLocation();
  return (
    <LocationForm
      title="Create Location"
      onSubmit={create.mutateAsync}
      onSuccess={(id) => void navigate({ to: "/locations/$id", params: { id } })}
      onCancel={() => void navigate({ to: "/locations" })}
    />
  );
}
