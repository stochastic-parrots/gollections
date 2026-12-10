# Data structure package README format

Each public data structure package has a README written in English. Use the
sections below in order; adapt their content to the package without inventing
implementations or operations. Keep the repository README an overview and link
to each package README.

## Structure

1. **Package name and introduction**: briefly explain the structure and the
   problem it solves.
2. **When to choose it**: describe suitable workloads and meaningful
   alternatives in this repository.
3. **Implementations**: identify each implementation and its tradeoffs. Use a
   comparison table when useful; a single implementation does not require one.
4. **Usage**: give copyable Go snippets with imports, construction, and common
   operations. Cover the main constructor choices where they differ. Prefer
   snippets based on executable examples and link to additional examples.
5. **Behavior and contracts**: explain relevant ownership, ordering, zero-value,
   iteration, concurrency, and JSON contracts. Omit concepts that do not apply.
6. **Performance**: summarize the most useful operation complexity bounds,
   distinguishing amortized costs and defining the variables used. Verify
   bounds against the implementation and keep exhaustive API tables in Go doc.
7. **Benchmarks**: include measured results and the exact commands to reproduce
   them, following the rules below.
8. **References**: link to Go API documentation, executable examples, and the
   repository overview. Use relative links for repository files.

## Benchmark results

Select representative existing benchmarks for the package and explain the
workload, input size, operations, and any meaningful differences between
implementations. Compare implementations only when the workload and semantics
match. Report measured time and allocations when available, with units. Identify
harness costs or limitations that affect interpretation.

Record the exact command, benchmark flags, Go version, OS/architecture, CPU,
run date, and revision tested. Use repeated runs and summarize how results were
aggregated; include allocation measurements. Explain that results describe the
specified environment and workload, not a universal performance guarantee. Do
not invent or extrapolate measurements, compare different machines as if they
were equivalent, or label complexity as a measured result.

Use local benchmarks under `internal/<package>` for operation-level results and
`internal/benchmarks/suites` for existing cross-implementation workloads. Use
`-run '^$'` when running benchmark-only commands. If a meaningful benchmark is
missing, add one following project benchmark standards before publishing results;
if measurement cannot be performed, state that results are unavailable, explain
why, and include the command or follow-up needed. Do not present stale results
as measurements of the current revision.

## Writing and maintenance

Before writing or changing a package README, inspect its public API, package Go
docs, executable examples, implementation, and relevant benchmarks. Verify
names, snippets, links, complexity bounds, and ownership or ordering claims. Run
or test the Go snippets, and run the benchmark commands when recording results.

When changing a data structure, inspect its package README and update affected
usage, contracts, implementation choices, and complexity guidance in the same
change. Assess whether the change can affect a documented benchmark's workload,
implementation, or interpretation. If it can, rerun the affected benchmarks and
update their results and metadata in the same change. If it cannot, explain why
rerunning is unnecessary in the change's verification notes. If a required run
is blocked, mark the affected result as stale or unavailable, explain the reason
and follow-up, and never silently retain it as a current measurement.

Review benchmark sections when benchmark code, Go/toolchain requirements, or
measurement methodology changes as well. Preserve enough context to distinguish
an implementation change from a different environment or harness. Avoid
unrelated README churn and do not weaken existing behavior documentation.
