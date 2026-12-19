// SPDX-License-Identifier: Apache-2.0
//
// Copyright © 2022 The Cardano Community Authors

package koios_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"testing"
	"time"

	"github.com/happy-sdk/happy/pkg/devel/testutils"

	"github.com/cardano-community/koios-go-client/v5"
)

func TestRateLimitRefillsAtReqps(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`[]`))
	}))
	t.Cleanup(srv.Close)
	u, _ := url.Parse(srv.URL)
	port, _ := strconv.ParseUint(u.Port(), 10, 16)
	c, err := koios.New(koios.Scheme("http"), koios.Host(u.Hostname()), koios.Port(uint16(port)), koios.RateLimit(10))
	mockNoErr(t, err)

	start := time.Now()
	for i := 0; i < 15; i++ {
		_, err := c.GetTip(context.Background(), nil)
		mockNoErr(t, err)
	}
	// burst of 10 then 5 more at 10/s is ~0.5s; at 1/s it would be ~5s.
	testutils.True(t, time.Since(start) < 3*time.Second, "15 requests at 10/s took %s", time.Since(start))
}

func TestRateLimitRange(t *testing.T) {
	for _, n := range []int{-1, 0, 256, 1000} {
		_, err := koios.New(koios.RateLimit(n))
		testutils.ErrorIs(t, err, koios.ErrRateLimitRange, "RateLimit(%d)", n)
	}
	for _, n := range []int{1, 255} {
		_, err := koios.New(koios.RateLimit(n))
		mockNoErr(t, err)
	}
}
