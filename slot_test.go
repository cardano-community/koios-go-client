// SPDX-License-Identifier: Apache-2.0
//
// Copyright © 2026 The Cardano Community Authors

package koios_test

import (
	"encoding/json"
	"strconv"
	"testing"

	koios "github.com/cardano-community/koios-go-client/v5"
	"github.com/happy-sdk/happy/pkg/devel/testutils"
)

func TestSlotUnmarshalJSONBounds(t *testing.T) {
	max := ^uint(0)
	overflow := "18446744073709551616"
	if strconv.IntSize == 32 {
		overflow = "4294967296"
	}
	for _, quoted := range []bool{false, true} {
		for _, value := range []uint{0, 42331172, max - 1, max} {
			raw := strconv.FormatUint(uint64(value), 10)
			if quoted {
				raw = strconv.Quote(raw)
			}
			t.Run(raw, func(t *testing.T) {
				var slot koios.Slot
				mockNoErr(t, json.Unmarshal([]byte(raw), &slot))
				testutils.Equal(t, koios.Slot(value), slot, "slot")
			})
		}
		raw := overflow
		if quoted {
			raw = strconv.Quote(raw)
		}
		t.Run(raw, func(t *testing.T) {
			slot := koios.Slot(42)
			testutils.ErrorIs(t, json.Unmarshal([]byte(raw), &slot), strconv.ErrRange, "overflow error")
			testutils.Equal(t, koios.Slot(42), slot, "overflow changed slot")
		})
	}
}

func TestSlotUnmarshalJSONNullAndEmpty(t *testing.T) {
	slot := koios.Slot(42)
	mockNoErr(t, json.Unmarshal([]byte(`null`), &slot))
	testutils.Equal(t, koios.Slot(42), slot, "null changed slot")
	for _, raw := range []string{`""`, `"null"`} {
		t.Run(raw, func(t *testing.T) {
			slot := koios.Slot(42)
			testutils.Error(t, json.Unmarshal([]byte(raw), &slot), "expected error")
			testutils.Equal(t, koios.Slot(42), slot, "slot changed")
		})
	}
}
