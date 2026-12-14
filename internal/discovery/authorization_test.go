package discovery

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"
)

type projectMembershipFunc func(context.Context, ProjectMembershipLookup) (ProjectMembership, error)

func (f projectMembershipFunc) ResolveProjectMembership(ctx context.Context, lookup ProjectMembershipLookup) (ProjectMembership, error) {
	return f(ctx, lookup)
}

func TestCollectionAuthorizationRechecksMembershipAndConsent(t *testing.T) {
	request, principal, consent, now := consentFixture()
	grant := ProjectMembership{ActorRef: principal.ActorRef, Scope: principal.Scope, Active: true, DiscoveryAllowed: true}
	membershipCalls, consentCalls := 0, 0
	authorization := NewCollectionAuthorization(
		projectMembershipFunc(func(ctx context.Context, lookup ProjectMembershipLookup) (ProjectMembership, error) {
			membershipCalls++
			if ctx != t.Context() || lookup != (ProjectMembershipLookup{ActorRef: principal.ActorRef, Scope: principal.Scope}) {
				t.Fatal("membership lookup lost the request context, actor or scope")
			}
			return grant, nil
		}),
		consentAuthorityFunc(func(_ context.Context, lookup ConsentLookup) (CollectionConsent, error) {
			consentCalls++
			if lookup != (ConsentLookup{Principal: principal, ConsentRef: request.ConsentRef}) {
				t.Fatal("consent lookup lost the authorized actor, scope or reference")
			}
			return consent, nil
		}),
	)
	authorization.consent.now = func() time.Time { return now }

	if err := authorization.Check(t.Context(), principal.ActorRef, principal.Scope, request); err != nil {
		t.Fatal(err)
	}

	// The consent authority can observe revocation after membership resolves.
	consent.MembershipActive = false
	requireConsentFailure(t, authorization.Check(t.Context(), principal.ActorRef, principal.Scope, request), CollectionDenied, "authorization")

	// The next membership lookup sees the revocation and stops before consent.
	grant.Active = false
	requireConsentFailure(t, authorization.Check(t.Context(), principal.ActorRef, principal.Scope, request), CollectionDenied, "authorization")
	if membershipCalls != 3 || consentCalls != 2 {
		t.Fatalf("want 3 membership and 2 consent lookups, got %d and %d", membershipCalls, consentCalls)
	}
}

func TestCollectionAuthorizationRejectsInvalidInputBeforeMembership(t *testing.T) {
	request, principal, _, _ := consentFixture()
	authorization := NewCollectionAuthorization(projectMembershipFunc(func(_ context.Context, _ ProjectMembershipLookup) (ProjectMembership, error) {
		t.Fatal("membership authority called for invalid input")
		return ProjectMembership{}, nil
	}), nil)

	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	requireConsentFailure(t, authorization.Check(ctx, principal.ActorRef, principal.Scope, request), CollectionCheckCancelled, "cancellation")
	requireConsentFailure(t, authorization.Check(t.Context(), "", principal.Scope, request), CollectionDenied, "authorization")

	invalidScope := principal.Scope
	invalidScope.OrganizationID = ""
	requireCode(t, authorization.Check(t.Context(), principal.ActorRef, invalidScope, request), InvalidScope)

	foreign := request
	foreign.Scope.OrganizationID = "another-org"
	requireCode(t, authorization.Check(t.Context(), principal.ActorRef, principal.Scope, foreign), ScopeMismatch)

	malformed := request
	malformed.ConsentRef = ""
	requireCode(t, authorization.Check(t.Context(), principal.ActorRef, principal.Scope, malformed), InvalidRequest)
}

func TestCollectionAuthorizationRejectsMembershipBeforeConsent(t *testing.T) {
	for _, test := range []struct {
		name   string
		change func(*ProjectMembership)
	}{
		{"missing", func(m *ProjectMembership) { *m = ProjectMembership{} }},
		{"inactive", func(m *ProjectMembership) { m.Active = false }},
		{"permission removed", func(m *ProjectMembership) { m.DiscoveryAllowed = false }},
		{"different actor", func(m *ProjectMembership) { m.ActorRef = "another-operator" }},
		{"same project ID in another organization", func(m *ProjectMembership) { m.Scope.OrganizationID = "another-org" }},
		{"different project in same organization", func(m *ProjectMembership) { m.Scope.ProjectID = "another-project" }},
	} {
		t.Run(test.name, func(t *testing.T) {
			request, principal, _, _ := consentFixture()
			grant := ProjectMembership{ActorRef: principal.ActorRef, Scope: principal.Scope, Active: true, DiscoveryAllowed: true}
			test.change(&grant)
			authorization := NewCollectionAuthorization(
				projectMembershipFunc(func(_ context.Context, _ ProjectMembershipLookup) (ProjectMembership, error) { return grant, nil }),
				consentAuthorityFunc(func(_ context.Context, _ ConsentLookup) (CollectionConsent, error) {
					t.Fatal("consent authority called for an unauthorized membership")
					return CollectionConsent{}, nil
				}),
			)
			requireConsentFailure(t, authorization.Check(t.Context(), principal.ActorRef, principal.Scope, request), CollectionDenied, "authorization")
		})
	}
}

func TestCollectionAuthorizationHandlesMembershipFailureAndCancellation(t *testing.T) {
	request, principal, _, _ := consentFixture()
	denyConsent := consentAuthorityFunc(func(_ context.Context, _ ConsentLookup) (CollectionConsent, error) {
		t.Fatal("consent authority called after failed membership lookup")
		return CollectionConsent{}, nil
	})
	unconfigured := NewCollectionAuthorization(nil, denyConsent)
	requireConsentFailure(t, unconfigured.Check(t.Context(), principal.ActorRef, principal.Scope, request), ProjectMembershipUnavailable, "dependency")

	grant := ProjectMembership{ActorRef: principal.ActorRef, Scope: principal.Scope, Active: true, DiscoveryAllowed: true}
	upstream := errors.New("synthetic-canary membership backend error")
	failing := NewCollectionAuthorization(projectMembershipFunc(func(_ context.Context, _ ProjectMembershipLookup) (ProjectMembership, error) {
		return grant, upstream
	}), denyConsent)
	err := failing.Check(t.Context(), principal.ActorRef, principal.Scope, request)
	requireConsentFailure(t, err, ProjectMembershipUnavailable, "dependency")
	if errors.Is(err, upstream) || strings.Contains(err.Error(), "synthetic-canary") {
		t.Fatal("membership authority diagnostics escaped")
	}

	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	cancelled := NewCollectionAuthorization(projectMembershipFunc(func(_ context.Context, _ ProjectMembershipLookup) (ProjectMembership, error) {
		cancel()
		return grant, nil
	}), denyConsent)
	requireConsentFailure(t, cancelled.Check(ctx, principal.ActorRef, principal.Scope, request), CollectionCheckCancelled, "cancellation")
}

func TestCollectionAuthorizationIsolatesConcurrentOrganizationSelections(t *testing.T) {
	request, principal, consent, now := consentFixture()
	other := request
	other.Scope.OrganizationID = "another-org"
	authorization := NewCollectionAuthorization(
		projectMembershipFunc(func(_ context.Context, lookup ProjectMembershipLookup) (ProjectMembership, error) {
			return ProjectMembership{
				ActorRef: lookup.ActorRef, Scope: lookup.Scope,
				Active: true, DiscoveryAllowed: lookup.Scope == principal.Scope,
			}, nil
		}),
		consentAuthorityFunc(func(_ context.Context, lookup ConsentLookup) (CollectionConsent, error) {
			if lookup.Principal != principal {
				return CollectionConsent{}, errors.New("unexpected consent lookup")
			}
			return consent, nil
		}),
	)
	authorization.consent.now = func() time.Time { return now }

	t.Run("authorized organization", func(t *testing.T) {
		t.Parallel()
		if err := authorization.Check(t.Context(), principal.ActorRef, principal.Scope, request); err != nil {
			t.Fatal(err)
		}
	})
	t.Run("same project ID outside discovery permission", func(t *testing.T) {
		t.Parallel()
		requireConsentFailure(t, authorization.Check(t.Context(), principal.ActorRef, other.Scope, other), CollectionDenied, "authorization")
	})
}
