# Journey 28 — Signal Echo reference recovery

Owner-approved role:2026-12-13. Native lifecycle:
[Journey #28](https://github.com/Storm-Harbor/storm-harbor-control-plane/issues/28).
GitHub owns status, assignments, estimates and descendants; this record is not
a second board.

An adopter uses the independent Signal Echo application as a reproducible
example for Storm Harbor configuration and later qualified DR exercises.
Signal Echo supplies workload artifacts, synthetic fixtures and application
verification. Storm Harbor supplies the Go control plane, scoped deterministic
journeys, policies, provider adapters and evidence. Harbor Lens displays the
approved operational projection. Both products retain separate repositories,
roadmaps, languages, cloud decisions and data ownership.

[Epic #29](https://github.com/Storm-Harbor/storm-harbor-control-plane/issues/29)
defines reference readiness. Initial
[documentation #30](https://github.com/Storm-Harbor/storm-harbor-control-plane/issues/30)
records the boundaries and incremental checklist in
[SPECS-CONTROL-PLANE.md](../../docs/SPECS-CONTROL-PLANE.md).
Runtime deliveries need separately bounded issues and producer acceptance.

An actual exercise requires a qualified app/API/PostgreSQL/backup baseline,
authorized source versions, external secret/key access, isolated target and
lifecycle, approved exact plan, independent evidence and application-owned
restore checks. Restore a confirmed persisted synthetic canary; measure actual
RTO/RPO and idempotency. Ephemeral browser drafts remain outside the backup
contract. Qualify the DigitalOcean-to-Azure compute mapping, the proposed Neon
PostgreSQL restore, the DynamoDB-to-Cosmos DB
rebuild, and DNS-only record recovery and rollback as separate steps. Record one
exercise for temporary loss of the source and another for rebuilding an isolated
DigitalOcean target. Report database recovery, projection rebuild and DNS
convergence separately in Lens. A public case study depends on both exercises
passing and approval of the evidence for publication.

No real incident data, private knowledge, credentials, raw state or report
contents enter public examples or Lens evidence. Application-owned identity
and AI integrations never become mandatory Storm Harbor services. The current
Lens demo and offline CLI do not establish an implemented recovery executor.
Completion requires all accepted descendants and actual exercise evidence;
no DONE prefix is warranted from planning alone.
