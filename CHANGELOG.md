# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

This file is not edited by hand. Every change writes its own fragment under
`.changes/unreleased/` with [chlog](https://github.com/luizjhonata/chlog), and a release compiles
the pending fragments into a version section here — so two branches each adding an entry no
longer touch the same lines, and a rebase that used to conflict on this file now conflicts on
nothing.

When a new release is proposed:

1. Create a new branch `bump/x.x.x` (this isn't a long-lived branch!!!);
2. The fragments pending under `.changes/unreleased/` are compiled into a version section by `chlog batch auto && chlog merge` (AutoBump does this for you — it reads the fragments directly);
3. Open a Pull Request with the bump version changes targeting the `main` branch;
4. When the Pull Request is merged, a new Git tag must be created using [GitHub environment](https://github.com/rios0rios0/gitforge/tags).

Releases to productive environments should run from a tagged version.
Exceptions are acceptable depending on the circumstances (critical bug fixes that can be cherry-picked, etc.).

## [Unreleased]

## [4.11.1] - 2026-12-30

### Changed

- changed the GitHub provider from `github.com/google/go-github/v93` to `github.com/google/go-github/v94`, adapting it to the by-value request body for pull request reviews
- changed the Go module `dario.cat/mergo` from `v1.0.2` to `v1.1.0`
- changed the Go modules `github.com/rios0rios0/testkit` from `v0.3.11` to `v0.4.0` and `gitlab.com/gitlab-org/api/client-go/v3` from `v3.70.1` to `v3.75.0`

### Fixed

- fixed changelog deduplication dropping distinct entries when one repeated shared words

## [4.11.0] - 2026-12-23

### Added

- added `.github/CODEOWNERS` naming `@rios0rios0` the code owner of every path, so the code-owner review the default branch requires needs the owner's approval

### Changed

- changed the Go module `gitlab.com/gitlab-org/api/client-go/v3` from `v3.69.0` to `v3.70.1`

## [4.10.0] - 2026-12-17

### Added

- added the optional `PullRequestAutoCompleter` interface, implemented on Azure DevOps: `EnableAutoComplete` sets a pull request to complete on its own once its required policies pass, as the identity the token authenticates as, with the merge strategy the target branch's merge-strategy policy allows (a requested strategy that policy forbids is refused), skipping the optional policies auto-complete would otherwise wait for, and refusing `WithBypassPolicy`; it reports `false` and changes nothing when auto-complete is already set

### Changed

- changed `EnableAutoComplete` on Azure DevOps to never override a person: it leaves alone a pull request whose history holds an `AutoCompleteUpdate` thread, which Azure DevOps writes each time auto-complete is set or cancelled, so a cancelled auto-complete stays cancelled however often a consumer asks again; it also refuses a pull request no required policy applies to yet, which auto-complete would complete at once
- changed the Go module `github.com/rios0rios0/testkit` from `v0.3.10` to `v0.3.11`
- changed the Go module `golang.org/x/crypto` from `v0.61.0` to `v0.62.0`
- changed the Go modules `github.com/go-git/go-git/v5` from `v5.19.4` to `v5.19.5` and `gitlab.com/gitlab-org/api/client-go/v3` from `v3.68.0` to `v3.69.0`

### Fixed

- fixed `PullRequestInput.AutoComplete` on Azure DevOps, which never set auto-complete: it sent the literal identity id `me`, which Azure DevOps refuses with an HTTP 400, set no merge strategy, and discarded the error, so the pull request was created without it and nothing said so; `CreatePullRequest` now sets it through `EnableAutoComplete` and logs a failure instead of hiding it

## [4.9.4] - 2026-12-15

### Changed

- changed the Go modules `github.com/rios0rios0/testkit` from `v0.3.9` to `v0.3.10`, `gitlab.com/gitlab-org/api/client-go/v3` from `v3.62.0` to `v3.68.0`, `golang.org/x/crypto` from `v0.60.0` to `v0.61.0`, `golang.org/x/mod` from `v0.43.0` to `v0.44.0` and `golang.org/x/net` from `v0.63.0` to `v0.65.0`
- changed the Go modules `golang.org/x/sys` from `v0.50.0` to `v0.51.0` and `golang.org/x/term` from `v0.48.0` to `v0.49.0`
- changed the Go version from `1.27.4` to `1.27.5`

### Fixed

- fixed GitHub discovery of a user's repositories with another account's token, such as a machine user's: it listed only the public repositories, so the private ones the owner shares with that account as a collaborator were skipped without an error; it now adds them from `/user/repos` and keeps the public-only listing when that call fails
- fixed GitHub discovery of a user's repositories with any token but the user's own: the public listing also returned the repositories the user only collaborates on, which other accounts own, as if they were the user's, so tools then failed to push to them on every run; it now keeps only the repositories the user owns
- fixed the `sast:semgrep` pipeline job failing on the `use-of-weak-rsa-key` finding, which the Semgrep Registry's `p/golang` pack now raises for any RSA key under 3072 bits: the SSH agent's `rsa-sha2-256` signing test now generates a 3072-bit key instead of a 2048-bit one

## [4.9.3] - 2026-12-08

### Changed

- changed the Go module `gitlab.com/gitlab-org/api/client-go/v3` from `v3.59.0` to `v3.62.0`
- changed the Go module `golang.org/x/crypto` from `v0.59.0` to `v0.60.0`
- changed the Go modules `github.com/go-git/go-git/v5` from `v5.19.3` to `v5.19.4` and `github.com/pjbgf/sha1cd` from `v0.7.0` to `v0.8.0`
- refreshed `.github/copilot-instructions.md`, `.github/skills/code-review/SKILL.md` and `AGENTS.md` to cover the `pkg/credentials` context, its test doubles and the forge URL helpers, and to note where the `make` targets come from
- updated the shared ignore rules of `rios0rios0/pipelines` in `.gitignore`

### Fixed

- fixed `ReclassifyEntriesByVerb` moving entries out of `### Security` when they start with a mapped verb such as "removed", which dropped the security classification from the release notes

## [4.9.2] - 2026-12-02

### Changed

- changed the Go module `gitlab.com/gitlab-org/api/client-go/v3` from `v3.56.1` to `v3.59.0`

### Removed

- removed the prohibited `unit` build tag from the 6 unit test files that still carried it, so a plain `go test ./...`, IDE runs and the linter now see all 254 tests (240 before), and fixed the 4 lint findings this made visible: a line rewrap, the SSH fallback test moved to the external test package, and a `paralleltest` note on the two tests that must stay sequential because they install the process-wide SSH host key hook

## [4.9.1] - 2026-11-25

### Changed

- changed the Go module `gitlab.com/gitlab-org/api/client-go/v3` from `v3.54.1` to `v3.56.1`

### Fixed

- fixed `TestExecCLIRunnerSignals` failing at random when the test signalled the stub CLI before its foreground `sleep` had started, which left the signal with the shell alone and its trap waiting out the sleep: the subshell that becomes `sleep` now writes the process ID the test waits for

## [4.9.0] - 2026-11-20

### Added

- added `HTTPURLHost`, `HTTPRemoteServiceType` and `VisualStudioOrganization` (`pkg/global/domain/helpers`): the host of an `http://` or `https://` remote, without user name or port; the forge whose own host it is, from the one table of forge hosts that the providers' `MatchesURL`, `GetServiceTypeByURL`, `ParseRemoteURL` and `ParsePullRequestURL` all ask; and the organization of a legacy `<org>.visualstudio.com` host
- added `OriginPushURL` (`pkg/git/infrastructure`), the URL a push to origin dials: the last of origin's URLs, which is its `pushurl` when one is set. Every push reads its URL through the same function, so a consumer that explains a failed push, such as autobump's SSH diagnostics, can use the URL that push dialed instead of copying the rule

### Changed

- changed the order of the GitHub token environment variables to `GH_TOKEN` before `GITHUB_TOKEN`, the precedence gh documents: when both are set to different tokens, `GH_TOKEN` now wins, as in gh, where `GITHUB_TOKEN` used to. `TokenEnvVars`, `TokenEnvHint` and the credential chain follow the new order

### Fixed

- corrected the README and the CLI resolver's documentation, which said `glab` has no command that prints a token: it has no `auth token` command, while `glab auth status --show-token` and `glab config get token` do print one. GitLab still has no CLI fallback
- fixed a forge CLI that kept running after the program asking it for a token was stopped with Ctrl-C, `SIGTERM` or a hangup: `ExecCLIRunner` starts the CLI in a process group of its own, which a terminal's interrupt does not reach, so the CLI outlived the program and its 30-second limit. On Unix, `SIGINT`, `SIGTERM` and `SIGHUP` are now relayed to the CLI's process group while it runs, and the first one is sent to the program again once the CLI has exited, so the program ends as it would have. A program with its own handler for the signal receives it twice
- fixed Azure DevOps remotes on `vs-ssh.visualstudio.com`, the SSH host of the legacy `<org>.visualstudio.com` addresses (`<org>@vs-ssh.visualstudio.com:v3/<org>/<project>/<repo>`), which no provider matched: the Azure DevOps provider's `MatchesURL` now takes them beside those of `ssh.dev.azure.com`, host aliases included, and `ParseRemoteURL` reads them, scp-like or `ssh://`, with the same `v3/<org>/<project>/<repo>` layout
- fixed the organization of the repositories Azure DevOps discovery lists from a legacy `https://<org>.visualstudio.com` address, which came back empty: the organization is now read from the host, and from the segment after `v3` of an SSH remote (`git@ssh.dev.azure.com:v3/<org>/...`, `<org>@vs-ssh.visualstudio.com:v3/<org>/...`)

### Security

- stopped handing the forge token variables to the CLIs the credential chain runs: `ExecCLIRunner` now withholds every variable of `TokenEnvVars` and gh's `GH_ENTERPRISE_TOKEN` and `GITHUB_ENTERPRISE_TOKEN`, and keeps the rest of the environment. `gh auth token` printed `GH_TOKEN` or `GITHUB_TOKEN` back, so a token the environment step declined, such as a GitHub Enterprise Server runner's, reached api.github.com through the CLI step; the CLI now reports only the login it stored itself
- stopped sending a `GH_TOKEN` or `GITHUB_TOKEN` from the environment to api.github.com while `GITHUB_SERVER_URL` names a host other than github.com or `GITHUB_API_URL` one other than api.github.com, as on a GitHub Enterprise Server or GHE.com (`*.ghe.com`) Actions runner, whose server issued the job's `GITHUB_TOKEN`, or while gh's `GH_HOST` names a GHE.com host, to which gh sends those tokens. A GitHub Enterprise Server host in `GH_HOST` keeps them, since gh sends it `GH_ENTERPRISE_TOKEN` instead. A value that cannot be read refuses the token too, and the refusal names the variable and the host, never the value. A GitHub Enterprise Server or GHE.com runner that sent a github.com token through this fallback must now configure it explicitly
- stopped taking an `http://` or `https://` remote for GitHub, GitLab, Azure DevOps, Codeberg, Bitbucket or AWS CodeCommit when its host merely contains the forge's name: `MatchesURL` and `GetServiceTypeByURL` matched a substring of the URL, so `https://github.com.example.net/...`, `https://notgithub.com/...`, a GitHub Enterprise host such as `https://github.company.com/...` or a self-managed `https://gitlab.company.com/...` was handed the github.com or gitlab.com token. An HTTP(S) remote now matches only on the forge's own hosts (`github.com`, `www.github.com`, `gitlab.com`, `www.gitlab.com`, `dev.azure.com`, an organization's `<org>.visualstudio.com`, which now matches Azure DevOps too, `codeberg.org`, `bitbucket.org`, `git-codecommit.<region>.amazonaws.com`), and SSH remotes keep matching by name, so host aliases such as `github.com-work` still resolve. `ParseRemoteURL` and `ParsePullRequestURL` now recognise an HTTP(S) URL's forge the same way, from the same table of hosts: a lookalike no longer parses as github.com, gitlab.com or dev.azure.com, which handed autoupdate's local mode and code-guru that forge's token, an organization's `https://<org>.visualstudio.com` remote and pull request now parse, and a refused remote is named without its user information

## [4.8.0] - 2026-11-20

### Added

- added `CheckGitLabTokenServer`, the credential chain's GitLab server check, for a GitLab token a consumer exports itself, and `GitLabCIServerHost` and `CheckGitLabCIJobTokenServer`, which judge a GitLab CI job's `CI_JOB_TOKEN` by the job's own `CI_SERVER_*` variables alone, so a self-managed runner's job token is never sent to gitlab.com

### Changed

- changed the Go module `gitlab.com/gitlab-org/api/client-go/v3` from `v3.53.0` to `v3.54.1`

### Deprecated

- deprecated `ResolveTokenFromEnv`, which makes none of the credential chain's checks before it returns an environment token; use `pkg/credentials`' `EnvCredentialResolver` or `NewDefaultCredentialResolver`

### Security

- stopped sending a `GITLAB_TOKEN` or `GL_TOKEN` from the environment to gitlab.com when another variable names a self-managed GitLab server: glab's `GITLAB_URI`, `GITLAB_API_HOST` and `GITLAB_REPO`, semantic-release's `GL_URL` and `GITLAB_URL`, Lerna's `GL_API_URL`, Terraform's `GITLAB_BASE_URL`, and a GitLab CI job's `CI_SERVER_URL`, `CI_SERVER_HOST`, `CI_SERVER_FQDN` and `CI_API_V4_URL`. Only `GITLAB_HOST` and `GL_HOST` were checked, so the token of a self-managed server reached gitlab.com. A value of the new variables that cannot be read refuses the token too, and a refusal no longer quotes the value, which can carry credentials. A self-managed GitLab CI runner that used a gitlab.com token through this fallback must now configure it explicitly

## [4.7.1] - 2026-11-19

### Fixed

- fixed `GetRemoteServiceType` naming the forge of whichever remote it read first in a repository with several, so a push to origin could be given another forge's token: it now reads origin's first URL, and the other remotes in name order when there is no origin
- fixed `ParseRemoteURL` misreading `ssh://` remotes: `ssh://git@ssh.dev.azure.com/v3/org/project/repo` came back with `v3` as the organization and `org` as the project, and a host followed by a port, such as `ssh://git@github.com:22/owner/repo.git` or GitLab's `ssh://git@altssh.gitlab.com:443/group/repo.git`, was rejected; every `ssh://[user@]host[:port]/path` remote of GitHub, GitLab and Azure DevOps now parses exactly like its scp-like `git@host:path` form
- fixed pushes choosing SSH or HTTPS from origin's first URL while go-git dialed its last one, its `pushurl` when one is set, which sent the forge token as HTTP Basic auth to whatever host a `pushurl` or a second `url` named: `PushWithTransportDetection`, `PushChangesSSH` and `PushChangesHTTPS` now classify and dial that push URL, passing it as `PushOptions.RemoteURL`, build the SSH agent fallback for it, and refuse HTTP credentials for a push URL whose host is not the host of origin's first URL, failing with an error that names both hosts
- fixed the README's Credentials section, which said the providers only call fixed hosts: Azure DevOps `DiscoverRepositories` and `ListOrganizationRepositories` send the token to the host of an organization value that begins with `https://`, so a consumer passes a bare organization name, or checks that the host is `dev.azure.com` or `<org>.visualstudio.com`, before handing such a value to discovery with a token the operator's own configuration did not supply

## [4.7.0] - 2026-11-19

### Added

- added `ServiceType.DisplayName()`, which names a forge as people write it (`GitHub`, `Azure DevOps`) while `%v` keeps printing the number, and `TokenEnvVars`, which lists the environment variables that can hold a forge's token
- added safeguards to the CLI credential fallback: the CLI runs from the home directory, or the filesystem root when there is none, never from the repository being processed; a timeout kills its whole process group; and a `GITLAB_TOKEN` or `GL_TOKEN` is not sent to gitlab.com while `GITLAB_HOST` or `GL_HOST` names another server
- added the `pkg/credentials` bounded context, which resolves a forge token from its environment variables and then from the forge's own CLI (`gh auth token --hostname github.com` for GitHub, `az account get-access-token` for Azure DevOps, scoped to the organization's Microsoft Entra tenant), so consumers no longer need a separately exported token when the user is already signed in; the chain moved here from dev-toolkit, without its `glab auth token` fallback, a command glab does not have

### Changed

- changed the Go modules `gitlab.com/gitlab-org/api/client-go/v3` from `v3.52.0` to `v3.53.0` and `golang.org/x/net` from `v0.62.0` to `v0.63.0`

## [4.6.0] - 2026-11-17

### Added

- added `InstallSSHTransportWith` and `SSHTransportOptions`, whose `MissingKeyRemedy` lets a consumer append its own way to provide a key to the warning the SSH transport logs when `IdentitiesOnly` leaves a host alias no key to offer

### Fixed

- fixed `NewSSHAgentAuthFromSocket` asking an SSH agent up to twice more for its keys after the agent refused to list them and then closed the connection, as if a relay had dropped the connection before the agent answered

## [4.5.0] - 2026-11-17

### Added

- added `InstallSSHTransport`, which makes every go-git SSH connection honour `ssh_config` host aliases (`HostName`, `Port`, `IdentityFile`, `IdentitiesOnly`, and under WSL the Windows profile's `.ssh/config` when git runs `ssh.exe`), verify hosts against the `known_hosts` files discovered on the host, including the Windows profiles' under WSL, and negotiate only the host key types they record, so a host recorded with its Ed25519 key no longer fails with `knownhosts: key mismatch`
- added `NewSSHAgentAuthFromSocket`, `DetectSSHAgentSockets`, `KnownHostsCallback`, `SSHHostKeyCallback`, `RunningUnderWSL` and `SSHConfigSearchDescription` for consumers that build their own SSH auth methods and error messages; the agent auth method signs over connections of its own and retries a listing a relay dropped

### Changed

- changed the Go modules `github.com/rios0rios0/testkit` from `v0.3.8` to `v0.3.9`, `github.com/sergi/go-diff` from `v1.4.0` to `v1.4.5` and `gitlab.com/gitlab-org/api/client-go/v3` from `v3.51.0` to `v3.52.0`

## [4.4.0] - 2026-11-16

### Added

- added the optional `OpenPullRequestFinder` interface, implemented by GitHub and Azure DevOps, which returns the open pull request of a source branch where `PullRequestExists` only reports that one exists
- added the optional `OrganizationRepositoryLister` interface and its Azure DevOps implementation, which lists a whole organization in one organization-level call and fails instead of skipping a project it cannot read

### Changed

- logged a warning when Azure DevOps discovery skips a project whose repositories cannot be listed, instead of skipping it silently

### Fixed

- reported Azure DevOps forks, and disabled or under-maintenance repositories, in discovery through `IsFork` and the new `IsDisabled` field, so `exclude_forks` now works there; GitHub fills `IsDisabled` too

## [4.3.4] - 2026-11-16

### Fixed

- fixed `GetPullRequestFiles` listing only the first deleted file of a pull request, with an empty `Path`, when the changes listing names a deleted file only by its original path: every deleted file is now listed under that path, so `GetPullRequestDiff` builds a diff for each of them and an inline comment on one finds its change

## [4.3.3] - 2026-11-16

### Changed

- changed the Go module `github.com/spf13/pflag` from `v1.0.10` to `v1.1.0`
- changed the Go module `golang.org/x/crypto` from `v0.58.0` to `v0.59.0`
- changed the Go modules `github.com/rios0rios0/testkit` from `v0.3.7` to `v0.3.8` and `gitlab.com/gitlab-org/api/client-go/v3` from `v3.42.0` to `v3.51.0`
- changed the Go modules `golang.org/x/mod` from `v0.42.0` to `v0.43.0`, `golang.org/x/oauth2` from `v0.37.0` to `v0.38.0`, `golang.org/x/sys` from `v0.49.0` to `v0.50.0` and `golang.org/x/term` from `v0.47.0` to `v0.48.0`
- changed the Go version from `1.27.3` to `1.27.4`

## [4.3.2] - 2026-11-04

### Changed

- changed the GitHub provider from `github.com/google/go-github/v66` to `github.com/google/go-github/v93`, adapting it to the client options constructor and the by-value request bodies for commits, references, pull requests and issue comments
- changed the Go module `github.com/rios0rios0/testkit` from `v0.3.6` to `v0.3.7`
- changed the Go module `gitlab.com/gitlab-org/api/client-go/v3` from `v3.30.1` to `v3.42.0`
- changed the Go module `go.yaml.in/yaml/v3` from `v3.0.5` to `v3.0.6`
- changed the Go module `golang.org/x/net` from `v0.61.0` to `v0.62.0`
- changed the imports and the module requirement of `gitlab.com/gitlab-org/api/client-go` to `gitlab.com/gitlab-org/api/client-go/v3`
- moved the agent instructions from `CLAUDE.md` to `AGENTS.md`, keeping a `CLAUDE.md` that imports it, and refreshed `AGENTS.md`, `.github/copilot-instructions.md`, the `code-review` skill, `README.md` and `CONTRIBUTING.md` to replace the nonexistent `SetAdapterFinder` with `SetDefaultSSHHostKeyCallback`, note that a bare `go test` skips `//go:build unit` files, and correct the architecture tree, test-package and guide-link drift

## [4.3.1] - 2026-10-20

### Changed

- changed `CLAUDE.md`, the Copilot instructions and the code-review skill to list the SAST suite `make sast` runs today (CodeQL, Semgrep, Hadolint, ShellCheck, Gitleaks) and its suppression files, dropping Trivy, which the pipelines no longer run

### Fixed

- fixed the Codeberg `ListFiles` reading only the first page of the Forgejo tree listing, which pages at 1000 entries by default: it now reads every page, the later ones from the commit the first page reported, until it holds `total_count` entries or `truncated` comes back unset, and fails with an error instead of a partial list when a page brings no entry not already read
- fixed the Codeberg repository discovery, `GetTags` and the open pull request lookup behind `PullRequestExists` and `ClosePullRequest` paging forever on a server that ignores `page`: they now share one walk that ends, with a warning, at the first full page that brings nothing not already read, the same guard the Azure DevOps listings carry
- fixed the GitHub `GetPullRequestCheckStatus` judging a commit on the first page of its check suites only, 30 by default, so a failing suite past that page let the commit pass: it now reads every page, 100 suites at a time, and fails with an error instead of a verdict when a page brings no suite not already read
- fixed the GitHub `ListFiles` returning a silently partial list for a repository whose recursive tree GitHub truncates past 100,000 entries or 7 MB: a truncated listing is now replaced by a walk of the tree one level at a time from the root tree it reported, and a level that is itself truncated, a tree that contains one of its own ancestors or a level that cannot be read is an error instead of a partial list

## [4.3.0] - 2026-10-20

### Added

- added `SetDefaultSSHHostKeyCallback`, which lets a consumer hand its own known_hosts discovery — autobump reading the Windows profiles' known_hosts under WSL, for example — to the default SSH agent fallback that `PushChangesSSH` and the remote reference listing use, so the fallback no longer fails with "unable to find any valid known_hosts file" on hosts whose known_hosts go-git cannot find on its own

### Changed

- changed the Go modules `github.com/Microsoft/go-winio` from `v0.6.3` to `v0.6.4` and `github.com/rios0rios0/testkit` from `v0.3.5` to `v0.3.6`
- changed the Go version from `1.27.2` to `1.27.3`

### Fixed

- fixed `CreateAndSwitchBranch` discarding the local changes of the working tree and deleting every untracked and ignored file in it, such as an operator's `.env` or build output: it forced a go-git checkout, which resets the working tree hard even when the new branch points at the commit HEAD is on; it now points HEAD at the new branch and leaves the index and the working tree as they are, as `git switch -c` does, and checks any other commit out without forcing, so local changes in the way stop the switch, with HEAD and the branches left as they were, instead of being lost
- fixed `GetLatestTag` returning whichever tag the repository listed last rather than the highest version, returning a nil version for a tag that is not a semantic version, which callers printed as `<nil>`, and failing on annotated tags: it now returns the highest semantic version tag, ignores the others, and reads the commit date of an annotated tag; the new-project warning also reads correctly now
- fixed `PushChangesSSH` reporting only the default SSH agent fallback's failure when every explicitly provided auth method had already failed, which masked the credential error the operator actually had to fix
- fixed the Azure DevOps `GetPullRequestFiles`, and the `GetPullRequestDiff` built on it, returning only the first 100 changed files of a pull request, the page Azure DevOps serves when no `$top` is sent, which also posted an inline comment on any later file without its `changeTrackingId`: the changes of an iteration are now read through one walk that follows the `nextSkip`/`nextTop` cursor the endpoint returns, lists a file served on two pages once, and stops at a page that adds nothing new, while the `changeTrackingId` lookup stops at the page that holds its file
- fixed the Azure DevOps `ListOpenPullRequests` returning only the single page Azure DevOps serves when no `$top` is sent, so a repository with more active pull requests silently lost the rest and any pull request past that page looked closed to a caller looking it up by ID: it now pages through every active pull request with an explicit `$top` and `$skip`, lists a pull request that a mid-walk change shifts onto two pages only once, and stops at a page that adds nothing new instead of requesting it forever
- fixed the CI style check failing on golangci-lint paralleltest findings by adding t.Parallel() to the GitOperations tests and their subtests in pkg/git/infrastructure/operations_test.go, which were written without it
- silenced the `avoid-ssh-insecure-ignore-host-key` semgrep finding on the error-unmasking test fixture, which disables host key verification for an auth method that fails before any key exchange is attempted, against a closed localhost port

## [4.2.11] - 2026-10-14

### Changed

- changed the Go module `github.com/rios0rios0/testkit` from `v0.3.4` to `v0.3.5`
- changed the Go modules `github.com/Microsoft/go-winio` from `v0.6.2` to `v0.6.3` and `golang.org/x/net` from `v0.59.0` to `v0.61.0`
- changed the Go modules `golang.org/x/crypto` from `v0.57.0` to `v0.58.0`, `golang.org/x/mod` from `v0.41.0` to `v0.42.0`, `golang.org/x/sys` from `v0.48.0` to `v0.49.0` and `golang.org/x/term` from `v0.46.0` to `v0.47.0`
- changed the Go version from `1.27.1` to `1.27.2`

## [4.2.10] - 2026-10-06

### Fixed

- fixed the module path to `github.com/rios0rios0/gitforge/v4`: Go requires a module released at v2 or later to carry its major version in its path, so it rejected every v2, v3 and v4 tag and `go get` resolved the library no further than `v1.0.0`, leaving every consumer on a pseudo-version; import the packages from `github.com/rios0rios0/gitforge/v4/...` from this release on

## [4.2.9] - 2026-10-06

### Changed

- changed the Go module dependencies to their latest versions

### Fixed

- fixed `DeduplicateEntries` dropping a statement whose words a longer statement about other libraries happened to contain, such as a one-library dependency bump next to a line naming that library and another: two entries are now compared word by word only when they name the same backticked identifiers, versions aside
- fixed `InsertChangelogEntry` inserting a new entry between a wrapped bullet and its continuation line, which glued the tail of the bullet above onto the new entry: the bullet list now runs to the last line of its last bullet, continuation lines indented or not and `* ` bullets included

## [4.2.8] - 2026-09-30

### Changed

- changed the Go module dependencies to their latest versions

### Fixed

- fixed `Changelog.IsUnreleasedEmpty` failing with `error parsing version` on changelogs whose release headings are not SemVer, such as the four-segment `X.Y.Z.N` versions of autobump's `fork-dot` mode, where it stopped every release before the fork-aware version calculation ran. It parsed every heading only to find where `[Unreleased]` ends; it now ends the section at the next `## [x]` heading without parsing it, which also stops entries under a `v`-prefixed heading such as `## [v1.2.0]` from counting as unreleased

## [4.2.7] - 2026-09-09

### Changed

- changed the Go module dependencies to their latest versions

## [4.2.6] - 2026-09-08

### Changed

- changed both `chlog new` examples in the AI-assistant instruction block of `CLAUDE.md` and `.github/copilot-instructions.md` to `--body '<past-tense description>'`: changelog bodies here are written in simple past tense, and the body is single-quoted because it carries backticks that a double-quoted shell argument would command-substitute, and added the line telling the reader to write an apostrophe inside the single-quoted body as `'\''`, since bodies here carry possessives, and switched the 4 other hand-written `chlog new` examples in `CONTRIBUTING.md`, `.github/pull_request_template.md`, `.github/pull_request_template/default.md`, and `.github/skills/code-review/SKILL.md` to the same single-quoted body argument
- refreshed `.github/copilot-instructions.md` to reflect the Go `1.27.1` version

### Fixed

- regenerated 1 hand-written changelog fragment with `chlog new`, keeping its kind and body, so the filename prefix and the `time` field come from chlog's own clock like every other fragment's

## [4.2.5] - 2026-09-07

### Fixed

- declared `**/*_test.go` and `**/test/**` as test sources in `.sonarcloud.properties`, so SonarCloud Automatic Analysis no longer indexes them as production code and duplicated test setup stops failing the "Duplication on New Code" quality gate

## [4.2.4] - 2026-09-03

### Changed

- changed the Go module dependencies to their latest versions

## [4.2.3] - 2026-09-02

### Changed

- changed the Go version to `1.27.1` and updated all module dependencies

## [4.2.2] - 2026-09-01

### Changed

- refreshed `CLAUDE.md` and `.github/copilot-instructions.md` to list `code-guru` and `dev-toolkit` as consumers and to document the `FindGlobalConfigFile` helper

## [4.2.1] - 2026-08-29

### Changed

- changed the Go module dependencies to their latest versions

## [4.2.0] - 2026-08-28

### Added

- added `FindGlobalConfigFile`, a config lookup that searches only the user's home directory, for the configuration that belongs to the operator rather than to whatever directory they are standing in. `FindConfigFile` searches the working directory first, and a tool that acts *on* a repository normally runs with that repository as the working directory -- so when the repository carries its own `.<app>.yaml` for per-project overrides, the operator's configuration is never reached. Nothing about that looks wrong: the project file's own settings still apply, and only the settings a tool honours exclusively from the operator's configuration go missing, silently and with no error to notice. `FindConfigFile` is unchanged, so callers that want the old order keep it; callers should fall back to it when the new function reports `ErrConfigFileNotFound`, because an operator with no home configuration has no operator-level settings to lose

### Changed

- changed the Claude workflows to call the reusable workflows in `rios0rios0/pipelines` instead of `rios0rios0/.github`, which is where every other reusable workflow and composite action already lives, and renamed them to `claude-review.yaml` and `claude-mention.yaml`, matching the `reusable-claude-review.yaml` / `reusable-claude-mention.yaml` definitions they call
- changed the Go module dependencies to their latest versions

### Fixed

- restored the `.changes/unreleased/` directory with a `.gitkeep`, so the release tooling keeps recognising this project as [chlog](https://github.com/luizjhonata/chlog)-based after a release consumes the last fragment. Git tracks files rather than directories, so the bump commit that removed the final fragment removed the directory too, and the next run read the empty `[Unreleased]` section as "nothing to release"
- restored the `id-token: write` permission on both Claude workflow callers. Without it the caller grants less than the reusable workflow declares, which GitHub rejects before the job starts -- runs ended in `startup_failure`. The action needs the scope because `setupGitHubToken()` exchanges a GitHub OIDC token for the GitHub App token it posts with, unless a `github_token` is passed explicitly.

### Removed

- removed the unused `id-token: write` permission from the Claude workflow callers, and changed `claude-review.yaml`'s display name to `Claude Review` so it matches its file name and its `Claude Mention` sibling. `anthropics/claude-code-action` needs `id-token: write` only for workload identity federation or the Bedrock / Vertex / Foundry OIDC paths; these authenticate with `claude_code_oauth_token`, so the scope allowed minting OIDC tokens for any audience without ever being used.

## [4.1.0] - 2026-08-26

### Added

- added a tailored `code-review` skill under `.github/skills/` so GitHub Copilot reviews changes against the [rios0rios0/guide](https://github.com/rios0rios0/guide/wiki) standards and this repository's own load-bearing invariants

### Changed

- changed the changelog to [chlog](https://github.com/luizjhonata/chlog) fragments: a change now writes its own YAML file under `.changes/unreleased/` through `chlog new --kind <Kind> --body "..."`, and `CHANGELOG.md` is GENERATED from them at release time by `chlog batch auto && chlog merge`. That is the one thing a single shared file cannot do — two branches each adding an entry no longer touch the same lines, so a rebase that used to conflict on `CHANGELOG.md` now conflicts on nothing. The `[Unreleased]` section was empty, so nothing had to be carried across. AutoBump already reads the fragments directly, so the release flow is unchanged.
- changed the Go module dependencies to their latest versions

### Fixed

- corrected the Go prerequisite in `CONTRIBUTING.md` to 1.27+, matching the version `go.mod` requires
- fixed the `main` pipeline, which every repository's `sast:gitleaks` job had been failing since the code-review skill landed: the skill's own security bullet listed credential prefixes verbatim to warn against writing them, and the scanner's second pass matches those prefixes on their own, so the warning tripped the rule it was describing. The bullet now names the vendors instead, and the commit that carried the original wording is allowlisted by fingerprint in `.gitleaksignore`, because the scan walks the whole history reachable from `HEAD` and no edit at the tip can clear a past commit. No credential was ever committed.
- pointed the pull request checklist at `make lint`, `make test` and `make sast` instead of `go test`, which skips the suites behind the `unit` build tag and runs neither the linter nor the SAST suite

## [4.0.11] - 2026-08-25

### Changed

- changed the Go module dependencies to their latest versions

## [4.0.10] - 2026-08-24

### Changed

- changed struct literals and `errors.As` calls to the Go 1.27 forms required by the `modernize` linter
- changed the Go module dependencies to their latest versions
- changed the Go version to `1.27.0` and updated all module dependencies
- refreshed `.github/copilot-instructions.md` to reflect the Go `1.27.0` upgrade

### Fixed

- fixed `make test` and `make sast` leaving generated reports (`reports/`, `coverage.txt`, `coverage.xml`, `cobertura.xml`, `junit.xml`) as untracked files by adding them to `.gitignore`

## [4.0.9] - 2026-08-17

### Changed

- changed the Go module dependencies to their latest versions

## [4.0.8] - 2026-08-16

### Changed

- changed the Go module dependencies to their latest versions

## [4.0.7] - 2026-08-15

### Changed

- changed the Go version to `1.26.6` and updated all module dependencies

## [4.0.6] - 2026-08-13

### Changed

- changed the Go module dependencies to their latest versions

## [4.0.5] - 2026-08-12

### Changed

- changed the Go module dependencies to their latest versions

## [4.0.4] - 2026-08-11

### Changed

- changed the Go module dependencies to their latest versions

## [4.0.3] - 2026-08-07

### Changed

- changed the Go module dependencies to their latest versions

## [4.0.2] - 2026-07-31

### Fixed

- fixed the Azure DevOps provider reporting a rejected personal access token as `invalid character '<' looking for beginning of value`. Azure DevOps does not answer an unauthenticated REST call with `401`: it redirects to a sign-in page, and that page is served as `203 Non-Authoritative Information`, which sits inside the 2xx success window. The HTML body therefore passed the status check and reached the JSON parser, turning every credential problem into a parse error. The provider no longer follows those redirects, recognizes the sign-in page, and returns `ErrAuthentication` so callers can match it with `errors.Is`

## [4.0.1] - 2026-07-30

### Changed

- changed the Go module dependencies to their latest versions

## [4.0.0] - 2026-07-27

### Added

- added `ClosePullRequest` to the `ForgeProvider` contract so callers can close (or, on Azure DevOps, abandon) the open pull request belonging to a source branch. It reports whether a pull request was actually closed, so "no open pull request for this branch" is a no-op rather than an error, and it never deletes the source branch. Implemented for GitHub, GitLab, Azure DevOps, and Codeberg
- added a `WithDeleteSourceBranch` merge option so callers can ask `MergePullRequest` to remove a pull request's source branch after a successful merge; on Azure DevOps it drives the `completionOptions.deleteSourceBranch` flag on the completion call, and on GitHub — whose merge endpoint never deletes the head branch — the provider reads the head ref before merging and issues a follow-up ref deletion afterwards. Branch deletion is best-effort cleanup: it never fails an otherwise-successful merge, and a head branch that lives in a fork the token cannot write to is left untouched
- added support for remotes living on the local filesystem (`file://` URLs and absolute paths) to `PushWithTransportDetection`, which previously rejected them as an unsupported scheme. Local remotes need no transport authentication, and supporting them lets the branch helpers be tested against a real bare repository instead of only asserting on error messages. Malformed remote URLs still fail with the unsupported-scheme error
- added the `ListRemoteBranches`, `DeleteRemoteBranch`, and `DeleteLocalBranch` git helpers. `ListRemoteBranches` queries the origin remote directly, so it reflects server state even when the local clone is stale, and `DeleteRemoteBranch` removes a branch by pushing an empty source to its ref. `DeleteLocalBranch` is the companion the remote delete needs: deleting a branch on the remote leaves the local branch in place, and because `CheckBranchExists` reports a branch as existing when it finds either one, a caller that deleted a branch remotely would still be told it exists and would never recreate it. It leaves a missing branch and the checked-out branch alone

### Changed

- **BREAKING CHANGE:** added `ClosePullRequest` to the `ForgeProvider` interface. Consumers that only call providers (autobump, autoupdate) are unaffected, but any code implementing `ForgeProvider` outside this repository must add the new method
- changed the Azure DevOps `MergePullRequest` completion call to send `deleteSourceBranch` from the resolved
- changed the Go module dependencies to their latest versions merge options instead of a hardcoded `false`, so the new `WithDeleteSourceBranch` option is honoured
- refreshed `.github/copilot-instructions.md` to document the new `ForgeProvider.ClosePullRequest` method, the `ListRemoteBranches`/`DeleteRemoteBranch`/`DeleteLocalBranch`/`CheckBranchExists` git helpers, `file://` remote support in `PushWithTransportDetection`, and the presence of Codeberg tests

## [3.0.8] - 2026-07-22

### Changed

- refreshed `.github/copilot-instructions.md` to drop a stale `pkg/git/infrastructure/helpers/ssh.go` entry from the repository-structure tree; that file no longer exists (only `gitconfig.go` remains)

## [3.0.7] - 2026-07-14

### Changed

- changed the Go module dependencies to their latest versions

### Fixed

- fixed the `sast:gitleaks` pipeline job failing on every `main` build by allowlisting six false positives in a new `.gitleaksignore`: the provider builds an authenticated clone URL from the token it holds at runtime, and the tests assert on that builder with a placeholder, so no credential is committed

## [3.0.6] - 2026-07-13

### Changed

- changed the Go module dependencies to their latest versions
- refreshed `.github/copilot-instructions.md` to reflect the current Go version (`1.26.5`)

## [3.0.5] - 2026-07-10

### Changed

- changed the Go version to `1.26.5` and updated all module dependencies

## [3.0.4] - 2026-07-02

### Changed

- changed the Go module dependencies to their latest versions

### Security

- replaced `secrets: inherit` with an explicit `CLAUDE_CODE_OAUTH_TOKEN` pass-through in the Claude Code workflows to satisfy the `secrets-inherit` least-privilege check

## [3.0.3] - 2026-06-24

### Changed

- changed the Go module dependencies to their latest versions

## [3.0.2] - 2026-06-22

### Changed

- refreshed `.github/copilot-instructions.md` to add `resolve_signer.go`/`resolve_signer_test.go`, `operations_push_test.go`, and `provider_registry_test.go` to the repository structure tree

## [3.0.1] - 2026-06-18

### Changed

- changed the Go module dependencies to their latest versions

## [3.0.0] - 2026-06-09

### Added

- added `ReviewProvider.ReplyToThread(ctx, repo, prID, threadID, body)` so callers can append a comment to an EXISTING pull request thread (a nested reply) instead of opening a new same-line thread that fragments the discussion. The Azure DevOps provider POSTs to the thread's `/comments` collection with no `threadContext`, so the comment nests in the existing conversation rather than anchoring a brand-new thread; the GitHub provider replies to the thread's root review comment via `CreateCommentInReplyTo` (on GitHub `PullRequestComment.ThreadID` carries the root comment's id). Callers must source `threadID` from `PullRequestComment.ThreadID` (e.g. via `ListPullRequestComments`), not from the review id returned by `PostPullRequestThreadComment` on GitHub, which the reply API rejects with HTTP 422/404. Lets `code-guru`'s `@code-guru` re-review post its per-thread verdict nested under the author's reply — behaving like a human reviewer — instead of as a confusing parallel comment on the same line. Pinned by provider-level `httptest` tests asserting the ADO reply carries no `threadContext` and the GitHub reply carries `in_reply_to=<root comment id>`

### Changed

- **BREAKING CHANGE:** `ReviewProvider` gained a `ReplyToThread` method. Downstream types that implement `ReviewProvider` (custom providers, wrappers, mocks) MUST add this method to compile against this version
- changed the Go module dependencies to their latest versions
- refreshed `CLAUDE.md` and `.github/copilot-instructions.md` to correct the provider interface hierarchy — GitLab implements `ForgeProvider`, `FileAccessProvider`, and `LocalGitAuthProvider` but not `ReviewProvider` (only GitHub and Azure DevOps do); also fixed the `//go:build unit` testing note in `CLAUDE.md` (not all test files carry the tag) and documented the new `ReplyToThread` method in `.github/copilot-instructions.md`

## [2.0.5] - 2026-06-03

### Changed

- changed the Go version to `1.26.4` and updated all module dependencies

## [2.0.4] - 2026-05-25

### Changed

- refreshed `.github/copilot-instructions.md` to add missing `FileAccessProvider` to Codeberg's interface list and align `go test` guidance with `CLAUDE.md`

## [2.0.3] - 2026-05-22

### Changed

- changed the Go module dependencies to their latest versions

## [2.0.2] - 2026-05-20

### Changed

- changed the Go module dependencies to their latest versions

## [2.0.1] - 2026-05-19

### Changed

- changed the Go module dependencies to their latest versions
- refreshed `CLAUDE.md` and `.github/copilot-instructions.md` to document Codeberg's `FileAccessProvider` implementation, new `ReviewProvider` methods (`SubmitPullRequestReview`, `ListPullRequestComments`, `UpdatePullRequestThreadStatus`, `GetPullRequestStatus`), new entity types (`PullRequestComment`, `ReviewVerdict`, `ReviewSubmission`, `CommentOption`, `MergeOption`), `PullRequestDetail.IsDraft`, config helpers (`ResolveTokenFromEnv`, `TokenEnvHint`), and Go 1.26.3

## [2.0.0] - 2026-05-08

### Added

- added `"rebaseMerge"` to the Azure DevOps `MergePullRequest` strategy map (previously only `"squash"`, `"merge"`, `"rebase"` were honoured). Surfaced live by an internal repo whose `Require a merge strategy` branch policy on `main` had `allowRebaseMerge: true` as the only allowed strategy — every `MergePullRequest` call against that repo was rejected with `GitPullRequestUpdateRejectedByPolicyException` because no string in the existing map produced the policy-compliant integer. The new entry maps to `4` (`adoMergeStrategyRebaseMerge`), the `GitPullRequestMergeStrategy` value documented in the [ADO REST update endpoint](https://learn.microsoft.com/en-us/rest/api/azure/devops/git/pull-requests/update). Pinned by a new `TestMapADOMergeStrategy` table covering every supported string plus the empty / unknown fallback to `squash`
- added `entities.MergeOption` functional-options type plus `entities.WithBypassPolicy(reason)` so callers can ask `MergePullRequest` to bypass branch policies on completion. The Azure DevOps provider sets `completionOptions.bypassPolicy=true` and forwards `bypassReason` so the action is recorded in the ADO audit trail; an empty reason falls back to the literal `"bypass"` because ADO rejects an empty audit string. The GitHub provider silently ignores the option (branch-protection bypass on GitHub is governed by the authenticated user's permission model, not a per-call flag, so callers wanting bypass on GitHub must mint a PAT with the right permissions). Surfaced live on `code-guru` where `Required reviewers` policies were rejecting trivial-detector auto-merges with `GitPullRequestUpdateRejectedByPolicyException` — the new option lets the bot self-merge per operator opt-in. Pinned by `TestResolveMergeOptions` covering the disabled default, the enabled-with-reason path, the empty-reason fallback, and a defensive nil-option entry, plus provider-level `httptest` rows asserting the Azure DevOps PATCH body carries `completionOptions.bypassPolicy`/`bypassReason` and the GitHub merge request still issues the normal `PUT /pulls/:n/merge` call when `WithBypassPolicy` is supplied

### Changed

- **BREAKING CHANGE:** `ReviewProvider.MergePullRequest` now accepts a variadic `...entities.MergeOption` parameter at the end of its signature. Call sites that pass no options keep the previous "respect policies" behaviour, but downstream types that implement `ReviewProvider` (custom providers, wrappers, mocks) MUST update their method set to compile against this version
- changed the Go version to `1.26.3` and bumped `github.com/go-git/go-git/v5` to `v5.19.0` (with the transitive `github.com/go-git/go-billy/v5` to `v5.9.0` and `golang.org/x/exp` to the `v0.0.0-20260410095643-746e56fc9e2f` snapshot)

### Fixed

- fixed `golangci-lint` failures (`goconst`, `nolintlint`) by extracting repeated string literals into package-level constants across the `changelog`, `azuredevops`, and `github` packages and removing an unused `//nolint:gosec` directive in `pkg/signing/infrastructure/helpers/gpg.go`

## [1.0.0] - 2026-05-03

### Added

- added `entities.CommentOption` functional-options type plus the `entities.WithThreadStatus(status)` helper so callers can post pull request comments and inline thread comments as `"fixed"`/`"closed"` (or any provider-specific status) instead of the default `"active"` — useful for informational annotations (start/success/failure markers) that should not show up as "needs attention" in Azure DevOps; backed by a new `entities.ResolveCommentOptions` helper used by the providers and the `entities.DefaultCommentStatus` constant documenting the historical default
- added `GetPullRequestStatus` to the `ReviewProvider` interface so callers can re-check whether a PR is still active before posting comments (Azure DevOps returns the raw `status` field; GitHub maps `state` plus `merged` into `open`/`closed`/`merged`)
- added `IsDraft` field to `PullRequestDetail` so consumers can apply their own draft-handling policy (e.g. skip drafts unless an opt-in flag is set). Both providers populate the field on every `ListOpenPullRequests` entry; the Azure DevOps provider no longer drops draft PRs client-side — the policy now lives in the consumer
- added `ListPullRequestComments` to the `ReviewProvider` interface so consumers can iterate every comment on a PR (both PR-wide "issue" comments and inline review comments) through a single unified `PullRequestComment` shape. GitHub walks both `GET /repos/.../issues/:n/comments` and `GET /repos/.../pulls/:n/comments`, paginates each, and concatenates; Azure DevOps walks the threads API and flattens each thread's `comments[]`, dropping `commentType: system` entries (vote / status notifications) so callers see only human + bot text. Designed to back two new code-guru gates: (1) the "has the bot already reviewed this PR?" check that prevents flooding on every push, (2) the comment-dedup pass that drops a proposed inline comment when the bot has already posted a near-identical one on the same file + line. Pinned by table-driven test rows in both providers covering issue+inline merging, `ThreadID` / `InReplyToID` propagation, and the ADO system-comment drop
- added `SubmitPullRequestReview` to the `ReviewProvider` interface so consumers can record native pull request reviews (Approved / Changes Requested / Waiting for Author / Comment) instead of only posting verdicts as free-form comments. GitHub maps the verdict to the `event` field on `POST /pulls/:n/reviews` (`APPROVE`/`REQUEST_CHANGES`/`COMMENT`), swallowing HTTP 422 self-review errors (matched against the GitHub error message) as a soft failure while surfacing other 422 validation failures as wrapped errors. Azure DevOps maps the verdict to the integer reviewer vote (`10`/`-10`/`-5`/`0`) on `PUT /pullrequests/:id/reviewers/:reviewerId`, auto-discovering the reviewer ID via `/_apis/connectionData` and caching it per organization via `sync.Once` so a single `Provider` reused across orgs resolves the correct identity for each. The accompanying `entities.ReviewVerdict` type, `entities.ReviewSubmission` struct, and verdict constants (`ReviewVerdictApprove`, `ReviewVerdictRequestChanges`, `ReviewVerdictWaitingForAuthor`, `ReviewVerdictComment`) describe the cross-provider contract.
- added `UpdatePullRequestThreadStatus` to the `ReviewProvider` interface for marking pull request threads as `fixed`/`closed`/etc. (Azure DevOps PATCHes the thread; GitHub returns `ErrThreadStatusUpdateUnsupported` until GraphQL `resolveReviewThread` is wired up)

### Changed

- **BREAKING CHANGE:** `ReviewProvider.ListOpenPullRequests` on the Azure DevOps provider now returns draft PRs alongside ready ones; consumers that previously relied on the client-side filter must inspect `PullRequestDetail.IsDraft` and skip them themselves.
- **BREAKING CHANGE:** `ReviewProvider.PostPullRequestComment` and `ReviewProvider.PostPullRequestThreadComment` now accept a variadic `...entities.CommentOption` parameter at the end of their signatures. Callers that pass no options keep the previous default (`"active"` thread status); callers wanting a closed informational annotation pass `entities.WithThreadStatus("closed")`. Implementers of `ReviewProvider` must update their method signatures even if they do not honour the new option (the GitHub provider, for example, silently ignores `WithThreadStatus` because the REST review API has no per-comment status field).
- **BREAKING CHANGE:** `ReviewProvider.PostPullRequestThreadComment` now returns `(int, error)` instead of `error`; the new integer is the thread ID (Azure DevOps) or review ID (GitHub) and can be passed to `UpdatePullRequestThreadStatus` to update the thread later. All callers must be updated to capture the thread ID from the return tuple.
- **BREAKING CHANGE:** `ReviewProvider` gained `ListPullRequestComments(ctx, repo, prID)`. All implementers of `ReviewProvider` must add the new method; the GitHub and Azure DevOps providers ship with implementations that unify PR-wide and inline comments into the `PullRequestComment` shape.
- **BREAKING CHANGE:** `ReviewProvider` gained `SubmitPullRequestReview(ctx, repo, prID, sub)`. All implementers of `ReviewProvider` must add the new method; the GitHub and Azure DevOps providers ship with native implementations.
- changed the Go module dependencies to their latest versions

### Fixed

- changed `ReviewVerdictWaitingForAuthor` on the GitHub provider to map to event `COMMENT` (was `REQUEST_CHANGES`) so the verdict surfaces as a soft "I have a comment, no formal vote" signal that does not block the PR — the same neutral-signal semantic Azure DevOps gives via vote `-5`. `REQUEST_CHANGES` would block the PR, which is too strong for a verdict that on ADO is explicitly a reviewer signal rather than a hard block. Existing test row updated and `TestSubmitPullRequestReviewSkipsEmptyComment` now covers both `Comment` and `WaitingForAuthor` empty-body short-circuits
- fixed `ListPullRequestComments` on Azure DevOps to follow the `X-Ms-Continuationtoken` header so PRs with enough discussion to spill onto a second threads page no longer return an incomplete comment set (was breaking both the "already reviewed" gate and the comment dedup), and corrected the GitHub provider's `ThreadID` to the thread root's comment ID (via the `in_reply_to_id` chain) instead of `pull_request_review_id` so unrelated inline threads from the same review submission are no longer merged into one bucket
- fixed `SubmitPullRequestReview` on the Azure DevOps provider so the reviewer-ID lookup against `/_apis/connectionData` uses `api-version=7.0-preview.1` (the endpoint is preview-only on ADO and rejected the package-wide `7.0` constant with `VssInvalidPreviewVersionException`). Without the suffix every native review submission failed with `failed to resolve reviewer ID: API error (status 400)` and the bot silently fell back to the text-only annotation. Captured live in dev pod logs at `2026-05-01T20:52Z`. Pinned by a new test row asserting the request URL carries the preview suffix
- fixed `SubmitPullRequestReview` on the GitHub provider so `ReviewVerdictRequestChanges` and `ReviewVerdictWaitingForAuthor` with an empty `Body` short-circuit with the new exported `ErrReviewBodyRequired` sentinel instead of triggering a GitHub HTTP 422; matches the existing `ReviewVerdictComment` empty-body skip and gives callers a deterministic error to match against
- fixed `SubmitPullRequestReview` so the Azure DevOps reviewer ID is cached per organization (a `Provider` reused across orgs no longer silently returns the first org's cached identity) and the GitHub 422 swallow only fires for the documented self-review message instead of masking every validation error, plus tightened the GitHub `captureSubmitReviewEvent` test helper to assert read/unmarshal errors and clarified the `entities.ReviewSubmission` docstring to acknowledge that providers may post the body as a regular pull request comment when the native review API does not support an attached body
- fixed Azure DevOps inline review threads being rendered with the warning "This file no longer exists in the latest pull request changes" by adding the `pullRequestThreadContext.iterationContext` and `pullRequestThreadContext.changeTrackingId` fields to the `POST .../threads` payload in `PostPullRequestThreadComment` (looked up via the `iterations` and `iterations/{id}/changes` ADO endpoints, with defensive fall-back that still posts the thread when either lookup fails); covered by new `httptest`-based test rows for the happy path, iteration-lookup failure, no-matching-change-entry, and leading-slash path normalisation

## [0.9.6] - 2026-04-29

### Changed

- changed the Go module dependencies to their latest versions

## [0.9.5] - 2026-04-28

### Changed

- refreshed `CLAUDE.md` and `.github/copilot-instructions.md` to document the Codeberg provider, `MirrorProvider` interface, and `ReviewProvider` additions (`GetPullRequestCheckStatus`, `MergePullRequest`)

## [0.9.4] - 2026-04-17

### Changed

- changed the Go module dependencies to their latest versions

## [0.9.3] - 2026-04-16

### Changed

- changed the Go module dependencies to their latest versions

## [0.9.2] - 2026-04-15

### Changed

- changed the Go version to `1.26.2` and updated all module dependencies

## [0.9.1] - 2026-04-01

### Changed

- changed the Go module dependencies to their latest versions

## [0.9.0] - 2026-03-30

### Added

- added `CODEBERG` service type with token resolution via `CODEBERG_TOKEN` environment variable
- added `NewProviderWithClient` constructor to Codeberg provider for test-friendly HTTP client injection
- added Codeberg (Forgejo) provider with mirror support, repository discovery, pull requests, file access, and local git auth

### Changed

- changed the Go module dependencies to their latest versions

### Fixed

- fixed `CreateBranchWithChanges` in Codeberg provider to handle `delete` change type and reject unsupported change types
- fixed `DiscoverRepositories` in Codeberg provider to only fall back to user repos on HTTP 404 instead of any error
- fixed `MirrorProviderStub` to use pointer embedding so `ForgeProviderStub` methods are properly promoted
- fixed `PullRequestExists` in Codeberg provider to paginate through all open PRs instead of checking only the first page
- fixed `SSHCloneURL` across all providers to use the default SSH hostname when `sshAlias` is empty, and the alias convention (`{host}-{alias}`) when provided
- fixed Azure DevOps `SSHCloneURL` to use `dev.azure.com` alias convention instead of `ssh.dev.azure.com`, matching the standard SSH config `Host` entry pattern

## [0.8.0] - 2026-03-23

### Added

- added `SSHCloneURL(repo, sshAlias)` to `ForgeProvider` interface for SSH alias-based clone URLs

## [0.7.3] - 2026-03-22

### Changed

- changed `PushChangesSSH` to accept optional SSH auth methods, enabling explicit SSH key and custom agent socket authentication
- changed `PushWithTransportDetection` to forward auth methods to SSH push instead of discarding them

## [0.7.2] - 2026-03-20

### Fixed

- fixed Azure DevOps `GetPullRequestDiff` returning empty diffs by fetching file content at both source and target branches via the items API and computing unified diffs locally with `sergi/go-diff`
- fixed Azure DevOps `ListOpenPullRequests` returning draft PRs by filtering on the `isDraft` field

## [0.7.1] - 2026-03-19

### Changed

- changed the Go module dependencies to their latest versions

### Fixed

- fixed `SSH_AUTH_SOCK` check being incorrectly skipped when `gpg.ssh.program` is explicitly set to `ssh-keygen` (or an absolute path to it)
- fixed SSH signing ignoring `gpg.ssh.program` git config, causing failures on WSL2 with 1Password (`op-ssh-sign-wsl`); now reads the config and delegates to the configured signing binary instead of hardcoding `ssh-keygen`
- fixed version heading detection in `Process()` and `IsUnreleasedEmpty()` to apply `TrimSpace` consistently with `FindLatestVersion()`, preventing the unreleased section from swallowing the rest of the file when headings have leading whitespace

## [0.7.0] - 2026-03-17

### Added

- added `IsFork` and `IsArchived` fields to `Repository` entity, populated from the GitHub API response
- added URL credential sanitization in clone log messages to prevent token leakage in CI logs

### Changed

- changed GitHub user repo discovery from `Type: "owner"` to `Type: "all"` to include member and collaborator repos in discovery results
- changed org-fallback log message from `Warn` to `Debug` level to reduce noise for personal GitHub accounts

### Fixed

- fixed clone log and error messages using inconsistent URLs by always referencing the adapter-rewritten `cloneURL`
- fixed org-to-user discovery fallback silently swallowing non-404 API errors (auth failures, rate limits, 5xx) by only falling back on HTTP 404

## [0.6.2] - 2026-03-17

### Fixed

- fixed GitHub SSH URL parsing to support SSH config aliases (e.g. `git@github.com-mine:owner/repo.git`) by using flexible host matching instead of exact prefix

## [0.6.1] - 2026-03-17

### Fixed

- fixed cross-compilation failure on Windows in GPG passphrase prompt where `syscall.Stdin` type mismatch prevented building
- fixed SSH signing failing when `user.signingkey` is an inline public key string (e.g. `ssh-ed25519 AAAAC3...`) used by ssh-agent workflows (1Password, YubiKey, WSL interop); now detects inline keys and signs via the SSH agent with `ssh-keygen -U`

## [0.6.0] - 2026-03-16

### Added

- added `GetPullRequestCheckStatus()` to `ReviewProvider` for querying CI check/status results on a PR (GitHub and Azure DevOps)
- added `MergePullRequest()` to `ReviewProvider` for merging/completing a pull request (GitHub and Azure DevOps)

### Fixed

- fixed branch checkout failing in CI after native `git clone` by using forced checkout for newly created branches
- fixed GPG passphrase prompt breaking CI logs by detecting non-TTY environments before printing

## [0.5.0] - 2026-03-13

### Added

- added verb-based entry reclassification in changelog processing, automatically moving entries to the correct section based on their leading verb (e.g., `- removed X` under Changed moves to Removed)

### Changed

- changed backtick content handling in changelog deduplication to preserve text inside backticks instead of stripping it entirely, preventing false-positive duplicate detection for entries differing only in backtick content
- changed deduplication overlap threshold from 0.6 to 0.9 to prevent aggressive false-positive merging of distinct changelog entries
- changed the Go module dependencies to their latest versions

### Removed

- removed alphabetical sorting of changelog entries within sections, preserving the original order written by users

## [0.4.0] - 2026-03-12

### Added

- added `ResolveTokenFromEnv` and `TokenEnvHint` helpers in `pkg/config/domain/helpers/` for provider-specific token resolution from environment variables, eliminating duplication across autobump and autoupdate

### Changed

- changed the Go version to `1.26.1` and updated all module dependencies

## [0.3.0] - 2026-03-11

### Added

- added `PushWithTransportDetection()` in `pkg/git/infrastructure/` to auto-detect SSH/HTTPS transport from remote URL and push with auth method retry, eliminating duplication across autobump and autoupdate
- added `ResolveSignerFromGitConfig()` in `pkg/signing/infrastructure/` to centralize commit signer resolution (GPG/SSH) from git config values, eliminating duplication across autobump and autoupdate
- added `ServiceTypeToProviderName()` in `pkg/registry/infrastructure/provider_registry.go` to map `ServiceType` values to registry provider names shared by consumer projects

## [0.2.0] - 2026-03-09

### Added

- added `ensureRefsPrefix()` helper to normalize branch names with `refs/heads/` prefix in Azure DevOps provider
- added `resolveRepoIdentifier()` helper to fall back to `repo.Name` when `repo.ID` is empty in Azure DevOps provider
- added base64-encoded GPG key auto-detection and decoding in `GetGpgKeyReader()`
- added explicit `passphrase` parameter to `GetGpgKey()` for non-interactive environments (CI/CD)

### Changed

- changed `GetGpgKey()` signature to accept a `passphrase` parameter

### Fixed

- fixed Azure DevOps PR creation and existence check failing with 404 when `repo.ID` is empty
- fixed Azure DevOps PR creation not prepending `refs/heads/` to branch names, causing API errors
- fixed Azure DevOps URL construction to URL-encode repository names and query parameters with special characters
- fixed GPG key error message leaking truncated private key material in logs
- fixed GPG key reader failing on Base64-encoded keys with line wrapping (76-char wrapped output from `base64` CLI)
- fixed GPG key reader providing unhelpful error messages when key file is empty or in unexpected format

## [0.1.1] - 2026-03-06

### Changed

- upgraded Go dependencies to their latest versions

## [0.1.0] - 2026-03-06

### Added

- added "Exported for use by `autobump`/`autoupdate`" clarifying comments to all exported functions that have no callers within `gitforge` itself
- added `CloneRepo` to `GitOperations` for cloning remote repositories with multi-auth retry and adapter-based URL preparation
- added `CommitSigner` interface in `pkg/global/domain/entities/` for abstracting commit signing
- added `CommitSignerStub` test double
- added `GPGSigner` and `SSHSigner` structs in `pkg/signing/infrastructure/` implementing `CommitSigner`
- added `LoadConfig` to `pkg/config/infrastructure/` as the parent caller for the orphaned `DownloadFile`/`ReadData` infrastructure helpers
- added `ParseRemoteURL` and `ParsePullRequestURL` in `pkg/git/infrastructure/` to provide unified Git remote and PR URL parsing for all consumers (`autobump`, `autoupdate`, `code-guru`)
- added `ReadUserConfig` to `pkg/git/infrastructure/` as the parent caller for the orphaned `GetGlobalGitConfig`/`GetOptionFromConfig` git config helpers
- added `StageAll` helper to stage all changes in the worktree (go-git equivalent of `git add -A`)
- added `WorktreeIsClean` helper to check whether a worktree has uncommitted changes (go-git equivalent of `git status --porcelain`)
- added changelog processing: version calculation, entry deduplication, section management, entry insertion
- added composed provider interfaces: `ForgeProvider`, `FileAccessProvider`, `LocalGitAuthProvider`
- added comprehensive tests across all packages achieving 80%+ coverage using testify, BDD structure, and parallel execution
- added GPG signing utilities and SSH signing placeholder
- added local git operations: open, branch, commit, push (SSH/HTTPS), tag, remote detection
- added provider and discoverer registries with factory pattern support
- added shared `Controller` interface and `ControllerBind` struct for CLI controllers
- added shared `ProviderConfig`, `ResolveToken`, `FindConfigFile`, and `ValidateProviders` for configuration handling
- added shared `Repository`, `ServiceType`, `BranchStatus`, `LatestTag`, `PullRequest`, `PullRequestInput`, `BranchInput`, `File`, `FileChange` entities
- added SSH commit signing support using `ssh-keygen -Y sign` in `pkg/signing/infrastructure/ssh.go`
- added standalone `ResolveToken` package-level function in `pkg/config/domain/entities/` to allow consumers to resolve tokens without requiring a `ProviderConfig` instance
- added unified GitHub, GitLab, and Azure DevOps provider implementations with discovery, file access, PR creation, and local git auth
- added utility functions: `DownloadFile`, `StripUsernameFromURL`, version sorting

### Changed

- changed `CommitChanges` signature to accept `CommitSigner` interface instead of `*SigningOptions`
- changed the Go module dependencies to their latest versions
- distributed `support/` utilities into their consuming domains
- extracted `AdapterFinder` interface to its own file `adapter_finder.go`
- extracted test builders (`AdapterFinderStubBuilder`, `ForgeProviderStubBuilder`, `RepositoryDiscovererStubBuilder`) to `test/builders/`
- extracted test doubles to `test/doubles/` using builder pattern with `testkit` library
- moved `AdapterFinder` interface from `pkg/git/infrastructure/` to `pkg/git/domain/entities/`
- moved `FindConfigFile` to `pkg/config/domain/helpers/`
- moved `ProviderConfig` struct to `pkg/config/domain/entities/`
- moved `SortVersionsDescending` and `NormalizeVersion` to `pkg/global/domain/helpers/`
- moved changelog code from `pkg/changelog/domain/` into `pkg/changelog/domain/entities/`
- moved changelog domain logic to `pkg/changelog/domain/`
- moved config domain and infrastructure to `pkg/config/`
- moved config infrastructure helpers (`DownloadFile`, `ReadData`) to `pkg/config/infrastructure/helpers/`
- moved git config helpers (`GetGlobalGitConfig`, `GetOptionFromConfig`) to `pkg/git/infrastructure/helpers/gitconfig.go` (renamed from `config.go` for clarity)
- moved git operations to `pkg/git/infrastructure/`
- moved providers to `pkg/providers/infrastructure/`
- moved registry to `pkg/registry/infrastructure/`
- moved shared entities and interfaces to `pkg/forge/domain/`
- moved signing helpers (`SignSSHCommit`, `ReadSSHSigningKey`, GPG helpers) to `pkg/signing/infrastructure/helpers/`
- moved signing to `pkg/signing/infrastructure/`
- refactored `Changelog` from free functions to struct with methods, split into `changelog.go`, `changelog_processor.go`, `changelog_section.go`, `changelog_dedup.go`, `changelog_insert.go`
- refactored `ResolveToken` from free function to `ProviderConfig` method, added `Config` entity with `Validate()`
- refactored git operations from free functions to `GitOperations` struct with constructor injection, split into `operations.go`, `operations_branch.go`, `operations_commit.go`, `operations_push.go`, `operations_auth.go`, `operations_repo.go`
- refactored signing from free functions to `GPGSigner` and `SSHSigner` structs implementing `CommitSigner` interface
- removed global `adapterFinder` variable in favor of constructor injection via `GitOperations` struct
- renamed shared kernel from `pkg/forge/` to `pkg/global/` and split entities into `pkg/global/domain/entities/` with one entity per file
- reorganized project from flat `domain/` and `infrastructure/` to DDD bounded contexts under `pkg/`
- replaced raw struct literals in tests with `testkit` builders for consistent test data construction
- restored `pkg/config/domain/entities/provider_config.go` with `ResolveToken()` as a method on `ProviderConfig` (replacing the old free function)
- split `registry.go` into `provider_factory.go`, `discoverer_factory.go`, and `provider_registry.go`
- split each provider (`github.go`, `gitlab.go`, `azuredevops.go`) into `provider.go`, `provider_discovery.go`, `provider_pull_request.go`, `provider_file_access.go` (plus `provider_http.go` and `provider_url.go` for Azure DevOps)
- split multi-entity files into individual files following one-entity-per-file principle

### Fixed

- changed default initial release version from `1.0.0` to `0.1.0` when the changelog contains no released versions
- filled in the empty `pkg/config/domain/entities/config.go` placeholder with `Config` struct, `NewConfig()`, and `Validate()` method
- filled in the empty `pkg/config/domain/helpers/finder.go` placeholder with `FindConfigFile()` function
- fixed `CommitChanges` to set the `Author` field in `CommitOptions` using the already-passed `name`/`email` parameters, preventing "author field is required" errors in CI environments without global git config
- fixed `config_test.go` directly testing the `FindConfigFile` helper function; removed helper tests to respect the rule that helpers are tested through their callers
- fixed `gochecknoglobals` findings by converting global variables to functions in URL parser
- fixed `testifylint` findings by using `require.Error` instead of `assert.Error` for fatal error checks in URL parser tests
- fixed `tparallel` findings by adding `t.Parallel()` to all subtests in URL parser tests
- fixed GitLab provider compilation errors caused by invalid `new(value)` usage; replaced with `&variable` address-of expressions

### Removed

- removed broken `.gitleaks.toml` allowlist that caused gitleaks to reject the config on newer versions
- removed direct utility tests (`fileutils_test.go`, `versions_test.go`) in favor of indirect testing through callers
- removed unused `ReadLines` and `WriteLines` utilities from `pkg/global/domain/fileutils.go`
