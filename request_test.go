// SPDX-License-Identifier: Apache-2.0
//
// Copyright © 2022 The Cardano Community Authors

package koios

import (
	"net/http"
	"net/url"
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
