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

- Create a branch from the current `main`. Direct pushes to `main` are blocked.
- Keep the history linear: update your branch with `git rebase main`, not with a merge.
- Each commit contains one logical change and builds on its own.
- Write the commit subject in the imperative mood, in English, with at most 72 characters, for example `Add read timeout to serial requests`. Explain in the body why the change is necessary if the subject does not make it obvious.
- Do not add trailers or notes that attribute the change to AI tools.

## Pull requests

The `main` branch is protected by the repository ruleset `Protect main`. It enforces the following rules:

| Rule | Consequence |
| --- | --- |
| Pull request required | Every change reaches `main` through a pull request. |
| Approval by the code owner | Every pull request needs an approving review from the code owner defined in `.github/CODEOWNERS` (`@Vitnir`). |
| Stale approvals are dismissed | New commits after an approval require a new review. |
| Conversations must be resolved | Open review threads block the merge. |
| Linear history | Pull requests are merged by squash or rebase. Merge commits are rejected. |
| Force pushes and deletion blocked | `main` cannot be rewritten or deleted. |

GitHub does not allow authors to approve their own pull requests. Pull requests opened by the maintainer are therefore merged through the repository administrator bypass, which the ruleset grants for pull requests only. The maintainer reviews these changes against the same criteria before merging.

A pull request must:

- describe what changes and why,
- list how the change was verified, including hardware and operating system,
- update the documentation where behavior, configuration, commands or build steps change,
- pass the checklist in the pull request template.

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

## License

By submitting a contribution, you agree that it is licensed under the [Apache License 2.0](LICENSE), as described in section 5 of the license.
