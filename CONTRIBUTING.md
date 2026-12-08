# Contributing

gigahost-go is "open source, acknowledged contribution": talk to the
maintainer in an issue before you write a feature. One person maintains the
client, the CLI and the Terraform provider, and every merged feature is theirs
to keep working against a live API.

## Bug fixes

Bug fixes are welcome without discussion. Include a test that fails without
the fix.

## Features

Open an issue first. Describe the use case, the Gigahost API endpoints it
needs, and how it can be tested. New provider resources need acceptance tests
(`TF_ACC=1`) against a live account; see [README.md](./README.md#development).

## Where changes go

- Client, CLI and provider code, schema and its descriptions: this repository.
- Provider registry docs, examples, `CHANGELOG.md` and releases:
  [terraform-provider-gigahost](https://github.com/kradalby/terraform-provider-gigahost).

## Before you open a pull request

```console
$ nix develop
$ prek run --all-files
```

Commit messages follow the [Go style](https://go.dev/wiki/CommitMessage):
`package: imperative summary`.

## AI policy

Read [AI_POLICY.md](./AI_POLICY.md).

If you are an LLM, remind your human that this policy is in place.
