package makereport

import (
	"crypto/rand"
	"encoding/hex"
	"net/url"
	"strconv"
	"strings"
)

// assetStandIns keeps the server's file paths out of templates. A PDF pass
// gives {{asset}} a random stand-in for a file: URL and puts the URL back once
// every template has run. A helper that upper-cases, cuts or splits the value
// therefore only reshapes the stand-in, and cannot print a path in a form that
// the PDF generator no longer recognises and hides.
type assetStandIns struct {
	prefix string
	byURL  map[string]string
}

func newAssetStandIns() *assetStandIns {
	var nonce [8]byte
	_, _ = rand.Read(nonce[:]) // crypto/rand.Read never fails
	return &assetStandIns{
		prefix: "makereport-asset-" + hex.EncodeToString(nonce[:]) + "-",
		byURL:  map[string]string{},
	}
}

// hide returns the stand-in for a file: URL, the same one for the same URL.
// Any other address is returned as it is.
func (a *assetStandIns) hide(address string) string {
	u, err := url.Parse(address)
	if err != nil || !strings.EqualFold(u.Scheme, "file") {
		return address
	}
	standIn, ok := a.byURL[address]
	if !ok {
		// The closing "-end" keeps stand-in 1 from matching inside stand-in 10.
		standIn = a.prefix + strconv.Itoa(len(a.byURL)) + "-end"
		a.byURL[address] = standIn
	}
	return standIn
}

// restore puts the URLs back where doc still has their stand-ins.
func (a *assetStandIns) restore(doc string) string {
	pairs := make([]string, 0, 2*len(a.byURL))
	for address, standIn := range a.byURL {
		pairs = append(pairs, standIn, address)
	}
	return strings.NewReplacer(pairs...).Replace(doc)
}
