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

const mockBlockHash = koios.BlockHash("2fa5178c5be950c7f40d6c74efe9b3dd12c4836dc3f3dd052cd1c2a12edd477f")

func TestMockGetBlockInfos(t *testing.T) {
	client, capture := mockClient(t, "block_info")
	res, err := client.GetBlockInfos(context.Background(), []koios.BlockHash{mockBlockHash}, nil)
	mockNoErr(t, err)
	mockExpect(t, capture, "POST", "/block_info", nil, `{"_block_hashes": ["`+string(mockBlockHash)+`"]}`)
	mockLen(t, "data", res.Data, 1)
	b := res.Data[0]
	testutils.Equal(t, "Conway", b.Era, "era")
	testutils.Equal(t, koios.EpochNo(117), b.EpochNo, "epoch_no")
	testutils.Equal(t, 1794506, b.Height, "height")
	testutils.Equal(t, "pool13m26ky08vz205232k20u8ft5nrg8u68klhn0xfsk9m4gsqsc44v", b.Pool, "pool")
	testutils.Equal(t, "2346834", b.TotalFees.String(), "total_fees")
	testutils.Equal(t, 664275, b.Confirmations, "confirmations")
}

func TestMockGetBlockTxCbor(t *testing.T) {
	client, capture := mockClientRaw(t, `[{
		"tx_hash": "f144a8264acf4bdfe2e1241170969c930d64ab6b0996a4a45237b623f1dd670e",
		"block_hash": "2fa5178c5be950c7f40d6c74efe9b3dd12c4836dc3f3dd052cd1c2a12edd477f",
		"block_height": 1794506, "epoch_no": 117, "absolute_slot": 49073930,
		"tx_timestamp": 1704757130, "cbor": "84a40081825820", "valid_contract": true
	}]`)
	res, err := client.GetBlockTxCbor(context.Background(), []koios.BlockHash{mockBlockHash}, nil)
	mockNoErr(t, err)
	mockExpect(t, capture, "POST", "/block_tx_cbor", nil, `{"_block_hashes": ["`+string(mockBlockHash)+`"]}`)
	mockLen(t, "data", res.Data, 1)
	testutils.Equal(t, koios.TxHash("f144a8264acf4bdfe2e1241170969c930d64ab6b0996a4a45237b623f1dd670e"), res.Data[0].TxHash, "tx_hash")
	testutils.Equal(t, mockBlockHash, res.Data[0].BlockHash, "block_hash")
	testutils.Equal(t, koios.Slot(49073930), res.Data[0].AbsoluteSlot, "absolute_slot")
	testutils.Equal(t, int64(1704757130), res.Data[0].TxTimestamp.Unix(), "tx_timestamp")
	testutils.Equal(t, "84a40081825820", res.Data[0].Cbor, "cbor")
	if testutils.NotNil(t, res.Data[0].ValidContract, "valid_contract must be set") {
		testutils.Equal(t, true, *res.Data[0].ValidContract, "valid_contract")
	}

	_, err = client.GetBlockTxCbor(context.Background(), nil, nil)
	testutils.ErrorIs(t, err, koios.ErrNoBlockHash)
}

func TestMockGetBlockTxInfo(t *testing.T) {
	client, capture := mockClient(t, "block_tx_info")
	flags := &koios.TxInfoFlags{Inputs: true, Metadata: true, Governance: true}
	res, err := client.GetBlockTxInfo(context.Background(), []koios.BlockHash{mockBlockHash}, flags, nil)
	mockNoErr(t, err)
	mockExpect(t, capture, "POST", "/block_tx_info", nil,
		`{"_block_hashes": ["`+string(mockBlockHash)+`"], "_inputs": true, "_metadata": true}`)
	mockLen(t, "data", res.Data, 1)
	tx := res.Data[0]
	testutils.Equal(t, koios.TxHash("f144a8264acf4bdfe2e1241170969c930d64ab6b0996a4a45237b623f1dd670e"), tx.TxHash, "tx_hash")
	testutils.Equal(t, 391, tx.TxSize, "tx_size")
	testutils.Equal(t, "0", tx.TreasuryDonation.String(), "treasury_donation")
	mockLen(t, "outputs", tx.Outputs, 1)
	testutils.Equal(t, koios.PaymentCredential("de3c1c527e8826b9cd2030f88f75fc44cd4ce519b9ded9eb794b3794"), tx.Outputs[0].PaymentAddr.Cred, "payment cred")

	client, capture = mockClient(t, "block_tx_info")
	_, err = client.GetBlockTxInfo(context.Background(), []koios.BlockHash{mockBlockHash}, nil, nil)
	mockNoErr(t, err)
	mockExpect(t, capture, "POST", "/block_tx_info", nil, `{"_block_hashes": ["`+string(mockBlockHash)+`"]}`)
}
