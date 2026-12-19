// SPDX-License-Identifier: Apache-2.0
//
// Copyright © 2022 The Cardano Community Authors

package koios_test

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"strings"
	"testing"

	koios "github.com/cardano-community/koios-go-client/v5"
	"github.com/happy-sdk/happy/pkg/devel/testutils"
)

type govCapture struct {
	method string
	path   string
	query  url.Values
	body   string
}

// govClient returns a client talking to a test server that records the
// request and answers with the given JSON body.
func govClient(t *testing.T, response string) (*koios.Client, *govCapture) {
	t.Helper()
	capture := &govCapture{}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		b, _ := io.ReadAll(r.Body)
		capture.method = r.Method
		capture.path = r.URL.Path
		capture.query = r.URL.Query()
		capture.body = strings.TrimSpace(string(b))
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(response))
	}))
	t.Cleanup(srv.Close)

	u, err := url.Parse(srv.URL)
	mockNoErr(t, err)
	port, err := strconv.ParseUint(u.Port(), 10, 16)
	mockNoErr(t, err)
	client, err := koios.New(
		koios.Scheme("http"),
		koios.Host(u.Hostname()),
		koios.Port(uint16(port)),
		koios.RateLimit(255),
	)
	mockNoErr(t, err)
	return client, capture
}

func govExpect(t *testing.T, c *govCapture, method, path string, query map[string]string, body string) {
	t.Helper()
	testutils.Equal(t, method, c.method, "method")
	testutils.HasSuffix(t, c.path, path, "path")
	testutils.Equal(t, len(query), len(c.query), "query = %v, want %v", c.query, query)
	for k, v := range query {
		testutils.Equal(t, v, c.query.Get(k), "query %s", k)
	}
	testutils.Equal(t, body, c.body, "body")
}

const (
	govDRep     = "drep1ytc5jz9mu2crjrqugvqsvqe8jdu9cv5hlzgf3lxjpsd2dsq5hcpu6"
	govProposal = "gov_action1k2jertppnnndejjcglszfqq4yzw8evzrd2nj6g4kpxuupmugz0lqq9kwsdv"
	govPool     = "pool1pu5jlj4q9w9jlxeu370a3c9myx47md5j5m2str0naunn2q3lkdy"
	govTx       = "6ecf8b5f6ea47c8a5ab06a4fbaa5e4d1d9a7b7e0c4a1a0f7a8e1a2d0e8c5b9a4"
)

func TestGovernanceDRepEpochSummary(t *testing.T) {
	client, cap := govClient(t, `[{"epoch_no":530,"amount":"1066331327890419","dreps":4256}]`)
	epoch := koios.EpochNo(530)
	res, err := client.GetDRepEpochSummary(context.Background(), &epoch, nil)
	mockNoErr(t, err)
	govExpect(t, cap, "GET", "/drep_epoch_summary", map[string]string{"_epoch_no": "530"}, "")
	testutils.Equal(t, 1, len(res.Data), "len")
	testutils.Equal(t, koios.EpochNo(530), res.Data[0].EpochNo, "epoch")
	testutils.Equal(t, "1066331327890419", res.Data[0].Amount.String(), "amount")
	testutils.Equal(t, uint(4256), res.Data[0].DReps, "dreps")

	_, err = client.GetDRepEpochSummary(context.Background(), nil, nil)
	mockNoErr(t, err)
	govExpect(t, cap, "GET", "/drep_epoch_summary", nil, "")
}

func TestGovernanceDRepList(t *testing.T) {
	client, cap := govClient(t, `[{"drep_id":"`+govDRep+`","hex":"2f1490bbe2b0390c1c4430104c1e49b78b8651","has_script":false,"drep_status":"registered"}]`)
	res, err := client.GetDRepList(context.Background(), nil)
	mockNoErr(t, err)
	govExpect(t, cap, "GET", "/drep_list", nil, "")
	testutils.Equal(t, koios.DRepID(govDRep), res.Data[0].DRepID, "drep_id")
	testutils.Equal(t, false, res.Data[0].HasScript, "has_script")
	testutils.Equal(t, "registered", res.Data[0].DRepStatus, "status")
}

const govDRepInfoJSON = `[{"drep_id":"` + govDRep + `","hex":"2f14","has_script":false,"drep_status":"registered","deposit":"500000000","active":true,"expires_epoch_no":410,"amount":"8696873","meta_url":"https://example.org/drep.jsonld","meta_hash":"ab12","live_delegator_count":7}]`

func TestGovernanceDRepInfo(t *testing.T) {
	client, cap := govClient(t, govDRepInfoJSON)
	res, err := client.GetDRepInfo(context.Background(), koios.DRepID(govDRep), nil)
	mockNoErr(t, err)
	govExpect(t, cap, "POST", "/drep_info", nil, `{"_drep_ids":["`+govDRep+`"]}`)
	d := res.Data
	testutils.Equal(t, "500000000", d.Deposit.String(), "deposit")
	testutils.Equal(t, true, d.Active, "active")
	testutils.Equal(t, koios.EpochNo(410), *d.ExpiresEpochNo, "expires")
	testutils.Equal(t, "8696873", d.Amount.String(), "amount")
	testutils.Equal(t, "https://example.org/drep.jsonld", *d.MetaURL, "meta_url")
	testutils.Equal(t, "ab12", *d.MetaHash, "meta_hash")
	testutils.Equal(t, uint(7), d.LiveDelegatorCount, "delegators")

	_, err = client.GetDRepInfo(context.Background(), "", nil)
	testutils.ErrorIs(t, err, koios.ErrNoDRepID)
}

func TestGovernanceDRepInfosNullable(t *testing.T) {
	client, cap := govClient(t, `[{"drep_id":"a","hex":"b","has_script":true,"drep_status":"retired","deposit":null,"active":false,"expires_epoch_no":null,"amount":"0","meta_url":null,"meta_hash":null,"live_delegator_count":0}]`)
	res, err := client.GetDRepInfos(context.Background(), []koios.DRepID{"a", "c"}, nil)
	mockNoErr(t, err)
	govExpect(t, cap, "POST", "/drep_info", nil, `{"_drep_ids":["a","c"]}`)
	d := res.Data[0]
	testutils.Nil(t, d.Deposit, "deposit")
	testutils.Nil(t, d.ExpiresEpochNo, "expires_epoch_no")
	testutils.Nil(t, d.MetaURL, "meta_url")
	testutils.Nil(t, d.MetaHash, "meta_hash")
	_, err = client.GetDRepInfos(context.Background(), nil, nil)
	testutils.ErrorIs(t, err, koios.ErrNoDRepID)
}

func TestGovernanceDRepMetadata(t *testing.T) {
	client, cap := govClient(t, `[{"drep_id":"`+govDRep+`","hex":"2f14","has_script":false,"meta_url":"https://example.org/m.jsonld","meta_hash":"ab12","meta_json":{"body":{"title":"x"}},"bytes":"7b7d","warning":null,"language":"en-us","comment":null,"is_valid":true}]`)
	res, err := client.GetDRepMetadata(context.Background(), koios.DRepID(govDRep), nil)
	mockNoErr(t, err)
	govExpect(t, cap, "POST", "/drep_metadata", nil, `{"_drep_ids":["`+govDRep+`"]}`)
	d := res.Data
	testutils.Equal(t, `{"body":{"title":"x"}}`, string(d.MetaJSON), "meta_json")
	testutils.Equal(t, "7b7d", *d.Bytes, "bytes")
	testutils.Equal(t, "en-us", *d.Language, "language")
	testutils.Equal(t, true, *d.IsValid, "is_valid")
	testutils.Nil(t, d.Warning, "warning should be nil")
	testutils.Nil(t, d.Comment, "comment should be nil")

	multi, err := client.GetDRepMetadatas(context.Background(), []koios.DRepID{"a", "b"}, nil)
	mockNoErr(t, err)
	govExpect(t, cap, "POST", "/drep_metadata", nil, `{"_drep_ids":["a","b"]}`)
	testutils.Equal(t, 1, len(multi.Data), "len")
}

func TestGovernanceDRepUpdates(t *testing.T) {
	client, cap := govClient(t, `[{"drep_id":"`+govDRep+`","hex":"2f14","has_script":false,"update_tx_hash":"`+govTx+`","cert_index":0,"block_time":1506203091,"action":"updated","deposit":null,"meta_url":"https://example.org/m","meta_hash":"ab","meta_json":null}]`)
	res, err := client.GetDRepUpdates(context.Background(), koios.DRepID(govDRep), nil)
	mockNoErr(t, err)
	govExpect(t, cap, "GET", "/drep_updates", map[string]string{"_drep_id": govDRep}, "")
	u := res.Data[0]
	testutils.Equal(t, koios.TxHash(govTx), u.UpdateTxHash, "tx")
	testutils.Equal(t, "updated", u.Action, "action")
	testutils.Equal(t, int64(1506203091), u.BlockTime.Unix(), "block_time")
	testutils.Nil(t, u.Deposit, "deposit should be nil")

	_, err = client.GetDRepUpdates(context.Background(), "", nil)
	mockNoErr(t, err)
	govExpect(t, cap, "GET", "/drep_updates", nil, "")
}

func TestGovernanceDRepHistories(t *testing.T) {
	const body = `[{"drep_id":"` + govDRep + `","epoch_no":500,"amount":"14231445553"},{"drep_id":"x","epoch_no":501,"amount":null}]`
	epoch := koios.EpochNo(500)
	for path, call := range map[string]func(*koios.Client) (*koios.DRepVotingPowerResponse, error){
		"/drep_history": func(c *koios.Client) (*koios.DRepVotingPowerResponse, error) {
			return c.GetDRepHistory(context.Background(), &epoch, koios.DRepID(govDRep), nil)
		},
		"/drep_voting_power_history": func(c *koios.Client) (*koios.DRepVotingPowerResponse, error) {
			return c.GetDRepVotingPowerHistory(context.Background(), &epoch, koios.DRepID(govDRep), nil)
		},
	} {
		client, cap := govClient(t, body)
		res, err := call(client)
		mockNoErr(t, err)
		govExpect(t, cap, "GET", path, map[string]string{"_epoch_no": "500", "_drep_id": govDRep}, "")
		testutils.Equal(t, 2, len(res.Data), path+" len")
		testutils.Equal(t, "14231445553", res.Data[0].Amount.String(), path+" amount")
		testutils.Equal(t, koios.EpochNo(501), res.Data[1].EpochNo, path+" epoch")
		testutils.Nil(t, res.Data[1].Amount, "%s: null amount should decode to nil", path)
	}
}

const govVotesJSON = `[{"proposal_id":"` + govProposal + `","proposal_tx_hash":"` + govTx + `","proposal_index":2,"vote_tx_hash":"abcd","block_time":1506203091,"vote":"Yes","meta_url":null,"meta_hash":"ff"}]`

func govCheckVote(t *testing.T, v koios.GovernanceVote) {
	t.Helper()
	testutils.Equal(t, koios.ProposalID(govProposal), v.ProposalID, "proposal_id")
	testutils.Equal(t, koios.TxHash(govTx), v.ProposalTxHash, "proposal_tx_hash")
	testutils.Equal(t, uint(2), v.ProposalIndex, "proposal_index")
	testutils.Equal(t, koios.TxHash("abcd"), v.VoteTxHash, "vote_tx_hash")
	testutils.Equal(t, int64(1506203091), v.BlockTime.Unix(), "block_time")
	testutils.Equal(t, "Yes", v.Vote, "vote")
	testutils.Nil(t, v.MetaURL, "meta_url should be nil")
	testutils.Equal(t, "ff", *v.MetaHash, "meta_hash")
}

func TestGovernanceDRepVotes(t *testing.T) {
	client, cap := govClient(t, govVotesJSON)
	res, err := client.GetDRepVotes(context.Background(), koios.DRepID(govDRep), nil)
	mockNoErr(t, err)
	govExpect(t, cap, "GET", "/drep_votes", map[string]string{"_drep_id": govDRep}, "")
	govCheckVote(t, res.Data[0])
	_, err = client.GetDRepVotes(context.Background(), "", nil)
	testutils.ErrorIs(t, err, koios.ErrNoDRepID)
}

func TestGovernanceCommitteeVotes(t *testing.T) {
	client, cap := govClient(t, govVotesJSON)
	res, err := client.GetCommitteeVotes(context.Background(), "cc_hot1abc", nil)
	mockNoErr(t, err)
	govExpect(t, cap, "GET", "/committee_votes", map[string]string{"_cc_hot_id": "cc_hot1abc"}, "")
	govCheckVote(t, res.Data[0])
	_, err = client.GetCommitteeVotes(context.Background(), "", nil)
	mockNoErr(t, err)
	govExpect(t, cap, "GET", "/committee_votes", nil, "")
}

func TestGovernancePoolVotes(t *testing.T) {
	client, cap := govClient(t, govVotesJSON)
	res, err := client.GetPoolVotes(context.Background(), koios.PoolID(govPool), nil)
	mockNoErr(t, err)
	govExpect(t, cap, "GET", "/pool_votes", map[string]string{"_pool_bech32": govPool}, "")
	govCheckVote(t, res.Data[0])
	_, err = client.GetPoolVotes(context.Background(), "", nil)
	testutils.ErrorIs(t, err, koios.ErrNoPoolID)
}

func TestGovernanceDRepDelegators(t *testing.T) {
	client, cap := govClient(t, `[{"stake_address":"stake1u8abc","stake_address_hex":"e1aa","script_hash":null,"epoch_no":490,"amount":"1234567"},{"stake_address":"stake1u9def","stake_address_hex":"e1bb","script_hash":"cc","epoch_no":null,"amount":"0"}]`)
	res, err := client.GetDRepDelegators(context.Background(), koios.DRepID(govDRep), nil)
	mockNoErr(t, err)
	govExpect(t, cap, "GET", "/drep_delegators", map[string]string{"_drep_id": govDRep}, "")
	testutils.Equal(t, koios.Address("stake1u8abc"), res.Data[0].StakeAddress, "stake")
	testutils.Equal(t, "e1aa", res.Data[0].StakeAddressHex, "hex")
	testutils.Equal(t, koios.EpochNo(490), *res.Data[0].EpochNo, "epoch")
	testutils.Equal(t, "1234567", res.Data[0].Amount.String(), "amount")
	testutils.Equal(t, "cc", *res.Data[1].ScriptHash, "script")
	testutils.Nil(t, res.Data[0].ScriptHash, "script_hash should be nil")
	testutils.Nil(t, res.Data[1].EpochNo, "epoch_no should be nil")
	_, err = client.GetDRepDelegators(context.Background(), "", nil)
	testutils.ErrorIs(t, err, koios.ErrNoDRepID)
}

const govCommitteeObj = `{"proposal_id":"` + govProposal + `","proposal_tx_hash":"` + govTx + `","proposal_index":1,"quorum_numerator":67,"quorum_denominator":100,"members":[{"status":"authorized","cc_cold_hex":"6095","cc_cold_has_script":false,"cc_hot_hex":"65d4","cc_hot_has_script":false,"expiration_epoch":324},{"status":"not_authorized","cc_cold_hex":"7aaa","cc_cold_has_script":true,"cc_hot_hex":null,"cc_hot_has_script":null,"expiration_epoch":330}]}`

func TestGovernanceCommitteeInfo(t *testing.T) {
	for name, body := range map[string]string{"object": govCommitteeObj, "array": "[" + govCommitteeObj + "]"} {
		client, cap := govClient(t, body)
		res, err := client.GetCommitteeInfo(context.Background(), nil)
		mockNoErr(t, err)
		govExpect(t, cap, "GET", "/committee_info", nil, "")
		d := res.Data
		testutils.Equal(t, koios.ProposalID(govProposal), d.ProposalID, name+" proposal")
		testutils.Equal(t, uint(1), d.ProposalIndex, name+" index")
		testutils.Equal(t, uint(67), d.QuorumNumerator, name+" num")
		testutils.Equal(t, uint(100), d.QuorumDenominator, name+" den")
		testutils.Equal(t, 2, len(d.Members), name+" members")
		testutils.Equal(t, "authorized", d.Members[0].Status, name+" status")
		testutils.Equal(t, "65d4", *d.Members[0].CCHotHex, name+" hot")
		testutils.Equal(t, koios.EpochNo(324), d.Members[0].ExpirationEpoch, name+" exp")
		testutils.Equal(t, true, d.Members[1].CCColdHasScript, name+" cold script")
		testutils.Nil(t, d.Members[1].CCHotHex, "%s: unauthorized member hot key should be nil", name)
		testutils.Nil(t, d.Members[1].CCHotHasScript, "%s: unauthorized member hot key should be nil", name)
	}
}

const govProposalJSON = `[{"block_time":1506203091,"proposal_id":"` + govProposal + `","proposal_tx_hash":"` + govTx + `","proposal_index":0,"proposal_type":"TreasuryWithdrawals","proposal_description":{"tag":"TreasuryWithdrawals"},"previous_gov_action_proposal_id":null,"deposit":"100000000000","return_address":"stake1u8abc","proposed_epoch":500,"ratified_epoch":505,"enacted_epoch":null,"dropped_epoch":null,"expired_epoch":null,"expiration":510,"meta_url":"https://example.org/p.json","meta_hash":"ab","meta_json":{"body":{"title":"t"}},"meta_comment":null,"meta_language":"en-us","meta_is_valid":true,"withdrawal":[{"stake_address":"stake1u9def","amount":"5000000"}],"param_proposal":null}]`

func govCheckProposal(t *testing.T, p koios.GovernanceProposal) {
	t.Helper()
	testutils.Equal(t, "TreasuryWithdrawals", p.ProposalType, "proposal_type")
	testutils.Equal(t, `{"tag":"TreasuryWithdrawals"}`, string(p.ProposalDescription), "description")
	testutils.Equal(t, "100000000000", p.Deposit.String(), "deposit")
	testutils.Equal(t, koios.Address("stake1u8abc"), p.ReturnAddress, "return")
	testutils.Equal(t, koios.EpochNo(500), p.ProposedEpoch, "proposed")
	testutils.Equal(t, koios.EpochNo(505), *p.RatifiedEpoch, "ratified")
	testutils.Equal(t, koios.EpochNo(510), *p.Expiration, "expiration")
	testutils.Equal(t, `{"body":{"title":"t"}}`, string(p.MetaJSON), "meta_json")
	testutils.Equal(t, true, *p.MetaIsValid, "meta_is_valid")
	testutils.Equal(t, 1, len(p.Withdrawal), "withdrawals")
	testutils.Equal(t, "5000000", p.Withdrawal[0].Amount.String(), "withdrawal amount")
	testutils.Nil(t, p.PreviousGovActionProposalID, "previous_gov_action_proposal_id")
	testutils.Nil(t, p.EnactedEpoch, "enacted_epoch")
	testutils.Nil(t, p.DroppedEpoch, "dropped_epoch")
	testutils.Nil(t, p.ExpiredEpoch, "expired_epoch")
	testutils.Nil(t, p.MetaComment, "meta_comment")
	ps := string(p.ParamProposal)
	testutils.Assert(t, ps == "null" || ps == "", "param_proposal = %q, want null", ps)
}

func TestGovernanceProposalList(t *testing.T) {
	client, cap := govClient(t, govProposalJSON)
	res, err := client.GetProposalList(context.Background(), nil)
	mockNoErr(t, err)
	govExpect(t, cap, "GET", "/proposal_list", nil, "")
	govCheckProposal(t, res.Data[0])
}

func TestGovernanceVoterProposalList(t *testing.T) {
	client, cap := govClient(t, govProposalJSON)
	res, err := client.GetVoterProposalList(context.Background(), govDRep, nil)
	mockNoErr(t, err)
	govExpect(t, cap, "GET", "/voter_proposal_list", map[string]string{"_voter_id": govDRep}, "")
	govCheckProposal(t, res.Data[0])
	_, err = client.GetVoterProposalList(context.Background(), "", nil)
	mockNoErr(t, err)
	govExpect(t, cap, "GET", "/voter_proposal_list", nil, "")
}

func TestGovernanceProposalVotingSummary(t *testing.T) {
	client, cap := govClient(t, `[{"proposal_type":"ParameterChange","epoch_no":520,
"drep_yes_votes_cast":10,"drep_active_yes_vote_power":"100","drep_yes_vote_power":"110","drep_yes_pct":55.5,
"drep_no_votes_cast":3,"drep_active_no_vote_power":"30","drep_no_vote_power":"33","drep_no_pct":16.5,
"drep_abstain_votes_cast":2,"drep_active_abstain_vote_power":"20","drep_always_no_confidence_vote_power":"5","drep_always_abstain_vote_power":"6",
"pool_yes_votes_cast":4,"pool_active_yes_vote_power":"40","pool_yes_vote_power":"44","pool_yes_pct":60.25,
"pool_no_votes_cast":1,"pool_active_no_vote_power":"10","pool_no_vote_power":"11","pool_no_pct":10.5,
"pool_abstain_votes_cast":1,"pool_active_abstain_vote_power":"12","pool_passive_always_abstain_votes_assigned":7,"pool_passive_always_abstain_vote_power":"70",
"pool_passive_always_no_confidence_votes_assigned":8,"pool_passive_always_no_confidence_vote_power":"80",
"committee_yes_votes_cast":5,"committee_yes_pct":71.4,"committee_no_votes_cast":1,"committee_no_pct":14.3,"committee_abstain_votes_cast":1}]`)
	res, err := client.GetProposalVotingSummary(context.Background(), koios.ProposalID(govProposal), nil)
	mockNoErr(t, err)
	govExpect(t, cap, "GET", "/proposal_voting_summary", map[string]string{"_proposal_id": govProposal}, "")
	s := res.Data[0]
	testutils.Equal(t, "ParameterChange", s.ProposalType, "type")
	testutils.Equal(t, koios.EpochNo(520), s.EpochNo, "epoch")
	testutils.Equal(t, uint(10), s.DRepYesVotesCast, "drep yes cast")
	testutils.Equal(t, "100", s.DRepActiveYesVotePower.String(), "drep active yes")
	testutils.Equal(t, "110", s.DRepYesVotePower.String(), "drep yes power")
	testutils.Equal(t, 55.5, s.DRepYesPct, "drep yes pct")
	testutils.Equal(t, uint(3), s.DRepNoVotesCast, "drep no cast")
	testutils.Equal(t, 16.5, s.DRepNoPct, "drep no pct")
	testutils.Equal(t, uint(2), s.DRepAbstainVotesCast, "drep abstain cast")
	testutils.Equal(t, "20", s.DRepActiveAbstainVotePower.String(), "drep abstain power")
	testutils.Equal(t, "5", s.DRepAlwaysNoConfidenceVotePower.String(), "drep no confidence")
	testutils.Equal(t, "6", s.DRepAlwaysAbstainVotePower.String(), "drep always abstain")
	testutils.Equal(t, uint(4), s.PoolYesVotesCast, "pool yes cast")
	testutils.Equal(t, 60.25, s.PoolYesPct, "pool yes pct")
	testutils.Equal(t, "11", s.PoolNoVotePower.String(), "pool no power")
	testutils.Equal(t, uint(1), s.PoolAbstainVotesCast, "pool abstain cast")
	testutils.Equal(t, uint(7), s.PoolPassiveAlwaysAbstainVotesAssigned, "pool passive abstain n")
	testutils.Equal(t, "70", s.PoolPassiveAlwaysAbstainVotePower.String(), "pool passive abstain power")
	testutils.Equal(t, uint(8), s.PoolPassiveAlwaysNoConfidenceVotesAssigned, "pool passive noconf n")
	testutils.Equal(t, "80", s.PoolPassiveAlwaysNoConfidenceVotePower.String(), "pool passive noconf power")
	testutils.Equal(t, uint(5), s.CommitteeYesVotesCast, "cc yes cast")
	testutils.Equal(t, 71.4, s.CommitteeYesPct, "cc yes pct")
	testutils.Equal(t, 14.3, s.CommitteeNoPct, "cc no pct")
	testutils.Equal(t, uint(1), s.CommitteeAbstainVotesCast, "cc abstain")

	_, err = client.GetProposalVotingSummary(context.Background(), "", nil)
	testutils.ErrorIs(t, err, koios.ErrNoProposalID)
}

func TestGovernanceProposalVotes(t *testing.T) {
	client, cap := govClient(t, `[{"block_time":1506203091,"voter_role":"DRep","voter_id":"`+govDRep+`","voter_hex":"2f14","voter_has_script":false,"vote":"No","meta_url":null,"meta_hash":null}]`)
	res, err := client.GetProposalVotes(context.Background(), koios.ProposalID(govProposal), nil)
	mockNoErr(t, err)
	govExpect(t, cap, "GET", "/proposal_votes", map[string]string{"_proposal_id": govProposal}, "")
	v := res.Data[0]
	testutils.Equal(t, "DRep", v.VoterRole, "role")
	testutils.Equal(t, govDRep, v.VoterID, "voter")
	testutils.Equal(t, "2f14", v.VoterHex, "hex")
	testutils.Equal(t, false, v.VoterHasScript, "script")
	testutils.Equal(t, "No", v.Vote, "vote")
	testutils.Equal(t, int64(1506203091), v.BlockTime.Unix(), "block_time")
	_, err = client.GetProposalVotes(context.Background(), "", nil)
	testutils.ErrorIs(t, err, koios.ErrNoProposalID)
}

func TestGovernanceVoteList(t *testing.T) {
	client, cap := govClient(t, `[{"vote_tx_hash":"`+govTx+`","voter_role":"SPO","voter_id":"`+govPool+`","proposal_id":"`+govProposal+`","proposal_tx_hash":"abcd","proposal_index":3,"proposal_type":"InfoAction","epoch_no":512,"block_height":10500000,"block_time":1506203091,"vote":"Abstain","meta_url":"https://example.org/v","meta_hash":"ee","meta_json":{"a":1}}]`)
	res, err := client.GetVoteList(context.Background(), nil)
	mockNoErr(t, err)
	govExpect(t, cap, "GET", "/vote_list", nil, "")
	v := res.Data[0]
	testutils.Equal(t, koios.TxHash(govTx), v.VoteTxHash, "tx")
	testutils.Equal(t, "SPO", v.VoterRole, "role")
	testutils.Equal(t, govPool, v.VoterID, "voter")
	testutils.Equal(t, uint(3), v.ProposalIndex, "index")
	testutils.Equal(t, "InfoAction", v.ProposalType, "type")
	testutils.Equal(t, koios.EpochNo(512), v.EpochNo, "epoch")
	testutils.Equal(t, koios.BlockNo(10500000), v.BlockHeight, "height")
	testutils.Equal(t, "Abstain", v.Vote, "vote")
	testutils.Equal(t, "https://example.org/v", *v.MetaURL, "meta_url")
	testutils.Equal(t, `{"a":1}`, string(v.MetaJSON), "meta_json")
}

func TestGovernancePoolVotingPowerHistory(t *testing.T) {
	client, cap := govClient(t, `[{"pool_id_bech32":"`+govPool+`","epoch_no":510,"amount":"2200000000"},{"pool_id_bech32":"`+govPool+`","epoch_no":511,"amount":null}]`)
	epoch := koios.EpochNo(510)
	res, err := client.GetPoolVotingPowerHistory(context.Background(), &epoch, koios.PoolID(govPool), nil)
	mockNoErr(t, err)
	govExpect(t, cap, "GET", "/pool_voting_power_history", map[string]string{"_epoch_no": "510", "_pool_bech32": govPool}, "")
	testutils.Equal(t, koios.PoolID(govPool), res.Data[0].PoolID, "pool")
	testutils.Equal(t, koios.EpochNo(510), res.Data[0].EpochNo, "epoch")
	testutils.Equal(t, "2200000000", res.Data[0].Amount.String(), "amount")
	testutils.Nil(t, res.Data[1].Amount, "null amount should decode to nil")
	_, err = client.GetPoolVotingPowerHistory(context.Background(), nil, "", nil)
	mockNoErr(t, err)
	govExpect(t, cap, "GET", "/pool_voting_power_history", nil, "")
}

func TestGovernanceRequestOptionsPreserved(t *testing.T) {
	client, cap := govClient(t, `[]`)
	opts := client.NewRequestOptions()
	opts.QuerySet("order", "block_time.desc")
	_, err := client.GetDRepVotes(context.Background(), koios.DRepID(govDRep), opts)
	mockNoErr(t, err)
	govExpect(t, cap, "GET", "/drep_votes", map[string]string{"order": "block_time.desc", "_drep_id": govDRep}, "")
}
