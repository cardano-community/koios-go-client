// SPDX-License-Identifier: Apache-2.0
//
// Copyright © 2022 The Cardano Community Authors

package koios

import (
	"context"
	"fmt"
	"io"

	"github.com/shopspring/decimal"
)

// introduces breaking change since v1.3.0

type (

	// PoolListItem defines model for pool list item.
	PoolListItem struct {
		// PoolID Bech32 representation of pool ID.
		PoolIDBech32 PoolID `json:"pool_id_bech32"`
		PoolIDHEX    PoolID `json:"pool_id_hex"`
		// ActiveEpochNo Block number on chain where transaction was included.
		ActiveEpochNo EpochNo `json:"active_epoch_no"`
		// Margin (decimal format)
		Margin float64 `json:"margin"`
		// FixedCost Pool fixed cost per epoch
		FixedCost decimal.Decimal `json:"fixed_cost"`
		// Pledge pledge in lovelace.
		Pledge decimal.Decimal `json:"pledge"`
		// Deposit is the pool's registration deposit (in lovelace).
		Deposit decimal.Decimal `json:"deposit"`
		// Pool reward address.
		RewardAddr Address `json:"reward_addr"`
		// Owners of the pool
		Owners []Address `json:"owners"`
		// Relays of the pool
		Relays []Relay `json:"relays"`
		// Ticker of Pool.
		Ticker string `json:"ticker,omitempty"`
		// PoolGroup is a group that the pool was identified to be associated with.
		PoolGroup string `json:"pool_group,omitempty"`
		// MetaUrl Pool metadata URL
		MetaURL string `json:"meta_url"`
		// MetaHash Pool metadata hash
		MetaHash string `json:"meta_hash"`
		// Pool status (registered | retiring | retired).
		PoolStatus string `json:"pool_status"`
		// ActiveStake is the amount of stake delegated to this pool at the
		// time of the epoch snapshot.
		ActiveStake decimal.Decimal `json:"active_stake"`
		// Announced retiring epoch (nullable).
		RetiringEpoch *EpochNo `json:"retiring_epoch,omitempty"`
	}

	PoolRegistrationOrRetirement struct {
		PoolIDBech32  PoolID    `json:"pool_id_bech32"`
		TxHash        TxHash    `json:"tx_hash"`
		BlockHash     BlockHash `json:"block_hash"`
		BlockHeight   uint64    `json:"block_height"`
		EpochNo       EpochNo   `json:"epoch_no"`
		EpochSlot     Slot      `json:"epoch_slot"`
		ActiveEpochNo EpochNo   `json:"active_epoch_no"`
	}

	// PoolMetaJSON pool meadata json.
	PoolMetaJSON struct {
		// Pool description
		Description *string `json:"description"`

		// Pool homepage URL
		Homepage *string `json:"homepage"`

		// Pool name
		Name *string `json:"name"`

		// Pool ticker
		Ticker *string `json:"ticker"`
	}

	// PoolMetadata metadata list item.
	PoolMetadata struct {
		// ID (bech32 format)
		PoolID PoolID `json:"pool_id_bech32"`
		// MetaUrl Pool metadata URL
		MetaURL string `json:"meta_url"`

		// MetaHash Pool metadata hash
		MetaHash string `json:"meta_hash"`

		// MetaJson pool meta json
		MetaJSON *PoolMetaJSON `json:"meta_json,omitempty"`
	}

	// Relay defines model for pool relay.
	Relay struct {
		// DNS name of the relay (nullable)
		DNS string `json:"dns"`

		// IPv4 address of the relay (nullable)
		Ipv4 string `json:"ipv4"`

		// IPv6 address of the relay (nullable)
		Ipv6 string `json:"ipv6"`

		// Port number of the relay (nullable)
		Port uint16 `json:"port"`

		// DNS service name of the relay (nullable)
		Srv string `json:"srv"`
	}

	// PoolInfo defines model for pool_info.
	PoolInfo struct {
		// ID (bech32 format)
		PoolIDBech32 PoolID `json:"pool_id_bech32"`
		// IDHex Pool ID (Hex format)
		PoolIDHex string `json:"pool_id_hex"`
		// ActiveEpochNo Block number on chain where transaction was included.
		ActiveEpoch EpochNo `json:"active_epoch_no"`
		// Pool VRF key hash
		VrfKeyHash string `json:"vrf_key_hash"`
		// Margin (decimal format)
		Margin float64 `json:"margin"`
		// FixedCost Pool fixed cost per epoch
		FixedCost decimal.Decimal `json:"fixed_cost"`
		// Pledge pledge in lovelace
		Pledge decimal.Decimal `json:"pledge"`
		// Deposit is the pool's registration deposit (in lovelace).
		Deposit decimal.Decimal `json:"deposit"`
		// Pool reward address
		RewardAddr Address `json:"reward_addr"`
		// RewardAddrDelegatedDRep is the DRep ID (CIP-129 bech32) the reward
		// address currently delegates to (nullable).
		RewardAddrDelegatedDRep *string `json:"reward_addr_delegated_drep"`
		// Owners of the pool
		Owners []Address `json:"owners"`
		// Relays of the pool
		Relays []Relay `json:"relays"`
		// MetaUrl Pool metadata URL
		MetaURL string `json:"meta_url"`
		// MetaHash Pool metadata hash
		MetaHash string `json:"meta_hash"`
		// MetaJson pool meta json (nullable)
		MetaJSON *PoolMetaJSON `json:"meta_json"`
		// Pool status (registered | retiring | retired)
		PoolStatus string `json:"pool_status"`
		// Announced retiring epoch (nullable)
		RetiringEpoch *EpochNo `json:"retiring_epoch"`
		// OpCert Pool latest operational certificate hash
		OpCert string `json:"op_cert"`
		// OpCertCounter Pool latest operational certificate counter value
		OpCertCounter int `json:"op_cert_counter"`
		// ActiveStake Pool active stake.
		ActiveStake decimal.Decimal `json:"active_stake"`
		// Pool relative active stake share
		Sigma decimal.Decimal `json:"sigma"`
		// Total pool blocks on chain
		BlockCount uint64 `json:"block_count"`
		// LivePledge Pool live pledge
		LivePledge decimal.Decimal `json:"live_pledge"`
		// LiveStake Pool live stake
		LiveStake decimal.Decimal `json:"live_stake"`
		// LiveDelegators Pool live delegator count
		LiveDelegators uint64 `json:"live_delegators"`
		// LiveSaturation Pool live saturation (decimal format)
		LiveSaturation float64 `json:"live_saturation"`
		// VotingPower is the current voting power (in lovelace) of the pool (nullable).
		VotingPower decimal.Decimal `json:"voting_power"`
	}

	// PoolUpdateInfo response item from `/pool_updates`.
	PoolUpdateInfo struct {
		// TxHash update transaction
		TxHash TxHash `json:"tx_hash"`

		// Time time of the block.
		BlockTime Timestamp `json:"block_time"`

		// ID (bech32 format)
		PoolID PoolID `json:"pool_id_bech32"`

		// IDHex Pool ID (Hex format)
		PoolIDHex string `json:"pool_id_hex"`

		// ActiveEpochNo is the epoch in which the update becomes active.
		ActiveEpoch EpochNo `json:"active_epoch_no"`

		// FixedCost Pool fixed cost per epoch
		FixedCost decimal.Decimal `json:"fixed_cost"`

		// Margin (decimal format)
		Margin float64 `json:"margin"`

		// MetaHash Pool metadata hash
		MetaHash string `json:"meta_hash"`

		// MetaJSON is the pool metadata (nullable).
		MetaJSON *PoolMetaJSON `json:"meta_json"`

		// MetaUrl Pool metadata URL
		MetaURL string `json:"meta_url"`

		// Owners of the pool.
		Owners []Address `json:"owners"`

		// Pledge pledge in lovelace.
		Pledge decimal.Decimal `json:"pledge"`

		// UpdateType is the type of the update: registration or deregistration.
		UpdateType string `json:"update_type"`

		// Announced retiring epoch (nullable).
		RetiringEpoch *EpochNo `json:"retiring_epoch"`

		// Pool reward address.
		RewardAddr Address `json:"reward_addr"`

		// Pool VRF key hash.
		VrfKeyHash string `json:"vrf_key_hash"`

		// Relays of the pool.
		Relays []Relay `json:"relays"`
	}

	// PoolDelegator info.
	PoolDelegator struct {
		StakeAddress           Address         `json:"stake_address"`
		Amount                 decimal.Decimal `json:"amount"`
		ActiveEpochNo          EpochNo         `json:"active_epoch_no"`
		LatestDelegationTxHash TxHash          `json:"latest_delegation_tx_hash"`
	}

	PoolDelegatorHistory struct {
		StakeAddress Address         `json:"stake_address"`
		Amount       decimal.Decimal `json:"amount"`
		EpochNo      EpochNo         `json:"epoch_no"`
	}

	// PoolInvalidDelegator is a delegator that is invalid for an epoch as
	// returned by `/pool_invalid_delegators`.
	PoolInvalidDelegator struct {
		StakeAddress Address `json:"stake_address"`
		EpochNo      EpochNo `json:"epoch_no"`
	}

	// PoolOwnerHistory is the historical stake and declared pledge of a pool
	// owner as returned by `/pool_owner_history`.
	PoolOwnerHistory struct {
		PoolIDBech32 PoolID `json:"pool_id_bech32"`
		// StakeAddress is the stake account registered as one of the pool owners.
		StakeAddress Address `json:"stake_address"`
		// DeclaredPledge is the pool pledge (in lovelace, nullable).
		DeclaredPledge decimal.Decimal `json:"declared_pledge"`
		// Epoch for which the history data is shown.
		Epoch EpochNo `json:"epoch"`
		// ActiveStake is the stake delegated to the pool at the epoch snapshot
		// (in lovelace, nullable).
		ActiveStake decimal.Decimal `json:"active_stake"`
	}

	// PoolGroup is a pool and its group identification as returned by `/pool_groups`.
	PoolGroup struct {
		PoolIDBech32 PoolID `json:"pool_id_bech32"`
		// PoolGroup is a group the pool was identified to be associated with (nullable).
		PoolGroup string `json:"pool_group"`
		Ticker    string `json:"ticker"`
		// AdastatGroup is the pool's group identification per adastat.net (nullable).
		AdastatGroup string `json:"adastat_group"`
		// BalanceanalyticsGroup is the pool's group identification per
		// balanceanalytics.io (nullable).
		BalanceanalyticsGroup string `json:"balanceanalytics_group"`
	}

	// PoolCalidusKey is a pool Calidus key registration (CIP-88) as returned
	// by `/pool_calidus_keys`.
	PoolCalidusKey struct {
		PoolIDBech32 PoolID `json:"pool_id_bech32"`
		// PoolStatus is registered, retiring or retired.
		PoolStatus string `json:"pool_status"`
		// CalidusNonce is the unique nonce of the pool's key registration.
		CalidusNonce uint64 `json:"calidus_nonce"`
		// CalidusPubKey is the Calidus public key.
		CalidusPubKey string `json:"calidus_pub_key"`
		// CalidusIDBech32 is the Calidus key in bech32 format.
		CalidusIDBech32 string    `json:"calidus_id_bech32"`
		TxHash          TxHash    `json:"tx_hash"`
		EpochNo         EpochNo   `json:"epoch_no"`
		BlockHeight     uint64    `json:"block_height"`
		BlockTime       Timestamp `json:"block_time"`
		// Registered is true if the pool has an active registered Calidus key.
		Registered bool `json:"registered"`
		// Bytes is the raw transaction metadata in hex.
		Bytes string `json:"bytes"`
	}

	// PoolRelays list item.
	PoolRelays struct {
		PoolIDBech32 PoolID  `json:"pool_id_bech32"`
		Relays       []Relay `json:"relays"`
	}

	// PoolBlockInfo block info.
	PoolBlockInfo struct {
		// Slot is overall slot number (slots from genesis block of chain).
		AbsSlot Slot `json:"abs_slot"`

		// Hash block hash
		BlockHash BlockHash `json:"block_hash"`

		// BlockHeight ogf the block
		BlockHeight uint64 `json:"block_height"`

		// Time time of the block.
		BlockTime Timestamp `json:"block_time"`

		// Epoch number.
		EpochNo EpochNo `json:"epoch_no"`

		// EpochSlot slot number within epoch.
		EpochSlot Slot `json:"epoch_slot"`
	}

	// PoolHistory entry.
	PoolHistory struct {
		// Epoch number.
		EpochNo EpochNo `json:"epoch_no"`
		// ActiveStake Pool active stake.
		ActiveStake    decimal.Decimal `json:"active_stake"`
		ActiveStakePCT float64         `json:"active_stake_pct"`
		SaturationPCT  float64         `json:"saturation_pct"`
		BlockCNT       int             `json:"block_cnt"`
		DelegatorCNT   int             `json:"delegator_cnt"`
		Margin         float64         `json:"margin"`
		FixedCost      decimal.Decimal `json:"fixed_cost"`
		PoolFees       decimal.Decimal `json:"pool_fees"`
		DelegRewards   decimal.Decimal `json:"deleg_rewards"`
		MemberRewards  decimal.Decimal `json:"member_rewards"`
		EpochROS       float64         `json:"epoch_ros"`
	}

	PoolSnapshot struct {
		Snapshot    string          `json:"snapshot"`
		EpochNo     EpochNo         `json:"epoch_no"`
		Nonce       string          `json:"nonce"`
		PoolStake   decimal.Decimal `json:"pool_stake"`
		ActiveStake decimal.Decimal `json:"active_stake"`
	}

	PoolSnapshotResponse struct {
		Response
		Data []PoolSnapshot `json:"data"`
	}

	// PoolListResponse represents response from `/pool_list` endpoint.
	PoolListResponse struct {
		Response
		Data []PoolListItem `json:"data"`
	}

	// PoolInfosResponse represents response from `/pool_info` endpoint.
	PoolInfosResponse struct {
		Response
		Data []PoolInfo `json:"data"`
	}

	// PoolInfoResponse represents response from `/pool_info` endpoint.
	// when requesting info about single pool.
	PoolInfoResponse struct {
		Response
		Data *PoolInfo `json:"data"`
	}

	// PoolDelegatorsResponse represents response from `/pool_delegators` endpoint.
	PoolDelegatorsResponse struct {
		Response
		Data []PoolDelegator `json:"data"`
	}

	PoolDelegatorsHistoryResponse struct {
		Response
		Data []PoolDelegatorHistory `json:"data"`
	}

	// PoolBlocksResponse represents response from `/pool_blocks` endpoint.
	PoolBlocksResponse struct {
		Response
		Data []PoolBlockInfo `json:"data"`
	}

	// PoolUpdatesResponse represents response from `/pool_updates` endpoint.
	PoolUpdatesResponse struct {
		Response
		Data []PoolUpdateInfo `json:"data"`
	}

	// PoolRelaysResponse represents response from `/pool_relays` endpoint.
	PoolRelaysResponse struct {
		Response
		Data []PoolRelays `json:"data"`
	}

	// PoolMetadataResponse represents response from `/pool_metadata` endpoint.
	PoolMetadataResponse struct {
		Response
		Data []PoolMetadata `json:"data"`
	}

	// PoolHistoryResponse represents response from `/pool_history` endpoint.
	PoolHistoryResponse struct {
		Response
		Data []PoolHistory `json:"data"`
	}

	// PoolInvalidDelegatorsResponse represents response from `/pool_invalid_delegators` endpoint.
	PoolInvalidDelegatorsResponse struct {
		Response
		Data []PoolInvalidDelegator `json:"data"`
	}

	// PoolOwnerHistoryResponse represents response from `/pool_owner_history` endpoint.
	PoolOwnerHistoryResponse struct {
		Response
		Data []PoolOwnerHistory `json:"data"`
	}

	// PoolGroupsResponse represents response from `/pool_groups` endpoint.
	PoolGroupsResponse struct {
		Response
		Data []PoolGroup `json:"data"`
	}

	// PoolCalidusKeysResponse represents response from `/pool_calidus_keys` endpoint.
	PoolCalidusKeysResponse struct {
		Response
		Data []PoolCalidusKey `json:"data"`
	}

	// PoolRegistrationsResponse represents response from `/pool_registrations` endpoint.
	PoolRegistrationsResponse struct {
		Response
		Data []PoolRegistrationOrRetirement `json:"data"`
	}

	// PoolRetirementsResponse represents response from `/pool_retirements` endpoint.
	PoolRetirementsResponse struct {
		Response
		Data []PoolRegistrationOrRetirement `json:"data"`
	}
)

// GetPoolList returns the list of all currently registered/retiring (not retired) pools.
func (c *Client) GetPoolList(
	ctx context.Context,
	opts *RequestOptions,
) (res *PoolListResponse, err error) {
	res = &PoolListResponse{}
	rsp, err := c.request(ctx, &res.Response, "GET", "/pool_list", nil, opts)
	if err != nil {
		return
	}
	err = ReadAndUnmarshalResponse(rsp, &res.Response, &res.Data)
	return
}

// GetPoolInfo returns current pool status and details for a specified pool.
func (c *Client) GetPoolInfo(
	ctx context.Context,
	pid PoolID,
	opts *RequestOptions,
) (res *PoolInfoResponse, err error) {
	res = &PoolInfoResponse{}
	rsp, err := c.GetPoolInfos(ctx, []PoolID{pid}, opts)
	res.Response = rsp.Response
	if err != nil {
		return
	}
	if len(rsp.Data) == 0 {
		return res, fmt.Errorf("%w: pool_info response was empty", ErrNoData)
	}
	res.Data = &rsp.Data[0]
	return
}

// GetPoolInfos returns current pool statuses and details for a specified list of pool ids.
func (c *Client) GetPoolInfos(
	ctx context.Context,
	pids []PoolID,
	opts *RequestOptions,
) (res *PoolInfosResponse, err error) {
	res = &PoolInfosResponse{}
	if len(pids) == 0 {
		err = ErrNoPoolID
		res.applyError(nil, err)
		return
	}

	rsp, err := c.request(ctx, &res.Response, "POST", "/pool_info", poolIdsPL(pids), opts)
	if err != nil {
		return
	}
	err = ReadAndUnmarshalResponse(rsp, &res.Response, &res.Data)
	return
}

// GetPoolStakeSnapshot returns the Mark, Set and Go stake snapshots of the
// selected pool.
func (c *Client) GetPoolStakeSnapshot(
	ctx context.Context,
	pid PoolID,
	opts *RequestOptions,
) (res *PoolSnapshotResponse, err error) {
	res = &PoolSnapshotResponse{}
	if opts == nil {
		opts = c.NewRequestOptions()
	}
	opts.QuerySet("_pool_bech32", pid.String())

	rsp, err := c.request(ctx, &res.Response, "GET", "/pool_stake_snapshot", nil, opts)
	if err != nil {
		return
	}
	err = ReadAndUnmarshalResponse(rsp, &res.Response, &res.Data)
	return
}

// GetPoolDelegators returns information about live delegators of a given pool.
func (c *Client) GetPoolDelegators(
	ctx context.Context,
	pid PoolID,
	opts *RequestOptions,
) (res *PoolDelegatorsResponse, err error) {
	res = &PoolDelegatorsResponse{}

	if opts == nil {
		opts = c.NewRequestOptions()
	}
	opts.QuerySet("_pool_bech32", pid.String())

	rsp, err := c.request(ctx, &res.Response, "GET", "/pool_delegators", nil, opts)
	if err != nil {
		return
	}
	err = ReadAndUnmarshalResponse(rsp, &res.Response, &res.Data)

	return
}

// GetPoolDelegatorsHistory returns information about active delegators
// (including history) of a given pool and epoch (all epochs if omitted).
func (c *Client) GetPoolDelegatorsHistory(
	ctx context.Context,
	pid PoolID,
	epoch EpochNo,
	opts *RequestOptions,
) (res *PoolDelegatorsHistoryResponse, err error) {
	res = &PoolDelegatorsHistoryResponse{}

	if opts == nil {
		opts = c.NewRequestOptions()
	}
	opts.QuerySet("_pool_bech32", pid.String())
	if epoch > 0 {
		opts.QuerySet("_epoch_no", epoch.String())
	}

	rsp, err := c.request(ctx, &res.Response, "GET", "/pool_delegators_history", nil, opts)
	if err != nil {
		return
	}
	err = ReadAndUnmarshalResponse(rsp, &res.Response, &res.Data)

	return
}

// GetPoolBlocks returns information about blocks minted by a given pool
// for all epochs (or _epoch_no if provided).
func (c *Client) GetPoolBlocks(
	ctx context.Context,
	pid PoolID,
	epoch EpochNo,
	opts *RequestOptions,
) (res *PoolBlocksResponse, err error) {
	res = &PoolBlocksResponse{}

	if opts == nil {
		opts = c.NewRequestOptions()
	}
	opts.QuerySet("_pool_bech32", pid.String())
	if epoch > 0 {
		opts.QuerySet("_epoch_no", epoch.String())
	}
	rsp, err := c.request(ctx, &res.Response, "GET", "/pool_blocks", nil, opts)
	if err != nil {
		return
	}
	err = ReadAndUnmarshalResponse(rsp, &res.Response, &res.Data)
	return
}

// GetPoolUpdates returns all pool updates for all pools if pid is empty,
// or only updates for the given pool. A non-empty pid that is not a valid
// pool id results in ErrInvalidPoolID and no request is sent.
func (c *Client) GetPoolUpdates(
	ctx context.Context,
	pid PoolID,
	opts *RequestOptions,
) (res *PoolUpdatesResponse, err error) {
	res = &PoolUpdatesResponse{}
	if len(pid) > 0 && !pid.Valid() {
		err = ErrInvalidPoolID
		res.applyError(nil, err)
		return
	}

	if opts == nil {
		opts = c.NewRequestOptions()
	}
	if pid.Valid() {
		opts.QuerySet("_pool_bech32", pid.String())
	}

	rsp, err := c.request(ctx, &res.Response, "GET", "/pool_updates", nil, opts)
	if err != nil {
		return
	}
	err = ReadAndUnmarshalResponse(rsp, &res.Response, &res.Data)
	return
}

// GetPoolRelays returns a list of registered relays
// for all currently registered/retiring (not retired) pools.
func (c *Client) GetPoolRelays(
	ctx context.Context,
	opts *RequestOptions,
) (res *PoolRelaysResponse, err error) {
	res = &PoolRelaysResponse{}

	rsp, err := c.request(ctx, &res.Response, "GET", "/pool_relays", nil, opts)
	if err != nil {
		return
	}
	err = ReadAndUnmarshalResponse(rsp, &res.Response, &res.Data)
	return
}

// GetPoolMetadata returns metadata (on & off-chain) for the given pools,
// or for all pools if none are given.
func (c *Client) GetPoolMetadata(
	ctx context.Context,
	pids []PoolID,
	opts *RequestOptions,
) (res *PoolMetadataResponse, err error) {
	res = &PoolMetadataResponse{}

	rsp, err := c.request(ctx, &res.Response, "POST", "/pool_metadata", poolIdsPL(pids), opts)
	if err != nil {
		return
	}
	err = ReadAndUnmarshalResponse(rsp, &res.Response, &res.Data)
	return
}

// GetPoolHistory returns information about pool stake, block and reward history
// in a given epoch _epoch_no (or all epochs that pool existed for, in descending
// order if no _epoch_no was provided).
func (c *Client) GetPoolHistory(
	ctx context.Context,
	pid PoolID,
	epoch EpochNo,
	opts *RequestOptions,
) (res *PoolHistoryResponse, err error) {
	res = &PoolHistoryResponse{}

	if opts == nil {
		opts = c.NewRequestOptions()
	}
	opts.QuerySet("_pool_bech32", pid.String())
	if epoch > 0 {
		opts.QuerySet("_epoch_no", epoch.String())
	}
	rsp, err := c.request(ctx, &res.Response, "GET", "/pool_history", nil, opts)
	if err != nil {
		return
	}
	err = ReadAndUnmarshalResponse(rsp, &res.Response, &res.Data)
	return
}

func poolIdsPL(pids []PoolID) io.Reader {
	var payload = struct {
		PIDS []PoolID `json:"_pool_bech32_ids,omitempty"`
	}{pids}
	rpipe := payloadReader(payload)
	return rpipe
}

// GetPoolRegistrations returns all pool registrations initiated in the
// requested epoch.
func (c *Client) GetPoolRegistrations(
	ctx context.Context,
	epoch EpochNo,
	opts *RequestOptions,
) (res *PoolRegistrationsResponse, err error) {
	res = &PoolRegistrationsResponse{}
	if opts == nil {
		opts = c.NewRequestOptions()
	}

	if epoch > 0 {
		opts.QuerySet("_epoch_no", epoch.String())
	}

	rsp, err := c.request(ctx, &res.Response, "GET", "/pool_registrations", nil, opts)
	if err != nil {
		return
	}
	err = ReadAndUnmarshalResponse(rsp, &res.Response, &res.Data)
	return
}

// GetPoolRetirements returns all pool retirements initiated in the
// requested epoch.
func (c *Client) GetPoolRetirements(
	ctx context.Context,
	epoch EpochNo,
	opts *RequestOptions,
) (res *PoolRetirementsResponse, err error) {
	res = &PoolRetirementsResponse{}
	if opts == nil {
		opts = c.NewRequestOptions()
	}

	if epoch > 0 {
		opts.QuerySet("_epoch_no", epoch.String())
	}

	rsp, err := c.request(ctx, &res.Response, "GET", "/pool_retirements", nil, opts)
	if err != nil {
		return
	}
	err = ReadAndUnmarshalResponse(rsp, &res.Response, &res.Data)
	return
}

// GetPoolInvalidDelegators returns the delegators of a pool that are invalid
// for the given epoch (current epoch if nil).
func (c *Client) GetPoolInvalidDelegators(
	ctx context.Context,
	pid PoolID,
	epoch *EpochNo,
	opts *RequestOptions,
) (res *PoolInvalidDelegatorsResponse, err error) {
	res = &PoolInvalidDelegatorsResponse{}
	if len(pid) == 0 {
		err = ErrNoPoolID
		res.applyError(nil, err)
		return
	}

	if opts == nil {
		opts = c.NewRequestOptions()
	}
	opts.QuerySet("_pool_bech32", pid.String())
	if epoch != nil {
		opts.QuerySet("_epoch_no", epoch.String())
	}

	rsp, err := c.request(ctx, &res.Response, "GET", "/pool_invalid_delegators", nil, opts)
	if err != nil {
		return
	}
	err = ReadAndUnmarshalResponse(rsp, &res.Response, &res.Data)
	return
}

// GetPoolOwnerHistory returns the historical stake and declared pledge of the
// owners of the given pools.
func (c *Client) GetPoolOwnerHistory(
	ctx context.Context,
	pids []PoolID,
	opts *RequestOptions,
) (res *PoolOwnerHistoryResponse, err error) {
	res = &PoolOwnerHistoryResponse{}
	if len(pids) == 0 {
		err = ErrNoPoolID
		res.applyError(nil, err)
		return
	}

	rsp, err := c.request(ctx, &res.Response, "POST", "/pool_owner_history", poolIdsPL(pids), opts)
	if err != nil {
		return
	}
	err = ReadAndUnmarshalResponse(rsp, &res.Response, &res.Data)
	return
}

// GetPoolGroups returns all registered pools and their groups as identified
// by the pool_groups repository and third-party sources.
func (c *Client) GetPoolGroups(
	ctx context.Context,
	opts *RequestOptions,
) (res *PoolGroupsResponse, err error) {
	res = &PoolGroupsResponse{}
	rsp, err := c.request(ctx, &res.Response, "GET", "/pool_groups", nil, opts)
	if err != nil {
		return
	}
	err = ReadAndUnmarshalResponse(rsp, &res.Response, &res.Data)
	return
}

// GetPoolCalidusKeys returns the valid Calidus keys (CIP-88) of all pools.
func (c *Client) GetPoolCalidusKeys(
	ctx context.Context,
	opts *RequestOptions,
) (res *PoolCalidusKeysResponse, err error) {
	res = &PoolCalidusKeysResponse{}
	rsp, err := c.request(ctx, &res.Response, "GET", "/pool_calidus_keys", nil, opts)
	if err != nil {
		return
	}
	err = ReadAndUnmarshalResponse(rsp, &res.Response, &res.Data)
	return
}
