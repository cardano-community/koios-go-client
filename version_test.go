// SPDX-License-Identifier: Apache-2.0
//
// Copyright © 2022 The Cardano Community Authors

package koios_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"regexp"
	"strconv"
	"testing"

	"github.com/cardano-community/koios-go-client/v5"
	"github.com/happy-sdk/happy/pkg/devel/testutils"
)

func TestVersionAndUserAgent(t *testing.T) {
	if !testutils.NotEqual(t, "", koios.Version(), "koios.Version() is empty") {
		t.FailNow()
	}

	var ua string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ua = r.Header.Get("User-Agent")
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`[]`))
	}))
	t.Cleanup(srv.Close)
	u, _ := url.Parse(srv.URL)
	port, _ := strconv.ParseUint(u.Port(), 10, 16)
	c, err := koios.New(koios.Scheme("http"), koios.Host(u.Hostname()), koios.Port(uint16(port)), koios.RateLimit(1000))
	mockNoErr(t, err)
	_, _ = c.GetTip(context.Background(), nil)

	re := regexp.MustCompile(`^go-koios/` + regexp.QuoteMeta(koios.Version()) + ` \(.+\) .+ https://github\.com/cardano-community/koios-go-client$`)
	testutils.True(t, re.MatchString(ua), "User-Agent = %q, does not match %s", ua, re)
}
