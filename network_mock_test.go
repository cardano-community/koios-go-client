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

func TestMockGetTip(t *testing.T) {
	client, capture := mockClient(t, "tip")
	res, err := client.GetTip(context.Background(), nil)
	mockNoErr(t, err)
	mockExpect(t, capture, "GET", "/tip", nil, "")
	testutils.Equal(t, "Conway", res.Data.Era, "era")
	testutils.Equal(t, koios.Slot(49073930), res.Data.AbsSlot, "abs_slot")
	testutils.Equal(t, koios.BlockNo(1794506), res.Data.BlockNo, "block_no")
	testutils.Equal(t, koios.BlockHash("2fa5178c5be950c7f40d6c74efe9b3dd12c4836dc3f3dd052cd1c2a12edd477f"), res.Data.Hash, "hash")
}

func TestMockGetGenesis(t *testing.T) {
	client, capture := mockClientRaw(t, `[{
		"networkmagic": "764824073", "networkid": "Mainnet", "epochlength": "432000",
		"slotlength": "1", "maxlovelacesupply": "45000000000000000", "systemstart": 1506203091,
		"activeslotcoeff": "0.05", "slotsperkesperiod": "129600", "maxkesrevolutions": "62",
		"securityparam": "2160", "updatequorum": "5",
		"alonzogenesis": "{\"lovelacePerUTxOWord\":34482}"
	}]`)
	res, err := client.GetGenesis(context.Background(), nil)
	mockNoErr(t, err)
	mockExpect(t, capture, "GET", "/genesis", nil, "")
	testutils.Equal(t, "Mainnet", res.Data.NetworkID, "networkid")
	testutils.Equal(t, "432000", res.Data.EpochLength.String(), "epochlength")
	testutils.Equal(t, "0.05", res.Data.ActiveSlotCoeff.String(), "activeslotcoeff")
	testutils.Equal(t, int64(1506203091), res.Data.SystemStart.Unix(), "systemstart")
	testutils.Equal(t, `{"lovelacePerUTxOWord":34482}`, res.Data.AlonzoGenesis, "alonzogenesis")
	alonzo, err := res.Data.AlonzoGenesisMap()
	mockNoErr(t, err)
	testutils.Equal(t, 34482.0, alonzo["lovelacePerUTxOWord"].(float64), "lovelacePerUTxOWord")
}

func TestMockGetTotals(t *testing.T) {
	client, capture := mockClient(t, "totals")
	epoch := koios.EpochNo(294)
	res, err := client.GetTotals(context.Background(), &epoch, nil)
	mockNoErr(t, err)
	mockExpect(t, capture, "GET", "/totals", map[string]string{"_epoch_no": "294"}, "")
	mockLen(t, "data", res.Data, 1)
	got := res.Data[0]
	testutils.Equal(t, "637024173474141", got.Treasury.String(), "treasury")
	testutils.Equal(t, "92010214941", got.Fees.String(), "fees")
	testutils.Equal(t, "3338702000000", got.DepositsStake.String(), "deposits_stake")
	testutils.Equal(t, "0", got.DepositsDRep.String(), "deposits_drep")
	testutils.Equal(t, "0", got.DepositsProposal.String(), "deposits_proposal")
	testutils.Equal(t, "0", got.TreasuryDonation.String(), "treasury_donation")
	testutils.Equal(t, "0", got.TreasuryWithdrawal.String(), "treasury_withdrawal")
	testutils.Equal(t, "0", got.ReservesWithdrawal.String(), "reserves_withdrawal")
}

func TestMockReserveAndTreasuryWithdrawals(t *testing.T) {
	client, capture := mockClient(t, "reserve_withdrawals")
	reserves, err := client.GetReserveWithdrawals(context.Background(), nil)
	mockNoErr(t, err)
	mockExpect(t, capture, "GET", "/reserve_withdrawals", nil, "")
	mockLen(t, "data", reserves.Data, 1)
	testutils.Equal(t, koios.EpochNo(294), reserves.Data[0].EarnedEpoch, "earned_epoch")
	testutils.Equal(t, koios.EpochNo(294), reserves.Data[0].SpendableEpoch, "spendable_epoch")
	testutils.Equal(t, "64328591517480", reserves.Data[0].Amount.String(), "amount")

	client, capture = mockClient(t, "treasury_withdrawals")
	treasury, err := client.GetTreasuryWithdrawals(context.Background(), nil)
	mockNoErr(t, err)
	mockExpect(t, capture, "GET", "/treasury_withdrawals", nil, "")
	mockLen(t, "data", treasury.Data, 1)
	testutils.Equal(t, koios.EpochNo(294), treasury.Data[0].EarnedEpoch, "earned_epoch")
	testutils.Equal(t, koios.EpochNo(294), treasury.Data[0].SpendableEpoch, "spendable_epoch")
}

func TestMockGetEraSummaries(t *testing.T) {
	client, capture := mockClientRaw(t, `[
		{"era": "Byron", "protocol_major": null, "protocol_minor": null, "ledger_protocol": "Classic",
		 "consensus_mechanism": "Ouroboros Classic", "notes": "", "epoch_no": 0,
		 "first_block_time": 1506203091, "first_block_hash": "f0f7892b5c333cffc4b3c4344de48af4cc63f55e44936196f365a9ef2244134f"},
		{"era": "Conway", "protocol_major": 9, "protocol_minor": 0, "ledger_protocol": "Praos",
		 "consensus_mechanism": "Ouroboros Genesis/Praos", "notes": "Chang HF", "epoch_no": 507,
		 "first_block_time": 1506635091, "first_block_hash": "f9dc2a2fc3a2db09a71af007a740261de585afc9e3022b8e30535592ff4dd9e5"}
	]`)
	res, err := client.GetEraSummaries(context.Background(), nil)
	mockNoErr(t, err)
	mockExpect(t, capture, "GET", "/era_summaries", nil, "")
	mockLen(t, "data", res.Data, 2)
	testutils.Assert(t, res.Data[0].ProtocolMajor == nil && res.Data[0].ProtocolMinor == nil,
		"byron protocol version should be nil, got %v.%v", res.Data[0].ProtocolMajor, res.Data[0].ProtocolMinor)
	testutils.Equal(t, "Conway", res.Data[1].Era, "era")
	if !testutils.NotNil(t, res.Data[1].ProtocolMajor, "conway protocol_major is nil") {
		return
	}
	testutils.Equal(t, 9, *res.Data[1].ProtocolMajor, "protocol_major")
	testutils.Equal(t, "Praos", res.Data[1].LedgerProtocol, "ledger_protocol")
	testutils.Equal(t, "Ouroboros Genesis/Praos", res.Data[1].ConsensusMechanism, "consensus_mechanism")
	testutils.Equal(t, "Chang HF", res.Data[1].Notes, "notes")
	testutils.Equal(t, koios.EpochNo(507), res.Data[1].EpochNo, "epoch_no")
	testutils.Equal(t, int64(1506635091), res.Data[1].FirstBlockTime.Unix(), "first_block_time")
	testutils.Equal(t, koios.BlockHash("f9dc2a2fc3a2db09a71af007a740261de585afc9e3022b8e30535592ff4dd9e5"), res.Data[1].FirstBlockHash, "first_block_hash")
}

func TestMockGetCliProtocolParams(t *testing.T) {
	client, capture := mockClientRaw(t, `{"collateralPercentage": 150, "protocolVersion": {"major": 8, "minor": 0}, "txFeeFixed": 155381}`)
	res, err := client.GetCliProtocolParams(context.Background(), nil)
	mockNoErr(t, err)
	mockExpect(t, capture, "GET", "/cli_protocol_params", nil, "")
	mockJSONEq(t, "data", res.Data, `{"collateralPercentage": 150, "protocolVersion": {"major": 8, "minor": 0}, "txFeeFixed": 155381}`)
}
