# Feature Proposal: Unpack selected target-specific hook bindings

Related issue: [#1341](https://github.com/runkids/skillshare/issues/1341).

## Problem

An Agent Plugin can contain skills and a native hook that makes them work together. For example, a task-record skill can ship a session-start hook that resumes unfinished work. Installing the native plugin keeps this behavior on a compatible target. Unpacking its skill leaves a usable `SKILL.md` but loses automatic resume.

This is the documented boundary of [plugin unpack](../skills/skillshare/references/plugins.md). Discovery already reports root `hooks/` directories and vendor extensions as skipped in [`internal/bundle/spec.go`](../internal/bundle/spec.go). The AWS fixture in [`bundle_test.go`](../internal/bundle/bundle_test.go) includes a Claude extension that points at a hook manifest. This proposal extends the selection available to unpack. It does not assume that native hook formats are interchangeable.

## Proposed Solution

Cover every hook kind and event declared by a supported plugin format, including native executable, declarative and code-based bindings. Discovery must account for **every** binding, including unknown future kinds. Display a capability matrix by source format, handler kind, event and target. Distinguish exact managed import, retention through a native plugin installation, and unsupported bindings with the precise missing capability. Do not equate discovery or native retention with successful unpack. A target without the event or trust model cannot run that binding faithfully.

- CLI and dashboard previews show the source revision, target, handler kind, event, matcher, execution settings and required assets. Redact credential values. Keep default selection empty. Discovery, preview and unpack never run the hook.
- Apply only the reviewed revision and selection. Reuse managed hook entries and native client trust. Do not change trust or enable execution as a side effect of unpack. A target that cannot preserve those conditions remains unsupported.
- Record bundle ownership independently of a user's hook of the same name. Preflight all selections before modifying resources. On update show changed execution details for renewed review. On removal preserve foreign entries and local edits, and identify any manual cleanup in the result. Retrying an interrupted apply must not register the same binding twice.
- Use the existing bundle lifecycle and hook services. No additional runtime dependency or custom translator is proposed.

Preserve the handler's native payload, ordering, conditions, inputs, outputs, blocking behavior and timeouts. Review any plugin-relative script and its dependencies at the selected revision. If the bundle manager can safely own those assets and the target can resolve them after update and removal, include them in the receipt. Otherwise offer the native installation or report the binding as unsupported. Never flatten a callback, prompt, HTTP handler or agent hook into a shell command. Report possible duplication with an installed native plugin. New adapters extend this same discovery and ownership contract.

### Acceptance cases for implementation

Use a fixture for each kind and event a source adapter claims to import, and a negative fixture for each unsupported combination. Include an unknown kind with an extra field, a relative script, multiple ordered handlers, a managed command and a native code binding. Use harmless local endpoints and invocation records. Compare the behavior before and after unpack, not just serialized manifests.

| Case | Expected observation |
|---|---|
| Default selection, preview, or cancelled review | Skill-only selection produces the existing managed resources. Preview and cancellation change no resources. None fires the hook. |
| Explicit binding, supported target | After apply, normal sync and native consent, a fresh session fires the fixture exactly once. A second apply or sync does not add a second binding. Other targets are unchanged. |
| Unknown kind, unsupported target or unresolved dependency | Discovery accounts for the complete input and explains each omission. Explicit selection fails before any write. Native retention is reported separately. |
| Managed script or native handler with dependencies | After a cache move, update and removal, ownership and execution context remain correct; no asset escapes the managed root. |
| Adapter coverage | Every declared kind and event is represented in the matrix; every claimed import has a behavioral test, including ordering, returned decisions and trust. |
| Source changes since preview, or a foreign entry owns the name | Apply refuses the stale or conflicting selection. Existing skills, hooks and receipts stay intact. |
| Update changes event, matcher or command | Check shows the change. The previously accepted behavior remains active until the new selection is reviewed. |
| Local edit, removal or interruption during apply | Removing an unchanged owned binding removes only that binding. Preserve local edits and unrelated hooks. A retry reconciles the receipt and binding without duplication. |
| Global and project configurations exist | The selected scope's trust still applies. No entry, approval or invocation leaks to the other scope. |

The [bundle tests](../internal/bundle/bundle_test.go) cover analogous selection, stale-review and local-edit scenarios for existing resources. They establish the baseline, not that any hook acceptance case already passes.

## Alternatives Considered

Native installation is the fallback where the plugin works unchanged. A separately managed hook works today but loses the bundle's ownership and updates. Best-effort translation that silently drops fields would change behavior.

## Scope

- [x] Large (discovery, bundle selection and receipts, hook management, CLI/dashboard preview, documentation and tests).

Out of scope: reverse packing, auto-enabling hooks and inventing equivalent events on incompatible clients. A first implementation may add adapters incrementally, but its published matrix must not claim universal execution until the corresponding cases pass.

## Open Questions

1. Is a reviewed, target-specific hook binding an acceptable resource for the bundle manager to own?
2. Which kinds and events can each existing target adapter preserve exactly, including project trust, and which require the native plugin?
3. Should an edited binding be detached on removal or remain a reported conflict? This choice should follow the hook manager's existing ownership contract.
