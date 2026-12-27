package api

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"strings"

	"github.com/danielgtaylor/huma/v2"
	"github.com/woodleighschool/goodies/bloby"
	"github.com/woodleighschool/goodies/listing"
	"github.com/woodleighschool/goodies/logging"
	"github.com/woodleighschool/woodgate/internal/fault"
)

// HandlerError logs server-side handler failures and preserves the HTTP error
// returned to Huma.
func HandlerError(ctx context.Context, logger *slog.Logger, operation string, err error, attrs ...any) error {
	if err == nil {
		return nil
	}

	status := http.StatusInternalServerError
	if statusErr, ok := errors.AsType[huma.StatusError](err); ok {
		status = statusErr.GetStatus()
	}
	if status >= http.StatusInternalServerError {
		logging.RequestError(ctx, logger, "api handler failed", err, append(attrs, "operation", operation, "status", status)...)
	}
	return err
}

// ResourceError maps a resource mutation error before applying the shared
// handler logging policy.
func ResourceError(
	ctx context.Context,
	logger *slog.Logger,
	operation string,
	resource string,
	err error,
	attrs ...any,
) error {
	return HandlerError(ctx, logger, operation, ResourceMutationError(resource, err), attrs...)
}

// ResourceMutationError translates store errors into Huma HTTP errors.
func ResourceMutationError(resource string, err error) error {
	switch {
	case errors.Is(err, fault.ErrNotFound):
		return huma.Error404NotFound("")
	case errors.Is(err, fault.ErrAlreadyExists):
		return huma.Error409Conflict(resource + " already exists")
	case errors.Is(err, fault.ErrConflict):
		return huma.Error409Conflict(
			strings.TrimPrefix(err.Error(), fault.ErrConflict.Error()+": "),
		)
	case errors.Is(err, listing.ErrInvalidInput):
		return huma.Error400BadRequest(
			strings.TrimPrefix(err.Error(), listing.ErrInvalidInput.Error()+": "),
		)
	case errors.Is(err, fault.ErrInvalidInput):
		return huma.Error400BadRequest(
			strings.TrimPrefix(err.Error(), fault.ErrInvalidInput.Error()+": "),
		)
	case errors.Is(err, bloby.ErrNotFound):
		return huma.Error404NotFound("")
	case errors.Is(err, bloby.ErrAlreadyExists):
		return huma.Error409Conflict(resource + " already exists")
	case errors.Is(err, bloby.ErrConflict):
		return huma.Error409Conflict(
			strings.TrimPrefix(err.Error(), bloby.ErrConflict.Error()+": "),
		)
	case errors.Is(err, bloby.ErrInvalidInput):
		return huma.Error400BadRequest(
			strings.TrimPrefix(err.Error(), bloby.ErrInvalidInput.Error()+": "),
		)
	default:
		return err
	}
}

// DeleteManyInput is the shared query contract for bulk deletion endpoints.
type DeleteManyInput struct {
	IDs []int64 `query:"ids" required:"true" minItems:"1"`
}
