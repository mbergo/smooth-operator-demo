<p align="center"><img src="icons/smooth-operator-256.png" width="128" alt="Smooth Operator icon"></p>

# Smooth Operator demo

A live demo of [Smooth Operator](https://github.com/mbergo/smooth-operator): say what you want in plain
language, review the plan, approve it, and watch it ship or undo itself.

## Three ways in

People like options, so the same console comes three ways. All of them talk to the same live cluster.

| | How |
|---|---|
| **Browser** | Open **https://so.sm4rt.one** |
| **Desktop app** | Download the AppImage from the [latest release](https://github.com/mbergo/smooth-operator-demo/releases/latest) and run it |
| **Your own terminal** | Run the one-liner below (Linux and macOS) |

```sh
curl -fsSL "https://github.com/mbergo/smooth-operator-demo/releases/latest/download/smooth-$(uname -s | tr A-Z a-z)-$(uname -m | sed 's/x86_64/amd64/;s/aarch64/arm64/')" -o smooth && chmod +x smooth && ./smooth demo
```

On a Linux desktop, this puts the desktop app and the terminal app in your launcher, each with its icon.
Everything goes under your home folder, and the same line with `| sh -s -- --remove` takes it out again.

```sh
curl -fsSL https://raw.githubusercontent.com/mbergo/smooth-operator-demo/main/install.sh | sh
```

![The desktop app](docs/desktop.png)

The desktop app is the terminal console in its own window, with buttons for the common actions and
ready-made things to say. The terminal app is one Go binary:

```
smooth demo             attach to the public demo
smooth --remote URL     attach to any Smooth Operator console server
smooth                  run against your own cluster, through kubectl
```

Everything here runs as one group of containers. This repository is the whole definition of the demo:
change a file, run `docker compose up -d`, and the demo matches the repository again.

## What runs

| Container | What it is |
|---|---|
| `k3s` | A whole Kubernetes cluster in one container. Nothing is published on the host. |
| `bootstrap` | Applies `./cluster` to that cluster, then exits. |
| `console` | The `smooth` terminal app (`./tui`), served in the browser by ttyd. |
| `llm-alias` | Forwards model requests to OpenAI and swaps the model name (see below). |

Outside the containers, `./desktop` is the desktop app (Electron, with the terminal embedded).

Inside the cluster: the operator, pinned to one commit of its own repository, and a namespace
`smooth-demo` with a small `web` workload to change.

## Using the terminal

| Key | What it does |
|---|---|
| `/` | Ask in plain language, for example "add autoscaling to web, between 2 and 6 replicas" |
| `n` | Start from a ready-made action (expose, scale, autoscale, break on purpose) |
| `a` | Approve the selected action |
| `d` | Remove the selected action |
| `↑` `↓` | Select; `pgup` / `pgdn` scroll the detail |

Nothing is applied until someone approves it. If a rollout does not become healthy, the operator puts
the previous state back. Every approved plan is also stored in an S3 bucket as manifests and a Helm chart.

## What a visitor can and cannot do

The demo is open, so it is fenced:

- The terminal holds a service account that can only read `smooth-demo` and create, approve and delete
  actions and questions there (`cluster/console/console.yaml`).
- The operator can only change things inside `smooth-demo` (`cluster/operator/scope.yaml`). A plan aimed
  at any other namespace is refused and rolled back.
- `smooth-demo` has a quota, forbids privileged pods and cannot reach the internet
  (`cluster/demo`).

## Run your own

You need Docker with Compose, and a Traefik in front if you want a public name.

```sh
git clone https://github.com/mbergo/smooth-operator-demo && cd smooth-operator-demo
sh scripts/build-operator.sh       # builds the operator image into ./images
cp .env.example operator.env       # fill it in; it never enters the repository
printf 'DEMO_HOST=so.example.com\nPROXY_NETWORK=coolify\nSMOOTH_BUCKET=my-bucket\n' > .env
docker compose up -d --build
```

Both the bucket and the model key are optional: without the bucket there is no stored record, and
without the key only ready-made actions work.

## About `llm-alias`

The operator currently asks OpenAI for `gpt-4-turbo-preview`, a model name that has been retired.
`llm-alias` forwards each request unchanged except for the model name (`LLM_MODEL`, default `gpt-4.1`).
It goes away once the operator reads the model from its environment.

## Icons

| | Files | What it is |
|---|---|---|
| <img src="icons/smooth-operator-128.png" width="48" alt=""> | `icons/smooth-operator-*.png`, `icons/favicon.ico` | The product icon: the desktop app, the browser tab and this page use it |
| <img src="icons/smooth-terminal-128.png" width="48" alt=""> | `icons/smooth-terminal-*.png` | The terminal icon: the launcher entry for `smooth demo` uses it |

`sh icons/make.sh` cuts both out of the two source images in `icons/` and writes every size, including
the copies the desktop app carries. It needs ImageMagick 7.

## Layout

```
docker-compose.yml     the group of containers
install.sh             puts the desktop app and the terminal app in a Linux launcher
cluster/operator       the operator, pinned, with its permissions narrowed
cluster/demo           the demo namespace, its limits and the web workload
cluster/console        what the public terminal is allowed to do
tui/                   the terminal app (Go, Bubble Tea); also attaches to a remote console
desktop/               the desktop app (Electron + xterm.js)
console/               image that serves the terminal app in the browser
icons/                 the two icons in every size, and the script that cuts them
shim/                  llm-alias
scripts/               bootstrap and operator image build
```
