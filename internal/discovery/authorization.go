package discovery

import (
	"context"

	recovery "github.com/Storm-Harbor/storm-lib-recovery-contracts"
)

const ProjectMembershipUnavailable Code = "PROJECT_MEMBERSHIP_UNAVAILABLE"

// ProjectMembershipLookup binds the authenticated actor to the exact selected
// organization/project pair. The pair is a selector until the authority
// confirms membership and permission.
type ProjectMembershipLookup struct {
	ActorRef string
	Scope    recovery.Scope
}

// ProjectMembership is the current scoped decision returned by the authority.
// Both membership and permission under the effective discovery policy must
// be active. A zero record represents an absent or inaccessible membership.
type ProjectMembership struct {
	ActorRef         string
	Scope            recovery.Scope
	Active           bool
	DiscoveryAllowed bool
}

// ProjectMembershipAuthority resolves the exact actor and scope from trusted
// membership and policy data on every call. It observes expiration and
// revocation and honors context cancellation. Return an error if a current
// decision cannot be obtained.
type ProjectMembershipAuthority interface {
	ResolveProjectMembership(context.Context, ProjectMembershipLookup) (ProjectMembership, error)
}

// CollectionAuthorization checks whether an authenticated human can start
// the requested collection. It resolves scope before accessing scoped consent.
type CollectionAuthorization struct {
	membership ProjectMembershipAuthority
	consent    ConsentGate
}

func NewCollectionAuthorization(membership ProjectMembershipAuthority, consent CollectionAuthority) CollectionAuthorization {
	return CollectionAuthorization{membership: membership, consent: NewConsentGate(consent)}
}

// Check requires a canonical actor reference mapped from the verified issuer
// and subject by the inbound identity adapter. The caller supplies the
// selected scope independently of the discovery request. A successful check
// authorizes this attempt at the time of the decision.
func (a CollectionAuthorization) Check(ctx context.Context, actorRef string, selected recovery.Scope, request Request) error {
	if err := validateCollectionAttempt(ctx, actorRef, selected, request); err != nil {
		return err
	}
	_, err := a.checkValidated(ctx, CollectionPrincipal{ActorRef: actorRef, Scope: selected}, request)
	return err
}

func (a CollectionAuthorization) checkValidated(ctx context.Context, principal CollectionPrincipal, request Request) (collectionDecision, error) {
	if a.membership == nil {
		return collectionDecision{}, failure(ProjectMembershipUnavailable, "dependency")
	}

	membership, err := a.membership.ResolveProjectMembership(ctx, ProjectMembershipLookup{ActorRef: principal.ActorRef, Scope: principal.Scope})
	if ctx.Err() != nil {
		return collectionDecision{}, failure(CollectionCheckCancelled, "cancellation")
	}
	if err != nil {
		return collectionDecision{}, failure(ProjectMembershipUnavailable, "dependency")
	}
	if membership.ActorRef != principal.ActorRef || membership.Scope != principal.Scope || !membership.Active || !membership.DiscoveryAllowed {
		return collectionDecision{}, failure(CollectionDenied, "authorization")
	}
	return a.consent.checkConsent(ctx, principal, request)
}
