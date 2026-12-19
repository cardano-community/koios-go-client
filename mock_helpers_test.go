// SPDX-License-Identifier: Apache-2.0
//
// Copyright © 2022 The Cardano Community Authors

package koios_test

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"testing"

	"github.com/happy-sdk/happy/pkg/devel/testutils"

	koios "github.com/cardano-community/koios-go-client/v5"
)

// mockCapture records the last request received by a mock Koios server.
type mockCapture struct {
	Method string
	Path   string
	Query  url.Values
	Body   []byte
}

// mockClient returns a client talking to a mock server that answers with the
// fixtures file of the given name.
func mockClient(t *testing.T, fixture string) (*koios.Client, *mockCapture) {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("fixtures", fixture+".json"))
	if !testutils.NoError(t, err, "read fixture %s", fixture) {
		t.FailNow()
	}
	return mockClientRaw(t, string(b))
}

// mockClientRaw returns a client talking to a mock server that answers with body.
func mockClientRaw(t *testing.T, body string) (*koios.Client, *mockCapture) {
	t.Helper()
	capture := &mockCapture{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		capture.Method = r.Method
		capture.Path = r.URL.Path
		capture.Query = r.URL.Query()
		capture.Body, _ = io.ReadAll(r.Body)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(body))
	}))
	t.Cleanup(srv.Close)

	u, err := url.Parse(srv.URL)
	mockNoErr(t, err)
	port, err := strconv.ParseUint(u.Port(), 10, 16)
	mockNoErr(t, err)
	client, err := koios.New(
		koios.Host(u.Hostname()),
		koios.Port(uint16(port)),
		koios.Scheme("http"),
	)
	mockNoErr(t, err)
	return client, capture
}

// mockExpect asserts the method, path, query and JSON body of the captured
// request. An empty body asserts that no body was sent. The query must match
// exactly.
func mockExpect(t *testing.T, c *mockCapture, method, path string, query map[string]string, body string) {
	t.Helper()
	testutils.Equal(t, method, c.Method, "method")
	testutils.Equal(t, "/api/v1"+path, c.Path, "path")
	got := map[string]string{}
	for k := range c.Query {
		got[k] = c.Query.Get(k)
	}
	if query == nil {
		query = map[string]string{}
	}
	testutils.EqualAny(t, query, got, "query")
	if body == "" {
		testutils.Equal(t, 0, len(c.Body), "body = %s, want none", c.Body)
		return
	}
	var gotBody, wantBody any
	if !testutils.NoError(t, json.Unmarshal(c.Body, &gotBody), "request body is not JSON: %s", c.Body) {
		t.FailNow()
	}
	mockNoErr(t, json.Unmarshal([]byte(body), &wantBody))
	testutils.EqualAny(t, wantBody, gotBody, "body = %s, want %s", c.Body, body)
}

// mockNoErr fails and stops the test when err is not nil. testutils reports a
// failed assertion without stopping, and the callers dereference the result.
func mockNoErr(t *testing.T, err error) {
	t.Helper()
	if !testutils.NoError(t, err) {
		t.FailNow()
	}
}

// mockLen fails and stops the test unless s has want elements; the callers
// index into s next.
func mockLen[T any](t *testing.T, name string, s []T, want int) {
	t.Helper()
	if !testutils.Equal(t, want, len(s), "len(%s)", name) {
		t.FailNow()
	}
}

// mockJSONEq compares got with want as decoded JSON, so key order and
// whitespace do not matter, and names the field in the failure message.
func mockJSONEq(t *testing.T, name string, got json.RawMessage, want string) {
	t.Helper()
	var g, w any
	if !testutils.NoError(t, json.Unmarshal(got, &g), "%s is not JSON: %s", name, got) {
		t.FailNow()
	}
	mockNoErr(t, json.Unmarshal([]byte(want), &w))
	testutils.EqualAny(t, w, g, "%s = %s, want %s", name, got, want)
}

func mockEpochPtr(n koios.EpochNo) *koios.EpochNo { return &n }
