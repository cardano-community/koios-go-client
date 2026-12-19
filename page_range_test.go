// SPDX-License-Identifier: Apache-2.0
//
// Copyright © 2022 The Cardano Community Authors

package koios_test

import (
	"context"
	"testing"

	koios "github.com/cardano-community/koios-go-client/v5"
	"github.com/happy-sdk/happy/pkg/devel/testutils"
)

func TestZeroPageOrPageSizeIsRejected(t *testing.T) {
	for name, set := range map[string]func(*koios.RequestOptions){
		"page 0":      func(o *koios.RequestOptions) { o.SetCurrentPage(0) },
		"page size 0": func(o *koios.RequestOptions) { o.SetPageSize(0) },
	} {
		t.Run(name, func(t *testing.T) {
			c, capture := mockClientRaw(t, `[]`)
			o := c.NewRequestOptions()
			set(o)
			_, err := c.GetTip(context.Background(), o)
			testutils.ErrorIs(t, err, koios.ErrInvalidPagination)
			testutils.Equal(t, "", capture.Method, "request was sent despite invalid pagination")
		})
	}
}

func TestOverflowingPaginationIsRejected(t *testing.T) {
	for name, pair := range map[string][2]uint{
		"wraps":      {1 << 62, 8},
		"max size":   {^uint(0), 2},
		"max page":   {2, ^uint(0)},
		"exact 2^64": {1 << 32, 1 << 32},
	} {
		t.Run(name, func(t *testing.T) {
			c, capture := mockClientRaw(t, `[]`)
			o := c.NewRequestOptions()
			o.SetPageSize(pair[0])
			o.SetCurrentPage(pair[1])
			_, err := c.GetTip(context.Background(), o)
			testutils.ErrorIs(t, err, koios.ErrInvalidPagination)
			testutils.Equal(t, "", capture.Method, "request was sent despite overflowing pagination")
		})
	}
}
