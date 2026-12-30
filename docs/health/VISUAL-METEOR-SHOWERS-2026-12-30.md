# Visual-only natural meteor showers — 30 December 2026

User requested meteors be non-destructive to people, creatures and everything else, then explicitly selected RANDOM SKY SHOWERS ONLY. Combat meteor spells retain their original behavior.

## Patch

Myths & Magic1.0.9 BPd40f5cf2-861b-4815-847d-296ca7db92ec: only scripts/misc/meteorShower.js and entities/utility/meteorite.json changed. Shower script impact callback now only plays the existing sounds/particles and removes its projectile. Removed AOE damage, fire, knockback, fallen-meteor placement, impact ticking-area creation, light-block placement and snow-clearing commands. Natural mm:world_meteor component group drops its breaking/light timer and overrides the native projectile with an empty on_hit map (no impact_damage at all), no reflection and no pushability. Base projectile/regular spell components and magicPassive.js/magicTriggered.js unchanged. Original UUIDs, manifests, versions, pack selection and resources preserved; server-side patch reload requires restart. Existing fallen blocks/fire or damage are not undone by this change.

An initial zero-damage native prototype preserved health but still emitted hurt notifications, exposing an existing uninitialized-scoreboard-objective issue in magicPassive.js199. Revised patch removes the damage subcomponent entirely. Do not regress to damage0; unrelated upstream objective handling remains an open issue, not patched here.

## Verification

Six Node regression checks failed appropriately against original behavior (5fail/1pass), then passed patched behavior. A stricter test rejected the zero-damage prototype; final6/6pass. VM tests reject harmful dimension access, verify block/entity impacts are visual-only, suppress the light-event terrain path and leave spell callbacks outside the shower handler. JSON assertions verify group-level safety and unchanged damaging base spell projectile. Patched Test live files passed final6/6. Both combat script files hash-match Survival originals.

Temporary native Test probe fired3natural meteors over a cow, blocks including leaves/snow, an armor stand and a dropped diamond. Final result: pass=true, blocksUnchanged=true, cowHealthUnchanged=true, armorStandAndItemSurvive=true, allThreeMeteorsRemoved=true, hurtEvents=0. This is bounded native evidence plus source-path removal, not a claim every possible third-party interaction was exhaustively simulated. Test currently had another addon selection, so MythsBP/RP were temporarily activated alongside it for the probe. Original TestBP/RP activation bytes restored and temporary diagnostic pack removed after testing. Probe fixtures restored their sampled original blocks and removed their actors. Test's inactive Myths pack files retain the tested patch for future activation. No production world copied/restored/deleted.

## Deployment state at12:28UTC

Creative was empty, gated atomically, patched, restarted and nativeReady12:27:23/PID19648. No meteor parse/script error in its inspected new startup. Backup C:/MinecraftServers/MultiServer/backups/visual-meteors-creative-20261230-122641. Survival still2players/PID17900: NOT PATCHED YET. Hidden local workerPID22028 waits for an empty Ready world, then uses the atomic admission gate before changing either file; original SHA guards prevent overwriting newer external modifications. Live worker started30Dec12:26UTC and runs for at most24hours. It writes latest state to G:/My Drive/Minecraft Server Setup/Add-on Compatibility Patches/2026-12-30-Visual-Meteors/Deployment.json. Check result and process liveness after deadline; do not assume pending means applied. No players kicked. Initial worker's older PowerShell module-loading error occurred BEFORE edits and was corrected by using the current PowerShell runtime. No UAC prompt needed. Worker launch/paths under private work/run-visual-meteor-deployment.ps1; retain staging while pending.

BP source record marked locally_modified=true, preserving provider fields and protecting this custom patch from API replacement. Resources unchanged. Other independently managed addon changes, including newer Havenward, preserved. Installer/application unchanged; addon-only modification.

## Durable files

G:/My Drive/Minecraft Server Setup/Add-on Compatibility Patches/2026-12-30-Visual-Meteors contains original/patched files, SHA256 map, native result/log, deployment state, recipes and verified paired Myths-Magic-1.0.9-Visual-Showers-Local.mcaddon. Bundle29994063bytes; SHA256c6f80578d83983164cdf3ee42b19681a4a77ae7d8d5e62c6f3120dd4be376536; complete ZIP CRC reread and BP manifest UUID checked. No claim Defender scan performed. Reproducible patch/deployment scripts and regression/native probes are in scripts/tools and scripts/tests. No private worlds/accounts/log identities committed to GitHub. Latest paired addon alias is under G:Releases/Custom Addons. GitHub branch codex/online-private-access; current commit/source archive recorded in CURRENT-VERSION.json.

## Deployment completion verified18:02UTC

Survival applied12:53:22UTC after empty-world gating; original2files backed up underC:/MinecraftServers/MultiServer/backups/visual-meteors-survival-20261230-125322. All4livefile hashes inSurvival+Creativematchtestedfinalpatch. BothReady/0players atverification; latestSurvivalnativeReady12:59:20 after cleanstartup. Earlierpendingstateaboveis historical. No additional restart performed. Deployment.json remains authoritative actualreceipt.
