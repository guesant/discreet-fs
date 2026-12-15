# Contributing

Contributions are welcome, regardless of your experience, background, or familiarity with the project.

Contributing is not limited to writing code. Bug reports, documentation improvements, tests, translations, accessibility improvements, performance investigations, security research, feature proposals, and community support are all valuable contributions.

This document describes the expectations, principles, and processes for contributing to Discreet FS.

## Table of contents

- [Ways to contribute](#ways-to-contribute)
- [Before contributing](#before-contributing)
- [Finding work](#finding-work)
- [Issues](#issues)
- [Feature requests and proposals](#feature-requests-and-proposals)
- [Development environment](#development-environment)
- [Development workflow](#development-workflow)
- [Architecture and design](#architecture-and-design)
- [Code quality](#code-quality)
- [Testing](#testing)
- [Performance](#performance)
- [Security and privacy](#security-and-privacy)
- [Accessibility and usability](#accessibility-and-usability)
- [Documentation](#documentation)
- [Dependencies](#dependencies)
- [Backward compatibility](#backward-compatibility)
- [Generated files](#generated-files)
- [Commits](#commits)
- [Pull requests](#pull-requests)
- [AI-assisted contributions](#ai-assisted-contributions)
- [Licensing and attribution](#licensing-and-attribution)
- [Review process](#review-process)
- [Maintainer responsibilities](#maintainer-responsibilities)
- [Recognition](#recognition)
- [Community conduct](#community-conduct)

## Ways to contribute

There are many ways to improve the project:

- Reporting reproducible bugs and regressions.
- Investigating existing issues.
- Confirming reported behavior on different platforms.
- Implementing bug fixes and new features.
- Improving documentation and examples.
- Writing and improving tests.
- Improving accessibility and usability.
- Investigating performance and resource consumption.
- Improving security and privacy.
- Maintaining build and distribution infrastructure.
- Reviewing proposed changes.
- Helping other users.
- Translating user-facing content, when applicable.
- Proposing architectural and technical improvements.

You do not need to make a large contribution for it to be useful. Small, well-considered improvements are often as valuable as substantial changes.

## Before contributing

Before opening an issue, discussion, or pull request:

- Read the project's README and relevant documentation.
- Search existing issues, discussions, and pull requests, including closed ones.
- Review applicable contribution and development instructions.
- Check whether the proposed change fits the project's scope.
- Consider whether the problem can already be solved using existing functionality.
- Check whether someone is already working on the same problem.

Repository-specific instructions and documented technical decisions should be respected.

If you are unsure whether an idea belongs in the project, discussing it before substantial implementation work can prevent unnecessary effort.

For usage questions and technical support, see [SUPPORT.md](SUPPORT.md).

For suspected security vulnerabilities, see [SECURITY.md](SECURITY.md). Do not disclose undisclosed vulnerabilities through public issues, discussions, or pull requests.

## Finding work

If you are interested in contributing but do not know where to start, browse the project's [open issues](https://github.com/guesant/discreet-fs/issues) and [discussions](https://github.com/guesant/discreet-fs/discussions).

Issues marked as suitable for new contributors, requiring assistance, or ready for implementation can be useful starting points.

You are also welcome to:

- Improve unclear or incomplete documentation.
- Investigate issues that need reproduction.
- Identify missing test coverage.
- Confirm compatibility with different environments.
- Suggest improvements to existing development workflows.
- Help investigate technical limitations.

Before starting substantial work on an existing issue, consider leaving a comment describing your intended approach.

An issue being open does not necessarily mean that every proposed implementation will be accepted. When in doubt, ask before investing significant time.

Small fixes and straightforward improvements generally do not require prior approval.

## Issues

Use [GitHub Issues](https://github.com/guesant/discreet-fs/issues) for reproducible bugs, regressions, documentation defects, and concrete feature requests.

Use the appropriate [issue form](https://github.com/guesant/discreet-fs/issues/new/choose) whenever one is available.

### Reporting bugs

A useful bug report should provide enough information for another person to understand, investigate, and reproduce the problem.

When applicable, include:

- A clear and descriptive title.
- The affected version or commit.
- The operating system and architecture.
- The affected component, command, or feature.
- Steps to reproduce the problem.
- Expected and actual behavior.
- Relevant error messages or diagnostic information.
- A minimal, self-contained reproduction.
- The last known working version.
- Known workarounds.

If possible, verify whether the problem still occurs in the latest supported version.

When reporting a regression, identifying the versions where the problem does and does not occur is particularly useful.

Prefer one independent problem per issue.

When sharing code, logs, or command output, prefer searchable text over screenshots unless the problem is visual.

Remove credentials, personal information, confidential filenames, private filesystem paths, and other sensitive information before publishing a report.

Do not submit real confidential files when synthetic files can reproduce the same behavior.

### Following up on issues

Maintainers may request additional information, clarification, or reproduction steps.

If you discover new information, identify a workaround, or resolve the problem yourself, consider updating the original issue.

Issues may be closed when they are resolved, duplicated, outside the project's scope, or cannot be meaningfully investigated with the available information.

Closing an issue does not necessarily mean that the original report was inappropriate.

If relevant new information becomes available, further investigation may be appropriate.

Questions, general help, exploratory ideas, and architectural discussions are generally better suited to GitHub Discussions.

## Feature requests and proposals

Feature requests should explain the underlying problem or use case rather than exclusively describing a preferred implementation.

Useful proposals may include:

- The current limitation.
- The problem being addressed.
- The intended users or use cases.
- The desired behavior.
- Why the change would be useful.
- Existing alternatives and workarounds.
- Potential security and privacy implications.
- Compatibility considerations.
- Performance and resource implications.
- Maintenance costs and implementation tradeoffs.

A proposal does not need to contain a complete technical design.

However, substantial changes should normally be discussed before significant implementation work begins.

Examples include:

- New architectural components.
- Changes to public interfaces.
- Changes to filesystem semantics.
- New supported platforms.
- Significant changes to application behavior.
- New security or privacy mechanisms.
- Major dependency introductions.
- Changes to build or distribution infrastructure.
- Changes that may affect existing users or integrations.

GitHub Discussions is generally the preferred starting point for exploratory or architectural proposals.

Feature requests are evaluated according to their usefulness, feasibility, scope, compatibility, and long-term maintenance implications.

Submitting a proposal does not guarantee its acceptance or implementation.

## Development environment

Follow the [development environment instructions](../README.md#development-environment) in the project README.

The project uses:

- [Mise](https://mise.jdx.dev/) for development tool management.
- [Moon](https://moonrepo.dev/) for task orchestration.
- [Lima](https://lima-vm.io/) for the documented Linux development environment.

Install the pinned development tools using:

```bash
mise install
```

Run development tasks inside the Lima guest as described in the README.

Before submitting a pull request, run the relevant project checks:

```bash
ZIZMOR_GITHUB_TOKEN="$(gh auth token)" moon run discreetfs:check
moon run discreetfs:verify
moon run discreetfs:build
```

The continuous integration workflow also runs the Go test suite.

When changing license headers, copyright notices, or REUSE metadata, run:

```bash
moon run discreetfs:license-check
```

Use the project's documented task runners rather than reproducing their implementation manually whenever practical.

Depending on the contribution, additional validation may include:

- Unit and integration tests.
- Formatting and linting.
- Static analysis.
- Security checks.
- License compliance.
- Build validation.
- Documentation validation.
- Platform-specific testing.
- Packaging and distribution checks.

Avoid unnecessarily modifying pinned tool versions, development dependencies, or environment configuration as part of an unrelated contribution.

If you cannot reproduce the documented development environment, explain the limitation when submitting your contribution.

## Development workflow

A typical contribution follows this workflow:

1. Identify a problem or improvement.
2. Check existing issues and discussions.
3. Discuss substantial changes when appropriate.
4. Fork or clone the repository.
5. Create a branch for the contribution.
6. Implement the change.
7. Add or update relevant tests and documentation.
8. Run the appropriate development checks.
9. Review your own changes.
10. Create commits following Conventional Commits.
11. Open a pull request.
12. Address review feedback.
13. Allow maintainers to determine the appropriate merge process.

Keep your branch focused on the intended contribution.

Use draft pull requests when work is incomplete or when early technical feedback would be useful.

Mark a draft pull request as ready for review once its implementation and description are sufficiently complete.

Do not interpret successful continuous integration checks as proof that a contribution is correct, secure, or ready to merge.

Automated checks complement human review rather than replace it.

## Architecture and design

Contributions should respect the project's existing architecture and documented technical decisions.

The project uses architectural principles associated with Hexagonal Architecture, Ports and Adapters, and Command Query Responsibility Segregation (CQRS).

Prefer changes that preserve clear responsibilities and predictable interactions between components.

### Architectural boundaries

When applicable:

- Keep domain logic independent of infrastructure concerns.
- Maintain established boundaries between application, domain, and infrastructure components.
- Respect existing ports and adapters.
- Preserve established command and query responsibilities.
- Keep infrastructure details outside the domain layer.
- Avoid introducing unnecessary coupling between components.
- Keep platform-specific behavior isolated where practical.
- Prefer explicit dependencies over hidden global state.
- Avoid circular dependencies.
- Keep public interfaces small and intentional.
- Preserve testability.
- Avoid duplicating existing abstractions.

Dependencies between architectural components should respect the direction established by the project's design.

### Abstractions and complexity

A new abstraction should address an actual problem rather than a hypothetical future requirement.

Avoid:

- Premature abstractions.
- Unnecessary indirection.
- Speculative extensibility.
- Duplicated responsibilities.
- Unnecessary architectural layers.
- Introducing frameworks without a demonstrated benefit.

Do not introduce a new architectural pattern solely for consistency with an external framework, personal preference, or perceived industry trend.

Architectural decisions should be justified by the project's requirements, constraints, and expected maintenance costs.

### Architectural changes

Significant departures from the established architecture should be discussed before implementation.

When an architectural change is accepted, update the relevant documentation to explain the new design, its rationale, and its consequences.

## Code quality

Prefer code that is correct, understandable, maintainable, and consistent with the existing codebase.

### General principles

- Prefer simple and explicit solutions.
- Avoid unnecessary complexity and indirection.
- Keep responsibilities clearly defined.
- Use descriptive names.
- Handle errors intentionally.
- Avoid silently ignoring unexpected failures.
- Consider edge cases and failure conditions.
- Minimize unnecessary side effects.
- Avoid premature optimization.
- Remove obsolete or unreachable code when appropriate.
- Avoid introducing speculative functionality.
- Use comments to explain intent, constraints, or non-obvious decisions.

Code should be understandable by someone who did not participate in its original implementation.

### Style and formatting

Follow the conventions already used by the project.

When automated formatting, linting, and static-analysis tools are configured, use their results as the primary reference.

Avoid introducing a different formatting convention without a clear reason.

Do not mix unrelated formatting or style changes with functional changes.

If a substantial formatting or mechanical refactoring is necessary, consider submitting it separately to make review easier.

### Error handling

Errors should provide useful context without unnecessarily exposing sensitive information.

When applicable:

- Preserve relevant error information.
- Distinguish expected failures from unexpected failures.
- Avoid misleading success messages.
- Avoid exposing secrets or private filesystem information.
- Ensure resources are released appropriately when operations fail.
- Consider partial failures and interruption of filesystem operations.
- Preserve the integrity of user data.
- Respect cancellation and interruption mechanisms where supported.

Changes involving destructive operations or modification of user data deserve particular attention to failure handling and recovery.

## Testing

Add or update tests whenever they are relevant to the contribution.

Tests should primarily verify externally meaningful behavior rather than incidental implementation details.

### Bug fixes

Bug fixes should ideally include a regression test that:

- Reproduces the original problem.
- Fails when the defective behavior is present.
- Passes after the correction.
- Protects against the same problem being reintroduced.

When a regression test cannot reasonably be created, explain how the fix was validated.

### New features

Tests for new functionality should consider:

- Expected behavior.
- Invalid inputs.
- Relevant boundary conditions.
- Failure scenarios.
- Compatibility requirements.
- Security and privacy implications.
- Platform-specific behavior.

### Filesystem-related changes

Where relevant, consider testing:

- File and directory permissions.
- Symbolic links.
- Relative and absolute paths.
- Empty directories.
- Unicode filenames.
- Unusual or platform-specific filenames.
- Deep directory structures.
- Concurrent operations.
- Interrupted operations.
- Mount and unmount behavior.
- Resource cleanup.
- Large directory structures.
- Differences between supported operating systems.

Use isolated, temporary, or synthetic test data.

Tests must not depend on access to contributors' personal files or unnecessarily modify their environments.

### Test quality

Prefer tests that are:

- Deterministic.
- Independent.
- Reproducible.
- Understandable.
- Appropriately scoped.
- Safe to execute.
- Reliable across relevant environments.

Do not weaken or remove meaningful tests merely to make continuous integration pass.

If a test is changed because the expected behavior has legitimately changed, explain that decision.

### Manual validation

Some changes may require manual testing, especially those involving graphical interfaces, operating system integrations, filesystem behavior, or platform-specific functionality.

Describe what was actually tested, the environment used, and the observed results.

If something was not tested, state that clearly.

Do not present hypothetical scenarios, inferred outcomes, or expected results as completed testing.

## Performance

Performance improvements and investigations are welcome.

Changes that claim measurable performance improvements should provide supporting evidence whenever practical.

Relevant measurements may include:

- Execution time.
- CPU utilization.
- Memory consumption.
- Filesystem operation latency.
- Directory traversal performance.
- Mount initialization time.
- Resource consumption under concurrent operations.

When providing benchmark results, describe the relevant environment, workload, and methodology.

Compare equivalent scenarios before and after the change.

Consider variability and avoid drawing strong conclusions from isolated measurements.

Performance improvements should not unnecessarily compromise correctness, security, privacy, maintainability, or compatibility.

## Security and privacy

Security and privacy considerations are particularly important to this project.

Contributors should consider whether a change:

- Introduces new security-sensitive behavior.
- Changes existing security or privacy guarantees.
- Expands the permissions required by the application.
- Exposes additional information to external applications or services.
- Changes how filesystem paths or metadata are processed.
- Introduces unsafe filesystem operations.
- Changes how temporary files are created or managed.
- Exposes sensitive information through logs or diagnostics.
- Introduces network access or external dependencies.
- Affects the integrity of build or distribution artifacts.
- Weakens existing defensive mechanisms.

Prefer collecting and exposing only the information necessary to provide the intended functionality.

New network communication, telemetry, external services, or persistent collection of user information should be explicitly justified and discussed before implementation.

Do not silently introduce behavior that changes the user's privacy expectations.

Avoid making security or privacy claims that are not supported by the implementation and available evidence.

If a change affects the project's security guarantees or threat model, update the relevant documentation.

Suspected undisclosed vulnerabilities must be reported privately according to [SECURITY.md](SECURITY.md).

General defensive improvements may be proposed publicly when doing so does not reveal an undisclosed vulnerability.

## Accessibility and usability

Contributions that improve accessibility and usability are welcome.

When changing user-facing behavior, consider:

- Clear and understandable messages.
- Consistent command-line interfaces.
- Predictable application behavior.
- Helpful error messages.
- Keyboard accessibility, where applicable.
- Screen reader compatibility, where applicable.
- Appropriate visual contrast in graphical interfaces.
- Internationalization and localization.
- Users with different levels of technical experience.
- Avoiding unnecessary dependence on color or visual indicators.

Do not introduce unnecessary barriers for users who rely on assistive technologies or alternative interaction methods.

User-facing changes should follow the project's established interface and design guidelines when available.

## Documentation

Documentation is part of the project, not an optional supplement to its implementation.

Update documentation when a change affects:

- Public behavior.
- Command-line interfaces.
- Configuration.
- Installation and setup.
- Supported environments.
- User-facing functionality.
- Filesystem behavior.
- Security or privacy guarantees.
- Dependencies.
- Development workflows.
- Build and distribution processes.
- Important architectural assumptions.
- Compatibility or migration requirements.

Documentation should describe actual supported behavior rather than hypothetical or planned functionality.

When providing examples:

- Prefer realistic, self-contained examples.
- Keep examples consistent with the current implementation.
- Avoid exposing confidential information.
- Clearly distinguish illustrative examples from required configuration.
- Verify commands and references whenever practical.
- Explain assumptions and prerequisites when necessary.

Documentation corrections and improvements are welcome independently of code changes.

## Dependencies

Avoid introducing dependencies when the same result can reasonably be achieved using existing project capabilities.

New dependencies should provide a meaningful benefit relative to their costs.

When evaluating a dependency, consider:

- Whether it is genuinely necessary.
- Existing alternatives.
- Maintenance status.
- Project maturity.
- Security history.
- Vulnerability disclosure practices.
- License compatibility.
- Runtime and build requirements.
- Transitive dependencies.
- Platform compatibility.
- Binary size and resource consumption.
- Software supply chain risks.
- Release integrity and provenance.
- Long-term maintenance costs.
- Difficulty of replacing or removing the dependency.

Prefer well-maintained free and open-source dependencies whose licenses are compatible with the project.

Do not introduce proprietary runtime requirements or external service dependencies without prior discussion.

Significant new dependencies should be justified in the pull request.

Use the project's existing dependency management mechanisms and preserve version pinning and integrity verification where supported.

Avoid unrelated dependency updates in functional pull requests.

When updating a dependency, consider relevant release notes, compatibility changes, and security implications.

### Software supply chain

Changes to development tooling, continuous integration, packaging, and release infrastructure should preserve the integrity and reproducibility of the project's distribution process.

When applicable:

- Pin dependency and tool versions.
- Preserve checksum and signature verification.
- Prefer official or otherwise trusted distribution sources.
- Avoid introducing unnecessary remote script execution.
- Avoid unnecessary permissions in automated workflows.
- Protect credentials used by development and release infrastructure.
- Preserve existing integrity and provenance mechanisms.

Do not remove existing supply chain safeguards merely to simplify development or resolve a temporary build failure.

## Backward compatibility

Avoid unnecessary breaking changes.

When a breaking change is required, clearly explain:

- What is changing.
- Why the change is necessary.
- Which users, configurations, or integrations may be affected.
- Whether existing data or filesystem structures are affected.
- Whether a migration path exists.
- Whether a compatibility period or deprecation process is practical.
- Which documentation or release notes must be updated.

Changes affecting public commands, arguments, configuration formats, filesystem semantics, or documented behavior deserve particular attention.

Do not silently introduce incompatible behavior.

When practical, prefer an explicit deprecation or migration path over an abrupt removal.

Security, correctness, and architectural requirements may sometimes justify breaking changes.

Such decisions should be communicated clearly and identified in commit messages according to Conventional Commits.

## Generated files

Avoid manually editing generated files unless the project explicitly requires it.

When generated output must be committed:

- Use the documented generation process.
- Update the corresponding source files.
- Use the expected tool versions.
- Avoid unrelated generated changes.
- Verify that the generated output corresponds to the source changes.

Generated files should not contain unexpected secrets, machine-specific paths, or unrelated environment information.

Do not modify generated dependency metadata or lockfiles manually when an appropriate generation command is available.

## Commits

All manually authored contribution commits must follow the [Conventional Commits 1.0.0 specification](https://www.conventionalcommits.org/en/v1.0.0/).

Commit messages should be clear, descriptive, and useful when reviewing project history.

### Commit message format

The general structure is:

```text
<type>[optional scope][optional !]: <description>

[optional body]

[optional footer(s)]
```

### Commit types

| Type | Purpose |
|---|---|
| `feat` | Introduces a new feature. |
| `fix` | Corrects a defect or regression. |
| `docs` | Changes documentation. |
| `style` | Changes formatting without affecting behavior. |
| `refactor` | Restructures code without intentionally changing its behavior. |
| `perf` | Improves performance. |
| `test` | Adds, updates, or corrects tests. |
| `build` | Changes the build system, packaging, or dependencies. |
| `ci` | Changes continuous integration or delivery configuration. |
| `chore` | Performs maintenance that does not fit another category. |
| `revert` | Reverts a previous change. |

Use the type that most accurately represents the primary purpose of the commit.

These types represent the project's preferred conventions. Conventional Commits permits additional types beyond `feat` and `fix`.

### Scopes

Scopes are optional but encouraged when they help identify the affected component or responsibility.

Examples of scopes include:

- `cli`
- `gui`
- `mount`
- `filesystem`
- `privacy`
- `config`
- `domain`
- `application`
- `infrastructure`
- `deps`
- `release`
- `license`
- `security`
- `moon`
- `mise`
- `lima`
- `github`

These scopes are illustrative rather than exhaustive.

Prefer meaningful and consistent names that reflect the project's actual structure.

### Commit examples

```text
feat(cli): add mount status command
fix(filesystem): handle symbolic links correctly
fix(privacy): prevent sensitive paths from appearing in logs
refactor(domain): simplify mount configuration validation
perf(filesystem): reduce directory traversal overhead
test(mount): cover interrupted mount operations
docs: clarify installation requirements
build(deps): update filesystem dependency
ci(github): validate release artifacts
chore(license): update REUSE annotations
```

### Commit descriptions

Commit descriptions should:

- Be written in English.
- Use the imperative mood.
- Clearly describe the intended change.
- Remain concise and specific.
- Avoid unnecessary capitalization and trailing punctuation.
- Avoid vague descriptions that provide little historical context.

Prefer:

```text
fix(mount): release resources after initialization failure
```

Instead of:

```text
fix: fixed stuff
```

### Commit bodies

Use the commit body when additional context is necessary to explain:

- The motivation behind the change.
- Technical decisions and tradeoffs.
- Relevant implementation constraints.
- Compatibility implications.
- Reasons for rejecting alternative approaches.
- Non-obvious consequences of the change.

Prefer explaining why a change was necessary rather than repeating information already evident from the diff.

Separate the commit description from its body using a blank line.

### Commit footers

Use footers for relevant metadata, issue references, attribution, and breaking change declarations.

For example:

```text
fix(mount): clean up resources after initialization failure

Ensure partially initialized resources are released when
mount initialization fails.

Refs: #123
```

Preserve attribution and other relevant metadata when incorporating contributions from other authors.

### Breaking changes

Breaking changes must be explicitly identified using `!` before the colon, a `BREAKING CHANGE:` footer, or both.

For example:

```text
feat(config)!: replace legacy mount configuration

BREAKING CHANGE: existing configuration files must be migrated
to the new configuration format.
```

When introducing a breaking change, explain its impact and provide migration guidance whenever practical.

Any commit type may introduce a breaking change.

Do not classify an incompatible change as non-breaking merely because its primary purpose is refactoring, maintenance, or a bug fix.

### Security-related commits

Security-related changes should use the commit type that accurately describes their purpose.

For example, a publicly disclosed security correction may use:

```text
fix(security): validate untrusted filesystem paths
```

Preventive hardening, dependency maintenance, and security-related tests may use other appropriate types.

Commit messages, branches, and pull requests must not publicly disclose undisclosed vulnerabilities.

Follow [SECURITY.md](SECURITY.md) when preparing security-sensitive changes.

### Reverts

When reverting a previous change, use the `revert` type and identify the reverted commit when appropriate.

For example:

```text
revert: remove experimental mount initialization

Refs: abc1234
```

Explain the reason for the revert when it is not immediately apparent.

### Commit organization

Each commit should represent a coherent logical change whenever practical.

Avoid combining unrelated functional changes, refactoring, formatting, dependency updates, and documentation changes into the same commit.

Before committing, review the staged changes and verify that they do not contain:

- Unrelated modifications.
- Temporary debugging code.
- Personal configuration.
- Credentials or confidential information.
- Local development artifacts.
- Unnecessary generated files.

Prefer a meaningful history over an arbitrary number of commits.

### Release automation

Conventional Commits provide structured information that can be used by automated tooling to:

- Generate changelogs.
- Classify changes.
- Prepare release notes.
- Identify breaking changes.
- Determine version increments.

When Semantic Versioning is applicable:

| Change | Version increment |
|---|---|
| `fix` | PATCH |
| `feat` | MINOR |
| Breaking change | MAJOR |

Other commit types do not inherently imply a version increment unless explicitly defined by the project's release configuration.

For projects in initial development (`0.x.y`), version increments and compatibility expectations may follow a separate documented release policy.

Commit messages should accurately describe changes rather than being manipulated to force a particular version increment.

### References

- [Conventional Commits 1.0.0](https://www.conventionalcommits.org/en/v1.0.0/)
- [Semantic Versioning 2.0.0](https://semver.org/)

## Pull requests

Use pull requests to propose changes to the project.

Keep each pull request focused on a single logical change whenever practical.

Large changes are sometimes necessary, but unrelated changes should generally be submitted separately.

### Before submitting

Review your own changes before requesting review from others.

Verify that:

- The contribution addresses the intended problem.
- The implementation fits the project's scope and architecture.
- Unrelated changes have been removed.
- Relevant tests have been added or updated.
- Appropriate development checks have been executed.
- Documentation has been updated where necessary.
- Security and privacy implications have been considered.
- New dependencies are justified.
- Licensing and copyright requirements are satisfied.
- Breaking changes are clearly identified.
- Generated files are consistent with their sources.
- Commit messages follow Conventional Commits.
- The contribution does not contain secrets or private information.

### Pull request description

Use the project's pull request template when available.

A useful pull request description should communicate:

- The problem being addressed.
- The proposed change.
- Why the chosen approach is appropriate.
- Relevant issues, discussions, or design decisions.
- Alternative approaches considered, when relevant.
- How the change was tested.
- Actual validation results.
- Compatibility implications.
- Security and privacy implications, when relevant.
- Known limitations.
- Areas that deserve particular reviewer attention.

Write for a reviewer who may not be familiar with the affected part of the codebase.

Keep the description self-contained and focused on information relevant to understanding and reviewing the change.

### Pull request titles

Pull request titles should be concise and descriptive.

Prefer titles that follow Conventional Commits, especially when the pull request may be squash-merged into a single commit.

The title should accurately represent the primary purpose of the contribution.

### Evidence and validation

Describe tests and observations that were actually performed.

Do not claim that a change was tested when it was not.

When applicable, provide:

- Relevant before-and-after behavior.
- Reproduction steps.
- Command output.
- Screenshots or recordings for visual changes.
- Benchmark results for performance changes.
- Relevant platform or environment details.

Avoid copying extensive automated test output that is already available through continuous integration unless it provides additional useful context.

### Related issues

Link relevant issues and discussions.

When a pull request resolves an issue completely, use the appropriate GitHub closing keyword.

For example:

```text
Fixes #123
```

When the contribution only addresses part of a larger issue, reference it without automatically closing it.

Do not create unnecessary issues solely to provide a reference for an otherwise straightforward contribution.

### Scope and reviewability

Avoid combining unrelated:

- Refactoring.
- Formatting changes.
- Dependency updates.
- Functional changes.
- Architectural changes.
- Documentation reorganizations.
- Tooling migrations.

When preparatory work is substantial, consider submitting it independently before the main contribution.

Reviewability is an important part of contribution quality.

### Draft pull requests

Use draft pull requests when:

- The implementation is incomplete.
- You are exploring an approach.
- You would benefit from early architectural feedback.
- Relevant validation has not yet been completed.

Clearly identify outstanding work and questions.

A draft pull request is an opportunity for collaboration, not a request for immediate merge.

## AI-assisted contributions

Artificial intelligence tools may be used to assist with development, documentation, testing, research, translation, and other contributions.

AI-assisted contributions are welcome, but they are subject to the same standards as any other contribution.

The contributor remains responsible for everything submitted under their identity.

### Human responsibility

Before submitting AI-generated or AI-assisted content:

- Review and understand the contribution.
- Verify that it solves the intended problem.
- Confirm that referenced APIs and behavior actually exist.
- Validate technical claims against appropriate sources.
- Run relevant tests and development checks.
- Evaluate security and privacy implications.
- Check for unnecessary complexity.
- Check for unnecessary dependencies.
- Verify licensing and provenance when relevant.
- Remove fabricated references and unsupported assumptions.

Contributors should be able to explain the relevant behavior, reasoning, and limitations of their submissions.

Using an AI tool does not transfer responsibility for the contribution to the tool or its provider.

### Disclosure

Disclose material use of AI assistance when it affects the authorship, implementation, documentation, or validation of a contribution.

Relevant forms of assistance may include:

- Understanding or investigating the codebase.
- Generating or modifying implementation code.
- Generating or modifying tests.
- Generating documentation.
- Producing technical proposals.
- Performing substantial automated refactoring.
- Generating issue or pull request descriptions.
- Substantially translating or editing contribution content.

The disclosure should describe the nature of the assistance and, when relevant, identify the tools used.

Routine spelling correction, editor completion, or minor language assistance does not need extensive disclosure.

The purpose of disclosure is transparency and reviewability, not stigmatization of AI-assisted development.

### Autonomous agents

Contributions produced by autonomous or semi-autonomous agents are subject to the same expectations.

A human contributor must take responsibility for the submission, understand its relevant contents, and remain available to address review feedback.

Do not submit autonomous agent output without meaningful human review.

Do not use automated agents to flood the project with issues, pull requests, comments, or speculative changes.

### Accuracy and verification

Do not submit:

- Fabricated test results.
- Invented APIs or configuration options.
- Nonexistent references.
- Unsupported security or performance claims.
- Hypothetical observations presented as facts.
- Large amounts of unreviewed generated code.
- Generated documentation that contradicts the implementation.
- Changes whose behavior the contributor cannot reasonably explain.

Claims about tests, benchmarks, or manual validation must be based on actions actually performed.

### Privacy and intellectual property

Do not provide sensitive project information, private vulnerability reports, credentials, confidential files, or personal information to external AI services without appropriate authorization.

Contributors are responsible for ensuring that generated or adapted material can legitimately be contributed under the project's licensing terms.

AI-generated content is not exempt from applicable copyright, attribution, or license compliance requirements.

### Review standards

AI-assisted contributions are evaluated according to their quality, correctness, usefulness, maintainability, and compliance with project policies.

They will not receive preferential or reduced review standards solely because of how they were produced.

Contributions that require disproportionate investigation because of unverified generated content may be declined.

## Licensing and attribution

Discreet FS is distributed under the GNU General Public License, version 3 or later (GPL-3.0-or-later), unless otherwise specified for individual files or components.

By submitting a contribution, you agree that it may be distributed under the applicable project or file license.

You retain copyright in your original contributions, subject to the permissions granted under the applicable license.

Do not submit material that you do not have the legal right to contribute.

### Third-party material

When adapting or incorporating material from another source:

- Verify license compatibility.
- Preserve required copyright notices.
- Preserve required attribution.
- Include required license information.
- Identify the original source when appropriate.
- Respect the conditions of the original license.

Publicly accessible material is not necessarily free to reuse.

The absence of an explicit copyright notice does not establish permission to redistribute a work.

### SPDX and REUSE

The project uses SPDX identifiers and the REUSE specification to maintain clear and machine-readable licensing information.

When creating, modifying, or importing files:

- Preserve existing copyright and license information.
- Add appropriate SPDX metadata when required.
- Update REUSE annotations when necessary.
- Preserve attribution for third-party material.
- Ensure applicable license texts are available in the repository.

A typical SPDX header may include:

```text
SPDX-FileCopyrightText: <year> <copyright holder>
SPDX-License-Identifier: GPL-3.0-or-later
```

Use the appropriate comment syntax for the file type.

Do not incorrectly attribute your own contributions to another copyright holder.

Do not remove or replace existing copyright notices without a legitimate reason.

When a file does not support suitable comments, use the project's established REUSE annotation mechanisms.

Run the license compliance check when modifying licensing information:

```bash
moon run discreetfs:license-check
```

For further information, see:

- [REUSE Specification](https://reuse.software/spec/)
- [SPDX License List](https://spdx.org/licenses/)
- [GNU General Public License](https://www.gnu.org/licenses/gpl-3.0.html)

## Review process

All contributions are subject to review.

The purpose of review is to improve the contribution and ensure that it is appropriate for the project.

Review may consider:

- Functional correctness.
- Project scope.
- Architectural consistency.
- Code readability.
- Maintainability.
- Test quality.
- Documentation.
- Performance.
- Security.
- Privacy.
- Accessibility.
- Compatibility.
- Licensing.
- Dependency costs.
- Long-term consequences.

Maintainers may request revisions, additional evidence, alternative implementations, or further discussion.

Technical disagreement is a normal part of collaborative software development.

Feedback should focus on the contribution, its consequences, and possible improvements rather than the contributor's identity, experience, or personal characteristics.

### Responding to feedback

When addressing review feedback:

- Consider the reasoning behind the request.
- Ask for clarification when necessary.
- Explain technical disagreements respectfully.
- Provide evidence when relevant.
- Update the contribution when appropriate.
- Identify limitations that prevent a requested change.

Do not treat every review suggestion as an unquestionable requirement.

Constructive discussion and justified alternatives are welcome.

However, maintainers retain responsibility for determining which changes are accepted into the project.

### Acceptance and rejection

Opening a pull request does not guarantee that it will be merged.

A contribution may be declined because of:

- Project scope or priorities.
- Technical constraints.
- Maintenance costs.
- Security or privacy concerns.
- Compatibility concerns.
- Architectural direction.
- Insufficient testing or documentation.
- Licensing incompatibility.
- Duplication of existing work.
- Availability of simpler alternatives.
- Disproportionate review or implementation complexity.

A declined contribution is not necessarily a judgment of the contributor's technical ability or intentions.

When practical, maintainers should explain the reasons for declining substantial contributions.

### Merge process

Maintainers determine the appropriate merge strategy according to the nature of the contribution and the project's repository configuration.

The resulting contribution history should remain meaningful and consistent with the project's commit conventions.

When using squash merges, the resulting commit message must follow Conventional Commits.

Do not rewrite published contribution history unnecessarily while a review is in progress.

When a history rewrite is necessary, take care to preserve attribution and avoid disrupting ongoing review.

### Response expectations

This project is maintained on a best-effort basis.

There are no guaranteed review times, merge deadlines, or implementation commitments.

Review availability depends on maintainer capacity, project priorities, contribution complexity, and the availability of relevant technical knowledge.

Reasonable follow-up is welcome, but avoid repeated requests for immediate review or unnecessary mentions.

## Maintainer responsibilities

Contribution standards should apply consistently to maintainers and external contributors.

Maintainers are encouraged to:

- Conduct development and technical discussions publicly whenever practical.
- Document significant architectural decisions.
- Explain important technical tradeoffs.
- Apply contribution standards consistently.
- Provide constructive and actionable feedback.
- Respect contributors' time and effort.
- Acknowledge meaningful contributions.
- Communicate significant compatibility changes.
- Avoid unnecessary barriers to participation.
- Consider the long-term interests of users and the project.

Maintainer status does not exempt a contribution from expectations concerning correctness, security, privacy, licensing, or maintainability.

Some matters, including undisclosed vulnerabilities, private information, and sensitive moderation concerns, may require confidential communication.

## Recognition

Contributions are appreciated regardless of their size or form.

Git history, issue discussions, pull requests, release notes, and other project records may be used to acknowledge contributors.

Required copyright notices and attribution must be preserved.

Contributors who responsibly report confirmed security vulnerabilities receive permanent acknowledgment according to the project's [Security Policy](SECURITY.md), unless they prefer to remain anonymous.

Financial compensation is not implied or guaranteed by submitting a contribution.

## Community conduct

Everyone participating in the project is expected to behave respectfully and constructively.

Disagreements about technical decisions, architecture, implementation, and project direction are welcome when expressed respectfully.

Harassment, discrimination, personal attacks, intimidation, and abusive behavior are not acceptable.

Participants are expected to follow the project's [Code of Conduct](CODE_OF_CONDUCT.md).

For further information:

- [Project README](../README.md)
- [Support Policy](SUPPORT.md)
- [Security Policy](SECURITY.md)
- [Code of Conduct](CODE_OF_CONDUCT.md)

Thank you for taking the time to contribute to Discreet FS.
