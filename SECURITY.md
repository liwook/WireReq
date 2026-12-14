# Security Policy

WireReq is an API client, so bug reports and screenshots can contain credentials, cookies, or private request and response data. Please remove secrets before sharing anything publicly.

## Reporting a vulnerability

Do not open a public issue for a security vulnerability. Use the repository's **Security** tab to submit a private report, and include:

- the affected version or commit;
- the platform;
- reproduction steps;
- the impact;
- any suggested fix, if you have one.

Please do not include real tokens, credentials, or production data. Use synthetic values in reproduction steps.

## Supported versions

The project is pre-release. Until v0.1.0 is published, security fixes target the `main` branch. Once releases exist, this section will list the supported versions.

## Scope notes

- WireReq is designed as a local desktop tool. It does not provide a hosted service or a remote sync backend.
- Features that handle credentials and imported OpenAPI documents are expected to report errors without logging secret values. If you find a place where they do, please report it.
