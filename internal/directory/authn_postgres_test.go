//go:build postgres

package directory

import (
	"context"
	"errors"
	"testing"
	"time"
	"uuid"

	"github.com/alexedwards/scs/v2"
	"github.com/alexedwards/scs/v2/memstore"
	"github.com/woodleighschool/goodies/auth/v3/authn"
	"github.com/woodleighschool/goodies/auth/v3/oidc"
	graph "github.com/woodleighschool/goodies/entra"

	"github.com/woodleighschool/woodgate/internal/testutil/testdb"
)

func TestAuthenticatePasswordUsesPersistedCredentials(t *testing.T) {
	database, ctx := testdb.Open(t)
	store := NewStore(database)
	users := NewUserService(store)
	created, err := users.Create(ctx, UserCreate{Email: "admin@example.invalid", Name: "Persisted Admin", Password: "correct-password"})
	if err != nil {
		t.Fatalf("create user: %v", err)
	}

	sessions, requestCtx := loadAuthnStoreTestSession(t, ctx)
	service := newAuthnStoreTestService(t, store, sessions)
	if _, err := service.Login(requestCtx, authn.LoginParams{Email: created.Email, Password: "wrong-password"}); !errors.Is(err, authn.ErrInvalidCredentials) {
		t.Fatalf("wrong password error = %v, want authn.ErrInvalidCredentials", err)
	}

	principal, err := service.Login(requestCtx, authn.LoginParams{Email: created.Email, Password: "correct-password"})
	if err != nil {
		t.Fatalf("authenticate password: %v", err)
	}
	if principal.ID != created.ID {
		t.Fatalf("principal ID = %d, want %d", principal.ID, created.ID)
	}
}

func TestRotateAPIKeyReplacesAndRevokesBearerCredential(t *testing.T) {
	database, ctx := testdb.Open(t)
	store := NewStore(database)
	users := NewUserService(store)
	user, err := users.Create(ctx, UserCreate{Email: "api-user@example.invalid", Name: "API User", Password: "correct-password"})
	if err != nil {
		t.Fatalf("create user: %v", err)
	}
	service := newAuthnStoreTestService(t, store, newAuthnStoreTestSession())

	if err := service.RotateAPIKey(ctx, user.ID); err != nil {
		t.Fatalf("rotate first API key: %v", err)
	}
	first, err := users.GetAccount(ctx, user.ID)
	if err != nil || first.APIKey == "" || first.APIKeyCreatedAt == nil {
		t.Fatalf("first account = %+v, error = %v", first, err)
	}

	if err := service.RotateAPIKey(ctx, user.ID); err != nil {
		t.Fatalf("rotate second API key: %v", err)
	}
	second, err := users.GetAccount(ctx, user.ID)
	if err != nil || second.APIKey == "" || second.APIKey == first.APIKey {
		t.Fatalf("second account = %+v, first key = %q, error = %v", second, first.APIKey, err)
	}

	principal, err := service.Authenticate(ctx, "Bearer "+second.APIKey)
	if err != nil || principal.ID != user.ID {
		t.Fatalf("AuthenticateAPIKey() principal = %+v, error = %v", principal, err)
	}
	if _, err := service.Authenticate(ctx, "Bearer "+first.APIKey); !errors.Is(err, authn.ErrNotAuthenticated) {
		t.Fatalf("old API key error = %v, want authn.ErrNotAuthenticated", err)
	}

	if err := service.RevokeAPIKey(ctx, user.ID); err != nil {
		t.Fatalf("revoke API key: %v", err)
	}
	if _, err := service.Authenticate(ctx, "Bearer "+second.APIKey); !errors.Is(err, authn.ErrNotAuthenticated) {
		t.Fatalf("revoked API key error = %v, want authn.ErrNotAuthenticated", err)
	}
}

var testTenantID = uuid.MustParse("f150554e-e365-4cce-8810-710a9f83352e")

const (
	testMemberID  = "1039ea27-d42c-4745-b70b-224d3bfa73fc"
	otherMemberID = "cc319033-02e9-4739-9781-b08395e11498"
)

func entraIdentity(objectID, email string) oidc.Identity {
	return oidc.Identity{Email: email, Entra: &oidc.EntraIdentity{TenantID: testTenantID, ObjectID: uuid.MustParse(objectID)}}
}

func TestAuthenticationFollowsDirectoryAccountState(t *testing.T) {
	database, ctx := testdb.Open(t)
	store := NewStore(database)
	member := graph.User{
		ExternalID: testMemberID, UserPrincipalName: "user@example.invalid", DisplayName: "Directory User", Enabled: true, GroupExternalIDs: []string{"team"},
	}
	snapshot := graph.Snapshot{
		TenantID: testTenantID,
		Users:    []graph.User{member},
		Groups:   []graph.Group{{ExternalID: "team", DisplayName: "Team"}},
	}
	if err := store.ApplyEntraSnapshot(ctx, snapshot); err != nil {
		t.Fatal(err)
	}

	auth := NewAuthnStore(store)
	principal, err := auth.GetSSOPrincipal(ctx, entraIdentity(testMemberID, member.UserPrincipalName))
	if err != nil {
		t.Fatal(err)
	}
	const key = "synthetic-user-key"
	if err := auth.SetAPIKey(ctx, principal.ID, key); err != nil {
		t.Fatal(err)
	}
	snapshot.Users[0].Enabled = false
	if err := store.ApplyEntraSnapshot(ctx, snapshot); err != nil {
		t.Fatal(err)
	}

	var groupID int64
	if err := database.QueryRow(ctx, `SELECT id FROM directory_groups WHERE external_id = 'team'`).Scan(&groupID); err != nil {
		t.Fatal(err)
	}
	members, count, err := NewUserService(store).List(ctx, UserListParams{GroupID: groupID})
	if err != nil || count != 1 || len(members) != 1 || members[0].ID != principal.ID || members[0].Enabled {
		t.Fatalf("disabled group member = %+v, count %d, error %v", members, count, err)
	}
	if _, err := auth.GetSSOPrincipal(ctx, entraIdentity(testMemberID, member.UserPrincipalName)); !errors.Is(err, authn.ErrPrincipalNotFound) {
		t.Fatalf("disabled SSO = %v", err)
	}
	if _, err := auth.GetPrincipal(ctx, principal.ID); !errors.Is(err, authn.ErrPrincipalNotFound) {
		t.Fatalf("disabled session = %v", err)
	}
	if _, err := auth.GetPrincipalByAPIKey(ctx, key); !errors.Is(err, authn.ErrPrincipalNotFound) {
		t.Fatalf("disabled API key = %v", err)
	}
}

func TestSSORejectsLocalOnlyPrincipal(t *testing.T) {
	database, ctx := testdb.Open(t)
	store := NewStore(database)
	if err := store.ApplyEntraSnapshot(ctx, graph.Snapshot{TenantID: testTenantID}); err != nil {
		t.Fatal(err)
	}
	if _, err := NewUserService(store).Create(ctx, UserCreate{Email: "local@example.invalid", Password: "correct-password"}); err != nil {
		t.Fatalf("create local user: %v", err)
	}

	if _, err := NewAuthnStore(store).GetSSOPrincipal(ctx, entraIdentity(testMemberID, "local@example.invalid")); !errors.Is(err, authn.ErrPrincipalNotFound) {
		t.Fatalf("local-only SSO error = %v, want authn.ErrPrincipalNotFound", err)
	}
}

func TestAuthnStoreMapsMissingIdentities(t *testing.T) {
	database, ctx := testdb.Open(t)
	directory := NewStore(database)
	store := NewAuthnStore(directory)
	if err := directory.ApplyEntraSnapshot(ctx, graph.Snapshot{TenantID: testTenantID}); err != nil {
		t.Fatal(err)
	}
	const missingID int64 = 9223372036854775807
	checks := map[string]func() error{
		"session":  func() error { _, err := store.GetPrincipal(ctx, missingID); return err },
		"password": func() error { _, err := store.GetPasswordIdentityByEmail(ctx, "missing@example.invalid"); return err },
		"sso": func() error {
			_, err := store.GetSSOPrincipal(ctx, entraIdentity(testMemberID, "missing@example.invalid"))
			return err
		},
		"api key": func() error { _, err := store.GetPrincipalByAPIKey(ctx, "missing-key"); return err },
		"rotate":  func() error { return store.SetAPIKey(ctx, missingID, "synthetic-key") },
		"revoke":  func() error { return store.ClearAPIKey(ctx, missingID) },
	}
	for name, check := range checks {
		t.Run(name, func(t *testing.T) {
			if err := check(); !errors.Is(err, authn.ErrPrincipalNotFound) {
				t.Fatalf("error = %v", err)
			}
		})
	}
}

func newAuthnStoreTestService(t *testing.T, store *Store, sessions *scs.SessionManager) *authn.Service {
	t.Helper()
	service, err := authn.New(t.Context(), NewAuthnStore(store), sessions, authn.Config{})
	if err != nil {
		t.Fatalf("create authn service: %v", err)
	}
	return service
}

func loadAuthnStoreTestSession(t *testing.T, ctx context.Context) (*scs.SessionManager, context.Context) {
	t.Helper()
	sessions := newAuthnStoreTestSession()
	loaded, err := sessions.Load(ctx, "")
	if err != nil {
		t.Fatal(err)
	}
	return sessions, loaded
}

func newAuthnStoreTestSession() *scs.SessionManager {
	return &scs.SessionManager{
		Store: memstore.NewWithCleanupInterval(0), Codec: scs.GobCodec{}, Lifetime: time.Hour,
		Cookie: scs.SessionCookie{Name: "session", Path: "/", HttpOnly: true},
	}
}
