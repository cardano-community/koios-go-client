// SPDX-License-Identifier: Apache-2.0
//
// Copyright © 2022 The Cardano Community Authors

package koios

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"math/bits"
	"net/http"
	"net/url"
)

// RequestOptions for the request.
type RequestOptions struct {
	page          uint
	pageSize      uint
	locked        bool
	query         url.Values
	headers       http.Header
	requestsToday uint
}

// QuerySet sets the key to value in request query.
// It replaces any existing values.
func (ro *RequestOptions) QuerySet(key, val string) {
	ro.query.Set(key, val)
}

// QueryAdd adds the value to request query by key.
// It appends to any existing values associated with key.
func (ro *RequestOptions) QueryAdd(key, val string) {
	ro.query.Add(key, val)
}

// QueryApply sets all values from provided query.
// Existing values of each applied key are replaced by all of its provided values.
func (ro *RequestOptions) QueryApply(h url.Values) {
	for k, vv := range h {
		ro.query.Del(k)
		for _, v := range vv {
			ro.QueryAdd(k, v)
		}
	}
}

// HeadersSet sets the key to value in request headers.
// It replaces any existing values.
func (ro *RequestOptions) HeaderSet(key, val string) {
	ro.headers.Set(key, val)
}

// HeadersAdd adds the value to request headers by key.
// It appends to any existing values associated with key.
func (ro *RequestOptions) HeaderAdd(key, val string) {
	ro.headers.Add(key, val)
}

// HeadersApply sets all values from provided header.
// Existing values of each applied key are replaced by all of its provided values.
func (ro *RequestOptions) HeaderApply(h http.Header) {
	for k, vv := range h {
		ro.headers.Del(k)
		for _, v := range vv {
			ro.HeaderAdd(k, v)
		}
	}
}

// Clone the request options for using it with other request.
func (ro *RequestOptions) Clone() *RequestOptions {
	opts := &RequestOptions{
		headers:       ro.headers.Clone(),
		page:          ro.page,
		pageSize:      ro.pageSize,
		query:         cloneValues(ro.query),
		requestsToday: ro.requestsToday,
		locked:        false,
	}
	return opts
}

// SetPageSize for request modifies range header to satisfy requested page size.
// Pages are 1-based; a size of 0 makes the request fail with ErrInvalidPagination.
func (ro *RequestOptions) SetPageSize(size uint) {
	ro.pageSize = size
}

// SetCurrentPage modifies range header of the request to satisfy current page requested.
// Pages are 1-based; page 0 makes the request fail with ErrInvalidPagination
// and nothing is sent.
func (ro *RequestOptions) SetCurrentPage(page uint) {
	ro.page = page
}

// SetRequestsToday sets the number of requests made today.
func (ro *RequestOptions) SetRequestsToday(n uint) {
	ro.requestsToday = n
}

// lock the request options.
func (ro *RequestOptions) lock() error {
	if ro.locked {
		return ErrReqOptsAlreadyUsed
	}
	if ro.page == 0 || ro.pageSize == 0 {
		return ErrInvalidPagination
	}
	ro.locked = true
	if ro.pageSize != PageSize || ro.page != 1 {
		hi, end := bits.Mul(ro.pageSize, ro.page)
		if hi != 0 {
			ro.locked = false
			return ErrInvalidPagination
		}
		e := end - 1
		s := (e + 1) - ro.pageSize
		ro.headers.Set("Range", fmt.Sprintf("%d-%d", s, e))
	}
	return nil
}

// jsonBody encodes v as a JSON request body.
func jsonBody(v any) (io.Reader, error) {
	b, err := json.Marshal(v)
	if err != nil {
		return nil, err
	}
	return bytes.NewReader(b), nil
}

// payloadReader encodes v as a JSON request body up front, so a request that
// fails before sending leaves nothing running; an encoding failure is
// returned when the body is read.
func payloadReader(v any) io.Reader {
	b, err := json.Marshal(v)
	if err != nil {
		return &failedReader{err: err}
	}
	return bytes.NewReader(b)
}

type failedReader struct{ err error }

func (r *failedReader) Read([]byte) (int, error) { return 0, r.err }

func cloneValues(v url.Values) url.Values {
	c := make(url.Values, len(v))
	for k, vv := range v {
		c[k] = append([]string(nil), vv...)
	}
	return c
}
