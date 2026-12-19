// SPDX-License-Identifier: Apache-2.0
//
// Copyright © 2022 The Cardano Community Authors

package koios_test

import (
	"context"
	"encoding/json"
	"testing"

	koios "github.com/cardano-community/koios-go-client/v5"
	"github.com/happy-sdk/happy/pkg/devel/testutils"
)

const (
	mockPolicy    = koios.PolicyID("d3501d9531fcc25e3ca4b6429318c2cc374dbdbcf5e99c1c1e5da1ff")
	mockAssetName = koios.AssetName("444f4e545350414d")
)

func TestMockGetAssets(t *testing.T) {
	client, capture := mockClient(t, "asset_list")
	res, err := client.GetAssets(context.Background(), mockPolicy, mockAssetName, nil)
	mockNoErr(t, err)
	mockExpect(t, capture, "GET", "/asset_list", map[string]string{
		"_asset_policy": string(mockPolicy),
		"_asset_name":   string(mockAssetName),
	}, "")
	mockLen(t, "data", res.Data, 1)
	testutils.Equal(t, "DONTSPAM", res.Data[0].AssetNameASCII, "asset_name_ascii")
	testutils.Equal(t, koios.AssetFingerprint("asset1ua6pz3yd5mdka946z8jw2fld3f8d0mmxt75gv9"), res.Data[0].Fingerprint, "fingerprint")

	client, capture = mockClient(t, "asset_list")
	_, err = client.GetAssets(context.Background(), mockPolicy, "", nil)
	mockNoErr(t, err)
	mockExpect(t, capture, "GET", "/asset_list", map[string]string{"_asset_policy": string(mockPolicy)}, "")
}

func TestMockGetAssetTokenRegistry(t *testing.T) {
	client, capture := mockClient(t, "asset_token_registry")
	res, err := client.GetAssetTokenRegistry(context.Background(), nil)
	mockNoErr(t, err)
	mockExpect(t, capture, "GET", "/asset_token_registry", nil, "")
	mockLen(t, "data", res.Data, 1)
	testutils.Equal(t, mockPolicy, res.Data[0].PolicyID, "policy_id")
	testutils.Equal(t, "DONTSPAM", res.Data[0].AssetNameASCII, "asset_name_ascii")
	testutils.Equal(t, "MOB", res.Data[0].Ticker, "ticker")
	testutils.Equal(t, "https://www.rackmob.com/", res.Data[0].URL, "url")
}

func TestMockGetAssetInfo(t *testing.T) {
	client, capture := mockClient(t, "asset_info")
	res, err := client.GetAssetInfo(context.Background(), []koios.Asset{{PolicyID: mockPolicy}}, nil)
	mockNoErr(t, err)
	mockExpect(t, capture, "POST", "/asset_info", nil, `{"_asset_list": [["`+string(mockPolicy)+`", ""]]}`)
	mockLen(t, "data", res.Data, 1)
	if !testutils.NotNil(t, res.Data[0].TokenRegistryMetadata, "token_registry_metadata is nil") {
		return
	}
	testutils.Equal(t, "Rackmob", res.Data[0].TokenRegistryMetadata.Name, "token_registry_metadata.name")
	testutils.Equal(t, "MOB", res.Data[0].TokenRegistryMetadata.Ticker, "token_registry_metadata.ticker")
	testutils.Equal(t, 1, res.Data[0].MintCnt, "mint_cnt")
	testutils.Equal(t, 5, res.Data[0].BurnCnt, "burn_cnt")
}

func TestMockGetAssetSummary(t *testing.T) {
	client, capture := mockClient(t, "asset_summary")
	res, err := client.GetAssetSummary(context.Background(), mockPolicy, mockAssetName, nil)
	mockNoErr(t, err)
	mockExpect(t, capture, "GET", "/asset_summary", map[string]string{
		"_asset_policy": string(mockPolicy),
		"_asset_name":   string(mockAssetName),
	}, "")
	if !testutils.NotNil(t, res.Data, "data is nil") {
		return
	}
	testutils.Equal(t, mockPolicy, res.Data.PolicyID, "policy_id")
	testutils.Equal(t, uint64(89416), res.Data.TotalTransactions, "total_transactions")
	testutils.Equal(t, uint64(548), res.Data.StakedWallets, "staked_wallets")
	testutils.Equal(t, uint64(245), res.Data.UnstakedAddresses, "unstaked_addresses")
	testutils.Equal(t, uint64(812), res.Data.Addresses, "addresses")
}

func TestMockGetAssetHistory(t *testing.T) {
	client, capture := mockClient(t, "asset_history")
	res, err := client.GetAssetHistory(context.Background(), mockPolicy, mockAssetName, nil)
	mockNoErr(t, err)
	mockExpect(t, capture, "GET", "/asset_history", map[string]string{
		"_asset_policy": string(mockPolicy),
		"_asset_name":   string(mockAssetName),
	}, "")
	if !testutils.NotNil(t, res.Data, "data is nil") {
		return
	}
	mockLen(t, "minting_txs", res.Data.MintingTXs, 1)
	tx := res.Data.MintingTXs[0]
	testutils.Equal(t, "-10", tx.Quantity.String(), "quantity")
	mockLen(t, "metadata", tx.Metadata, 1)
	var cip25 map[string]any
	mockNoErr(t, json.Unmarshal(tx.Metadata[0], &cip25))
	testutils.ContainsKey(t, cip25, "721", "metadata %s has no 721 label", tx.Metadata[0])
}

func TestMockGetAssetAddresses(t *testing.T) {
	client, capture := mockClient(t, "asset_addresses")
	res, err := client.GetAssetAddresses(context.Background(), mockPolicy, mockAssetName, nil)
	mockNoErr(t, err)
	mockExpect(t, capture, "GET", "/asset_addresses", map[string]string{
		"_asset_policy": string(mockPolicy),
		"_asset_name":   string(mockAssetName),
	}, "")
	mockLen(t, "data", res.Data, 1)
	testutils.Equal(t, mockAddr, res.Data[0].PaymentAddress, "payment_address")
	testutils.Equal(t, koios.Address("stake1u8yxtugdv63wxafy9d00nuz6hjyyp4qnggvc9a3vxh8yl0ckml2uz"), res.Data[0].StakeAddress, "stake_address")
	testutils.Equal(t, "23", res.Data[0].Quantity.String(), "quantity")
}

func TestMockGetPolicyAssetAddresses(t *testing.T) {
	client, capture := mockClient(t, "policy_asset_addresses")
	res, err := client.GetPolicyAssetAddresses(context.Background(), mockPolicy, nil)
	mockNoErr(t, err)
	mockExpect(t, capture, "GET", "/policy_asset_addresses", map[string]string{"_asset_policy": string(mockPolicy)}, "")
	mockLen(t, "data", res.Data, 1)
	testutils.Equal(t, mockAssetName, res.Data[0].AssetName, "asset_name")
	testutils.Equal(t, koios.Address("stake1u8yxtugdv63wxafy9d00nuz6hjyyp4qnggvc9a3vxh8yl0ckml2uz"), res.Data[0].StakeAddress, "stake_address")
}

func TestMockGetPolicyAssetMints(t *testing.T) {
	client, capture := mockClient(t, "policy_asset_mints")
	res, err := client.GetPolicyAssetMints(context.Background(), mockPolicy, nil)
	mockNoErr(t, err)
	mockExpect(t, capture, "GET", "/policy_asset_mints", map[string]string{"_asset_policy": string(mockPolicy)}, "")
	mockLen(t, "data", res.Data, 1)
	testutils.Equal(t, uint(1), res.Data[0].MintCNT, "mint_cnt")
	testutils.Equal(t, uint(5), res.Data[0].BurnCNT, "burn_cnt")
	testutils.Equal(t, "35000", res.Data[0].TotalSupply.String(), "total_supply")
	testutils.NotEqual(t, 0, len(res.Data[0].MintingTxMetadata), "minting_tx_metadata is empty")
}
