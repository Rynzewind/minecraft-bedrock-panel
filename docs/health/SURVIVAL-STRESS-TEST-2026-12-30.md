# Survival clone stress test — 30 December 2026

## Scope and safety

User authorized replacing Test's current world without backing it up, copying Survival and waiting for Survival to be empty before heavy testing. Both worlds were empty and stopped through the atomic empty-world availability gate for a consistent filesystem copy. Survival was restored immediately afterwards. Only Test's exact `worlds/Test World` directory was removed; production world data was not deleted or restored.

The clone includes the saved world database/player state, identical world activation lists (20 behavior / 18 resource packs) and copied pack folders. Exact active UUID/version references resolve, both patched addon payload trees match the source, and native BDS executable hashes match. Versions under test: Atlas1.0.74 and Havenward1.1.2 on BDS1.26.70.3. Havenward reports loading8saved claim records. This is a fixed copy, not a live mirror of subsequent production changes.

Automated console tests keep managed Test disabled and launch only its executable with owned stdin/stdout. Survival player presence is checked approximately every5seconds, plus between spawn batches; activity defers/aborts the Test workload. A1.5GiB free-memory floor also aborts. There is a polling interval, so this is prompt interruption rather than an atomic global admission lock. Test is returned to managed operation only after the owned process exits. No authentication bypass, bots, changes to production addons, or watchdog suppression.

Test retains its separate network identity and diagnostic configuration, including cheats/operator permission and console content logging. Client-side chunk generation is false on Test, true on Survival at preparation. Consequently these results are not an exact production client-loading benchmark. The complete production addon stack is retained; no additional diagnostic behavior pack is inserted.

## Automated workload

Three cold process starts with30seconds observation after readiness each. Third cycle adds two radius2 ticking areas in remote copied-world terrain, a small platform/clearance/roof and160alternating zombie/cow spawn requests. Then a300second soak, cleanup and20seconds recovery. Process CPU/private memory/working set and console game-time queries are recorded. Game-time advancement estimates average tick throughput; it cannot establish worst-case per-tick latency or profile individual addon functions.

Harness preparation encountered two conservative aborts: rejecting its own external Test PID, then a stale panel PID after clean exit. Both were corrected before the complete run. During the measured run nearest-entity tagging collided34times; all160summons succeeded, but this is not proof160entities stayed alive throughout. The selector was corrected for future runs, and explicit cleanup of the isolated spawn area is required before client testing. Do not classify harness tag errors as addon failures or silently include aborted runs as successful cycles.

## Required client tier

User agreed to join Test on PS5 or Switch once notified. Verify the entry says Test. Inventory, positions, maps and claims reflect the copied Survival state; all subsequent test changes stay on Test.

1. Observe normal movement for2minutes near existing builds/claims; report stutters or disconnects.
2. Open Atlas repeatedly, pan/zoom, close/reopen and travel into previously unmapped terrain for5–10minutes. Use normal supported controls. Try two real clients concurrently if available; synthetic entities do not execute player-specific map code.
3. Visit existing Havenward claims, cross boundaries and use goggles/boundary displays. Exercise normal owner/guest interactions and nearby mob activity; avoid deleting claims as a test shortcut.
4. Combine mapping/claim activity with normal machines, portals/storage and exploration. Record approximate time and actions if a stall occurs so logs can be correlated.
5. Rejoin, then test a longer30–60minute real-player session if the shorter tier is stable. Production must remain empty during heavy shared-host workloads; pause if production players return.

No finite pass guarantees crash-free operation. A no-player soak does not validate Atlas player rendering, claim interaction, real console transport/resource loading, or a maximum-player scenario. Those results remain pending until observed.

## Evidence and current outcome

Private raw evidence and result files: `G:/My Drive/Minecraft Server Setup/Stress Tests/2026-12-30-Survival-Clone`. Do not commit copied worlds, raw account/player identifiers or private runtime data. Reusable harness: `scripts/tools/Test-SurvivalCloneStress.ps1`. Automated outcome will be appended after completion; client tier is pending.

## Completed automated tier

Measured run10:06:11–10:14:19UTC completed without watchdog errors. Cold-start readiness8.82s,7.82s,8.17s. Average game-time throughput20.043/20.056/19.980TPS across the three cycles (small >20rounding/scheduling variation is not a faster tick-rate setting). Peak working set1.022GiB; timed-soak average CPU0.776logical-core equivalents.160summons succeeded; survival of all160for the full interval was not established. Samples are5second averages and do not prove low worst-case latency. Separate cleanup run10:14:32–10:15:04 removed remaining remote-area zombies/cows and its temporary ticking area; original3ticking areas retained. Test then enabled under the normal panel for real-client testing. No broad addon stability guarantee or player-path pass is claimed.

Production remained empty during sampled gates. A separate clean Survival stop/restart was observed10:07:34, with new native Ready10:08:18; no watchdog message in that transition. The stress harness did not issue that stop. Production live Atlas/Havenward files were not modified. Installer/application unchanged; this is operational diagnostic tooling only. User has agreed to console testing; player tier remains pending.

## Client feedback — 30 December 2026 10:31UTC

User reports Test seems to work: mobs spawned in base instantly disappear and minimap stutters; accepts smoother server operation over minimap smoothness. Hostile disappearance is consistent with Havenward's intentional entitySpawn removal inside removeNewHostiles claim bounds (hostiles.js154+, hostile-rules.js exclusionBounds); this does not explain passive mobs, if any. Atlas has a shared2ms/2row minimap render budget and12tick movement refresh gate, consistent with stepped visual updates but not proof of exact stutter cause. No addon settings or budgets changed.

Read-only Test log check found no watchdog message in current managed session, but a separate runtime error at10:29:05.422: [Havenward Totems Behavior1.1.2] InvalidEntityError: Failed to get property 'dimension' due to Entity being invalid (has the Entity been removed?), at <anonymous> (hostiles.js:155:41). Spawn callback accesses entity.dimension before validity checks/exception guard. Maintainer should handle invalid entities safely at callback entry and around native property accesses; do not disable claim protection. No proof which actor removed this entity. No live patch deployed here. User acceptance is a short client smoke test, not exhaustive multiplayer/long-duration stability certification. BothTest/SurvivalReady/0players at inspection.
