package makereport

import (
	"errors"
	"log/slog"
	"net/http"
	"strconv"

	"github.com/kodingadventure/makereport/internal/pdf"
)

// ErrNotFound is the error a Storage returns from Get, GetBySlug, Update and
// Delete when no template has the given id or slug, and the error an
// AssetStorage returns from Delete when no asset has the given id. Wrap it
// with %w to add detail; the API answers 404 for it and 500 for any other
// error from those methods.
var ErrNotFound = errors.New("not found")

// ErrSlugInUse is the error a Storage returns from Create or Update when the
// template's non-empty slug already belongs to another template. Wrap it with
// %w to add detail; the API answers 409 for it. The API checks slugs before
// writing, but only the storage can close the race between that check and the
// write, so a Storage with a unique slug index should return it.
var ErrSlugInUse = errors.New("slug already in use")

// publicError is the error type behind PublicError.
type publicError struct {
	err error
}

func (e *publicError) Error() string { return e.err.Error() }

func (e *publicError) Unwrap() error { return e.err }

// PublicError marks err as safe to show to API callers: its message is sent
// to the browser as-is. Errors not wrapped this way are logged (see
// Engine.SetLogger) and answered with a generic message. Use it in a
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

// codedError carries a stable machine-readable code (and string params) for
// the designer to translate. It never changes the error text.
type codedError struct {
	code   string
	params map[string]string
	err    error
}

func (e *codedError) Error() string { return e.err.Error() }

func (e *codedError) Unwrap() error { return e.err }

// withCode tags err with code. params are key/value pairs.
func withCode(code string, err error, params ...string) error {
	return &codedError{code: code, params: withCodeParams(params), err: err}
}

// publicCode returns the code of a PublicError's content. Errors a consumer
// marks public carry no code.
func publicCode(err error) (string, map[string]string) {
	var pe *publicError
	if !errors.As(err, &pe) {
		return "", nil
	}
	var ce *codedError
	if errors.As(pe.err, &ce) {
		return ce.code, ce.params
	}
	return "", nil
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
	return &templateError{error: PublicError(withCode("template-error", err, "detail", err.Error()))}
}

// IsTemplateError reports whether err is a broken-template error: a template
// that fails to parse or render. Its message is written for the template
// author, so a host may show it as-is. An error that a custom helper panics with
// also counts as one, with its own message; any other panic (a runtime error, a
// string) gets a general message and is logged.
func IsTemplateError(err error) bool {
	var te *templateError
	return errors.As(err, &te)
}

// renderErrorStatus maps a render error to its HTTP status: 400 for a broken
// template, 503 for an unusable PDF engine, 500 for anything else (PDF
// generator, storage).
func renderErrorStatus(err error) int {
	var ee *PDFEngineError
	switch {
	case IsTemplateError(err):
		return http.StatusBadRequest
	case errors.As(err, &ee):
		return http.StatusServiceUnavailable
	}
	return http.StatusInternalServerError
}

// engineErrorBody builds the response for a PDF engine error. The path and
// the engine output stay out of it; only the code and versions are sent.
func engineErrorBody(ee *PDFEngineError) map[string]interface{} {
	params := map[string]string{}
	if ee.Version != "" {
		params["version"] = ee.Version
	}
	if ee.Code == PDFEngineTooOld {
		params["minimum"] = pdf.MinFagusVersion
	}
	code := string(ee.Code)
	return errorBody("PDF engine unavailable: "+code, "pdf-engine-"+code, params)
}

// Errors makereport raises itself for bad input; all are public.
var (
	errRequestTooLarge = publicCoded("request-too-large", "request body too large")
	errSlugRequired    = publicCoded("slug-required", "slug is required")
	errInvalidBody     = publicCoded("invalid-body", "invalid request body")
	errSlugClientData  = publicCoded("slug-client-data-forbidden",
		"client data is not accepted for by-slug rendering")
	errAssetStorageMissing   = publicCoded("asset-storage-missing", "asset storage not configured")
	errFontStorageMissing    = publicCoded("font-storage-missing", "font storage not configured")
	errContentNotSupported   = publicCoded("content-not-supported", "asset storage does not support content serving")
	errFontRescanUnsupported = publicCoded("font-rescan-unsupported", "asset storage does not support font rescanning")
	errImgRescanUnsupported  = publicCoded("image-rescan-unsupported", "asset storage does not support image rescanning")
)

// publicCoded builds a public sentinel error carrying code.
func publicCoded(code, msg string) error {
	return PublicError(withCode(code, errors.New(msg)))
}

// SetLogger sets the logger that receives the details of errors withheld from
// API callers. A nil logger restores slog.Default().
func (e *Engine) SetLogger(l *slog.Logger) {
	if l == nil {
		l = slog.Default()
	}
	e.logger = l
}

// logRequestError records an error withheld from the caller.
func (e *Engine) logRequestError(r *http.Request, status int, err error) {
	e.logger.ErrorContext(r.Context(), "makereport: request failed",
		"method", r.Method, "path", r.URL.Path, "status", status, "err", err)
}

// codeJSON answers with {"error": msg, "code": code, "params": {...}}.
func (e *Engine) codeJSON(w http.ResponseWriter, status int, code, msg string, params ...string) {
	e.writeJSON(w, status, errorBody(msg, code, withCodeParams(params)))
}

func withCodeParams(params []string) map[string]string {
	var m map[string]string
	for i := 0; i+1 < len(params); i += 2 {
		if m == nil {
			m = map[string]string{}
		}
		m[params[i]] = params[i+1]
	}
	return m
}

func errorBody(msg, code string, params map[string]string) map[string]interface{} {
	body := map[string]interface{}{"error": msg}
	if code != "" {
		body["code"] = code
		if len(params) > 0 {
			body["params"] = params
		}
	}
	return body
}

// errorJSON answers with {"error": message, "code": code}. A PDF engine error
// is logged and answered with its own code (never its path). A PublicError's
// message is sent as-is (with its code, if it has one); any other error is
// logged and replaced by a generic message.
func (e *Engine) errorJSON(w http.ResponseWriter, r *http.Request, status int, err error) {
	var ee *PDFEngineError
	if errors.As(err, &ee) {
		e.logRequestError(r, status, err)
		e.writeJSON(w, status, engineErrorBody(ee))
		return
	}
	if msg, ok := publicMessage(err); ok {
		code, params := publicCode(err)
		e.writeJSON(w, status, errorBody(msg, code, params))
		return
	}
	e.logRequestError(r, status, err)
	e.writeJSON(w, status, genericBody(status))
}

// stageError is errorJSON for a named stage ("Connection failed"). A public
// cause is appended to the stage; otherwise only the stage is sent.
func (e *Engine) stageError(w http.ResponseWriter, r *http.Request, status int, stage string, err error) {
	code := "data-source-fetch-failed"
	if stage == "Connection failed" {
		code = "data-source-connection-failed"
	}
	if msg, ok := publicMessage(err); ok {
		e.writeJSON(w, status, errorBody(stage+": "+msg, code, map[string]string{"detail": msg}))
		return
	}
	e.logRequestError(r, status, err)
	e.writeJSON(w, status, errorBody(stage, code, nil))
}

func genericBody(status int) map[string]interface{} {
	if status >= http.StatusInternalServerError {
		return errorBody(genericMessage(status), "internal-error", nil)
	}
	return errorBody(genericMessage(status), "request-failed", map[string]string{"status": strconv.Itoa(status)})
}

func genericMessage(status int) string {
	if status >= http.StatusInternalServerError {
		return "internal error"
	}
	return http.StatusText(status)
}
