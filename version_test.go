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
)

func TestVersionAndUserAgent(t *testing.T) {
	if koios.Version() == "" {
		t.Fatal("koios.Version() is empty")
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
	if err != nil {
		t.Fatal(err)
	}
	_, _ = c.GetTip(context.Background(), nil)

	re := regexp.MustCompile(`^go-koios/` + regexp.QuoteMeta(koios.Version()) + ` \(.+\) .+ https://github\.com/cardano-community/koios-go-client$`)
	if !re.MatchString(ua) {
		t.Errorf("User-Agent = %q, does not match %s", ua, re)
	}
}
