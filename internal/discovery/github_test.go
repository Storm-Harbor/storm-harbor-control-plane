package discovery

import (
	"context"
	"errors"
	"strings"
	"sync"
	"testing"
	"time"
)

type gitHubAccessFunc func(context.Context, GitHubAccessLookup) (GitHubAccess, error)

func (f gitHubAccessFunc) ResolveGitHubAccess(ctx context.Context, lookup GitHubAccessLookup) (GitHubAccess, error) {
	return f(ctx, lookup)
}

func gitHubFixture() (Request, CollectionPrincipal, CollectionConsent, GitHubTarget, GitHubAccess) {
	request, actor, consent, _ := consentFixture()
	source := request.Sources[0]
	policy := GitHubDiscoveryPolicy{
		JourneyRef: "restore-check", JourneyRevision: strings.Repeat("c", 40),
		EnvironmentRef: "dev", PathPolicyRef: "dev-manifests", AppPolicyRef: "discovery-dev",
		Caller:    GitHubRepository{HostRef: "git-host", AppID: 1, InstallationID: 2, OwnerID: 3, RepositoryID: 10},
		CallerRef: "protected-dispatch", CallerRevision: strings.Repeat("d", 40),
		ReusableRef: "collect", ReusableRevision: strings.Repeat("e", 40),
	}
	consent.GitHubPolicy = policy
	target := GitHubTarget{
		Repository:  GitHubRepository{HostRef: "git-host", AppID: 1, InstallationID: 2, OwnerID: 3, RepositoryID: 4},
		SourceAlias: source.Alias, Revision: source.Revision,
		Workload: GitHubWorkload{
			Policy: policy, Method: "github-app-workload-federation", Event: "workflow_dispatch",
			ValidFrom: consent.ValidFrom, ExpiresAt: consent.ValidFrom.Add(time.Minute),
		},
	}
	grant := GitHubAccess{
		Lookup:     GitHubAccessLookup{Principal: actor, ConsentRef: request.ConsentRef, PolicyRef: request.PolicyRef, Source: source},
		Repository: target.Repository, InstallationActive: true, RepositorySelected: true,
		CurrentPolicy: policy, FederationPolicyActive: true, PrivateReadOnlyApp: true, DevelopmentEnrolled: true,
		ContentsReadable: true, RevisionAllowed: true,
		ValidFrom: consent.ValidFrom, ExpiresAt: consent.ExpiresAt,
	}
	return request, actor, consent, target, grant
}

func gitHubCollection(consent CollectionConsent) CollectionAuthorization {
	gate := NewCollectionAuthorization(
		projectMembershipFunc(func(_ context.Context, l ProjectMembershipLookup) (ProjectMembership, error) {
			return ProjectMembership{ActorRef: l.ActorRef, Scope: l.Scope, Active: true, DiscoveryAllowed: true}, nil
		}),
		consentAuthorityFunc(func(context.Context, ConsentLookup) (CollectionConsent, error) {
			return consent, nil
		}),
	)
	gate.consent.now = func() time.Time { return consent.ValidFrom }
	return gate
}

func TestGitHubAuthorizationRechecksEveryBoundary(t *testing.T) {
	request, actor, consent, target, grant := gitHubFixture()
	var calls []string
	active := true
	collection := NewCollectionAuthorization(
		projectMembershipFunc(func(_ context.Context, l ProjectMembershipLookup) (ProjectMembership, error) {
			calls = append(calls, "membership")
			return ProjectMembership{ActorRef: l.ActorRef, Scope: l.Scope, Active: active, DiscoveryAllowed: true}, nil
		}),
		consentAuthorityFunc(func(context.Context, ConsentLookup) (CollectionConsent, error) {
			calls = append(calls, "consent")
			return consent, nil
		}),
	)
	collection.consent.now = func() time.Time { return consent.ValidFrom }
	gate := NewGitHubAuthorization(collection, gitHubAccessFunc(func(ctx context.Context, l GitHubAccessLookup) (GitHubAccess, error) {
		calls = append(calls, "binding")
		if ctx != t.Context() || l != grant.Lookup {
			t.Fatal("wrong context or source lookup")
		}
		return grant, nil
	}))
	check := func(want string, allowed bool) {
		t.Helper()
		calls = nil
		err := gate.Check(t.Context(), actor, request, target)
		if strings.Join(calls, "/") != want {
			t.Fatalf("unexpected calls %v", calls)
		}
		if !allowed {
			requireConsentFailure(t, err, CollectionDenied, "authorization")
		} else if err != nil {
			t.Fatal(err)
		}
	}
	check("membership/consent/binding", true)
	grant.RepositorySelected = false
	check("membership/consent/binding", false)
	grant.RepositorySelected = true
	consent.Revoked = true
	check("membership/consent", false)
	consent.Revoked = false
	active = false
	check("membership", false)
}

func TestGitHubInvalidTargetStopsBeforeAuthorities(t *testing.T) {
	request, actor, _, target, _ := gitHubFixture()
	gate := NewGitHubAuthorization(NewCollectionAuthorization(projectMembershipFunc(func(context.Context, ProjectMembershipLookup) (ProjectMembership, error) {
		t.Fatal("invalid source reached membership")
		return ProjectMembership{}, nil
	}), nil), nil)
	for name, change := range map[string]func(*GitHubTarget){
		"host URL":             func(x *GitHubTarget) { x.Repository.HostRef = "https://invalid.example" },
		"missing app":          func(x *GitHubTarget) { x.Repository.AppID = 0 },
		"missing installation": func(x *GitHubTarget) { x.Repository.InstallationID = -1 },
		"missing owner":        func(x *GitHubTarget) { x.Repository.OwnerID = 0 },
		"missing repository":   func(x *GitHubTarget) { x.Repository.RepositoryID = 0 },
		"other alias":          func(x *GitHubTarget) { x.SourceAlias = "unknown" },
		"non git":              func(x *GitHubTarget) { x.SourceAlias = request.Sources[1].Alias; x.Revision = "" },
		"branch":               func(x *GitHubTarget) { x.Revision = "master" },
		"different commit":     func(x *GitHubTarget) { x.Revision = strings.Repeat("b", 40) },
	} {
		t.Run(name, func(t *testing.T) {
			other := target
			change(&other)
			requireConsentFailure(t, gate.Check(t.Context(), actor, request, other), CollectionDenied, "authorization")
		})
	}
	foreign := actor
	foreign.Scope.ProjectID = "different-project"
	requireCode(t, gate.Check(t.Context(), foreign, request, target), ScopeMismatch)
	duplicate := request
	duplicate.Sources = []Source{request.Sources[0], request.Sources[0]}
	requireCode(t, gate.Check(t.Context(), actor, duplicate, target), InvalidRequest)
	target.Revision = strings.Repeat("0", 40)
	request.Sources[0].Revision = target.Revision
	requireConsentFailure(t, gate.Check(t.Context(), actor, request, target), CollectionDenied, "authorization")
}

func TestGitHubAccessRequiresExactCurrentGrant(t *testing.T) {
	request, actor, consent, target, approved := gitHubFixture()
	for name, change := range map[string]func(*GitHubAccess){
		"absent":             func(g *GitHubAccess) { *g = GitHubAccess{} },
		"other actor":        func(g *GitHubAccess) { g.Lookup.Principal.ActorRef = "another" },
		"other organization": func(g *GitHubAccess) { g.Lookup.Principal.Scope.OrganizationID = "another" },
		"other project":      func(g *GitHubAccess) { g.Lookup.Principal.Scope.ProjectID = "another" },
		"other consent":      func(g *GitHubAccess) { g.Lookup.ConsentRef = "different" },
		"old policy":         func(g *GitHubAccess) { g.Lookup.PolicyRef = "earlier" },
		"other source":       func(g *GitHubAccess) { g.Lookup.Source.Alias = "sibling" },
		"changed binding":    func(g *GitHubAccess) { g.Lookup.Source.BindingRef = "changed" },
		"changed revision":   func(g *GitHubAccess) { g.Lookup.Source.Revision = strings.Repeat("b", 40) },
		"other host":         func(g *GitHubAccess) { g.Repository.HostRef = "alternate" },
		"other app":          func(g *GitHubAccess) { g.Repository.AppID++ },
		"other installation": func(g *GitHubAccess) { g.Repository.InstallationID++ },
		"transferred":        func(g *GitHubAccess) { g.Repository.OwnerID++ },
		"recreated":          func(g *GitHubAccess) { g.Repository.RepositoryID++ },
		"suspended":          func(g *GitHubAccess) { g.InstallationActive = false },
		"removed":            func(g *GitHubAccess) { g.RepositorySelected = false },
		"permission removed": func(g *GitHubAccess) { g.ContentsReadable = false },
		"unapproved commit":  func(g *GitHubAccess) { g.RevisionAllowed = false },
		"not yet active":     func(g *GitHubAccess) { g.ValidFrom = g.ValidFrom.Add(time.Nanosecond) },
		"expired":            func(g *GitHubAccess) { g.ExpiresAt = g.ValidFrom },
		"short window":       func(g *GitHubAccess) { g.ExpiresAt = g.ExpiresAt.Add(-time.Nanosecond) },
		"missing expiry":     func(g *GitHubAccess) { g.ExpiresAt = time.Time{} },
	} {
		t.Run(name, func(t *testing.T) {
			grant := approved
			change(&grant)
			gate := NewGitHubAuthorization(gitHubCollection(consent), gitHubAccessFunc(func(context.Context, GitHubAccessLookup) (GitHubAccess, error) { return grant, nil }))
			requireConsentFailure(t, gate.Check(t.Context(), actor, request, target), CollectionDenied, "authorization")
		})
	}
}

func TestGitHubAccessFailureAndElapsedConsent(t *testing.T) {
	request, actor, consent, target, grant := gitHubFixture()
	collection := gitHubCollection(consent)
	now := consent.ValidFrom
	collection.consent.now = func() time.Time { return now }
	missing := NewGitHubAuthorization(collection, nil)
	requireConsentFailure(t, missing.Check(t.Context(), actor, request, target), GitHubAccessUnavailable, "dependency")
	cancelled, cancel := context.WithCancel(t.Context())
	defer cancel()
	failed := NewGitHubAuthorization(collection, gitHubAccessFunc(func(ctx context.Context, _ GitHubAccessLookup) (GitHubAccess, error) {
		if ctx == cancelled {
			cancel()
		}
		return grant, errors.New("private upstream canary")
	}))
	requireConsentFailure(t, failed.Check(t.Context(), actor, request, target), GitHubAccessUnavailable, "dependency")
	requireConsentFailure(t, failed.Check(cancelled, actor, request, target), CollectionCheckCancelled, "cancellation")
	slow := NewGitHubAuthorization(collection, gitHubAccessFunc(func(context.Context, GitHubAccessLookup) (GitHubAccess, error) {
		now = now.Add(time.Nanosecond)
		grant.ExpiresAt = grant.ExpiresAt.Add(time.Hour)
		return grant, nil
	}))
	requireConsentFailure(t, slow.Check(t.Context(), actor, request, target), CollectionDenied, "authorization")
}

func TestGitHubCollidingAliasesAcrossConcurrentScopes(t *testing.T) {
	request, actor, consent, target, grant := gitHubFixture()
	consents := make(map[ConsentLookup]CollectionConsent)
	grants := make(map[GitHubAccessLookup]GitHubAccess)
	collection := gitHubCollection(consent)
	collection.consent.authority = consentAuthorityFunc(func(_ context.Context, l ConsentLookup) (CollectionConsent, error) {
		return consents[l], nil
	})
	gate := NewGitHubAuthorization(collection, gitHubAccessFunc(func(_ context.Context, l GitHubAccessLookup) (GitHubAccess, error) {
		return grants[l], nil
	}))
	principals := []CollectionPrincipal{actor, actor, actor}
	principals[1].Scope.ProjectID = "another-project"
	principals[2].Scope.OrganizationID = "another-org"
	for i, principal := range principals {
		decision := consent
		decision.Approved.Scope = principal.Scope
		consents[ConsentLookup{Principal: principal, ConsentRef: request.ConsentRef}] = decision
		binding := grant
		binding.Lookup.Principal = principal
		binding.Repository.RepositoryID += int64(i)
		grants[binding.Lookup] = binding
	}
	var wg sync.WaitGroup
	for i, principal := range principals {
		wg.Go(func() {
			scoped := request
			scoped.Scope = principal.Scope
			for j := range principals {
				attempt := target
				attempt.Repository.RepositoryID += int64(j)
				err := gate.Check(t.Context(), principal, scoped, attempt)
				if i == j && err != nil {
					t.Errorf("own repository denied: %v", err)
				}
				if i != j && (err == nil || err.Error() != string(CollectionDenied)) {
					t.Errorf("foreign repository result: %v", err)
				}
			}
		})
	}
	wg.Wait()
}

func TestGitHubSameRevisionRequiresSelectedBinding(t *testing.T) {
	request, actor, consent, target, grant := gitHubFixture()
	second := request.Sources[0]
	second.Alias, second.BindingRef = "other-source", "another-binding"
	request.Sources = append(request.Sources, second)
	consent.Approved = request
	target.SourceAlias = second.Alias
	gate := NewGitHubAuthorization(gitHubCollection(consent), gitHubAccessFunc(func(_ context.Context, l GitHubAccessLookup) (GitHubAccess, error) {
		if l.Source != second {
			t.Fatal("commit collision selected the wrong source")
		}
		return grant, nil
	}))
	requireConsentFailure(t, gate.Check(t.Context(), actor, request, target), CollectionDenied, "authorization")
	grant.Lookup.Source = second
	if err := gate.Check(t.Context(), actor, request, target); err != nil {
		t.Fatal(err)
	}
}
