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

const (
	mockCred = koios.PaymentCredential("de3c1c527e8826b9cd2030f88f75fc44cd4ce519b9ded9eb794b3794")

	mockTxsFixture = `[{"tx_hash": "` + string(mockTxHash) + `", "epoch_no": 117, "block_height": 1794506, "block_time": 1704757130}]`
)

func checkMockAddressTx(t *testing.T, tx koios.AddressTx) {
	t.Helper()
	mockEq(t, "tx_hash", tx.TxHash, mockTxHash)
	mockEq(t, "epoch_no", tx.EpochNo, koios.EpochNo(117))
	mockEq(t, "block_height", tx.BlockHeight, uint64(1794506))
	mockEq(t, "block_time", tx.BlockTime.Unix(), int64(1704757130))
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
	if !errors.Is(err, koios.ErrNoAddress) {
		t.Errorf("err = %v, want ErrNoAddress", err)
	}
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
	if !errors.Is(err, koios.ErrNoAddress) {
		t.Errorf("err = %v, want ErrNoAddress", err)
	}
}

func TestMockGetCredentialUTxOs(t *testing.T) {
	client, capture := mockClient(t, "address_utxos")
	res, err := client.GetCredentialUTxOs(context.Background(), []koios.PaymentCredential{mockCred}, true, nil)
	mockNoErr(t, err)
	mockExpect(t, capture, "POST", "/credential_utxos", nil,
		`{"_payment_credentials": ["`+string(mockCred)+`"], "_extended": true}`)
	mockLen(t, "data", res.Data, 1)
	mockEq(t, "tx_hash", res.Data[0].TxHash, mockTxHash)
	mockEq(t, "payment_cred", res.Data[0].PaymentCred, mockCred)

	_, err = client.GetCredentialUTxOs(context.Background(), nil, false, nil)
	if !errors.Is(err, koios.ErrNoCredentialsProvided) {
		t.Errorf("err = %v, want ErrNoCredentialsProvided", err)
	}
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
	mockEq(t, "address", res.Data[0].Address, mockAddr)
	mockEq(t, "policy_id", res.Data[0].PolicyID, mockPolicy)
	mockEq(t, "asset_name", res.Data[0].AssetName, mockAssetName)
	mockEq(t, "quantity", res.Data[0].Quantity.String(), "42")

	_, err = client.GetAddressesAssets(context.Background(), nil, nil)
	if !errors.Is(err, koios.ErrNoAddress) {
		t.Errorf("err = %v, want ErrNoAddress", err)
	}

	client, _ = mockClientRaw(t, `[]`)
	_, err = client.GetAddressesAssets(context.Background(), []koios.Address{mockAddr}, nil)
	if !errors.Is(err, koios.ErrNoData) {
		t.Errorf("empty response: err = %v, want ErrNoData", err)
	}
}

func TestMockGetAddressAssets(t *testing.T) {
	client, capture := mockClientRaw(t, mockAddressAssetsFixture)
	res, err := client.GetAddressAssets(context.Background(), mockAddr, nil)
	mockNoErr(t, err)
	mockExpect(t, capture, "POST", "/address_assets", nil, `{"_addresses": ["`+string(mockAddr)+`"]}`)
	if res.Data == nil {
		t.Fatal("data is nil")
	}
	mockEq(t, "address", res.Data.Address, mockAddr)
	mockEq(t, "asset_name", res.Data.AssetName, mockAssetName)

	_, err = client.GetAddressAssets(context.Background(), "", nil)
	if !errors.Is(err, koios.ErrNoAddress) {
		t.Errorf("err = %v, want ErrNoAddress", err)
	}

	client, _ = mockClientRaw(t, `[]`)
	_, err = client.GetAddressAssets(context.Background(), mockAddr, nil)
	if !errors.Is(err, koios.ErrNoData) {
		t.Errorf("empty response: err = %v, want ErrNoData", err)
	}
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
	mockEq(t, "policy_id", res.Data[0].PolicyID, mockPolicy)
	mockEq(t, "asset_name", res.Data[0].AssetName, mockAssetName)
	mockEq(t, "total_supply", res.Data[0].TotalSupply.String(), "35000")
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
	mockEq(t, "asset_name", res.Data[0].AssetName, mockAssetName)
	mockEq(t, "fingerprint", res.Data[0].Fingerprint, koios.AssetFingerprint("asset1ua6pz3yd5mdka946z8jw2fld3f8d0mmxt75gv9"))
	mockEq(t, "total_supply", res.Data[0].TotalSupply.String(), "35000")
	mockEq(t, "decimals", res.Data[0].Decimals, uint8(6))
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
	mockEq(t, "tx_hash", res.Data[0].TxHash, mockTxHash)
	mockEq(t, "address", res.Data[0].Address, mockAddr)
	mockEq(t, "value", res.Data[0].Value.String(), "157832856")
	mockEq(t, "block_height", res.Data[0].BlockHeight, uint64(1794506))

	capture.Method = ""
	_, err = client.GetAssetUTxOs(context.Background(), []koios.Asset{{AssetName: mockAssetName}}, nil)
	if !errors.Is(err, koios.ErrAsset) {
		t.Errorf("err = %v, want ErrAsset", err)
	}
	mockEq(t, "request sent", capture.Method, "")
}

func TestMockGetAssetNftAddress(t *testing.T) {
	client, capture := mockClientRaw(t, `[{"payment_address": "`+string(mockAddr)+`"}]`)
	res, err := client.GetAssetNftAddress(context.Background(), mockPolicy, mockAssetName, nil)
	mockNoErr(t, err)
	mockExpect(t, capture, "GET", "/asset_nft_address", map[string]string{
		"_asset_policy": string(mockPolicy),
		"_asset_name":   string(mockAssetName),
	}, "")
	if res.Data == nil {
		t.Fatal("data is nil")
	}
	mockEq(t, "payment_address", *res.Data, mockAddr)

	_, err = client.GetAssetNftAddress(context.Background(), mockPolicy, "", nil)
	mockNoErr(t, err)
	mockExpect(t, capture, "GET", "/asset_nft_address", map[string]string{"_asset_policy": string(mockPolicy)}, "")

	client, _ = mockClientRaw(t, `[]`)
	res, err = client.GetAssetNftAddress(context.Background(), mockPolicy, mockAssetName, nil)
	mockNoErr(t, err)
	if res.Data != nil {
		t.Errorf("data = %v, want nil for empty response", *res.Data)
	}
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
	if len(res.Data) == 0 {
		t.Fatal("no blocks decoded")
	}
	if res.Data[0].Hash == "" {
		t.Error("hash not decoded")
	}
}

func TestMockGetBlockInfo(t *testing.T) {
	client, capture := mockClient(t, "block_info")
	res, err := client.GetBlockInfo(context.Background(), mockBlockHash, nil)
	mockNoErr(t, err)
	mockExpect(t, capture, "POST", "/block_info", nil, `{"_block_hashes": ["`+string(mockBlockHash)+`"]}`)
	mockEq(t, "era", res.Data.Era, "Conway")
	mockEq(t, "height", res.Data.Height, 1794506)

	client, _ = mockClientRaw(t, `[]`)
	_, err = client.GetBlockInfo(context.Background(), mockBlockHash, nil)
	if !errors.Is(err, koios.ErrResponse) {
		t.Errorf("empty response: err = %v, want ErrResponse", err)
	}
}

func TestMockGetBlocksTxs(t *testing.T) {
	client, capture := mockClientRaw(t, mockBlockTxsFixture)
	res, err := client.GetBlocksTxs(context.Background(), []koios.BlockHash{mockBlockHash}, nil)
	mockNoErr(t, err)
	mockExpect(t, capture, "POST", "/block_txs", nil, `{"_block_hashes": ["`+string(mockBlockHash)+`"]}`)
	mockLen(t, "data", res.Data, 1)
	mockEq(t, "block_hash", res.Data[0].BlockHash, mockBlockHash)
	mockEq(t, "tx_hash", res.Data[0].TxHashes, mockTxHash)
	mockEq(t, "epoch_no", res.Data[0].EpochNo, koios.EpochNo(117))
	mockEq(t, "block_height", res.Data[0].BlockHeight, uint(1794506))
	mockEq(t, "block_time", res.Data[0].BlockTime.Unix(), int64(1704757130))
}

func TestMockGetBlockTxs(t *testing.T) {
	client, capture := mockClientRaw(t, mockBlockTxsFixture)
	res, err := client.GetBlockTxs(context.Background(), mockBlockHash, nil)
	mockNoErr(t, err)
	mockExpect(t, capture, "POST", "/block_txs", nil, `{"_block_hashes": ["`+string(mockBlockHash)+`"]}`)
	mockEq(t, "tx_hash", res.Data.TxHashes, mockTxHash)

	client, _ = mockClientRaw(t, `[]`)
	_, err = client.GetBlockTxs(context.Background(), mockBlockHash, nil)
	if !errors.Is(err, koios.ErrNoData) {
		t.Errorf("empty response: err = %v, want ErrNoData", err)
	}
}
