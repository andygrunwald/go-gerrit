# Imported test data

`webhooks.bundle` is a [Git bundle](https://git-scm.com/docs/git-bundle) of the [webhooks plugin](https://gerrit.googlesource.com/plugins/webhooks), including all its public reviews.
Gerrit stores reviews in Git, so the bundle contains 376 real changes with their patch sets, votes and comments.

The data is only used by the integration tests.
It has its own `go.mod`, so users of go-gerrit don't download it.

## License and people

The source code is part of the Gerrit project and licensed under the Apache License 2.0. The license text is part of the bundle.
The review comments were written by the contributors of the Gerrit project and are publicly available on [gerrit-review.googlesource.com](https://gerrit-review.googlesource.com/q/project:plugins/webhooks).

The reviews refer to users only by a number. The test server creates invented users for them.
Git commits and a few review messages contain real names, exactly as in the public project.

## Updating the data

```sh
$ make update-test-data
$ make gerrit-up
```

The first command replaces `webhooks.bundle` with the current state of the project. The second one checks that Gerrit can import it.
Please update the number of changes above and commit the new file.
