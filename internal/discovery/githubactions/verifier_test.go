package githubactions

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"maps"
	"strings"
	"testing"
	"time"

	"github.com/Storm-Harbor/storm-harbor-control-plane/internal/discovery"
	recovery "github.com/Storm-Harbor/storm-lib-recovery-contracts"
	"github.com/golang-jwt/jwt/v5"
)

type syntheticJob struct {
	d                                        Dispatch
	key                                      *rsa.PrivateKey
	claims                                   jwt.MapClaims
	calls                                    []string
	now                                      time.Time
	replayed, unavailable, inactive, revoked bool
	onConsume                                func()
	onConfirm                                func()
	raw                                      string
	failSource                               bool
	native                                   NativeBinding
	retained                                 time.Time
}

func fixture(t *testing.T) (*syntheticJob, Verifier) {
	t.Helper()
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC().Truncate(time.Second)
	scope := recovery.Scope{OrganizationID: "example-one", ProjectID: "shop"}
	source := discovery.GitHubRepository{HostRef: "public-host", AppID: 1, InstallationID: 2, OwnerID: 3, RepositoryID: 4}
	caller := source
	caller.RepositoryID = 5
	request := discovery.Request{APIVersion: discovery.APIVersion, ID: "read-dev", Scope: scope, Mode: "read-only",
		ConsentRef: "approved", PolicyRef: "approved-policy", Sources: []discovery.Source{{Kind: discovery.Git, Alias: "store", BindingRef: "store-dev", Revision: strings.Repeat("a", 40)}},
		Limits: discovery.Limits{DurationSeconds: 30, MaxBytes: 100, MaxResources: 2, MaxAgeSeconds: 60}}
	policy := discovery.GitHubDiscoveryPolicy{JourneyRef: "restore", JourneyRevision: strings.Repeat("b", 40),
		EnvironmentRef: "dev", PathPolicyRef: "manifests", AppPolicyRef: "read-dev", Caller: caller,
		CallerRef: "trusted", CallerRevision: strings.Repeat("c", 40), ReusableRef: "reviewed", ReusableRevision: strings.Repeat("d", 40)}
	d := Dispatch{From: now.Add(-time.Minute), Until: now.Add(4 * time.Minute), Request: request,
		Principal: discovery.CollectionPrincipal{ActorRef: "human", Scope: scope}, Source: source, Policy: policy,
		Repository: "sample/harbor-disaster-recovery", Branch: "refs/heads/protected", Environment: "development",
		Subject: "repo:sample/harbor-disaster-recovery:environment:development", CallerFile: "inspect.yml",
		ReusablePath: "sample/tools/.github/workflows/read.yml", RunID: 42, Attempt: 1, ActorID: 6}
	rand.Read(d.Challenge[:])
	job := &syntheticJob{key: key, now: now, d: d, claims: jwt.MapClaims{
		"iss": issuer, "aud": "urn:storm-harbor:discovery:" + hex.EncodeToString(d.Challenge[:]), "sub": d.Subject,
		"iat": now.Unix(), "nbf": now.Add(-time.Minute).Unix(), "exp": now.Add(5 * time.Minute).Unix(), "jti": "synthetic-identifier",
		"event_name": "workflow_dispatch", "repository_visibility": "private", "repository_id": "5", "repository_owner_id": "3", "actor_id": "6",
		"repository": d.Repository, "ref": d.Branch, "ref_type": "branch", "ref_protected": "true", "environment": d.Environment,
		"run_id": "42", "run_attempt": "1", "workflow_ref": d.Repository + "/.github/workflows/inspect.yml@" + d.Branch,
		"sha": policy.CallerRevision, "workflow_sha": policy.CallerRevision, "job_workflow_ref": d.ReusablePath + "@" + policy.ReusableRevision, "job_workflow_sha": policy.ReusableRevision,
	}}
	verifier := New(IssuerKeys{Public: map[string]*rsa.PublicKey{"test": &key.PublicKey}, Until: now.Add(3 * time.Minute)}, job, job, job,
		discovery.NewGitHubAuthorization(discovery.NewCollectionAuthorization(job, job), job))
	verifier.now = func() time.Time { return job.now }
	return job, verifier
}

func (j *syntheticJob) Assertion(_ context.Context, aud string) (string, error) {
	j.calls = append(j.calls, "identity")
	if j.failSource || aud != "urn:storm-harbor:discovery:"+hex.EncodeToString(j.d.Challenge[:]) {
		return "", errors.New("private upstream canary")
	}
	if j.raw != "" {
		return j.raw, nil
	}
	tok := jwt.NewWithClaims(jwt.SigningMethodRS256, j.claims)
	tok.Header["kid"] = "test"
	return tok.SignedString(j.key)
}

func (j *syntheticJob) Consume(_ context.Context, d, id [32]byte, until time.Time) (bool, error) {
	j.calls = append(j.calls, "consume")
	if d != sha256.Sum256(j.d.Challenge[:]) || id != sha256.Sum256([]byte(issuer+"\x00synthetic-identifier")) || j.unavailable {
		return true, errors.New("private storage canary")
	}
	if j.replayed {
		return false, nil
	}
	j.replayed = true
	j.retained = until
	if j.onConsume != nil {
		j.onConsume()
	}
	return true, nil
}

func (j *syntheticJob) Confirm(_ context.Context, b NativeBinding) (bool, error) {
	j.calls = append(j.calls, "federation")
	j.native = b
	if j.onConfirm != nil {
		j.onConfirm()
	}
	return !j.inactive, nil
}

func (j *syntheticJob) ResolveProjectMembership(_ context.Context, l discovery.ProjectMembershipLookup) (discovery.ProjectMembership, error) {
	j.calls = append(j.calls, "membership")
	return discovery.ProjectMembership{ActorRef: l.ActorRef, Scope: l.Scope, Active: true, DiscoveryAllowed: true}, nil
}

func (j *syntheticJob) ResolveCollectionConsent(_ context.Context, l discovery.ConsentLookup) (discovery.CollectionConsent, error) {
	j.calls = append(j.calls, "consent")
	return discovery.CollectionConsent{ActorRef: l.Principal.ActorRef, Approved: j.d.Request, GitHubPolicy: j.d.Policy,
		CurrentPolicyRef: j.d.Request.PolicyRef, MembershipActive: true, SourcesAllowed: true, Revoked: j.revoked, ValidFrom: j.d.From, ExpiresAt: j.d.Until}, nil
}

func (j *syntheticJob) ResolveGitHubAccess(_ context.Context, l discovery.GitHubAccessLookup) (discovery.GitHubAccess, error) {
	j.calls = append(j.calls, "access")
	return discovery.GitHubAccess{Lookup: l, Repository: j.d.Source, CurrentPolicy: j.d.Policy, PrivateReadOnlyApp: true,
		InstallationActive: true, FederationPolicyActive: true, DevelopmentEnrolled: true, ContentsReadable: true, RepositorySelected: true,
		RevisionAllowed: true, ValidFrom: j.d.From, ExpiresAt: j.d.Until}, nil
}

func expectDenial(t *testing.T, err error) {
	t.Helper()
	var v *discovery.Violation
	if !errors.As(err, &v) || v.Code != discovery.CollectionDenied || v.Category != "authorization" ||
		v.Key != "discovery.COLLECTION_DENIED" || v.Module != "storm-discovery" || v.Error() != "COLLECTION_DENIED" {
		t.Fatal("expected a safe authorization denial")
	}
}

func TestSignedDispatch(t *testing.T) {
	j, v := fixture(t)
	if err := v.Check(t.Context(), j.d); err != nil {
		t.Fatal(err)
	}
	want := NativeBinding{DispatchDigest: sha256.Sum256(j.d.Challenge[:]), Caller: j.d.Policy.Caller, AppPolicyRef: j.d.Policy.AppPolicyRef, RunID: 42, Attempt: 1}
	if j.native != want || !j.retained.Equal(j.now.Add(5*time.Minute)) {
		t.Fatal("incorrect authority or retention binding")
	}
	expectDenial(t, v.Check(t.Context(), j.d))
	if strings.Join(j.calls, "/") != "identity/consume/federation/membership/consent/access/identity/consume" {
		t.Fatal("unexpected admission order")
	}
}

func TestIdentityBoundToProtectedJob(t *testing.T) {
	j, v := fixture(t)
	initial := maps.Clone(j.claims)
	changes := map[string]any{
		"aud": "https://github.com/login/oauth", "iss": "https://example.invalid", "jti": "", "sub": "other", "actor_id": "7",
		"ref_protected": "false", "ref_type": "tag", "ref": "refs/heads/another", "environment": "production",
		"event_name": "push", "repository_id": "7", "repository": "sample/other", "repository_owner_id": "8", "repository_visibility": "public",
		"run_id": "43", "run_attempt": "2", "workflow_ref": "other", "job_workflow_ref": j.d.ReusablePath + "@main",
		"job_workflow_sha": strings.Repeat("a", 40), "workflow_sha": strings.Repeat("b", 40), "sha": strings.Repeat("e", 40),
		"iat": j.now.Add(-2 * time.Minute).Unix(), "nbf": j.now.Add(time.Second).Unix(), "exp": j.now.Unix(),
	}
	for k, value := range changes {
		t.Run(k, func(t *testing.T) {
			j.claims = maps.Clone(initial)
			j.claims[k] = value
			expectDenial(t, v.Check(t.Context(), j.d))
			delete(j.claims, k)
			expectDenial(t, v.Check(t.Context(), j.d))
		})
	}
	j.claims = maps.Clone(initial)
	j.claims["aud"] = []string{initial["aud"].(string), "different"}
	expectDenial(t, v.Check(t.Context(), j.d))
	j.claims = maps.Clone(initial)
	j.claims["exp"] = j.now.Add(11 * time.Minute).Unix()
	expectDenial(t, v.Check(t.Context(), j.d))
	j.claims = initial
	j.raw = "private-canary"
	expectDenial(t, v.Check(t.Context(), j.d))
	j.raw = strings.Repeat("x", 16385)
	expectDenial(t, v.Check(t.Context(), j.d))
	j.raw = ""
	j.failSource = true
	expectDenial(t, v.Check(t.Context(), j.d))
	j.failSource = false
	other, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	v.keys.Public["test"] = &other.PublicKey
	expectDenial(t, v.Check(t.Context(), j.d))
	delete(v.keys.Public, "test")
	expectDenial(t, v.Check(t.Context(), j.d))
	for _, call := range j.calls {
		if call != "identity" {
			t.Fatal("invalid identity reached downstream dependency")
		}
	}
}

func TestInvalidDispatchStopsBeforeIdentity(t *testing.T) {
	j, v := fixture(t)
	for _, edit := range []func(*Dispatch){
		func(d *Dispatch) { d.Challenge = [32]byte{} }, func(d *Dispatch) { d.From = j.now.Add(time.Second) },
		func(d *Dispatch) { d.Until = j.now }, func(d *Dispatch) { d.Until = j.now.Add(time.Hour) },
		func(d *Dispatch) { d.Branch = "refs/tags/foo" }, func(d *Dispatch) { d.Environment = "" },
		func(d *Dispatch) { d.ReusablePath = "other" }, func(d *Dispatch) { d.CallerFile = "../outside.yml" },
		func(d *Dispatch) { d.Policy.ReusableRevision = "master" }, func(d *Dispatch) { d.Request.Scope.ProjectID = "different" },
		func(d *Dispatch) { d.Request.Sources = nil }, func(d *Dispatch) { d.Attempt = 0 },
	} {
		d := j.d
		edit(&d)
		expectDenial(t, v.Check(t.Context(), d))
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	expectDenial(t, v.Check(ctx, j.d))
	v.keys.Until = j.now
	expectDenial(t, v.Check(t.Context(), j.d))
	expectDenial(t, Verifier{}.Check(t.Context(), j.d))
	if len(j.calls) > 0 {
		t.Fatal("identity requested for invalid dispatch")
	}
}

func TestCancelledAfterReservationStaysConsumed(t *testing.T) {
	j, v := fixture(t)
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	j.onConsume = cancel
	j.claims["exp"] = j.now.Add(time.Minute).Unix()
	expectDenial(t, v.Check(ctx, j.d))
	if !j.retained.Equal(j.d.Until) {
		t.Fatal("retention must also cover the dispatch")
	}
	expectDenial(t, v.Check(t.Context(), j.d))
	if strings.Join(j.calls, "/") != "identity/consume/identity/consume" {
		t.Fatal("cancelled dispatch reached the authority")
	}
}

func TestDifferentMethodAndUnsupportedCriticalHeadersDenied(t *testing.T) {
	j, v := fixture(t)
	for _, alg := range []jwt.SigningMethod{jwt.SigningMethodRS512, jwt.SigningMethodRS256} {
		token := jwt.NewWithClaims(alg, j.claims)
		token.Header["kid"] = "test"
		if alg == jwt.SigningMethodRS256 {
			token.Header["crit"] = []string{"unsupported"}
		}
		raw, err := token.SignedString(j.key)
		if err != nil {
			t.Fatal(err)
		}
		j.raw = raw
		expectDenial(t, v.Check(t.Context(), j.d))
	}
	if j.replayed {
		t.Fatal("invalid header reached storage")
	}
}

func TestAuthorityFailuresCannotGrantOrReleaseDispatch(t *testing.T) {
	for _, tc := range []struct {
		name, want string
		edit       func(*syntheticJob)
	}{
		{"unavailable replay store", "identity/consume", func(j *syntheticJob) { j.unavailable = true }},
		{"slow store", "identity/consume", func(j *syntheticJob) { j.onConsume = func() { j.now = j.now.Add(3 * time.Minute) } }},
		{"inactive policy", "identity/consume/federation", func(j *syntheticJob) { j.inactive = true }},
		{"slow federation", "identity/consume/federation", func(j *syntheticJob) { j.onConfirm = func() { j.now = j.d.Until } }},
		{"withdrawn approval", "identity/consume/federation/membership/consent", func(j *syntheticJob) { j.revoked = true }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			j, v := fixture(t)
			tc.edit(j)
			expectDenial(t, v.Check(t.Context(), j.d))
			if strings.Join(j.calls, "/") != tc.want {
				t.Fatal("unexpected downstream call")
			}
			if tc.name == "withdrawn approval" {
				j.revoked = false
				expectDenial(t, v.Check(t.Context(), j.d))
			}
		})
	}
}
