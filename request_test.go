// SPDX-License-Identifier: Apache-2.0
//
// Copyright © 2022 The Cardano Community Authors

package koios

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/url"
	"strings"
	"testing"

	"github.com/happy-sdk/happy/pkg/devel/testutils"
)

func newTestOptions() *RequestOptions {
	return &RequestOptions{query: url.Values{}, headers: http.Header{}}
}

func TestRequestOptionsCloneIsIndependent(t *testing.T) {
	o := newTestOptions()
	o.QuerySet("a", "1")
	o.HeaderSet("X-A", "1")

	c := o.Clone()
	c.QuerySet("b", "x")
	c.QueryAdd("a", "2")
	c.HeaderAdd("X-A", "2")

	d := o.Clone()
	d.QueryAdd("b", "leak")

	testutils.EqualAny(t, url.Values{"a": {"1"}}, o.query, "original query changed")
	testutils.EqualAny(t, url.Values{"a": {"1", "2"}, "b": {"x"}}, c.query, "clone query")
	testutils.EqualAny(t, []string{"1"}, o.headers.Values("X-A"), "original headers changed")

	// and the other way round
	o.QueryAdd("a", "3")
	testutils.EqualAny(t, []string{"1"}, d.query["a"], "clone changed by original")
}

func TestRequestOptionsApplyKeepsAllValues(t *testing.T) {
	o := newTestOptions()
	o.QuerySet("k", "old")
	o.QueryApply(url.Values{"k": {"a", "b"}})
	testutils.EqualAny(t, []string{"a", "b"}, o.query["k"], "query")
	o.HeaderApply(http.Header{"X-K": {"a", "b"}})
	testutils.EqualAny(t, []string{"a", "b"}, o.headers.Values("X-K"), "headers")
}

type cancelRoundTripper struct {
	cancel context.CancelFunc
	body   *closeRecorder
}

func (rt *cancelRoundTripper) RoundTrip(req *http.Request) (*http.Response, error) {
	rt.cancel()
	return &http.Response{
		StatusCode: http.StatusOK,
		Status:     "200 OK",
		Header:     http.Header{},
		Body:       rt.body,
		Request:    req,
	}, nil
}

type closeRecorder struct {
	io.Reader
	closed bool
	drain  bool
}

func (c *closeRecorder) Read(p []byte) (int, error) {
	n, err := c.Reader.Read(p)
	if err == io.EOF {
		c.drain = true
	}
	return n, err
}

func (c *closeRecorder) Close() error {
	c.closed = true
	return nil
}

func TestRequestClosesBodyWhenContextCanceled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	body := &closeRecorder{Reader: strings.NewReader(`[]`)}
	hc := &http.Client{Transport: &cancelRoundTripper{cancel: cancel, body: body}}

	c, err := New(HTTPClient(hc))
	if !testutils.NoError(t, err) {
		t.FailNow()
	}
	_, err = c.GET(ctx, "/tip", nil)
	testutils.Assert(t, errors.Is(err, context.Canceled), "want context.Canceled, got %v", err)
	testutils.Assert(t, body.closed, "response body was not closed")
	testutils.Assert(t, body.drain, "response body was not drained")
}
