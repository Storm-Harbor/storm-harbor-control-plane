# Integrated checkout rehearsal

**You own a fictional checkout service.** Customers must be able to place orders without losing earlier purchases, receiving duplicates or exposing their details. What could put them at risk today? What evidence would you need before allowing checkout to resume?

Allow **60 minutes**. Share only this page and the [blank decision record](checkout-record.md) with participants. The facilitator releases evidence one card at a time. Record each decision before asking for the next card.

## Set the boundary

The fictional organization is `practice`, project `checkout`, release `shop-r1`, exercise policy `tabletop-v1`. The only target is the local simulation `checkout-dr-restore`. Agree the exact kit revision and expiry with the facilitator. Use role labels on this sheet. Keep the actual authorization with the accountable owner.

- **Service owner** decides whether to begin, consider a new candidate, stop or recommend a simulated return.
- **Operations** explains dependencies and checks the declared recovery point age locally.
- **Security and privacy reviewers** assess exposure, evidence quality and permitted use. State any disagreement before the owner decides.
- **Facilitator and observer** release the facts, keep the clocks separate and follow up on gaps. One person may take both roles. Record any other combined roles and any missing independent review.

Only the exercise owner can authorize each bounded attempt. Anyone may pause. Stop on expiry, revocation, scope drift or a request for real data, company code, access, external calls or changes. A different candidate or retest requires a new decision. Leave AI off. No action in this exercise can switch traffic or recover a real environment.

## Agree what customers need

| Business question | Agreed limit |
| --- | --- |
| How far back can consistent orders go? | **RPO** · at most 5 minutes before disruption |
| When must minimum checkout service be demonstrated? | **RTO** · within 30 minutes from disruption |
| What counts as minimum service? | **MBCO** · at least 80 successful checkouts in **each** of five consecutive minutes, no duplicates and completed reconciliation |
| When is the disruption intolerable? | **MTPD** · 2 hours from disruption |
| How long may the tabletop take? | **TTO** · 60 minutes including local closeout. Record an overrun separately and stop at authorization expiry |

## Work through the decisions

| Minutes | Ask the team |
| --- | --- |
| 0–10 | Who can decide? Which actions, revision and expiry are we approving? What would stop the session? |
| 10–20 | Before an interruption, which dependency poses the greatest concern? What could happen to an order? Which safeguards have current evidence? |
| 20–30 | What does the proposed point imply for customers? Should we examine it, request another or stop? |
| 30–40 | Can we trust the next input? Which evidence shows the service actually meets the agreed minimum? |
| 40–50 | What is the continuity verdict? What is the cybersecurity verdict? What would you recommend, and why? |
| 50–60 | Who owns each gap? By when? What would change your decision? What has to be retained or removed? |

Use the [record](checkout-record.md) for all answers. Keep actual session times separate from the fictional UTC clock. A simulation result answers only the question about input age. Leave unobserved values unknown.

Before the first card, write down one preventive change you would consider and what evidence would justify it. Revisit your answer in the debrief.
