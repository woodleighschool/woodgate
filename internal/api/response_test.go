package api

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strings"
	"testing"

	"github.com/danielgtaylor/huma/v2"
	"github.com/danielgtaylor/huma/v2/humatest"
	"github.com/jackc/pgerrcode"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/woodleighschool/goodies/listing"
	"github.com/woodleighschool/woodgate/internal/fault"
	"github.com/woodleighschool/woodgate/internal/postgres"
)

func TestResourceMutationErrorMapping(t *testing.T) {
	tests := []struct {
		name       string
		err        error
		wantStatus int
	}{
		{name: "not found", err: fault.ErrNotFound, wantStatus: 404},
		{name: "already exists", err: fault.ErrAlreadyExists, wantStatus: 409},
		{name: "validation", err: fault.ErrInvalidInput, wantStatus: 400},
		{name: "sort", err: fmt.Errorf("%w: unknown sort key", listing.ErrInvalidInput), wantStatus: 400},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			mapped := ResourceMutationError("resource", tt.err)
			status, ok := errors.AsType[huma.StatusError](mapped)
			if !ok {
				t.Fatalf("not a huma.StatusError: %v", mapped)
			}
			if status.GetStatus() != tt.wantStatus {
				t.Fatalf("status = %d, want %d", status.GetStatus(), tt.wantStatus)
			}
		})
	}
}

func TestResourceMutationErrorOmitsNotFoundDetail(t *testing.T) {
	t.Parallel()

	mapped := ResourceMutationError("resource", fault.ErrNotFound)
	model, ok := errors.AsType[*huma.ErrorModel](mapped)
	if !ok {
		t.Fatalf("error type = %T, want *huma.ErrorModel", mapped)
	}
	if model.Detail != "" {
		t.Fatalf("detail = %q, want empty", model.Detail)
	}
}

func TestResourceErrorsKeepDiagnosticsOutOfResponses(t *testing.T) {
	violation := &pgconn.PgError{Code: pgerrcode.CheckViolation, Message: "private constraint"}
	for _, tc := range []struct {
		name   string
		err    error
		status int
		detail string
	}{
		{"unexpected failure", errors.New("private database error"), http.StatusInternalServerError, ""},
		{"constraint", postgres.MutationError(violation), http.StatusBadRequest, "invalid input"},
		{"validation", fmt.Errorf("%w: invalid name", fault.ErrInvalidInput), http.StatusBadRequest, "invalid name"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var logs bytes.Buffer
			logger := slog.New(slog.NewJSONHandler(&logs, nil))
			_, api := humatest.New(t, humaConfig("test"))
			huma.Get(api, "/users", func(ctx context.Context, _ *struct{}) (*struct{}, error) {
				return nil, ResourceError(ctx, logger, "list-users", "user", tc.err, "user_id", 7)
			})
			res := api.Get("/users")
			if res.Code != tc.status || strings.Contains(res.Body.String(), "private") {
				t.Fatalf("response = %d %s", res.Code, res.Body)
			}
			if tc.status == http.StatusInternalServerError {
				for _, want := range []string{`"operation":"list-users"`, `"user_id":7`, `"err":"private database error"`} {
					if !strings.Contains(logs.String(), want) {
						t.Errorf("log %q does not contain %s", logs.String(), want)
					}
				}
			} else if logs.Len() != 0 {
				t.Errorf("client error logged: %s", logs.String())
			}
			if tc.detail != "" && !strings.Contains(res.Body.String(), tc.detail) {
				t.Errorf("missing validation detail in %s", res.Body)
			}
		})
	}
}

func TestHandlerErrorDistinguishesClientCancellation(t *testing.T) {
	canceled, cancel := context.WithCancel(t.Context())
	cancel()
	for _, tc := range []struct {
		name  string
		ctx   context.Context
		err   error
		level string
	}{
		{"disconnected", canceled, fmt.Errorf("load: %w", context.Canceled), "DEBUG"},
		{"dependent operation canceled", t.Context(), context.Canceled, "ERROR"},
		{"storage failure during disconnect", canceled, errors.New("storage offline"), "ERROR"},
		{"deadline", canceled, context.DeadlineExceeded, "ERROR"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var logs bytes.Buffer
			logger := slog.New(slog.NewJSONHandler(&logs, &slog.HandlerOptions{Level: slog.LevelDebug}))
			got := HandlerError(tc.ctx, logger, "list-users", tc.err)
			if !errors.Is(got, tc.err) || !strings.Contains(logs.String(), `"level":"`+tc.level+`"`) {
				t.Fatalf("handler returned %v and logged %s", got, logs.String())
			}
		})
	}
}
