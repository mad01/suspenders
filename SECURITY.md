# Security

suspenders scans git repositories for secrets and runs as their pre-commit
and post-merge hook. It works offline and reads trees it doesn't trust.
These count as security issues: a check that fails and lets the commit
through, or a repo's `.suspenders.yaml` dropping findings when the global
config doesn't list that repo under `trusted_repos`. So does a scan running a
command the scanned repo's git config names, or printing a secret unredacted.
So do `hook install` or `history clean` changing a repo they were not given,
and anything that sends local data off the machine.

A secret format no built-in rule covers is a normal bug: open a public issue,
with a made-up value in place of the real one.

## Reporting a vulnerability

Use GitHub's private vulnerability reporting: open the Security tab of this
repository and choose "Report a vulnerability". That keeps the details out of
the public issue list until a fix has shipped.

Include the output of `suspenders version -o json` and steps to reproduce.
Leave real secrets out of the report.

## What to expect

This is a one-person project. Reports get an acknowledgement within a week.
Fixes ship as a normal release, with a line in `CHANGELOG.md`.

## Supported versions

Only the latest release gets fixes. Releases are tagged `vX.Y.Z`.
