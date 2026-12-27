import { revalidateLogic, useForm } from "@tanstack/react-form";
import { useRef, useState } from "react";

import { FormActions } from "@components/form-actions";
import { PageHeader, PageShell } from "@components/layout/page-layout";
import { QueryError } from "@components/query-error";
import { Field, FieldGroup, FieldLabel } from "@components/ui/field";
import { Input } from "@components/ui/input";
import { Switch } from "@components/ui/switch";
import { Textarea } from "@components/ui/textarea";
import { ValidatedFormField } from "@components/validated-form-field";
import { GroupPicker } from "@features/directory/groups/group-picker";
import type { SaveLocation } from "@features/resources/queries";
import { usePageFormExitGuard } from "@hooks/use-page-form-exit-guard";
import type { GroupSummary, Location } from "@lib/api";
import { z } from "@lib/zod";

import { EditableLocationImage, type LocationImageValue } from "./editable-image";
import { useLocationImageUpload } from "./upload";

const schema = z.object({
  name: z.string().trim().min(1, "Name is required."),
  description: z.string(),
  enabled: z.boolean(),
  notes: z.boolean(),
  photo: z.boolean(),
  background: z.custom<LocationImageValue>(),
  logo: z.custom<LocationImageValue>(),
  groups: z.custom<GroupSummary[]>(),
});

type FormState = z.infer<typeof schema>;

export function LocationForm({
  title,
  initial,
  onSubmit,
  onSuccess,
  onCancel,
}: {
  title: string;
  initial?: Location;
  onSubmit: (submission: SaveLocation) => Promise<Location>;
  onSuccess: (id: number) => void;
  onCancel: () => void;
}) {
  const [error, setError] = useState<Error | null>(null);
  const background = useLocationImageUpload("background");
  const logo = useLocationImageUpload("logo");
  const submission = useRef<AbortController | null>(null);
  const form = useForm({
    defaultValues: {
      name: initial?.name ?? "",
      description: initial?.description ?? "",
      enabled: initial?.enabled ?? true,
      notes: initial?.notes ?? false,
      photo: initial?.photo ?? false,
      background: locationImage(initial, "background"),
      logo: locationImage(initial, "logo"),
      groups: initial?.groups ?? [],
    } satisfies FormState,
    validationLogic: revalidateLogic({ mode: "submit", modeAfterSubmission: "change" }),
    validators: { onDynamic: schema },
    onSubmit: async ({ value, formApi }) => {
      setError(null);
      const controller = new AbortController();
      const { signal } = controller;
      submission.current = controller;
      try {
        const [backgroundID, logoID] = await Promise.all([
          background.mutateAsync({ image: value.background, signal }),
          logo.mutateAsync({ image: value.logo, signal }),
        ]);
        signal.throwIfAborted();
        const location = await onSubmit({
          body: {
            name: value.name.trim(),
            description: value.description.trim(),
            enabled: value.enabled,
            notes: value.notes,
            photo: value.photo,
            group_ids: value.groups.map((group) => group.id),
            background_object_id: backgroundID,
            logo_object_id: logoID,
          },
          signal,
        });
        if (signal.aborted) return;
        formApi.reset(value);
        onSuccess(location.id);
      } catch (cause) {
        if (signal.aborted) return;
        controller.abort();
        setError(cause instanceof Error ? cause : new Error("Unable to save location."));
      } finally {
        submission.current = null;
      }
    },
  });
  const exitGuard = usePageFormExitGuard({
    form,
    onDiscard: onCancel,
    cancelSubmission: () => submission.current?.abort(),
  });

  return (
    <>
      <PageShell>
        <PageHeader title={title} />
        <FieldGroup className="max-w-3xl">
          <form.Field name="name">
            {(field) => (
              <ValidatedFormField field={field} label="Name" htmlFor="location-name" required>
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
          <form.Field name="description">
            {(field) => (
              <Field>
                <FieldLabel htmlFor="location-description">Description</FieldLabel>
                <Textarea
                  id="location-description"
                  value={field.state.value}
                  onBlur={field.handleBlur}
                  onChange={(event) => field.handleChange(event.target.value)}
                />
              </Field>
            )}
          </form.Field>
          {LOCATION_TOGGLES.map(({ name, label }) => (
            <form.Field key={name} name={name}>
              {(field) => (
                <Field orientation="horizontal">
                  <Switch
                    id={`location-${name}`}
                    checked={field.state.value}
                    onCheckedChange={field.handleChange}
                  />
                  <FieldLabel htmlFor={`location-${name}`}>{label}</FieldLabel>
                </Field>
              )}
            </form.Field>
          ))}
          <form.Field name="background">
            {(field) => (
              <EditableLocationImage
                kind="background"
                value={field.state.value}
                onChange={field.handleChange}
              />
            )}
          </form.Field>
          <form.Field name="logo">
            {(field) => (
              <EditableLocationImage
                kind="logo"
                value={field.state.value}
                onChange={field.handleChange}
              />
            )}
          </form.Field>
          <form.Field name="groups">
            {(field) => (
              <Field>
                <FieldLabel htmlFor="location-groups">Directory Groups</FieldLabel>
                <GroupPicker
                  id="location-groups"
                  value={field.state.value}
                  onChange={field.handleChange}
                />
              </Field>
            )}
          </form.Field>
        </FieldGroup>
        <QueryError title="Failed to Save Location" error={error} />
        <FormActions
          form={form}
          submitLabel={initial ? "Save" : "Create"}
          onCancel={exitGuard.requestDiscard}
          canCancelWhileSubmitting={background.isPending || logo.isPending}
        />
      </PageShell>
      {exitGuard.dialog}
    </>
  );
}

function locationImage(
  location: Location | undefined,
  kind: "background" | "logo",
): LocationImageValue {
  const objectID = location?.[`${kind}_object_id`];
  const file = location?.[`${kind}_file`];
  const url = location?.[`${kind}_url`];
  return objectID && file && url
    ? { kind: "stored", objectID, filename: file.filename, url }
    : { kind: "none" };
}

const LOCATION_TOGGLES = [
  { name: "enabled", label: "Enabled" },
  { name: "notes", label: "Collect notes" },
  { name: "photo", label: "Require a photo" },
] as const;
