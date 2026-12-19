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

func TestMockGetEpochInfo(t *testing.T) {
	client, capture := mockClient(t, "epoch_info")
	res, err := client.GetEpochInfo(context.Background(), 294, true, nil)
	mockNoErr(t, err)
	mockExpect(t, capture, "GET", "/epoch_info", map[string]string{
		"order":               "epoch_no.desc",
		"_epoch_no":           "294",
		"_include_next_epoch": "true",
	}, "")
	mockLen(t, "data", res.Data, 1)
	testutils.Equal(t, "Conway", res.Data[0].Era, "era")
	testutils.Equal(t, "15432725054364942", res.Data[0].OutSum.String(), "out_sum")
	testutils.Equal(t, "23395112387185880", res.Data[0].ActiveStake.String(), "active_stake")
	testutils.Equal(t, 17321, res.Data[0].BlkCount, "blk_count")
}

func TestMockGetEpochParams(t *testing.T) {
	client, capture := mockClient(t, "epoch_params")
	res, err := client.GetEpochParams(context.Background(), 294, nil)
	mockNoErr(t, err)
	mockExpect(t, capture, "GET", "/epoch_params", map[string]string{"_epoch_no": "294"}, "")
	mockLen(t, "data", res.Data, 1)
	p := res.Data[0]
	testutils.Equal(t, "Conway", p.Era, "era")
	testutils.Equal(t, "44", p.MinFeeA.String(), "min_fee_a")
	testutils.Equal(t, int64(10000000), p.MaxTxExMem, "max_tx_ex_mem")
	testutils.Equal(t, int64(10000000000), p.MaxTxExSteps, "max_tx_ex_steps")
	testutils.Equal(t, int64(40000000000), p.MaxBlockExSteps, "max_block_ex_steps")
	testutils.Equal(t, int64(5000), p.MaxValSize, "max_val_size")
	testutils.Equal(t, "0.0577", p.PriceMem.String(), "price_mem")
	testutils.Equal(t, 0.6, p.PvtMotionNoConfidence, "pvt_motion_no_confidence")
	testutils.Equal(t, 0.65, p.PvtCommitteeNormal, "pvt_committee_normal")
	testutils.Equal(t, 0.65, p.PvtCommitteeNoConfidence, "pvt_committee_no_confidence")
	testutils.Equal(t, 0.51, p.PvtHardForkInitiation, "pvt_hard_fork_initiation")
	testutils.Equal(t, 0.67, p.DvtMotionNoConfidence, "dvt_motion_no_confidence")
	testutils.Equal(t, 0.67, p.DvtCommitteeNormal, "dvt_committee_normal")
	testutils.Equal(t, 0.65, p.DvtCommitteeNoConfidence, "dvt_committee_no_confidence")
	testutils.Equal(t, 0.75, p.DvtUpdateToConstitution, "dvt_update_to_constitution")
	testutils.Equal(t, 0.6, p.DvtHardForkInitiation, "dvt_hard_fork_initiation")
	testutils.Equal(t, 0.67, p.DvtPPNetworkGroup, "dvt_p_p_network_group")
	testutils.Equal(t, 0.67, p.DvtPPEconomicGroup, "dvt_p_p_economic_group")
	testutils.Equal(t, 0.67, p.DvtPPTechnicalGroup, "dvt_p_p_technical_group")
	testutils.Equal(t, 0.75, p.DvtPPGovGroup, "dvt_p_p_gov_group")
	testutils.Equal(t, 0.67, p.DvtTreasuryWithdrawal, "dvt_treasury_withdrawal")
	testutils.Equal(t, 5, p.CommitteeMinSize, "committee_min_size")
	testutils.Equal(t, 146, p.CommitteeMaxTermLength, "committee_max_term_length")
	testutils.Equal(t, 14, p.GovActionLifetime, "gov_action_lifetime")
	testutils.Equal(t, "100000000000", p.GovActionDeposit.String(), "gov_action_deposit")
	testutils.Equal(t, "500000000", p.DrepDeposit.String(), "drep_deposit")
	testutils.Equal(t, 20, p.DrepActivity, "drep_activity")
	testutils.Equal(t, 0.6, p.PvtppSecurityGroup, "pvtpp_security_group")
	testutils.Equal(t, 15.0, p.MinFeeRefScriptCostPerByte, "min_fee_ref_script_cost_per_byte")
}

func TestMockGetEpochBlockProtocols(t *testing.T) {
	client, capture := mockClient(t, "epoch_block_protocols")
	res, err := client.GetEpochBlockProtocols(context.Background(), koios.EpochNo(294), nil)
	mockNoErr(t, err)
	mockExpect(t, capture, "GET", "/epoch_block_protocols", map[string]string{"_epoch_no": "294"}, "")
	mockLen(t, "data", res.Data, 1)
	testutils.Equal(t, "Conway", res.Data[0].Era, "era")
	testutils.Equal(t, 6, res.Data[0].ProtoMajor, "proto_major")
	testutils.Equal(t, 2183, res.Data[0].Blocks, "blocks")
}
