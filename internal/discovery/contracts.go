// Package discovery owns structural discovery contracts inside the customer's
// protected control plane. Validation does not authenticate consent, authorize a
// source, classify data, establish recoverability or admit a payload to Maya.
// There are no provider, credential, model or execution adapters in this package.
package discovery

import (
	"time"

	recovery "github.com/Storm-Harbor/storm-lib-recovery-contracts"
)

const (
	APIVersion            = "discovery.stormharbor.io/v1alpha1"
	MaxSources            = 32
	MaxResources          = 10_000
	MaxBytes        int64 = 4 << 20
	MaxDuration     int64 = 1800
	MaxAge          int64 = 86400
	MaxEvidenceRefs       = 32
)

type SourceKind string

const (
	Git        SourceKind = "git"
	Cloud      SourceKind = "cloud"
	Kubernetes SourceKind = "kubernetes"
)

// Source resolves through a scoped private binding registry in a future adapter.
// BindingRef is a logical alias, never a URL, provider account ID or credential.
// Git requires a full immutable revision; other kinds have no Git revision.
type Source struct {
	Alias      string
	Kind       SourceKind
	BindingRef string
	Revision   string
}

// Limits are collection ceilings, not cloud token TTL or approval lifetimes.
// The future collector must enforce them before and between actual reads.
type Limits struct {
	DurationSeconds int64
	MaxResources    int
	MaxBytes        int64
	MaxAgeSeconds   int64
}

// Request contains intent and references only. References must later resolve to
// current authoritative human consent/policy; their presence grants no access.
// ID is correlation, not an approval digest or idempotency/replay guarantee.
type Request struct {
	APIVersion string
	ID         string
	Scope      recovery.Scope
	Mode       string
	ConsentRef string
	PolicyRef  string
	Sources    []Source
	Limits     Limits
}

type SourceState string

const (
	Complete    SourceState = "complete"
	Partial     SourceState = "partial"
	Unavailable SourceState = "unavailable"
)

// Complete describes collection coverage, never service health or readiness.
// ObservedAt records inspection time, not provider consistency or backup age.
type SourceResult struct {
	Alias      string
	Revision   string
	ObservedAt time.Time
	State      SourceState
}

type Basis string

const (
	Declared Basis = "declared"
	Observed Basis = "observed"
	Inferred Basis = "inferred"
	Unknown  Basis = "unknown"
)

type AssetKind string

const (
	Service       AssetKind = "service"
	Workload      AssetKind = "workload"
	Database      AssetKind = "database"
	ObjectStorage AssetKind = "object-storage"
	Network       AssetKind = "network"
	RecoveryPoint AssetKind = "recovery-point"
	Resource      AssetKind = "resource"
)

// Multiple observations can refer to one asset without overwriting conflicting
// desired/observed facts. Aliases/topology may still be sensitive: this is not an
// anonymization contract or a directly serializable AI admission projection.
type Observation struct {
	ID          string
	AssetRef    string
	SourceAlias string
	Kind        AssetKind
	Basis       Basis
}

// Dependency is inventory evidence, not an executable journey step. Cycles can
// exist in real inventory; a future planner must resolve them before execution.
type Dependency struct {
	FromAssetRef string
	ToAssetRef   string
	Basis        Basis
	EvidenceRefs []string
}

type GapCode string

const (
	SourceUnavailable        GapCode = "SOURCE_UNAVAILABLE"
	SourcePartial            GapCode = "SOURCE_PARTIAL"
	DeclaredObservedDrift    GapCode = "DECLARED_OBSERVED_DRIFT"
	UnconfirmedDependency    GapCode = "UNCONFIRMED_DEPENDENCY"
	MissingRecoveryObjective GapCode = "MISSING_RECOVERY_OBJECTIVE"
	UnverifiedRecoveryPoint  GapCode = "UNVERIFIED_RECOVERY_POINT"
)

type Gap struct {
	ID           string
	Code         GapCode
	SourceAlias  string
	EvidenceRefs []string
}

// Snapshot stays inside the protected customer control plane. It has no raw
// source, provider payload, secret, prompt or free-form metadata fields. That
// restriction does not prove its contents non-sensitive or its claims truthful.
// BytesRead is collector-reported evidence, not a network/input enforcement gate.
type Snapshot struct {
	APIVersion   string
	RequestID    string
	Scope        recovery.Scope
	CapturedAt   time.Time
	BytesRead    int64
	Sources      []SourceResult
	Observations []Observation
	Dependencies []Dependency
	Gaps         []Gap
}

type Code string

const (
	UnsupportedVersion Code = "UNSUPPORTED_VERSION"
	InvalidScope       Code = "INVALID_SCOPE"
	ScopeMismatch      Code = "SCOPE_MISMATCH"
	InvalidRequest     Code = "INVALID_REQUEST"
	LimitExceeded      Code = "LIMIT_EXCEEDED"
	InvalidProvenance  Code = "INVALID_PROVENANCE"
	InvalidEvidence    Code = "INVALID_EVIDENCE"
	StaleEvidence      Code = "STALE_EVIDENCE"
)

// Violation has stable safe fields only: no supplied identifiers or values.
type Violation struct {
	Code     Code
	Module   string
	Category string
	Key      string
}

func (v *Violation) Error() string { return string(v.Code) }

func violation(code Code) error {
	return failure(code, "validation")
}

func failure(code Code, category string) error {
	return &Violation{Code: code, Module: "storm-discovery", Category: category, Key: "discovery." + string(code)}
}
