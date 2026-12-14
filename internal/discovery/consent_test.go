package discovery

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"
)

type consentAuthorityFunc func(context.Context, ConsentLookup) (CollectionConsent, error)

func (f consentAuthorityFunc) ResolveCollectionConsent(ctx context.Context, lookup ConsentLookup) (CollectionConsent, error) {
	return f(ctx, lookup)
}

func consentFixture() (Request, CollectionPrincipal, CollectionConsent, time.Time) {
	request, _, scope, now := fixture()
	actor := CollectionPrincipal{ActorRef: "operator-one", Scope: scope}
	approved := request
	approved.Sources = slices.Clone(request.Sources)
	consent := CollectionConsent{
		ActorRef: actor.ActorRef, Approved: approved, CurrentPolicyRef: request.PolicyRef,
		MembershipActive: true, SourcesAllowed: true,
		ValidFrom: now, ExpiresAt: now.Add(time.Duration(request.Limits.DurationSeconds) * time.Second),
	}
	return request, actor, consent, now
}

func requireConsentFailure(t *testing.T, err error, code Code, category string) {
	t.Helper()
	var violation *Violation
	if !errors.As(err, &violation) || violation.Code != code || violation.Category != category ||
		violation.Module != "storm-discovery" || violation.Key != "discovery."+string(code) || err.Error() != string(code) {
		t.Fatalf("expected safe %s/%s, got %v", category, code, err)
	}
}

func TestCollectionConsentStartsOnlyWithinExactAuthorization(t *testing.T) {
	request, actor, consent, now := consentFixture()
	calls := 0
	gate := NewConsentGate(consentAuthorityFunc(func(_ context.Context, lookup ConsentLookup) (CollectionConsent, error) {
		calls++
		if lookup != (ConsentLookup{Principal: actor, ConsentRef: request.ConsentRef}) {
			t.Fatalf("lookup did not preserve the actor, scope and reference: %v", lookup)
		}
		return consent, nil
	}))
	gate.now = func() time.Time { return now }
	if err := gate.Check(t.Context(), actor, request); err != nil {
		t.Fatal(err)
	}
	consent.Revoked = true
	requireConsentFailure(t, gate.Check(t.Context(), actor, request), CollectionDenied, "authorization")
	if calls != 2 {
		t.Fatalf("want fresh authority checks, got %d calls", calls)
	}
}

func TestCollectionGateRejectsMalformedRequestsBeforeLookup(t *testing.T) {
	request, actor, _, _ := consentFixture()
	gate := NewConsentGate(consentAuthorityFunc(func(_ context.Context, _ ConsentLookup) (CollectionConsent, error) {
		t.Fatal("authority called for untrusted input")
		return CollectionConsent{}, nil
	}))

	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	requireConsentFailure(t, gate.Check(ctx, actor, request), CollectionCheckCancelled, "cancellation")

	missingActor := actor
	missingActor.ActorRef = ""
	requireConsentFailure(t, gate.Check(t.Context(), missingActor, request), CollectionDenied, "authorization")

	foreign := request
	foreign.Scope.ProjectID = "other-project"
	requireCode(t, gate.Check(t.Context(), actor, foreign), ScopeMismatch)

	malformed := request
	malformed.ConsentRef = ""
	requireCode(t, gate.Check(t.Context(), actor, malformed), InvalidRequest)

	var unconfigured ConsentGate
	requireConsentFailure(t, unconfigured.Check(t.Context(), actor, request), CollectionAuthorityUnavailable, "dependency")
}

func TestCollectionGateRejectsAnInvalidAuthorityDecision(t *testing.T) {
	for _, test := range []struct {
		name   string
		change func(*CollectionConsent, time.Time)
	}{
		{"absent consent", func(record *CollectionConsent, _ time.Time) { *record = CollectionConsent{} }},
		{"different human", func(record *CollectionConsent, _ time.Time) { record.ActorRef = "other-actor" }},
		{"foreign organization", func(record *CollectionConsent, _ time.Time) { record.Approved.Scope.OrganizationID = "other-org" }},
		{"foreign project", func(record *CollectionConsent, _ time.Time) { record.Approved.Scope.ProjectID = "other-project" }},
		{"changed consent", func(record *CollectionConsent, _ time.Time) { record.Approved.ConsentRef = "other-consent" }},
		{"changed request", func(record *CollectionConsent, _ time.Time) { record.Approved.ID = "other-request" }},
		{"changed Git revision", func(record *CollectionConsent, _ time.Time) {
			record.Approved.Sources[0].Revision = strings.Repeat("d", 40)
		}},
		{"changed private binding", func(record *CollectionConsent, _ time.Time) { record.Approved.Sources[0].BindingRef = "other-repo" }},
		{"changed limits", func(record *CollectionConsent, _ time.Time) { record.Approved.Limits.MaxBytes++ }},
		{"revoked membership", func(record *CollectionConsent, _ time.Time) { record.MembershipActive = false }},
		{"removed source access", func(record *CollectionConsent, _ time.Time) { record.SourcesAllowed = false }},
		{"replaced policy", func(record *CollectionConsent, _ time.Time) { record.CurrentPolicyRef = "revised-policy" }},
		{"invalid start", func(record *CollectionConsent, _ time.Time) { record.ValidFrom = time.Time{} }},
		{"invalid expiry", func(record *CollectionConsent, _ time.Time) { record.ExpiresAt = time.Time{} }},
		{"not yet active", func(record *CollectionConsent, now time.Time) { record.ValidFrom = now.Add(time.Nanosecond) }},
		{"expiry boundary", func(record *CollectionConsent, now time.Time) { record.ExpiresAt = now }},
		{"collection window too short", func(record *CollectionConsent, _ time.Time) {
			record.ExpiresAt = record.ExpiresAt.Add(-time.Nanosecond)
		}},
	} {
		t.Run(test.name, func(t *testing.T) {
			request, actor, consent, now := consentFixture()
			test.change(&consent, now)
			gate := NewConsentGate(consentAuthorityFunc(func(_ context.Context, _ ConsentLookup) (CollectionConsent, error) {
				return consent, nil
			}))
			gate.now = func() time.Time { return now }
			requireConsentFailure(t, gate.Check(t.Context(), actor, request), CollectionDenied, "authorization")
		})
	}
}

func TestCollectionGateChecksCancellationAndClockAfterLookup(t *testing.T) {
	request, actor, consent, now := consentFixture()
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	gate := NewConsentGate(consentAuthorityFunc(func(got context.Context, _ ConsentLookup) (CollectionConsent, error) {
		if got != ctx {
			t.Fatal("expected the request context")
		}
		cancel()
		return consent, nil
	}))
	requireConsentFailure(t, gate.Check(ctx, actor, request), CollectionCheckCancelled, "cancellation")

	gate = NewConsentGate(consentAuthorityFunc(func(_ context.Context, _ ConsentLookup) (CollectionConsent, error) {
		now = consent.ExpiresAt
		return consent, nil
	}))
	gate.now = func() time.Time { return now }
	requireConsentFailure(t, gate.Check(t.Context(), actor, request), CollectionDenied, "authorization")

	gate.now = func() time.Time { return time.Time{} }
	requireConsentFailure(t, gate.Check(t.Context(), actor, request), CollectionDenied, "authorization")
}

func TestCollectionGateHidesAuthorityErrors(t *testing.T) {
	request, actor, _, _ := consentFixture()
	upstream := errors.New("synthetic-canary private binding backend error")
	gate := NewConsentGate(consentAuthorityFunc(func(_ context.Context, _ ConsentLookup) (CollectionConsent, error) {
		return CollectionConsent{}, upstream
	}))
	err := gate.Check(t.Context(), actor, request)
	requireConsentFailure(t, err, CollectionAuthorityUnavailable, "dependency")
	if errors.Is(err, upstream) || strings.Contains(fmt.Sprintf("%+v", err), "synthetic-canary") {
		t.Fatal("authority diagnostics escaped")
	}
}

func TestCollectionGateKeepsConcurrentScopesSeparate(t *testing.T) {
	request, actor, consent, now := consentFixture()
	other, otherActor := request, actor
	other.Scope.ProjectID = "project-other"
	otherActor.Scope = other.Scope
	gate := NewConsentGate(consentAuthorityFunc(func(_ context.Context, lookup ConsentLookup) (CollectionConsent, error) {
		if lookup.Principal.Scope == actor.Scope {
			return consent, nil
		}
		return CollectionConsent{}, nil
	}))
	gate.now = func() time.Time { return now }

	t.Run("approved scope", func(t *testing.T) {
		t.Parallel()
		if err := gate.Check(t.Context(), actor, request); err != nil {
			t.Fatal(err)
		}
	})
	t.Run("same references in another project", func(t *testing.T) {
		t.Parallel()
		requireConsentFailure(t, gate.Check(t.Context(), otherActor, other), CollectionDenied, "authorization")
	})
}
