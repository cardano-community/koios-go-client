// SPDX-License-Identifier: Apache-2.0
//
// Copyright © 2022 The Cardano Community Authors

package koios

import (
	"bytes"
	"context"
	"crypto/tls"
	"fmt"
	"io"
	"net/http"
	"net/http/httptrace"
	"net/url"
	"strings"
	"time"

	"golang.org/x/time/rate"
)

type (
	// Client is api client instance.
	Client struct {
		r               *rate.Limiter
		reqStatsEnabled bool
		url             *url.URL
		client          *http.Client
		commonHeaders   http.Header
		locked          bool
		auth            *AuthInfo
		// port is the explicitly configured port, 0 when none.
		port uint16
	}
)

// WithOptions returns new light clone of client with modified options applied.
func (c *Client) WithOptions(opts ...Option) (*Client, error) {
	nc := &Client{
		r:               c.r,
		reqStatsEnabled: c.reqStatsEnabled,
		port:            c.port,
		commonHeaders:   c.commonHeaders.Clone(),
	}
	u, uerr := url.Parse(c.url.String())
	nc.url = u

	if c.auth != nil {
		auth := *c.auth
		nc.auth = &auth
	}

	if c.client != nil {
		cc := *c.client
		nc.client = &cc
	}

	// Apply provided options
	for _, opt := range opts {
		if err := opt.apply(nc); err != nil {
			return nil, err
		}
	}
	nc.locked = true

	return nc, uerr
}

// HEAD sends api http HEAD request to provided relative path with query params
// and returns an HTTP response.
func (c *Client) HEAD(
	ctx context.Context,
	path string,
	opts *RequestOptions,
) (*http.Response, error) {
	return c.request(ctx, nil, "HEAD", path, nil, opts)
}

// POST sends api http POST request to provided relative path with query params
// and returns an HTTP response. When using POST method you are expected
// to handle the response according to net/http.Do documentation.
// e.g. Caller should close resp.Body when done reading from it.
func (c *Client) POST(
	ctx context.Context,
	path string,
	body io.Reader,
	opts *RequestOptions,
) (*http.Response, error) {
	return c.request(ctx, nil, "POST", path, body, opts)
}

// GET sends api http GET request to provided relative path with query params
// and returns an HTTP response. When using GET method you are expected
// to handle the response according to net/http.Do documentation.
// e.g. Caller should close resp.Body when done reading from it.
func (c *Client) GET(
	ctx context.Context,
	path string,
	opts *RequestOptions,
) (*http.Response, error) {
	return c.request(ctx, nil, "GET", path, nil, opts)
}

// BaseURL returns currently used base url e.g. https://api.koios.rest/api/v0
func (c *Client) BaseURL() string {
	return c.url.String()
}

// ServerURL returns currently used server url e.g. https://api.koios.rest/
func (c *Client) ServerURL() *url.URL {
	return c.url.ResolveReference(&url.URL{Path: "/"})
}

func (c *Client) NewRequestOptions() *RequestOptions {
	return &RequestOptions{
		pageSize: PageSize,
		page:     1,
		query:    url.Values{},
		headers:  c.commonHeaders.Clone(),
	}
}

func (c *Client) request(
	ctx context.Context,
	res *Response,
	method string,
	path string,
	body io.Reader,
	opts *RequestOptions,
) (*http.Response, error) {
	if opts == nil {
		opts = c.NewRequestOptions()
	}

	if err := opts.lock(); err != nil {
		return nil, err
	}

	path = strings.TrimLeft(path, "/")
	requrl := c.url.ResolveReference(&url.URL{Path: path, RawQuery: opts.query.Encode()}).String()

	if res != nil {
		res.RequestURL = requrl
		res.RequestMethod = method
	}

	req, err := http.NewRequestWithContext(ctx, strings.ToUpper(method), requrl, body)
	if err != nil {
		if res != nil {
			res.applyError(nil, err)
		}
		return nil, err
	}

	// handle rate limit
	if err := c.r.Wait(ctx); err != nil {
		return nil, err
	}

	if auth := c.getAuth(); auth.token != "" {
		opts.HeaderAdd("Authorization", "Bearer "+auth.token)
	}
	c.applyReqHeaders(req, opts.headers)

	var (
		eqerr error
		rsp   *http.Response
	)
	if res != nil && c.reqStatsEnabled {
		rsp, eqerr = c.requestWithStats(req, res, opts.requestsToday)
	} else {
		rsp, eqerr = c.client.Do(req)
	}

	if ctx.Err() != nil {
		if rsp != nil && rsp.Body != nil {
			// Drain and close so the connection goes back to the pool.
			_, _ = io.Copy(io.Discard, rsp.Body)
			_ = rsp.Body.Close()
		}
		return nil, ctx.Err()
	}
	if eqerr != nil {
		if res != nil {
			res.applyError(nil, eqerr)
		}
		return nil, eqerr
	}

	if res != nil {
		res.applyRsp(rsp)
	}

	if rsp.StatusCode < http.StatusOK || rsp.StatusCode >= http.StatusMultipleChoices {
		rerr := fmt.Errorf("%w: %s", ErrResponse, rsp.Status)
		// Drain and close the body so the connection is released, then hand
		// the buffered bytes back for callers that read the error themselves.
		body, _ := ReadResponseBody(rsp)
		rsp.Body = io.NopCloser(bytes.NewReader(body))
		// The body is now plain; drop the headers describing the wire form so
		// ReadResponseBody on the returned response does not decode it again.
		rsp.Header.Del("Content-Encoding")
		rsp.Header.Del("Content-Length")
		rsp.ContentLength = int64(len(body))
		rsp.Uncompressed = true
		if res != nil {
			res.applyError(body, rerr)
		}
		return rsp, rerr
	}

	return rsp, nil
}

func (c *Client) applyReqHeaders(req *http.Request, headers http.Header) {
	for name, values := range headers {
		for _, value := range values {
			req.Header.Add(name, value)
		}
	}
	if req.Method == "POST" && len(headers.Get("Content-Type")) == 0 {
		req.Header.Set("Content-Type", "application/json")
	}
}

func (c *Client) requestWithStats(req *http.Request, res *Response, requestsToday uint) (*http.Response, error) {
	res.Stats = &RequestStats{
		Auth:          c.getAuth(),
		RequstesToday: requestsToday,
	}
	var dns, tlshs, connect time.Time
	req = req.WithContext(
		httptrace.WithClientTrace(
			req.Context(),
			&httptrace.ClientTrace{
				DNSStart: func(dsi httptrace.DNSStartInfo) {
					dns = time.Now().UTC()
				},
				DNSDone: func(ddi httptrace.DNSDoneInfo) {
					res.Stats.DNSLookupDur = time.Since(dns)
				},
				TLSHandshakeStart: func() {
					tlshs = time.Now().UTC()
				},
				TLSHandshakeDone: func(cs tls.ConnectionState, err error) {
					res.Stats.TLSHSDur = time.Since(tlshs)
				},
				ConnectStart: func(network, addr string) {
					connect = time.Now().UTC()
				},
				ConnectDone: func(network, addr string, err error) {
					res.Stats.ESTCXNDur = time.Since(connect)
				},
				GotFirstResponseByte: func() {
					res.Stats.TTFB = time.Since(res.Stats.ReqStartedAt)
				},
			},
		),
	)
	res.Stats.ReqStartedAt = time.Now().UTC()
	rsp, err := c.client.Do(req)

	if err != nil {
		res.applyError(nil, err)
		return nil, err
	}

	res.applyRsp(rsp)
	return rsp, nil
}

func (c *Client) setBaseURL(schema, host, version string, port uint16) error {
	raw := fmt.Sprintf("%s://%s", schema, host)
	if port != 80 && port != 443 {
		raw = fmt.Sprintf("%s:%d", raw, port)
	}
	raw += "/api/" + version + "/"
	u, err := url.ParseRequestURI(raw)
	if err != nil {
		return err
	}
	c.url = u
	return nil
}

// syncPort writes the explicitly configured port into the base URL host.
// The port is omitted when it is the default of the URL scheme
// (80 for http, 443 for https), so the result does not depend on the
// order in which Scheme and Port options are applied.
func (c *Client) syncPort() {
	hostname := c.url.Hostname()
	if c.port == 0 {
		return
	}
	if strings.Contains(hostname, ":") {
		hostname = "[" + hostname + "]"
	}
	if (c.url.Scheme == "http" && c.port == 80) || (c.url.Scheme == "https" && c.port == 443) {
		c.url.Host = hostname
		return
	}
	c.url.Host = fmt.Sprint(hostname, ":", c.port)
}
