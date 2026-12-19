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
	if err != nil {
		t.Fatal(err)
	}
	if err := c.SetAuth("eyJhbGciOiJIUzI1NiJ9.eyJ0aWVyIjoxLCJwcm9qSUQiOiJ4In0.c2ln"); err != nil {
		t.Fatal(err)
	}
	c2, err := c.WithOptions(EnableRequestsStats(true))
	if err != nil {
		t.Fatal(err)
	}
	if c2.auth == nil || c2.auth.ProjID != "x" {
		t.Fatalf("derived client lost auth: %+v", c2.auth)
	}
	if c2.auth == c.auth {
		t.Fatal("auth pointer is shared with parent")
	}
	if _, err := c2.GetTip(context.Background(), nil); err != nil {
		t.Fatal(err)
	}
	if want := "Bearer " + c2.auth.token; got != want || c2.auth.token == "" {
		t.Fatalf("Authorization = %q, want %q", got, want)
	}
}

func TestWithOptionsTimeoutDoesNotAffectParent(t *testing.T) {
	c, err := New(Timeout(7 * time.Second))
	if err != nil {
		t.Fatal(err)
	}
	c2, err := c.WithOptions(Timeout(time.Second))
	if err != nil {
		t.Fatal(err)
	}
	if c.client.Timeout != 7*time.Second {
		t.Fatalf("parent timeout changed to %v", c.client.Timeout)
	}
	if c2.client.Timeout != time.Second {
		t.Fatalf("derived timeout = %v", c2.client.Timeout)
	}
}
