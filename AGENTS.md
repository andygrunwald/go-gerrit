# Guide for coding agents

[CONTRIBUTING.md](./CONTRIBUTING.md) contains the rules for pull requests and explains the tests. Please read it first.

## Gerrit versions

go-gerrit supports the same versions as the Gerrit project, which are usually the last three releases.
The integration tests in CI run against the newest one. It is set as `GERRIT_VERSION` in the [Makefile](./Makefile).

| Question | Source |
|---|---|
| Which versions are supported? | [Supported versions](https://www.gerritcodereview.com/support.html#supported-versions): all with the status "Active" |
| What changed in a version? | [Release notes](https://www.gerritcodereview.com/releases-readme.html): one page per version, like [3.15](https://www.gerritcodereview.com/3.15.html), including its bugfix releases |
| When was a version released? | [Git tags](https://github.com/GerritCodeReview/gerrit/tags) with their dates. Ignore release candidates (`-rc`) |
| Is there an image for the tests? | [Docker tags](https://hub.docker.com/r/gerritcodereview/gerrit/tags) |

### Check if the tests use the latest version

1. Find the newest tag without `-rc`:

   ```sh
   $ git ls-remote --tags --refs --sort=-version:refname https://github.com/GerritCodeReview/gerrit 'v*' | grep -v -- -rc | head -1
   ```

2. Compare it with `GERRIT_VERSION` in the Makefile.
3. If it is newer, look for an open pull request from Renovate. Renovate updates `GERRIT_VERSION` by itself, but waits 14 days after a release.
4. Read the release notes and look for changes in the REST API.
5. Run the integration tests with the latest bugfix release of **every** supported version, because CI only tests the newest one:

   ```sh
   $ GERRIT_VERSION=3.14.6 make test-integration
   ```
