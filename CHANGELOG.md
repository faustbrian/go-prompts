# Changelog

All notable changes follow Keep a Changelog and Semantic Versioning.

## Unreleased

### Changed

- Run CI with this repository's own `scripts/check.sh` and standard tools
  pinned in `tools/go.mod`: `go vet`, race-enabled tests, glippy, govulncheck,
  gosec, gitleaks and apidiff. The repository no longer depends on
  go-library-tools; `.golib.yaml`, `modules.json`, `packages.json`, the
  Makefile, the cspell setup and the `.verification` evidence are removed.

## 1.1.4 - 2026-10-22

### Changed

- Publish the current source and documentation with a fresh immutable tag.
- Build with Go 1.27.3 to address GO-2026-6809 in `crypto/x509`.
  Consumers should use Go 1.27.3 or newer.

## [Unreleased]

### Changed

- List every key and event kind explicitly in the editor switches, and give
  the default theme an explicit entry for every role, for the Golib lint
  floor. Key handling and theme output are unchanged.

- Clarify prompt, terminal, secret, copying and callback-lifetime contracts
  without changing execution behavior.

## [1.1.3] - 2026-10-07

### Fixed

- Build frozen release source archives from the repository root or a selected
  module subtree, keeping all extracted files beneath the versioned directory.

### Changed

- Adopt x/sys v0.48.0 and x/term v0.46.0 for caller-owned Linux and
  macOS terminal integration, retaining the supported prompt and terminal
  contracts. Refresh the isolated comparison and documentation dependencies.
- Use the current immutable shared CI workflow for module assurance and
  release rehearsal.

## [1.1.2] - 2026-10-01

### Security

- Replace Unicode control and bidirectional control characters in formatted
  prompt operation and identity fields, fulfilling the documented safe-error
  contract. Error classification and wrapped causes remain unchanged.

## [1.1.0] - 2026-09-09

### Added

- Add the target-oriented `adapters/terminal` package as the implementation
  owner for explicit real-terminal integration.

### Changed

- Deprecate the original `terminal` import path in favor of
  `adapters/terminal` while retaining its v1 API and behavior as a compatibility
  facade.
- Adopt the checksum-verified `go-library-tools` v1.4.0 schema-v2 cohesion
  contract, local `make cohesion` gate, and immutable W14-enforcement workflow
  while retaining package-owned mutation, API, fuzz, benchmark, terminal
  concurrency, and reproducibility policy.
- Stagger allocation-budget iteration deadlines so race instrumentation cannot
  expire later iterations before they begin while hangs remain bounded.
- Keep deterministic interactive event-source waits bounded without making
  test outcomes depend on millisecond-scale scheduler timing.
- Reconcile the comparison harness with the checksum published by the Go
  checksum database for the immutable v1.0.0 commit.
- Keep API, fuzz-budget, and benchmark evidence under the repository's
  verification tree so the reserved specification path cannot imply external
  specification ownership.

### Documentation

- Add the consumer documentation index and package map, correct stable release
  and tag guidance, and publish actionable support and security routes.
- Correct the Apache-2.0 badge, published v1 status, canonical installation,
  release guidance, and internal comparison-benchmark navigation.
- Remove the archived monorepo documentation link; package guidance remains in
  the repository-owned documentation.
- Publish the module's family, capabilities, ownership, lifecycle, supported
  environments, package selection, and versioned ecosystem navigation.

## [1.0.0] - 2026-08-26

### Changed

- Use the canonical Go formatter so formatting and lint gates enforce one
  compatible source layout.
- Align the comparison module with the current standalone root archive
  checksum used by repository-local and CI verification.
- Make CodeQL resolve the comparison module through that same root archive.

- Exclude intentional nested modules from root local-proxy archives so local,
  bootstrap, CI, and public module checksums describe the same source
  boundary.

- Track the pinned documentation-tool lockfile so clean CI checkouts install
  the exact validated cspell dependency.

- Reconcile standalone dependency checksums against deterministic current
  module archives so CI, local verification, and release consumers resolve
  identical content.

- Harden standalone documentation validation with deterministic spelling and
  link checks, package-specific documentation gates, and repository-local
  contributor guidance.

### Documentation

- Link the package README to the repository-wide Golib documentation portal.

### Changed

- Publish the module from its standalone `github.com/faustbrian/go-prompts` identity while preserving its documented API and behavior.
- Adopt Glippy as the sole formatter authority for module source, checks, and
  contributor workflows, replacing gofmt and goimports formatting passes.
- Accept repeated owned hyperlink wrappers in the hostile-input fuzz oracle so
  valid multiline links do not fail verification.
- Give each allocation-budget iteration its own bounded context so race
  instrumentation cannot expire later iterations while hangs remain bounded.
- Keep the PTY controller open through terminal-state verification so secret
  prompt restoration is portable across Linux and BSD terminal semantics.
- Delegate local mutation checks to the canonical exact-100 repository runner
  instead of maintaining package-local thresholds and exclusions.
- Keep task nesting traversal proportional to actual ancestry while retaining
  a deterministic bound for corrupted parent graphs.

### Added

- Explicit interaction modes, caller-supplied terminal capabilities, and
  deterministic headless refusal without hidden input reads.
- Immutable typed text definitions and stable safe error classifications.
- Typed multiline, confirmation, integer, exact decimal, duration, calendar
  date, wall-clock time, and non-mutating path definitions with explicit
  parsing through caller-supplied input.
- Ordered typed pre-validation, transformation, and post-validation pipelines
  with caller-owned dependencies, defensive copies, cancellation checks, and
  panic containment.
- Immutable semantic frames, composable themes, deterministic plain and ANSI
  rendering, grapheme-safe wrapping, capability-driven color, and terminal and
  bidi control neutralization.
- Stable-identity single, multiple, and searchable selection definitions with
  disabled options, descriptions, grouping, bounded option counts, explicit
  defaults, selection bounds, declaration-order results, and deterministic
  Unicode-normalized ranking.
- Pinned implementation-time dependency evaluation for interactive engines.
- Classified string and byte-oriented secret values with default-redacted
  formatting, serialization, structured logging, validation errors, defensive
  copies, and explicit best-effort byte destruction.
- Explicit cancellable semantic input events, bounded grapheme-aware line
  editing, retry and cancel handling, resize events, terminal lifecycle and
  echo restoration, and a deterministic parallel-safe virtual terminal.
- Keyboard-driven single, multiple, and searchable selection with disabled
  option skipping, textual focus and selection state, grouped labels, bounded
  pagination, stable resize behavior, and declaration-order results.
- Immutable ordered forms with typed defensive result access, conditional
  follow-up fields, caller-owned cross-field dependencies, panic containment,
  secret-aware error redaction, and byte-secret result cleanup.
- Caller-driven determinate progress and spinners, bounded concurrent status
  streams, semantic messages and notes, Unicode-width tables, and ordered
  key/value summaries without hidden timers, goroutines, or output queues.
- Bounded ordered task groups with explicit parent ownership, concurrent
  caller-driven state handles, and stable nested textual rendering without
  task scheduling or retry ownership.
- A parallel-safe virtual clock with caller-driven timers, coalescing tickers,
  deterministic advancement, and no real sleeps or background goroutines.
- Retained fuzz corpora and iteration budgets for terminal sanitization,
  deterministic rendering, search ordering, and interactive secret
  non-disclosure, plus allocation-reporting interaction benchmarks.
- Pinned strict lint, static analysis, vulnerability, NilAway advisory, and
  secret-scanning entry points with mutually compatible local configuration.
- SHA-pinned CI jobs for quality, tests, race, coverage, fuzzing, security,
  benchmark smoke, advisory NilAway, Linux and macOS, the minimum Go toolchain,
  and current stable Go.
- Executable dependency and runtime boundaries that forbid ambient OS access,
  upstream engine leakage, package initialization, production panics, and
  unowned goroutines in core production files.
- Executable examples, adoption and migration guidance, security and
  accessibility limitations, compatibility and release documentation, and a
  documentation completeness gate.
- Caller-driven dynamic option sessions with cancellable providers,
  deterministic clock-based debounce, bounded results, panic containment,
  defensive snapshots, and generation-safe stale-result rejection.
- Exact exported-API compatibility evidence, reviewed mutation thresholds,
  dependency license and deterministic SBOM checks, and reproducible source
  archive verification with a composite release gate.
- SHA-pinned CodeQL and dependency-review workflows, deterministic release
  archives, SBOMs, and checksums, plus operator-published signature and
  provenance assets for verified releases.
- Immutable execution-local key maps that rebind non-text editing, navigation,
  submission, cancellation, and end-of-input meanings while disabling prior
  shortcuts for the rebound action.
- Explicit-clock progress rates and bounded estimated remaining durations with
  safe omission for unknown totals, zero elapsed time, regression, and
  duration overflow.
- A bounded incremental terminal byte decoder for UTF-8, common navigation
  keys, control keys, partial sequences, and bracketed paste with safe reset on
  malformed, unsupported, truncated, or oversized input.
- An optional caller-constructed raw terminal adapter with explicit files,
  bounded deadline-based context polling, capability detection, echo control,
  restoration, Unix PTY tests, and Linux and macOS support.
- A dependency-isolated comparison module that drives current Huh, Survey,
  PromptUI, and direct Bubble Tea/Bubbles through equivalent pseudo-terminal
  text input and records minimum-import binary size.
- Opt-in byte-native bracketed paste and grapheme editing for `SecretBytes`,
  with redacting event payloads and cleanup of decoder, editor, and temporary
  buffers across completion and failure paths.
- Execution-local form Tab and Shift-Tab navigation with retained text,
  selection, search, and byte-secret drafts, inactive-field skipping, and
  conditional downstream result invalidation.
- Keyboard-native multiline editing with a distinct Ctrl-J newline event while
  Enter remains explicit submission.
- Complete runtime terminal capability-change events with deterministic
  ASCII-only rendering fallback and prompt termination on terminal loss.
- Safe semantic HTTP, HTTPS, and mailto hyperlinks with capability-gated OSC 8
  rendering and deterministic textual fallback.
- Benchmarks and allocation regression gates for maximum-bound editing,
  interactive search pagination, forms, render profiles, progress coalescing,
  and cancellation cleanup.
- Context-aware progress, spinner, and status mutation variants that reject
  canceled and expired operations without changing retained presentation state.
- Reference-model fuzzing for selection pagination, conditional form
  navigation, dynamic option generations, and progress lifecycle transitions.
- Independent editor and selection-state model fuzzing plus secret-entry
  non-disclosure checks across cancellation, EOF, detachment, and bad resize.
- A requirement-mapped hardening report with explicit release blockers and
  retained raw comparison and binary-size measurements.
- Dedicated CI mutation testing and repeated race-enabled progress, provider,
  status-stream, and task-group concurrency checks with matching local targets.
- A build-checked manual accessibility review application covering VoiceOver
  announcement, keyboard, secret, validation, selection, resize, cancellation,
  progress, and restoration scenarios.
- Recorded manual VoiceOver passes for iTerm2 and Apple Terminal with exact
  environment details and subjective claim boundaries.

### Fixed

- Reject estimated progress durations at the integer-conversion overflow
  boundary instead of retaining a wrapped negative duration.
- Make terminal decoding, byte-secret editing, selection navigation, Unicode
  sanitization, search ranking, and exact-limit behavior distinguishable under
  the repository's complete mutation operator set.
- Raw-mode public prompts now keep kernel echo disabled while input is owned by
  the semantic renderer, preventing carriage returns from appearing as `^M`
  and avoiding duplicate terminal-managed input.
- Multi-select bound failures now reach caller post-validation before the
  built-in count check, allowing localized corrective messages. The manual
  accessibility review also permits repeated multi-select correction.
- Real Linux and macOS terminal input now uses bounded, context-aware polling
  when Go file deadlines are unavailable, and standalone Escape keys resolve
  without waiting for end-of-input.
- Raw terminal acquisition now preserves output line processing, preventing
  successive prompt lines from drifting across the screen. The accessibility
  review also permits repeated correction after an empty submission.
- Corrected the release evidence count to match the supported manual
  assistive-technology review environments.
- Made module-boundary checks accept both LF and CRLF Git checkouts so the
  architecture contract is independent of checkout line endings.
- Terminal acquisition now rejects nil contexts before terminal mutation and
  preserves cancellation as a cancellation error if the context ends during
  acquisition.
- Closed terminal input and detached event-source failures now retain the
  stable terminal-detachment error class instead of becoming generic reader or
  adapter failures.
- Rendered caller-localized accessibility labels, descriptions, and textual
  hints in both value and selection prompt frames instead of retaining them
  only in descriptors.
- Replaced virtual-terminal event queue overflow panic with a stable typed
  definition error and made closed-input queueing return end-of-input.
- Made the mutation gate preserve Gremlins failures, reject timeout results,
  and require complete coverage of the portable executable package surface.
- Removed the independently cataloged benchmark harness from the public API
  baseline so compatibility checks cover only packages shipped by this module.

### Changed

- Retained Huh as comparative evidence rather than the core executor after
  source inspection found ambient environment reads and package-global state.

### Removed

- Removed Windows terminal support, Windows-specific adapter code, Windows CI,
  and the Narrator review requirement. Supported platforms are Linux and
  macOS.

[Unreleased]: https://github.com/faustbrian/go-prompts/compare/v1.1.3...HEAD
[1.1.3]: https://github.com/faustbrian/go-prompts/compare/v1.1.2...v1.1.3
[1.1.2]: https://github.com/faustbrian/go-prompts/compare/v1.1.1...v1.1.2
[1.1.0]: https://github.com/faustbrian/go-prompts/compare/v1.0.0...v1.1.0
[1.0.0]: https://github.com/faustbrian/go-prompts/releases/tag/v1.0.0
