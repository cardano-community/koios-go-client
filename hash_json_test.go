// SPDX-License-Identifier: Apache-2.0
//
// Copyright © 2022 The Cardano Community Authors

package koios_test

import (
	"encoding/json"
	"testing"

	"github.com/cardano-community/koios-go-client/v5"
	"github.com/happy-sdk/happy/pkg/devel/testutils"
)

func TestHashMarshalJSON(t *testing.T) {
	cases := []struct{ name, val, want string }{
		{"empty", "", `null`},
		{"plain", "abc123", `"abc123"`},
		{"quote", `ab"c`, `"ab\"c"`},
		{"backslash", `ab\c`, `"ab\\c"`},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			d := koios.DatumHash(tc.val)
			b := koios.BlockHash(tc.val)

			got, err := json.Marshal(&d)
			testutils.NoError(t, err, "marshal *DatumHash")
			testutils.Equal(t, tc.want, string(got), "*DatumHash")
			got, err = json.Marshal(d)
			testutils.NoError(t, err, "marshal DatumHash")
			testutils.Equal(t, tc.want, string(got), "DatumHash")
			got, err = json.Marshal(struct{ D koios.DatumHash }{d})
			testutils.NoError(t, err, "marshal field")
			testutils.Equal(t, `{"D":`+tc.want+`}`, string(got), "DatumHash field")

			got, err = json.Marshal(&b)
			testutils.NoError(t, err, "marshal *BlockHash")
			testutils.Equal(t, tc.want, string(got), "*BlockHash")
			got, err = json.Marshal(struct{ B koios.BlockHash }{b})
			testutils.NoError(t, err, "marshal field")
			testutils.Equal(t, `{"B":`+tc.want+`}`, string(got), "BlockHash field")

			var d2 koios.DatumHash
			testutils.NoError(t, json.Unmarshal(mustMarshal(t, d), &d2), "unmarshal DatumHash")
			testutils.Equal(t, d, d2, "DatumHash round trip")
			var b2 koios.BlockHash
			testutils.NoError(t, json.Unmarshal(mustMarshal(t, b), &b2), "unmarshal BlockHash")
			testutils.Equal(t, b, b2, "BlockHash round trip")
		})
	}
}

func mustMarshal(t *testing.T, v any) []byte {
	t.Helper()
	b, err := json.Marshal(v)
	testutils.NoError(t, err, "marshal")
	return b
}
