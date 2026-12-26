package discovery

import (
	"context"
	"time"
)

const GitHubAccessUnavailable Code = "GITHUB_ACCESS_UNAVAILABLE"

// GitHubRepository identifies one repository in a trusted host registry.
// HostRef is a local key, never a URL supplied by a caller.
type GitHubRepository struct {
	HostRef        string
	AppID          int64
	InstallationID int64
	OwnerID        int64
	RepositoryID   int64
}

// GitHubTarget comes from the authenticated inbound adapter. The revision is
// the exact commit to read. Neither the target nor a grant belongs in YAML.
type GitHubTarget struct {
	Repository  GitHubRepository
	SourceAlias string
	Revision    string
}

// GitHubAccessLookup deliberately omits the inbound repository identity.
// Resolve the approved binding independently, within this principal's scope.
type GitHubAccessLookup struct {
	Principal  CollectionPrincipal
	ConsentRef string
	PolicyRef  string
	Source     Source
}

// GitHubAccess records the exact approved target and a bounded decision.
// The authority must refresh all four permissions for the same binding.
type GitHubAccess struct {
	Lookup               GitHubAccessLookup
	Repository           GitHubRepository
	InstallationActive   bool
	RepositorySelected   bool
	ContentsReadable     bool
	RevisionAllowed      bool
	ValidFrom, ExpiresAt time.Time
}

// GitHubAccessAuthority resolves the immutable, consented binding and current
// read permission in one scoped decision. Check selection, owner, suspension,
// revocation and the permitted commit on every lookup. Never follow a moved
// binding. Return zero for denial and an error for an unavailable authority.
type GitHubAccessAuthority interface {
	ResolveGitHubAccess(context.Context, GitHubAccessLookup) (GitHubAccess, error)
}

// GitHubAuthorization binds both trusted authorities at composition time.
type GitHubAuthorization struct {
	collection CollectionAuthorization
	access     GitHubAccessAuthority
}

func NewGitHubAuthorization(collection CollectionAuthorization, access GitHubAccessAuthority) GitHubAuthorization {
	return GitHubAuthorization{collection: collection, access: access}
}

// Check authorizes a single Git source at collection start. It never
// issues a credential or grants rights over other sources in the request.
func (a GitHubAuthorization) Check(ctx context.Context, principal CollectionPrincipal, request Request, target GitHubTarget) error {
	if err := validateCollectionAttempt(ctx, principal.ActorRef, principal.Scope, request); err != nil {
		return err
	}
	source, ok := target.selectedSource(request)
	if !ok {
		return failure(CollectionDenied, "authorization")
	}
	consent, err := a.collection.checkValidated(ctx, principal, request)
	if err != nil {
		return err
	}
	if a.access == nil {
		return failure(GitHubAccessUnavailable, "dependency")
	}

	lookup := GitHubAccessLookup{
		Principal: principal, ConsentRef: request.ConsentRef, PolicyRef: request.PolicyRef, Source: source,
	}
	grant, err := a.access.ResolveGitHubAccess(ctx, lookup)
	if ctx.Err() != nil {
		return failure(CollectionCheckCancelled, "cancellation")
	}
	if err != nil {
		return failure(GitHubAccessUnavailable, "dependency")
	}
	now := a.collection.consent.now()
	window := collectionWindow{grant.ValidFrom, grant.ExpiresAt}
	if grant.Lookup != lookup || grant.Repository != target.Repository ||
		!grant.InstallationActive || !grant.RepositorySelected || !grant.ContentsReadable || !grant.RevisionAllowed ||
		!window.covers(now, request.Limits) || !consent.covers(now, request.Limits) {
		return failure(CollectionDenied, "authorization")
	}
	return nil
}

// The request has already passed bounds, alias uniqueness and revision checks.
func (t GitHubTarget) selectedSource(request Request) (Source, bool) {
	r := t.Repository
	if !alias(r.HostRef) || r.AppID <= 0 || r.InstallationID <= 0 || r.OwnerID <= 0 || r.RepositoryID <= 0 ||
		t.Revision == "0000000000000000000000000000000000000000" {
		return Source{}, false
	}
	for _, s := range request.Sources {
		if s.Kind == Git && s.Alias == t.SourceAlias && s.Revision == t.Revision {
			return s, true
		}
	}
	return Source{}, false
}
