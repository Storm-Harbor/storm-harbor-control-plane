package discovery

import "time"

// GitHubDiscoveryPolicy is a protected binding, never a request or YAML field.
// References identify immutable records in the authorized project. CallerRef
// binds one top-level workflow on one protected branch. ReusableRef identifies
// the approved reusable workflow, independently pinned by its commit.
// JourneyRevision pins the reviewed discovery intent for a new journey.
type GitHubDiscoveryPolicy struct {
	JourneyRef, JourneyRevision   string
	EnvironmentRef, PathPolicyRef string
	AppPolicyRef                  string
	Caller                        GitHubRepository
	CallerRef, CallerRevision     string
	ReusableRef, ReusableRevision string
}

// GitHubWorkload is the result of the trusted inbound verifier. It must verify
// GitHub Actions issuer, audience, signature, time, replay, caller, protected
// environment and reusable workflow before resolving these local references.
// Never decode this record from user input or retain the underlying assertion.
type GitHubWorkload struct {
	Policy               GitHubDiscoveryPolicy
	Method, Event        string
	ValidFrom, ExpiresAt time.Time
}

// Only native GitHub App federation on a reviewed manual dispatch is in scope.
// The App, installation and account must match the selected source. The DR
// repository that dispatches the job must be distinct from the source.
func (w GitHubWorkload) matchesSource(source GitHubRepository) bool {
	p := w.Policy
	c := p.Caller
	return w.Method == "github-app-workload-federation" && w.Event == "workflow_dispatch" &&
		c.HostRef == source.HostRef && c.AppID == source.AppID && c.InstallationID == source.InstallationID &&
		c.OwnerID == source.OwnerID && c.RepositoryID > 0 && c.RepositoryID != source.RepositoryID &&
		alias(p.EnvironmentRef) && alias(p.PathPolicyRef) && alias(p.AppPolicyRef) &&
		alias(p.JourneyRef) && pinnedCommit(p.JourneyRevision) &&
		alias(p.CallerRef) && pinnedCommit(p.CallerRevision) &&
		alias(p.ReusableRef) && pinnedCommit(p.ReusableRevision)
}

func pinnedCommit(revision string) bool {
	return revisionPattern.MatchString(revision) && revision != "0000000000000000000000000000000000000000"
}

func (w GitHubWorkload) active(now time.Time) bool {
	return (collectionWindow{w.ValidFrom, w.ExpiresAt}).active(now)
}

// The configured authority supplies the live policy independently of the
// workload. Only explicitly enrolled development environments qualify.
// A valid workload must still be fresh after all dependency calls.
func (g GitHubAccess) permitsWorkload(w GitHubWorkload, now time.Time) bool {
	return g.CurrentPolicy == w.Policy && g.FederationPolicyActive &&
		g.PrivateReadOnlyApp && g.DevelopmentEnrolled && w.active(now)
}
