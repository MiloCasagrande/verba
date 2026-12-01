# Contributing to Verba

Thanks for your interest in Verba. This guide covers how to set up the repository, run the checks, and submit changes.

By participating you agree to follow the [Code of Conduct](CODE_OF_CONDUCT.md).

## Before You Start

- For anything beyond a small fix, open an issue first so the approach can be agreed before you write code.
- Read [AGENTS.md](AGENTS.md) for the architectural invariants (zero-parser runtimes, `sMO` binary layout, 8-byte alignment). Changes that break them will not be accepted.
- Read the relevant [ADRs](docs/decisions/) before changing binary formats, PO envelopes, or extraction rules.

## Development Setup

Requirements:

- Go 1.27+
- Node.js 22.12+ and npm
- Python 3.10+
- Rust (stable)
- A C99 compiler (`clang`) and `make`

Install the repository tooling. This also installs the Git hooks through [husky](https://typicode.github.io/husky/):

```bash
npm ci
```

The hooks run `npm run lint:md` before each commit and check the commit message with [commitlint](https://commitlint.js.org/).

## Running the Checks

```bash
npm run lint:md                                     # Markdown lint
npm run format:md                                   # Markdown format (Prettier)
go test -race ./...                                 # Go CLI, compiler, and Go runtime
make -C runtime/core test                           # C99 core runtime
npm ci --prefix runtime/js && npm test --prefix runtime/js   # JS/TS runtime
python3 -m unittest discover -s runtime/python/tests         # Python runtime
cargo test --manifest-path runtime/rust/Cargo.toml           # Rust runtime
python3 tests/verify_isomorphism.py                 # Cross-runtime isomorphism
```

To run the CI suite on Linux, as GitHub Actions does, start Docker and run:

```bash
scripts/test_linux.sh
```

Pass a command to run only that, for example `scripts/test_linux.sh make -C runtime/core test`. Run it for changes to the C runtime: GCC on Linux reports errors that Clang on macOS does not.

See the [Verification and Testing Guide](docs/guides/verification_and_testing.md) for benchmarks and alignment checks.

## Commit Messages

Commits follow [Conventional Commits](https://www.conventionalcommits.org/), enforced by commitlint:

```text
<type>(<optional scope>): <subject>

<body: what changed and why>
```

- Types: `feat`, `fix`, `docs`, `test`, `refactor`, `perf`, `build`, `ci`, `chore`, `style`, `revert`.
- Common scopes: `cli`, `compiler`, `extractor`, `po`, `checker`, `config`, `runtime/go`, `runtime/js`, `runtime/python`, `runtime/rust`, `runtime/core`, `docs`.
- Use the imperative mood ("Add", not "Added") and keep the subject short.
- Keep history linear: rebase on `main` instead of merging it into your branch.

## AI-Assisted Contributions

You are free to use AI tools. Whoever or whatever wrote the code, you are its author and you are responsible for it.

By submitting a contribution, you confirm that:

- **You own it.** Commits are authored by you alone. Do not add `Co-Authored-By` lines, for AI tools or anyone else, or "generated with" notices to commits or pull requests. commitlint rejects `Co-Authored-By` lines.
- **You have reviewed and understood it.** You can explain every change and answer review questions about it.
- **You have tested it.** It builds, passes the checks above, and does what you say it does.
- **You have the right to submit it.** It can be released under the license of the files it changes, and it contains no code copied from sources with incompatible terms.
- **You will stand behind it.** Fixing the problems found in review is your job, including in code a tool generated.

Pull requests whose author cannot explain or has not verified them may be closed.

## Pull Requests

1. Fork the repository and create a branch from `main`.
2. Add tests for any behavior change. For bug fixes, add a test that fails without the fix.
3. Run the checks above and make sure they pass.
4. Open a pull request and fill in the template.

## Licensing

Verba uses two licenses:

- `runtime/` and `examples/` are licensed under the [Mozilla Public License 2.0](runtime/LICENSE).
- Everything else, including the `verba` CLI, compiler, and extractor, is licensed under the [GNU GPL v3.0 or later](LICENSE), with an [output exception](LICENSE-EXCEPTION) for compiled catalogs and generated files.
- `internal/cldr/data/` holds unmodified Unicode CLDR data under the [Unicode License v3](internal/cldr/data/LICENSE). Keep its license files when updating it.

Every source file starts with SPDX headers. Add them to new files, using the license of the directory the file lives in:

```go
// SPDX-FileCopyrightText: 2026 Your Name
// SPDX-License-Identifier: MPL-2.0
```

By submitting a contribution, you agree that it is licensed under the same license as the files it changes.
