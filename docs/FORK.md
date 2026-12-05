# karlorz fork — local fixes on Likhixang v0.1.53

This checkout is a GitHub fork of https://github.com/Likhixang/cpa-freetier2api-plugin. Current upstream baseline is tag `v0.1.53` (tag commit `56509a3`) plus the follow-up registry-claim docs correction `d8a1bcd`, integrated on top of fork `main` at `d57b9c7`. The fork preserves the WorkBuddy global `/v2/report` 10001 patch, the hidden default state-directory fix, and fake-host isolation of the AutoClaw credential-creation integration test, with assertions on its save callback and absence of a disk credential.

## Baseline refs

| Ref | Commit | Note |
|-----|--------|------|
| Upstream tag `v0.1.53` | `56509a3` | Tagged upstream release commit (annotated tag object `57b2a0a`) |
| Upstream `main` | `d8a1bcd` | `docs: Remove unverified official registry listing claims`; one commit after the tag |
| Local `main` | `d57b9c7` | Fork main before the staged merge commit |

The historical native linux/arm64 build on kr01 injects `main.pluginVersion=v0.1.51`; upstream's un-injected fallback is still `0.1.50`. The existing v0.1.49 filename and store pin remain in use for the current overlay. Those build and overlay details are historical production facts, not part of the fork-release task.

## Remotes

| Remote | URL | Push |
|--------|-----|------|
| origin | https://github.com/karlorz/cpa-freetier2api-plugin | allowed |
| upstream | https://github.com/Likhixang/cpa-freetier2api-plugin | disabled |

Observed on host macos-dev: `/Users/karlchow/Desktop/code/cpa-freetier2api-plugin`

## Paths (historical kr01 production overlay)

| Role | Path |
|------|------|
| Live overlay (kr01) | `/root/cliproxyapi/plugins/linux/arm64/freetier2api-v0.1.49.so` |
| Stock backup (kr01) | `freetier2api-v0.1.49.so.bak-checkin-20261110` |
| Built linux/arm64 `.so` (gitignored) | `dist/freetier2api.so` |
| Overlay sha256 | `3b235d7d3dc05409ca0ee8d0401c581b10ae455ca3dce60c5693d01046f27298` (v0.1.51 plus both local fixes) |
| Previous hidden-state overlay | `37aa0eab642a7d26828fb5d842540b4debd3690cc0eaeda5c6776f22d9cb99a2` |
| Rollback backup | `/root/backups/freetier2api-v0.1.51-local-20261128/` (previous `.so`, `config.yaml`, plugin state archive, sanitized baseline, checksums) |
| Native build source | `/root/src/cpa-freetier2api-plugin-v0.1.51-local-20261128` |
| Management page | https://clifree.karldigi.dev/omc/plugin-pages/freetier2api/0 |

## Forbidden

- `git push upstream` / any push to Likhixang
- Public PR to Likhixang unless the operator asks
- plugin-store publish / `registry.json` upload
- Deploying to kr01 production without a separate owner gate
- Relabeling the live `.so` away from `v0.1.49` unless the operator asks
- Claiming a fork release succeeded or was deployed before GitHub CI passes

A plugin-store reinstall or upgrade would overwrite the local fixes. Build from the combined source for future updates.

## Fork release

Fork releases belong on karlorz origin only. The proposed suffix tag for the current baseline is `v0.1.53-0`; it is pending GitHub CI and has not been created, published, or deployed. Validation for this assignment is GitHub CI only.

Routine for later releases: review the upstream merge, preserve the overlays listed here, pass fresh GitHub CI on the merge commit, then create and publish the next reviewed suffix tag (`vX.Y.Z-N`) on karlorz origin. A suffix release never implies a kr01 production deploy; production deployment remains a separate owner gate.

## 2026-11-28 verification (historical)

Native Go 1.25.0 on kr01 passed `go test ./... -count=1 -timeout 300s`, `go vet ./...`, and race tests for `internal/core`, `internal/state`, `internal/auth`, `internal/tasks`, and `internal/admin`. Build command:

```bash
CGO_ENABLED=1 go build -buildmode=c-shared -trimpath \
  -ldflags '-s -w -X main.pluginVersion=v0.1.51' \
  -o dist/freetier2api.so .
```

After the user-service restart, the management API reported `v0.1.51`, active registration, 17 OAuth entries, seven accounts, and 32 global models. Settings, schedules, six check-in dates for 2026-11-28, credential filenames, machine salt, and the hidden state directory matched the pre-update baseline. CPA health and console HTML returned HTTP 200. Configuration was byte-identical to its backup. Correction: the AutoClaw expired-session row was created by the integration test at 22:31:50 CST during update preparation. It exactly matched the test's dummy credentials. The local-release test fix routes this write to the fake host and verifies no credential appears in its temporary working directory. A fresh billing beacon remains unverified because all six WorkBuddy accounts had already checked in.

## Allowed

- `git push origin` (karlorz fork)
- `git fetch upstream` then merge/rebase locally when asked
- GitHub fork release on karlorz origin, authorized for this assignment with proposed tag `v0.1.53-0`, pending GitHub CI
- linux/arm64 c-shared rebuild on kr01, then overlay copy + `systemctl --user restart cliproxyapi`, only under a separate production-deploy owner gate
- Do **not** restart the leftover **system** unit (port 8317 bind race)

## Local release (historical)

Local release version: `v0.1.51-local.1`. Artifacts were written under `dist/releases/v0.1.51-local.1/`, with one-library ZIP archives and `checksums.txt`. Native macOS ARM64 builds ran on macos-dev; native Linux ARM64 builds ran on kr01 in a separate source directory. Build metadata was injected with `-X main.pluginVersion=v0.1.51-local.1`.

Each release directory includes release notes and a source archive pinned to the build commit. The local Git tag records that source commit. The existing production overlay is recorded separately above.

## Patch files

- `internal/vendors/workbuddy/tasks.go` — `billingChatRequestSendEvent` (arrays, required zero-fields, `deepseek-v4.1-flash`, dashed UUIDv7)
- `internal/vendors/workbuddy/tasks_test.go`
- `internal/admin/config.go`, `config_test.go`, `tests/integration/plugin_models_test.go` — hidden default state directory and regression tests
- `tests/integration/credential_json_add_test.go` — in-memory credential save and no-disk-write regression assertions

Wiki: `projects/cliproxyapi/work/2026-11-10-freetier2api-global-beacon-private-fork/`
Query: `queries/2026-11-10-kr01-freetier2api-workbuddy-global-checkin-10001.md`
