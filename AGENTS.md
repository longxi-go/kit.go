# AGENTS.md

## Project Scope

- `kit.go` contains reusable Go utilities that do not belong in shared contracts or a specific framework implementation.
- Add a utility when it has a clear reusable contract. Keep packages focused by responsibility and avoid `common`, `misc`, or catch-all helper packages.
- Keep packages independent of Gosr, IoC, Nemo and Longxi. Prefer the standard library and avoid dependencies unless they provide a clear maintenance benefit.

## Package Layout

- Public packages belong under `pkg/<capability>`. Private implementation belongs under `internal/<responsibility>`.
- Keep root Go code limited to module-level documentation or a small facade.
- Each Go package must include `doc.go` and an `example_test.go` with an executable example.
- Split files by responsibility when doing so makes the package easier to read. Do not create extra packages or abstractions for trivial operations.
- Use Go naming, zero-value behavior, explicit errors and `context.Context` where the operation needs cancellation.

## Code and Documentation

- Write source comments in English. Document exported APIs, ownership, concurrency guarantees and failure behavior.
- Comments should explain design constraints and observable semantics. Keep them close to the relevant declaration.
- Maintain English and Simplified Chinese README files. Keep terminology and technical claims consistent across both.
- Keep examples and tests representative of normal use. Test failure behavior, boundary inputs, defensive copies and concurrency guarantees where applicable.
- Prefer named callback types in public signatures. Avoid inline callback types when a named type improves the contract.
- Keep control flow explicit. Split compound conditions when named predicates or guard clauses make the rule easier to follow.

## Constants and Discriminators

- Define closed sets of tokens, modes and other discriminators with named types
  and constants. Reuse the same definitions in validation, parsing and rendering.
- Name syntax markers, protocol values, meaningful numeric limits and diagnostic
  formats near the top of their owning file. Centralize shared values with the
  code that owns their semantics. Reuse standard-library constants where available.
- Keep ordinary zero values, empty strings and loop increments literal. Keep
  independent inputs and expected outputs literal when tests verify exact syntax
  or behavior.
- Review new and modified function bodies for embedded strings, character tokens
  and magic numbers before delivery. Check that shared rules have one owner.

## Formatting and Quality

- `github.com/longxi-go/golayout` is the shared formatting implementation. Pin it in `tools/go.mod` and use the repository wrappers from `scripts/`.
- Do not copy formatter implementation code into this repository.
- `make check` is the required local quality gate. It checks license headers, formatting, module tidiness, vet, tests, race behavior and golangci-lint.
- Keep Go source headers consistent with `codequality/HEADER`.
- Do not add generated or ignored workspace files to commits.
