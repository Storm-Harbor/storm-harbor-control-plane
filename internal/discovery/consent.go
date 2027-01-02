package discovery

import (
	"context"
	"reflect"
	"time"

	recovery "github.com/Storm-Harbor/storm-lib-recovery-contracts"
)

const (
	CollectionDenied               Code = "COLLECTION_DENIED"
	CollectionAuthorityUnavailable Code = "COLLECTION_AUTHORITY_UNAVAILABLE"
	CollectionCheckCancelled       Code = "COLLECTION_CHECK_CANCELLED"
)

// CollectionPrincipal binds an authenticated human to their authorized scope.
// ActorRef is a canonical local reference resolved from the verified issuer
// and subject. Keep this type out of request decoding and job payloads.
type CollectionPrincipal struct {
	ActorRef string
	Scope    recovery.Scope
}

// ConsentLookup keys the authority check to the authenticated actor and scope.
// ConsentRef selects a record within that scope.
type ConsentLookup struct {
	Principal  CollectionPrincipal
	ConsentRef string
}

// CollectionConsent represents the authority's current decision inputs for a
// lookup. CurrentPolicyRef is the effective immutable policy revision. The
// authority resolves source bindings and checks read-only access for the
// approved request under that policy, including their permitted paths and
// placement. Aliases used by an approved request must resolve to fixed bindings.
type CollectionConsent struct {
	ActorRef string
	Approved Request
	// GitHubPolicy is the immutable policy reviewed with this request.
	// Only GitHubAuthorization may use it to authorize a GitHub read.
	GitHubPolicy     GitHubDiscoveryPolicy
	CurrentPolicyRef string
	MembershipActive bool
	SourcesAllowed   bool
	Revoked          bool
	ValidFrom        time.Time
	ExpiresAt        time.Time
}

// CollectionAuthority reads consent, membership, policy and source access with
// one scoped, current decision. It must honor context cancellation and avoid
// stale decisions. Return a zero record for absent or inaccessible consent and
// an error for an unavailable authority. Only trusted adapters implement this
// port. Provider credentials and raw source data are outside its contract.
type CollectionAuthority interface {
	ResolveCollectionConsent(context.Context, ConsentLookup) (CollectionConsent, error)
}

// ConsentGate checks the approving human's access to begin a collection. It
// obtains a fresh authority decision on every call. Execution, reauthorization
// during collection and workload credentials belong to later consumers.
type ConsentGate struct {
	authority CollectionAuthority
	now       func() time.Time
}

func NewConsentGate(authority CollectionAuthority) ConsentGate {
	return ConsentGate{authority: authority, now: time.Now}
}

// Check requires exact reviewed inputs, including source order and all limits.
// The collection window must fit inside the remaining consent window. A nil
// result records a decision at the time of this check, with no reusable token.
func (g ConsentGate) Check(ctx context.Context, principal CollectionPrincipal, request Request) error {
	if err := validateCollectionAttempt(ctx, principal.ActorRef, principal.Scope, request); err != nil {
		return err
	}
	_, err := g.checkConsent(ctx, principal, request)
	return err
}

// A later authority lookup can consume time reserved for collection. Keep the
// original window inside the gate so it can be checked again after that lookup.
type collectionWindow struct {
	from, until time.Time
}

type collectionDecision struct {
	collectionWindow
	gitHubPolicy GitHubDiscoveryPolicy
}

func (w collectionWindow) active(now time.Time) bool {
	return validTime(now) && validTime(w.from) && validTime(w.until) &&
		!now.Before(w.from) && now.Before(w.until)
}

func (w collectionWindow) covers(now time.Time, limits Limits) bool {
	return w.active(now) && !now.Add(time.Duration(limits.DurationSeconds)*time.Second).After(w.until)
}

func (g ConsentGate) checkConsent(ctx context.Context, principal CollectionPrincipal, request Request) (collectionDecision, error) {
	if g.authority == nil {
		return collectionDecision{}, failure(CollectionAuthorityUnavailable, "dependency")
	}

	consent, err := g.authority.ResolveCollectionConsent(ctx, ConsentLookup{Principal: principal, ConsentRef: request.ConsentRef})
	if ctx.Err() != nil {
		return collectionDecision{}, failure(CollectionCheckCancelled, "cancellation")
	}
	if err != nil {
		return collectionDecision{}, failure(CollectionAuthorityUnavailable, "dependency")
	}
	if consent.ActorRef != principal.ActorRef || !consent.MembershipActive || !consent.SourcesAllowed || consent.Revoked ||
		consent.CurrentPolicyRef != request.PolicyRef || !reflect.DeepEqual(consent.Approved, request) {
		return collectionDecision{}, failure(CollectionDenied, "authorization")
	}

	window := collectionWindow{consent.ValidFrom, consent.ExpiresAt}
	if !window.covers(g.now(), request.Limits) {
		return collectionDecision{}, failure(CollectionDenied, "authorization")
	}
	return collectionDecision{window, consent.GitHubPolicy}, nil
}

func validateCollectionAttempt(ctx context.Context, actorRef string, selected recovery.Scope, request Request) error {
	if ctx.Err() != nil {
		return failure(CollectionCheckCancelled, "cancellation")
	}
	if !alias(actorRef) {
		return failure(CollectionDenied, "authorization")
	}
	return request.Validate(selected)
}
