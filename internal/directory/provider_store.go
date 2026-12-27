package directory

import (
	"context"
	"errors"
	"strings"

	"github.com/jackc/pgx/v5"

	graph "github.com/woodleighschool/goodies/entra"
	"github.com/woodleighschool/woodgate/internal/postgres"
)

// ApplyEntraSnapshot reconciles an Entra snapshot in one transaction.
func (s *Store) ApplyEntraSnapshot(ctx context.Context, snapshot graph.Snapshot) error {
	return pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		if err := stageEntraSnapshot(ctx, tx, snapshot); err != nil {
			return err
		}
		if err := bindEntraTenant(ctx, tx, snapshot.TenantID.String()); err != nil {
			return err
		}
		if err := reconcileUserSnapshot(ctx, tx); err != nil {
			return err
		}
		if err := reconcileGroupSnapshot(ctx, tx); err != nil {
			return err
		}
		return reconcileGroupMembershipSnapshot(ctx, tx)
	})
}

// Commit the binding only when reconciliation succeeds. A new tenant must
// never inherit the current directory's accounts or grants.
func bindEntraTenant(ctx context.Context, tx pgx.Tx, tenant string) error {
	tag, err := tx.Exec(ctx, `INSERT INTO entra_directory (tenant_id) VALUES ($1) ON CONFLICT DO NOTHING`, tenant)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		var matches bool
		if err := tx.QueryRow(ctx, `SELECT tenant_id = $1 FROM entra_directory`, tenant).Scan(&matches); err != nil {
			return err
		}
		if !matches {
			return errors.New("directory belongs to a different Entra tenant")
		}
		return nil
	}

	// On upgrade there is no tenant on file. Refuse to replace an entire
	// existing directory without a single matching Graph object ID.
	var unrelated bool
	if err := tx.QueryRow(ctx, `
SELECT (EXISTS (SELECT FROM users WHERE source = 'entra' AND deleted_at IS NULL)
        OR EXISTS (SELECT FROM directory_groups WHERE source = 'entra'))
  AND NOT EXISTS (SELECT FROM users JOIN directory_user_snapshot USING (external_id) WHERE source = 'entra')
  AND NOT EXISTS (SELECT FROM directory_groups JOIN directory_group_snapshot USING (external_id) WHERE source = 'entra')`).Scan(&unrelated); err != nil {
		return err
	}
	if unrelated {
		return errors.New("first Entra sync has no users or groups in common with the existing directory, verify the tenant ID")
	}
	return nil
}

func stageEntraSnapshot(ctx context.Context, tx pgx.Tx, snapshot graph.Snapshot) error {
	if _, err := tx.Exec(ctx, `
CREATE TEMP TABLE IF NOT EXISTS directory_group_snapshot (
    position bigint NOT NULL,
    external_id text NOT NULL,
    display_name text NOT NULL,
    mail_nickname text
) ON COMMIT DELETE ROWS`); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `
CREATE TEMP TABLE IF NOT EXISTS directory_user_snapshot (
    position bigint NOT NULL,
    external_id text NOT NULL,
    user_principal_name text NOT NULL,
    mail text,
    mail_nickname text,
    display_name text NOT NULL,
    given_name text,
    family_name text,
    department text,
    enabled boolean NOT NULL,
    group_external_ids text[] NOT NULL
) ON COMMIT DELETE ROWS`); err != nil {
		return err
	}

	if len(snapshot.Groups) > 0 {
		if _, err := tx.CopyFrom(
			ctx,
			pgx.Identifier{"directory_group_snapshot"},
			[]string{"position", "external_id", "display_name", "mail_nickname"},
			pgx.CopyFromSlice(len(snapshot.Groups), func(i int) ([]any, error) {
				group := snapshot.Groups[i]
				return []any{
					int64(i),
					group.ExternalID,
					group.DisplayName,
					postgres.NullString(group.MailNickname),
				}, nil
			}),
		); err != nil {
			return err
		}
	}

	if len(snapshot.Users) == 0 {
		return nil
	}
	_, err := tx.CopyFrom(
		ctx,
		pgx.Identifier{"directory_user_snapshot"},
		[]string{
			"position",
			"external_id",
			"user_principal_name",
			"mail",
			"mail_nickname",
			"display_name",
			"given_name",
			"family_name",
			"department",
			"enabled",
			"group_external_ids",
		},
		pgx.CopyFromSlice(len(snapshot.Users), func(i int) ([]any, error) {
			user := snapshot.Users[i]
			groupExternalIDs := user.GroupExternalIDs
			if groupExternalIDs == nil {
				groupExternalIDs = []string{}
			}
			return []any{
				int64(i),
				user.ExternalID,
				strings.TrimSpace(user.UserPrincipalName),
				postgres.NullString(strings.TrimSpace(user.Mail)),
				postgres.NullString(user.MailNickname),
				user.DisplayName,
				postgres.NullString(user.GivenName),
				postgres.NullString(user.FamilyName),
				postgres.NullString(user.Department),
				user.Enabled,
				groupExternalIDs,
			}, nil
		}),
	)
	return err
}

func reconcileGroupSnapshot(ctx context.Context, tx pgx.Tx) error {
	if _, err := tx.Exec(ctx, `
INSERT INTO directory_groups (source, external_id, display_name, mail_nickname)
SELECT
    $1::directory_source,
    external_id,
    display_name,
    mail_nickname
FROM (
    SELECT DISTINCT ON (external_id)
        position,
        external_id,
        display_name,
        mail_nickname
    FROM directory_group_snapshot
    ORDER BY external_id, position DESC
) snapshot
ON CONFLICT (source, external_id) DO UPDATE SET
    display_name = EXCLUDED.display_name,
    mail_nickname = EXCLUDED.mail_nickname,
    updated_at = now()
WHERE (directory_groups.display_name, directory_groups.mail_nickname)
      IS DISTINCT FROM (EXCLUDED.display_name, EXCLUDED.mail_nickname)`, string(SourceEntra)); err != nil {
		return err
	}

	_, err := tx.Exec(ctx, `
DELETE FROM directory_groups groups
WHERE groups.source = $1::directory_source
  AND NOT EXISTS (
      SELECT 1
      FROM directory_group_snapshot snapshot
      WHERE snapshot.external_id = groups.external_id
  )`, string(SourceEntra))
	return err
}

func reconcileUserSnapshot(ctx context.Context, tx pgx.Tx) error {
	_, err := tx.Exec(ctx, `
MERGE INTO users AS u
USING (
    SELECT DISTINCT ON (external_id)
        external_id, COALESCE(mail, user_principal_name) AS email, display_name,
        user_principal_name, mail_nickname, given_name, family_name, department, enabled
    FROM directory_user_snapshot
    ORDER BY external_id, position DESC
) AS snapshot
ON u.source = $1::directory_source AND u.external_id = snapshot.external_id
WHEN MATCHED AND (
    u.deleted_at IS NOT NULL OR
    (u.email, u.name, u.user_principal_name, u.mail_nickname, u.given_name, u.family_name, u.department, u.enabled)
    IS DISTINCT FROM
    (snapshot.email, snapshot.display_name, snapshot.user_principal_name, snapshot.mail_nickname,
     snapshot.given_name, snapshot.family_name, snapshot.department, snapshot.enabled)
) THEN UPDATE SET
    email = snapshot.email,
    name = snapshot.display_name,
    user_principal_name = snapshot.user_principal_name,
    mail_nickname = snapshot.mail_nickname,
    given_name = snapshot.given_name,
    family_name = snapshot.family_name,
    department = snapshot.department,
    enabled = snapshot.enabled,
    deleted_at = NULL,
    updated_at = now()
WHEN NOT MATCHED BY TARGET THEN INSERT (
    source, external_id, email, name, user_principal_name,
    mail_nickname, given_name, family_name, department, enabled
) VALUES (
    $1::directory_source, snapshot.external_id, snapshot.email, snapshot.display_name, snapshot.user_principal_name,
    snapshot.mail_nickname, snapshot.given_name, snapshot.family_name, snapshot.department, snapshot.enabled
)
WHEN NOT MATCHED BY SOURCE AND u.source = $1::directory_source AND u.deleted_at IS NULL
    THEN UPDATE SET deleted_at = now(), updated_at = now()`, string(SourceEntra))
	return err
}

func reconcileGroupMembershipSnapshot(ctx context.Context, tx pgx.Tx) error {
	if _, err := tx.Exec(ctx, `
DELETE FROM directory_group_memberships membership
USING users, directory_groups groups
WHERE membership.user_id = users.id
  AND membership.group_id = groups.id
  AND users.source = $1::directory_source
  AND groups.source = $1::directory_source`, string(SourceEntra)); err != nil {
		return err
	}

	_, err := tx.Exec(ctx, `
WITH current_users AS (
    SELECT DISTINCT ON (external_id)
        external_id,
        group_external_ids
    FROM directory_user_snapshot
    ORDER BY external_id, position DESC
)
INSERT INTO directory_group_memberships (user_id, group_id)
SELECT DISTINCT users.id, groups.id
FROM current_users snapshot
CROSS JOIN LATERAL unnest(snapshot.group_external_ids) AS membership(group_external_id)
JOIN users
  ON users.source = $1::directory_source
 AND users.external_id = snapshot.external_id
JOIN directory_groups groups
  ON groups.source = $1::directory_source
 AND groups.external_id = membership.group_external_id
ON CONFLICT DO NOTHING`, string(SourceEntra))
	return err
}
