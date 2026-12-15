// Package postgres provides the PostgreSQL discovery authority adapter.
package postgres

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/Storm-Harbor/storm-harbor-control-plane/internal/discovery"
)

const membershipQuery = `
SELECT actor_ref, organization_id, project_id
FROM storm_discovery.project_memberships
WHERE actor_ref = $1 AND organization_id = $2 AND project_id = $3
  AND discovery_allowed AND revoked_at IS NULL
  AND valid_from <= statement_timestamp() AND expires_at > statement_timestamp()`

var errMembershipUnavailable = errors.New("project membership store unavailable")

// MembershipAuthority reads current grants from the authoritative PostgreSQL
// primary. The caller owns the connection pool and its credentials.
type MembershipAuthority struct {
	db *sql.DB
}

var _ discovery.ProjectMembershipAuthority = MembershipAuthority{}

func NewMembershipAuthority(db *sql.DB) MembershipAuthority {
	return MembershipAuthority{db: db}
}

func (a MembershipAuthority) ResolveProjectMembership(ctx context.Context, lookup discovery.ProjectMembershipLookup) (discovery.ProjectMembership, error) {
	if a.db == nil {
		return discovery.ProjectMembership{}, errMembershipUnavailable
	}
	ctx, cancel := context.WithTimeout(ctx, 3*time.Second)
	defer cancel()

	var grant discovery.ProjectMembership
	err := a.db.QueryRowContext(ctx, membershipQuery, lookup.ActorRef, lookup.Scope.OrganizationID, lookup.Scope.ProjectID).
		Scan(&grant.ActorRef, &grant.Scope.OrganizationID, &grant.Scope.ProjectID)
	if errors.Is(err, sql.ErrNoRows) {
		return discovery.ProjectMembership{}, nil
	}
	if err != nil {
		return discovery.ProjectMembership{}, errMembershipUnavailable
	}
	grant.Active = true
	grant.DiscoveryAllowed = true
	return grant, nil
}
