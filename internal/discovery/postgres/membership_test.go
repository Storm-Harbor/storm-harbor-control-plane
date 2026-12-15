package postgres

import (
	"errors"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/Storm-Harbor/storm-harbor-control-plane/internal/discovery"
	recovery "github.com/Storm-Harbor/storm-lib-recovery-contracts"
)

func TestMembershipAuthorityMapsScopedQueryOutcomes(t *testing.T) {
	lookup := discovery.ProjectMembershipLookup{
		ActorRef: "operator-one",
		Scope:    recovery.Scope{OrganizationID: "org-one", ProjectID: "shared-project"},
	}
	columns := []string{"actor_ref", "organization_id", "project_id"}
	allowed := discovery.ProjectMembership{
		ActorRef: lookup.ActorRef, Scope: lookup.Scope, Active: true, DiscoveryAllowed: true,
	}
	dbError := errors.New("private database diagnostics")
	for _, tc := range []struct {
		name string
		rows *sqlmock.Rows
		fail error
		want discovery.ProjectMembership
		err  error
	}{
		{
			name: "matching grant",
			rows: sqlmock.NewRows(columns).AddRow(lookup.ActorRef, lookup.Scope.OrganizationID, lookup.Scope.ProjectID),
			want: allowed,
		},
		{name: "missing grant", rows: sqlmock.NewRows(columns)},
		{name: "query failure", fail: dbError, err: errMembershipUnavailable},
		{name: "row decoding failure", rows: sqlmock.NewRows(columns).AddRow(nil, "org-one", "shared-project"), err: errMembershipUnavailable},
	} {
		t.Run(tc.name, func(t *testing.T) {
			db, mock, err := sqlmock.New(sqlmock.QueryMatcherOption(sqlmock.QueryMatcherEqual))
			if err != nil {
				t.Fatal(err)
			}
			defer db.Close()
			q := mock.ExpectQuery(membershipQuery).WithArgs(lookup.ActorRef, lookup.Scope.OrganizationID, lookup.Scope.ProjectID)
			if tc.fail != nil {
				q.WillReturnError(tc.fail)
			} else {
				q.WillReturnRows(tc.rows)
			}
			got, err := NewMembershipAuthority(db).ResolveProjectMembership(t.Context(), lookup)
			if got != tc.want || !errors.Is(err, tc.err) {
				t.Fatalf("got %+v, %v; want %+v, %v", got, err, tc.want, tc.err)
			}
			if err := mock.ExpectationsWereMet(); err != nil {
				t.Fatal(err)
			}
		})
	}
}

func TestMembershipAuthorityFailsClosedWithoutDatabase(t *testing.T) {
	grant, err := NewMembershipAuthority(nil).ResolveProjectMembership(t.Context(), discovery.ProjectMembershipLookup{})
	if grant != (discovery.ProjectMembership{}) || !errors.Is(err, errMembershipUnavailable) {
		t.Fatalf("got %+v, %v", grant, err)
	}
}
