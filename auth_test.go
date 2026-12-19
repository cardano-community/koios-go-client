// SPDX-License-Identifier: Apache-2.0
//
// Copyright © 2022 The Cardano Community Authors

package koios_test

import (
	"encoding/base64"
	"io"
	"os"
	"testing"

	"github.com/cardano-community/koios-go-client/v5"
	"github.com/happy-sdk/happy/pkg/devel/testutils"
)

func jwtWith(payload string) string {
	enc := base64.RawURLEncoding.EncodeToString
	return enc([]byte(`{"alg":"HS256"}`)) + "." + enc([]byte(payload)) + "." + enc([]byte("sig"))
}

func captureStdout(t *testing.T, fn func()) string {
	t.Helper()
	old := os.Stdout
	r, w, err := os.Pipe()
	mockNoErr(t, err)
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
		mockNoErr(t, err)
		testutils.Equal(t, koios.AuthTierPro, info.Tier, "tier")
		testutils.Equal(t, 500000, info.MaxRequests, "max requests")
		testutils.Equal(t, "p", info.ProjID, "projID")
		testutils.Equal(t, "stake1x", info.Addr, "addr")
		testutils.Equal(t, int64(1900000000), info.Expires.Time().Unix(), "expiry")
	})
	t.Run("missing exp", func(t *testing.T) {
		info, err := koios.GetTokenAuthInfo(jwtWith(`{"tier":1}`))
		mockNoErr(t, err)
		testutils.True(t, info.Expires.Time().IsZero(), "expected zero expiry, got %v", info.Expires.Time())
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
			if !testutils.Error(t, err, "expected error") {
				return
			}
			testutils.ErrorIs(t, err, koios.ErrAuth, "error does not wrap ErrAuth")
			testutils.Equal(t, "", out, "wrote to stdout")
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
		testutils.Equal(t, want, tier.String(), "tier %d", tier)
	}
	testutils.Equal(t, koios.AuthTierPublic, koios.AutTierPublic, "deprecated public alias") //nolint:staticcheck
	testutils.Equal(t, koios.AuthTierFree, koios.AutTierFree, "deprecated free alias")       //nolint:staticcheck
}
