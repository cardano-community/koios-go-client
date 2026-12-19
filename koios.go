// SPDX-License-Identifier: Apache-2.0
//
// Copyright © 2022 The Cardano Community Authors

// Package koios provides api client library to interact with Koios API
// endpoints and Cardano Blockchain. Sub package ./cmd/koios-rest
// provides cli application.
// Koios is best described as a Decentralized and Elastic RESTful query layer
// for exploring data on Cardano blockchain to consume within
// applications/wallets/explorers/etc.
package koios // imports as package "koios"

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"runtime"
	"runtime/debug"
	"strconv"
	"strings"
	"time"

	"github.com/shopspring/decimal"
	"golang.org/x/text/cases"
	"golang.org/x/text/language"
)

const (
	// MainnetHost is primay and default api host.
	MainnetHost = "api.koios.rest"
	// MainnetHostEU is main net api host in EU.
	MainnetHostEU = "eu-api.koios.rest"
	// GuildnetHost is Guild network host.
	GuildHost = "guild.koios.rest"
	// PreviewHost is Preview network host.
	PreviewHost = "preview.koios.rest"
	// PreProdHost is Pre Production network host.
	PreProdHost = "preprod.koios.rest"
	// DefaultAPIVersion is openapi spec version e.g. /v1.
	DefaultAPIVersion = "v1"
	// DefaultPort default port used by api client.
	DefaultPort uint16 = 443
	// DefaultSchema default schema used by api client.
	DefaultScheme = "https"
	// DefaultRateLimit is default rate limit used by api client.
	DefaultRateLimit int = 10 // https://api.koios.rest/#overview--limits
	// DefaultOrigin is default origin header used by api client.
	DefaultOrigin = "https://github.com/cardano-community/koios-go-client/v5"
	// PageSize is default page size used by api client.
	PageSize       uint = 1000
	DefaultTimeout      = 30 * time.Second
)

// Predefined errors used by the library.
var (
	ErrURLValuesLenght          = errors.New("if presenent then only single url.Values should be provided")
	ErrHTTPClientTimeoutSetting = errors.New("http.Client.Timeout should never be 0 in production")
	ErrHTTPClientChange         = errors.New("http.Client can only be set as option to koios.New")
	ErrOriginSet                = errors.New("origin can only be set as option to koios.New")
	ErrInvalidPort              = errors.New("port must be between 1-65535")
	ErrRateLimitRange           = errors.New("rate limit must be between 1-255 requests per sec")
	ErrResponseIsNotJSON        = errors.New("got non json response")
	ErrNoBlockHash              = errors.New("missing block hash(es)")
	ErrNoTxHash                 = errors.New("missing transaxtion hash(es)")
	ErrNoDatumHash              = errors.New("missing datum hash(es)")
	ErrNoAddress                = errors.New("missing address")
	ErrNoAddressesProvided      = errors.New("atleast one address required")
	ErrNoCredentialsProvided    = errors.New("atleast one payment credential required")
	ErrNoPoolID                 = errors.New("missing pool id")
	ErrInvalidPoolID            = errors.New("invalid pool id")
	ErrNoPolicyID               = errors.New("missing policy id")
	ErrResponse                 = errors.New("response error")
	ErrSchema                   = errors.New("scheme must be http or https")
	ErrInvalidPagination        = errors.New("page and page size must be at least 1")
	ErrReqOptsAlreadyUsed       = errors.New("request options can only be used once")
	ErrUnexpectedResponseField  = errors.New("unexpected response field")
	ErrUTxOInputAlreadyUsed     = errors.New("UTxO already used")
	ErrNoData                   = errors.New("no data")
	ErrAsset                    = errors.New("asset error")
	ErrHTTPClientNotSet         = errors.New("http.Client not set")
	ErrClientLocked             = errors.New("client is locked")
	ErrNoScriptHash             = errors.New("missing script hash(es)")
	ErrNoUTxORef                = errors.New("missing UTxO reference(s)")
	ErrAuth                     = errors.New("auth error")

	// ZeroLovelace is alias decimal.Zero.
	ZeroLovelace = decimal.Zero.Copy() //nolint: gochecknoglobals
	// ZeroCoin is alias decimal.Zero.
	ZeroCoin = decimal.Zero.Copy() //nolint: gochecknoglobals
)

type (
	Slot uint

	BlockNo uint

	// PaymentCredential type def.
	PaymentCredential string

	// BlockHash defines type for _block_hash.
	BlockHash string

	// TxHash defines type for tx_hash.
	TxHash string

	// PoolID type def.
	PoolID string

	// PolicyID type def.
	PolicyID string

	// Timestamp extends time to work with unix timestamps and
	// fix time format anomalies when Unmarshaling and Marshaling
	// Koios API times.
	Timestamp struct {
		time.Time
	}

	// PaymentAddr info.
	PaymentAddr struct {
		// Bech32 is Cardano payment/base address (bech32 encoded)
		// for transaction's or change to be returned.
		Bech32 Address `json:"bech32"`

		// Payment credential.
		Cred PaymentCredential `json:"cred"`
	}

	// Certificate information.
	Certificate struct {
		// Index of the certificate
		Index int `json:"index"`

		// Info is A JSON object containing information from the certificate.
		Info map[string]json.RawMessage `json:"info"`

		// Type of certificate could be:
		// delegation, stake_registration, stake_deregistraion, pool_update,
		// pool_retire, param_proposal, reserve_MIR, treasury_MIR).
		Type string `json:"type"`
	}

	// RequestStats represent collected request stats if collecting
	// request stats is enabled.
	RequestStats struct {
		// ReqStartedAt time when request was started.
		ReqStartedAt time.Time `json:"req_started_at,omitempty"`

		// DNSLookupDur DNS lookup duration.
		DNSLookupDur time.Duration `json:"req_dns_lookup_dur,omitempty"`

		// TLSHSDur time it took to perform TLS handshake.
		TLSHSDur time.Duration `json:"tls_hs_dur,omitempty"`

		// ESTCXNDur time it took to establish connection.
		ESTCXNDur time.Duration `json:"est_cxn_dur,omitempty"`

		// TTFB time it took to get the first byte of the response
		// after connextion was established.
		TTFB time.Duration `json:"ttfb,omitempty"`

		// ReqDur total time it took to peform the request.
		ReqDur time.Duration `json:"req_dur,omitempty"`

		// ReqDurStr String representation of ReqDur.
		ReqDurStr string `json:"req_dur_str,omitempty"`

		Auth AuthInfo `json:"auth"`

		RequstesToday uint `json:"requests_today,omitempty"`
	}
)

// New creates thread-safe API client you can freerly pass this
// client to multiple go routines.
//
// Call to New without options is same as call with default options.
// e.g.
// api, err := koios.New(
//
//	koios.Host(koios.MainnetHost),
//	koios.APIVersion(koios.DefaultAPIVersion),
//	koios.Port(koios.DefaultPort),
//	koios.Schema(koios.DefaultSchema),
//	koios.HttpClient(koios.DefaultHttpClient),
//
// ).
func New(opts ...Option) (*Client, error) {
	c := &Client{
		commonHeaders: make(http.Header),
		auth:          &AuthInfo{},
	}
	// set default base url
	_ = c.setBaseURL(DefaultScheme, MainnetHost, DefaultAPIVersion, DefaultPort)

	// set default common headers
	c.commonHeaders.Set("Accept", "application/json")
	c.commonHeaders.Set("Accept-Encoding", "gzip, deflate")
	c.commonHeaders.Set(
		"User-Agent",
		fmt.Sprintf(
			"go-koios/%s (%s %s) %s/%s https://github.com/cardano-community/koios-go-client",
			Version(),
			cases.Title(language.English).String(runtime.GOOS),
			runtime.GOARCH,
			runtime.GOOS,
			runtime.GOARCH,
		),
	)

	// If HttpClient option was not provided
	// use default http.Client
	if c.client == nil {
		// there is really no point to check that error
		_ = HTTPClient(nil).apply(c)
	}

	// Apply provided options
	for _, opt := range opts {
		if err := opt.apply(c); err != nil {
			return nil, err
		}
	}

	if c.r == nil {
		// set default rate limit for outgoing requests if not configured.
		_ = RateLimit(DefaultRateLimit).apply(c)
	}

	if c.commonHeaders.Get("Origin") == "" {
		// Sets default origin if option was not provided.
		_ = Origin(DefaultOrigin).apply(c)
	}
	c.locked = true
	return c, nil
}

// Version returns koios go library version
func Version() string {
	return libraryVersion
}

var libraryVersion = moduleVersion()

const (
	modulePrefix = "github.com/cardano-community/koios-go-client"
	devVersion   = "v0.0.0-devel"
)

// moduleVersion resolves the version of this module from the build info of
// the running binary. When the library is the main module (tests, local
// builds) or no usable version is recorded, a dev version is returned.
func moduleVersion() string {
	bi, ok := debug.ReadBuildInfo()
	if !ok {
		return devVersion
	}
	for _, dep := range bi.Deps {
		if dep.Path != modulePrefix && !strings.HasPrefix(dep.Path, modulePrefix+"/v") {
			continue
		}
		if dep.Replace != nil && dep.Replace.Version != "" {
			return dep.Replace.Version
		}
		if dep.Version != "" && dep.Version != "(devel)" {
			return dep.Version
		}
		return devVersion
	}
	return devVersion
}

// String returns PaymentCredential as string.
func (v PaymentCredential) String() string {
	return string(v)
}

// String returns BlockHash as string.
func (v BlockHash) String() string {
	return string(v)
}

// String returns TxHash as string.
func (v TxHash) String() string {
	return strings.Trim(string(v), "\"")
}

// String returns EpochNo as string.
func (v EpochNo) String() string {
	return fmt.Sprintf("%d", v)
}

// String returns PoolID as string.
func (v PoolID) String() string {
	return string(v)
}

func (v PoolID) Valid() bool {
	return len(v) == 56
}

// String returns PolicyID as string.
func (v PolicyID) String() string {
	return string(v)
}

// UnmarshalJSON decodes a unix timestamp delivered either as a JSON number
// or as a quoted decimal string. JSON null leaves the timestamp unchanged;
// any other value is an error.
func (t *Timestamp) UnmarshalJSON(b []byte) error {
	if string(b) == "null" {
		return nil
	}
	raw := strings.Trim(string(b), `"`)
	q, err := strconv.ParseInt(raw, 10, 64)
	if err != nil {
		return fmt.Errorf("timestamp: %w", err)
	}
	t.Time = time.Unix(q, 0)
	return nil
}

// MarshalJSON turns our time.Time back into an int.
func (t Timestamp) MarshalJSON() ([]byte, error) {
	if t.IsZero() {
		return []byte("null"), nil
	}
	return []byte(strconv.FormatInt(t.Unix(), 10)), nil
}

func (b BlockNo) String() string {
	return fmt.Sprintf("%d", b)
}

func (s Slot) String() string {
	return fmt.Sprintf("%d", s)
}

// UnmarshalJSON decodes a slot number delivered either as a JSON number
// or as a quoted decimal string. JSON null leaves the slot unchanged.
func (s *Slot) UnmarshalJSON(b []byte) error {
	if string(b) == "null" {
		return nil
	}
	raw := strings.Trim(string(b), `"`)
	v, err := strconv.ParseUint(raw, 10, strconv.IntSize)
	if err != nil {
		return fmt.Errorf("slot: %w", err)
	}
	*s = Slot(v)
	return nil
}

func (h BlockHash) MarshalJSON() ([]byte, error) {
	if len(h) == 0 {
		return []byte("null"), nil
	}
	return json.Marshal(string(h))
}
