package goweasy

import (
	"net/http"
	"net/http/httptest"
)

// testApp drives a Goweasy handler in-process, keeping the app.Test(req)
// call shape the tests used when the library was Fiber-only.
type testApp struct{ h http.Handler }

func newTestApp(gw *Goweasy) *testApp { return &testApp{h: gw.Handler()} }

// Test serves req through the handler and returns the recorded response.
func (a *testApp) Test(req *http.Request) (*http.Response, error) {
	rec := httptest.NewRecorder()
	a.h.ServeHTTP(rec, req)
	return rec.Result(), nil
}
