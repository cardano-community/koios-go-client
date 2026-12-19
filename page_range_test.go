// SPDX-License-Identifier: Apache-2.0
//
// Copyright © 2022 The Cardano Community Authors

package koios_test

import (
	"context"
	"errors"
	"testing"

	koios "github.com/cardano-community/koios-go-client/v5"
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
			if !errors.Is(err, koios.ErrInvalidPagination) {
				t.Fatalf("got error %v, want ErrInvalidPagination", err)
			}
			if capture.Method != "" {
				t.Fatalf("request was sent despite invalid pagination")
			}
		})
	}
}
