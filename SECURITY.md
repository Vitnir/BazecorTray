# Security policy

## Supported versions

Security fixes are published as a new release of the latest version. Older versions do not receive fixes; update to the [latest release](https://github.com/Vitnir/BazecorTray/releases/latest).

## Reporting a vulnerability

Report vulnerabilities privately through GitHub: open the [Security tab](https://github.com/Vitnir/BazecorTray/security) of the repository and select *Report a vulnerability*. Do not open a public issue for a vulnerability.

Include in the report:

- the affected version (`bazecortray --version` or the tray menu) and operating system,
- a description of the vulnerability and its impact,
- the steps to reproduce it.

The report and the following discussion stay private until a fix is released. You receive an answer within 7 days. Once the vulnerability is confirmed, a fixed release is published and the vulnerability is disclosed in a GitHub security advisory, with credit to the reporter unless you prefer otherwise.

## Verifying a release

Every file of a release carries a signed build provenance attestation. It proves that the file was built by the release workflow of this repository from a specific commit. Verify a downloaded file with the [GitHub CLI](https://cli.github.com/):

```bash
gh attestation verify BazecorTray-1.3.0-linux-amd64.rpm -R Vitnir/BazecorTray
```

Releases are immutable: their files cannot be replaced after publication.
