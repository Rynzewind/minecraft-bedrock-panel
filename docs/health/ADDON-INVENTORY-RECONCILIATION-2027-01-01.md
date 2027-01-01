# Add-on inventory reconciliation and approved production update - 1 January 2027

Survival and Creative now have the same approved set: **28 add-ons, 50 independently versioned components (26 BP, 24 RP)**. Both are Ready with no pending changes. Fresh Bedrock startup logs confirm all 26 BP versions on each. The 24 resource components match installed manifests and active configuration; Bedrock's Pack Stack log does not separately prove RP loading. No new PS5/gameplay/Vibrant Visuals result is claimed.

## Authority and scope

The initial investigation was read-only on Survival, Creative, Test and Pixlmon Test. No production changes were made until the user's later instruction explicitly requested the most recent authorised add-ons on Survival and Creative. The selected set is the union of their current active packs and the exact successfully deployed set preserved in the manager's pre-rollback Survival backup. The highest version supported by this production evidence was selected independently for every UUID. Test-only kits, unreleased development candidates and unrelated disabled historical imports were excluded. This is the latest **authorised local production set**, not a claim that every public marketplace/API version was researched.

## Confirmed root cause

`packs.list` previously returned only `state.Packs` and cached Enabled/EnabledVersions. There was no live manifest/activation reconciliation. `ensureVersions` seeded versions once, then retained old pins. The old Apply removed every known UUID from the live selection and rebuilt the whole known set using cached assignments, copying cached pack bytes and deleting known disabled directories even during an unrelated apply. Unknown UUIDs survived, but already-catalogued externally updated packs did not. Invalid activation JSON was also swallowed by the old reader.

At **15:32:44 UTC on 1 January**, the manager's apply transaction backed up Survival with Havenward BP/RP **1.1.3**, Runefount BP/RP **1.1.5** and Custom Music Discs BP/RP **1.2.2** enabled. Its backup contains those deployed bytes. Earlier logs through13:19 loaded those behaviour versions; subsequent logs from15:45 load Havenward **1.0.1** and omit Runefount/Custom Music Discs. The saved catalogue instead pinned Havenward1.0.1 and marked the other two disabled. This confirms the stale replay path contributed to the rollback/disablement. The available evidence does not identify which UI action or automation originally initiated that pending apply.

Evidence directory: `C:/MinecraftServers/MultiServer/content-staging/backups/survival/20270101-153244.837738800`; historical/startup log files and configuration hashes are recorded in the companion audit JSON.

## Before and after

| Server | Initially configured components | Active UUIDs missing from old catalogue | Final configured components |
|---|---:|---:|---|
| creative | 36 | 6 | 50 |
| survival | 46 | 14 | 50 |
| test | 50 | 13 | unchanged; excluded from rollout |
| pixlmon-test | 2 | 2 | unchanged; excluded from rollout |

Better Backpacks actually ran1.10.7 while the library advertised1.10.3. Atlas differed legitimately between servers: Survival1.0.74 and Creative1.0.55. The update moves Creative to approved1.0.74. Survival's Sky Island Builder/Spire Builder were already enabled at audit time and were preserved; these are separate UUIDs from the main Runefount addon that had been disabled.

## Final approved list

These are **manifest component versions**. Product names sometimes carry a different display release number (GraveV2.0.8, Modern Furniture14.1, Pet Furniture3.3.3, Prizma2.2); no manifests were rewritten to make display numbers match. BP/RP version differences are intentional and preserved.

| Add-on | BP manifest | RP manifest | Survival | Creative |
|---|---|---|---|---|
| Airplanes | 1.7.0 | 1.7.0 | Active | Active |
| Alterstone Stairs | 1.0.2 | 1.0.2 | Active | Active |
| Alp's Vein Miner (Azalea/Log Fortune patch) | 1.6.3 | - | Active | Active |
| Better Backpacks | 1.10.7 | 1.10.7 | Active | Active |
| BioScape | 2.3.0 | 2.3.0 | Active | Active |
| Custom Music Discs | 1.2.2 | 1.2.2 | Active | Active |
| Dynamic Light + Offhand Torch | 1.4.0 | 1.4.0 | Active | Active |
| Field Accessories | 1.1.158 | 1.1.158 | Active | Active |
| Grave Add-On V2.0.8 | 1.0.0 | 1.0.0 | Active | Active |
| Grappling Hook | 1.0.3 | 1.0.1 | Active | Active |
| Havenward Totems | 1.1.3 | 1.1.3 | Active | Active |
| Leaves Decay | 1.0.1 | - | Active | Active |
| MachineCraft (local VV compatibility) | 4.0.1 | 4.0.1 | Active | Active |
| Modern Furniture WE 14.1 (local graphics preserved) | 1.0.3 | 1.0.3 | Active | Active |
| Alylica's Myths & Magic (local meteor customisation preserved) | 1.0.9 | 1.0.9 | Active | Active |
| OpenBlocks Elevator | 2.2.0 | 2.2.0 | Active | Active |
| Pet Furniture WE 3.3.3 | - | 1.0.1 | Active | Active |
| Portable Boombox | 1.5.7 | 1.5.6 | Active | Active |
| Prizma Visuals 2.2 (custom RP identity) | - | 1.0.14 | Active | Active |
| ProPortals (local VV compatibility) | 1.0.2 | 1.0.2 | Active | Active |
| Runefount | 1.1.5 | 1.1.5 | Active | Active |
| Runefount Sky Island Builder | 1.1.0 | - | Active | Active |
| Runefount Spire Builder | 1.0.0 | - | Active | Active |
| Security Cameras | 5.3.0 | 5.3.0 | Active | Active |
| Simple Storage | 1.0.0 | 1.0.0 | Active | Active |
| Vanilla+ | 0.1.64 | 0.1.64 | Active | Active |
| Wall TV | 1.1.0 | 1.1.0 | Active | Active |
| Wayfarer's Atlas | 1.0.74 | 1.0.74 | Active | Active |

Dark Mode remains a separate per-player resource pack1.2.5. It is not added to either world-wide gameplay activation list and is not part of these50 components. Existing player opt-ins and pack enforcement remain intact.

## Permanent manager changes

- Live, UUID-based discovery scans each managed world's BP/RP directories, regardless of folder name, plus both active-world activation documents. Historical engine packs are counted separately, not mislabelled as addons.
- `packs.list` and GUI consume the same reconciled rows. Every world has its own installed versions/paths, configured version/enabled flag, current or historical startup evidence, missing/failed/version-mismatch issues, pending operations and restart indicators. Group IDs relate dependency-linked components without forcing their versions to be equal.
- Reconciliation runs at startup, on runtime changes and within five seconds of external changes; Refresh / rescan forces it immediately. Read-only reconciliation does not activate, restore, import or rewrite packs. Resource asset trees are not repeatedly statted just to infer backend restart needs.
- Applying changes re-reads the world, merges only staged UUIDs and preserves unrelated rows, unknown JSON fields and existing relative order. Equal-version live packs are retained rather than recopied from a stale cache. Explicit disable retains installed files. Active/newer versions cannot be silently downgraded.
- Pending operations retain target/source content fingerprints; changed inputs, stale legacy pins and changed update reviews are refused. A fresh comparison occurs after backup and immediately before atomic configuration replacement.
- Configuration and selected directory backups are hash-verified. Rollback will not knowingly overwrite a third party's newer edit. A per-server exclusive deployment lock coordinates cooperating external threads. The shared addon AGENTS.md now documents the same empty-world, lock, merge, version-bump, backup and rescan workflow.
- MachineCraft's translation-key-plus-compatibility suffix is resolved for display without changing its manifest bytes. Locally customised graphics and meteor safety files are retained.

Filesystem writers that ignore the shared lock cannot be made perfectly atomic with a multi-file transaction. Optimistic hash checks narrow and reject detected races; direct development threads should follow the documented lock protocol. New discovered packs can be controlled in-place; copying them onto a world where they are absent requires an explicitly approved archive import, rather than implicitly promoting an unapproved Test build.

## Validation and deployment

New regression tests first reproduced stale replay, external edit loss, retained-folder downgrade and untranslated suffixed names, then passed. Tests cover independent world/BP/RP versions, arbitrary folders, discovery after external publication, malformed JSON, missing/version-mismatched packs, qualified startup evidence, stale review/pending rejection, failure rollback and retained disabled files. Full root suite passed; final affected-package checks and vet passed after hardening. The real Test-directory diagnostic enabled then disabled a temporary script-free fixture through the new manager: existing external selections/order survived, disabled files were retained, original Test configuration bytes were restored and production PIDs/configuration did not change during that diagnostic. No Test/Pixlmon add-on update rollout was performed.

All22 production copy/update sources were compared against the approved bytes before deployment. Survival completed16:47:18UTC and Creative16:47:49UTC after each independently emptied and was admission-gated/stopped. A final helper hardening refresh at16:58 preserved properties and selections. Both enabled sets were rechecked against every requested UUID/version and startup logs. The pre-rollout meteor script/entity bytes were verified unchanged on both worlds. No UAC prompt was required.

Local verified pack/config transaction backups are under content-staging/backups/{survival,creative}/20270101-1647*. Helper rollback binaries are in MultiServer/backups/migration-panel-20270101-165802-370 (prior reconciliation build) and migration-panel-20270101-164006-110 (pre-reconciliation build). Do not restore the pre-fix helper during ordinary repair; it contains the stale replay bug.

## Outstanding decisions and limits

- No production missing/failed/version-mismatched components or pending restarts were found in the post-rollout audit. Runtime/player-specific gameplay and the newly combined stack's PS5/Vibrant Visuals behaviour have not been retested.
- Creative's Xbox Friends broadcaster still reports authentication required; reauthenticate it in Accounts. LAN/backend readiness is unaffected. Survival's Friends advertiser is active, but a new external join was not tested.
- Test and Pixlmon Test add-on selections were left unchanged for the production rollout as requested. Their complete initial read-only audit remains included; old/test-only versions have not been automatically promoted or restored.
- The previous Dark Mode acceptance still lacks two real simultaneous accounts and a PS5/Vibrant Visuals result. The tested/scanned updated installer is published in its release folder; promotion over the root stable installer remains held for that prior gate or an explicit waiver. The installed manager and its release package contain this inventory repair.
