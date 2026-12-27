package api

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"testing"

	"github.com/danielgtaylor/huma/v2"
	"github.com/woodleighschool/goodies/listing"
	"github.com/woodleighschool/woodgate/internal/fault"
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

func TestHandlerErrorLogsInternalErrors(t *testing.T) {
	var buf bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&buf, nil))
	err := errors.New("database unavailable")

	got := HandlerError(context.Background(), logger, "list-users", err, "user_id", int64(7))
	if !errors.Is(got, err) {
		t.Fatalf("HandlerError returned %v, want original error", got)
	}

	line := buf.String()
	for _, want := range []string{
		`"msg":"api handler failed"`,
		`"operation":"list-users"`,
		`"status":500`,
		`"user_id":7`,
		`"err":"database unavailable"`,
	} {
		if !strings.Contains(line, want) {
			t.Fatalf("log line %q does not contain %s", line, want)
		}
	}
}

func TestHandlerErrorDoesNotLogClientErrors(t *testing.T) {
	var buf bytes.Buffer
	logger := slog.New(slog.NewJSONHandler(&buf, nil))

	err := huma.Error404NotFound("missing")
	if got := HandlerError(context.Background(), logger, "get-user", err); !errors.Is(got, err) {
		t.Fatalf("HandlerError returned %v, want original error", got)
	}
	if buf.Len() != 0 {
		t.Fatalf("client error logged: %s", buf.String())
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
