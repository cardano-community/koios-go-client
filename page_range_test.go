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
