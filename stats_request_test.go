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

	koios "github.com/cardano-community/koios-go-client/v5"
)

func statsClient(t *testing.T, h http.HandlerFunc, opts ...koios.Option) *koios.Client {
	t.Helper()
	srv := httptest.NewServer(h)
	t.Cleanup(srv.Close)
	u, err := url.Parse(srv.URL)
	mockNoErr(t, err)
	port, err := strconv.ParseUint(u.Port(), 10, 16)
	mockNoErr(t, err)
	opts = append([]koios.Option{
		koios.Host(u.Hostname()),
		koios.Port(uint16(port)),
		koios.Scheme("http"),
		koios.EnableRequestsStats(true),
	}, opts...)
	c, err := koios.New(opts...)
	mockNoErr(t, err)
	return c
}

func TestStatsRequestHonoursTimeout(t *testing.T) {
	done := make(chan struct{})
	t.Cleanup(func() { close(done) })
	c := statsClient(t, func(w http.ResponseWriter, r *http.Request) {
		select {
		case <-done:
		case <-time.After(2 * time.Second):
		}
	}, koios.Timeout(50*time.Millisecond))

	start := time.Now()
	_, err := c.GetTip(context.Background(), nil)
	testutils.Error(t, err, "expected timeout error")
	testutils.True(t, time.Since(start) < time.Second, "timeout not enforced: %s", time.Since(start))
}

func TestStatsRequestFollowsRedirect(t *testing.T) {
	c := statsClient(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/api/v1/tip" {
			http.Redirect(w, r, "/final/tip", http.StatusFound)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`[{"hash":"h","epoch_no":1}]`))
	})
	res, err := c.GetTip(context.Background(), nil)
	mockNoErr(t, err)
	testutils.NotNil(t, res.Stats, "stats")
	testutils.Equal(t, 200, res.StatusCode, "status")
}
