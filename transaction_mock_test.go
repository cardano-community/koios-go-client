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

const mockTxHash = koios.TxHash("f144a8264acf4bdfe2e1241170969c930d64ab6b0996a4a45237b623f1dd670e")

func TestMockGetTxInfo(t *testing.T) {
	client, capture := mockClient(t, "tx_info")
	flags := &koios.TxInfoFlags{Inputs: true, Scripts: true, Governance: true}
	res, err := client.GetTxInfo(context.Background(), []koios.TxHash{mockTxHash}, flags, nil)
	mockNoErr(t, err)
	mockExpect(t, capture, "POST", "/tx_info", nil,
		`{"_tx_hashes": ["`+string(mockTxHash)+`"], "_inputs": true, "_scripts": true, "_governance": true}`)
	mockLen(t, "data", res.Data, 1)
	tx := res.Data[0]
	testutils.Equal(t, mockTxHash, tx.TxHash, "tx_hash")
	testutils.Equal(t, "0", tx.TreasuryDonation.String(), "treasury_donation")
	if !testutils.Assert(t, tx.InvalidBefore != nil && tx.InvalidAfter != nil, "invalid_before/invalid_after must be set") {
		return
	}
	testutils.Equal(t, koios.Slot(42331172), *tx.InvalidBefore, "invalid_before")
	testutils.Equal(t, koios.Slot(42332172), *tx.InvalidAfter, "invalid_after")

	mockLen(t, "inputs", tx.Inputs, 1)
	in := tx.Inputs[0]
	testutils.Equal(t, koios.PaymentCredential("de3c1c527e8826b9cd2030f88f75fc44cd4ce519b9ded9eb794b3794"), in.PaymentAddr.Cred, "payment_addr.cred")
	testutils.Equal(t, koios.Address("stake1u8yxtugdv63wxafy9d00nuz6hjyyp4qnggvc9a3vxh8yl0ckml2uz"), in.StakeAddress, "stake_addr")
	testutils.Equal(t, "157832856", in.Value.String(), "value")
	if !testutils.Assert(t, in.InlineDatum != nil && in.ReferenceScript != nil, "inline_datum and reference_script must be set") {
		return
	}
	testutils.Equal(t, "19029a", in.InlineDatum.Bytes, "inline_datum.bytes")
	mockJSONEq(t, "inline_datum.value", in.InlineDatum.Value, `{"int": 666}`)
	testutils.Equal(t, "plutusV1", in.ReferenceScript.Type, "reference_script.type")
	testutils.Equal(t, uint(14), in.ReferenceScript.Size, "reference_script.size")
	mockLen(t, "asset_list", in.AssetList, 1)
	testutils.Equal(t, koios.AssetFingerprint("asset1ua6pz3yd5mdka946z8jw2fld3f8d0mmxt75gv9"), in.AssetList[0].Fingerprint, "asset_list.fingerprint")

	mockLen(t, "collateral_inputs", tx.CollateralInputs, 1)
	if !testutils.NotNil(t, tx.CollateralOutput, "collateral_output must be set") {
		return
	}
	testutils.Equal(t, 0, tx.CollateralOutput.TxIndex, "collateral_output.tx_index")
	if !testutils.Assert(t, len(tx.CollateralOutput.AssetList) != 0 && tx.CollateralOutput.AssetList[0] == '"',
		"collateral_output.asset_list must be kept as the raw string, got %s", tx.CollateralOutput.AssetList) {
		return
	}
	mockLen(t, "reference_inputs", tx.ReferenceInputs, 1)
	mockLen(t, "outputs", tx.Outputs, 1)
	mockLen(t, "withdrawals", tx.Withdrawals, 1)
	testutils.Equal(t, "9845162", tx.Withdrawals[0].Amount.String(), "withdrawal amount")

	mockLen(t, "native_scripts", tx.NativeScripts, 1)
	testutils.Equal(t, koios.ScriptHash("bfa7ffa9b2e164873db6ac6d0528c82e212963bc62e10fd1d81da4af"), tx.NativeScripts[0].ScriptHash, "native script hash")
	testutils.NotEqual(t, 0, len(tx.NativeScripts[0].ScriptJSON), "native script_json is empty")

	mockLen(t, "plutus_contracts", tx.PlutusContracts, 1)
	pc := tx.PlutusContracts[0]
	if !testutils.NotNil(t, pc.SpendsInput, "spends_input must be set") {
		return
	}
	testutils.Equal(t, mockTxHash, pc.SpendsInput.TxHash, "spends_input.tx_hash")
	testutils.Equal(t, "spend", pc.Input.Redeemer.Purpose, "redeemer purpose")
	testutils.Equal(t, "520448", pc.Input.Redeemer.Unit.Mem.String(), "redeemer unit mem")
	testutils.Equal(t, "211535239", pc.Input.Redeemer.Unit.Steps.String(), "redeemer unit steps")

	mockLen(t, "voting_procedures", tx.VotingProcedures, 1)
	testutils.Equal(t, "DRep", tx.VotingProcedures[0].VoterRole, "voter_role")
	testutils.Equal(t, "Yes", tx.VotingProcedures[0].Vote, "vote")
	mockLen(t, "proposal_procedures", tx.ProposalProcedures, 1)
	testutils.Equal(t, "ParameterChange", tx.ProposalProcedures[0].Type, "proposal type")
	testutils.Equal(t, "500000000", tx.ProposalProcedures[0].Deposit.String(), "proposal deposit")
	testutils.Nil(t, tx.ProposalProcedures[0].Expiration, "expiration must be nil")

	client, capture = mockClient(t, "tx_info")
	_, err = client.GetTxInfo(context.Background(), []koios.TxHash{mockTxHash}, nil, nil)
	mockNoErr(t, err)
	mockExpect(t, capture, "POST", "/tx_info", nil, `{"_tx_hashes": ["`+string(mockTxHash)+`"]}`)

	_, err = client.GetTxInfo(context.Background(), nil, nil, nil)
	testutils.ErrorIs(t, err, koios.ErrNoTxHash)
}

func TestMockGetUTxOInfo(t *testing.T) {
	client, capture := mockClient(t, "utxo_info")
	res, err := client.GetUTxOInfo(context.Background(), []koios.UTxORef{koios.UTxORef(string(mockTxHash) + "#0")}, true, nil)
	mockNoErr(t, err)
	mockExpect(t, capture, "POST", "/utxo_info", nil, `{"_utxo_refs": ["`+string(mockTxHash)+`#0"], "_extended": true}`)
	mockLen(t, "data", res.Data, 1)
	u := res.Data[0]
	testutils.Equal(t, mockTxHash, u.TxHash, "tx_hash")
	testutils.Equal(t, koios.Address("addr1qxkfe8s6m8qt5436lec3f0320hrmpppwqgs2gah4360krvyssntpwjcz303mx3h4avg7p29l3zd8u3jyglmewds9ezrqdc3cxp"), u.Address, "address")
	testutils.Equal(t, koios.Address("stake1u8yxtugdv63wxafy9d00nuz6hjyyp4qnggvc9a3vxh8yl0ckml2uz"), u.StakeAddress, "stake_address")
	testutils.Equal(t, koios.PaymentCredential("de3c1c527e8826b9cd2030f88f75fc44cd4ce519b9ded9eb794b3794"), u.PaymentCred, "payment_cred")
	testutils.Equal(t, int64(1704757130), u.BlockTime.Unix(), "block_time")
	testutils.Equal(t, koios.DatumHash("5a595ce795815e81d22a1a522cf3987d546dc5bb016de61b002edd63a5413ec4"), u.DatumHash, "datum_hash")
	testutils.Equal(t, true, u.IsSpent, "is_spent")
	if !testutils.Assert(t, u.InlineDatum != nil && u.ReferenceScript != nil, "inline_datum and reference_script must be set") {
		return
	}
	testutils.Equal(t, "19029a", u.InlineDatum.Bytes, "inline_datum.bytes")
	testutils.Equal(t, koios.ScriptHash("67f33146617a5e61936081db3b2117cbf59bd2123748f58ac9678656"), u.ReferenceScript.Hash, "reference_script.hash")
	testutils.Equal(t, "4e4d01000033222220051200120011", u.ReferenceScript.Bytes, "reference_script.bytes")
}

func TestMockGetTxCbor(t *testing.T) {
	client, capture := mockClientRaw(t, `[{
		"tx_hash": "f144a8264acf4bdfe2e1241170969c930d64ab6b0996a4a45237b623f1dd670e",
		"block_hash": "2fa5178c5be950c7f40d6c74efe9b3dd12c4836dc3f3dd052cd1c2a12edd477f",
		"block_height": 1794506, "epoch_no": 117, "absolute_slot": 49073930,
		"tx_timestamp": 1704757130, "cbor": "84a40081825820", "valid_contract": false
	}]`)
	res, err := client.GetTxCbor(context.Background(), []koios.TxHash{mockTxHash}, nil)
	mockNoErr(t, err)
	mockExpect(t, capture, "POST", "/tx_cbor", nil, `{"_tx_hashes": ["`+string(mockTxHash)+`"]}`)
	mockLen(t, "data", res.Data, 1)
	testutils.Equal(t, "84a40081825820", res.Data[0].Cbor, "cbor")
	if testutils.NotNil(t, res.Data[0].ValidContract, "valid_contract must be set") {
		testutils.Equal(t, false, *res.Data[0].ValidContract, "valid_contract")
	}
	testutils.Equal(t, uint64(1794506), res.Data[0].BlockHeight, "block_height")

	_, err = client.GetTxCbor(context.Background(), nil, nil)
	testutils.ErrorIs(t, err, koios.ErrNoTxHash)
}

func TestMockGetTxByMetalabel(t *testing.T) {
	client, capture := mockClient(t, "tx_by_metalabel")
	res, err := client.GetTxByMetalabel(context.Background(), 721, 1000, nil)
	mockNoErr(t, err)
	mockExpect(t, capture, "GET", "/tx_by_metalabel", map[string]string{"_label": "721", "_after_block_height": "1000"}, "")
	mockLen(t, "data", res.Data, 1)
	testutils.Equal(t, mockTxHash, res.Data[0].TxHash, "tx_hash")
	testutils.Equal(t, koios.Slot(49073930), res.Data[0].AbsoluteSlot, "absolute_slot")
	testutils.Equal(t, int64(1704757130), res.Data[0].TxTimestamp.Unix(), "tx_timestamp")

	client, capture = mockClient(t, "tx_by_metalabel")
	_, err = client.GetTxByMetalabel(context.Background(), 674, 0, nil)
	mockNoErr(t, err)
	mockExpect(t, capture, "GET", "/tx_by_metalabel", map[string]string{"_label": "674"}, "")
}

func TestMockGetTxOutsEpoch(t *testing.T) {
	client, capture := mockClient(t, "tx_outs_epoch")
	res, err := client.GetTxOutsEpoch(context.Background(), 117, nil)
	mockNoErr(t, err)
	mockExpect(t, capture, "GET", "/tx_outs_epoch", map[string]string{"_epoch_no": "117"}, "")
	mockLen(t, "data", res.Data, 1)
	o := res.Data[0]
	testutils.Equal(t, 0, o.TxIndex, "tx_index")
	testutils.Equal(t, "157832856", o.Value.String(), "value")
	testutils.Equal(t, koios.Address("stake1u8yxtugdv63wxafy9d00nuz6hjyyp4qnggvc9a3vxh8yl0ckml2uz"), o.StakeAddress, "stake_address")
	testutils.Equal(t, true, o.IsSpent, "is_spent")
}

func TestMockGetTxUTxOs(t *testing.T) {
	client, capture := mockClient(t, "tx_utxos")
	res, err := client.GetTxUTxOs(context.Background(), []koios.TxHash{mockTxHash}, nil)
	mockNoErr(t, err)
	mockExpect(t, capture, "POST", "/tx_utxos", nil, `{"_tx_hashes": ["`+string(mockTxHash)+`"]}`)
	mockLen(t, "data", res.Data, 1)
	testutils.Equal(t, mockTxHash, res.Data[0].TxHash, "tx_hash")
	mockLen(t, "inputs", res.Data[0].Inputs, 1)
	mockLen(t, "outputs", res.Data[0].Outputs, 1)
	testutils.Equal(t, koios.PaymentCredential("de3c1c527e8826b9cd2030f88f75fc44cd4ce519b9ded9eb794b3794"), res.Data[0].Inputs[0].PaymentAddr.Cred, "input cred")
}

func TestMockGetTxStatus(t *testing.T) {
	client, capture := mockClientRaw(t, `[
		{"tx_hash": "f144a8264acf4bdfe2e1241170969c930d64ab6b0996a4a45237b623f1dd670e", "num_confirmations": 17},
		{"tx_hash": "0b8ba3bed976fa4913f19adc9f6dd9063138db5b4dd29cecde369456b5155e94", "num_confirmations": null}
	]`)
	res, err := client.GetTxStatus(context.Background(), []koios.TxHash{mockTxHash}, nil)
	mockNoErr(t, err)
	mockExpect(t, capture, "POST", "/tx_status", nil, `{"_tx_hashes": ["`+string(mockTxHash)+`"]}`)
	mockLen(t, "data", res.Data, 2)
	if !testutils.NotNil(t, res.Data[0].Confirmations, "confirmations must be set") {
		return
	}
	testutils.Equal(t, uint64(17), *res.Data[0].Confirmations, "confirmations")
	testutils.Nil(t, res.Data[1].Confirmations, "confirmations must be nil")
}

func TestMockGetTxCborWithoutValidContract(t *testing.T) {
	client, _ := mockClientRaw(t, `[{
		"tx_hash": "f144a8264acf4bdfe2e1241170969c930d64ab6b0996a4a45237b623f1dd670e",
		"block_hash": "2fa5178c5be950c7f40d6c74efe9b3dd12c4836dc3f3dd052cd1c2a12edd477f",
		"block_height": 1794506, "epoch_no": 117, "absolute_slot": 49073930,
		"tx_timestamp": 1704757130, "cbor": "84a40081825820"
	}]`)
	res, err := client.GetTxCbor(context.Background(), []koios.TxHash{mockTxHash}, nil)
	mockNoErr(t, err)
	mockLen(t, "data", res.Data, 1)
	testutils.Nil(t, res.Data[0].ValidContract, "valid_contract must be nil when the server omits it")
}
