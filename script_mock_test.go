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

const mockScript = koios.ScriptHash("bfa7ffa9b2e164873db6ac6d0528c82e212963bc62e10fd1d81da4af")

func TestMockGetScriptRedeemers(t *testing.T) {
	client, capture := mockClientRaw(t, `[{"script_hash": "`+string(mockScript)+`", "redeemers": [{
		"tx_hash": "f144a8264acf4bdfe2e1241170969c930d64ab6b0996a4a45237b623f1dd670e", "tx_index": 0,
		"unit_mem": "520448", "unit_steps": 211535239, "fee": "45282", "purpose": "spend",
		"datum_hash": "5a595ce795815e81d22a1a522cf3987d546dc5bb016de61b002edd63a5413ec4",
		"datum_value": {"int": 666}}]}]`)
	res, err := client.GetScriptRedeemers(context.Background(), mockScript, nil)
	mockNoErr(t, err)
	mockExpect(t, capture, "GET", "/script_redeemers", map[string]string{"_script_hash": string(mockScript)}, "")
	if !testutils.NotNil(t, res.Data, "data is nil") {
		return
	}
	mockLen(t, "redeemers", res.Data.Redeemers, 1)
	r := res.Data.Redeemers[0]
	testutils.Equal(t, "520448", r.UnitMem.String(), "unit_mem")
	testutils.Equal(t, "211535239", r.UnitSteps.String(), "unit_steps")
	testutils.Equal(t, "45282", r.Fee.String(), "fee")
	testutils.Equal(t, "spend", r.Purpose, "purpose")
	mockJSONEq(t, "datum_value", r.DatumValue, `{"int": 666}`)
}

func TestMockGetScriptRedeemersNoSingleResult(t *testing.T) {
	one := `{"script_hash": "` + string(mockScript) + `", "redeemers": []}`
	for name, body := range map[string]string{
		"empty": `[]`,
		"many":  `[` + one + `,` + one + `]`,
	} {
		t.Run(name, func(t *testing.T) {
			client, _ := mockClientRaw(t, body)
			res, err := client.GetScriptRedeemers(context.Background(), mockScript, nil)
			testutils.ErrorIs(t, err, koios.ErrNoData)
			testutils.Assert(t, res.Data == nil, "data must be nil on error")
		})
	}
}

func TestMockGetScriptInfo(t *testing.T) {
	client, capture := mockClient(t, "script_info")
	res, err := client.GetScriptInfo(context.Background(), []koios.ScriptHash{mockScript}, nil)
	mockNoErr(t, err)
	mockExpect(t, capture, "POST", "/script_info", nil, `{"_script_hashes": ["`+string(mockScript)+`"]}`)
	mockLen(t, "data", res.Data, 1)
	testutils.Equal(t, mockScript, res.Data[0].ScriptHash, "script_hash")
	testutils.Equal(t, "plutusV1", res.Data[0].Type, "type")
	testutils.Equal(t, koios.TxHash("255f061502ad83230351fbcf2d9fade1b5d118d332f92c9861075010a1fe3fbe"), res.Data[0].CreationTxHash, "creation_tx_hash")
	testutils.Equal(t, uint(2039), res.Data[0].Size, "size")
}

func TestMockGetReferenceScriptUTxOs(t *testing.T) {
	client, capture := mockClient(t, "reference_script_utxos")
	res, err := client.GetReferenceScriptUTxOs(context.Background(), []koios.ScriptHash{mockScript}, nil)
	mockNoErr(t, err)
	mockExpect(t, capture, "POST", "/reference_script_utxos", nil, `{"_script_hashes": ["`+string(mockScript)+`"]}`)
	mockLen(t, "data", res.Data, 1)
	testutils.Equal(t, mockScript, res.Data[0].ScriptHash, "script_hash")
	testutils.Equal(t, koios.TxHash("f144a8264acf4bdfe2e1241170969c930d64ab6b0996a4a45237b623f1dd670e"), res.Data[0].TxHash, "tx_hash")
	testutils.Equal(t, 0, res.Data[0].TxIndex, "tx_index")

	_, err = client.GetReferenceScriptUTxOs(context.Background(), nil, nil)
	testutils.ErrorIs(t, err, koios.ErrNoScriptHash)
}

func TestMockGetScriptUtxos(t *testing.T) {
	client, capture := mockClient(t, "script_utxos")
	res, err := client.GetScriptUtxos(context.Background(), mockScript, true, nil)
	mockNoErr(t, err)
	mockExpect(t, capture, "GET", "/script_utxos", map[string]string{"_script_hash": string(mockScript), "_extended": "true"}, "")
	mockLen(t, "data", res.Data, 1)
	testutils.Equal(t, mockStake, res.Data[0].StakeAddress, "stake_address")
	testutils.Equal(t, "plutusV1", res.Data[0].ReferenceScript.Type, "reference_script.type")
}
