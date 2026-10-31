# Contributing to V-Router 🎉

Thanks for your interest in improving V-Router! This document explains the ground rules so everyone's work stays clean and safe.

## 🧭 Ground rules

1. **Never patch OpenWrt core.** All product changes live under `vrouter-feed/`. If a fix is needed in upstream OpenWrt or feeds, isolate it as a documented downstream patch and prepare it for upstream submission.
2. **Regression test every fix.** A bug fixed without a test will come back to bite us.
3. **Reproducibility first.** Builds depend only on the pinned OpenWrt commit (`64900e75…`) and the pinned feed commits in `resources/feeds-v25.12.conf`. Never switch to a moving branch.
4. **Isolation always.** Builds and toolchains run in the rootless-Podman container (`.container/dev.sh`); Python tooling uses `.venv`. Do not add host-global dependency instructions.
5. **No sensitive data.** Never commit keys, credentials, container storage, or build artifacts. If you accidentally stage one, remove it before the PR.

## 🛠️ Development flow

```bash
# prerequisites tests (isolation, config, translations, qemu stubs)
source .venv/bin/activate
python -m pytest tests/ -v

# CLI unit tests
cd vrouter-feed/vrouter-cli/src
go test ./output ./router ./i18n
```

## 🌐 Translations (EN 🇬🇧 / ID 🇮🇩)

- Every user-visible string needs an `msgid` in both catalogs:
  - `vrouter-feed/luci-app-vrouter/po/en/vrouter.po`
  - `vrouter-feed/luci-app-vrouter/po/id/vrouter.po`
- English is the fallback; missing Indonesian strings must not break the UI.
- Run `python -m pytest tests/luci/ -v` before submitting.

## 📬 Submitting

1. Fork → create a feature branch (`feat/…`, `fix/…`, `docs/…`)
2. Make the change, add tests
3. Run the full test suite locally
4. Open a PR with the provided [PR template](.github/PULL_REQUEST_TEMPLATE.md)

## 🔎 Commit style

Conventional Commits, e.g. `feat: enroll SQM defaults`, `fix: reject unsolicited WAN input`, `ci: gate …`.

## 📄 Licensing

By contributing, you agree your work is released under the project's **GPL-2.0** license.
