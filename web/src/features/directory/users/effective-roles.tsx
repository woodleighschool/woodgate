import { EnumBadge } from "@components/enum-badge";
import { TokenList } from "@components/token-list";
import type { RoleSummary } from "@lib/api";
import type { EnumMetadataMap } from "@lib/enum-metadata";

const NO_ACCESS = {
  none: {
    name: "No Access",
    description: "Cannot sign in until a role is assigned.",
  },
} satisfies EnumMetadataMap<"none">;

export function EffectiveRoles({
  roles,
  compact = false,
}: {
  roles: readonly RoleSummary[];
  compact?: boolean;
}) {
  if (!roles.length) return <EnumBadge value="none" metadata={NO_ACCESS} />;
  const names = roles.map((role) => role.name);
  return compact ? names.join(", ") : <TokenList values={names} />;
}
