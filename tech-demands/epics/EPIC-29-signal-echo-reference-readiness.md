# Epic 29 — Signal Echo reference readiness

Owner-approved role:2026-12-13. Parent:
[Journey #28](https://github.com/Storm-Harbor/storm-harbor-control-plane/issues/28).
Native lifecycle:
[Epic #29](https://github.com/Storm-Harbor/storm-harbor-control-plane/issues/29).
GitHub owns current status, assignment, estimates and issue relationships.

Define the independent reference-workload contract before recovery execution.
The initial delivery is
[documentation #30](https://github.com/Storm-Harbor/storm-harbor-control-plane/issues/30),
covering roles, actual prototype versus planned capability, synthetic data,
portable backup/engine compatibility, private bindings, target lifecycle,
execution prerequisites, verification and evidence. This does not implement
the upstream Signal Echo API/infrastructure or the Storm Harbor executor.

Use the [core plan](../../docs/SPECS-CONTROL-PLANE.md) and
[Lens plan](../../docs/SPECS-HARBOR-LENS.md). Preserve the owner's delivery order:
published synthetic Lens, product-website depth/stable demo link, then core
execution stages. Reference planning can proceed independently while Signal
Echo develops. Each new executable child needs explicit scope, focused-hour
estimate, dependency and acceptance criteria before implementation.

Signal Echo's initial cloud remains its own decision; DigitalOcean is under
evaluation. Qualify Storm Harbor's first GCP target independently. Keep both
products separate and preserve the Go core baseline, optional AI, project
privacy and manually approved source/provider changes. No repository creation,
code reuse, cloud mutation, license selection or credential access is granted
by this planning record.
