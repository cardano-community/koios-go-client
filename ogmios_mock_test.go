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

func TestMockOgmios(t *testing.T) {
	client, capture := mockClient(t, "ogmios")
	res, err := client.Ogmios(context.Background(), koios.OgmiosRequest{Method: koios.OgmiosQueryNetworkTip}, nil)
	mockNoErr(t, err)
	mockExpect(t, capture, "POST", "/ogmios", nil, `{"jsonrpc": "2.0", "method": "queryNetwork/tip"}`)
	mockJSONEq(t, "data", res.Data, `{"jsonrpc": "2.0", "method": "queryNetwork/tip",
		"result": {"slot": 59886800, "id": "df5678c9774b7bc8c60a4c83b63c3676e618640ad05f7d1ee775b68939cf77d1"}}`)
	testutils.Equal(t, 200, res.StatusCode, "status_code")
}

func TestMockOgmiosParams(t *testing.T) {
	client, capture := mockClientRaw(t, `{"jsonrpc": "2.0", "method": "queryLedgerState/liveStakeDistribution", "result": {}}`)
	_, err := client.Ogmios(context.Background(), koios.OgmiosRequest{
		JSONRPC: "2.0",
		Method:  koios.OgmiosQueryLedgerStateLiveStakeDistribution,
		Params:  map[string]any{"pools": []string{"pool155efqn9xpcf73pphkk88cmlkdwx4ulkg606tne970qswczg3asc"}},
	}, nil)
	mockNoErr(t, err)
	mockExpect(t, capture, "POST", "/ogmios", nil, `{"jsonrpc": "2.0", "method": "queryLedgerState/liveStakeDistribution",
		"params": {"pools": ["pool155efqn9xpcf73pphkk88cmlkdwx4ulkg606tne970qswczg3asc"]}}`)
}

func TestMockOgmiosNoMethod(t *testing.T) {
	client, _ := mockClientRaw(t, `{}`)
	_, err := client.Ogmios(context.Background(), koios.OgmiosRequest{}, nil)
	testutils.ErrorIs(t, err, koios.ErrNoOgmiosMethod)
}
