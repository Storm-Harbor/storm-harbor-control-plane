//go:build postgres_integration

package postgres

import (
	"context"
	"crypto/rand"
	"database/sql"
	_ "embed"
	"errors"
	"net"
	"net/netip"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/Storm-Harbor/storm-harbor-control-plane/internal/discovery"
	recovery "github.com/Storm-Harbor/storm-lib-recovery-contracts"
	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/moby/moby/api/types/container"
	"github.com/moby/moby/api/types/network"
	"github.com/testcontainers/testcontainers-go"
	testnetwork "github.com/testcontainers/testcontainers-go/network"
	"github.com/testcontainers/testcontainers-go/wait"
)

//go:embed 001_project_memberships.sql
var membershipSchema string

//go:embed 002_discovery_replays.sql
var replaySchema string

const postgresImage = "docker.io/library/postgres@sha256:160c9d77c84f677c94b26bd4756374f9e5a482a2d225b727776e4d8ad864bf58"

type recordingConsent struct {
	calls  int
	record discovery.CollectionConsent
}

func (c *recordingConsent) ResolveCollectionConsent(_ context.Context, lookup discovery.ConsentLookup) (discovery.CollectionConsent, error) {
	c.calls++
	if lookup.Principal.ActorRef != c.record.ActorRef || lookup.Principal.Scope != c.record.Approved.Scope || lookup.ConsentRef != c.record.Approved.ConsentRef {
		return discovery.CollectionConsent{}, nil
	}
	return c.record, nil
}

func TestPostgresMembershipGatesConsent(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 3*time.Minute)
	defer cancel()
	admin, reader, _ := startDiscoveryDatabase(t, ctx)
	_, err := reader.ExecContext(ctx, `UPDATE storm_discovery.project_memberships SET discovery_allowed = true`)
	if errorSQLState(err) != "42501" {
		t.Fatalf("test reader must have SELECT-only access, got %v", err)
	}

	actor := "operator-one"
	scope := recovery.Scope{OrganizationID: "org-one", ProjectID: "shared-project"}
	request := discovery.Request{
		APIVersion: discovery.APIVersion, ID: "synthetic-request", Scope: scope, Mode: "read-only",
		ConsentRef: "consent-one", PolicyRef: "policy-one",
		Sources: []discovery.Source{{Alias: "app-source", Kind: discovery.Git, BindingRef: "app-repository", Revision: strings.Repeat("a", 40)}},
		Limits:  discovery.Limits{DurationSeconds: 30, MaxResources: 4, MaxBytes: 4096, MaxAgeSeconds: 60},
	}
	now := time.Now().UTC()
	consent := &recordingConsent{record: discovery.CollectionConsent{
		ActorRef: actor, Approved: request, CurrentPolicyRef: request.PolicyRef,
		MembershipActive: true, SourcesAllowed: true, ValidFrom: now.Add(-time.Minute), ExpiresAt: now.Add(time.Hour),
	}}
	authorization := discovery.NewCollectionAuthorization(NewMembershipAuthority(reader), consent)

	execSQL(t, ctx, admin, `INSERT INTO storm_discovery.project_memberships
	    (organization_id, project_id, actor_ref, discovery_allowed, valid_from, expires_at) VALUES
	    ('org-one', 'shared-project', 'operator-one', true, now() - interval '1 hour', now() + interval '1 hour'),
	    ('org-two', 'shared-project', 'operator-one', false, now() - interval '1 hour', now() + interval '1 hour'),
	    ('org-one', 'expired-project', 'operator-one', true, now() - interval '2 hours', now() - interval '1 hour'),
	    ('org-one', 'pending-project', 'operator-one', true, now() + interval '1 hour', now() + interval '2 hours')`)
	if err := authorization.Check(ctx, actor, scope, request); err != nil || consent.calls != 1 {
		t.Fatalf("current exact grant must reach consent once: %v, calls %d", err, consent.calls)
	}
	for _, candidate := range []struct{ actor, org, project string }{
		{actor, "org-two", "shared-project"}, {actor, "org-one", "expired-project"},
		{actor, "org-one", "pending-project"}, {actor, "org-one", "missing-project"},
		{"operator-two", "org-one", "shared-project"},
	} {
		t.Run(candidate.actor+"/"+candidate.org+"/"+candidate.project, func(t *testing.T) {
			candidateScope := recovery.Scope{OrganizationID: candidate.org, ProjectID: candidate.project}
			candidateRequest := request
			candidateRequest.Scope = candidateScope
			requireDecision(t, authorization.Check(ctx, candidate.actor, candidateScope, candidateRequest), discovery.CollectionDenied)
			if consent.calls != 1 {
				t.Fatal("an absent or invalid grant reached consent")
			}
		})
	}
	execSQL(t, ctx, admin, `UPDATE storm_discovery.project_memberships SET discovery_allowed = false WHERE organization_id = $1 AND project_id = $2 AND actor_ref = $3`, scope.OrganizationID, scope.ProjectID, actor)
	requireDecision(t, authorization.Check(ctx, actor, scope, request), discovery.CollectionDenied)
	execSQL(t, ctx, admin, `UPDATE storm_discovery.project_memberships SET discovery_allowed = true, revoked_at = now() WHERE organization_id = $1 AND project_id = $2 AND actor_ref = $3`, scope.OrganizationID, scope.ProjectID, actor)
	requireDecision(t, authorization.Check(ctx, actor, scope, request), discovery.CollectionDenied)
	if err := reader.Close(); err != nil {
		t.Fatal(err)
	}
	requireDecision(t, authorization.Check(ctx, actor, scope, request), discovery.ProjectMembershipUnavailable)
	if consent.calls != 1 {
		t.Fatal("revoked, removed or unavailable membership reached consent")
	}
}

func TestPostgresConsumesDispatchOnce(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 3*time.Minute)
	defer cancel()
	admin, reader, writer := startDiscoveryDatabase(t, ctx)
	d, j := [32]byte{1}, [32]byte{2}
	until := time.Now().UTC().Add(5 * time.Minute)
	if ok, err := NewReplayStore(reader).Consume(ctx, d, j, until); ok || err != errReplayUnavailable {
		t.Fatal("membership reader can insert")
	}
	for _, sql := range []string{"SELECT * FROM storm_discovery.consumed_dispatches", "DELETE FROM storm_discovery.consumed_dispatches", "SELECT * FROM storm_discovery.project_memberships"} {
		if _, err := writer.ExecContext(ctx, sql); errorSQLState(err) != "42501" {
			t.Fatal("unexpected writer privilege")
		}
	}
	const parallel = 12
	type result struct {
		won bool
		err error
	}
	start := make(chan struct{})
	results := make(chan result, parallel)
	for range parallel {
		go func() {
			<-start
			won, err := NewReplayStore(writer).Consume(ctx, d, j, until)
			results <- result{won, err}
		}()
	}
	close(start)
	wins := 0
	for range parallel {
		r := <-results
		if r.err != nil {
			t.Errorf("consume failed: %v", r.err)
		}
		if r.won {
			wins++
		}
	}
	if wins != 1 {
		t.Fatalf("got %d successful reservations", wins)
	}
	fresh := [32]byte{3}
	store := NewReplayStore(writer)
	for _, tc := range []struct {
		d, j     [32]byte
		deadline time.Time
		want     bool
	}{
		{fresh, j, until, false}, {d, fresh, until, false},
		{fresh, fresh, until.Add(-time.Hour), false}, {fresh, fresh, until.Add(time.Hour), false},
		{fresh, fresh, until, true},
	} {
		ok, err := store.Consume(ctx, tc.d, tc.j, tc.deadline)
		if err != nil || ok != tc.want {
			t.Fatalf("reservation %v, %v", ok, err)
		}
	}
	var rows int
	if err := admin.QueryRowContext(ctx, "SELECT count(*) FROM storm_discovery.consumed_dispatches").Scan(&rows); err != nil || rows != 2 {
		t.Fatal("unexpected retained row count")
	}
}

func startDiscoveryDatabase(t *testing.T, ctx context.Context) (*sql.DB, *sql.DB, *sql.DB) {
	t.Helper()
	isolation, err := testnetwork.New(ctx)
	if err != nil {
		t.Fatal(err)
	}
	testcontainers.CleanupNetwork(t, isolation)
	adminPassword, readerPassword := rand.Text(), rand.Text()
	databasePort := "5432/tcp"
	port, err := network.ParsePort(databasePort)
	if err != nil {
		t.Fatal(err)
	}
	connection := func(host string, port network.Port, username, password string) string {
		return (&url.URL{Scheme: "postgres", User: url.UserPassword(username, password), Host: net.JoinHostPort(host, port.Port()), Path: "/storm_membership", RawQuery: "sslmode=disable"}).String()
	}
	database, err := testcontainers.Run(ctx, postgresImage,
		testnetwork.WithNetwork([]string{"membership-db"}, isolation),
		testcontainers.WithEnv(map[string]string{"POSTGRES_PASSWORD": adminPassword, "POSTGRES_DB": "storm_membership"}),
		testcontainers.WithExposedPorts(databasePort),
		testcontainers.WithHostConfigModifier(func(cfg *container.HostConfig) {
			cfg.PortBindings = network.PortMap{port: {{HostIP: netip.MustParseAddr("127.0.0.1")}}}
		}),
		testcontainers.WithWaitStrategy(wait.ForSQL(databasePort, "pgx", func(host string, port network.Port) string {
			return connection(host, port, "postgres", adminPassword)
		}).WithStartupTimeout(90*time.Second)),
	)
	testcontainers.CleanupContainer(t, database)
	if err != nil {
		t.Fatal(err)
	}
	host, err := database.Host(ctx)
	if err != nil {
		t.Fatal(err)
	}
	mapped, err := database.MappedPort(ctx, databasePort)
	if err != nil {
		t.Fatal(err)
	}
	admin := openTestDatabase(t, connection(host, mapped, "postgres", adminPassword))
	execSQL(t, ctx, admin, membershipSchema)
	// rand.Text uses base32, so the generated value contains no SQL syntax.
	execSQL(t, ctx, admin, `CREATE ROLE discovery_reader LOGIN PASSWORD '`+readerPassword+`'`)
	execSQL(t, ctx, admin, `GRANT USAGE ON SCHEMA storm_discovery TO discovery_reader;
	    GRANT SELECT ON storm_discovery.project_memberships TO discovery_reader`)
	execSQL(t, ctx, admin, replaySchema)
	writerPassword := rand.Text()
	execSQL(t, ctx, admin, `CREATE ROLE replay_writer LOGIN PASSWORD '`+writerPassword+`'`)
	execSQL(t, ctx, admin, `GRANT USAGE ON SCHEMA storm_discovery TO replay_writer;
        GRANT INSERT ON storm_discovery.consumed_dispatches TO replay_writer`)
	return admin, openTestDatabase(t, connection(host, mapped, "discovery_reader", readerPassword)), openTestDatabase(t, connection(host, mapped, "replay_writer", writerPassword))
}

func openTestDatabase(t *testing.T, url string) *sql.DB {
	t.Helper()
	db, err := sql.Open("pgx", url)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	return db
}

func execSQL(t *testing.T, ctx context.Context, db *sql.DB, query string, args ...any) {
	t.Helper()
	if _, err := db.ExecContext(ctx, query, args...); err != nil {
		t.Fatal(err)
	}
}

func errorSQLState(err error) string {
	var pgErr interface{ SQLState() string }
	if errors.As(err, &pgErr) {
		return pgErr.SQLState()
	}
	return ""
}

func requireDecision(t *testing.T, err error, code discovery.Code) {
	t.Helper()
	var violation *discovery.Violation
	if !errors.As(err, &violation) || violation.Code != code || err.Error() != string(code) {
		t.Fatalf("expected safe %s decision, got %v", code, err)
	}
}
