package goweasy

import (
	"errors"
	"log/slog"
	"net/http"
)

// ErrNotFound is the error a Storage or AssetStorage returns from Delete when
// no item has the given id. Wrap it with %w to add detail; the API answers
// 404 for it and 500 for any other Delete error.
var ErrNotFound = errors.New("not found")

// publicError is the error type behind PublicError.
type publicError struct {
	err error
}

func (e *publicError) Error() string { return e.err.Error() }

func (e *publicError) Unwrap() error { return e.err }

// PublicError marks err as safe to show to API callers: its message is sent
// to the browser as-is. Errors not wrapped this way are logged (see
// Goweasy.SetLogger) and answered with a generic message. Use it in a
// DataSource, Storage or AssetStorage for messages a template author should
// see. PublicError(nil) returns nil.
//
// The message sent is the Error() text of the PublicError itself, not of any
// error that wraps it, so a non-public error wrapping a public one never
// leaks its own text. Put everything the caller may read inside the
// PublicError, and wrap it last.
func PublicError(err error) error {
	if err == nil {
		return nil
	}
	return &publicError{err: err}
}

// publicMessage returns the message of the first PublicError in err's chain.
func publicMessage(err error) (string, bool) {
	var pe *publicError
	if errors.As(err, &pe) {
		return pe.Error(), true
	}
	return "", false
}

// templateError marks a template that fails to parse or render: the author's
// fault, so the render handlers answer 400 instead of 500. It is also a
// PublicError, because the author needs the Handlebars message.
type templateError struct {
	error
}

func (e *templateError) Unwrap() error { return e.error }

// newTemplateError wraps err as a public template error.
func newTemplateError(err error) error {
	return &templateError{error: PublicError(err)}
}

// renderErrorStatus maps a render error to its HTTP status: 400 for a broken
// template, 500 for anything else (PDF generator, host helper failures).
func renderErrorStatus(err error) int {
	var te *templateError
	if errors.As(err, &te) {
		return http.StatusBadRequest
	}
	return http.StatusInternalServerError
}

// Errors goweasy raises itself for bad input; all are public.
var (
	errRequestTooLarge       = PublicError(errors.New("request body too large"))
	errSlugRequired          = PublicError(errors.New("slug is required"))
	errInvalidBody           = PublicError(errors.New("invalid request body"))
	errSlugClientData        = PublicError(errors.New("client data is not accepted for by-slug rendering"))
	errAssetStorageMissing   = PublicError(errors.New("asset storage not configured"))
	errFontStorageMissing    = PublicError(errors.New("font storage not configured"))
	errContentNotSupported   = PublicError(errors.New("asset storage does not support content serving"))
	errFontRescanUnsupported = PublicError(errors.New("asset storage does not support font rescanning"))
	errImgRescanUnsupported  = PublicError(errors.New("asset storage does not support image rescanning"))
)

// SetLogger sets the logger that receives the details of errors withheld from
// API callers. A nil logger restores slog.Default().
func (gw *Goweasy) SetLogger(l *slog.Logger) {
	if l == nil {
		l = slog.Default()
	}
	gw.logger = l
}

// logRequestError records an error withheld from the caller.
func (gw *Goweasy) logRequestError(r *http.Request, status int, err error) {
	gw.logger.ErrorContext(r.Context(), "goweasy: request failed",
		"method", r.Method, "path", r.URL.Path, "status", status, "err", err)
}

// errorJSON answers with {"error": message}. A PublicError's message is sent
// as-is; any other error is logged and replaced by a generic message.
func (gw *Goweasy) errorJSON(w http.ResponseWriter, r *http.Request, status int, err error) {
	if msg, ok := publicMessage(err); ok {
		gw.writeJSON(w, status, map[string]interface{}{"error": msg})
		return
	}
	gw.logRequestError(r, status, err)
	gw.writeJSON(w, status, map[string]interface{}{"error": genericMessage(status)})
}

// stageError is errorJSON for a named stage ("Connection failed"). A public
// cause is appended to the stage; otherwise only the stage is sent.
func (gw *Goweasy) stageError(w http.ResponseWriter, r *http.Request, status int, stage string, err error) {
	if msg, ok := publicMessage(err); ok {
		gw.writeJSON(w, status, map[string]interface{}{"error": stage + ": " + msg})
		return
	}
	gw.logRequestError(r, status, err)
	gw.writeJSON(w, status, map[string]interface{}{"error": stage})
}

func genericMessage(status int) string {
	if status >= http.StatusInternalServerError {
		return "internal error"
	}
	return http.StatusText(status)
}
