# Security Policy

## Supported versions

Gosaz is pre-1.0. Security fixes target the current minor release line (`0.5.x`). See the [support status](https://gosaz-dev.github.io/gosaz/docs/status) for the full compatibility and stability policy.

| Version | Supported |
| --- | --- |
| `0.5.x` (current) | Yes |
| `< 0.5` | No |
| `1.0.0`, `1.0.1` (retracted in `go.mod`) | No |

## Reporting a vulnerability

Do not open a public GitHub issue for security vulnerabilities.

Report vulnerabilities privately through GitHub Security Advisories: open the repository [Security tab](https://github.com/gosaz-dev/gosaz/security) and select "Report a vulnerability".

If you cannot use GitHub Security Advisories, email the maintainer at [hamidrezaabedi80@gmail.com](mailto:hamidrezaabedi80@gmail.com) or message [Telegram](https://t.me/hamidr_abd). Put "Gosaz security" in the subject or first line.

Include enough detail to reproduce and assess the report:

- Vulnerability type (such as SQL injection, authentication bypass, CSRF bypass or privilege escalation)
- Affected Gosaz version, commit or tag, and relevant file paths
- Reproduction steps or a minimal proof of concept
- Practical impact and any required preconditions

## What to expect

The timelines below are maintainer policy targets rather than automated SLAs:

- Acknowledgment within 48 hours
- Initial triage assessment within 5 business days
- Status updates every 7 days while a fix is in progress
- Coordinated disclosure with a 90-day default window before public details are published, adjusted by agreement when needed

We develop and verify fixes privately, publish a patched release, and credit reporters in the GitHub Security Advisory unless they ask to remain anonymous. Gosaz does not currently offer a paid bug bounty program.

## Framework security defaults

For default middleware, CSRF, session cookies, secret validation, and production hardening, see the [security guide](https://gosaz-dev.github.io/gosaz/docs/security) and [deployment guide](https://gosaz-dev.github.io/gosaz/docs/deployment).

## Automated scanning

The repository runs automated security workflows under `.github/workflows/security.yml`, `.github/workflows/codeql.yml`, `.github/workflows/pr-security-check.yml` and `.github/workflows/test.yml`:

- `govulncheck` across the root, `tests` and `examples/ecommerce` Go modules
- `gosec` static analysis on Go packages (excluding `tests/`)
- `npm audit` on `admin/ui/web` and `docs-site`
- Snyk Go dependency vulnerability scan (`go.mod`)
- Trivy filesystem and `examples/ecommerce/Dockerfile` image scans
- OSV Scanner across `go.mod`, `admin/ui/web` and `examples/ecommerce`
- CodeQL semantic analysis
- TruffleHog secret scanning
- OpenSSF Scorecard (scheduled and manual runs)

## Contact

- Security reports: [GitHub Security Advisories](https://github.com/gosaz-dev/gosaz/security/advisories/new)
- Maintainer: Hamidreza Abedi ([@hamidrabedi](https://github.com/hamidrabedi)), creator and maintainer of Gosaz
- Email: [hamidrezaabedi80@gmail.com](mailto:hamidrezaabedi80@gmail.com)
- Telegram: [t.me/hamidr_abd](https://t.me/hamidr_abd)
