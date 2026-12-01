# Security Policy

## Supported Versions

Verba is pre-1.0. Only the latest release on `main` receives security fixes.

## Reporting a Vulnerability

Please do not open a public issue for security problems.

Report vulnerabilities privately through GitHub: open the repository's **Security** tab and choose **Report a vulnerability**. Include:

- the affected component (CLI, compiler, or a specific runtime),
- the version or commit,
- steps or a minimal `.po` / `.smo` file that reproduces the problem,
- the impact you expect.

You should receive an acknowledgement within 7 days. Once the issue is confirmed, a fix and an advisory will be published, and you will be credited unless you prefer otherwise.

## Scope

Of particular interest are issues in the runtime readers that parse untrusted `.smo` binaries, such as out-of-bounds reads, unaligned access, or crashes on malformed headers and offsets.
