//go:build postgres

package directory

import (
	"errors"
	"testing"
	"time"
	"uuid"

	"github.com/woodleighschool/goodies/auth/v3/authn"
	"github.com/woodleighschool/goodies/auth/v3/oidc"
	graph "github.com/woodleighschool/goodies/entra"

	"github.com/woodleighschool/woodgate/internal/fault"
	"github.com/woodleighschool/woodgate/internal/testutil/testdb"
)

func TestEntraSnapshotKeepsLocalAndEntraUsersSeparate(t *testing.T) {
	database, ctx := testdb.Open(t)
	store := NewStore(database)
	service := NewUserService(store)
	authnStore := NewAuthnStore(store)
	var adminID int64
	if err := database.QueryRow(ctx, `SELECT id FROM authz_roles WHERE key = 'admin'`).Scan(&adminID); err != nil {
		t.Fatalf("get admin role: %v", err)
	}

	local, err := service.Create(ctx, UserCreate{
		Email:    "shared@example.invalid",
		Name:     "Local User",
		RoleIDs:  []int64{adminID},
		Password: "correct-password",
	})
	if err != nil {
		t.Fatalf("create local user: %v", err)
	}
	if err := store.ApplyEntraSnapshot(ctx, graph.Snapshot{
		TenantID: testTenantID,
		Users: []graph.User{{
			ExternalID:        testMemberID,
			Mail:              local.Email,
			UserPrincipalName: "provider-upn@example.invalid",
			DisplayName:       "Provider Identity",
			Enabled:           true,
		}},
	}); err != nil {
		t.Fatalf("apply provider snapshot: %v", err)
	}

	var providerID int64
	if err := database.QueryRow(ctx, `
SELECT id FROM users
WHERE source = 'entra' AND external_id = $1`, testMemberID).Scan(&providerID); err != nil {
		t.Fatalf("load provider user: %v", err)
	}
	if providerID == local.ID {
		t.Fatalf("provider user reused local user ID %d", local.ID)
	}
	if principal, err := authnStore.GetSSOPrincipal(ctx, entraIdentity(testMemberID, local.Email)); err != nil || principal.ID != providerID {
		t.Fatalf("SSO lookup before application grant = %+v, %v", principal, err)
	}

	granted, err := service.SetRolesByEmail(ctx, local.Email, []int64{adminID})
	if err != nil {
		t.Fatalf("grant provider role by email: %v", err)
	}
	if granted.ID != providerID {
		t.Fatalf("granted user ID = %d, want provider user %d", granted.ID, providerID)
	}
	if sso, err := authnStore.GetSSOPrincipal(ctx, entraIdentity(testMemberID, local.Email)); err != nil || sso.ID != providerID {
		t.Fatalf("SSO user after provider grant = %+v, %v", sso, err)
	}
	if login, err := authnStore.GetPasswordIdentityByEmail(ctx, local.Email); err != nil || login.ID != local.ID {
		t.Fatalf("password login user = %+v, %v", login, err)
	}
}

func TestFirstEntraSyncProtectsExistingAccounts(t *testing.T) {
	database, ctx := testdb.Open(t)
	store := NewStore(database)
	auth := NewAuthnStore(store)
	var existingID int64
	if err := database.QueryRow(ctx, `INSERT INTO users (source,external_id,email,name)
VALUES ('entra',$1,'old@example.invalid','Member') RETURNING id`, testMemberID).Scan(&existingID); err != nil {
		t.Fatal(err)
	}

	identity := entraIdentity(testMemberID, "old@example.invalid")
	if _, err := auth.GetSSOPrincipal(ctx, identity); !errors.Is(err, errEntraDirectoryUnavailable) {
		t.Fatalf("sign-in before first sync = %v", err)
	}
	snapshot := graph.Snapshot{TenantID: uuid.New(), Users: []graph.User{{
		ExternalID: otherMemberID, Mail: identity.Email, DisplayName: "Member", UserPrincipalName: "member@example.invalid", Enabled: true,
	}}}
	if err := store.ApplyEntraSnapshot(ctx, snapshot); err == nil {
		t.Fatal("bound existing directory to unrelated objects on email alone")
	}
	snapshot.TenantID = testTenantID
	snapshot.Users[0].ExternalID = testMemberID
	if err := store.ApplyEntraSnapshot(ctx, snapshot); err != nil {
		t.Fatal(err)
	}
	got, err := auth.GetSSOPrincipal(ctx, identity)
	if err != nil || got.ID != existingID {
		t.Fatalf("first successful sync returned %+v, %v, want existing account %d", got, err, existingID)
	}
}

func TestSSORequiresTheSyncedTenantAndObject(t *testing.T) {
	database, ctx := testdb.Open(t)
	store := NewStore(database)
	auth := NewAuthnStore(store)
	const mail = "shared@example.invalid"
	snapshot := graph.Snapshot{TenantID: testTenantID, Users: []graph.User{
		{ExternalID: testMemberID, Mail: mail, UserPrincipalName: "member@example.invalid", DisplayName: "Member", Enabled: true},
	}}
	if err := store.ApplyEntraSnapshot(ctx, snapshot); err != nil {
		t.Fatal(err)
	}
	identity := entraIdentity(testMemberID, "")
	before, err := auth.GetSSOPrincipal(ctx, identity)
	if err != nil || before.Email != mail {
		t.Fatalf("lookup without email = %+v, %v", before, err)
	}
	foreign := entraIdentity(testMemberID, mail)
	foreign.Entra.TenantID = uuid.New()
	for _, unbound := range []oidc.Identity{
		{Issuer: "https://other.example.invalid", Subject: testMemberID, Email: mail},
		entraIdentity(otherMemberID, mail),
	} {
		if _, err := auth.GetSSOPrincipal(ctx, unbound); !errors.Is(err, authn.ErrPrincipalNotFound) {
			t.Fatalf("unbound identity admitted with matching email: %v", err)
		}
	}
	if _, err := auth.GetSSOPrincipal(ctx, foreign); !errors.Is(err, errEntraDirectoryUnavailable) {
		t.Fatalf("sign-in with the wrong directory = %v", err)
	}
	if err := store.ApplyEntraSnapshot(ctx, graph.Snapshot{TenantID: foreign.Entra.TenantID}); err == nil {
		t.Fatal("sync accepted a different tenant")
	}
	if _, err := auth.GetSSOPrincipal(ctx, identity); err != nil {
		t.Fatalf("rejected sync changed the original tenant: %v", err)
	}
	snapshot.Users[0].Mail = "renamed@example.invalid"
	snapshot.Users = append(snapshot.Users, graph.User{ExternalID: otherMemberID, Mail: mail, UserPrincipalName: "replacement@example.invalid", DisplayName: "Replacement", Enabled: true})
	if err := store.ApplyEntraSnapshot(ctx, snapshot); err != nil {
		t.Fatal(err)
	}
	identity.Email = mail
	current, err := auth.GetSSOPrincipal(ctx, identity)
	if err != nil || current.ID != before.ID || current.Email != snapshot.Users[0].Mail {
		t.Fatalf("lookup after email reassignment = %+v, %v", current, err)
	}
	snapshot.Users = snapshot.Users[1:]
	if err := store.ApplyEntraSnapshot(ctx, snapshot); err != nil {
		t.Fatal(err)
	}
	if _, err := auth.GetSSOPrincipal(ctx, identity); !errors.Is(err, authn.ErrPrincipalNotFound) {
		t.Fatalf("deleted object with reassigned email = %v", err)
	}
}

func TestSyncRestoresDeletedMember(t *testing.T) {
	db, ctx := testdb.Open(t)
	store := NewStore(db)
	users := NewUserService(store)
	snapshot := graph.Snapshot{
		TenantID: testTenantID,
		Users: []graph.User{{
			ExternalID: "member", UserPrincipalName: "member@example.invalid", Enabled: true,
			GroupExternalIDs: []string{"team"},
		}},
		Groups: []graph.Group{{ExternalID: "team", DisplayName: "Team"}},
	}
	if err := store.ApplyEntraSnapshot(ctx, snapshot); err != nil {
		t.Fatal(err)
	}
	var userID, groupID int64
	if err := db.QueryRow(ctx, `SELECT user_id, group_id FROM directory_group_memberships`).Scan(&userID, &groupID); err != nil {
		t.Fatal(err)
	}
	if err := users.Delete(ctx, userID); err != nil {
		t.Fatal(err)
	}
	if _, err := users.Get(ctx, userID); !errors.Is(err, fault.ErrNotFound) {
		t.Fatalf("get deleted user: %v", err)
	}
	var memberships int
	if err := db.QueryRow(ctx, `SELECT count(*) FROM directory_group_memberships WHERE user_id = $1`, userID).Scan(&memberships); err != nil {
		t.Fatal(err)
	}
	if memberships != 0 {
		t.Fatalf("deleted user has %d memberships", memberships)
	}
	if err := store.ApplyEntraSnapshot(ctx, snapshot); err != nil {
		t.Fatal(err)
	}
	members, _, err := users.List(ctx, UserListParams{GroupID: groupID})
	if err != nil || len(members) != 1 || members[0].ID != userID {
		t.Fatalf("restored members = %+v, error = %v", members, err)
	}
}

func TestEntraSyncRemovesOnlyEntraMemberships(t *testing.T) {
	db, ctx := testdb.Open(t)
	store := NewStore(db)
	snapshot := graph.Snapshot{
		TenantID: testTenantID,
		Groups:   []graph.Group{{ExternalID: "team", DisplayName: "Team"}},
		Users: []graph.User{{
			ExternalID: "member", UserPrincipalName: "member@example.invalid", Enabled: true,
			GroupExternalIDs: []string{"team", "team"},
		}},
	}
	if err := store.ApplyEntraSnapshot(ctx, snapshot); err != nil {
		t.Fatal(err)
	}
	var localID int64
	if err := db.QueryRow(ctx, `WITH account AS (
    INSERT INTO users (email, name) VALUES ('local@example.invalid', 'Local') RETURNING id
)
INSERT INTO directory_group_memberships (user_id, group_id)
SELECT account.id, m.group_id FROM account CROSS JOIN directory_group_memberships m
RETURNING user_id`).Scan(&localID); err != nil {
		t.Fatal(err)
	}

	snapshot.Users[0].GroupExternalIDs = nil
	if err := store.ApplyEntraSnapshot(ctx, snapshot); err != nil {
		t.Fatal(err)
	}
	var members []int64
	if err := db.QueryRow(ctx, `SELECT array_agg(user_id) FROM directory_group_memberships`).Scan(&members); err != nil {
		t.Fatal(err)
	}
	if len(members) != 1 || members[0] != localID {
		t.Fatalf("remaining members = %v, want only local account %d", members, localID)
	}
}

func TestApplyEntraSnapshotReconcilesUsersAndGroups(t *testing.T) {
	database, ctx := testdb.Open(t)
	store := NewStore(database)

	first := graph.Snapshot{
		TenantID: testTenantID,

		Groups: []graph.Group{
			{ExternalID: "g-eng", DisplayName: "Engineering"},
			{ExternalID: "g-ops", DisplayName: "Operations"},
		},
		Users: []graph.User{
			{
				ExternalID:        "u-alice",
				UserPrincipalName: "alice@example.invalid",
				DisplayName:       "Alice",
				Department:        "Engineering",
				Enabled:           true,
				GroupExternalIDs:  []string{"g-eng", "g-ops"},
			},
			{
				ExternalID:        "u-bob",
				UserPrincipalName: "bob@example.invalid",
				DisplayName:       "Bob",
				Department:        "Operations",
				Enabled:           true,
				GroupExternalIDs:  []string{"g-ops"},
			},
		},
	}
	if err := store.ApplyEntraSnapshot(ctx, first); err != nil {
		t.Fatalf("apply first snapshot: %v", err)
	}

	before := membershipVersion(t, store, "u-alice", "g-ops")
	second := graph.Snapshot{
		TenantID: testTenantID,

		Groups: []graph.Group{{ExternalID: "g-ops", DisplayName: "Operations"}},
		Users: []graph.User{{
			ExternalID:        "u-alice",
			UserPrincipalName: "alice@example.invalid",
			DisplayName:       "Alice Updated",
			Department:        "Operations",
			Enabled:           true,
			GroupExternalIDs:  []string{"g-ops"},
		}},
	}
	if err := store.ApplyEntraSnapshot(ctx, second); err != nil {
		t.Fatalf("apply second snapshot: %v", err)
	}

	if before != membershipVersion(t, store, "u-alice", "g-ops") {
		t.Fatal("unchanged group membership was rewritten")
	}

	var name, department string
	if err := database.QueryRow(ctx, `
SELECT name, COALESCE(department, '') FROM users
WHERE source = 'entra' AND external_id = 'u-alice'`).Scan(&name, &department); err != nil {
		t.Fatalf("load Alice: %v", err)
	}
	if name != "Alice Updated" || department != "Operations" {
		t.Fatalf("Alice name/department = %q/%q, want updated Operations", name, department)
	}
	var bobDeletedAt *time.Time
	if err := database.QueryRow(ctx, `
SELECT deleted_at FROM users
WHERE source = 'entra' AND external_id = 'u-bob'`).Scan(&bobDeletedAt); err != nil {
		t.Fatalf("load Bob: %v", err)
	}
	if bobDeletedAt == nil {
		t.Fatal("Bob remains active after leaving the snapshot")
	}
	var bobMemberships int
	if err := database.QueryRow(ctx, `
SELECT count(*)
FROM directory_group_memberships membership
JOIN users ON users.id = membership.user_id
WHERE users.source = 'entra' AND users.external_id = 'u-bob'`).Scan(&bobMemberships); err != nil {
		t.Fatalf("count Bob memberships: %v", err)
	}
	if bobMemberships != 0 {
		t.Fatalf("Bob membership count = %d, want 0", bobMemberships)
	}
}

func membershipVersion(t *testing.T, store *Store, userExternalID, groupExternalID string) string {
	t.Helper()
	var version string
	if err := store.pool.QueryRow(t.Context(), `
SELECT m.xmin::text
FROM directory_group_memberships m
JOIN users u ON u.id = m.user_id
JOIN directory_groups g ON g.id = m.group_id
WHERE u.external_id = $1 AND g.external_id = $2`, userExternalID, groupExternalID).Scan(&version); err != nil {
		t.Fatal(err)
	}
	return version
}

func TestApplyEntraSnapshotKeepsReplacedEntraObjectsDistinct(t *testing.T) {
	database, ctx := testdb.Open(t)
	store := NewStore(database)
	service := NewUserService(store)
	authnStore := NewAuthnStore(store)
	var adminID int64
	if err := database.QueryRow(ctx, `SELECT id FROM authz_roles WHERE key = 'admin'`).Scan(&adminID); err != nil {
		t.Fatalf("get admin role: %v", err)
	}

	user := graph.User{
		ExternalID:        testMemberID,
		UserPrincipalName: "recreated@example.invalid",
		Mail:              "recreated@example.invalid",
		DisplayName:       "Recreated User",
		Enabled:           true,
	}
	if err := store.ApplyEntraSnapshot(ctx, graph.Snapshot{TenantID: testTenantID, Users: []graph.User{user}}); err != nil {
		t.Fatalf("apply original user snapshot: %v", err)
	}
	old, err := service.SetRolesByEmail(ctx, user.Mail, []int64{adminID})
	if err != nil {
		t.Fatalf("grant original user role: %v", err)
	}

	user.ExternalID = otherMemberID
	if err := store.ApplyEntraSnapshot(ctx, graph.Snapshot{TenantID: testTenantID, Users: []graph.User{user}}); err != nil {
		t.Fatalf("apply replacement user snapshot: %v", err)
	}

	var oldDeletedAt *time.Time
	if err := database.QueryRow(ctx, `SELECT deleted_at FROM users WHERE id = $1`, old.ID).Scan(&oldDeletedAt); err != nil {
		t.Fatalf("load original user: %v", err)
	}
	if oldDeletedAt == nil {
		t.Fatal("original user remains active after its object left the snapshot")
	}
	var newUserID int64
	if err := database.QueryRow(ctx, `
SELECT id FROM users
WHERE source = 'entra' AND external_id = $1`, otherMemberID).Scan(&newUserID); err != nil {
		t.Fatalf("load replacement user: %v", err)
	}
	if newUserID == old.ID {
		t.Fatalf("replacement user reused original user ID %d", old.ID)
	}
	replacement, err := service.Get(ctx, newUserID)
	if err != nil {
		t.Fatalf("load replacement user: %v", err)
	}
	if len(replacement.EffectiveRoles) != 0 {
		t.Fatalf("replacement effective roles = %+v, want none", replacement.EffectiveRoles)
	}
	if principal, err := authnStore.GetSSOPrincipal(ctx, entraIdentity(otherMemberID, user.Mail)); err != nil || principal.ID != newUserID {
		t.Fatalf("replacement authentication principal = %+v, error = %v", principal, err)
	}
}

func TestEntraSnapshotPreservesMigratedAppIdentities(t *testing.T) {
	database, ctx := testdb.Open(t)
	store := NewStore(database)
	const userAppID = "10000000-0000-4000-8000-000000000001"
	const groupAppID = "20000000-0000-4000-8000-000000000001"
	var userID, groupID int64
	if err := database.QueryRow(ctx, `
INSERT INTO users (app_id, email, name, source, external_id)
VALUES ($1, 'before@example.invalid', 'Before', 'entra', $2)
RETURNING id`, userAppID, userAppID).Scan(&userID); err != nil {
		t.Fatalf("seed migrated user: %v", err)
	}
	if err := database.QueryRow(ctx, `
INSERT INTO directory_groups (app_id, source, external_id, display_name)
VALUES ($1, 'entra', $2, 'Before')
RETURNING id`, groupAppID, groupAppID).Scan(&groupID); err != nil {
		t.Fatalf("seed migrated group: %v", err)
	}
	if _, err := database.Exec(ctx, `
INSERT INTO authz_user_roles (user_id, role_id)
SELECT $1, id FROM authz_roles WHERE key = 'admin'`, userID); err != nil {
		t.Fatalf("seed retained role: %v", err)
	}
	// Formerly local directory rows retain provider provenance after migration.
	if err := store.ApplyEntraSnapshot(ctx, graph.Snapshot{
		TenantID: testTenantID,
		Groups:   []graph.Group{{ExternalID: groupAppID, DisplayName: "Before"}},
	}); err != nil {
		t.Fatalf("apply snapshot while provider user is absent: %v", err)
	}
	if err := store.ApplyEntraSnapshot(ctx, graph.Snapshot{
		TenantID: testTenantID,
		Groups:   []graph.Group{{ExternalID: groupAppID, DisplayName: "Updated Group"}},
		Users: []graph.User{{
			ExternalID: userAppID, UserPrincipalName: "after@example.invalid", DisplayName: "Updated User",
			Enabled: true, GroupExternalIDs: []string{groupAppID},
		}},
	}); err != nil {
		t.Fatalf("apply first provider snapshot after migration: %v", err)
	}
	var gotID int64
	var gotAppID, gotName string
	if err := database.QueryRow(ctx, `
SELECT id, app_id::text, name FROM users WHERE external_id = $1`, userAppID).
		Scan(&gotID, &gotAppID, &gotName); err != nil {
		t.Fatalf("load reconciled user: %v", err)
	}
	if gotID != userID || gotAppID != userAppID || gotName != "Updated User" {
		t.Fatalf("reconciled user = %d, %q, %q", gotID, gotAppID, gotName)
	}
	returned, err := NewUserService(store).Get(ctx, userID)
	if err != nil || returned.DeletedAt != nil || len(returned.EffectiveRoles) != 1 || returned.EffectiveRoles[0].Key != "admin" {
		t.Fatalf("returned provider user lost access or remained deleted: user=%+v, error=%v", returned, err)
	}
	if err := database.QueryRow(ctx, `
SELECT id, app_id::text, display_name FROM directory_groups WHERE external_id = $1`, groupAppID).
		Scan(&gotID, &gotAppID, &gotName); err != nil {
		t.Fatalf("load reconciled group: %v", err)
	}
	if gotID != groupID || gotAppID != groupAppID || gotName != "Updated Group" {
		t.Fatalf("reconciled group = %d, %q, %q", gotID, gotAppID, gotName)
	}
}

func TestSetRolesByEmailDistinguishesCaseDistinctIdentities(t *testing.T) {
	database, ctx := testdb.Open(t)
	store := NewStore(database)
	service := NewUserService(store)
	var adminID int64
	if err := database.QueryRow(ctx, `SELECT id FROM authz_roles WHERE key = 'admin'`).Scan(&adminID); err != nil {
		t.Fatal(err)
	}
	if err := store.ApplyEntraSnapshot(ctx, graph.Snapshot{TenantID: testTenantID, Users: []graph.User{
		{ExternalID: "upper", UserPrincipalName: "User@example.invalid", DisplayName: "Upper", Enabled: true},
		{ExternalID: "lower", UserPrincipalName: "user@example.invalid", DisplayName: "Lower", Enabled: true},
	}}); err != nil {
		t.Fatalf("apply case-distinct identities: %v", err)
	}
	granted, err := service.SetRolesByEmail(ctx, "user@example.invalid", []int64{adminID})
	if err != nil {
		t.Fatalf("assign role: %v", err)
	}
	if granted.ExternalID != "lower" || len(granted.Roles) != 1 || granted.Roles[0].ID != adminID {
		t.Fatalf("role assignment = %q, %+v", granted.ExternalID, granted.Roles)
	}
	var otherRoleCount int
	if err := database.QueryRow(ctx, `
SELECT count(*) FROM authz_user_roles roles
JOIN users ON users.id = roles.user_id WHERE users.external_id = 'upper'`).Scan(&otherRoleCount); err != nil {
		t.Fatal(err)
	}
	if otherRoleCount != 0 {
		t.Fatalf("case-distinct identity received %d roles", otherRoleCount)
	}
	cleared, err := service.SetRolesByEmail(ctx, granted.Email, nil)
	if err != nil || len(cleared.Roles) != 0 {
		t.Fatalf("user after clearing roles = %+v, error = %v", cleared, err)
	}
}
