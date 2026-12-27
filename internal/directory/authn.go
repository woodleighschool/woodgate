package directory

import (
	"context"
	"errors"
	"github.com/woodleighschool/goodies/auth/v3/authn"
	"github.com/woodleighschool/goodies/auth/v3/oidc"
	"github.com/woodleighschool/woodgate/internal/fault"
	"github.com/woodleighschool/woodgate/internal/postgres"
)

// AuthnStore reads authentication identities without loading directory profiles or roles.
type AuthnStore struct{ store *Store }

// NewAuthnStore returns the authentication projection of directory persistence.
func NewAuthnStore(store *Store) *AuthnStore { return &AuthnStore{store: store} }

func (s *AuthnStore) GetPrincipal(ctx context.Context, id int64) (*authn.Principal, error) {
	principal, err := postgres.GetOne[authn.Principal](ctx, s.store.pool, `SELECT id,email,name FROM users WHERE id=$1 AND enabled AND deleted_at IS NULL`, id)
	if err != nil {
		return nil, authnStoreError(err)
	}
	return &principal, nil
}

func (s *AuthnStore) GetPrincipalByAPIKey(ctx context.Context, key string) (*authn.Principal, error) {
	principal, err := postgres.GetOne[authn.Principal](ctx, s.store.pool, `SELECT id,email,name FROM users WHERE api_key=$1 AND enabled AND deleted_at IS NULL`, key)
	if err != nil {
		return nil, authnStoreError(err)
	}
	return &principal, nil
}

func (s *AuthnStore) GetPasswordIdentityByEmail(ctx context.Context, email string) (*authn.PasswordIdentity, error) {
	identity, err := postgres.GetOne[authn.PasswordIdentity](ctx, s.store.pool, `SELECT id,email,name,password_hash FROM users WHERE email=$1 AND source='local' AND password_hash IS NOT NULL AND enabled AND deleted_at IS NULL`, email)
	if err != nil {
		return nil, authnStoreError(err)
	}
	return &identity, nil
}

var errEntraDirectoryUnavailable = errors.New("no directory snapshot for the configured Entra tenant")

func (s *AuthnStore) GetSSOPrincipal(ctx context.Context, identity oidc.Identity) (*authn.Principal, error) {
	if identity.Entra == nil {
		return nil, authn.ErrPrincipalNotFound
	}

	// A missing tenant is an operational error. A tenant with no matching
	// member is an ordinary sign-in denial.
	row, err := postgres.GetOne[struct {
		ID          *int64
		Email, Name *string
	}](ctx, s.store.pool, `
SELECT u.id, u.email, u.name
FROM entra_directory d
LEFT JOIN users u ON u.source = 'entra' AND u.external_id = $1 AND u.enabled AND u.deleted_at IS NULL
WHERE d.tenant_id = $2`, identity.Entra.ObjectID.String(), identity.Entra.TenantID.String())
	if errors.Is(err, fault.ErrNotFound) {
		return nil, errEntraDirectoryUnavailable
	}
	if err != nil {
		return nil, err
	}
	if row.ID == nil {
		return nil, authn.ErrPrincipalNotFound
	}
	return &authn.Principal{ID: *row.ID, Email: *row.Email, Name: *row.Name}, nil
}

func (s *AuthnStore) SetAPIKey(ctx context.Context, id int64, key string) error {
	tag, err := s.store.pool.Exec(ctx, `UPDATE users SET api_key=$2,api_key_created_at=now(),updated_at=now() WHERE id=$1 AND enabled AND deleted_at IS NULL`, id, key)
	if err != nil {
		return authnStoreError(postgres.MutationError(err))
	}
	if tag.RowsAffected() == 0 {
		return authn.ErrPrincipalNotFound
	}
	return nil
}

func (s *AuthnStore) ClearAPIKey(ctx context.Context, id int64) error {
	tag, err := s.store.pool.Exec(ctx, `UPDATE users SET api_key=NULL,api_key_created_at=NULL,updated_at=now() WHERE id=$1 AND enabled AND deleted_at IS NULL`, id)
	if err != nil {
		return authnStoreError(postgres.MutationError(err))
	}
	if tag.RowsAffected() == 0 {
		return authn.ErrPrincipalNotFound
	}
	return nil
}

func authnStoreError(err error) error {
	if errors.Is(err, fault.ErrNotFound) {
		return authn.ErrPrincipalNotFound
	}
	return err
}
