# PostgreSQL discovery membership adapter

This optional adapter implements `ProjectMembershipAuthority` for the protected discovery control plane. Apply `001_project_memberships.sql` through the database owner's reviewed migration process. The schema gives each actor an explicit discovery grant for one organization and project, with a finite validity window and revocation timestamp.

A future runtime supplies the `*sql.DB` pool connected to the authoritative primary and controls connection authentication, TLS, credentials and lifecycle. Use a dedicated reader with `USAGE` on `storm_discovery` and `SELECT` on `storm_discovery.project_memberships`. Grant creation and revocation belong to a separate authorized administration path.

The adapter reads current membership on every call, with parameterized actor and scope and a three-second timeout. Missing, disabled, future, expired and revoked grants lead to denial before consent. An unavailable database produces an authority error without database diagnostics. The caller still needs verified human identity, current scoped consent and the remaining workload and data-admission gates. The package does not wire a deployed runtime or change the public configuration contract.

Run the PostgreSQL acceptance test with `go test -tags postgres_integration -count=1 -run '^TestPostgresMembershipGatesConsent$' ./internal/discovery/postgres`. The test uses an ephemeral container and network, synthetic grants, random test passwords, and a dynamic loopback port.
