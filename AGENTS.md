# AGENTS.md — cpa-freetier2api-plugin (karlorz fork)

GitHub fork of Likhixang/cpa-freetier2api-plugin. Current upstream baseline: tag `v0.1.53` (tag commit `56509a3`) plus the follow-up registry-claim docs correction `d8a1bcd`; local `main` before the staged merge is `d57b9c7`. Preserve the WorkBuddy global `/v2/report` 10001 overlay, hidden default state directory, and fake-host isolation of credential-creation tests. Local release `v0.1.51-local.1` under `dist/releases/` is historical.

Read `docs/FORK.md` before any git or release action.

## Remotes

- `origin` = https://github.com/karlorz/cpa-freetier2api-plugin (push allowed)
- `upstream` = https://github.com/Likhixang/cpa-freetier2api-plugin (fetch only)

## Hard rule

Push to **karlorz origin** only. Do not push to Likhixang. Do not open a public PR to Likhixang unless the operator asks. Do not publish to plugin-store. GitHub fork releases on karlorz origin are authorized for this assignment; production deploy to kr01 remains a separate owner gate.

## Fork release

Proposed suffix tag `v0.1.53-0`, pending GitHub CI. Do not claim the release succeeded or was deployed before CI passes. Future routine releases use reviewed suffix tags (`vX.Y.Z-N`), each gated by fresh GitHub CI and preservation of the overlays below. Validation for this task is GitHub CI only.

## Overlay deploy (kr01, historical)

The facts below describe the existing production overlay; they are not part of the fork-release task.

1. Build linux/arm64 c-shared on kr01.
2. Backup `/root/cliproxyapi/plugins/linux/arm64/freetier2api-v0.1.49.so`.
3. Copy the new `.so` onto that same filename.
4. `systemctl --user restart cliproxyapi` only. Never the leftover system unit.

Recorded live overlay sha256 prefix: `3b235d7d3dc05409` (upstream v0.1.51 plus both local fixes, injected `main.pluginVersion=v0.1.51`). The v0.1.49 filename and store configuration remain pinned for the overlay. Rollback: `/root/backups/freetier2api-v0.1.51-local-20261128/`. Previous hidden-state overlay: `37aa0eab642a7d26`; previous check-in overlay: `12fff03b76a12789`.
