// SPDX-License-Identifier: Apache-2.0
//
// Copyright © 2022 The Cardano Community Authors

package koios_test

import (
	"encoding/base64"
	"errors"
	"io"
	"os"
	"testing"

	"github.com/cardano-community/koios-go-client/v5"
)

func jwtWith(payload string) string {
	enc := base64.RawURLEncoding.EncodeToString
	return enc([]byte(`{"alg":"HS256"}`)) + "." + enc([]byte(payload)) + "." + enc([]byte("sig"))
}

func captureStdout(t *testing.T, fn func()) string {
	t.Helper()
	old := os.Stdout
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	os.Stdout = w
	defer func() { os.Stdout = old }()
	fn()
	w.Close()
	out, _ := io.ReadAll(r)
	return string(out)
}

func TestGetTokenAuthInfo(t *testing.T) {
	t.Run("valid numeric tier", func(t *testing.T) {
		tok := jwtWith(`{"tier":2,"projID":"p","addr":"stake1x","exp":1900000000}`)
		info, err := koios.GetTokenAuthInfo(tok)
		if err != nil {
			t.Fatal(err)
		}
		if info.Tier != koios.AuthTierPro || info.MaxRequests != 500000 || info.ProjID != "p" || info.Addr != "stake1x" {
			t.Fatalf("unexpected info: %+v", info)
		}
		if info.Expires.Time().Unix() != 1900000000 {
			t.Fatalf("unexpected expiry %v", info.Expires.Time())
		}
	})
	t.Run("missing exp", func(t *testing.T) {
		info, err := koios.GetTokenAuthInfo(jwtWith(`{"tier":1}`))
		if err != nil {
			t.Fatal(err)
		}
		if !info.Expires.Time().IsZero() {
			t.Fatalf("expected zero expiry, got %v", info.Expires.Time())
		}
	})

	bad := map[string]string{
		"empty":      "",
		"not a jwt":  "notajwt",
		"two parts":  "a.b",
		"four parts": "a.b.c.d",
		"bad base64": "a.!!!.c",
		"bad json":   jwtWith(`{not json`),
		// string tiers are not supported until real token format is confirmed
		"string tier":     jwtWith(`{"tier":"pro"}`),
		"tier wrong type": jwtWith(`{"tier":[1]}`),
	}
	for name, tok := range bad {
		t.Run("error "+name, func(t *testing.T) {
			var err error
			out := captureStdout(t, func() { _, err = koios.GetTokenAuthInfo(tok) })
			if err == nil {
				t.Fatal("expected error")
			}
			if !errors.Is(err, koios.ErrAuth) {
				t.Fatalf("error does not wrap ErrAuth: %v", err)
			}
			if out != "" {
				t.Fatalf("wrote to stdout: %q", out)
			}
		})
	}
}

func TestAuthTierString(t *testing.T) {
	var _ koios.AuthTier = koios.AuthTierPublic
	var _ koios.AuthTier = koios.AutTierFree //nolint:staticcheck // deprecated alias
	for tier, want := range map[koios.AuthTier]string{
		koios.AuthTierPublic:  "public",
		koios.AuthTierFree:    "free",
		koios.AuthTierPro:     "pro",
		koios.AuthTierPremium: "premium",
		koios.AuthTierCustom:  "custom",
		koios.AuthTier(99):    "unknown",
	} {
		if got := tier.String(); got != want {
			t.Errorf("tier %d: got %q, want %q", tier, got, want)
		}
	}
	if koios.AutTierPublic != koios.AuthTierPublic || koios.AutTierFree != koios.AuthTierFree { //nolint:staticcheck
		t.Error("deprecated aliases differ")
	}
}
