# Circitor's build of nuclei

A fork of [projectdiscovery/nuclei](https://github.com/projectdiscovery/nuclei), run by the
[Circitor](https://circitor.io) scanner. Upstream nuclei with a short series of patches, each a
flag that is off by default, so nuclei behaves as upstream unless the flag is given.

| Flag | What it adds |
|---|---|
| `-trace-log-detail` (`-tld`) | method, status code, response size, duration and send time of each HTTP request in the trace log (`-tlog`) |
| `-host-stop-matchers` (`-hsm`) | a file of matcher rules: the first HTTP response that matches one stops every further request to its host, and the trace log names the rule |
| `-verify-tls` (`-vtls`) | HTTP requests verify the target's TLS certificate (a chain to the system roots, the host name) and refuse the connection otherwise, with no ztls fallback; the connection still goes through fastdialer, so its resolver and `-lna` apply |

Each patch is offered upstream as a pull request; a merged patch is dropped from the series at
the next release.

## Branches and releases

- `dev` (this branch, the default, named as upstream's): these workflows and this file only.
- `circitor/v<upstream version>`: the patch series on top of the upstream release tag
  `v<upstream version>`.
- Releases `v<upstream version>-circitor.<n>`: Linux amd64 and arm64 builds, zipped as upstream
  zips them, with a `sha256` checksums file.

Workflows:
- `release.yml` builds and tests a patch branch and publishes its release (run by hand or by
  the sync).
- `sync-upstream.yml` runs daily: on a new upstream release it rebases the patch series onto it
  (new branch `circitor/v<new>`), releases it, and asks for the scanner's install script to be
  bumped: a PR in Circitor-io/scanner, made with the `SCANNER_REPO_TOKEN` secret (a
  fine-grained token with contents and pull-request write on that repo only); without it, an
  issue here. A rebase that fails opens an issue here instead.
