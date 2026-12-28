# `suspenders` recipe

Builds and installs the `suspenders` offline git secret scanner from this
repo. The source is the repo root (see the root `CLAUDE.md`).

This recipe is consumed remotely. A machine's ralph config declares a
`[[recipe_sources]]` stanza that points at this repo with the source name
`suspenders`, and ralph merges the recipe with the identity
`suspenders/suspenders`:

```toml
[[recipe_sources]]
name = "suspenders"
url = "https://github.com/mad01/suspenders.git"
ref = "main"
update = true
```

The package `working_dir` names the source cache
(`~/.config/ralph/sources/suspenders`), not a dev checkout. The source name
must stay `suspenders`, because that path is built from it.

## What this recipe does

- `wave = 0`: the binary must exist before consuming-repo recipes whose hooks
  run `suspenders hook install --all` against it.
- Package only: the public layer per thismoon ADR-0006. The machine-private
  config overlay (`~/.config/suspenders/config.yaml`, with the real blocked
  words, safe references and `trusted_repos`) and the hook install/uninstall
  wiring live in the consuming repo's companion recipe.

The item key `packages.suspenders` is the one the thismoon recipe used. Item
keys are global in ralph, so only one source may define it: when a machine
moves to this source, the thismoon recipe goes away in the same `ralph up`.
The package build state then carries across. The recipe identity does change,
from `thismoon/suspenders` to `suspenders/suspenders`: an enable or hosts
override keyed by the old identity no longer matches.

## See also

- Source and module notes: the root `CLAUDE.md`
