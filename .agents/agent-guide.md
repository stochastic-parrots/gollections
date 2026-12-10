# Agent Guide

Use this file to orient quickly, then rely on
[project-standards.md](project-standards.md) for the full rules.

## Repository Snapshot

- `gollections` is a Go 1.27 generic collections' library.
- Root package interfaces are read-only contracts: `Collection[T]` and
  `Map[K, V]`.
- Public mutable APIs live in focused packages such as `list`, `sortedlist`,
  `deque`, `set`, `heap`, and `prioritymap`.
- Concrete implementations live under `internal/...`; public packages expose
  interfaces, type aliases, constructors, examples, and docs.
- The codebase favors direct data-structure code over broad helper layers.

## Before Editing

1. Read the relevant sections of [project-standards.md](project-standards.md).
2. Inspect the closest existing package or implementation pattern.
3. Check `git status --short` and preserve unrelated user changes.
4. Decide whether the change affects public API, docs, tests, benchmarks, or
   README guidance.

## Task Routing

- Public API or new package: read `Project Shape`, `Package Layout`,
  `API Design`, `Naming`, and `Documentation`.
- Internal implementation: read `Implementation Style`, `Code Style`, and the
  related public API section.
- Tests: read `Tests`, then mirror the implementation method order where
  practical.
- Benchmarks: read `Benchmarks`; use local `*_bench_test.go` files beside
  internal implementations for operation-level measurements. Use
  `internal/benchmarks` only for optional cross-implementation suites:
  structure contracts, implementation lists, adapters, and optional pure Go
  `stdlib_*.go` baselines go in `datastructs`; benchmark input helpers go in
  `models`; algorithms that exercise `datastructs` contracts go in
  `algorithms`; benchmark entrypoints and timer control go in `suites`. Model
  suites after the existing `heap` and `prioritymap` suites. Adapters normalize
  APIs only; they must not invent behavior.
- Data structure README or implementation change: follow
  [readme-format.md](readme-format.md) to write and maintain package guidance,
  examples, and benchmark results.
- Docs or examples: read `Documentation`; every constructor needs a table
  containing only interface methods and their Big O costs. Document the
  constructor's own cost only on the final `Complexity:` line before its
  declaration. Omit table commentary such as `full iteration` or display-limit
  explanations, and do not use `Expected` as a complexity label. Exported
  identifier comments must start with the identifier. AI-written comments
  should explain contracts, tradeoffs, invariants, mutation, errors, or
  complexity, and should not merely restate obvious code.
- Commits or tags: read `Commits And Tags`.

## Default Engineering Rules

- Preserve existing public API names unless the user asks for a breaking
  change. Collections use direct package-level constructors, and each
  constructor comment states its total time complexity.
- Keep empty reads and removals safe: return zero values plus `false` or a
  package-owned error.
- Keep root interfaces observation-only; mutations belong in structure-specific
  packages.
- Keep formatting and JSON as optional concrete capabilities, outside structural
  interfaces. Readonly wrappers use fmt.Sprint and json.Marshal on the wrapped
  collection, following the standard packages' behavior.
- Alias public concrete types to implementation structs and return pointers to
  those aliases from direct package-level constructors.
- Document whether each concrete alias has a usable zero value, and add a public
  contract test for every zero value the package supports.
- Clear removed slots, nodes, and freelist entries so references do not leak.
- Use `gofmt` on changed Go files.
- Do not use explicit import aliases.
- Omit generic type arguments when Go can infer them; keep explicit type
  arguments only when inference has no value argument or prior type argument to
  use.
- Prefer focused tests with `assert`; use `require` only when later assertions
  depend on the current one.
- Do not add forwarding methods that only call another method or function
  without introducing behavior or an intentional API boundary.
- Add a focused, direct test for every new method; indirect coverage does not
  replace `Test<Type>_<Method>`.
- For benchmark suites, use a `get<Family>Suite(...)` helper and check that the
  benchmark abstraction itself does not introduce hot-loop allocations.
- When interpreting benchmark output, separate implementation behavior from
  benchmark-harness artifacts. State whether a gap is a release blocker, an
  expected tradeoff, or optional cleanup, and update public docs when the
  benchmark clarifies how callers should choose between implementations.
- Respect an explicit user choice about benchmark contracts. If the chosen
  contract introduces a known measurement artifact, document it in the response
  instead of reworking the harness in a different direction.
- Mutations that accept one or many values use one variadic method with a
  singular name. Empty input is a no-op; set mutations return counts.

## Verification

- Run targeted package tests while iterating.
- Run `go test ./...` before finishing changes that affect shared behavior.
- For coverage-sensitive internal changes, run the affected package with
  `-coverprofile` and inspect `go tool cover -func`.
- Use `make lint` when changing public APIs, docs, or broad implementation
  behavior. It includes `golangci-lint` plus `gopls` hint diagnostics such as
  unnecessary generic type arguments.

## When To Ask

Ask the user before making an irreversible public API change, changing
documented semantics, removing behavior, or choosing between two incompatible
design directions. Otherwise, make the smallest conservative change that matches
the existing codebase.
