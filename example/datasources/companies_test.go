package datasources_test

import (
	"net/http"
	"strings"
	"testing"

	"github.com/kodingadventure/makereport/example/datasources"
)

func TestCompanyDetail_UnknownIDSaysWhichCompany(t *testing.T) {
	code, body := testFetch(t, datasources.CompanyDetail, `{"id":500}`)
	if code != http.StatusInternalServerError || !strings.Contains(body, "company 500 not found") {
		t.Errorf("got %d %s", code, body)
	}
}
