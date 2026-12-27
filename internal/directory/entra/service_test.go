package entra_test

import (
	"context"
	"log/slog"
	"testing"

	graph "github.com/woodleighschool/goodies/entra"
	"github.com/woodleighschool/woodgate/internal/directory/entra"
)

func TestSyncReportsAppliedSnapshot(t *testing.T) {
	service := entra.NewService(
		discardingApplier{},
		staticFetcher{snapshot: graph.Snapshot{
			Users:  []graph.User{{ExternalID: "user-1"}},
			Groups: []graph.Group{{ExternalID: "group-1"}},
		}},
		slog.New(slog.DiscardHandler),
	)

	result, err := service.Sync(t.Context())
	if err != nil {
		t.Fatalf("Sync() error = %v", err)
	}
	if result.Users != 1 || result.Groups != 1 {
		t.Fatalf("Sync() result = %+v, want one user and one group", result)
	}
}

type discardingApplier struct{}

func (discardingApplier) ApplyEntraSnapshot(context.Context, graph.Snapshot) error {
	return nil
}

type staticFetcher struct {
	snapshot graph.Snapshot
}

func (f staticFetcher) Fetch(context.Context) (graph.Snapshot, error) {
	return f.snapshot, nil
}
