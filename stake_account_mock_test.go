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

const mockStake = koios.Address("stake1u8yxtugdv63wxafy9d00nuz6hjyyp4qnggvc9a3vxh8yl0ckml2uz")

func TestMockGetAccountList(t *testing.T) {
	client, capture := mockClient(t, "account_list")
	res, err := client.GetAccountList(context.Background(), nil)
	mockNoErr(t, err)
	mockExpect(t, capture, "GET", "/account_list", nil, "")
	mockLen(t, "data", res.Data, 1)
	testutils.Equal(t, mockStake, res.Data[0].StakeAddress, "stake_address")
	testutils.Equal(t, "e1c865f10d66a2e375242b5ef9f05abc8840d413421982f62c35ce4fbf", res.Data[0].StakeAddressHex, "stake_address_hex")
	testutils.Equal(t, koios.ScriptHash("bf357f5de69e4aad71954bebd64357a4813ea5233df12fce4a9de582"), res.Data[0].ScriptHash, "script_hash")
}

func TestMockGetAccountInfo(t *testing.T) {
	for name, call := range map[string]func(*koios.Client) (*koios.AccountsInfoResponse, error){
		"account_info": func(c *koios.Client) (*koios.AccountsInfoResponse, error) {
			return c.GetAccountInfo(context.Background(), []koios.Address{mockStake}, nil)
		},
		"account_info_cached": func(c *koios.Client) (*koios.AccountsInfoResponse, error) {
			return c.GetAccountInfoCached(context.Background(), []koios.Address{mockStake}, nil)
		},
	} {
		t.Run(name, func(t *testing.T) {
			client, capture := mockClient(t, name)
			res, err := call(client)
			mockNoErr(t, err)
			mockExpect(t, capture, "POST", "/"+name, nil, `{"_stake_addresses": ["`+string(mockStake)+`"]}`)
			mockLen(t, "data", res.Data, 1)
			a := res.Data[0]
			testutils.Equal(t, "registered", a.Status, "status")
			if !testutils.Assert(t, a.DelegatedDRep != nil && a.DelegatedPool != nil, "delegated_drep and delegated_pool must be set") {
				return
			}
			testutils.Equal(t, "drep1yfhyq6tztjksqqpd5lglc3zr2tn8vylgjh9xzz7n2p4l4lgk3qam3", *a.DelegatedDRep, "delegated_drep")
			testutils.Equal(t, koios.PoolID("pool155efqn9xpcf73pphkk88cmlkdwx4ulkg606tne970qswczg3asc"), *a.DelegatedPool, "delegated_pool")
			testutils.Equal(t, "207116800428", a.TotalBalance.String(), "total_balance")
			testutils.Equal(t, "2000000", a.Deposit.String(), "deposit")
			testutils.Equal(t, "0", a.ProposalRefund.String(), "proposal_refund")
		})
	}

	client, _ := mockClientRaw(t, `[{"stake_address": "`+string(mockStake)+`", "status": "not registered",
		"delegated_drep": null, "delegated_pool": null, "total_balance": "0", "utxo": "0", "rewards": "0",
		"withdrawals": "0", "rewards_available": "0", "deposit": "0", "reserves": "0", "treasury": "0",
		"proposal_refund": "125000000000"}]`)
	res, err := client.GetAccountInfo(context.Background(), []koios.Address{mockStake}, nil)
	mockNoErr(t, err)
	testutils.Nil(t, res.Data[0].DelegatedDRep, "null delegations must decode to nil")
	testutils.Nil(t, res.Data[0].DelegatedPool, "null delegations must decode to nil")
	testutils.Equal(t, "125000000000", res.Data[0].ProposalRefund.String(), "proposal_refund")
}

func TestMockGetAccountTxs(t *testing.T) {
	client, capture := mockClient(t, "account_txs")
	res, err := client.GetAccountTxs(context.Background(), mockStake, 1000, nil)
	mockNoErr(t, err)
	mockExpect(t, capture, "GET", "/account_txs", map[string]string{
		"_stake_address":      string(mockStake),
		"_after_block_height": "1000",
	}, "")
	mockLen(t, "data", res.Data, 1)
	testutils.Equal(t, koios.TxHash("f144a8264acf4bdfe2e1241170969c930d64ab6b0996a4a45237b623f1dd670e"), res.Data[0].TxHash, "tx_hash")
}

func TestMockGetAccountHistory(t *testing.T) {
	client, capture := mockClient(t, "account_history")
	res, err := client.GetAccountHistory(context.Background(), []koios.Address{mockStake}, nil)
	mockNoErr(t, err)
	mockExpect(t, capture, "POST", "/account_history", nil, `{"_stake_addresses": ["`+string(mockStake)+`"]}`)
	mockLen(t, "data", res.Data, 1)
	mockLen(t, "history", res.Data[0].History, 1)
}

func TestMockGetAccountRewardHistory(t *testing.T) {
	client, capture := mockClient(t, "account_reward_history")
	res, err := client.GetAccountRewardHistory(context.Background(), []koios.Address{mockStake}, mockEpochPtr(294), nil)
	mockNoErr(t, err)
	mockExpect(t, capture, "POST", "/account_reward_history", nil,
		`{"_stake_addresses": ["`+string(mockStake)+`"], "_epoch_no": 294}`)
	mockLen(t, "data", res.Data, 1)
	r := res.Data[0]
	testutils.Equal(t, mockStake, r.StakeAddress, "stake_address")
	testutils.Equal(t, koios.EpochNo(294), r.EarnedEpoch, "earned_epoch")
	testutils.Equal(t, koios.EpochNo(294), r.SpendableEpoch, "spendable_epoch")
	testutils.Equal(t, "member", r.Type, "type")
	testutils.Equal(t, koios.PoolID("pool155efqn9xpcf73pphkk88cmlkdwx4ulkg606tne970qswczg3asc"), r.PoolIDBech32, "pool_id_bech32")

	client, capture = mockClient(t, "account_reward_history")
	_, err = client.GetAccountRewardHistory(context.Background(), []koios.Address{mockStake}, nil, nil)
	mockNoErr(t, err)
	mockExpect(t, capture, "POST", "/account_reward_history", nil, `{"_stake_addresses": ["`+string(mockStake)+`"]}`)
}

func TestMockGetAccountUpdateHistory(t *testing.T) {
	client, capture := mockClient(t, "account_update_history")
	res, err := client.GetAccountUpdateHistory(context.Background(), []koios.Address{mockStake}, nil)
	mockNoErr(t, err)
	mockExpect(t, capture, "POST", "/account_update_history", nil, `{"_stake_addresses": ["`+string(mockStake)+`"]}`)
	mockLen(t, "data", res.Data, 1)
	u := res.Data[0]
	testutils.Equal(t, mockStake, u.StakeAddress, "stake_address")
	testutils.Equal(t, "registration", u.ActionType, "action_type")
	testutils.Equal(t, koios.Slot(171530), u.EpochSlot, "epoch_slot")
	testutils.Equal(t, koios.Slot(49073930), u.AbsoluteSlot, "absolute_slot")
	testutils.Equal(t, int64(1704757130), u.BlockTime.Unix(), "block_time")
}

func TestMockGetAccountStakeHistory(t *testing.T) {
	client, capture := mockClient(t, "account_stake_history")
	res, err := client.GetAccountStakeHistory(context.Background(), []koios.Address{mockStake}, nil)
	mockNoErr(t, err)
	mockExpect(t, capture, "POST", "/account_stake_history", nil, `{"_stake_addresses": ["`+string(mockStake)+`"]}`)
	mockLen(t, "data", res.Data, 1)
	testutils.Equal(t, koios.PoolID("pool1z5uqdk7dzdxaae5633fqfcu2eqzy3a3rgtuvy087fdld7yws0xt"), res.Data[0].PoolIDBech32, "pool_id_bech32")
	testutils.Equal(t, koios.EpochNo(301), res.Data[0].EpochNo, "epoch_no")
	testutils.Equal(t, "682334162", res.Data[0].ActiveStake.String(), "active_stake")
}

func TestMockGetAccountRewards(t *testing.T) {
	client, capture := mockClientRaw(t, `[]`)
	_, err := client.GetAccountRewards(context.Background(), []koios.Address{mockStake}, mockEpochPtr(0), nil)
	mockNoErr(t, err)
	mockExpect(t, capture, "POST", "/account_rewards", nil,
		`{"_stake_addresses": ["`+string(mockStake)+`"], "_epoch_no": 0}`)
}

func TestMockGetAccountRewardsAllEpochs(t *testing.T) {
	client, capture := mockClientRaw(t, `[]`)
	_, err := client.GetAccountRewards(context.Background(), []koios.Address{mockStake}, nil, nil)
	mockNoErr(t, err)
	mockExpect(t, capture, "POST", "/account_rewards", nil, `{"_stake_addresses": ["`+string(mockStake)+`"]}`)
}
