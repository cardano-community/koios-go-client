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

const (
	mockCred = koios.PaymentCredential("de3c1c527e8826b9cd2030f88f75fc44cd4ce519b9ded9eb794b3794")

	mockTxsFixture = `[{"tx_hash": "` + string(mockTxHash) + `", "epoch_no": 117, "block_height": 1794506, "block_time": 1704757130}]`
)

func checkMockAddressTx(t *testing.T, tx koios.AddressTx) {
	t.Helper()
	testutils.Equal(t, mockTxHash, tx.TxHash, "tx_hash")
	testutils.Equal(t, koios.EpochNo(117), tx.EpochNo, "epoch_no")
	testutils.Equal(t, uint64(1794506), tx.BlockHeight, "block_height")
	testutils.Equal(t, int64(1704757130), tx.BlockTime.Unix(), "block_time")
}

func TestMockGetAddressTxs(t *testing.T) {
	client, capture := mockClientRaw(t, mockTxsFixture)
	res, err := client.GetAddressTxs(context.Background(), []koios.Address{mockAddr}, 1000, nil)
	mockNoErr(t, err)
	mockExpect(t, capture, "POST", "/address_txs", nil,
		`{"_addresses": ["`+string(mockAddr)+`"], "_after_block_height": 1000}`)
	mockLen(t, "data", res.Data, 1)
	checkMockAddressTx(t, res.Data[0])

	_, err = client.GetAddressTxs(context.Background(), []koios.Address{mockAddr}, 0, nil)
	mockNoErr(t, err)
	mockExpect(t, capture, "POST", "/address_txs", nil, `{"_addresses": ["`+string(mockAddr)+`"]}`)

	_, err = client.GetAddressTxs(context.Background(), nil, 0, nil)
	testutils.ErrorIs(t, err, koios.ErrNoAddress)
}

func TestMockGetCredentialTxs(t *testing.T) {
	client, capture := mockClientRaw(t, mockTxsFixture)
	res, err := client.GetCredentialTxs(context.Background(), []koios.PaymentCredential{mockCred}, 5, nil)
	mockNoErr(t, err)
	mockExpect(t, capture, "POST", "/credential_txs", nil,
		`{"_payment_credentials": ["`+string(mockCred)+`"], "_after_block_height": 5}`)
	mockLen(t, "data", res.Data, 1)
	checkMockAddressTx(t, res.Data[0])

	_, err = client.GetCredentialTxs(context.Background(), nil, 0, nil)
	testutils.ErrorIs(t, err, koios.ErrNoAddress)
}

func TestMockGetCredentialUTxOs(t *testing.T) {
	client, capture := mockClient(t, "address_utxos")
	res, err := client.GetCredentialUTxOs(context.Background(), []koios.PaymentCredential{mockCred}, true, nil)
	mockNoErr(t, err)
	mockExpect(t, capture, "POST", "/credential_utxos", nil,
		`{"_payment_credentials": ["`+string(mockCred)+`"], "_extended": true}`)
	mockLen(t, "data", res.Data, 1)
	testutils.Equal(t, mockTxHash, res.Data[0].TxHash, "tx_hash")
	testutils.Equal(t, mockCred, res.Data[0].PaymentCred, "payment_cred")

	_, err = client.GetCredentialUTxOs(context.Background(), nil, false, nil)
	testutils.ErrorIs(t, err, koios.ErrNoCredentialsProvided)
}

const mockAddressAssetsFixture = `[{
	"address": "` + string(mockAddr) + `",
	"policy_id": "d3501d9531fcc25e3ca4b6429318c2cc374dbdbcf5e99c1c1e5da1ff",
	"asset_name": "444f4e545350414d",
	"fingerprint": "asset1ua6pz3yd5mdka946z8jw2fld3f8d0mmxt75gv9",
	"quantity": "42"
}]`

func TestMockGetAddressesAssets(t *testing.T) {
	client, capture := mockClientRaw(t, mockAddressAssetsFixture)
	res, err := client.GetAddressesAssets(context.Background(), []koios.Address{mockAddr}, nil)
	mockNoErr(t, err)
	mockExpect(t, capture, "POST", "/address_assets", nil, `{"_addresses": ["`+string(mockAddr)+`"]}`)
	mockLen(t, "data", res.Data, 1)
	testutils.Equal(t, mockAddr, res.Data[0].Address, "address")
	testutils.Equal(t, mockPolicy, res.Data[0].PolicyID, "policy_id")
	testutils.Equal(t, mockAssetName, res.Data[0].AssetName, "asset_name")
	testutils.Equal(t, "42", res.Data[0].Quantity.String(), "quantity")

	_, err = client.GetAddressesAssets(context.Background(), nil, nil)
	testutils.ErrorIs(t, err, koios.ErrNoAddress)

	client, _ = mockClientRaw(t, `[]`)
	_, err = client.GetAddressesAssets(context.Background(), []koios.Address{mockAddr}, nil)
	testutils.ErrorIs(t, err, koios.ErrNoData, "empty response")
}

func TestMockGetAddressAssets(t *testing.T) {
	client, capture := mockClientRaw(t, mockAddressAssetsFixture)
	res, err := client.GetAddressAssets(context.Background(), mockAddr, nil)
	mockNoErr(t, err)
	mockExpect(t, capture, "POST", "/address_assets", nil, `{"_addresses": ["`+string(mockAddr)+`"]}`)
	if !testutils.NotNil(t, res.Data, "data is nil") {
		return
	}
	testutils.Equal(t, mockAddr, res.Data.Address, "address")
	testutils.Equal(t, mockAssetName, res.Data.AssetName, "asset_name")

	_, err = client.GetAddressAssets(context.Background(), "", nil)
	testutils.ErrorIs(t, err, koios.ErrNoAddress)

	client, _ = mockClientRaw(t, `[]`)
	_, err = client.GetAddressAssets(context.Background(), mockAddr, nil)
	testutils.ErrorIs(t, err, koios.ErrNoData, "empty response")
}

func TestMockGetAssetTxs(t *testing.T) {
	client, capture := mockClientRaw(t, mockTxsFixture)
	res, err := client.GetAssetTxs(context.Background(), mockPolicy, mockAssetName, 77, true, nil)
	mockNoErr(t, err)
	mockExpect(t, capture, "GET", "/asset_txs", map[string]string{
		"_asset_policy":       string(mockPolicy),
		"_asset_name":         string(mockAssetName),
		"_after_block_height": "77",
		"_history":            "true",
	}, "")
	mockLen(t, "data", res.Data, 1)
	checkMockAddressTx(t, res.Data[0])

	_, err = client.GetAssetTxs(context.Background(), mockPolicy, "", 0, false, nil)
	mockNoErr(t, err)
	mockExpect(t, capture, "GET", "/asset_txs", map[string]string{"_asset_policy": string(mockPolicy)}, "")
}

func TestMockGetPolicyAssetInfo(t *testing.T) {
	client, capture := mockClientRaw(t, `[{
		"asset_name": "444f4e545350414d",
		"fingerprint": "asset1ua6pz3yd5mdka946z8jw2fld3f8d0mmxt75gv9",
		"total_supply": "35000"
	}]`)
	res, err := client.GetPolicyAssetInfo(context.Background(), mockPolicy, nil)
	mockNoErr(t, err)
	mockExpect(t, capture, "GET", "/policy_asset_info", map[string]string{"_asset_policy": string(mockPolicy)}, "")
	mockLen(t, "data", res.Data, 1)
	testutils.Equal(t, mockPolicy, res.Data[0].PolicyID, "policy_id")
	testutils.Equal(t, mockAssetName, res.Data[0].AssetName, "asset_name")
	testutils.Equal(t, "35000", res.Data[0].TotalSupply.String(), "total_supply")
}

func TestMockGetPolicyAssetList(t *testing.T) {
	client, capture := mockClientRaw(t, `[{
		"asset_name": "444f4e545350414d",
		"fingerprint": "asset1ua6pz3yd5mdka946z8jw2fld3f8d0mmxt75gv9",
		"total_supply": "35000",
		"decimals": 6
	}]`)
	res, err := client.GetPolicyAssetList(context.Background(), mockPolicy, nil)
	mockNoErr(t, err)
	mockExpect(t, capture, "GET", "/policy_asset_list", map[string]string{"_asset_policy": string(mockPolicy)}, "")
	mockLen(t, "data", res.Data, 1)
	testutils.Equal(t, mockAssetName, res.Data[0].AssetName, "asset_name")
	testutils.Equal(t, koios.AssetFingerprint("asset1ua6pz3yd5mdka946z8jw2fld3f8d0mmxt75gv9"), res.Data[0].Fingerprint, "fingerprint")
	testutils.Equal(t, "35000", res.Data[0].TotalSupply.String(), "total_supply")
	testutils.Equal(t, uint8(6), res.Data[0].Decimals, "decimals")
}

func TestMockGetAssetUTxOs(t *testing.T) {
	client, capture := mockClient(t, "address_utxos")
	assets := []koios.Asset{
		{PolicyID: mockPolicy, AssetName: mockAssetName},
		{PolicyID: mockPolicy},
	}
	res, err := client.GetAssetUTxOs(context.Background(), assets, nil)
	mockNoErr(t, err)
	mockExpect(t, capture, "POST", "/asset_utxos", nil,
		`{"_asset_list": [["`+string(mockPolicy)+`", "`+string(mockAssetName)+`"], ["`+string(mockPolicy)+`", ""]]}`)
	mockLen(t, "data", res.Data, 1)
	testutils.Equal(t, mockTxHash, res.Data[0].TxHash, "tx_hash")
	testutils.Equal(t, mockAddr, res.Data[0].Address, "address")
	testutils.Equal(t, "157832856", res.Data[0].Value.String(), "value")
	testutils.Equal(t, uint64(1794506), res.Data[0].BlockHeight, "block_height")

	capture.Method = ""
	_, err = client.GetAssetUTxOs(context.Background(), []koios.Asset{{AssetName: mockAssetName}}, nil)
	testutils.ErrorIs(t, err, koios.ErrAsset)
	testutils.Equal(t, "", capture.Method, "request sent")
}

func TestMockGetAssetNftAddress(t *testing.T) {
	client, capture := mockClientRaw(t, `[{"payment_address": "`+string(mockAddr)+`"}]`)
	res, err := client.GetAssetNftAddress(context.Background(), mockPolicy, mockAssetName, nil)
	mockNoErr(t, err)
	mockExpect(t, capture, "GET", "/asset_nft_address", map[string]string{
		"_asset_policy": string(mockPolicy),
		"_asset_name":   string(mockAssetName),
	}, "")
	if !testutils.NotNil(t, res.Data, "data is nil") {
		return
	}
	testutils.Equal(t, mockAddr, *res.Data, "payment_address")

	_, err = client.GetAssetNftAddress(context.Background(), mockPolicy, "", nil)
	mockNoErr(t, err)
	mockExpect(t, capture, "GET", "/asset_nft_address", map[string]string{"_asset_policy": string(mockPolicy)}, "")

	client, _ = mockClientRaw(t, `[]`)
	res, err = client.GetAssetNftAddress(context.Background(), mockPolicy, mockAssetName, nil)
	mockNoErr(t, err)
	testutils.Nil(t, res.Data, "data must be nil for empty response")
}

const mockBlockTxsFixture = `[{
	"block_hash": "2fa5178c5be950c7f40d6c74efe9b3dd12c4836dc3f3dd052cd1c2a12edd477f",
	"tx_hash": "f144a8264acf4bdfe2e1241170969c930d64ab6b0996a4a45237b623f1dd670e",
	"epoch_no": 117, "block_height": 1794506, "block_time": 1704757130
}]`

func TestMockGetBlocks(t *testing.T) {
	client, capture := mockClient(t, "blocks")
	res, err := client.GetBlocks(context.Background(), nil)
	mockNoErr(t, err)
	mockExpect(t, capture, "GET", "/blocks", nil, "")
	if !testutils.NotEqual(t, 0, len(res.Data), "no blocks decoded") {
		return
	}
	testutils.NotEqual(t, "", res.Data[0].Hash, "hash not decoded")
}

func TestMockGetBlockInfo(t *testing.T) {
	client, capture := mockClient(t, "block_info")
	res, err := client.GetBlockInfo(context.Background(), mockBlockHash, nil)
	mockNoErr(t, err)
	mockExpect(t, capture, "POST", "/block_info", nil, `{"_block_hashes": ["`+string(mockBlockHash)+`"]}`)
	testutils.Equal(t, "Conway", res.Data.Era, "era")
	testutils.Equal(t, 1794506, res.Data.Height, "height")

	client, _ = mockClientRaw(t, `[]`)
	_, err = client.GetBlockInfo(context.Background(), mockBlockHash, nil)
	testutils.ErrorIs(t, err, koios.ErrResponse, "empty response")
}

func TestMockGetBlocksTxs(t *testing.T) {
	client, capture := mockClientRaw(t, mockBlockTxsFixture)
	res, err := client.GetBlocksTxs(context.Background(), []koios.BlockHash{mockBlockHash}, nil)
	mockNoErr(t, err)
	mockExpect(t, capture, "POST", "/block_txs", nil, `{"_block_hashes": ["`+string(mockBlockHash)+`"]}`)
	mockLen(t, "data", res.Data, 1)
	testutils.Equal(t, mockBlockHash, res.Data[0].BlockHash, "block_hash")
	testutils.Equal(t, mockTxHash, res.Data[0].TxHashes, "tx_hash")
	testutils.Equal(t, koios.EpochNo(117), res.Data[0].EpochNo, "epoch_no")
	testutils.Equal(t, uint(1794506), res.Data[0].BlockHeight, "block_height")
	testutils.Equal(t, int64(1704757130), res.Data[0].BlockTime.Unix(), "block_time")
}

func TestMockGetBlockTxs(t *testing.T) {
	client, capture := mockClientRaw(t, mockBlockTxsFixture)
	res, err := client.GetBlockTxs(context.Background(), mockBlockHash, nil)
	mockNoErr(t, err)
	mockExpect(t, capture, "POST", "/block_txs", nil, `{"_block_hashes": ["`+string(mockBlockHash)+`"]}`)
	testutils.Equal(t, mockTxHash, res.Data.TxHashes, "tx_hash")

	client, _ = mockClientRaw(t, `[]`)
	_, err = client.GetBlockTxs(context.Background(), mockBlockHash, nil)
	testutils.ErrorIs(t, err, koios.ErrNoData, "empty response")
}
