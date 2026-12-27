//go:build postgres

package main

import (
	"log/slog"
	"strings"
	"testing"
	"time"

	"github.com/woodleighschool/goodies/bloby"
	blobydb "github.com/woodleighschool/goodies/bloby/pgxstore"

	"github.com/woodleighschool/woodgate/internal/checkin"
	"github.com/woodleighschool/woodgate/internal/config"
	"github.com/woodleighschool/woodgate/internal/testutil/testdb"
)

func TestLocationGalleryCleanup(t *testing.T) {
	db, ctx := testdb.Open(t)
	cfg := storageConfig(config.Config{
		StorageKind: "file", StorageFileRoot: t.TempDir(), StorageTransferTTL: time.Minute,
		ServerURL: "https://storage.invalid", StorageCapabilityKey: strings.Repeat("42", 32),
	})
	registry := blobydb.New(db)
	objects, err := bloby.New(ctx, registry, cfg, slog.New(slog.DiscardHandler))
	if err != nil {
		t.Fatal(err)
	}
	image := func(prefix string) *int64 {
		t.Helper()
		object, err := objects.Write(ctx, prefix, "sample.jpg", "image/jpeg", []byte("synthetic image"))
		if err != nil {
			t.Fatal(err)
		}
		return &object.ID
	}
	store := checkin.NewStore(db, objects)
	if _, err := store.CreateLocation(ctx, checkin.LocationMutation{
		Name: "Studio", Enabled: true,
		BackgroundObjectID: image(checkin.BackgroundObjectPrefix), LogoObjectID: image(checkin.LogoObjectPrefix),
	}); err != nil {
		t.Fatal(err)
	}
	background := image(checkin.BackgroundObjectPrefix)
	logo := image(checkin.LogoObjectPrefix)
	if _, err := db.Exec(ctx, "UPDATE storage_objects SET available_at = now() - interval '2 days'"); err != nil {
		t.Fatal(err)
	}
	image(checkin.LogoObjectPrefix)
	abandoned, err := registry.ListUnreferenced(ctx, cfg.ReferencedPrefixes, time.Now().Add(-24*time.Hour), 10)
	if err != nil {
		t.Fatal(err)
	}
	if len(abandoned) != 2 || abandoned[0].ID != *background || abandoned[1].ID != *logo {
		t.Fatalf("cleanup selected %d images, want only the abandoned background and logo", len(abandoned))
	}
}
