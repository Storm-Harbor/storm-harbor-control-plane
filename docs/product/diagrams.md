# Reading the diagrams

The maps explain accepted architecture, dependencies and recovery transitions. They are **design illustrations**, not live infrastructure, executed recovery or evidence of provider support. The current executable alpha validates manifests offline; real recovery execution remains planned.

## Start with the question

| Your question | Map to explore |
| --- | --- |
| Which system owns each kind of information? | [Overview](../index.md#one-operational-view-no-new-source-of-truth) |
| Where do control, execution and evidence belong? | [Control-plane layers](../architecture/control-plane.md#layered-diagram) |
| What can block a service? | [Inventory and dependencies](../architecture/inventory.md) |
| Which transitions are allowed? | [Recovery state machine](../architecture/control-plane.md#orchestration-as-a-state-machine) |
| How does information flow over time? | [Reconciliation sequence](../architecture/federated-source-of-truth.md#reconciliation) |
| Which steps run in the safe simulation? | [Pipeline flows](../operations/pipelines.md) |

## Explore without losing legibility

- **100%** restores readable size. The initial view does not shrink a complex system into tiny text.
- **− / +** adjust zoom. **Fit** shows the entire diagram, which can make large maps smaller; return to **100%** to read details.
- Scroll the canvas using its scrollbars, trackpad or touch. Drag the blank background with a mouse to pan. The page itself remains within the viewport.
- **Expand** opens a larger, modal workspace. **Escape** or **Close expanded view** returns to the article and restores the control's focus.
- Select a card or use **Inspect a component** with the keyboard. The inspector retains the component's full label, architectural group and incoming/outgoing connections.
- **Text alternative and diagram source** exposes the exact directed relationships and source definition. If JavaScript or the optional diagram asset is unavailable, the source remains readable in the article.

On narrower screens, and for dense maps with long chains, flow diagrams use a vertical arrangement. Sequence diagrams show an ordered message trace instead of squeezing many participant lanes into the phone. The message order, sender, receiver and text stay unchanged. These are presentation choices, not changes to system behavior.

## Read meaning, not just color

Cards identify components, decisions, evidence and rejection paths in text. Container boundaries retain the source's architectural groups. Arrows retain their direction and labels, including loops, denied branches and final evidence paths. Light and dark themes use the same semantics.

A connection says what the specific source defines; it does not automatically mean a deployed dependency, an implemented adapter or permission to execute a step. Read the surrounding technical description and current-stage checklist.

## Rendering and dependency boundary

The public diagrams use the free **JointJS Community/Core 4.3.5** under MPL-2.0, with **Dagre 3.1.5** under MIT for automatic layout. No paid JointJS+ component or account is required. Build tools bundle pinned browser assets locally; visitors do not need a diagram CDN. The export includes [third-party license notices](../assets/generated/third-party-notices.txt).

The `joint` fenced blocks are a bounded, existing diagram notation, not a general Mermaid interpreter, a resource manifest or executable workflow. Labels are rendered as text; they cannot grant capabilities, resolve secrets, call providers or start recovery. The renderer never contacts customer repositories or services.
