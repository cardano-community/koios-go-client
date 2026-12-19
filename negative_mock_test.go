// SPDX-License-Identifier: Apache-2.0
//
// Copyright © 2022 The Cardano Community Authors

package koios_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"runtime"
	"strconv"
	"strings"
	"testing"
	"time"

	koios "github.com/cardano-community/koios-go-client/v5"
	"github.com/happy-sdk/happy/pkg/devel/testutils"
)

func mockStatusClient(t *testing.T, status int, body string) *koios.Client {
	t.Helper()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		_, _ = w.Write([]byte(body))
	}))
	t.Cleanup(srv.Close)
	u, err := url.Parse(srv.URL)
	mockNoErr(t, err)
	port, err := strconv.ParseUint(u.Port(), 10, 16)
	mockNoErr(t, err)
	client, err := koios.New(koios.Host(u.Hostname()), koios.Port(uint16(port)), koios.Scheme("http"))
	mockNoErr(t, err)
	return client
}

func TestMockHTTPErrorKeepsKoiosError(t *testing.T) {
	client := mockStatusClient(t, http.StatusBadRequest, `{"code":"PGRST100","message":"bad query"}`)
	res, err := client.GetDRepList(context.Background(), nil)
	if !testutils.ErrorIs(t, err, koios.ErrResponse) {
		return
	}
	if !testutils.Assert(t, res.Error != nil && strings.Contains(res.Error.Message, "bad query"), "Koios error body not surfaced: %+v", res.Error) {
		return
	}
	testutils.Equal(t, http.StatusBadRequest, res.StatusCode, "status code")
}

func TestMockMalformedJSON(t *testing.T) {
	client, _ := mockClientRaw(t, `{"not":"a list"}`)
	_, err := client.GetDRepList(context.Background(), nil)
	testutils.Error(t, err, "expected a decode error")
}

func TestMockRequiredParams(t *testing.T) {
	client, capture := mockClient(t, "asset_list")
	_, err := client.GetAssets(context.Background(), "", "", nil)
	testutils.ErrorIs(t, err, koios.ErrNoPolicyID, "GetAssets")
	_, err = client.GetPoolInvalidDelegators(context.Background(), "", nil, nil)
	testutils.ErrorIs(t, err, koios.ErrNoPoolID, "GetPoolInvalidDelegators")
	testutils.Equal(t, "", capture.Method, "no request should be sent, got %s %s", capture.Method, capture.Path)
}

func TestMockCommitteeInfoEmpty(t *testing.T) {
	client, _ := mockClientRaw(t, `[]`)
	_, err := client.GetCommitteeInfo(context.Background(), nil)
	testutils.ErrorIs(t, err, koios.ErrNoData)
}

func TestMockCollateralOutputAcceptsArray(t *testing.T) {
	var out koios.TxCollateralOutput
	in := `[{"tx_hash":"aa","tx_index":3,"value":"5","asset_list":[]}]`
	mockNoErr(t, json.Unmarshal([]byte(in), &out))
	testutils.Equal(t, 3, out.TxIndex, "tx_index")
	testutils.Equal(t, koios.TxHash("aa"), out.TxHash, "tx_hash")
}

// A request that fails before it is sent must not leave goroutines behind.
func TestMockCancelledRequestsDoNotLeak(t *testing.T) {
	client, _ := mockClientRaw(t, `[]`)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	before := runtime.NumGoroutine()
	for range 100 {
		_, _ = client.GetBlocksTxs(ctx, []koios.BlockHash{"aa"}, nil)
		_, _ = client.GetPoolOwnerHistory(ctx, []koios.PoolID{"pool1"}, nil)
	}
	time.Sleep(100 * time.Millisecond)
	grown := runtime.NumGoroutine() - before
	testutils.Assert(t, grown <= 20, "goroutines grew by %d", grown)
}

func TestMockHTMLErrorBodyKeepsStatus(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		w.WriteHeader(http.StatusBadGateway)
		_, _ = w.Write([]byte("<html><body>502 Bad Gateway</body></html>"))
	}))
	t.Cleanup(srv.Close)
	u, err := url.Parse(srv.URL)
	mockNoErr(t, err)
	port, err := strconv.ParseUint(u.Port(), 10, 16)
	mockNoErr(t, err)
	client, err := koios.New(koios.Host(u.Hostname()), koios.Port(uint16(port)), koios.Scheme("http"))
	mockNoErr(t, err)
	res, err := client.GetDRepList(context.Background(), nil)
	if !testutils.ErrorIs(t, err, koios.ErrResponse) {
		return
	}
	if !testutils.NotNil(t, res.Error, "expected res.Error") {
		return
	}
	testutils.False(t, strings.Contains(res.Error.Message, "invalid character"), "JSON parse error leaked into message: %q", res.Error.Message)
	testutils.True(t, strings.Contains(res.Error.Message, "502 Bad Gateway"), "status missing from message: %q", res.Error.Message)
}

func TestMockPartialContentDecodes(t *testing.T) {
	client := mockStatusClient(t, http.StatusPartialContent, `[{"drep_id":"drep1"}]`)
	res, err := client.GetDRepList(context.Background(), nil)
	mockNoErr(t, err)
	mockLen(t, "data", res.Data, 1)
}

func TestMockNoContentIsNotAnError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	}))
	t.Cleanup(srv.Close)
	u, _ := url.Parse(srv.URL)
	port, _ := strconv.ParseUint(u.Port(), 10, 16)
	client, err := koios.New(koios.Host(u.Hostname()), koios.Port(uint16(port)), koios.Scheme("http"))
	mockNoErr(t, err)
	res, err := client.GetDRepList(context.Background(), nil)
	mockNoErr(t, err)
	if res != nil {
		testutils.Len(t, res.Data, 0, "want empty result")
	}
}

func TestMockSingleItemWrappersKeepHTTPError(t *testing.T) {
	ctx := context.Background()
	body := `{"message":"db down"}`
	calls := map[string]func(c *koios.Client) (*koios.Response, error){
		"block_info": func(c *koios.Client) (*koios.Response, error) {
			r, err := c.GetBlockInfo(ctx, "abc", nil)
			return &r.Response, err
		},
		"block_txs": func(c *koios.Client) (*koios.Response, error) {
			r, err := c.GetBlockTxs(ctx, "abc", nil)
			return &r.Response, err
		},
		"datum_info": func(c *koios.Client) (*koios.Response, error) {
			r, err := c.GetDatumInfo(ctx, "abc", nil)
			return &r.Response, err
		},
	}
	for name, call := range calls {
		t.Run(name, func(t *testing.T) {
			client := mockStatusClient(t, http.StatusInternalServerError, body)
			res, err := call(client)
			if !testutils.ErrorIs(t, err, koios.ErrResponse) {
				return
			}
			testutils.Assert(t, !strings.Contains(err.Error(), "empty") && !strings.Contains(err.Error(), "no data"), "error masked: %v", err)
			testutils.Assert(t, res.Error != nil && strings.Contains(res.Error.Message, "db down"), "server message missing: %+v", res.Error)
			testutils.Equal(t, http.StatusInternalServerError, res.StatusCode, "status code")
		})
	}
}

func TestMockGetPoolInfoEmpty(t *testing.T) {
	client := mockStatusClient(t, http.StatusOK, `[]`)
	res, err := client.GetPoolInfo(context.Background(), "pool1abc", nil)
	testutils.ErrorIs(t, err, koios.ErrNoData)
	testutils.Assert(t, res.Data == nil, "expected nil data")
}

func TestMockErrorCodeDefaultsToStatusWithoutStats(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		w.WriteHeader(http.StatusBadGateway)
		_, _ = w.Write([]byte("<html>Bad Gateway</html>"))
	}))
	t.Cleanup(srv.Close)
	u, err := url.Parse(srv.URL)
	mockNoErr(t, err)
	port, err := strconv.ParseUint(u.Port(), 10, 16)
	mockNoErr(t, err)

	for _, stats := range []bool{false, true} {
		opts := []koios.Option{koios.Host(u.Hostname()), koios.Port(uint16(port)), koios.Scheme("http")}
		if stats {
			opts = append(opts, koios.EnableRequestsStats(true))
		}
		client, err := koios.New(opts...)
		mockNoErr(t, err)
		res, err := client.GetTip(context.Background(), nil)
		testutils.Assert(t, err != nil, "expected error")
		if !testutils.Assert(t, res != nil && res.Error != nil, "stats=%v: no response error", stats) {
			continue
		}
		testutils.Equal(t, "502", res.Error.Code, "error code, stats="+strconv.FormatBool(stats))
	}
}
