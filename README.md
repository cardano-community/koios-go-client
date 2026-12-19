![Koios Go](./koios-go.png)

<h1>Koios API Client Library for Go</h1>

**[Koios API] is Elastic Cardano Query Layer!**


> A consistent query layer for developers to build upon Cardano, 
> with multiple, redundant endpoints that allow for easy scalability.

**[Koios API] Client Library for Go**

[![PkgGoDev](https://pkg.go.dev/badge/github.com/cardano-community/koios-go-client/v5)](https://pkg.go.dev/github.com/cardano-community/koios-go-client/v5)

**Requirements:** Go 1.27.5 or newer.

```shell
go get github.com/cardano-community/koios-go-client/v5
```

```go
...
import (
  "github.com/cardano-community/koios-go-client/v5" // imports as package "koios"
)
...
```

**There is CLI Application to interact with [Koios API] from Command-line see:**

[koios cli repository for souce and installing instruction of koios cli][koios-cli]

**Build Status**

[![linux](https://github.com/cardano-community/koios-go-client/workflows/linux/badge.svg)](https://github.com/cardano-community/koios-go-client/actions/workflows/linux.yml)
[![macos](https://github.com/cardano-community/koios-go-client/workflows/macos/badge.svg)](https://github.com/cardano-community/koios-go-client/actions/workflows/macos.yml)
[![windows](https://github.com/cardano-community/koios-go-client/workflows/windows/badge.svg)](https://github.com/cardano-community/koios-go-client/actions/workflows/windows.yml)

**Koios API Endpoint Tests**

[![mainnet](https://github.com/cardano-community/koios-go-client/actions/workflows/test-mainnet.yml/badge.svg)](https://github.com/cardano-community/koios-go-client/actions/workflows/test-mainnet.yml)
[![guild](https://github.com/cardano-community/koios-go-client/actions/workflows/test-guild.yml/badge.svg)](https://github.com/cardano-community/koios-go-client/actions/workflows/test-guild.yml)
[![preview](https://github.com/cardano-community/koios-go-client/actions/workflows/test-preview.yml/badge.svg)](https://github.com/cardano-community/koios-go-client/actions/workflows/test-preview.yml)
[![preprod](https://github.com/cardano-community/koios-go-client/actions/workflows/test-preprod.yml/badge.svg)](https://github.com/cardano-community/koios-go-client/actions/workflows/test-preprod.yml)

**Development Status**

![GitHub last commit](https://img.shields.io/github/last-commit/cardano-community/koios-go-client)
[![codecov](https://codecov.io/gh/cardano-community/koios-go-client/branch/main/graph/badge.svg?token=FA1KGG6ZQ5)](https://codecov.io/gh/cardano-community/koios-go-client)
[![codeql](https://github.com/cardano-community/koios-go-client/workflows/codeql/badge.svg)](https://github.com/cardano-community/koios-go-client/actions/workflows/codeql.yml)
[![misspell](https://github.com/cardano-community/koios-go-client/workflows/misspell/badge.svg)](https://github.com/cardano-community/koios-go-client/actions/workflows/misspell.yml)
[![Go Report Card](https://goreportcard.com/badge/github.com/cardano-community/koios-go-client/v5)](https://goreportcard.com/report/github.com/cardano-community/koios-go-client/v5)

---

- [Usage](#usage)
  - [Basic usage](#basic-usage)
  - [Concurrency using goroutines](#concurrency-using-goroutines)
- [Migrating from v4](#migrating-from-v4)
- [Math on ada, assets and tokens).](#math-on-ada-assets-and-tokens)
- [Contributing](#contributing)
  - [Code of Conduct](#code-of-conduct)
  - [Got a Question or Problem?](#got-a-question-or-problem)
  - [Issues and Bugs](#issues-and-bugs)
  - [Feature Requests](#feature-requests)
  - [Submission Guidelines](#submission-guidelines)
    - [Submitting an Issue](#submitting-an-issue)
    - [Submitting a Pull Request (PR)](#submitting-a-pull-request-pr)
    - [After your pull request is merged](#after-your-pull-request-is-merged)
  - [Coding Rules](#coding-rules)
  - [Commit Message Guidelines](#commit-message-guidelines)
    - [Commit Message Format](#commit-message-format)
    - [Revert](#revert)
    - [Type](#type)
    - [Scope](#scope)
    - [Subject](#subject)
    - [Body](#body)
    - [Footer](#footer)
  - [Development Documentation](#development-documentation)
    - [Setup your machine](#setup-your-machine)
- [Credits](#credits)

---

## Usage

See Godoc [![PkgGoDev](https://pkg.go.dev/badge/github.com/cardano-community/koios-go-client/v5)](https://pkg.go.dev/github.com/cardano-community/koios-go-client/v5)

Additionally you can find all usecases by looking source of `koio-cli` Command-line application [koios-cli] which utilizes entire API of this library.

**NOTE**

Library normalizes some of the API responses and constructs Typed response for each end point.
If you wish to work with `*http.Response` directly you can do so by using api client `GET,POST, HEAD` methods.

### Basic usage

```go
package main

import (
	"context"
	"fmt"
	"log"

	koios "github.com/cardano-community/koios-go-client/v5"
)

func main() {
  // Call to koios.New without options is same as calling it with default opts.
  // See godoc for available configuration options.
  // api, err := koios.New(
  // 	koios.Host(koios.MainnetHost),
  // 	koios.APIVersion(koios.DefaultAPIVersion),
  // 	koios.Port(koios.DefaultPort),
  // 	koios.Scheme(koios.DefaultScheme),
  // 	koios.HTTPClient(nil),
  // ).
  api, err := koios.New()
  if err != nil {
    log.Fatal(err)
  }

  res, err := api.GetTip(context.Background(), nil)
  if err != nil {
	  log.Fatal(err)
  }
  fmt.Println("status: ", res.Status)
  fmt.Println("statu_code: ", res.StatusCode)

  fmt.Println("abs_slot: ", res.Data.AbsSlot)
  fmt.Println("block_no: ", res.Data.BlockNo)
  fmt.Println("block_time: ", res.Data.BlockTime)
  fmt.Println("epoch_no: ", res.Data.EpochNo)
  fmt.Println("epoch_slot: ", res.Data.EpochSlot)
  fmt.Println("hash: ", res.Data.Hash)
}
```

### Concurrency using goroutines

This library is thread-safe so you can freerly use same api client instance passing it to your goroutines.

**Following example uses goroutines to query chain tip from different endpoints.**

```go
func main() {
  api, _ := koios.New(
    // limit client to 1 request per second (burst of 1) even though
    // this example will send requests in goroutines.
    koios.RateLimit(1),
  )
  ctx := context.Background()
  var wg sync.WaitGroup
  servers := []string{
    koios.GuildHost,
    koios.PreviewHost,
    koios.PreProdHost,
    koios.MainnetHost,
  }

  // Thanks to rate limit option requests will be made
  // once in a second.
  for _, host := range servers {
    wg.Add(1)
    go func(ctx context.Context, host string) {
      defer wg.Done()
      // switching host by creating light clone of client
      // with new options
      client, err := api.WithOptions(koios.Host(host))
      if err != nil {
        log.Println("Host: ", host, "error: ", err)
        return
      }
      res, err := client.GET(ctx, "/tip", nil)
      if err != nil {
        log.Println("Host: ", host, "error: ", err)
        return
      }
      defer res.Body.Close()
      body, err := io.ReadAll(res.Body)
      if err != nil {
        log.Println("Host: ", host, "error: ", err)
        return
      }
      fmt.Println("Host: ", host)
      fmt.Println("Response: ", string(body))
    }(ctx, host)
  }

  wg.Wait()
}
```

## Migrating from v4

v5 follows the Koios API v1.4.2 specification. Update the import path to
`github.com/cardano-community/koios-go-client/v5` and review the following
breaking changes.

v5 requires Go 1.27.5 or newer.

**Removed**

- `CollectRequestsStats` option; use `EnableRequestsStats`.
- `TX` and the `EUTxO` embedding in transaction info; `GetTxInfo` now returns `[]TxInfo`
  with `Inputs` and `Outputs` as `[]TxUTxO`.
- `Block.UnmarshalJSON` workaround for the legacy `epoch` field; only `epoch_no` is read.
- `PoolStatus` from `PoolRelays`, `PoolMetadata` and `PoolUpdateInfo`, which the API does not return.
- The `epoch` argument of `GetAccountHistory`; `/account_history` takes no epoch.
- `TxUTxOsResponse` and the misspelled `AccetNameASCII` field.
- The `cbor:` struct tags on `TxInfo` and `EUTxO`.

**Signatures**

- `GetTxInfo(ctx, txs, flags *TxInfoFlags, opts)` selects the optional sections of the
  result (`_inputs`, `_metadata`, `_assets`, `_withdrawals`, `_certs`, `_scripts`,
  `_bytecode`, `_governance`). A nil `flags` requests none of them.
- The optional epoch of `GetAccountRewards`, `GetAccountRewardHistory` and `GetPoolInvalidDelegators` is a `*EpochNo`;
  nil omits it, so epoch 0 can be requested.
- `GetAssets(ctx, policy, name, opts)` takes the `_asset_policy` and `_asset_name` filters.
- `GetAssetInfo` and `GetAssetUTxOs` accept assets with an empty name; `GetAssetAddresses`,
  `GetAssetSummary` and `GetAssetNftAddress` omit `_asset_name` when the name is empty.
- An empty `_asset_policy` (`GetAssets`) or pool id (`GetPoolInvalidDelegators`) returns
  `ErrNoPolicyID` or `ErrNoPoolID` instead of sending the request.
- Request errors keep the Koios error body in `Response.Error` and release the connection.
- `GetAccountTxs` sends `_after_block_height` (previously `after_block_height`) and accepts nil options.

**Types**

- `UTxO` follows `/utxo_info`: `Address` and `StakeAddress` are plain `Address` values,
  the JSON key of `StakeAddress` is `stake_address`, `PaymentCred` is not a pointer,
  and `InlineDatum` and `ReferenceScript` are typed (`*InlineDatum`, `*ReferenceScript`).
- Transaction inputs, outputs and collateral use the new `TxUTxO` (`payment_addr`, `stake_addr`).
  `TxInfo.CollateralOutput` is a `*TxCollateralOutput`: the API sends a single object whose
  `asset_list` is not a JSON array, so it is kept as raw JSON.
- `Timestamp.UnmarshalJSON` accepts quoted integers and returns an error for any other
  non-integer value (it used to decode it silently to the zero time); `null` is still zero.
- `TxInfo.InvalidBefore` and `InvalidAfter` are `*Slot`; `Slot` gained `UnmarshalJSON`, which
  decodes numbers and quoted numbers, and rejects values that overflow, `""` and `"null"`.
- `TxInfo.ReferenceInputs` and `CollateralInputs` are `[]TxUTxO`.
- `omitempty` was removed from the JSON tags of `TxInfo` and its nested types, so marshalling
  now emits empty fields. `TxInfo` gained fields such as `TreasuryDonation`, `VotingProcedures`
  and `ProposalProcedures`.
- JSON tag fixes: the key of `PoolListItem.RetiringEpoch` is now `retiring_epoch` (the old tag
  had `.omitempty` in the name); the stray trailing comma was removed from the `Relay.Ipv4` and
  `Ipv6` tags, their keys `ipv4` and `ipv6` are unchanged.
- `DefaultOrigin` now ends in `/v5`, so the default `Origin` header changes.
- `TxInfo.NativeScripts` is `[]TxNativeScript`; `PlutusContract` carries the spent input,
  redeemer and datum. `TxStatus.Confirmations` is `*uint64`.
- `TxCbor.ValidContract` is a `*bool`: nil means the server did not send `valid_contract`
  (Koios API before v1.4.3), which is no longer read as a failed contract.
- `Genesis.AlonzoGenesis` is a `string` holding a JSON document.
- `EpochParams`: `MaxTxExMem`, `MaxTxExSteps`, `MaxBlockExMem`, `MaxBlockExSteps` and
  `MaxValSize` are `int64`; governance parameters were added.
- `AccountListResponse.Data` is `[]AccountListItem`; `AccountInfo` gained `DelegatedDRep`,
  `Deposit` and `ProposalRefund` (read from `proposal_refund`).
- `TokenRegistryMetadata` (nested in `/asset_info`) lost `policy_id` and `asset_name` and gained `name`;
  `/asset_token_registry` returns `TokenRegistryAsset`. `AssetSummary` no longer embeds `Asset`.
  `AssetMintTX.Metadata` is `[]json.RawMessage`.
- `PoolInfo.MetaJSON` and `PoolUpdateInfo.MetaJSON` are pointers; `Margin` and `LiveSaturation`
  are `float64`; `PoolListItem.Margin` and `PoolHistory.EpochROS` are `float64`.
- `ScriptRedeemer.UnitMem` and `UnitSteps` are `decimal.Decimal` and `DatumValue` is `json.RawMessage`.
  `ScriptInfo`, `NativeScript` and `PlutusScriptListItem` use `ScriptHash`.

**Behavior changes**

- Every 2xx status is a success (206 for paged requests, 204 decodes to an empty result);
  only statuses outside 200-299 return `ErrResponse`.
- Page 0 or page size 0 returns `ErrInvalidPagination` and nothing is sent.
- `WithOptions` keeps the parent's auth and gets its own copy of the `http.Client`, so
  changing the derived client no longer affects the parent.
- Requests with `EnableRequestsStats` go through `http.Client.Do`, so `Timeout`, redirects
  and the cookie jar apply to them too.
- `GetTokenAuthInfo` no longer prints to stdout; the error is returned wrapped in `ErrAuth`.
- `RequestOptions.Clone` deep-copies the query, and `QueryApply` and `HeaderApply` keep all
  values of a key.
- The `User-Agent` reports the version of this module and its repository URL.
- Error responses with a non-JSON body keep the HTTP status text as the message.
- `AuthTierPublic` and `AuthTierFree` replace the misspelled `AutTierPublic` and `AutTierFree`
  (kept as deprecated aliases); all tier constants are now typed `AuthTier`.
- `RateLimit(n)` now sustains n requests per second with a burst of n (it used to sustain
  1 per second) and returns `ErrRateLimitRange` outside 1-255.
- `GetBlockInfo`, `GetBlockTxs`, `GetDatumInfo` and `GetPoolInfo` return the error of the
  underlying plural call, and `GetPoolInfo` returns `ErrNoData` for an empty result instead
  of nil data without an error.
- `Timeout` returns `ErrHTTPClientTimeoutSetting` for a zero or negative duration, and
  `HTTPClient` works on a copy, so the `http.Client` you pass in is no longer modified.
- Responses with `Content-Encoding: deflate` are decoded as zlib (falling back to raw flate),
  and error responses are returned with the body already decoded and `Content-Encoding` removed.
- `Port(0)` returns `ErrInvalidPort`. Every other port is applied (ports below 80 used to be
  ignored), and the port is omitted from the URL only when it is the default of the scheme
  (80 for `http`, 443 for `https`); the result no longer depends on the order of the `Host`,
  `Port` and `Scheme` options.
- `GetPoolUpdates` with a non-empty pool id that is not valid returns `ErrInvalidPoolID` and
  sends nothing (it used to drop the filter and list the updates of all pools). An empty
  pool id still lists all pools.
- `DatumHash` and `BlockHash` marshal as valid JSON strings (special characters are escaped);
  an empty value is still `null`. `DatumHash.MarshalJSON` has a value receiver.
- `Response.Error.Code` is set from the HTTP status for every error, not only when
  `EnableRequestsStats` is on.
- When the context is canceled, the response body is drained and closed, so the connection
  returns to the pool.

**Added**

New exported errors: `ErrInvalidPort`, `ErrInvalidPoolID` and
`ErrInvalidPagination`; see the behavior changes above for when they are returned.

New endpoints: the governance endpoints (`/drep_*`, `/committee_*`, `/proposal_*`,
`/voter_proposal_list`, `/vote_list`, `/pool_votes`, `/pool_voting_power_history`),
`/era_summaries`, `/cli_protocol_params`, `/block_tx_cbor`, `/block_tx_info`,
`/tx_cbor`, `/tx_by_metalabel`, `/tx_outs_epoch`, `/tx_utxos`, `/address_list`, `/address_outputs`,
`/account_reward_history`, `/account_update_history`, `/account_stake_history`,
`/pool_invalid_delegators`, `/pool_owner_history`, `/pool_groups`, `/pool_calidus_keys`,
`/reference_script_utxos` and `/ogmios`.

## Math on ada, assets and tokens).

Library uses [`decimal.Decimal`](https://pkg.go.dev/badge/github.com/shopspring/decimal) data type to represent lovelace and coin values.  
Which provides arbitrary-precision fixed-point decimal numbers in go.

**For decimal package API see**

[![](https://pkg.go.dev/badge/github.com/shopspring/decimal)](https://pkg.go.dev/github.com/shopspring/decimal)

## Contributing

We would love for you to contribute to [Koios API Client Library for Go][github] and help make it even better than it is today! As a contributor, here are the guidelines we would like you to follow:

- [Usage](#usage)
  - [Basic usage](#basic-usage)
  - [Concurrency using goroutines](#concurrency-using-goroutines)
- [Math on ada, assets and tokens).](#math-on-ada-assets-and-tokens)
- [Contributing](#contributing)
  - [Code of Conduct](#code-of-conduct)
  - [Got a Question or Problem?](#got-a-question-or-problem)
  - [Issues and Bugs](#issues-and-bugs)
  - [Feature Requests](#feature-requests)
  - [Submission Guidelines](#submission-guidelines)
    - [Submitting an Issue](#submitting-an-issue)
    - [Submitting a Pull Request (PR)](#submitting-a-pull-request-pr)
    - [After your pull request is merged](#after-your-pull-request-is-merged)
  - [Coding Rules](#coding-rules)
  - [Commit Message Guidelines](#commit-message-guidelines)
    - [Commit Message Format](#commit-message-format)
    - [Revert](#revert)
    - [Type](#type)
    - [Scope](#scope)
    - [Subject](#subject)
    - [Body](#body)
    - [Footer](#footer)
  - [Development Documentation](#development-documentation)
    - [Setup your machine](#setup-your-machine)
- [Credits](#credits)

### Code of Conduct

Help us keep [Koios API Client Library for Go][github] open and inclusive. Please read and follow our [Code of Conduct][coc]

---

### Got a Question or Problem?

Do not open issues for general support questions as we want to keep GitHub issues for bug reports and feature requests. You've got much better chances of getting your question answered on [Koios Telegram Group](https://t.me/joinchat/+zE4Lce_QUepiY2U1)

---

### Issues and Bugs

If you find a bug in the source code, you can help us by
[submitting an issue](#submitting-an-issue) to our [GitHub Repository][github]. Even better, you can
[submit a Pull Request](#submitting-a-pull-request-pr) with a fix.

---

### Feature Requests

You can *request* a new feature by [submitting an issue](#submitting-an-issue) to our GitHub
Repository. If you would like to *implement* a new feature, please submit an issue with
a proposal for your work first, to be sure that we can use it.
Please consider what kind of change it is:

* For a **Major Feature**, first open an issue and outline your proposal so that it can be
discussed. This will also allow us to better coordinate our efforts, prevent duplication of work,
and help you to craft the change so that it is successfully accepted into the project.
* **Small Features** can be crafted and directly [submitted as a Pull Request](#submitting-a-pull-request-pr).

---

### Submission Guidelines

#### Submitting an Issue

Before you submit an issue, please search the issue tracker, maybe an issue for your problem already exists and the discussion might inform you of workarounds readily available.

You can file new issues by filling out our [new issue form](https://github.com/cardano-community/koios-go-client/issues/new).

---

#### Submitting a Pull Request (PR)

Before you submit your Pull Request (PR) consider the following guidelines:

1. Search [GitHub](https://github.com/cardano-community/koios-go-client/pulls) for an open or closed PR that relates to your submission. You don't want to duplicate effort.
2. Fork the [cardano-community/koios-go-client][github] repo.
3. Setup you local repository

    ```shell
    git@github.com:<your-github-username>/koios-go-client.git
    cd koios-go-client
    git remote add upstream git@github.com:cardano-community/koios-go-client.git
    ```
4. Make your changes in a new git branch and ensure that you always start from up to date main branch. **Repeat this step every time you are about to start woking on new PR**.

    e.g. Start new change work to update readme:
    ```shell
    # if you are not in main branch e.g. still on previous work branch
    git checkout main
    git pull --ff upstream main
    git checkout -b update-readme main
    ```
5. Create your patch, **including appropriate test cases**.
6. Follow our [Coding Rules](#coding-rules).
7. If changes are in source code except documentations then run the full test suite, as described in the [developer documentation](#development-documentation), and ensure that all tests pass.
8.  Commit your changes using a descriptive commit message that follows our
  [commit message conventions](#commit-message-guidelines). Adherence to these conventions
  is necessary because release notes are automatically generated from these messages.

     ```shell
     git add -A
     git commit --signoff
     # or in short
     git commit -sm"docs(markdown): update readme examples"
     ```
9. Push your branch to GitHub:

    ```shell
    git push -u origin update-readme
    ```
10. In GitHub, send a pull request to `main` branch.
* If we suggest changes then:
  * Make the required updates.
  * Re-run the test suites to ensure tests are still passing.
  * Rebase your branch and force push to your GitHub repository (this will update your Pull Request):

     ```shell
    git fetch --all
    git rebase upstream main
    git push -uf origin update-readme
    ```
That's it! Thank you for your contribution!

---

#### After your pull request is merged

After your pull request is merged, you can safely delete your branch and pull the changes from the main (upstream) repository:

* Delete the remote branch on GitHub either through the GitHub web UI or your local shell as follows:
  
    ```shell
    git push origin --delete update-readme
    ```
* Check out the main branch:
  
    ```shell
    git checkout main -f
    ```

* Delete the local branch:

    ```shell
    git branch -D update-readme
    ```
* Update your master with the latest upstream version:

    ```shell
    git pull --ff upstream main
    ```
---

### Coding Rules

To ensure consistency throughout the source code, keep these rules in mind as you are working:

* All features or bug fixes **must be tested** by one or more specs (unit-tests).
* Tests assert with [`github.com/happy-sdk/happy/pkg/devel/testutils`](https://pkg.go.dev/github.com/happy-sdk/happy/pkg/devel/testutils) (`testutils.Equal(t, want, got)`, `testutils.NoError`, ...) instead of hand-written `if got != want { t.Errorf(...) }` checks. A failed assertion does not stop the test; check its result (or use `mockNoErr` / `mockLen`) when the code that follows depends on it.
* All public API methods **must be documented**.

---

### Commit Message Guidelines

[![Conventional Commits](https://img.shields.io/badge/Conventional%20Commits-1.0.0-yellow.svg)](https://conventionalcommits.org)

We have very precise rules over how our git commit messages can be formatted. This leads to **more readable messages** that are easy to follow when looking through the **project history**. Commit messages should be well formatted, and to make that "standardized", we are using Conventional Commits. Our release workflow uses these rules to generate changelogs.

---

#### Commit Message Format

Each commit message consists of a **header**, a **body** and a **footer**.  The header has a special format that includes a **type**, a **scope** and a **subject**:

```
<type>(<scope>): <subject>
<BLANK LINE>
<body>
<BLANK LINE>
<footer>
```

*When maintainers are merging PR merge commit should be edited:*

```
<type>(<scope>): <subject> (#pr)
<BLANK LINE>
<body>
<BLANK LINE>
<footer>
```

The **header** is mandatory and the **scope** of the header is optional.

Any line of the commit message cannot be longer 100 characters! This allows the message to be easier to read on GitHub as well as in various git tools.

The footer should contain a [closing reference to an issue](https://help.github.com/articles/closing-issues-via-commit-messages/) if any.

Samples:

```
docs(markdown): update readme examples

```

```
fix(endpoint): update Tip endpoint to latest specs.

description of your change.
```

```
refactor(client): change Client GET function signature

change order of client GET method arguments.

BREAKING CHANGE: Clien.Get signature has changed
```

---

#### Revert

If the commit reverts a previous commit, it should begin with `revert: `, followed by the header of the reverted commit. In the body it should say: `This reverts commit <hash>.`, where the hash is the SHA of the commit being reverted.

---

#### Type

Must be one of the following:

* **build**: Changes that affect the build system or external dependencies (example scopes: goreleaser, taskfile)
* **chore**: Other changes that don't modify src or test files.
* **ci**: Changes to our CI configuration files and scripts.
* **dep**: Changes related to dependecies e.g. `go.mod`
* **docs**: Documentation only changes (example scopes: markdown, godoc)
* **feat**: A new feature
* **fix**: A bug fix
* **perf**: A code change that improves performance
* **refactor**: A code change that neither fixes a bug nor adds a feature
* **revert**: Reverts a previous commit
* **style**: Changes that do not affect the meaning of the code (white-space, formatting, missing semi-colons, etc)
* **test**: Adding missing tests or correcting existing tests

---

#### Scope

The following is the list of supported scopes:

| scope | description |
| --- | --- |
| **client** | API client related changes |
| **endpoint** | Changes related to api endpoints |
| **godoc** | Go documentation |
| **markdown** | Markdown files |

---

#### Subject

The subject contains a succinct description of the change:

* use the imperative, present tense: "change" not "changed" nor "changes"
* don't capitalize the first letter
* no dot (.) at the end
  
#### Body
Just as in the **subject**, use the imperative, present tense: "change" not "changed" nor "changes".
The body should include the motivation for the change and contrast this with previous behavior.

#### Footer
The footer should contain any information about **Breaking Changes** and is also the place to
reference GitHub issues that this commit **Closes**.

**Breaking Changes** should start with the word `BREAKING CHANGE:` with a space or two newlines. The rest of the commit message is then used for this.

A detailed explanation can be found in this [document][commit-message-format].

---

### Development Documentation

#### Setup your machine

**Prerequisites:**

* Working Go environment. [See the install instructions for Go](http://golang.org/doc/install.html).
* [golangci-lint](https://golangci-lint.run/usage/install/#local-installation) - Go linters aggregator should be installed
* [taskfile](https://taskfile.dev/#/installation) - task runner / build tool should be installed
* [svu](https://github.com/caarlos0/svu#install) - Semantic Version Util tool should be installed
* Fork the [cardano-community/koios-go-client][github] repo.
* Setup you local repository

    ```shell
    git@github.com:<your-github-username>/koios-go-client.git
    cd koios-go-client
    git remote add upstream git@github.com:cardano-community/koios-go-client.git
    ```

**Setup local env**

```shell
task setup
```

**Lint your code**

```shell
task lint
```

**Test your change**

```shell
task test
```


**View code coverage report from in browser (results from `task test`)**

```shell
task cover
```

## Credits

[![GitHub contributors](https://img.shields.io/github/contributors/cardano-community/koios-go-client?style=flat-square)](https://github.com/cardano-community/koios-go-client/graphs/contributors)

<sub>**Original author.**</sub>  
<sup>koios-go-client was moved under Cardano Community from <a href="https://github.com/howijd/koios-rest-go-client">howijd/koios-rest-go-client</a></sup>

<sub>**Koios Go banner design.**</sub>  
<sup>Koios Go banner was designed by Egon Elbre <a href="https://egonelbre.com/" target="_blank">egonelbre.com</a></sup>

<!-- LINKS -->
[Koios API]: https://koios.rest "Koios API"
[github.com/shopspring/decimal]: https://github.com/shopspring/decimal
[coc]: https://github.com/cardano-community/.github/blob/main/CODE_OF_CONDUCT.md
[github]: https://github.com/cardano-community/koios-go-client
[koios-cli]: https://github.com/cardano-community/koios-cli "cardano-community/koios-cli"


