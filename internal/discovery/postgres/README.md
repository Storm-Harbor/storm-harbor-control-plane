# PostgreSQL discovery membership adapter

This optional adapter implements `ProjectMembershipAuthority` for the protected discovery control plane. Apply `001_project_memberships.sql` through the database owner's reviewed migration process. The schema gives each actor an explicit discovery grant for one organization and project, with a finite validity window and revocation timestamp.

A future runtime supplies the `*sql.DB` pool connected to the authoritative primary and controls connection authentication, TLS, credentials and lifecycle. Use a dedicated reader with `USAGE` on `storm_discovery` and `SELECT` on `storm_discovery.project_memberships`. Grant creation and revocation belong to a separate authorized administration path.

The adapter reads current membership on every call, with parameterized actor and scope and a three-second timeout. Missing, disabled, future, expired and revoked grants lead to denial before consent. An unavailable database produces an authority error without database diagnostics. The caller still needs verified human identity, current scoped consent and the remaining workload and data-admission gates. The package does not wire a deployed runtime or change the public configuration contract.

## Single-use discovery dispatch

Apply `002_discovery_replays.sql` after the membership schema through a reviewed database migration. Use a separate primary connection with schema usage and only INSERT on `storm_discovery.consumed_dispatches`. Keep membership reads and retention maintenance under separate identities. The writer stores only a dispatch challenge digest, an issuer-scoped assertion identifier digest and a retention deadline. Both digests are independently unique across all workers. The adapter uses one autocommitted insert with a three-second timeout. Any uncertain result must stop discovery.

Synchronize application and database clocks. Keep entries through the later of dispatch expiry and assertion expiry, plus an operational clock safety margin. An independent maintenance role may delete expired rows after that margin. Never reuse a challenge. Block admission on unsafe clock drift, loss of a durable write or failover to a stale database. Before rollback, stop new sessions, drain the maximum outstanding window and preserve replay records until safe expiry. Runtime wiring and retention operations remain pending.

Run `go test -tags postgres_integration -count=1 -run '^TestPostgres(MembershipGatesConsent|ConsumesDispatchOnce)$' ./internal/discovery/postgres`. Tests use ephemeral containers and networks, synthetic grants, random passwords and dynamic loopback ports. Twelve concurrent attempts must yield one winner. The membership reader cannot insert and the replay writer cannot read either table or delete rows.
