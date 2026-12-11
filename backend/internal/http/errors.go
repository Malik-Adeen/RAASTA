package http

import (
	"errors"
	"log/slog"
	"net/http"

	"raasta/internal/admin"
	"raasta/internal/alerts"
	"raasta/internal/assignment"
	"raasta/internal/auth"
	"raasta/internal/notify"
	"raasta/internal/order"
	"raasta/internal/rider"
)

// mapError turns a service error into an HTTP status and a client-safe
// message. Unknown errors are logged and reported as a generic 500.
func mapError(err error) (int, string) {
	switch {
	case errors.Is(err, order.ErrRiderNotFound):
		return http.StatusBadRequest, "unknown rider"
	case errors.Is(err, order.ErrHubNotFound):
		return http.StatusBadRequest, "unknown hub"
	case errors.Is(err, order.ErrNotFound), errors.Is(err, rider.ErrNotFound),
		errors.Is(err, auth.ErrNotFound), errors.Is(err, alerts.ErrNotFound), errors.Is(err, notify.ErrNotFound):
		return http.StatusNotFound, "not found"
	case errors.Is(err, order.ErrValidation), errors.Is(err, rider.ErrValidation),
		errors.Is(err, auth.ErrValidation), errors.Is(err, order.ErrUnknownAction),
		errors.Is(err, order.ErrReasonRequired), errors.Is(err, order.ErrRiderRequired),
		errors.Is(err, assignment.ErrUnknownStrategy),
		errors.Is(err, admin.ErrInvalidDate), errors.Is(err, admin.ErrFutureDate):
		return http.StatusBadRequest, err.Error()
	case errors.Is(err, order.ErrIllegalTransition), errors.Is(err, order.ErrConflict),
		errors.Is(err, order.ErrDuplicate), errors.Is(err, assignment.ErrNoRider),
		errors.Is(err, auth.ErrEmailTaken), errors.Is(err, rider.ErrEmailTaken):
		return http.StatusConflict, err.Error()
	case errors.Is(err, order.ErrPhotoNotAllowed):
		return http.StatusConflict, err.Error()
	case errors.Is(err, order.ErrPhotoTooLarge), errors.Is(err, rider.ErrPhotoTooLarge):
		return http.StatusRequestEntityTooLarge, "photo too large (max 2 MiB)"
	case errors.Is(err, order.ErrPhotoType), errors.Is(err, rider.ErrPhotoType):
		return http.StatusUnsupportedMediaType, "photo must be a jpeg, png or webp image"
	case errors.Is(err, rider.ErrInvalidAreas):
		return http.StatusUnprocessableEntity, err.Error()
	case errors.Is(err, order.ErrInvalidOTP):
		return http.StatusUnprocessableEntity, "invalid delivery OTP"
	case errors.Is(err, auth.ErrInvalidCredentials):
		return http.StatusUnauthorized, "invalid email or password"
	case errors.Is(err, auth.ErrAccountDisabled):
		return http.StatusForbidden, "this account has been deactivated; ask an admin"
	case errors.Is(err, auth.ErrInvalidToken):
		return http.StatusUnauthorized, "invalid token"
	}
	slog.Error("request failed", "err", err)
	return http.StatusInternalServerError, "internal server error"
}

// writeErr writes the mapped status and message for err.
func writeErr(w http.ResponseWriter, err error) {
	code, msg := mapError(err)
	writeError(w, code, msg)
}
