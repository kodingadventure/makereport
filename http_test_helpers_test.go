package makereport

import (
	"net/http"
	"net/http/httptest"
)

// testApp drives an Engine handler in-process, keeping the app.Test(req)
// call shape the tests used when the library was Fiber-only.
type testApp struct{ h http.Handler }

func newTestApp(engine *Engine) *testApp { return &testApp{h: engine.Handler()} }

// Test serves req through the handler and returns the recorded response.
func (a *testApp) Test(req *http.Request) (*http.Response, error) {
	rec := httptest.NewRecorder()
	a.h.ServeHTTP(rec, req)
	return rec.Result(), nil
}
