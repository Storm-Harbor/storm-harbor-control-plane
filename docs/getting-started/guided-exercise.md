# First guided exercise

For the combined cybersecurity and continuity session, start with the [participant brief](checkout-rehearsal.md). This shorter walkthrough includes the recovery point answers. The [facilitator](checkout-facilitator.md) can reuse its three command blocks for software checks.

**Allow 45–60 minutes.** This tabletop uses a fictional checkout service and a local simulation. It rehearses a human decision about data loss. It cannot restore a database, test cloud access or prove recovery speed.

## Decide before starting

| Time | Lead | Task |
| --- | --- | --- |
| 0–10 min | Service owner | Confirm the scope, five-minute order RPO, 30-minute RTO and [minimum checkout service](../SPECS-RECOVERY-METRICS.md#business-limits-and-targets). Decide whether to proceed |
| 10–20 min | Facilitator | Introduce a 09:00 UTC interruption. The latest candidate is from 08:53. Ask which objective is at risk |
| 20–30 min | Operator | Run the first check. Ask the owner to stop, investigate or request a new recovery point |
| 30–45 min | Owner and operator | Authorize a separate retest with a candidate from 08:56. Compare both outcomes |
| 45–60 min | Observer | Document the decision, unknowns, corrective work, owner, due date and follow-up test |

One participant may facilitate and operate the simulation. The service owner makes the decisions. Stop if real data, credentials, cloud access or changes to a live system are requested. Use no company identifiers or private configuration.

## Rehearse locally

Use Node.js 26.6.0 in the control plane repository root and a POSIX shell. Keep all three blocks in the same session. The temporary directory separates the two attempts.

```bash
node --run check:runtime
pilot_dir="$(mktemp -d)" || exit 1
export pilot_dir
simulate_checkout() {
  env -i PATH="$PATH" \
    DR_DRY_RUN=true DR_CONFIRMATION=SIMULATE \
    DR_SCENARIO=database-recovery DR_TARGET=checkout-dr-restore \
    DR_PHASES=catalog,checksum,restore,validate,cleanup \
    DR_TARGET_RTO_MINUTES=30 DR_TARGET_RPO_MINUTES=5 \
    DR_RECOVERY_POINT_AGE_MINUTES="$1" \
    DR_EVIDENCE_DIRECTORY="$pilot_dir/$2" \
    node scripts/simulate-recovery.mjs
}
printf 'Session folder %s\n' "$pilot_dir"
```

**Decision 1.** Would you accept a recovery point seven minutes before disruption? Record the answer before checking it. The first command is expected to return a nonzero status. Use an interactive shell with automatic exit on error disabled.

```bash
simulate_checkout 7 first >"$pilot_dir/first.log" 2>&1
first_status=$?
cat "$pilot_dir/first.log"
printf 'Exit code %s\n' "$first_status"
```

Expect exit code 1 and `recovery point exceeds RPO`. The guard rejects the input before creating a JSON report. Save the rejection log. A rejection is the correct software behavior. The proposed recovery point misses the business target.

**Decision 2.** A synthetic four-minute candidate becomes available. The owner must decide whether to test it. If authorized, run this block.

```bash
simulate_checkout 4 retest
cat "$pilot_dir/retest/database-recovery.json"
```

Expect a simulation report showing four minutes against five, no cloud identity and zero external mutations. The simulator accepts an input age. Its mock signature, phase results and durations cannot prove data integrity, business recovery or actual elapsed time.

## Debrief

| Record | Fill in during the session |
| --- | --- |
| Owner decision | Proceed, stop or request another candidate, with reason and time |
| Evidence | First refusal log and separate retest report, if authorized |
| Remaining unknowns | Consistent restored point, recovery time, business throughput and cleanup in an actual environment |
| Corrective action | Owner role, due date, evidence required and retest reference |

Compare the [worked example](../SPECS-RECOVERY-METRICS.md#one-run) separately. Its timestamps are scenario facts supplied by the facilitator. They never come from the mock execution clock.

A technical pilot needs an independently approved isolated target, synthetic fixture, real restore mechanism, measurable service checks, scoped temporary identity, a stop procedure and verified cleanup. It requires separate evidence.
