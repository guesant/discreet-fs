# Security Policy

Security and privacy are important aspects of this project. Reports of potential vulnerabilities, unintended information disclosure, and other security-related weaknesses are welcome and taken seriously.

This document describes the project's security scope, vulnerability reporting process, disclosure expectations, and approach to recognizing security researchers.

## Table of contents

- [Reporting a vulnerability](#reporting-a-vulnerability)
- [What to include](#what-to-include)
- [Security scope](#security-scope)
- [Security limitations and threat model](#security-limitations-and-threat-model)
- [Dependency vulnerabilities](#dependency-vulnerabilities)
- [Sensitive information](#sensitive-information)
- [Responsible security research](#responsible-security-research)
- [Responsible disclosure](#responsible-disclosure)
- [Vulnerability assessment](#vulnerability-assessment)
- [After reporting](#after-reporting)
- [Supported versions](#supported-versions)
- [Security fixes and advisories](#security-fixes-and-advisories)
- [Recognition and rewards](#recognition-and-rewards)
- [Security improvements](#security-improvements)
- [Response expectations](#response-expectations)

Release verification instructions are available in the
[release verification guide](docs/security/release-verification.md).

## Reporting a vulnerability

If you believe you have discovered a security vulnerability, please report it privately using [GitHub Private Vulnerability Reporting](https://github.com/guesant/discreet-fs/security/advisories/new).

This reporting mechanism is available through the repository's security section:

**Security → Report a vulnerability**

If private vulnerability reporting is unavailable, contact the maintainer privately using a contact method listed on the [maintainer's GitHub profile](https://github.com/guesant).

Do not disclose vulnerability details publicly while arranging private communication.

Suspected security vulnerabilities should not be reported through:

- Public GitHub Issues.
- GitHub Discussions.
- Pull requests.
- Public comments.
- Public chat rooms.
- Social media.
- Other publicly accessible communication channels.

If you are uncertain whether an issue constitutes a security vulnerability, prefer private reporting. It is better to investigate a report privately and later determine that it is not a vulnerability than to unintentionally disclose an exploitable issue.

## What to include

Provide as much relevant information as reasonably possible.

A useful vulnerability report may include:

- A clear description of the vulnerability.
- The affected component, command, or feature.
- The affected versions, releases, branches, or commits.
- The operating system, architecture, and relevant environment details.
- The prerequisites necessary to reproduce the issue.
- Step-by-step reproduction instructions.
- A minimal, self-contained proof of concept.
- Expected and observed security behavior.
- The potential security impact.
- The privileges or permissions required to exploit the issue.
- Relevant logs, configuration, command output, or code references.
- Known limitations or conditions affecting exploitability.
- Potential mitigations or fixes, if identified.
- Whether the vulnerability has already been disclosed elsewhere.
- Your preferred name or handle for public acknowledgment.

When possible, distinguish confirmed observations from assumptions and hypothetical consequences.

You do not need to provide a complete security analysis, assign a severity score, or develop a working fix before submitting a report.

Incomplete reports are welcome when there is reasonable evidence of a potential vulnerability.

## Security scope

Security reports may involve any component maintained as part of this project, including:

- Application source code.
- Command-line interfaces.
- Graphical interfaces, when applicable.
- Filesystem operations and mount handling.
- File and directory path processing.
- Configuration loading and validation.
- Inter-process communication.
- Temporary files and application state.
- Logging and diagnostic mechanisms.
- Privacy-related functionality.
- Platform-specific integrations.
- Build and packaging infrastructure.
- Installation and distribution mechanisms.
- Release artifacts.
- Dependency management.
- Continuous integration and release workflows.
- Software supply chain security.

Examples of potentially relevant vulnerabilities include:

- Unauthorized file access.
- Unintended disclosure of private information.
- Path traversal.
- Improper handling of symbolic links.
- Race conditions affecting security boundaries.
- Insecure temporary file handling.
- Arbitrary command or code execution.
- Privilege escalation.
- Improper permission handling.
- Unexpected modification or deletion of files.
- Security-relevant failures in filesystem isolation.
- Leakage of sensitive information through logs or diagnostics.
- Compromise of distributed executables or release artifacts.
- Bypasses of explicitly documented security or privacy guarantees.

This list is illustrative and not exhaustive.

Reports are evaluated according to the project's documented behavior, intended security boundaries, and realistic impact.

## Security limitations and threat model

Privacy, security, confidentiality, and isolation are related but distinct concepts.

Discreet FS is intended to provide filesystem organization, controlled presentation of files and directories, and privacy-oriented functionality where explicitly documented.

These capabilities must not be interpreted as guarantees of complete confidentiality or protection against every possible adversary.

Unless explicitly documented otherwise, users should not assume that the project provides:

- Encryption of files or storage devices.
- An independent access-control mechanism.
- Protection against privileged or administrative users.
- Protection against a compromised operating system.
- Protection against malicious software running with sufficient permissions.
- Complete isolation between users or processes.
- Secure deletion or guaranteed removal of historical data.
- Guaranteed prevention of filesystem indexing, caching, logging, or metadata collection by external applications.
- Guaranteed removal of existing recent-file records or application history.
- Protection against forensic analysis or physical access to storage devices.
- Anonymity or resistance to all forms of activity tracking.

Privacy-oriented integrations may reduce unintended exposure through specific operating system or application mechanisms. Their effectiveness may depend on platform capabilities, application behavior, permissions, and configuration.

A filesystem view that conceals or reorganizes information is not necessarily a security boundary.

Users requiring stronger confidentiality guarantees should use appropriate complementary mechanisms, such as filesystem permissions, encryption, operating system isolation, and dedicated access controls.

A failure to provide a security guarantee that the project explicitly documents may constitute a vulnerability and should be reported privately.

### Third-party components and environments

The project depends on operating system facilities, filesystem implementations, libraries, and other external components.

Vulnerabilities originating exclusively in third-party components may need to be reported to their respective maintainers.

However, if the project exposes, amplifies, or incorrectly handles such a vulnerability, a report against this project may still be appropriate.

## Dependency vulnerabilities

A dependency being associated with a published Common Vulnerabilities and Exposures (CVE) identifier does not necessarily establish that the project itself is exploitable.

The relevance of a dependency vulnerability may depend on:

- Whether the affected dependency version is actually used.
- Whether the vulnerable functionality is reachable.
- Whether the affected component is included in distributed artifacts.
- Whether the necessary exploitation conditions exist.
- Whether existing safeguards prevent or reduce exploitation.
- Whether the vulnerability affects development tooling, CI/CD, or release infrastructure rather than application runtime.
- Whether the vulnerability creates a realistic risk for users or maintainers.

When reporting a dependency vulnerability, include the relevant advisory or CVE identifier and, when possible, explain how it affects this project.

Dependency scanner results are useful signals, but they are not conclusive evidence of exploitability.

Reports containing only automated scanner output may require further investigation before being classified as confirmed vulnerabilities.

The project may still update affected dependencies as a preventive measure, even when direct exploitability has not been established.

If you are uncertain about the impact of a dependency vulnerability, you are welcome to report it for investigation.

## Sensitive information

Only include information necessary to understand and reproduce the vulnerability.

Avoid sharing unrelated sensitive information, including:

- Passwords and access tokens.
- API keys and private keys.
- Session cookies.
- Internal credentials.
- Personal information.
- Confidential filenames and directory structures.
- Private filesystem paths.
- Private file contents.
- Network infrastructure details.
- Credentials or information belonging to third parties.

Whenever possible, use:

- Synthetic data.
- Anonymized paths.
- Sanitized logs.
- Isolated test environments.
- Temporary or dedicated credentials.
- Minimal proof-of-concept files.

Do not use real confidential information when synthetic information can demonstrate the same security issue.

If credentials are necessary to reproduce the vulnerability, use dedicated credentials that can be revoked afterward.

If a credential is accidentally exposed, assume it has been compromised and revoke or rotate it.

## Responsible security research

Good-faith security research is welcome.

Researchers are encouraged to investigate potential vulnerabilities in environments they own or are explicitly authorized to test.

Please minimize the impact of testing and avoid actions that unnecessarily expose users, systems, or information.

In particular:

- Do not access data belonging to other users without authorization.
- Do not modify or delete third-party data.
- Do not disrupt services or infrastructure.
- Do not perform unauthorized denial-of-service testing.
- Do not establish persistent unauthorized access.
- Do not use discovered credentials to access unrelated systems.
- Do not expand testing beyond what is reasonably necessary to demonstrate the vulnerability.
- Do not distribute malicious or compromised artifacts.
- Do not expose private information obtained during research.
- Do not target project users, contributors, or maintainers through social engineering.

If you unexpectedly encounter sensitive information or gain access beyond the intended scope of your testing, stop accessing the affected resources and report the situation privately.

Whenever possible, demonstrate vulnerabilities using local installations, virtual machines, disposable environments, or other isolated systems.

### Good-faith research

The project welcomes research conducted responsibly and in accordance with this policy.

The maintainer does not intend to pursue action against researchers solely for good-faith vulnerability research that respects the boundaries described in this document.

However, this policy does not authorize access to third-party systems, override applicable laws, or grant permissions on behalf of other individuals, organizations, or service providers.

## Responsible disclosure

The project follows a coordinated vulnerability disclosure approach.

Please allow reasonable time for the vulnerability to be investigated and, when appropriate, mitigated or fixed before publicly disclosing technical details.

Disclosure coordination may include:

- Confirming the vulnerability.
- Determining affected versions and components.
- Assessing severity and impact.
- Developing and reviewing a fix.
- Preparing security updates.
- Identifying available mitigations.
- Coordinating publication of a security advisory.
- Agreeing on public acknowledgment of the reporter.

Disclosure timelines may vary depending on the complexity, severity, and circumstances of the vulnerability.

If you have an existing disclosure deadline or intend to publish your research, please communicate this privately as early as possible.

The intention is to coordinate disclosure reasonably, not to request indefinite secrecy or prevent legitimate security research from being published.

If a vulnerability has already been publicly disclosed, please include relevant references in your report so that appropriate action can be taken.

## Vulnerability assessment

Reports are evaluated according to their actual or reasonably demonstrated security impact.

Relevant factors may include:

- Confidentiality, integrity, and availability.
- Required privileges.
- Required user interaction.
- Attack complexity.
- Exploitability.
- Affected platforms and versions.
- The scope of exposed data or functionality.
- Existing mitigations.
- Potential impact on users.
- Potential impact on build and distribution infrastructure.
- Whether the issue violates an explicitly documented security guarantee.

The Common Vulnerability Scoring System (CVSS) may be used when appropriate to communicate severity consistently.

However, a numerical score is not the sole factor used to determine the priority or treatment of a vulnerability.

Not every software defect, unexpected behavior, or opportunity for additional hardening constitutes a security vulnerability.

A report may be classified as:

- A confirmed security vulnerability.
- A potential vulnerability requiring further investigation.
- A security hardening opportunity.
- A privacy-related defect without a demonstrated security boundary violation.
- A conventional software defect.
- Expected or documented behavior.
- A duplicate of an existing report.
- An issue outside the project's security scope.
- An issue that cannot be reproduced with the available information.

When appropriate, the reasons for the classification will be communicated to the reporter.

## After reporting

The vulnerability handling process may include the following stages:

1. **Acknowledgment:** Confirm receipt of the report when maintainer availability permits.
2. **Triage:** Determine whether the issue is relevant to the project and requires security investigation.
3. **Investigation:** Reproduce the issue, examine affected components, and establish its impact.
4. **Assessment:** Determine severity, affected versions, and potential exploitation conditions.
5. **Remediation:** Develop a fix or appropriate mitigation.
6. **Validation:** Verify the effectiveness of the proposed remediation.
7. **Release:** Prepare and distribute security updates when applicable.
8. **Disclosure:** Publish an advisory or coordinate disclosure when appropriate.
9. **Recognition:** Acknowledge the reporter's contribution according to their preferences.

Additional information, reproduction details, or clarification may be requested during the investigation.

Whenever practical, the reporter may be invited to validate the proposed fix before public disclosure.

Not every report will require all stages of this process.

## Supported versions

Until versioned releases are published, security fixes are prepared against the `main` branch.

Once versioned releases become available, the latest stable release will normally be the primary supported version for security fixes, unless explicitly documented otherwise.

| Version | Security support |
|---|---|
| Latest stable release | Primary supported release |
| `main` branch | Active development and security fixes |
| Previous releases | Best-effort assessment, without guaranteed backports |
| Unofficial forks or modified builds | Not directly supported |

Security fixes may be backported to previous releases when appropriate and feasible.

Backports are not guaranteed unless explicitly announced.

Reports affecting older versions are still welcome, particularly when the vulnerability may also affect supported versions or when users need information about available mitigations.

## Security fixes and advisories

Confirmed vulnerabilities may be documented through [GitHub Security Advisories](https://github.com/guesant/discreet-fs/security/advisories).

When appropriate, an advisory may include:

- A description of the vulnerability.
- Affected versions.
- Fixed versions.
- Severity and security impact.
- Exploitation prerequisites.
- Available mitigations or workarounds.
- Upgrade recommendations.
- Relevant references.
- Researcher acknowledgment.
- A CVE identifier, when applicable.

Not every security-related change requires a CVE identifier or a public security advisory.

Security fixes may also be communicated through release notes, documentation, or other appropriate project communication channels.

Users should not rely exclusively on public issue trackers to remain informed about security updates.

## Recognition and rewards

Security research requires time, technical knowledge, effort, and attention to detail. Responsible vulnerability reporting is a valuable contribution to the project and to the safety and privacy of its users.

I would genuinely like to offer financial compensation to researchers who identify and responsibly report vulnerabilities.

Unfortunately, this project does not generate income for me, and I am currently unable to sustain a financial reward or bug bounty program.

Consequently:

- There is no formal bug bounty program.
- Financial compensation is not offered or guaranteed.
- Submitting a vulnerability report does not establish an entitlement to payment.

The absence of financial compensation does not diminish the value of security research or responsible disclosure.

### Permanent acknowledgment

Researchers who responsibly report confirmed vulnerabilities will receive permanent public acknowledgment in the project's security credits, unless they prefer to remain anonymous.

When appropriate, recognition may also include:

- Credit in published security advisories.
- Acknowledgment in security-related release notes.
- References to the researcher's public profile or website.
- Recognition of contributions to vulnerability investigation and remediation.

The reporter may choose how they wish to be identified, including:

- Their real name.
- A pseudonym.
- A GitHub username.
- Another preferred public identity.
- Anonymous acknowledgment.

Personal identifying information will not be intentionally published without the reporter's consent.

Credit will not depend on whether the researcher provides a complete fix or proof of concept, provided that their report makes a meaningful contribution to identifying or resolving the vulnerability.

When multiple researchers independently contribute to the discovery or resolution of a vulnerability, their respective contributions may be acknowledged.

This recognition is intended to remain part of the project's public history, rather than being limited to a temporary announcement.

## Security improvements

Not all security-related contributions involve undisclosed vulnerabilities.

General improvements may normally be proposed through public Issues or Pull Requests, including:

- Defensive programming improvements.
- Dependency updates.
- Static analysis improvements.
- Additional security tests.
- Safer defaults.
- Permission handling improvements.
- Security documentation.
- Build and release hardening.
- Software supply chain improvements.
- Improved verification of release artifacts.
- Privacy-related improvements.
- Improvements to diagnostic data sanitization.

If discussing or implementing a proposed change publicly would reveal an undisclosed exploitable vulnerability, report it privately first.

For general contribution guidance, see [CONTRIBUTING.md](CONTRIBUTING.md).

For usage questions and non-security support, see [SUPPORT.md](SUPPORT.md).

## Response expectations

This project is maintained on a best-effort basis.

There is no guaranteed response time, remediation deadline, service-level agreement, or continuous security response coverage.

Response and remediation times depend on factors such as:

- Maintainer availability.
- Vulnerability severity and impact.
- Reproducibility.
- Technical complexity.
- Availability of affected environments.
- Dependencies on upstream projects.
- The feasibility of implementing and validating a safe fix.

Reports will be investigated as reasonably possible, with priority given to vulnerabilities that present meaningful risks to users or the project's distribution infrastructure.

If you have not received a response, a reasonable private follow-up is welcome.

Please keep vulnerability details private while coordinated investigation and disclosure are ongoing.

Thank you for helping improve the security and privacy of this project.
