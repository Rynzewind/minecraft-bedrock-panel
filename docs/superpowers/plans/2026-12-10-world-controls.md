# Configured World Controls Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development or superpowers:executing-plans to implement task by task. Steps use checkbox syntax.

**Goal:** All configured worlds, including Test, work throughout the panel; worlds can be persistently disabled without deletion or a toggle-triggered backup.
**Architecture:** Add backwards-compatible `config.Server.Disabled` (default false), persist it atomically in the existing config, and expose it in `supervisor.Status.Disabled`. One shared supervisor state gates lifecycle and admission. Generate UI world choices from configuration. Scheduled snapshots omit disabled worlds and rewrite their staged metadata to remain restorable; manual full snapshots retain them.
**Tech stack:** Go, Windows Walk, existing named-pipe admin API, existing snapshot/release tools.
**Spec:** ../specs/2026-12-10-world-controls.md

## Global constraints
- Existing worlds default enabled; Test remains LAN-only unless explicitly configured otherwise.
- Disable stops/hides only the selected empty world; retain files/add-ons/settings/identity and create no backup.
- Disabled worlds are skipped by automatic starts, recovery, updates and scheduled backups; re-enable starts the saved world.
- Manual add-on management and manual full snapshots can still target disabled worlds.
- Preserve Survival-specific eligibility monitoring and mandatory five-minute cleanup.
- No auth weakening, security-rule disabling, connected-player restarts, private runtime data in GitHub, or Desktop installers.
- Publish reviewed/tested/scanned/checksummed release and handover to existing Drive destination and working GitHub branch.

## Review focus
- Old two-world configuration and default-false Disabled remain fully compatible.
- Concurrent disable/login/start/snapshot operations cannot admit players or restart disabled worlds.
- Disabled/stopped Test cannot block startup/readiness/Friends protection for the enabled worlds.
- Scheduled backup omissions are explicit and metadata is self-consistent/restorable, with no silent empty-world substitution.
- UI dynamically handles 1, 3 and 4 configured worlds without clipped rows or wrong-world actions.

### Task 1 — persistent availability and lifecycle
**Owner/files:** backend implementer: internal/config (add disabled.go/test), internal/supervisor, internal/fleet, internal/accounts, internal/service (new worlds.go/test, controller and automatic/update handling), internal/serverupdate only as needed for automatic selection.
**Interfaces:** `config.Server.Disabled bool` JSON `disabled,omitempty`; `supervisor.Status.Disabled bool`; `(*supervisor.Manager).SetDisabled(id string, disabled bool) error` and status/start honor it; `(*service.Controller).SetServerConfigPath(path string)`; admin `server.set_enabled` params `{server_id,enabled}`. `config.SetServerDisabled(path,id,disabled) error` atomically preserves other settings with no backup. `(*accounts.Manager).SetServerDisabledChecker(func(string) bool)` rejects disabled leases before token acquisition. Root will wire this callback and config path. Avoid editing root cmd or GUI/migration files.
- [ ] Write/run failing tests for persistent toggle/default compatibility, unknown world, refusal while players/leases active, no backup/deletion, restart/recovery/Start All skip, admission denial, automatic idle/update filtering with disabled Test.
- [ ] Implement focused methods, serialized with existing controller operation lock and account maintenance admission lock. Disabling persists/gates before clean stop and rolls back state on failure; enabling clears disabled and starts selected world. Preserve state across other status transitions. Automatic native updates must skip disabled targets, while explicit manual maintenance retains existing behavior.
- [ ] Run focused package suites; report all changed interfaces/tests and any integration issues. Do not commit/deploy.

### Task 2 — configured-world UI throughout
**Owner/files:** UI implementer owns cmd/nethernet-multi-server-admin/*.go and UI tests only.
**Consumes:** Task1 status.Disabled and server.set_enabled API. Existing a.cfg.Servers supplies all configured choices.
- [ ] Write/run failing model/choice/action tests for arbitrary third and fourth worlds and disabled row control.
- [ ] Replace fixed Creative/Survival choices/columns/actions in content packs, addon overview/settings/quick update, accounts grants, Online settings/access/log filters and summary with configured-world IDs/names. Do not duplicate another Test-specific branch. Keep inherently Survival achievement behavior specific.
- [ ] Use a selected-world action row for pack enable/disable/required/optional/apply/cancel to avoid horizontal growth. Keep pending/action states mapped to selected world. Disabled worlds remain selectable for manual pack management.
- [ ] Add persistent Enable/Disable world control on Servers, disabled row/status, no Start for disabled row, and clear empty-world refusal/error messages. Call server.set_enabled, refresh status, no implicit backup. Show controls for all configured worlds; never automatically turn on Test Friends.
- [ ] Run admin package tests and report validation. Do not edit backend/root/migration, commit or deploy.

### Task 3 — scheduled snapshot exclusion
**Owner/files:** snapshot implementer owns internal/migration and snapshot-only tests. Config.Disabled will exist from Task1.
- [ ] Write/run failing scheduled-versus-manual inclusion and archive restoration-consistency tests using disabled Test with sentinel world bytes.
- [ ] Only Kind=scheduled omits disabled server data (before traversal/copy), including world runtime folder and world-specific identity as appropriate. Manual full snapshots remain complete. Do not change live configuration or create backups merely because availability toggled.
- [ ] Rewrite staged config/online settings and installation-network metadata to describe only included worlds; prune excluded permissions/aliases safely. Rehash modified staged file entries. Record excluded world IDs in manifest/backup metadata and surface clear warnings. Avoid missing-world placeholders or references to omitted data. Handle all-disabled scheduling explicitly without corrupt/empty pretending-to-be-full archive.
- [ ] Test VerifyArchive and restore/rebase consistency, exclusions, preservation of enabled worlds and manual behavior. Do not edit GUI/root/service lifecycle, commit or deploy.

### Task 4 — shared runtime integration (root)
**Files:** cmd/nethernet-multi-server/main.go, network.go, online_runtime.go/tests; internal/lan/service.go/signaling.go/tests; internal/proxy/listeners.go/tests as needed.
- [ ] Wire config path/account disabled checker and shared availability into LAN advertisement/dispatch and listener pre-pack admission. Disabled world never advertised or admitted.
- [ ] Startup endpoint readiness ignores disabled worlds; remaining worlds still start. Online desired/admission/protection planning uses current disabled state so stopped Test cannot block original broadcasters. Retain host protection rules; no security bypass.
- [ ] Test disabled Test with two enabled originals and subsequent re-enable, including restart configuration and unrelated scoped block evidence.

### Task 5 — integration, review and delivery (root)
- [ ] Collect task reports, inspect diffs, run full root/isolated Online/vendored tests and independent spec/code review. Fix actionable important findings, add regressions, repeat affected checks.
- [ ] Build complete release; test native UI world choices/geometry at current scaling and persistence controls using fixtures and inspected images. Never change player data for verification.
- [ ] Run single-EXE harness and Defender scan; publish checked installer/source/manifest/version/handover in Drive with previous deliverables archived.
- [ ] Install aligned release only while worlds empty, preserve current enabled/disabled/running state, verify no toggle backup/deletion, restore existing broadcasting/protection and confirm Test manual add-on staging.
- [ ] Commit/push only validated public source/docs, verify remote HEAD and clean checkout, update installed/G handovers. Report limitations honestly.
