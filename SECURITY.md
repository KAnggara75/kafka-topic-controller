# Security Policy

## Supported Versions

Only the latest release on `main` (and the corresponding `ghcr.io/kanggara75/kafka-topic-controller:latest` container image) currently receives security updates.

| Version | Supported |
| ------- | --------- |
| `main` (`latest`) | :white_check_mark: |
| Older commits / tags | :x: |

## Reporting a Vulnerability

If you discover a security vulnerability in this repository or its container image, **please do not open a public issue**.

Instead, report it privately using GitHub's **Private Vulnerability Reporting**:
- https://github.com/KAnggara75/kafka-topic-controller/security/advisories/new

Please include:
1. A clear description of the vulnerability and its potential impact.
2. Steps to reproduce or a minimal proof of concept.
3. Affected file(s), version, or container image tag.

You can expect an initial acknowledgment within **3–5 business days** and periodic updates until the issue is resolved or declined.

## Automated Security Scanning

Every push to `main` (and pull request touching Go/Docker/CI files) is scanned automatically via GitHub Actions:
- **Go Code & Dependencies**: `govulncheck`, `staticcheck`, and `gosec`.
- **Container Image**: `Trivy` scans `ghcr.io/kanggara75/kafka-topic-controller:latest` for `CRITICAL`, `HIGH`, and `MEDIUM` vulnerabilities and uploads `CRITICAL`/`HIGH` findings (SARIF) to GitHub **Security → Code scanning**.

## Security Best Practices for Deployment

- Never commit Kafka credentials, certificates, or `.env` files to the repository.
- Provide runtime secrets (e.g., `SCC_URL`, `AUTH`, SASL credentials) via Kubernetes `Secret` objects or your secrets manager.
- Review any `ssl.ca.location` URLs carefully to ensure they point only to trusted endpoints.
