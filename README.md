<p align="center">
  <img src="assets/banner.png" alt="docker-use banner">
</p>

# docker-use

Manage multiple Docker registry accounts from the command line.

## Why

Docker only reads credentials from the active `DOCKER_CONFIG`, which makes switching between personal, work, and automation accounts awkward. You either keep logging in and out, manually juggle config directories, or risk pushing and pulling with the wrong account.

`docker-use` keeps each account in its own isolated Docker config and lets your shell switch between them by name. Accounts are not limited to Docker Hub: each one can log into any registry, such as `ghcr.io`, `gcr.io`, `quay.io`, or a private registry.

## Install

```sh
brew tap chiragagg5k/tools
brew install docker-use
```

Or download a binary from the [releases page](https://github.com/chiragagg5k/docker-use/releases).

## Setup

Add the following to your shell rc file (e.g., `~/.zshrc`):

```sh
eval "$(docker-use init zsh)"
```

The generated wrapper calls `docker-use <name>` and assigns the returned path to `DOCKER_CONFIG` without shell `eval` during account switching.

Supported shells: `zsh`, `bash`, `fish`.

## Usage

```sh
docker-use list                  # list accounts and their registries
docker-use whoami                # show current account, registry, and user
docker-use add <name> -u <user>  # add a Docker Hub account (interactive docker login)
docker-use add <name> -u <user> --registry ghcr.io  # add an account for another registry
docker-use add <name> -u <user> --force  # replace an existing account
docker-use remove <name>         # remove an account (with confirmation)
docker-use <name>                # switch to an account (requires shell wrapper)
```

## Registries

By default `docker-use add` logs into Docker Hub (`docker.io`). Pass `--registry`
to log into a different registry instead:

```sh
docker-use add work -u myuser --registry ghcr.io
docker-use add prod -u deploy --registry registry.example.com:5000
```

The registry is recorded in the account directory (`.registry`) and shown by
`docker-use list` and `docker-use whoami`. After switching to an account
(`docker-use work`), `docker pull ghcr.io/myuser/image` and `docker push` use
that account's credentials for the registry. Each account holds credentials for
one registry; create separate accounts when you need several registries.

## How it works

Each account lives in `~/.docker-accounts/<name>/config.json`. Account names must match `^[a-zA-Z0-9][a-zA-Z0-9._-]{0,63}$`. When you `use` an account, the shell wrapper sets `DOCKER_CONFIG` to that directory, so `docker` commands use the right credentials. Accounts added with `--registry` also record the registry in `~/.docker-accounts/<name>/.registry`; without it the account targets Docker Hub.

During `add`, `docker-use` shells out to `docker login` (against the selected registry), then preserves Docker's generated credential helper settings such as `credsStore: osxkeychain` so Docker Desktop and platform keychains keep working inside the selected account config.
