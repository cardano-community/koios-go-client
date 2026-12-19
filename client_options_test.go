// SPDX-License-Identifier: Apache-2.0
//
// Copyright © 2022 The Cardano Community Authors

package koios

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"testing"
	"time"

	"github.com/happy-sdk/happy/pkg/devel/testutils"
)

func TestWithOptionsKeepsAuth(t *testing.T) {
	var got string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		got = r.Header.Get("Authorization")
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`[]`))
	}))
	t.Cleanup(srv.Close)
	u, _ := url.Parse(srv.URL)
	port, _ := strconv.ParseUint(u.Port(), 10, 16)

	c, err := New(Host(u.Hostname()), Port(uint16(port)), Scheme("http"))
	if !testutils.NoError(t, err) {
		t.FailNow()
	}
	if !testutils.NoError(t, c.SetAuth("eyJhbGciOiJIUzI1NiJ9.eyJ0aWVyIjoxLCJwcm9qSUQiOiJ4In0.c2ln")) {
		t.FailNow()
	}
	c2, err := c.WithOptions(EnableRequestsStats(true))
	if !testutils.NoError(t, err) {
		t.FailNow()
	}
	if !testutils.Assert(t, c2.auth != nil && c2.auth.ProjID == "x", "derived client lost auth: %+v", c2.auth) {
		t.FailNow()
	}
	testutils.True(t, c2.auth != c.auth, "auth pointer is shared with parent")
	_, err = c2.GetTip(context.Background(), nil)
	if !testutils.NoError(t, err) {
		t.FailNow()
	}
	testutils.NotEqual(t, "", c2.auth.token, "token is empty")
	testutils.Equal(t, "Bearer "+c2.auth.token, got, "Authorization")
}

func TestWithOptionsTimeoutDoesNotAffectParent(t *testing.T) {
	c, err := New(Timeout(7 * time.Second))
	if !testutils.NoError(t, err) {
		t.FailNow()
	}
	c2, err := c.WithOptions(Timeout(time.Second))
	if !testutils.NoError(t, err) {
		t.FailNow()
	}
	testutils.Equal(t, 7*time.Second, c.client.Timeout, "parent timeout")
	testutils.Equal(t, time.Second, c2.client.Timeout, "derived timeout")
}

func TestTimeoutOption(t *testing.T) {
	for _, d := range []time.Duration{0, -time.Second} {
		_, err := New(Timeout(d))
		testutils.Equal(t, ErrHTTPClientTimeoutSetting, err, "timeout %s", d)
	}
	c, err := New(Timeout(3 * time.Second))
	if !testutils.NoError(t, err) {
		t.FailNow()
	}
	testutils.Equal(t, 3*time.Second, c.client.Timeout)
}

func TestTimeoutDoesNotMutateUserClient(t *testing.T) {
	user := &http.Client{Timeout: 7 * time.Second}
	c, err := New(HTTPClient(user), Timeout(3*time.Second))
	if !testutils.NoError(t, err) {
		t.FailNow()
	}
	testutils.Equal(t, 3*time.Second, c.client.Timeout)
	testutils.Equal(t, 7*time.Second, user.Timeout)
	testutils.True(t, user.Transport == nil, "user transport must stay untouched")
}

func TestPortOption(t *testing.T) {
	cases := []struct {
		scheme string
		port   uint16
		want   string
	}{
		{"https", 443, "https://api.koios.rest/api/v1/"},
		{"https", 80, "https://api.koios.rest:80/api/v1/"},
		{"http", 80, "http://api.koios.rest/api/v1/"},
		{"http", 443, "http://api.koios.rest:443/api/v1/"},
		{"https", 1, "https://api.koios.rest:1/api/v1/"},
		{"https", 79, "https://api.koios.rest:79/api/v1/"},
		{"https", 65535, "https://api.koios.rest:65535/api/v1/"},
	}
	for _, tc := range cases {
		// Port after Scheme, Scheme after Port, and via WithOptions.
		orders := map[string][]Option{
			"scheme,port": {Scheme(tc.scheme), Port(tc.port)},
			"port,scheme": {Port(tc.port), Scheme(tc.scheme)},
		}
		for name, opts := range orders {
			c, err := New(opts...)
			if !testutils.NoError(t, err) {
				return
			}
			testutils.Equal(t, tc.want, c.BaseURL(), "New %s %s:%d", name, tc.scheme, tc.port)

			base, err := New(Port(8080))
			if !testutils.NoError(t, err) {
				return
			}
			c2, err := base.WithOptions(opts...)
			if !testutils.NoError(t, err) {
				return
			}
			testutils.Equal(t, tc.want, c2.BaseURL(), "WithOptions %s %s:%d", name, tc.scheme, tc.port)
		}
	}

	_, err := New(Port(0))
	testutils.Equal(t, ErrInvalidPort, err, "New port 0")
	base, err := New(Port(8080))
	if !testutils.NoError(t, err) {
		return
	}
	_, err = base.WithOptions(Port(0))
	testutils.Equal(t, ErrInvalidPort, err, "WithOptions port 0")
}
