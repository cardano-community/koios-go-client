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

const mockAddr = koios.Address("addr1qxkfe8s6m8qt5436lec3f0320hrmpppwqgs2gah4360krvyssntpwjcz303mx3h4avg7p29l3zd8u3jyglmewds9ezrqdc3cxp")

func TestMockGetAddressList(t *testing.T) {
	client, capture := mockClient(t, "address_list")
	res, err := client.GetAddressList(context.Background(), nil)
	mockNoErr(t, err)
	mockExpect(t, capture, "GET", "/address_list", nil, "")
	mockLen(t, "data", res.Data, 1)
	a := res.Data[0]
	testutils.Equal(t, mockAddr, a.Address, "address")
	testutils.Equal(t, "60f879af535c02e37bf77fb3b5f51d017229fe47995c37b9aca9e0091c", a.AddressHex, "address_hex")
	testutils.Equal(t, false, a.HasScript, "has_script")
	testutils.Equal(t, koios.PaymentCredential("de3c1c527e8826b9cd2030f88f75fc44cd4ce519b9ded9eb794b3794"), a.PaymentCred, "payment_cred")
	testutils.Equal(t, "e1c865f10d66a2e375242b5ef9f05abc8840d413421982f62c35ce4fbf", a.StakeAddressHex, "stake_address_hex")
}

func TestMockGetAddressOutputs(t *testing.T) {
	client, capture := mockClient(t, "address_outputs")
	res, err := client.GetAddressOutputs(context.Background(), []koios.Address{mockAddr}, 1000, nil)
	mockNoErr(t, err)
	mockExpect(t, capture, "POST", "/address_outputs", nil,
		`{"_addresses": ["`+string(mockAddr)+`"], "_after_block_height": 1000}`)
	mockLen(t, "data", res.Data, 1)
	testutils.Equal(t, mockAddr, res.Data[0].Address, "address")
	testutils.Equal(t, "157832856", res.Data[0].Value.String(), "value")
	testutils.Equal(t, true, res.Data[0].IsSpent, "is_spent")
	testutils.Equal(t, uint64(1794506), res.Data[0].BlockHeight, "block_height")

	client, capture = mockClient(t, "address_outputs")
	_, err = client.GetAddressOutputs(context.Background(), []koios.Address{mockAddr}, 0, nil)
	mockNoErr(t, err)
	mockExpect(t, capture, "POST", "/address_outputs", nil, `{"_addresses": ["`+string(mockAddr)+`"]}`)

	_, err = client.GetAddressOutputs(context.Background(), nil, 0, nil)
	testutils.ErrorIs(t, err, koios.ErrNoAddress)
}

func TestMockGetAddressInfoKeepsResponse(t *testing.T) {
	client, capture := mockClient(t, "address_info")
	res, err := client.GetAddressInfo(context.Background(), mockAddr, nil)
	mockNoErr(t, err)
	mockExpect(t, capture, "POST", "/address_info", nil, `{"_addresses": ["`+string(mockAddr)+`"]}`)
	testutils.Equal(t, 200, res.StatusCode, "status_code")
	testutils.Equal(t, "POST", res.RequestMethod, "request_method")
	if !testutils.NotNil(t, res.Data, "data is nil") {
		return
	}
	testutils.Equal(t, "10723473983", res.Data.Balance.String(), "balance")
	testutils.Equal(t, true, res.Data.ScriptAddress, "script_address")
	mockLen(t, "utxo_set", res.Data.UTxOs, 1)
	testutils.Equal(t, "19029a", res.Data.UTxOs[0].InlineDatum.Bytes, "inline_datum.bytes")
}

func TestMockGetAddressUTxOs(t *testing.T) {
	client, capture := mockClient(t, "address_utxos")
	res, err := client.GetAddressUTxOs(context.Background(), []koios.Address{mockAddr}, true, nil)
	mockNoErr(t, err)
	mockExpect(t, capture, "POST", "/address_utxos", nil, `{"_addresses": ["`+string(mockAddr)+`"], "_extended": true}`)
	mockLen(t, "data", res.Data, 1)
	testutils.Equal(t, koios.Address("stake1u8yxtugdv63wxafy9d00nuz6hjyyp4qnggvc9a3vxh8yl0ckml2uz"), res.Data[0].StakeAddress, "stake_address")
	testutils.Equal(t, koios.PaymentCredential("de3c1c527e8826b9cd2030f88f75fc44cd4ce519b9ded9eb794b3794"), res.Data[0].PaymentCred, "payment_cred")
	mockLen(t, "asset_list", res.Data[0].AssetList, 1)
}
