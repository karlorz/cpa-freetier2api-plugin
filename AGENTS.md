# AGENTS.md — cpa-freetier2api-plugin (karlorz fork)

GitHub fork of Likhixang/cpa-freetier2api-plugin, integrated through upstream `v0.1.51` (`7d54e8a`). Preserve the WorkBuddy global `/v2/report` 10001 overlay, hidden default state directory, and fake-host isolation of credential-creation tests. Local release: `v0.1.51-local.1`, under `dist/releases/`.

Read `docs/FORK.md` before any git or release action.

## Remotes

- `origin` = https://github.com/karlorz/cpa-freetier2api-plugin (push allowed)
- `upstream` = https://github.com/Likhixang/cpa-freetier2api-plugin (fetch only)

## Hard rule

Push to **karlorz origin** only. Do not push to Likhixang. Do not open a public PR to Likhixang unless the operator asks. Do not GitHub-release. Do not publish to plugin-store.

## Overlay deploy (kr01)

1. Build linux/arm64 c-shared on kr01.
2. Backup `/root/cliproxyapi/plugins/linux/arm64/freetier2api-v0.1.49.so`.
3. Copy the new `.so` onto that same filename.
4. `systemctl --user restart cliproxyapi` only. Never the leftover system unit.

Live overlay sha256 prefix: `3b235d7d3dc05409` (upstream v0.1.51 plus both local fixes, injected `main.pluginVersion=v0.1.51`). The v0.1.49 filename and store configuration remain pinned for the overlay. Rollback: `/root/backups/freetier2api-v0.1.51-local-20261128/`. Previous hidden-state overlay: `37aa0eab642a7d26`; previous check-in overlay: `12fff03b76a12789`.
