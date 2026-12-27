import { revalidateLogic, useForm } from "@tanstack/react-form";

import { FormActions } from "@components/form-actions";
import { PageHeader, PageShell } from "@components/layout/page-layout";
import { Field, FieldGroup, FieldLabel } from "@components/ui/field";
import { Input } from "@components/ui/input";
import { Switch } from "@components/ui/switch";
import { ValidatedFormField } from "@components/validated-form-field";
import { LocationCombobox } from "@features/resources/resource-comboboxes";
import { usePageFormExitGuard } from "@hooks/use-page-form-exit-guard";
import type { Station, StationMutation } from "@lib/api";
import { z } from "@lib/zod";

const schema = z.object({
  name: z.string().trim().min(1, "Name is required."),
  location: z
    .object({ id: z.number().positive(), name: z.string() })
    .nullable()
    .refine((value) => value !== null, "Location is required."),
  enabled: z.boolean(),
});

export function StationForm({
  title,
  initial,
  onSubmit,
  onSuccess,
  onCancel,
}: {
  title: string;
  initial?: Station;
  onSubmit: (body: StationMutation) => Promise<number>;
  onSuccess: (id: number) => void;
  onCancel: () => void;
}) {
  const form = useForm({
    defaultValues: {
      name: initial?.name ?? "",
      location: initial?.location ?? null,
      enabled: initial?.enabled ?? true,
    },
    validationLogic: revalidateLogic({ mode: "submit", modeAfterSubmission: "change" }),
    validators: { onDynamic: schema },
    onSubmit: async ({ value, formApi }) => {
      const id = await onSubmit({
        name: value.name.trim(),
        location_id: value.location?.id ?? 0,
        enabled: value.enabled,
      });
      formApi.reset(value);
      onSuccess(id);
    },
  });
  const exitGuard = usePageFormExitGuard({ form, onDiscard: onCancel });
  return (
    <>
      <PageShell>
        <PageHeader title={title} />
        <FieldGroup className="max-w-3xl">
          <form.Field name="name">
            {(field) => (
              <ValidatedFormField field={field} label="Name" htmlFor="station-name" required>
                {(control) => (
                  <Input
                    {...control}
                    value={field.state.value}
                    onBlur={field.handleBlur}
                    onChange={(event) => field.handleChange(event.target.value)}
                  />
                )}
              </ValidatedFormField>
            )}
          </form.Field>
          <form.Field name="location">
            {(field) => (
              <Field>
                <FieldLabel htmlFor="station-location">Location</FieldLabel>
                <LocationCombobox
                  id="station-location"
                  required
                  value={field.state.value}
                  onBlur={field.handleBlur}
                  onChange={field.handleChange}
                />
              </Field>
            )}
          </form.Field>
          <form.Field name="enabled">
            {(field) => (
              <Field orientation="horizontal">
                <Switch
                  id="station-enabled"
                  checked={field.state.value}
                  onCheckedChange={field.handleChange}
                />
                <FieldLabel htmlFor="station-enabled">Enabled</FieldLabel>
              </Field>
            )}
          </form.Field>
        </FieldGroup>
        <FormActions
          form={form}
          submitLabel={initial ? "Save" : "Create"}
          onCancel={exitGuard.requestDiscard}
        />
      </PageShell>
      {exitGuard.dialog}
    </>
  );
}
