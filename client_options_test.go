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
