// SPDX-License-Identifier: Apache-2.0
//
// Copyright © 2022 The Cardano Community Authors

package koios_test

import (
	"encoding/json"
	"testing"

	"github.com/cardano-community/koios-go-client/v5"
)

func TestTimestampUnmarshalJSON(t *testing.T) {
	for _, in := range []string{`1700000000`, `"1700000000"`} {
		var ts koios.Timestamp
		if err := json.Unmarshal([]byte(in), &ts); err != nil {
			t.Fatalf("%s: unexpected error: %v", in, err)
		}
		if ts.Unix() != 1700000000 {
			t.Errorf("%s: got %d", in, ts.Unix())
		}
	}

	var ts koios.Timestamp
	if err := json.Unmarshal([]byte(`null`), &ts); err != nil || !ts.IsZero() {
		t.Errorf("null: err=%v zero=%v", err, ts.IsZero())
	}

	for _, in := range []string{`1700000000.5`, `"abc"`, `""`, `true`, `99999999999999999999`} {
		var ts koios.Timestamp
		if err := json.Unmarshal([]byte(in), &ts); err == nil {
			t.Errorf("%s: expected error", in)
		}
	}
}
