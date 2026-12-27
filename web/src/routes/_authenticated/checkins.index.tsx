import { createFileRoute, stripSearchParams } from "@tanstack/react-router";

import { CheckinListPage } from "@features/checkins/list";
import { createTableSearchSchema, TABLE_SEARCH_DEFAULTS } from "@lib/table-search";
import { z } from "@lib/zod";

const searchSchema = createTableSearchSchema([
  "user",
  "department",
  "location",
  "direction",
  "occurred_at",
])
  .extend({
    departments: z.array(z.string()).optional().catch(undefined),
    location_id: z.coerce.number().int().positive().optional().catch(undefined),
    user_id: z.coerce.number().int().positive().optional().catch(undefined),
    direction: z.enum(["check_in", "check_out"]).optional().catch(undefined),
    period: z.literal("all").optional().catch(undefined),
    from: z.iso.date().optional().catch(undefined),
    to: z.iso.date().optional().catch(undefined),
  })
  .transform((search) => {
    if (search.to && !search.from) return { ...search, to: undefined };
    if (search.from && search.to && search.from > search.to) {
      return { ...search, from: search.to, to: search.from };
    }
    return search;
  });

export const Route = createFileRoute("/_authenticated/checkins/")({
  validateSearch: searchSchema,
  search: { middlewares: [stripSearchParams(TABLE_SEARCH_DEFAULTS)] },
  component: CheckinListPage,
});
