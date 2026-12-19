// SPDX-License-Identifier: Apache-2.0
//
// Copyright © 2022 The Cardano Community Authors

package koios_test

import (
	"bytes"
	"compress/flate"
	"compress/zlib"
	"context"
	"net/http"
	"os"
	"path/filepath"
	"testing"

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
