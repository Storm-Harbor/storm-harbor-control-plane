// Package githubactions verifies a GitHub Actions job before the independent
// discovery authorization check. It never grants repository access itself.
package githubactions

import (
	"context"
	"crypto/rsa"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/Storm-Harbor/storm-harbor-control-plane/internal/discovery"
	"github.com/golang-jwt/jwt/v5"
)

const issuer = "https://token.actions.githubusercontent.com"

// Dispatch is an immutable record from the protected enrollment service, never
// decoded from a job, request or YAML. Generate Challenge independently for
// every approved attempt. Never recycle it or expose a user-selected audience.
type Dispatch struct {
	Challenge                                [32]byte
	From, Until                              time.Time
	Principal                                discovery.CollectionPrincipal
	Request                                  discovery.Request
	Source                                   discovery.GitHubRepository
	Policy                                   discovery.GitHubDiscoveryPolicy
	Repository, Branch, Environment, Subject string
	CallerFile, ReusablePath                 string
	RunID, Attempt, ActorID                  int64
}

// IdentitySource obtains a recipient-specific assertion in the trusted job.
// A GitHub App exchange uses a different audience and cannot supply this proof.
type IdentitySource interface {
	Assertion(context.Context, string) (string, error)
}

// Federation verifies independent, current evidence of native App policy
// matching for this exact dispatch. It must not mint a grant or read source.
type Federation interface {
	Confirm(context.Context, NativeBinding) (bool, error)
}

// NativeBinding identifies the protected dispatch without passing the human
// principal, source records or assertion to the App policy authority.
type NativeBinding struct {
	DispatchDigest [32]byte
	Caller         discovery.GitHubRepository
	AppPolicyRef   string
	RunID, Attempt int64
}

// ReplayStore must atomically consume both digests across all replicas. Keep
// them until at least the supplied deadline. Never release a consumed pair
// after a later denial, cancellation or ambiguous result.
type ReplayStore interface {
	Consume(context.Context, [32]byte, [32]byte, time.Time) (bool, error)
}

// IssuerKeys is a trusted immutable, expiring snapshot of the GitHub issuer's
// signing keys. No key material or key endpoint comes from the assertion.
type IssuerKeys struct {
	Public map[string]*rsa.PublicKey
	Until  time.Time
}

type Verifier struct {
	keys          IssuerKeys
	source        IdentitySource
	federation    Federation
	replay        ReplayStore
	authorization discovery.GitHubAuthorization
	now           func() time.Time
}

func New(keys IssuerKeys, source IdentitySource, federation Federation, replay ReplayStore, authorization discovery.GitHubAuthorization) Verifier {
	return Verifier{keys, source, federation, replay, authorization, time.Now}
}

func denied() error {
	return &discovery.Violation{Code: discovery.CollectionDenied, Module: "storm-discovery",
		Category: "authorization", Key: "discovery.COLLECTION_DENIED"}
}

// Check consumes one protected dispatch for one source. Raw proof and
// upstream diagnostics never leave this adapter. A retry needs fresh approval.
func (v Verifier) Check(ctx context.Context, d Dispatch) error {
	if v.now == nil || v.source == nil || v.federation == nil || v.replay == nil ||
		ctx.Err() != nil || !d.valid(v.now()) || !v.now().Before(v.keys.Until) {
		return denied()
	}
	d.Request.Sources = slices.Clone(d.Request.Sources)
	proof, err := v.authenticate(ctx, d)
	if err != nil {
		return err
	}
	digest := sha256.Sum256(d.Challenge[:])
	retain := d.Until
	if proof.expires.After(retain) {
		retain = proof.expires
	}
	ok, err := v.replay.Consume(ctx, digest, proof.digest, retain)
	deadline := earliest(proof.expires, d.Until, v.keys.Until)
	if err != nil || !ok || ctx.Err() != nil || !v.now().Before(deadline) {
		return denied()
	}
	native := NativeBinding{DispatchDigest: digest, Caller: d.Policy.Caller, AppPolicyRef: d.Policy.AppPolicyRef, RunID: d.RunID, Attempt: d.Attempt}
	ok, err = v.federation.Confirm(ctx, native)
	if err != nil || !ok || ctx.Err() != nil || !v.now().Before(deadline) {
		return denied()
	}
	source := d.Request.Sources[0]
	target := discovery.GitHubTarget{
		Repository: d.Source, SourceAlias: source.Alias, Revision: source.Revision,
		Workload: discovery.GitHubWorkload{Policy: d.Policy, Method: "github-app-workload-federation",
			Event: "workflow_dispatch", ValidFrom: proof.issued, ExpiresAt: deadline},
	}
	return v.authorization.Check(ctx, d.Principal, d.Request, target)
}

type identityProof struct {
	digest          [32]byte
	issued, expires time.Time
}

func (v Verifier) authenticate(ctx context.Context, d Dispatch) (identityProof, error) {
	audience := "urn:storm-harbor:discovery:" + hex.EncodeToString(d.Challenge[:])
	raw, err := v.source.Assertion(ctx, audience)
	if err != nil || ctx.Err() != nil || len(raw) == 0 || len(raw) > 16384 {
		return identityProof{}, denied()
	}
	claims := jwt.MapClaims{}
	token, err := jwt.ParseWithClaims(raw, claims, v.signingKey,
		jwt.WithValidMethods([]string{"RS256"}), jwt.WithStrictDecoding(), jwt.WithJSONNumber(),
		jwt.WithIssuer(issuer), jwt.WithAudience(audience), jwt.WithSubject(d.Subject),
		jwt.WithIssuedAt(), jwt.WithExpirationRequired(), jwt.WithNotBeforeRequired(), jwt.WithTimeFunc(v.now))
	if err != nil || !token.Valid || claims["aud"] != audience || !d.matches(claims) {
		return identityProof{}, denied()
	}
	id, _ := claims["jti"].(string)
	issued, expires := timestamp(claims["iat"]), timestamp(claims["exp"])
	start := timestamp(claims["nbf"])
	now := v.now()
	if !identifier.MatchString(id) || issued.Before(d.From) || issued.After(now) ||
		start.IsZero() || start.After(now) || !now.Before(expires) ||
		expires.Sub(issued) > 10*time.Minute || !now.Before(d.Until) || !now.Before(v.keys.Until) {
		return identityProof{}, denied()
	}
	return identityProof{sha256.Sum256([]byte(issuer + "\x00" + id)), issued, expires}, nil
}

func earliest(first time.Time, rest ...time.Time) time.Time {
	for _, t := range rest {
		if t.Before(first) {
			first = t
		}
	}
	return first
}

var (
	identifier = regexp.MustCompile(`^[A-Za-z0-9._-]{1,128}$`)
	repository = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9-]{0,38}/[A-Za-z0-9_.-]{1,100}$`)
	workflow   = regexp.MustCompile(`^[A-Za-z0-9_-][A-Za-z0-9_.-]*\.ya?ml$`)
	branch     = regexp.MustCompile(`^refs/heads/[A-Za-z0-9._/-]+$`)
	revision   = regexp.MustCompile(`^[0-9a-f]{40}$`)
)

func (d Dispatch) valid(now time.Time) bool {
	repo, file, found := strings.Cut(d.ReusablePath, "/.github/workflows/")
	return d.Challenge != [32]byte{} && !d.From.IsZero() && !now.Before(d.From) && now.Before(d.Until) &&
		d.Until.Sub(d.From) <= 10*time.Minute && d.RunID > 0 && d.Attempt > 0 && d.ActorID > 0 &&
		repository.MatchString(d.Repository) && branch.MatchString(d.Branch) &&
		d.Environment != "" && d.Subject != "" && workflow.MatchString(d.CallerFile) &&
		found && repository.MatchString(repo) && workflow.MatchString(file) &&
		revision.MatchString(d.Policy.CallerRevision) && revision.MatchString(d.Policy.ReusableRevision) &&
		d.Policy.Caller.OwnerID > 0 && d.Policy.Caller.RepositoryID > 0 &&
		d.Request.Validate(d.Principal.Scope) == nil && len(d.Request.Sources) == 1 && d.Request.Sources[0].Kind == discovery.Git
}

func (d Dispatch) matches(c jwt.MapClaims) bool {
	caller := d.Policy.Caller
	return c["event_name"] == "workflow_dispatch" && c["repository_visibility"] == "private" &&
		c["repository_owner_id"] == strconv.FormatInt(caller.OwnerID, 10) &&
		c["repository_id"] == strconv.FormatInt(caller.RepositoryID, 10) && c["repository"] == d.Repository &&
		c["ref_type"] == "branch" && c["ref"] == d.Branch && c["ref_protected"] == "true" &&
		c["environment"] == d.Environment && c["run_id"] == strconv.FormatInt(d.RunID, 10) &&
		c["run_attempt"] == strconv.FormatInt(d.Attempt, 10) && c["actor_id"] == strconv.FormatInt(d.ActorID, 10) &&
		c["workflow_ref"] == d.Repository+"/.github/workflows/"+d.CallerFile+"@"+d.Branch &&
		c["workflow_sha"] == d.Policy.CallerRevision && c["sha"] == d.Policy.CallerRevision &&
		c["job_workflow_ref"] == d.ReusablePath+"@"+d.Policy.ReusableRevision &&
		c["job_workflow_sha"] == d.Policy.ReusableRevision
}

func timestamp(value any) time.Time {
	n, ok := value.(json.Number)
	seconds, err := n.Int64()
	if !ok || err != nil || seconds <= 0 || seconds > 253402300799 {
		return time.Time{}
	}
	return time.Unix(seconds, 0).UTC()
}

func (v Verifier) signingKey(t *jwt.Token) (any, error) {
	id, _ := t.Header["kid"].(string)
	key := v.keys.Public[id]
	_, critical := t.Header["crit"]
	if t.Method != jwt.SigningMethodRS256 || critical || !identifier.MatchString(id) ||
		key == nil || key.N == nil || key.N.BitLen() < 2048 {
		return nil, errors.New("unavailable issuer key")
	}
	return key, nil
}
