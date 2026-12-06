# Contributing to BazecorTray

This document describes how changes reach the `main` branch and which quality requirements apply to code, documentation and pull requests. It applies to every contributor, including the maintainer.

## Before you start

Open an issue before working on a new feature or a change in behavior, and describe the problem you want to solve. This avoids work on changes that will not be accepted. Bug fixes and documentation corrections can be submitted directly as a pull request.

## Development setup

Build dependencies and build commands for each platform are listed in [Building and releasing](docs/building.md). Before submitting a pull request, run:

```bash
gofmt -l .
go vet ./...
go build -o bazecortray .
./bazecortray --check
```

`gofmt -l .` must print nothing. `--check` requires a connected Dygma keyboard. If your change affects the serial communication or the tray menu, test it with real hardware and state the keyboard model and operating system in the pull request.

## Branches and commits

Branch names and commit messages determine the version of the next release (see [Releases](#releases)). The `Conventions` check (`scripts/check-conventions.sh`) validates them in every pull request.

### Branch names

Create your branch from the current `main`. Direct pushes to `main` are blocked. Besides `main`, only these branch names are allowed:

| Branch | Content | Rule |
| --- | --- | --- |
| `fix/<name>` | Bug fixes, documentation, maintenance | Must not contain a breaking change |
| `feat/<name>` | New functionality | Must not contain a breaking change |
| `breaking/<name>` | Changes that are incompatible with the previous release | Must contain at least one breaking change |

`<name>` consists of lowercase letters, digits, `.`, `_` and `-`, for example `fix/serial-timeout`. The repository ruleset `Branch names` rejects the creation of other branches in this repository.

### Commit messages

Commit messages follow [Conventional Commits](https://www.conventionalcommits.org/en/v1.0.0/):

```text
<type>[(<scope>)][!]: <description>

[body]

[BREAKING CHANGE: <what changed and how to migrate>]
```

| Type | Use for | Release |
| --- | --- | --- |
| `fix` | Bug fixes | patch, for example `1.4.2` → `1.4.3` |
| `perf` | Performance improvements without behavior change | patch |
| `feat` | New functionality | minor, for example `1.4.2` → `1.5.0` |
| `refactor`, `style`, `docs`, `test`, `build`, `ci`, `chore`, `revert` | Changes that do not affect the shipped behavior; `style` is formatting only | none |

A `!` after the type or scope, or a `BREAKING CHANGE:` footer, marks a breaking change and results in a major release, for example `1.4.2` → `2.0.0`. Describe in the footer what users have to change.

- Write the description in the imperative mood, in English, in lowercase, without a trailing period, for example `fix(serial): retry when the port is busy`. The whole subject line has at most 72 characters.
- The pull request title follows the same format, because it becomes the commit message when a pull request is squashed.
- Each commit contains one logical change and builds on its own.
- Keep the history linear: update your branch with `git rebase main`, not with a merge.
- Do not add trailers or notes that attribute the change to AI tools.

## Pull requests

The `main` branch is protected by the repository ruleset `Protect main`. It enforces the following rules:

| Rule | Consequence |
| --- | --- |
| Pull request required | Every change reaches `main` through a pull request. |
| Status checks must pass | The `CI` workflow (conventions, `gofmt`, `go vet`, tests, `govulncheck`, SonarQube and the build for all targets) must succeed on the latest commit. |
| Approval by the code owner | Every pull request needs an approving review from the code owner defined in `.github/CODEOWNERS` (`@Vitnir`). |
| Stale approvals are dismissed | New commits after an approval require a new review. |
| Conversations must be resolved | Open review threads block the merge. |
| Linear history | Pull requests are merged by squash or rebase. Merge commits are rejected. |
| Force pushes and deletion blocked | `main` cannot be rewritten or deleted. |

The job `SonarQube` analyzes every pull request with SonarQube Cloud and fails if the quality gate fails. New code needs at least 80 % test coverage; see [Code analysis](docs/building.md#code-analysis).

GitHub does not allow authors to approve their own pull requests. Pull requests opened by the maintainer are therefore merged through the repository administrator bypass, which the ruleset grants for pull requests only. The maintainer reviews these changes against the same criteria before merging.

A pull request must:

- describe what changes and why,
- list how the change was verified, including hardware and operating system,
- update the documentation where behavior, configuration, commands or build steps change,
- pass the checklist in the pull request template.

### Pull requests from forks

Pull requests from forks are welcome. GitHub does not give workflows of these pull requests the permission that the SonarQube analysis needs, so the check `SonarQube` fails for them. All other checks run normally. After a first review, the maintainer pushes the commits of the pull request unchanged to a branch of this repository, for example:

```bash
gh pr checkout <number>
git push origin HEAD:refs/heads/fix/<name>
```

and opens a pull request from that branch, which references the original one. Authorship of the commits is preserved. The original pull request is closed once the new one is merged.

## Dependency updates

Dependabot checks the Go modules, the build tools in `tools/` and the GitHub Actions once a week and opens a pull request for each outdated dependency. The commit prefix decides about a release: updates of runtime dependencies use `fix(deps)` and produce a patch release, updates of build tools (`build(deps)`) and actions (`ci(deps)`) produce none. Dependabot pull requests use branch names starting with `dependabot/`; the `Conventions` check accepts them only from Dependabot. The `SonarQube` job is skipped for them, because GitHub grants Dependabot workflows no OIDC token; `govulncheck` and the build still run.

## Documentation

Documentation is part of a change and is reviewed with the same care as code. It is written in English and follows these rules:

- **Describe the current state.** If behavior changes, correct the existing description in the authoritative place. Mark planned changes and open questions so that readers can distinguish them from implemented behavior.
- **Verify every statement.** Check statements against the implementation, configuration and tests. Use the exact names of functions, configuration keys, commands and files, and test commands in the context in which readers use them.
- **Be precise.** Explain what triggers an error, how the system reacts and what the user observes. Claims such as "robust", "fast" or "efficient" require a verifiable measurement or reference.
- **Write plainly.** No marketing language, filler phrases, emojis or summaries that repeat the previous section. Use the same term for the same concept throughout.
- **Structure.** One H1 per document. Paragraphs for explanations, lists for separate items, numbered lists for ordered steps, tables for parameters and comparisons. Code blocks carry a language identifier.
- **Diagrams.** Use Mermaid only where a diagram answers a question better than text, and render it before submitting, for example with `mmdc -i diagram.mmd -o /tmp/diagram.svg`.

The existing documents in [`docs/`](docs/) show the expected level of detail.

## Use of AI tools

Contributors are responsible for every line they submit. Pull requests that were generated wholly or predominantly by AI tools are rejected. This includes code, documentation and pull request descriptions.

In particular, a pull request is closed without further review if it:

- contains code or documentation that the contributor cannot explain on request,
- describes behavior that the implementation does not have, or references functions, options or files that do not exist,
- was evidently not built or tested,
- consists of generic, verbose or filler text instead of concrete statements about this project.

Using tools for spelling, translation or code completion is acceptable as long as the contributor has written, understood and verified the result.

## Review criteria

The code owner reviews each pull request for:

- correctness on all supported platforms (Windows, macOS, Linux),
- idle resource usage: the tray application must not poll or use CPU while no menu entry is clicked,
- consistency with the existing structure of `main.go` and the documentation,
- compliance with the rules in this document.

## Releases

Releases are created automatically. After every merge to `main`, the `Release` workflow builds all targets. If the commits since the last release contain `fix`, `perf`, `feat` or a breaking change, it determines the next version according to the table in [Commit messages](#commit-messages), creates the tag `vX.Y.Z` and publishes a GitHub release with the archives, `checksums.txt` and release notes generated from the commit messages. Merges that contain only other commit types are built but not released. Details are described in [Building and releasing](docs/building.md#release-workflow).

## License

By submitting a contribution, you agree that it is licensed under the [Apache License 2.0](LICENSE), as described in section 5 of the license.
