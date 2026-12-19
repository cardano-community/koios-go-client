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

func TestTimestampUnmarshalJSON(t *testing.T) {
	for _, in := range []string{`1700000000`, `"1700000000"`} {
		var ts koios.Timestamp
		if !testutils.NoError(t, json.Unmarshal([]byte(in), &ts), "%s: unexpected error", in) {
			t.FailNow()
		}
		testutils.Equal(t, int64(1700000000), ts.Unix(), in)
	}

	var ts koios.Timestamp
	testutils.NoError(t, json.Unmarshal([]byte(`null`), &ts), "null")
	testutils.True(t, ts.IsZero(), "null: want zero timestamp")

	for _, in := range []string{`1700000000.5`, `"abc"`, `""`, `true`, `99999999999999999999`} {
		var ts koios.Timestamp
		testutils.Error(t, json.Unmarshal([]byte(in), &ts), "%s: expected error", in)
	}
}
