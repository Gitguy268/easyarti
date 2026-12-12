<div align="center">

# easyarti

**Start a local Tor proxy with one command. Check the connection from a second terminal.**

[Install](#install) · [First connection](#first-connection) · [Commands](#commands) · [Privacy](#privacy) · [Troubleshooting](#troubleshooting)

[![CI](https://github.com/Gitguy268/easyarti/actions/workflows/ci.yml/badge.svg)](https://github.com/Gitguy268/easyarti/actions/workflows/ci.yml)
[![Release](https://img.shields.io/github/v/release/Gitguy268/easyarti)](https://github.com/Gitguy268/easyarti/releases/latest)
[![MIT](https://img.shields.io/badge/license-MIT-blue)](LICENSE)
![macOS and Linux](https://img.shields.io/badge/macOS%20%C2%B7%20Linux-555)

</div>

Easyarti launches the Tor Project’s [Arti](https://arti.torproject.org/) client in the foreground with a separate profile. You get a loopback-only SOCKS5 address, a local status test and an optional Tor check. Quit with **Ctrl+C**. Your system proxy settings stay as they were.

**Before starting** · Your network provider may see you connect to Tor. Easyarti uses a direct Tor connection and ignores existing Arti settings, including bridges. If you rely on bridges, keep using your configured client.

## Install

### Homebrew · macOS and Linux

This installs both Easyarti and [Arti](https://formulae.brew.sh/formula/arti). Trust just this formula if you haven’t trusted the tap already.

```sh
brew trust --formula gitguy268/tap/easyarti
brew install gitguy268/tap/easyarti
easyarti doctor
```

### Other options

These install only the launcher. First put a current `arti` executable on your PATH. Use `brew install arti` or `cargo install --locked arti` with a current Rust toolchain and the [Arti build prerequisites](https://arti.torproject.org/guides/compiling-arti/). Tested with Arti 2.9.0. Use a trusted PATH and check the executable reported by `easyarti doctor`.

| Method | Instructions |
|---|---|
| Download | Get a [release archive](https://github.com/Gitguy268/easyarti/releases/latest) and `SHA256SUMS`. See verification below. |
| Go 1.24+ | `go install github.com/Gitguy268/easyarti@v1.0.0` with your Go bin directory on PATH |
| From source | Clone, test and build locally using the commands below. |

<details>
<summary>Download and verify a release</summary>

Choose the archive for your computer. Run `uname -sm` if unsure.

| | Apple silicon / ARM64 | Intel / AMD64 |
|---|---|---|
| macOS | [darwin-arm64](https://github.com/Gitguy268/easyarti/releases/download/v1.0.0/easyarti-darwin-arm64.tar.gz) | [darwin-amd64](https://github.com/Gitguy268/easyarti/releases/download/v1.0.0/easyarti-darwin-amd64.tar.gz) |
| Linux | [linux-arm64](https://github.com/Gitguy268/easyarti/releases/download/v1.0.0/easyarti-linux-arm64.tar.gz) | [linux-amd64](https://github.com/Gitguy268/easyarti/releases/download/v1.0.0/easyarti-linux-amd64.tar.gz) |

Save the archive and [SHA256SUMS](https://github.com/Gitguy268/easyarti/releases/download/v1.0.0/SHA256SUMS) in a new directory. In that directory, substitute your archive name below. On Linux you can use `sha256sum -c -` in place of `shasum -a 256 -c -`.

```sh
file=easyarti-darwin-arm64.tar.gz
grep -F "  $file" SHA256SUMS | shasum -a 256 -c - &&
  tar -xzf "$file" &&
  ./easyarti doctor
```

Run `./easyarti` from there or put the executable in a directory on PATH. The checksums detect damaged downloads. These archives have no detached signature or Apple notarization. If macOS blocks a download, use Homebrew or build from source.

</details>

<details>
<summary>Build from source</summary>

```sh
git clone --branch v1.0.0 https://github.com/Gitguy268/easyarti.git
cd easyarti
go test ./...
go build -trimpath -o easyarti .
./easyarti doctor
```

The launcher uses only the Go standard library. The tests use local sockets and fixtures and do not connect to Tor.

</details>

## First connection

1. Run `easyarti` and leave that terminal open. Wait for Arti’s **Sufficiently bootstrapped** message.
2. In another terminal, run `easyarti check`. This asks the Tor Project to confirm that **this request** used Tor. The command keeps the exit IP out of its output.
3. In a SOCKS-aware app set **SOCKS5**, host **127.0.0.1**, port **9150** and enable **proxy DNS**. If it accepts URLs, paste `socks5h://127.0.0.1:9150`. Disable any direct fallback in the app.
4. Close the app’s connections and press **Ctrl+C** in the first terminal to stop Arti.

For example, this curl request asks the proxy to resolve the hostname and overrides proxy exclusions for this request only.

```sh
curl -q --noproxy '' --proxy socks5h://127.0.0.1:9150 https://example.com/
```

## Commands

| Command | What it does |
|---|---|
| `easyarti doctor` | Before startup, check that the port is free and show the Arti path and version. |
| `easyarti` or `easyarti start` | Start the foreground proxy. |
| `easyarti url` | Print the proxy URL without connecting. |
| `easyarti status` | Test whether a local SOCKS5 listener responds. Any compatible proxy can answer. |
| `easyarti check` | Check Tor over HTTPS through the specified proxy. Exits nonzero on failure, with no direct retry. |
| `easyarti --help` | Show usage. |

For a different port, use the same number in both terminals and your app. For example, run `easyarti --port 19150`, then `easyarti check --port 19150`. Allowed ports range from 1024 to 65535.

## Privacy

- **Only configured connections use Tor.** Other traffic, including DNS from incorrectly configured apps, can still leave directly. For web browsing, use [Tor Browser](https://www.torproject.org/download/). Read the [Tor Project’s guidance for applications](https://arti.torproject.org/guides/configuring-arti/).
- The proxy listens on IPv4 loopback without authentication. Other programs and users on the same machine can use it. Use a trusted machine.
- Only `check` asks [check.torproject.org](https://check.torproject.org/) for a verdict. It sends the hostname through SOCKS, verifies HTTPS, rejects redirects and ignores proxy environment overrides. A successful result says nothing about another application’s settings.
- Arti keeps its cache and state in `~/.easyarti/` between runs. Leave `empty.toml` empty. Easyarti refuses to overwrite an existing profile file or start with a nonempty one. Keep the profile private.
- This is an independent launcher. The Tor Project develops Arti and has no affiliation with Easyarti.

## Troubleshooting

| Symptom | What to check |
|---|---|
| Port unavailable | Another app such as Tor Browser may own the port. Pick a different one. |
| Arti missing or out of date | Check `command -v arti` and `arti --version`. Update the copy that appears first on PATH. |
| SOCKS answers but verification fails | Wait for bootstrap. Check the system clock and Arti’s messages. The check service may also be unavailable. Treat the route as unverified. |
| File permission error | Run as a regular user with a private home directory. Keep Arti’s permission checks enabled. |

To update a Homebrew installation, run `brew update` then `brew upgrade gitguy268/tap/easyarti arti`. For other installs update the launcher and Arti separately. To uninstall, stop the proxy and run `brew uninstall gitguy268/tap/easyarti` or remove the launcher binary. The local profile remains until you remove it.

[MIT license](LICENSE) · [Upstream Arti source](https://gitlab.torproject.org/tpo/core/arti)
