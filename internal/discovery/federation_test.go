package discovery

import (
	"context"
	"strings"
	"testing"
	"time"
)

func TestGitHubFederationRejectsUnboundWorkloadsBeforeAccess(t *testing.T) {
	request, actor, consent, target, _ := gitHubFixture()
	gate := NewGitHubAuthorization(gitHubCollection(consent), gitHubAccessFunc(func(context.Context, GitHubAccessLookup) (GitHubAccess, error) {
		t.Fatal("unapproved workload reached repository authority")
		return GitHubAccess{}, nil
	}))
	for name, change := range map[string]func(*GitHubWorkload){
		"missing":             func(w *GitHubWorkload) { *w = GitHubWorkload{} },
		"personal":            func(w *GitHubWorkload) { w.Method = "pat" },
		"signing key":         func(w *GitHubWorkload) { w.Method = "private-key" },
		"indirect":            func(w *GitHubWorkload) { w.Method = "broker" },
		"wrong event":         func(w *GitHubWorkload) { w.Event = "pull_request" },
		"expired":             func(w *GitHubWorkload) { w.ExpiresAt = consent.ValidFrom },
		"future":              func(w *GitHubWorkload) { w.ValidFrom = w.ValidFrom.Add(time.Nanosecond) },
		"qa":                  func(w *GitHubWorkload) { w.Policy.EnvironmentRef = "qa" },
		"production":          func(w *GitHubWorkload) { w.Policy.EnvironmentRef = "prod" },
		"another journey":     func(w *GitHubWorkload) { w.Policy.JourneyRef = "other" },
		"new intent":          func(w *GitHubWorkload) { w.Policy.JourneyRevision = strings.Repeat("a", 40) },
		"other paths":         func(w *GitHubWorkload) { w.Policy.PathPolicyRef = "private-canary" },
		"other policy":        func(w *GitHubWorkload) { w.Policy.AppPolicyRef = "policy-two" },
		"other dr repository": func(w *GitHubWorkload) { w.Policy.Caller.RepositoryID++ },
		"other caller":        func(w *GitHubWorkload) { w.Policy.CallerRef = "other-dispatch" },
		"changed caller":      func(w *GitHubWorkload) { w.Policy.CallerRevision = strings.Repeat("a", 40) },
		"other workflow":      func(w *GitHubWorkload) { w.Policy.ReusableRef = "other" },
		"changed workflow":    func(w *GitHubWorkload) { w.Policy.ReusableRevision = strings.Repeat("a", 40) },
	} {
		t.Run(name, func(t *testing.T) {
			attempt := target
			change(&attempt.Workload)
			requireConsentFailure(t, gate.Check(t.Context(), actor, request, attempt), CollectionDenied, "authorization")
		})
	}
}

func TestGitHubFederationRejectsInvalidPolicyEvenWhenAllRecordsAgree(t *testing.T) {
	for name, change := range map[string]func(*GitHubDiscoveryPolicy){
		"missing environment":        func(p *GitHubDiscoveryPolicy) { p.EnvironmentRef = "" },
		"wildcard":                   func(p *GitHubDiscoveryPolicy) { p.EnvironmentRef = "*" },
		"missing app policy":         func(p *GitHubDiscoveryPolicy) { p.AppPolicyRef = "" },
		"raw path":                   func(p *GitHubDiscoveryPolicy) { p.PathPolicyRef = "private/canary" },
		"no journey":                 func(p *GitHubDiscoveryPolicy) { p.JourneyRef = "" },
		"unpinned intent":            func(p *GitHubDiscoveryPolicy) { p.JourneyRevision = "main" },
		"other host":                 func(p *GitHubDiscoveryPolicy) { p.Caller.HostRef = "another-host" },
		"other app":                  func(p *GitHubDiscoveryPolicy) { p.Caller.AppID++ },
		"other installation":         func(p *GitHubDiscoveryPolicy) { p.Caller.InstallationID++ },
		"other owner":                func(p *GitHubDiscoveryPolicy) { p.Caller.OwnerID++ },
		"no caller":                  func(p *GitHubDiscoveryPolicy) { p.Caller.RepositoryID = 0 },
		"source as caller":           func(p *GitHubDiscoveryPolicy) { p.Caller.RepositoryID = 4 },
		"missing caller workflow":    func(p *GitHubDiscoveryPolicy) { p.CallerRef = "" },
		"zero caller revision":       func(p *GitHubDiscoveryPolicy) { p.CallerRevision = strings.Repeat("0", 40) },
		"missing reusable workflow":  func(p *GitHubDiscoveryPolicy) { p.ReusableRef = "" },
		"unpinned reusable workflow": func(p *GitHubDiscoveryPolicy) { p.ReusableRevision = "v1" },
	} {
		t.Run(name, func(t *testing.T) {
			request, actor, consent, target, grant := gitHubFixture()
			change(&target.Workload.Policy)
			consent.GitHubPolicy = target.Workload.Policy
			grant.CurrentPolicy = target.Workload.Policy
			gate := NewGitHubAuthorization(gitHubCollection(consent), gitHubAccessFunc(func(context.Context, GitHubAccessLookup) (GitHubAccess, error) { return grant, nil }))
			requireConsentFailure(t, gate.Check(t.Context(), actor, request, target), CollectionDenied, "authorization")
		})
	}
}

func TestGitHubFederationRequiresCurrentIndependentDecision(t *testing.T) {
	request, actor, consent, target, approved := gitHubFixture()
	now := consent.ValidFrom
	collection := gitHubCollection(consent)
	collection.consent.now = func() time.Time { return now }
	grant := approved
	gate := NewGitHubAuthorization(collection, gitHubAccessFunc(func(context.Context, GitHubAccessLookup) (GitHubAccess, error) {
		return grant, nil
	}))
	if err := gate.Check(t.Context(), actor, request, target); err != nil {
		t.Fatal(err)
	}
	for name, revoke := range map[string]func(*GitHubAccess){
		"removed policy":                 func(g *GitHubAccess) { g.FederationPolicyActive = false },
		"app not exclusively read only":  func(g *GitHubAccess) { g.PrivateReadOnlyApp = false },
		"development no longer enrolled": func(g *GitHubAccess) { g.DevelopmentEnrolled = false },
		"changed binding":                func(g *GitHubAccess) { g.CurrentPolicy.EnvironmentRef = "other-dev" },
		"rotated policy":                 func(g *GitHubAccess) { g.CurrentPolicy.AppPolicyRef = "new-policy" },
	} {
		t.Run(name, func(t *testing.T) {
			grant = approved
			revoke(&grant)
			requireConsentFailure(t, gate.Check(t.Context(), actor, request, target), CollectionDenied, "authorization")
		})
	}

	// Workload expires during the lookup, while access and consent still cover
	// the entire collection window. The previous success cannot be reused.
	consent.ExpiresAt = consent.ExpiresAt.Add(time.Hour)
	approved.ExpiresAt = consent.ExpiresAt
	collection = gitHubCollection(consent)
	collection.consent.now = func() time.Time { return now }
	slow := NewGitHubAuthorization(collection, gitHubAccessFunc(func(context.Context, GitHubAccessLookup) (GitHubAccess, error) {
		now = target.Workload.ExpiresAt
		return approved, nil
	}))
	requireConsentFailure(t, slow.Check(t.Context(), actor, request, target), CollectionDenied, "authorization")
}
