# Glossary

| Term | Usage on this platform |
| --- | --- |
| BCM | continuity of the business as a whole |
| ITSM | management of IT services; the “M” stands for *Management* |
| ITSCM | continuity of the IT services that support the business |
| Cyber resilience | ability to withstand, respond to and recover safely from a cyber incident. See the [exposure review](../SPECS-CYBER-RESILIENCE.md) |
| MTTC | mean time from detection to verified containment across comparable events. See [exercise measurements](../SPECS-INTEGRATED-RECOVERY.md#decide-and-measure) |
| Disaster Recovery | technical recovery of infrastructure, data, applications, and services |
| Control plane | external layer that discovers, correlates, decides, and orchestrates |
| Federated Source of Truth | authoritative sources by domain, reconciled into a common view |
| Desired state | intended state in Git, Terraform, or GitOps |
| Actual state | reality observed through backends and APIs |
| Recovery readiness | demonstrable ability to recover now |
| MTPD / MTD | impact threshold and tolerable downtime of a defined process |
| MBCO | minimum acceptable service during disruption |
| RTO / RPO | target recovery time and tolerated data gap |
| RTA / RPA | observed recovery time and verified data gap in a run |
| RTC / RPC | demonstrated recovery time and recoverable point with supporting evidence |
| TTO / TTA | planned and actual exercise duration |
| MTTD / MTTA / MTTR / MTBF | mean detection, acknowledgement and recovery times, and mean time between failures |
| Recovery tier | class that groups criticality, objectives, and strategy |
| Recovery point | backup, snapshot, or log position eligible for restoration |
| Evidence | structured, integrity-protected proof of input, decision, execution, and outcome |
| CRD | declarative Kubernetes API extension with its own schema |
| Operator | controller that reconciles Custom Resources through control loops |
| Adapter | implementation of a control plane contract for an external system |
| Failure domain | set of components that can fail from the same cause |

See [Recovery metrics and acceptance](../SPECS-RECOVERY-METRICS.md) for definitions, units, evidence and interpretation of ambiguous terms.
