// SPDX-License-Identifier: Apache-2.0
//
// Copyright © 2022 The Cardano Community Authors

package koios_test

import (
	"bytes"
	"compress/flate"
	"compress/gzip"
	"compress/zlib"
	"context"
	"net/http"
	"os"
	"path/filepath"
	"testing"

	"github.com/cardano-community/koios-go-client/v5"
	"github.com/happy-sdk/happy/pkg/devel/testutils"
)

func TestDeflateContentEncoding(t *testing.T) {
	fixture, err := os.ReadFile(filepath.Join("fixtures", "tip.json"))
	mockNoErr(t, err)

	tests := []struct {
		name  string
		write func(w *bytes.Buffer) interface {
			Write([]byte) (int, error)
			Close() error
		}
	}{
		{"zlib", func(w *bytes.Buffer) interface {
			Write([]byte) (int, error)
			Close() error
		} {
			return zlib.NewWriter(w)
		}},
		{"raw flate", func(w *bytes.Buffer) interface {
			Write([]byte) (int, error)
			Close() error
		} {
			fw, _ := flate.NewWriter(w, flate.DefaultCompression)
			return fw
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var buf bytes.Buffer
			zw := tt.write(&buf)
			_, err := zw.Write(fixture)
			mockNoErr(t, err)
			mockNoErr(t, zw.Close())

			c := statsClient(t, func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				w.Header().Set("Content-Encoding", "deflate")
				_, _ = w.Write(buf.Bytes())
			})
			res, err := c.GetTip(context.Background(), nil)
			mockNoErr(t, err)
			testutils.Equal(t, uint64(1794506), uint64(res.Data.BlockNo))
		})
	}
}

func TestErrorResponseBodyRereadable(t *testing.T) {
	for _, enc := range []string{"gzip", "deflate"} {
		t.Run(enc, func(t *testing.T) {
			var buf bytes.Buffer
			var zw interface {
				Write([]byte) (int, error)
				Close() error
			}
			if enc == "gzip" {
				zw = gzip.NewWriter(&buf)
			} else {
				zw = zlib.NewWriter(&buf)
			}
			_, err := zw.Write([]byte(`{"code":"PGRST","message":"boom"}`))
			mockNoErr(t, err)
			mockNoErr(t, zw.Close())

			c := statsClient(t, func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				w.Header().Set("Content-Encoding", enc)
				w.WriteHeader(http.StatusBadRequest)
				_, _ = w.Write(buf.Bytes())
			})
			rsp, err := c.GET(context.Background(), "tip", nil)
			testutils.Assert(t, err != nil, "expected error")
			testutils.Assert(t, rsp != nil, "expected response")
			var v struct{ Message string }
			err = koios.ReadAndUnmarshalResponse(rsp, &koios.Response{}, &v)
			mockNoErr(t, err)
			testutils.Equal(t, "boom", v.Message)
		})
	}
}
