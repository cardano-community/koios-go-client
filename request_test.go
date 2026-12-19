// SPDX-License-Identifier: Apache-2.0
//
// Copyright © 2022 The Cardano Community Authors

package koios

import (
	"net/http"
	"net/url"
	"reflect"
	"testing"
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

	if want := (url.Values{"a": {"1"}}); !reflect.DeepEqual(o.query, want) {
		t.Fatalf("original query changed: %v", o.query)
	}
	if want := (url.Values{"a": {"1", "2"}, "b": {"x"}}); !reflect.DeepEqual(c.query, want) {
		t.Fatalf("clone query: %v", c.query)
	}
	if got := o.headers.Values("X-A"); !reflect.DeepEqual(got, []string{"1"}) {
		t.Fatalf("original headers changed: %v", got)
	}

	// and the other way round
	o.QueryAdd("a", "3")
	if got := d.query["a"]; !reflect.DeepEqual(got, []string{"1"}) {
		t.Fatalf("clone changed by original: %v", got)
	}
}

func TestRequestOptionsApplyKeepsAllValues(t *testing.T) {
	o := newTestOptions()
	o.QuerySet("k", "old")
	o.QueryApply(url.Values{"k": {"a", "b"}})
	if got := o.query["k"]; !reflect.DeepEqual(got, []string{"a", "b"}) {
		t.Fatalf("query: %v", got)
	}
	o.HeaderApply(http.Header{"X-K": {"a", "b"}})
	if got := o.headers.Values("X-K"); !reflect.DeepEqual(got, []string{"a", "b"}) {
		t.Fatalf("headers: %v", got)
	}
}
