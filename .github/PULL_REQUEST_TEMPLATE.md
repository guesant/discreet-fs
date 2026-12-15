<!--
Thank you for contributing to Discreet FS!

Before submitting:
- Read CONTRIBUTING.md.
- Follow Conventional Commits 1.0.0.
- Keep the contribution focused and reviewable.
- Use a draft pull request if the work is incomplete.

If this contribution addresses an undisclosed security vulnerability,
STOP and follow SECURITY.md instead.

Remove irrelevant optional sections before submitting.
-->

## Summary

<!--
Describe the problem being addressed, the proposed changes, and why
the chosen approach is appropriate.

Provide enough context for a reviewer who is unfamiliar with the
affected part of the codebase.
-->

## Related issues and discussions

<!--
Link relevant issues, discussions, proposals, or architectural decisions.

Use "Fixes #123" when this PR completely resolves an issue.
Use "Refs #123" when it only relates to or partially addresses an issue.

Write "N/A" if there are no related references.
-->

## Type of change

<!-- Select all applicable categories. -->

- [ ] Feature
- [ ] Bug fix
- [ ] Documentation
- [ ] Refactoring
- [ ] Performance improvement
- [ ] Testing
- [ ] Accessibility or usability
- [ ] Security or privacy hardening
- [ ] Dependency update
- [ ] Build, packaging, or distribution
- [ ] CI/CD or development tooling
- [ ] Maintenance

## Implementation and design

<!--
When relevant, explain:
- Important technical or architectural decisions.
- Alternatives considered and why they were rejected.
- Tradeoffs and implementation constraints.
- Changes to architectural boundaries or public interfaces.
- Reasons for introducing new dependencies or abstractions.

Avoid repeating information already evident from the diff.
-->

## Validation

<!--
Describe only checks, tests, and observations that were actually performed.

Include the relevant environment, commands, observed results,
and any limitations.

Do not present hypothetical or expected results as completed testing.
If something was not tested, explicitly state why.

Prefer linking to CI results rather than pasting extensive automated output.
-->

### Automated checks

<!-- Mark only checks that were actually executed and passed. -->

- [ ] Project checks
- [ ] Dependency and license verification
- [ ] Build
- [ ] License check (when applicable)
- [ ] Relevant tests

```bash
./dev-host.sh cmd:check
./dev-host.sh cmd:verify
./dev-host.sh build
./dev-host.sh cmd:license-check
```

<!-- Explain any failed, skipped, or unavailable checks. -->

### Manual testing

<!--
Describe the steps you actually performed and the observed behavior.

Include relevant operating system, architecture, configuration,
and affected components when applicable.

If manual testing was not performed or is not applicable, state why.
-->

## Evidence

<!--
Provide supporting evidence when applicable:
- Before-and-after behavior.
- Minimal reproduction examples.
- Relevant command output.
- Screenshots or recordings for visual changes.
- Benchmark results for performance changes.

For benchmarks, include the environment, workload, methodology,
and comparable before-and-after measurements.

Remove sensitive information before sharing any evidence.
-->

## Compatibility and breaking changes

<!--
Does this contribution affect existing users, configurations,
public commands, APIs, filesystem semantics, or stored data?
-->

- [ ] No known breaking changes.
- [ ] Contains breaking changes.

<!--
If this introduces a breaking change, describe:
- What changes and why.
- Who or what may be affected.
- Migration or recovery instructions.
- Compatibility and deprecation considerations.

Identify breaking changes according to Conventional Commits.
-->

## Security and privacy

<!--
Describe any relevant security or privacy implications, including:
- Filesystem permissions and access boundaries.
- User data and filesystem metadata.
- Logging and diagnostic information.
- Temporary files and resource cleanup.
- Network access, telemetry, or external services.
- Dependency and software supply chain risks.
- Changes to documented security or privacy guarantees.

Do not disclose undisclosed vulnerabilities here.
Follow SECURITY.md instead.

Write "N/A" if there are no relevant implications.
-->

## Dependencies

<!--
If dependencies were added, removed, or updated, explain:
- Why the change is necessary.
- Whether existing project capabilities could be used instead.
- Relevant license and security considerations.
- Runtime, build, portability, and maintenance implications.

Write "N/A" if dependencies are unaffected.
-->

## Documentation and release notes

<!--
Describe relevant documentation updates and user-facing changes.

When applicable, provide a concise release note explaining the change
from the user's perspective.

Include migration instructions for incompatible changes.
-->

## AI assistance

<!--
AI-assisted contributions are welcome.

The contributor remains responsible for the accuracy, correctness,
security, licensing, and maintainability of everything submitted.

Select all applicable options.
-->

- [ ] No material AI assistance was used.
- [ ] AI was used to investigate or understand the codebase.
- [ ] AI was used to generate or modify implementation code.
- [ ] AI was used to generate or modify tests.
- [ ] AI was used to generate or modify documentation or configuration.
- [ ] AI was used to draft, edit, or translate contribution content.
- [ ] An autonomous or semi-autonomous agent contributed to this change.

<!--
When applicable, identify the tools used and briefly describe
the nature and extent of their assistance.

Routine spelling correction, editor completion, and minor language
assistance do not require detailed disclosure.
-->

### Human responsibility

- [ ] I have reviewed and understand the changes submitted in this pull request.
- [ ] I take responsibility for this contribution and will address relevant review feedback.

## Notes for reviewers

<!--
Highlight anything that deserves particular attention, such as:
- Suggested review order.
- Complex or security-sensitive changes.
- Architectural decisions.
- Known limitations.
- Open questions.
- Areas where additional testing or feedback would be useful.
-->

## Checklist

<!--
Complete the applicable items before marking this pull request
as ready for review.

If an item is not applicable or cannot be completed,
explain the reason instead of marking it as completed.
-->

### General

- [ ] I have read the contribution guidelines.
- [ ] This contribution is focused on a coherent logical change.
- [ ] I have reviewed my own changes.
- [ ] Commit messages follow Conventional Commits 1.0.0.
- [ ] Unrelated modifications and temporary development artifacts have been removed.

### Quality and validation

- [ ] The changes follow the project's existing architecture and code conventions.
- [ ] Relevant tests have been added or updated.
- [ ] Appropriate formatting, linting, static analysis, and build checks pass.
- [ ] Validation results accurately describe checks that were actually performed.
- [ ] Known limitations and untested scenarios have been disclosed.

### Documentation and compatibility

- [ ] Relevant documentation has been updated.
- [ ] User-facing changes have been described.
- [ ] Breaking changes and migration requirements have been documented, when applicable.

### Security, privacy, and licensing

- [ ] Security and privacy implications have been considered.
- [ ] No credentials, secrets, personal information, or confidential data have been included.
- [ ] New dependencies are justified and license-compatible.
- [ ] Copyright notices, SPDX identifiers, and REUSE annotations are accurate.
- [ ] Third-party material has been properly attributed and licensed.
- [ ] Existing security and software supply chain safeguards have been preserved.

<!--
Thank you for taking the time to contribute to Discreet FS.
-->
