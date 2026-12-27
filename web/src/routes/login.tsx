import { createFileRoute } from "@tanstack/react-router";

import { redirectAuthenticatedFromLogin } from "@features/authn/guards";
import { LoginPage } from "@features/authn/login";
import { z } from "@lib/zod";

const searchSchema = z.object({
  sso_error: z.string().optional().catch(undefined),
});

export const Route = createFileRoute("/login")({
  validateSearch: searchSchema,
  beforeLoad: ({ context }) => redirectAuthenticatedFromLogin(context.queryClient),
  component: LoginPage,
});
