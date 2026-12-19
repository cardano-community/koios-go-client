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

const mockPool = koios.PoolID("pool155efqn9xpcf73pphkk88cmlkdwx4ulkg606tne970qswczg3asc")

func TestMockGetPoolList(t *testing.T) {
	client, capture := mockClient(t, "pool_list")
	res, err := client.GetPoolList(context.Background(), nil)
	mockNoErr(t, err)
	mockExpect(t, capture, "GET", "/pool_list", nil, "")
	mockLen(t, "data", res.Data, 1)
	p := res.Data[0]
	testutils.Equal(t, 0.1, p.Margin, "margin")
	testutils.Equal(t, "500000000", p.Deposit.String(), "deposit")
	testutils.Equal(t, "IOG", p.PoolGroup, "pool_group")
	testutils.Equal(t, "64328627680963", p.ActiveStake.String(), "active_stake")
	testutils.Equal(t, "registered", p.PoolStatus, "pool_status")
	mockLen(t, "relays", p.Relays, 1)
	testutils.Equal(t, "54.220.20.40", p.Relays[0].Ipv4, "relay ipv4")
	testutils.Equal(t, "2604:ed40:1000:1711:6082:78ff:fe0c:ebf", p.Relays[0].Ipv6, "relay ipv6")
	testutils.Equal(t, uint16(6000), p.Relays[0].Port, "relay port")
	testutils.Nil(t, p.RetiringEpoch, "retiring_epoch must be nil")

	client, _ = mockClientRaw(t, `[{"pool_id_bech32": "`+string(mockPool)+`", "pool_status": "retiring", "retiring_epoch": 400, "relays": []}]`)
	res, err = client.GetPoolList(context.Background(), nil)
	mockNoErr(t, err)
	if !testutils.NotNil(t, res.Data[0].RetiringEpoch, "retiring_epoch must decode") {
		return
	}
	testutils.Equal(t, koios.EpochNo(400), *res.Data[0].RetiringEpoch, "retiring_epoch")
}

func TestMockGetPoolInfo(t *testing.T) {
	client, capture := mockClient(t, "pool_info")
	res, err := client.GetPoolInfo(context.Background(), mockPool, nil)
	mockNoErr(t, err)
	mockExpect(t, capture, "POST", "/pool_info", nil, `{"_pool_bech32_ids": ["`+string(mockPool)+`"]}`)
	if !testutils.NotNil(t, res.Data, "data is nil") {
		return
	}
	p := res.Data
	if !testutils.NotNil(t, p.RewardAddrDelegatedDRep, "reward_addr_delegated_drep must be set") {
		return
	}
	testutils.Equal(t, "drep1yfhyq6tztjksqqpd5lglc3zr2tn8vylgjh9xzz7n2p4l4lgk3qam3", *p.RewardAddrDelegatedDRep, "reward_addr_delegated_drep")
	testutils.Equal(t, "500000000", p.Deposit.String(), "deposit")
	testutils.Equal(t, "123456789", p.VotingPower.String(), "voting_power")
	testutils.Equal(t, 0.1, p.Margin, "margin")
	testutils.Equal(t, 94.52, p.LiveSaturation, "live_saturation")
	testutils.Equal(t, uint64(4509), p.BlockCount, "block_count")
	if !testutils.Assert(t, p.MetaJSON != nil && p.MetaJSON.Ticker != nil, "meta_json must be set") {
		return
	}
	testutils.Equal(t, "IOGP", *p.MetaJSON.Ticker, "meta_json.ticker")

	client, _ = mockClientRaw(t, `[{"pool_id_bech32": "`+string(mockPool)+`", "meta_json": null}]`)
	res, err = client.GetPoolInfo(context.Background(), mockPool, nil)
	mockNoErr(t, err)
	testutils.Nil(t, res.Data.MetaJSON, "null meta_json must decode to nil")
}

func TestMockGetPoolUpdates(t *testing.T) {
	client, capture := mockClient(t, "pool_updates")
	res, err := client.GetPoolUpdates(context.Background(), mockPool, nil)
	mockNoErr(t, err)
	mockExpect(t, capture, "GET", "/pool_updates", map[string]string{"_pool_bech32": string(mockPool)}, "")
	mockLen(t, "data", res.Data, 1)
	testutils.Equal(t, "registration", res.Data[0].UpdateType, "update_type")
	testutils.Equal(t, 0.1, res.Data[0].Margin, "margin")
	if !testutils.Assert(t, res.Data[0].MetaJSON != nil && res.Data[0].MetaJSON.Name != nil, "meta_json must be set") {
		return
	}
	testutils.Equal(t, "Input Output Global (IOHK) - Private", *res.Data[0].MetaJSON.Name, "meta_json.name")
}

func TestMockGetPoolMetadata(t *testing.T) {
	client, capture := mockClient(t, "pool_metadata")
	res, err := client.GetPoolMetadata(context.Background(), nil, nil)
	mockNoErr(t, err)
	mockExpect(t, capture, "POST", "/pool_metadata", nil, `{}`)
	mockLen(t, "data", res.Data, 1)

	_, err = client.GetPoolMetadata(context.Background(), []koios.PoolID{mockPool}, nil)
	mockNoErr(t, err)
	mockExpect(t, capture, "POST", "/pool_metadata", nil, `{"_pool_bech32_ids": ["`+string(mockPool)+`"]}`)
}

func TestMockGetPoolRelays(t *testing.T) {
	client, capture := mockClient(t, "pool_relays")
	res, err := client.GetPoolRelays(context.Background(), nil)
	mockNoErr(t, err)
	mockExpect(t, capture, "GET", "/pool_relays", nil, "")
	mockLen(t, "data", res.Data, 1)
	testutils.Equal(t, mockPool, res.Data[0].PoolIDBech32, "pool_id_bech32")
	mockLen(t, "relays", res.Data[0].Relays, 1)
}

func TestMockGetPoolHistory(t *testing.T) {
	client, capture := mockClient(t, "pool_history")
	res, err := client.GetPoolHistory(context.Background(), mockPool, 312, nil)
	mockNoErr(t, err)
	mockExpect(t, capture, "GET", "/pool_history", map[string]string{"_pool_bech32": string(mockPool), "_epoch_no": "312"}, "")
	mockLen(t, "data", res.Data, 1)
	testutils.Equal(t, 3.000340466, res.Data[0].EpochROS, "epoch_ros")
	testutils.Equal(t, "123456780123", res.Data[0].MemberRewards.String(), "member_rewards")
}

func TestMockGetPoolInvalidDelegators(t *testing.T) {
	client, capture := mockClient(t, "pool_invalid_delegators")
	res, err := client.GetPoolInvalidDelegators(context.Background(), mockPool, mockEpochPtr(294), nil)
	mockNoErr(t, err)
	mockExpect(t, capture, "GET", "/pool_invalid_delegators", map[string]string{"_pool_bech32": string(mockPool), "_epoch_no": "294"}, "")
	mockLen(t, "data", res.Data, 1)
	testutils.Equal(t, mockStake, res.Data[0].StakeAddress, "stake_address")
	testutils.Equal(t, koios.EpochNo(294), res.Data[0].EpochNo, "epoch_no")

	client, capture = mockClient(t, "pool_invalid_delegators")
	_, err = client.GetPoolInvalidDelegators(context.Background(), mockPool, nil, nil)
	mockNoErr(t, err)
	mockExpect(t, capture, "GET", "/pool_invalid_delegators", map[string]string{"_pool_bech32": string(mockPool)}, "")
}

func TestMockGetPoolOwnerHistory(t *testing.T) {
	client, capture := mockClient(t, "pool_owner_history")
	res, err := client.GetPoolOwnerHistory(context.Background(), []koios.PoolID{mockPool}, nil)
	mockNoErr(t, err)
	mockExpect(t, capture, "POST", "/pool_owner_history", nil, `{"_pool_bech32_ids": ["`+string(mockPool)+`"]}`)
	mockLen(t, "data", res.Data, 1)
	testutils.Equal(t, mockPool, res.Data[0].PoolIDBech32, "pool_id_bech32")
	testutils.Equal(t, "64000000000000", res.Data[0].DeclaredPledge.String(), "declared_pledge")
	testutils.Equal(t, koios.EpochNo(312), res.Data[0].Epoch, "epoch")
	testutils.Equal(t, "64328627680963", res.Data[0].ActiveStake.String(), "active_stake")

	_, err = client.GetPoolOwnerHistory(context.Background(), nil, nil)
	testutils.ErrorIs(t, err, koios.ErrNoPoolID)
}

func TestMockGetPoolGroups(t *testing.T) {
	client, capture := mockClient(t, "pool_groups")
	res, err := client.GetPoolGroups(context.Background(), nil)
	mockNoErr(t, err)
	mockExpect(t, capture, "GET", "/pool_groups", nil, "")
	mockLen(t, "data", res.Data, 1)
	testutils.Equal(t, "IOG", res.Data[0].PoolGroup, "pool_group")
	testutils.Equal(t, "IOGP", res.Data[0].Ticker, "ticker")
	testutils.Equal(t, "iohk.io", res.Data[0].AdastatGroup, "adastat_group")
	testutils.Equal(t, "IOG", res.Data[0].BalanceanalyticsGroup, "balanceanalytics_group")
}

func TestMockGetPoolCalidusKeys(t *testing.T) {
	client, capture := mockClient(t, "pool_calidus_keys")
	res, err := client.GetPoolCalidusKeys(context.Background(), nil)
	mockNoErr(t, err)
	mockExpect(t, capture, "GET", "/pool_calidus_keys", nil, "")
	mockLen(t, "data", res.Data, 1)
	k := res.Data[0]
	testutils.Equal(t, "registered", k.PoolStatus, "pool_status")
	testutils.Equal(t, uint64(150720822), k.CalidusNonce, "calidus_nonce")
	testutils.Equal(t, "dea2d81424a285f7fd2846beb39320543ba1df27b890789b2c152b64a352e2df", k.CalidusPubKey, "calidus_pub_key")
	testutils.Equal(t, "calidus158w8ft8k4endw5q6m0rx2myl2ldvw5f5d8xmwyem6529fcgn575zh", k.CalidusIDBech32, "calidus_id_bech32")
	testutils.Equal(t, true, k.Registered, "registered")
	testutils.Equal(t, "19029a324512", k.Bytes, "bytes")
	testutils.Equal(t, uint64(1794506), k.BlockHeight, "block_height")
}

func TestMockGetPoolStakeSnapshot(t *testing.T) {
	client, capture := mockClient(t, "pool_stake_snapshot")
	res, err := client.GetPoolStakeSnapshot(context.Background(), mockPool, nil)
	mockNoErr(t, err)
	mockExpect(t, capture, "GET", "/pool_stake_snapshot", map[string]string{"_pool_bech32": string(mockPool)}, "")
	mockLen(t, "data", res.Data, 3)
	testutils.Equal(t, "Mark", res.Data[0].Snapshot, "snapshot")
	testutils.Equal(t, koios.EpochNo(312), res.Data[0].EpochNo, "epoch_no")
	testutils.Equal(t, "64328627680963", res.Data[0].PoolStake.String(), "pool_stake")
	testutils.Equal(t, "5001234567890123", res.Data[0].ActiveStake.String(), "active_stake")
}

func TestMockGetPoolDelegators(t *testing.T) {
	client, capture := mockClient(t, "pool_delegators")
	res, err := client.GetPoolDelegators(context.Background(), mockPool, nil)
	mockNoErr(t, err)
	mockExpect(t, capture, "GET", "/pool_delegators", map[string]string{"_pool_bech32": string(mockPool)}, "")
	mockLen(t, "data", res.Data, 1)
	testutils.Equal(t, mockStake, res.Data[0].StakeAddress, "stake_address")
	testutils.Equal(t, "64328627680963", res.Data[0].Amount.String(), "amount")
	testutils.Equal(t, koios.EpochNo(310), res.Data[0].ActiveEpochNo, "active_epoch_no")
	testutils.Equal(t, koios.TxHash("f144a8264acf4bdfe2e1241170969c930d64ab6b0996a4a45237b623f1dd670e"), res.Data[0].LatestDelegationTxHash, "latest_delegation_tx_hash")
}

func TestMockGetPoolDelegatorsHistory(t *testing.T) {
	client, capture := mockClient(t, "pool_delegators_history")
	res, err := client.GetPoolDelegatorsHistory(context.Background(), mockPool, 312, nil)
	mockNoErr(t, err)
	mockExpect(t, capture, "GET", "/pool_delegators_history", map[string]string{"_pool_bech32": string(mockPool), "_epoch_no": "312"}, "")
	mockLen(t, "data", res.Data, 1)
	testutils.Equal(t, mockStake, res.Data[0].StakeAddress, "stake_address")
	testutils.Equal(t, "64328627680963", res.Data[0].Amount.String(), "amount")
	testutils.Equal(t, koios.EpochNo(312), res.Data[0].EpochNo, "epoch_no")

	client, capture = mockClient(t, "pool_delegators_history")
	_, err = client.GetPoolDelegatorsHistory(context.Background(), mockPool, 0, nil)
	mockNoErr(t, err)
	mockExpect(t, capture, "GET", "/pool_delegators_history", map[string]string{"_pool_bech32": string(mockPool)}, "")
}

func TestMockGetPoolBlocks(t *testing.T) {
	client, capture := mockClient(t, "pool_blocks")
	res, err := client.GetPoolBlocks(context.Background(), mockPool, 312, nil)
	mockNoErr(t, err)
	mockExpect(t, capture, "GET", "/pool_blocks", map[string]string{"_pool_bech32": string(mockPool), "_epoch_no": "312"}, "")
	mockLen(t, "data", res.Data, 1)
	testutils.Equal(t, koios.BlockHash("fb9087c9f1408a7bbd7b022fd294ab565fec8dd3a8ef091567482722a1fa4e30"), res.Data[0].BlockHash, "block_hash")
	testutils.Equal(t, uint64(123456), res.Data[0].BlockHeight, "block_height")
	testutils.Equal(t, koios.EpochNo(312), res.Data[0].EpochNo, "epoch_no")
	testutils.Equal(t, false, res.Data[0].BlockTime.IsZero(), "block_time set")

	client, capture = mockClient(t, "pool_blocks")
	_, err = client.GetPoolBlocks(context.Background(), mockPool, 0, nil)
	mockNoErr(t, err)
	mockExpect(t, capture, "GET", "/pool_blocks", map[string]string{"_pool_bech32": string(mockPool)}, "")
}

func TestMockGetPoolUpdatesPoolID(t *testing.T) {
	// empty id: documented, unfiltered query.
	client, capture := mockClient(t, "pool_updates")
	_, err := client.GetPoolUpdates(context.Background(), "", nil)
	mockNoErr(t, err)
	mockExpect(t, capture, "GET", "/pool_updates", nil, "")

	// non-empty invalid ids must not widen the query.
	for _, pid := range []koios.PoolID{"pool1typo", mockPool + " ", mockPool[:55]} {
		client, capture = mockClient(t, "pool_updates")
		_, err = client.GetPoolUpdates(context.Background(), pid, nil)
		testutils.ErrorIs(t, err, koios.ErrInvalidPoolID, string(pid))
		testutils.Equal(t, "", capture.Method, "no request should be sent, got %s %s", capture.Method, capture.Path)
	}
}
