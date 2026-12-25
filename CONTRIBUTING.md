# Contributing to go-gerrit

Thank you for your help! This guide explains how to test your change.

## What we expect from a pull request

- **New API methods need an integration test.** It shows that the method works on a real Gerrit server.
- **Bug fixes need a test that fails without the fix.** Use an integration test if the bug involves the answer of a Gerrit server.
- The change works with all [supported Gerrit versions](https://www.gerritcodereview.com/support.html#supported-versions).

## Running the tests

| Command | What it does |
|---|---|
| `make test` | Runs the unit tests |
| `make vet staticcheck` | Runs the linters |
| `make test-integration` | Starts a new Gerrit server, runs the integration tests and removes the server |

The integration tests need [Docker](https://docs.docker.com/get-started/get-docker/) with Docker Compose.
The first start downloads the Gerrit image, which can take a few minutes. After that, a start takes about 20 seconds.

The integration tests also run on every pull request with the Gerrit version from the [Makefile](./Makefile).
To test another version:

```sh
$ GERRIT_VERSION=3.14.6 make test-integration
```

Maintainers can do the same on GitHub: *Actions* > *Integration* > *Run workflow*.

## Working with the local Gerrit server

Keep the server running while you write a test:

```sh
$ make gerrit-up
$ go test -tags integration ./integration
$ make gerrit-down
```

`make gerrit-up` always starts with a new server, so all your changes on the old one are gone.

Open http://localhost:8080 to look around. The password of all users below is `secret`.
Everybody can log in as admin, so the server is only reachable from your own computer.
If port 8080 is in use, set another one for all commands, like `export GERRIT_PORT=8081`.

## Test data

**Project `webhooks`:** 376 real changes of the [webhooks plugin](https://gerrit.googlesource.com/plugins/webhooks) with votes and comments. Use it for tests that only read, and don't change it.

**Project `playground`:** our own data for exact checks. It has the branches `master` and `stable-1.0` and the tag `v1.0.0`.

| User | Role |
|---|---|
| `admin` | Administrator |
| `maintainer` | Member of the group `maintainers`, which owns `playground` |
| `contributor` | Owner of the changes below |
| `ci-bot` | Member of the group `ci-bots`, which may vote on `Verified` |

| Change-Id ends with | Subject | State |
|---|---|---|
| `1` | Greet the user by name | Open, with two patch sets, votes, a comment, a topic and a hashtag |
| `2` | Add a license | Work in progress |
| `3` | Describe how to start the program | Merged |
| `4` | Rewrite it in Rust | Abandoned |
| `5` | Describe the project in detail | Open, in conflict with `master` |

If your test needs more data, add it to [create-test-data.sh](./integration/gerrit/create-test-data.sh) and to this list.

## Writing an integration test

The tests are in the [integration](./integration) folder. Two rules keep them independent of each other:

- **Tests that write create their own objects.** Use `createChange` for changes and `uniqueName` for names.
- **Tests that check imported data use old, merged changes.** They don't change when we update the data.

## Updating the imported data

```sh
$ make update-test-data
$ make test-integration
```

The first command replaces the data with the current state of the webhooks plugin. The second one checks that everything still works.
Then update the number of changes in this guide and in the [README of the data](./integration/data/README.md), and commit the new file.
