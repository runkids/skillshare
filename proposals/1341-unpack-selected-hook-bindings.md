# Feature Proposal: Unpack selected target-specific hook bindings

Related issue: [#1341](https://github.com/runkids/skillshare/issues/1341). The issue starts with a Claude command hook. This proposal covers every Skillshare target and uses OpenCode, Codex and Claude Code to test one complete cross-client workflow.

## Problem

An Agent Plugin can contain skills and a native hook that makes them work together. For example, a task-record skill can ship a session-start hook that resumes unfinished work. Installing the native plugin keeps this behavior on a compatible target. Unpacking its skill leaves a usable `SKILL.md` but loses automatic resume.

This is the documented boundary of [plugin unpack](../skills/skillshare/references/plugins.md). Discovery already reports root `hooks/` directories and vendor extensions as skipped in [`internal/bundle/spec.go`](../internal/bundle/spec.go). The AWS fixture in [`bundle_test.go`](../internal/bundle/bundle_test.go) includes a Claude extension that points at a hook manifest. This proposal extends the selection available to unpack. It does not assume that native hook formats are interchangeable.

## Proposed Solution

Cover every hook kind and event declared by a supported plugin format, including native executable, declarative and code-based bindings. Discovery must account for **every** binding, including unknown future kinds. Display a capability matrix by source format, handler kind, event and target. Distinguish exact managed import, retention through a native plugin installation, and unsupported bindings with the precise missing capability. Do not equate discovery or native retention with successful unpack. A target without the event or trust model cannot run that binding faithfully.

The task-journal events below are a release test, not an event allowlist. For each target, offer every binding its native adapter can preserve, even when another target has no counterpart. A code plugin can register callbacks at runtime: preview the package as one binding, with its entry point and reviewed files, without executing it or claiming to enumerate callbacks that the manifest does not declare.

- CLI and dashboard previews show the source revision, target, handler kind, event, matcher, execution settings and required assets. Redact credential values. Keep default selection empty. Discovery, preview and unpack never run the hook.
- Apply only the reviewed revision and selection. Reuse managed hook entries and native client trust. Do not change trust or enable execution as a side effect of unpack. A target that cannot preserve those conditions remains unsupported.
- Record bundle ownership independently of a user's hook of the same name. Preflight all selections before modifying resources. On update show changed execution details for renewed review. On removal preserve foreign entries and local edits, and identify any manual cleanup in the result. Retrying an interrupted apply must not register the same binding twice.
- Use the existing bundle lifecycle and hook services. No additional runtime dependency or custom translator is proposed.

Preserve the handler's native payload, ordering, conditions, inputs, outputs, blocking behavior and timeouts. Never flatten a callback, prompt, HTTP handler or agent hook into a shell command. If the same binding is already active through a native plugin, identify the conflict and refuse the duplicate before writing. Native installation remains a separate option for unsupported bindings.

### Which targets must work?

Build the coverage matrix from the union of the [built-in target catalog](../internal/config/targets.yaml), the [hook destinations](../internal/hooks/model.go) and the [plugin target definitions](../internal/plugin/targets.go). For example, Git is a hook destination and Herdr app is a plugin destination. Neither would appear in a skills-only inventory. Include configured custom targets and [account destinations](../internal/hooks/accounts.go) in preview. Resolve aliases for the operation and scope: Antigravity and its CLI share a hook destination, but have distinct plugin capabilities. Separate account homes remain separately selectable.

| What the target can do | Required result |
|---|---|
| Accept the binding through a documented native hook or extension interface | Offer managed unpack for every faithfully representable, author-supplied binding. If Skillshare lacks the adapter, record an implementation gap and add it before claiming coverage. If a bundle omits this target's binding, report it as "not supplied". |
| Preserve the behavior only with the whole plugin installed | Identify the compatible native installation and its prerequisites. Report it as a separate option only where verified for that plugin, version and scope. |
| Receive skills but provide no applicable execution interface | Keep skill-only unpack available. Explain why the binding cannot run. A shared skills directory such as `universal` or a custom folder alone does not identify a hook runtime. |
| Capability not yet verified | Report the target as unverified, with the missing evidence. Neither discovery-only support nor an untested client counts as a working import. |

Use the target's own lifecycle to prove execution. For example, a Gemini command hook must retain its timeout units, a Pi extension must load through Pi, and a Git binding must fire once on the selected Git event in a disposable repository. Git does not need a session-resume event. Verify startup behavior explicitly for code targets without a project trust prompt, such as OMP. Preview must disclose when the next client startup can run selected code.

### Example: one task-journal bundle, three native bindings

An author can ship one skill, its scripts and a separately selectable native binding for each target in one Agent Plugin. For example, `task-journal` needs two command-event maps and an OpenCode server plugin package. The author supplies the three bindings. The importer does not infer a Codex event from a Claude event or generate OpenCode callbacks. The existing [hook entry and binding types](../internal/hooks/model.go) distinguish native event maps with script files from an OpenCode v2 package.

Execution must not depend on the author's checkout or the unpack cache. Preview identifies each entry point, bundled helper and required external runtime. Apply copies reviewed assets from the pinned revision into managed storage and records ownership and content hashes. A missing helper, a path outside the bundle or an unmet runtime requirement rejects the selected binding before any write. Unpack neither downloads dependencies nor loads the OpenCode package to inspect it. Changed code requires renewed review even when the command or package name is unchanged.

| Required target | Native binding supplied by the author | Evidence required for `task-journal` |
|---|---|---|
| OpenCode v2 | A server plugin package with its manifest, entry point and local imports. | The first prompt in a reopened session receives its bound record. The compaction callback supplies the record to the compaction context. The first subsequent prompt receives the record once, and later ordinary prompts do not repeat it. |
| Codex | Native `SessionStart` and `PreCompact` command handlers and their scripts. | An untrusted binding does not run. After native trust, resuming a bound session restores its record. Compaction runs the pre-compaction handler and the subsequent `SessionStart` with source `compact` restores the same record. |
| Claude Code | Native `SessionStart` and `PreCompact` command handlers and their scripts. | In a trusted interactive workspace, resume and compaction preserve the bound record. An untrusted interactive workspace follows Claude Code's native trust rules. |

These three end-to-end cases are mandatory in addition to the target-wide checks. Listing a binding, skipping it or retaining the whole native plugin does not satisfy a row. Other skills use the same selection and asset rules without depending on `task-journal` or a particular event.

### Acceptance cases for implementation

Use a fixture for each kind and event a source adapter claims to import, and a negative fixture for each unsupported combination. Include an unknown kind with an extra field, a relative script, multiple ordered handlers, a managed command and a native code binding. Use harmless local endpoints and invocation records. Compare the behavior before and after unpack, not just serialized manifests.

For the task-journal scenario, use the same self-contained bundle in isolated OpenCode, Codex and Claude Code homes. Seed two distinct records and bind one to a session. Verify the record's contents reach that session after resume and compaction, and a fresh unbound session receives the list without inheriting the binding. Exercise each target alone and all three together after removing access to the source checkout and unpack cache. Record the client versions used. A generated hook file or invocation counter alone cannot prove restoration.

| Case | Expected observation |
|---|---|
| Default selection, preview, or cancelled review | Skill-only selection produces the existing managed resources. Preview and cancellation change no resources. None fires the hook. |
| Explicit binding, supported target | After apply, sync and any native trust step, each intended delivery occurs once. A second apply or sync does not add a second binding. Unselected targets are unchanged. An already active native copy blocks duplicate registration. |
| Unknown kind, unsupported target or unresolved dependency | Discovery accounts for the complete input and explains each omission. Explicit selection fails before any write. Native retention is reported separately. |
| Managed script or native handler with dependencies | After a cache move, update and removal, ownership and execution context remain correct; no asset escapes the managed root. |
| Adapter coverage | Every declared kind and event is represented in the matrix; every claimed import has a behavioral test, including ordering, returned decisions and trust. |
| Target inventory changes | Compare the matrix against all three catalogs in CI. A new target without a classification fails the check. For each importable destination, an authored fixture must run through unpack, sync, native execution, update and removal. For a target without a usable hook, explicit selection reports why and writes nothing. |
| Aliases, accounts and custom paths | Selecting two names for one native destination must not register the same binding twice. Selecting one account must not write to or grant trust in another. A path-only custom target must not acquire hook support from a neighboring client. |
| Source changes since preview, or a foreign entry owns the name | Apply refuses the stale or conflicting selection. Existing skills, hooks and receipts stay intact. |
| Update changes event, matcher, command, helper or package contents | Check shows the change. The previously accepted revision remains active until the new selection is reviewed. After approval, handlers and assets switch together. Removal leaves no runnable owned binding and preserves task records. |
| Local edit, removal or interruption during apply | Removing an unchanged owned binding removes only that binding. Preserve local edits and unrelated hooks. A retry reconciles the receipt and binding without duplication. |
| Global and project configurations exist | Only the selected configuration is written. A project-only binding does not run in a sibling project. A global binding follows the client's normal scope rules. Unpack grants no trust in either scope. |

The [bundle tests](../internal/bundle/bundle_test.go) cover analogous selection, stale-review and local-edit scenarios for existing resources. They establish the baseline, not that any hook acceptance case already passes.

## Alternatives Considered

Native installation is the fallback where the plugin works unchanged. A separately managed hook works today but loses the bundle's ownership and updates. Best-effort translation that silently drops fields would change behavior.

## Scope

- [x] Large (discovery, bundle selection and receipts, hook management, CLI/dashboard preview, documentation and tests).

Out of scope: reverse packing, auto-enabling hooks and inventing equivalent events on incompatible clients. Adapters may land incrementally. All-target coverage is complete only when every cataloged destination has a verified classification, each viable managed import passes its native behavioral tests and all three task-journal cases pass. Until then, publish the remaining gaps by target.

## Open Questions

1. Is a reviewed, target-specific hook binding an acceptable resource for the bundle manager to own?
2. Which kinds and events can each existing target adapter preserve exactly, including project trust, and which require the native plugin?
3. Should an edited binding be detached on removal or remain a reported conflict? This choice should follow the hook manager's existing ownership contract.
4. Which manifest declarations should authors use for each target's native binding and shared assets? The implementation should ship a complete, unpackable three-target example alongside the supported-format matrix.
