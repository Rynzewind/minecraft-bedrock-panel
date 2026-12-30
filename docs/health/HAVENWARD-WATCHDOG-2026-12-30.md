# Havenward Totems watchdog handoff — 30 December 2026

Please investigate the DEPLOYED Havenward Totems Behavior 1.1.1 on our Survival server. Diagnose and prepare a fix in the addon source; do not edit/restart the live world while players are connected.

## Confirmed event

Bedrock Dedicated Server 1.26.70.3; helper protocol2259. BP UUID992a1410-82d7-42c9-b972-816adc674e86. Entry scripts/main.js. Minimum engine1.26.40; @minecraft/server2.12.0 and @minecraft/server-ui2.0.0.

```
[2026-12-30 08:31:02:855 INFO] Server started.
[2026-12-30 08:31:29:959 ERROR] [Watchdog] Unhandled critical exception of type 'Hang' in behavior pack 'Havenward Totems Behavior 1.1.1'
[2026-12-30 08:31:29:959 INFO] Server stop requested.
[2026-12-30 08:31:33:297 INFO] Stopping server...
Quit correctly
```

Failure was about27seconds after Server started. No player connection appears in this failed session log. There is no JS filename/line/call stack in the watchdog message. A specific function is NOT proven responsible.

## Review targets from deployed source (hypotheses)

- scripts/main.js:77 worldLoad callback enumerates saved dynamic-property IDs, JSON-parses owned records, validates/indexes all claims synchronously. Test cold startup with saved claims and malformed/large record collections. Property enumeration is within the addon API context; do not blame other addons' properties without evidence.
- scripts/main.js:135 reconcile, scheduled at171: up to4claims and8release records each20ticks. updateStone at119 uses dimension.getBlock before any explicit isChunkLoaded test; compare refreshCreativeHit's loaded-chunk guard. Check unloaded/unloading claim corners and native-call time. Catching normal exceptions does not establish protection against a watchdog hang.
- scripts/environment.js:20 extinguishNearby: dimension.getBlocks over an intersection of a25x25x15 neighbourhood (up to9,375positions per claim/player), output closest limit48. Called every10ticks for up to3players; output limits do not demonstrate a bounded native scan cost. Not necessarily active in this no-player failure.
- scripts/hostiles.js:99 recurring work every5ticks; up to4players, closest20endermen and48monsters each plus retry/teleport/block probes. Profile aggregate/native-call cost, especially many overlapping/nearby claim boxes. Existing caps are present; do not report an unbounded while-loop without reproducing one.
- Boundary drawing already limits nearby range/claims/drawn points. Measure before blaming the particle renderer.

Please add cheap phase timing/budget instrumentation and reproduce isolated cold starts with representative saved claim state. Yield/chunk expensive work, bound native queries and skip unloaded chunks as appropriate. The correct fix is not established from this static inspection.

## Preserve

Keep BP UUID, dynamic-property keys and existing ownership/claim data. Do not delete/reset claims, disable protections or suppress/cancel the watchdog as a substitute for fixing the hang. Compare source against this exact deployed snapshot before changing it. Native/full-script errors may need a controlled Test-world run, with explicit coordination.

## Separate issue already repaired

All three servers also showed Backend unavailable behind a resource-pack loading screen after restart. That was independently narrowed to native Bedrock UDP ports outside the old fixed firewall allow ranges. Host-only UDP allowances for the three BDS programs restored Survival joining WITHOUT changing Havenward. Existing external blocks remain and a fresh protection check passes. Do not treat that shared transport failure as proof Havenward caused all connection failures.

Survival was subsequently rejoined successfully; Havenward remains loaded and unmodified. No repair to the addon has been deployed by this investigation.

## Evidence

Exact live scripts and manifest are in Havenward-Deployed-1.1.1-Source.zip alongside Script-Hashes.json. These are source files only: no world database, claim contents, account stores or tokens. Full failed-session log remains C:/MinecraftServers/Survival/logs/20261230-083044-bedrock.log. Live BP root C:/MinecraftServers/Survival/behavior_packs/992a1410-82d7-42c9-b972-816adc674e86.## 30 December 2026 09:08UTC — Second player-session crash names Atlas, not Havenward

User reports players hung and server crashed again. Native Survival log20261230-084713-bedrock.log confirms [2026-12-30 09:03:32:918 ERROR] [Watchdog] Unhandled critical exception of type 'Hang' in behavior pack 'Wayfarer''s Atlas'. Server stop requested09:03:33.584; player sessions had joined08:49/08:51. This is distinct from the08:31Havenward watchdog and cannot be attributed to Havenward based on this log. Deployed Atlas manifest version1.0.72, BP22cf31bd-3e4b-4ccb-b743-45bfb9980345, API2.12.0. No JS call stack identifies the exact failing function. Do not infer shared cause from two pack names alone.

Panel automatically restarted Survival; new session20261230-090352-bedrock.log reaches Server started09:05:18.274. At09:08SurvivalRunning/Ready/PID21788/0players, CreativeRunning/Ready/PID18848/0players. No manual restart, addon edits, removals or watchdog changes. Atlas author should investigate its separate live hang with the exact deployed source, player mapping/render/save workload and native query timings; preserve personal map state. Havenward handoff remains valid for earlier incident only.
