package makereport

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strconv"
)

// writeJSON marshals v first and only then writes the response, so a value
// that cannot be encoded (NaN in sample data, say) still gets a clean 500
// before any header is sent. json.Encoder is avoided on purpose: it appends a
// newline that the API has never sent.
func (e *Engine) writeJSON(w http.ResponseWriter, status int, v interface{}) {
	raw, err := json.Marshal(v)
	if err != nil {
		e.logger.Error("makereport: encode response", "err", err)
		raw = []byte(`{"error":"internal error","code":"internal-error"}`)
		status = http.StatusInternalServerError
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.WriteHeader(status)
	_, _ = w.Write(raw)
}

// readJSON reads the whole request body into out. Data after the JSON value
// is rejected. A body over the size limit yields errRequestTooLarge.
func readJSON(r *http.Request, out interface{}) error {
	raw, err := io.ReadAll(r.Body)
	if err != nil {
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) {
			return errRequestTooLarge
		}
		return err
	}
	return json.Unmarshal(raw, out)
}

// readOptionalJSON is readJSON, except that an empty (or whitespace-only) body
// leaves out untouched instead of failing.
func readOptionalJSON(r *http.Request, out interface{}) error {
	raw, err := io.ReadAll(r.Body)
	if err != nil {
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) {
			return errRequestTooLarge
		}
		return err
	}
	if len(bytes.TrimSpace(raw)) == 0 {
		return nil
	}
	return json.Unmarshal(raw, out)
}

// bindJSON decodes the JSON request body into out. On failure it answers 413
// for an oversized body and 400 otherwise, and reports false.
func (e *Engine) bindJSON(w http.ResponseWriter, r *http.Request, out interface{}) bool {
	err := readJSON(r, out)
	if err == nil {
		return true
	}
	if errors.Is(err, errRequestTooLarge) {
		e.errorJSON(w, r, http.StatusRequestEntityTooLarge, err)
	} else {
		e.codeJSON(w, http.StatusBadRequest, "invalid-body", "Invalid request body")
	}
	return false
}

// queryInt returns the integer query parameter key, or def when it is absent
// or not a number. Negative values pass through.
func queryInt(r *http.Request, key string, def int) int {
	n, err := strconv.Atoi(r.URL.Query().Get(key))
	if err != nil {
		return def
	}
	return n
}

// Page size of the list routes.
const (
	defaultListLimit = 50
	maxListLimit     = 100
)

// pageParams reads skip and limit for the list routes. A negative skip becomes
// 0, a limit below 1 the default and one above the maximum the maximum.
func pageParams(r *http.Request) (skip, limit int) {
	skip = max(queryInt(r, "skip", 0), 0)
	limit = queryInt(r, "limit", defaultListLimit)
	if limit < 1 {
		limit = defaultListLimit
	}
	return skip, min(limit, maxListLimit)
}

func writeNoContent(w http.ResponseWriter) {
	w.WriteHeader(http.StatusNoContent)
}

func writeBytes(w http.ResponseWriter, contentType string, data []byte) {
	w.Header().Set("Content-Type", contentType)
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(data)
}
