## 25 December 2026 — Normal worlds restored; optional-pack Test comparison pending

Direct native comparison complete: user says fully closing Minecraft and rejoining still downloads; also happens on a Realm, and both Switch 1 and 2. Not specific to our gateway, host or Survival's full collection. No verified server fix. User confirmed leaving native test. Native retained a stale unfinished join count, so its graceful finish marker did not advance; after confirming user left, a path-verified elevated cleanup ended ONLY disposable native PID1428. The native controller then restored normal worlds and removed its scoped temporary firewall rules and network-maintenance marker. Verified Creative and Survival Running/Ready; Survival startup log confirms view-distance12. One-time view12 watcher result updated complete after verification. Original Test restored disabled, stopped, active RP/BP lists empty; original texturepack-required policy verified true from pre-test properties backup. No original world files deleted and no app code/installer change.

User then requests further tests ONLY on Test so people can rejoin Survival. Prepared next bounded comparison: Test enabled with the SAME tiny Havenward Totems RP c1ba359f-aab0-4b6e-b5da-958d05a54812 and companion BP 992a1410-82d7-42c9-b972-816adc674e86, but texturepack-required=false. Survival PID20672 and Creative PID14304 unchanged during Test setup. User must explicitly Download & Join on first Test entry, leave, fully close Minecraft, reopen and rejoin Test. Optional status tests whether required-pack handling contributes; it is not a claimed fix, and user skipping the pack is not a successful cache result. Await whether tiny pack download repeats. If still repeats, no reason established to alter Survival required-pack setting; console cache retention remains leading explanation. No further all-world maintenance planned for this diagnosis. After comparison, restore Test disabled, empty active selections, required=true while empty. Private status/restoration details in work/switch2-cache-test.json.

## 25 December 2026 — Native comparison reproduces download; Realm also affected

User confirms the tiny pack downloads again after fully closing Minecraft and rejoining the direct vanilla Bedrock test. User also reports the same behavior on a Realm she joins. Earlier correction: Switch 1 is affected as well as Switch 2. Immediate rejoin with Minecraft kept open reuses packs. This reproduces outside our gateway and outside this hosting setup; no evidence that gateway or Survival pack size is the cause. Consistent with console/session cache retention; exact Minecraft client root cause is not established. No verified server-side persistence override or fix found. Do not change pack UUIDs/versions, invent Marketplace identity/encryption metadata, remove add-ons, weaken authentication, or repeat cache clearing/reinstallation as a claimed remedy.

Requested graceful finish by creating work/native-cache-test-20261225/finish-test. Native player still connected at check, so controller waits without kicking them. Normal-world restoration is PENDING until native empty. Read work/native-cache-direct-result.json for ready/restoring/restored/needs_review. Once restored, verify Running/Ready states, no temporary native rules, no maintenance marker and Survival startup view-distance12. Then restore originally disabled Test: wait for Test empty, disable using server.set_enabled false, stage Havenward RP c1ba359f-aab0-4b6e-b5da-958d05a54812 and BP 992a1410-82d7-42c9-b972-816adc674e86 off, packs.apply, verify active lists empty and disabled. Restore Test's original texturepack-required policy from pack-manager pre-test properties backup. Do not interrupt original worlds. No code or installer changes; existing installer remains correct.

## 25 December 2026 — Direct native Bedrock cache test READY, awaiting console result

User corrected reproduction: both Switch 1 and Switch 2 retain the tiny Test pack for immediate rejoins but redownload after closing Minecraft. User authorized direct Bedrock comparison and confirmed worlds empty. Native test uses the SAME Havenward Totems RP/BP pair and same Bedrock exe hash D3A63550E2A8C414941CFED0DB71460ECF02B5ABB62CE63D65EB9A44B6F684DD as installed Test. Separate staging at work/native-cache-test-20261225; separate fresh world. No original world data modified. First native launch lacked vanilla resource/behavior pack runtime and exited; all original worlds were restored Ready. Copied full built-in runtime packs, then loopback preflight started/stopped cleanly, exit0. Corrected direct test now Ready at 10:25:45 UTC.

Temporary normal-world pause uses serialized server.set_enabled false for each originally enabled/running empty world, refusing any occupied/active lease. Original running IDs creative/survival/test captured by controller. Network maintenance marker active; helper shut down cleanly. Native PID1428, controller PID14932 at latest check; do not assume PID after restart. Native owns discovery UDP7551 and TCP192.168.1.104:19138, transport UDP49250-49298, online-mode=true, LAN name Direct Bedrock Cache Test (level Native Cache Test). Temporary firewall rules group NetherNet-NativeCacheTest-20261225 allow ONLY this exe, LocalSubnet, Private profile. No existing protection rules disabled. Native client joins bypass gateway and helper account substitution entirely.

Controller script work/run-native-cache-direct.ps1 writes work/native-cache-direct-result.json (currently ready). It stops native after work/native-cache-test-20261225/finish-test exists and native player count is zero, or after 20 minutes when empty; then removes only temporary group rules, starts helper, re-enables original running worlds, removes marker, waits for Ready. If native exit cannot be confirmed, it retains gates and reports needs_review to prevent port conflicts. Normal restore is conservative; verify statuses and flags after completion. To end early, create finish-test only; do not kill BDS. Original Test remains configured with tiny Havenward pair from previous test; later remove pair and restore original disabled/empty settings through normal management once empty.

Survival view-distance12 was applied by its empty-world watcher before this maintenance (PID changed to13940 before first native attempt). Watcher PID7976 was stopped only after identifying its exact script to avoid competing maintenance. Its stale result says restarting because it was stopped after successful start but before result completion; verify new startup log after native restoration. Do not launch another watcher. No application source or installer change. Native test result still pending: user should join direct LAN entry, download pack, leave, close Minecraft fully, reopen and rejoin SAME native entry. Await whether download repeats before attributing cause to console or gateway.

## 25 December 2026 — Switch 2 cache retention isolated test pending

User follow-up: clearing Minecraft download cache allowed immediate leave/rejoin without downloading, but fully closing/reopening Minecraft causes the full download again. This narrows the current reproduction to retention across application sessions; do not repeat the older claim that immediate rejoin still fails. Switch 1 retains the same server packs. User authorizes a controlled restart if needed, but nobody was kicked during this investigation.

Read-only code review: both LAN and Friends gateways prepare the same active packs; outgoing IDs and versions come from manifests, not per-join randomness. Client selects requested downloads. The protocol's required-pack flag requires acceptance, not persistent storage. No validated server-side cache-retention fix found, and no protocol or app code was changed. Older similar Nintendo reports: https://bugs.mojang.com/browse/MCPE-176142 and https://bugs.mojang.com/browse/MCPE-142588. These are not proof of a Switch 2 defect or fix; avoid treating generic cache-clearing advice as established.

Prepared the previously unused/disabled Test world ONLY for a small payload comparison. Original Test active BP/RP lists were [] and no pending changes. Enabled Havenward Totems Resources 1.0.1 (c1ba359f-aab0-4b6e-b5da-958d05a54812, ~16.8 KB compressed); the normal dependency resolver also enabled Havenward Totems Behavior 1.0.1 (992a1410-82d7-42c9-b972-816adc674e86). Required downloads enabled for Test; Test enabled/Running/Ready, LAN only, native PID 5324 at check. Survival PID20952 and Creative PID17592 unchanged. Test world progress and original files retained; normal pack manager backups apply. Private restoration note work/switch2-cache-test.json records original disabled/empty selections. After testing, stop Test only when empty, remove these two assignments via normal pack stage/apply and restore disabled state; check original texturepack-required policy in pack backups if needed. Do not alter the other worlds' packs or protected source bytes.

Next user check: Olive joins LAN Test World once and downloads its tiny pack, leaves, fully closes Minecraft, reopens and rejoins Test World. Ask whether the tiny download repeats. If it repeats, not specific to the 82.4 MiB Survival pack set; full native-versus-proxy or same-account/platform comparison remains necessary to attribute it. If it persists, compare payload size/pack combinations. No fix is claimed yet. Survival view distance12 empty-world restart guard is still waiting with two players online at the last check.

## 25 December 2026 — Survival performance and Switch 2 downloads

User reported the in-game slow-server warning, lag, and Olive's continuing full resource-pack download on every rejoin. Read-only checks found Survival running with two players, Creative empty, Test disabled/stopped, about 5.1 GB of 15.9 GB RAM free. Survival view-distance was 20 and tick-distance 4. A short CPU sample showed substantial Survival work; this is not a tick-time profile or proof of the root cause. No add-ons were removed or changed.

At the user's request, saved Survival view-distance=12 through server.settings.save; tick-distance remains 4. No occupied-world restart was performed. A hidden one-time workspace helper work/wait-survival-view12.ps1 waits for empty/Ready Survival, then uses server.set_enabled false/true so the existing serialized native-player and helper-lease safety gates refuse an occupied or joining world. Only Survival is targeted. It verifies Running/Ready/PID and the new startup view-distance in the log. If another restart already applies 12 it exits without a duplicate restart. Status is in work/survival-view12-result.json. At the last check it was waiting with two players still connected; do not claim the change is active until that result says complete. Watcher PID at launch 7976; do not rely on that PID after a reboot. This is a one-time running helper, not a boot-persistent task.

The completed audit compiled every active resource pack twice: all 15 Creative and 16 Survival packs had stable UUID/version/size/checksum. Total compressed Survival payload is 86,417,720 bytes (about 82.4 MiB). The audit had already completed when a stop was requested to avoid prolonged CPU work. Stable server pack bytes do not establish client-cache correctness. Switch 2 recurring downloads remain unresolved. Next ask Olive to inspect Minecraft Settings > Storage > Cached Data after leaving a successfully downloaded server session; determine whether server packs are present and retained across immediate rejoin. Do not delete console save data, remove protected packs, or weaken required-pack/authentication settings. Evaluate lag again after view distance 12 is active before changing other settings or profiling add-on scripts.

Configuration-only change: application binaries and installer unchanged. Preserve existing release. Other worlds remained running/stopped as before.

## 11 December 2026 — Creative world spawn

Set the fresh Creative world's spawn to (-2234, 64, -5359) and spawn radius to 0. Verified the saved values after Creative returned to Ready. Survival kept its running process. Previous level.dat is retained under MultiServer/backups/creative-spawn-20261211-113628031.dat. The installer is unchanged.

## 11 December 2026 — Creative add-ons restored

Copied the archived Creative world's behavior and resource pack selection files to the fresh Creative world. Verified both files matched the archive and Creative returned to Ready. The fresh map was retained and Survival kept its running process. This was a configuration-only change.

## 11 December 2026 — Fresh Creative world

Creative was stopped while empty. Its previous server folder was archived to Backup Snapshots/Creative Archive 20261211-110702573/Creative-before-reset.zip on G:. The archive contains the previous active world and its add-on selections. The Drive copy matched the local SHA-256, recorded beside the ZIP. The old active world is also retained under MultiServer/backups/creative-reset-20261211-110702573.

Bedrock generated a fresh Creative world at the original active path. Creative reported running and ready. Survival retained its existing process. Test was stopped. This was a world data change, so the installed software and installer did not change.

## 10 December 2026 — Test world controls and scheduled backups

World selectors and add-on assignments use the configured world list, including Test. In Servers, select an empty world and choose **Disable world** to stop it and hide it from discovery. The toggle keeps its world data, add-ons, and settings and creates no backup. **Enable world** starts that same saved world. Test stays LAN only under the existing Online settings.

Automatic startup and updates skip disabled worlds. Scheduled snapshots omit their world folders and identities and record the omitted world IDs in the manifest. A manual full snapshot still includes disabled worlds. A fixture verified scheduled archive integrity, restored the enabled world and its Online settings, and confirmed manual inclusion.

Changes were developed apart from the installed copy. Check the release record for publication and installation status. Verify player counts immediately before any live update. Keep Survival running while players are connected. The user reported that the panel crashed, which does not establish server or player state.

# Third LAN-only Test server created — 10 December 2026

User requested a third server and selected EMPTY CREATIVE WORLD, LAN ONLY. Created managed IDtest, displayTest, levelTest World under C:\MinecraftServers\Test, Bedrock1.26.70.3/protocol2259. New independent world generated; active resource/behavior lists both[] (zero add-ons). Matches original Creative peaceful/cheats/operator defaults; view-distance12 for lower test load, maxplayers10, resource download not required. Native allowlist/permissions files initialized empty, online-mode=true. Existing helpers/mappings reused through the authenticated LAN proxy; no new broadcaster/account required. Online settings explicitly contain Test disabled with no account/external port. No router forwarding added.

Native private backend192.168.1.239:19138, IPv6port19139, UDP49250–49298; shared LAN discovery7551 advertises Test alongside both originals. Address was ping/neighbor checked unused, added as persistent SkipAsSource secondary alias on current Ethernet index6/GUID584D2B82-B3C9-46D2-A28B-E87FFFEC0E83. Existing manifest had stale index5; updated current network/alias indices to6, preserved adapterGUID and primaryDHCP/gateway/DNS baseline. Installation resource manifest now includes third backend and owned239alias for future repair/removal. No primary addressing change.

Staged configuration and Online settings validated with existing config/online managers before activation. Existing worlds empty before clean shared restart; no occupied world interrupted. Backup: C:\MinecraftServers\MultiServer\backups\add-test-20261210-163913. work/add-test-result.json success and preserved_existing true. Existing Creative/Survival properties and world RP/BP activation files checksum-verified unchanged. Test runtime copied only clean native executable/vanilla data from prior isolated staging, not original player worlds or custom add-ons. Current app executable/installer remains release20261209-162641; NO application code changed, so no new installer build required. Existing G installer still matches current software.

Host-only backend protection rebuilt for three executables/local addresses; existing required rules retained and updated to exempt only host addresses including239, third required Test block added. Test host-only TCP/UDP allow rules are named NetherNet-Test-Managed-TCP/UDP in the existing installation-owned firewall group, so normal retirement/uninstall owns their cleanup. Initial temporary-group rules were removed after verified replacement; work/test-rule-group-result.json success/rules2. No Codex security rules changed. Final observed protection SnapshotMatches=true/Blockers=null; Creative and Survival broadcasting true, Test disabled. Maintenance marker removed. All THREE managed servers running/Ready. User CONFIRMED Test World loaded as an empty Creative world through LAN. Automated discovery probe also confirmed three advertised worlds, Test World game_type1/protocol2259. Native HTTP GET status returned200/empty also on original Creative, so not used as readiness proof; native startup log/version and manager Ready confirmed.

Documentation/Drive version/source sync will record this instance configuration. Keep private config/account data/worlds out of GitHub. User also confirmed PS5 connected after yesterday's repair; simultaneous downloads as cause of its brief retry failure remains unproven. Olive Switch2 repeat downloads remain deferred.

---
# Final verified release published and installed — 9 December 2026

BOTH original worlds confirmed loaded on Switch through LAN by user. Survival pack download completed and live Players1 verified; Creative subsequently confirmed working. User chose not to repeat Friends join and is confident it will work: Friends full join remains UNVERIFIED. Final checks show both worlds running/Ready, both broadcasters advertising, protection SnapshotMatches=true/Blockers=null. A brief incomplete startup report after restart automatically refreshed; no protection/firewall rules disabled. Temporary native diagnostic rules removed, no maintenance marker, no temporary world active. Original world selections, server.properties, config.json, automatic preferences and protected add-on sources hash-verified unchanged during final alignment. Survival saved eligibility flag enabled (not proof of Xbox awards).

Final release: release-20261209-162641. All four installed companion executables match package manifest. Installed helper SHA88fd668f352b0a416a9a56cb2c7950e55ddb75542a050abcb1d14c9a2702720f (stripped final build; supersedes diagnostic AFF90...). Installed source and manifests aligned in MultiServer root, installer folder and engineering-handover. work/final-align-result.json success/preserved/runtime_hashes_match alltrue. Previous binaries backed up by normal updater; panel closed/reopened. No connected players were interrupted for final alignment.

Latest G:\My Drive\Minecraft Server Setup\NetherNetSetup.exe SHA256 54fa94bb165885c5072884d43cc7184d3f44f2df0ca914a4a92dc53b54c1847e. Local and Drive hashes match. Full root and isolated Online tests pass, additional vendored Minecraft/Transfer2259 packet tests pass, independent code review completed and peer-list lifetime exhaustion corrected with bounded LRU preserving pending sends. Installer extraction/payload integrity/native wizard/corruption rejection allpass; Defender found no threats with real-time protection enabled. Previous Drive installer/version/manifests/source/scan/checksum archived under Archive\20261209-connection-repair. No Desktop installer created.

GitHub branch codex/online-private-access, repair code commit5794e6d pushed to origin. Final handover publication/version metadata will receive a separate documentation commit and be recorded in CURRENT-VERSION.json. Final G source archive is generated from that final Git commit; do not include private runtime data or diagnostic binaries/logs. Release package contains accurate tested code; final standalone handover supersedes chronological pending notes embedded earlier in development/source snapshots.

Protocol finding: 26.70 LAN uses type3 reliable envelopes wrapping a legacy type2 message and type4 nonce/sequence ACKs; header flag12 must be1. Inner declared message data caps1140bytes while fullSDP follows. New implementation preserves authentication, sends/receives ACKs and bounded retries, routes by sender/recipient/token, handles fullSDP and retains legacy routing. Direct native and live proxy automated WebRTC probes succeeded, then both actual original worlds loaded. Hosting two worlds was preserved. Pack archive cache prewarms unchanged packs and invalidates using content hashes. Private diagnostic logging stores fixed stages/approved words/numeric protocol codes only.

Future update path: coordinated installer option checks compatible Minecraft protocol, updates NetherNet before compatible BDS, preserves running state and verified backups. Protocol version equality alone cannot prove future console interoperability; retain real join checks and stop an incompatible update before opening worlds. Both optional automatic update settings remain ON and user-controlled. Mandatory five-minute empty Survival cleanup stays default. Olive's repeated Switch2 pack downloads remain explicitly deferred; not claimed fixed. Protected VV/add-on repairs retained. Native diagnostic staging/backups remain privately on C: for investigation; do not publish raw private data.

---
# BOTH original worlds LAN confirmed; final release in preparation — 9 December 2026

User confirmed Creative works after successful Survival join. Both original worlds have loaded on Switch via LAN with current reliable-header repair. User is confident Friends will work and did not repeat it; Friends post-repair status must remain UNVERIFIED. Do not insist on another user test or claim verified external joining. Both broadcasters advertising; world/add-on/achievement preferences preserved. Live helper remains AFF90B2045B31FA70C3BBF60FF69B8EB2B4110396B1330415D4CE7497D267ED9 until safe final package alignment. Do not restart occupied worlds.

Full root suite and isolated Online suite passed. Release build162443 passed required tests and built package, but review found peer-route lifetime quota saturation. Fixed with bounded least-recently-used eviction of routes WITHOUT pending sends; active pending routes preserved. Added saturation regression, observed prior failure, then all LAN tests pass. Final release must be REBUILT to include this review correction; do not publish162443 as final. Reviewer rechecking correction. Final installer harness/Defender, G publication, GitHub commit/push, metadata/source alignment pending. Native diagnostic stopped, temporary rules removed, private diagnostic staging retained only locally.

Root cause confirmed by native/proxy comparisons: new reliable discovery3 wrapper with innerlegacy2 and ACK4, outer flag1, nonce/sequence retransmission. Original omission caused3second abort. Do not remove Codex protection rules or authentication. Automatic optional server/add-on switches remain ON and user-controllable; mandatory empty Survival cleanup remains default. Olive repeated pack downloads remain deferred, not claimed fixed.

---
# Survival LAN join CONFIRMED working — 9 December 2026

User: I got in. Live servers.list confirms Survival State running/Ready/Players1; Creative running/Ready/Players0. Both broadcasters advertising. This confirms full console pack download + real original Survival world join using current AFF90B2045B31FA70C3BBF60FF69B8EB2B4110396B1330415D4CE7497D267ED9 helper with reliable LAN envelope/ACK/headerflag1 repair. No restart while user connected. Full ROOT go test ./... finished exit0, all packages pass including setup25.782s. Online isolated component checks still need rerun for final release. Asked user to test Creative LAN and Survival Friends next; do not assume Friends is repaired by LAN-specific change.

Diagnostics emitted pack-size mismatch warnings during BACKEND helper pack fetch at conn.go1273 (nonfatal; user loaded world). Could be folder pack archives packaged differently between frontend resource.ReadPath and BDS, needs assessment for final release/Olive deferred issue, but do not interrupt working player or change add-ons for it. Standing installer/Drive/GitHub final sync still outstanding. Final release needs source review, complete isolated tests, build, installer harness/Defender/checksummed publication and safe installed alignment while empty. Keep native-test rules removed, all originals intact.

---
# User now downloading Survival packs successfully — 9 December 2026

User's Switch LAN attempt with header-corrected AFF90B2045B31FA70C3BBF60FF69B8EB2B4110396B1330415D4CE7497D267ED9 build now reaches Download & Join and remains connected while downloading. This is progress beyond former3second abort, NOT yet a confirmed world join. Root stages16:18:39 packs_prepared,16:18:44 pack_response1; no closing error at last check. Both normal worlds running/Ready, zero players while packs download. Do NOT restart helper/worlds during this download. Asked user to report loaded or post-download error. Friends path still needs new confirmation independently of LAN.

Full go test ./... started in background exec session93196; outputs through internal/sessionhistory pass, remaining packages pending. No full-success claim yet. No source push or final installer publication yet; follow standing release workflow once console/world/Friends verification done. Current source comment-only change after installed binary does not alter behavior. All native test processes stopped and temporary native rules removed. G handover current.

---
# Header flag corrected; automated proxy transport succeeds — 9 December 2026

Current installed helper SHA AFF90B2045B31FA70C3BBF60FF69B8EB2B4110396B1330415D4CE7497D267ED9 (work/NetherNetMultiServer-reliableflags.exe), install-reliableflags-result success. Earlier reliable build A857 still failed BEFORE pack prompt: no client ACK, reliable timeout. Native automated comparison showed outer common header uint64 at12=1; reliable encoder had0. Corrected reliable type3 and type4 headers to flag1. ACK golden test first failed expected flag1 then passed. Full LAN tests pass. Automated work/ProxyProbe.exe sends correct type3 envelope to live helper, handles new replies/ACK and reports transport_established in work/proxy-probe.log. Probe does NOT authenticate Minecraft or enter worlds; this confirms transport only. Now awaiting user Switch Survival LAN join with header-corrected build. Do not yet mark world joins fixed.

Native automatic interoperability also transport_established; complete native outgoing3 reply is ~1520wirebytes, inner declared len1172/string1140 but fullSDP~1400 retained, consistent library's documented1140 declaredlength cap. Inner type2 starts44; this is ONE nested ordinary discovery message, not a batch or fragmentation. Current reliable encoder matches outerheader44+inner32+fullsignal, own nonce/seq,flag1,clamped declaredinnerlength. Native ACK flags were not individually logged in direct probe because initial80byte message was legacy ping; type4 flag1 uses common reliable header convention. Tests and proxy automated roundtrip pass. Console confirmation is the remaining key evidence.

All native tests stopped/restored, temporary native firewall rules removed. Normal original worlds running Ready. Native-auto briefly paused them for local tests but no world/add-on files modified. G installer remains older release pending validated repair and packaging; GitHub source sync still outstanding. Preserve all diagnostics as private structural-only logs; never publish authentication material.

---
# Reliable reply implementation installed; native interoperability passed — 9 December 2026

Current helper SHA A857B7614267CD364B303A268C85C10C095C1E534A416CFD7E4432A626A8D5E7, work/NetherNetMultiServer-reliablelan.exe, standard go.mod dependencies. work/verify-install-reliable.ps1 first ran isolated native-auto probe, confirmed transport_established in work/native-probe.log and restoration, then cleanly deployed reliable helper via install-reliablelan.ps1. Both original worlds now running/Ready, CreativePID16268 SurvivalPID11740. Native test ended, cleanup restored regular worlds and removed temporary native firewall rules. Awaiting user Switch Survival LAN join; actual world join is NOT confirmed yet.

Discovery root evidence: native type3 contains outer44byte reliable header + inner ordinary type2 message starting44. Inner declared string length capped1140 even when entire SDP follows; inner common reserved uint64 at56 is1, recipient64. Native replies type3 and retransmits until matching type4 ACK; ACK token28:44 preserves per-sender nonce8 + sequence8. Prior decoder incorrectly interpreted offsets56/60 as fragment metadata and required exact string length; ACK-only failed, old type2 outgoing reply caused client abort in3sec. Previous echoing peer context for outgoing type3 was invalid; must generate own nonce/sequence and wrap complete ordinary message.

Implementation internal/lan/reliable.go: bounded peer map1024/pending128, per-service random nonce8 and monotonic sequence8, type3 outgoing wrapper with inner legacy message including length cap, matching type4 acknowledgement routing by peer/server/token, retransmit200ms bounded3s plus caller/service cancellation. Registered type3 incoming gets immediate type4 ACK. Long signal decoder retains entire payload despite1140 declared cap. Legacy clients retain legacy replies. Tests first failed unacknowledged reply, then passed; cover ACK layout, invalid frame, full long SDP, retry identity, wrong-peer ACK rejection and existing LAN routing. Automated local probe n.Dialer -> native BDS established WebRTC successfully after interpreting type3 reply+ACK; no console retries needed for that investigation. Console full join still pending.

Structural captures still do NOT see full1520byte native UDP reply (raw observation limitation), so local direct UDP probe solved that blind spot. No raw payload/SDP/token/header opaque values saved. Native probe log has only structural metadata and success marker. Do not claim each early inner length is a separate message: length cap means native reads remaining bytes to end. Installer/source/GitHub release alignment still pending successful user join and full verification.

---
# LAN acknowledgement added, insufficient; structural comparison3 starting — 9 December 2026

Native world joins successful on Switch repeatedly. Corrected ReadFromIP capture revealed peer type3 request followed by native type4 ACK44bytes, then peer type4 ACK (indicating native sends its own acknowledged message). Proxy lacked ACK. Added test FIRST failing missing-ack, then type3 wrapper with16byte request context28:44 and type4 ACK encoder via standard MAC/encryption. Recipient must be registered before reply. Test checks native-shaped44byte reply with reversed sender/recipient and preserved request token; invalid frame no ACK; legacy tests pass. Incoming valid type4 accepted/ignored. No opaque context logging. Deployed standard dependencies helper SHA312A915F207BF068C1AA6405391518EB6DFBB935407547E8208408BB1909C90A via work/install-lanack.ps1. Both original worlds restored Ready, but user LAN retry STILL DISCONNECTED. ACK-only is NOT a completed repair.

Proxy capture16:02:31 confirms outbound type4 ACK, then older type2 CONNECTRESPONSE/CANDIDATEADD; Switch abort16:02:34. Native capture had no outbound full CONNECTRESPONSE, possibly IP-fragmented. Need inspect complete structure before implementing sender-side reliable replies. Previous opaque-context echo was invalid and remains reverted. Current source has ack support only, not type3 outgoing reliability.

Starting work/native-compare3.ps1, same authorized native world and automatic20min restoration; starts work/NativeShapes3.exe. New capture uses ReadMsgIP (preserves IPv4 header) plus bounded in-memory IPv4 fragment reassembly and emits work/native-shapes3.log. Saves ONLY type,length,signal-name/offset, small/opaque fields and equality-to-peer-header booleans; no payload/SDP/tokens/opaque values. First capture had zero frames because ReadFromIP strips IP header; corrected second saw ACK but not full native answer. Comparison3 is pending startup/user retry. Check work/native-test-result.json for exact state. Stop via C:\MinecraftServers\MultiServer\connection-diagnostic\stop-test then verify native-test-result stage restored + both worlds Ready. Do not start helper concurrently with native7551. Both temporary firewall rules must disappear after test. Existing worlds/packs remain untouched.

---
# Native direct join SUCCEEDED; second structural comparison active — 9 December 2026

User confirmed Switch loaded the empty native world. Therefore native BDS26.70 can serve this console on this LAN; the proxy path remains suspect, with custom-pack involvement not fully excluded by the empty-world comparison alone. First native test stopped cleanly, removed temporary rules, restored both normal worlds Ready. Then user-authorized investigation continues with same native world via work/native-compare.ps1 (runtime copy skipped, stop-test cleared). Current native BDS PID7692, supervisor11580. Normal worlds/helper paused again. GET /v1/join confirms test world and zero players; awaiting second Switch join to compare LAN handshake structure.

work/NativeShapes.exe raw socket capture started15:56:00 for300seconds; output work/native-shapes.log contains ONLY direction native/peer, message type, declared/actual lengths, recognized signal name+offset, and small numeric/opaque header-field classification. Decrypted payloads and opaque header values never saved, MAC checked. No token/SDP logging. Capture automatically disables raw mode and exits. Test server supervisor auto-restores in20minutes or on C:\MinecraftServers\MultiServer\connection-diagnostic\stop-test. SAME exact cleanup as below. Read native-test-result.json and verify both worlds Ready after restoration. Native test currently active; do not start helper on7551 concurrently.

---
# ACTIVE native isolated test — 9 December 2026

User authorized direct-server diagnostic and clarified tests are on Switch. PS5 LAN also reached download prompt then failed like Switch; Friends also fails on Switch. Native test NOW RUNNING, original worlds cleanly stopped and helper shut down to release7551. Script work/native-test.ps1 runs elevated PowerShell PID7872, native BDS PID17500 from C:\MinecraftServers\MultiServer\connection-diagnostic. Temporary empty world name Temporary Connection Test / server NetherNet Diagnostic. Online-mode=true, no activated custom packs, bind192.168.1.104 TCP19136/UDP49201–49249, native LAN visibilitytrue. Verified GET /v1/join returns protocol2259/version1.26.70/test names; UDP7551 owned17500. User asked to join this test from Switch LAN; awaiting outcome.

IMPORTANT CLEANUP: script waits maximum20minutes or until file C:\MinecraftServers\MultiServer\connection-diagnostic\stop-test exists, then writes stop to native stdin, waits exit, removes TWO exact temporary firewall rules NetherNet temporary native diagnostic UDP/TCP, restarts installed helper and both original worlds, waits running+Ready+PID, removes C:\MinecraftServers\network-maintenance, writes stage restored to work/native-test-result.json. Do not start helper/native concurrently on7551. Native process must stop cleanly before restoration. Temporary firewall allows only test executable and LocalSubnet on specified ports; existing firewall/security rules untouched. New folder copied runtime data/definitions/config and non-UUID vanilla packs, never originals' worlds/account files. Keep diagnostic world until investigation complete; no recursive deletions required.

Installed helper remains prior comparison SHA99AEE9941B2191D2CF39EDBC4D6A43E5D6CBF472CB60E463F926E14EE75D3880 and will be restarted after test. Main source still current default dependencies. No final repair yet. Next compare native result with proxy failure to isolate architecture before more patches. Installer/GitHub alignment remains pending.

---
# Earlier signaling comparison also failed — 9 December 2026

User reports same failure after reopening Minecraft with previous-nethernet comparison build. Current installed helper remains 99AEE9941B2191D2CF39EDBC4D6A43E5D6CBF472CB60E463F926E14EE75D3880 (details below). Trace at15:42:20 transport establishment,15:42:22 packs_prepared,15:42:23 SCTP readloop exited with user-initiated abort, then remote data-channel closure. No successful join. Both broadcasters still advertising. Do not infer that the old signaling library fixed anything or retain its replacement for release without evidence.

Next action is read-only route/platform comparison, NOT another speculative patch: asked user to try Survival via Friends on Switch, and PS5 via an identified LAN/Friends route if available. Need distinguish shared Minecraft-layer failure from separate new LAN signaling and remote gateway issues. User has not yet provided PS5 result. No new runtime/config/pack/firewall changes in this turn. All prior failed experiments remain reverted as described below. Installer and source publication still await a validated repair.

---
# Current comparison build and failed experiments — 9 December 2026

Supersedes temporary timing diagnostic below: delay REMOVED. Current installed helper SHA256 99AEE9941B2191D2CF39EDBC4D6A43E5D6CBF472CB60E463F926E14EE75D3880, built work/NetherNetMultiServer-previousnethernet.exe using work/previous-nethernet.mod. It retains updated gophertunnel protocol2259, but replaces go-nethernet with cached v1.0.25 for comparison only. For that isolated build the gateway VerifyClientIdentity adapter was temporarily mapped to the SAME existing verified-token callback under the old VerifyClientToken API; source restored afterwards. No authentication or player-authorization checks removed. Main go.mod and source remain on new dependency/API. Current build is NOT a final release; capture this distinction when resuming. Both worlds running/Ready with zero players after install-previousnethernet.ps1.

Failed experiments: standard recovery profile (no improvement, Fast restored); normal signed LAN reply instead of legacy identityless wrapper (same failure, original behavior restored); five-second resource-offer delay (Switch disconnected BEFORE offer, showing closure does not require pack offer/download); echoing opaque type-3 context in matching new-format replies (worse, no prompt, experiment entirely reverted/deleted); previous SCTP1.11.3 library only (same failure, new SCTP restored in current comparison). Never ship the five-second delay or opaque-context echo. Original worlds/packs unchanged throughout. New filtered Pion logger records only fixed approved words; privacy tests pass. Trace shows client-initiated SCTP abort roughly three seconds after transport establishment, rather than a Minecraft Disconnect packet. Exact initiating cause is STILL unknown. Do not report this as fixed.

Awaiting fully closed/reopened Switch Minecraft LAN test with earlier signaling component, plus optional PS5 comparison to distinguish platform-specific behavior. Broadcasters remain authenticated; Olive's repeat-download issue is still deferred. Public status/home public HTTP discovery previously verified. No firewall changes. Full packaging, latest Drive installer, GitHub source and installed metadata alignment remain outstanding until a successful join. Keep source restored to standard dependency configuration unless the comparison is confirmed useful.

---
# Current temporary timing diagnostic — 9 December 2026

Installed helper currently SHA256 A7921646C7998D468BCD12F62C31CCAD22F303FC098D9A9B61A5015A6C8C64AB (work/NetherNetMultiServer-timingtest.exe). Both worlds running/Ready and empty after clean refresh. This diagnostic deliberately waits FIVE seconds inside LAN resource-pack preparation before sending ResourcePacksInfo. The delay is NOT in the source checkout and must NOT ship in a release; source was restored immediately after building this binary. Await user LAN test and compare transport_closing versus packs_prepared timestamps to isolate fixed negotiation timeout versus pack-triggered closure. Restore normal helper after this diagnostic. Both accounts remain authenticated; world/add-on selections/files unchanged.

New closing-cause diagnostics show SCTP transport closed without an additional error or client Minecraft Disconnect reason, roughly one second after packs_prepared. One attempt sent pack_response=1 (Downloading) before context cancellation; other attempts closed at the prompt without that response. Testing NetworkSettings SCTPRecoveryProfileDefault did NOT help; original upstream Fast restored in source and current diagnostic. Do not retain the failed recovery-profile hypothesis as a fix. Redacted log now includes cause attributes only through a fixed word allowlist; privacy test covers cause text and numeric reason fields. No successful console join verified. Current installer/GitHub release alignment still outstanding as described below.

---
# 26.70 connection diagnosis in progress — 9 December 2026

This section supersedes older status below. Both original worlds are running/Ready on Bedrock 1.26.70.3 / protocol 2259. Both broadcasters were reauthenticated and are advertising; helpers remain healthy. No successful post-update join yet. User is testing Switch 1 v26.70 on the home LAN; both LAN and Friends listings appear. Broadcaster diagnostics showed authorized login and Transfer sent. Public status checks return correct worlds/protocol; home public /v1/join also responds, so neither reauthentication nor router hairpin failure is established as the current blocker.

Observed new LAN discovery type-3 envelope was rejected by the published library. A bounded authenticated single-message decoder now reaches Minecraft pack negotiation. This is experimental compatibility work, not full type-3 support. Preserve legacy decoding and all Minecraft authentication. Resource-pack compilation took roughly four seconds; a content-hash cache with startup prewarming now avoids recompressing unchanged packs per join. Latest user result: download prompt appears, then disconnects BEFORE choosing Download & Join. Pack downloads themselves have not started. Olive's separate repeat-download issue remains deferred.

Current installed helper diagnostic SHA256 A9BEBE79F8C1AB9E1B87119D1FD214451E29BF424DE237596BABBC8A89EB9418. work/install-disconnect.ps1 completed and both worlds returned Ready with zero players. This adds fixed-stage diagnostics with only numeric client disconnect and pack-response codes, plus transport categories. No raw packet contents, credentials or identities saved. Waiting for a fresh Survival LAN attempt at the download prompt. Prior logs reached packs_prepared without a reported error. Online worker also has redacted stage diagnostics. No packs, world selections, firewall rules or account stores changed for these checks.

Focused proxy and LAN tests pass with Windows temp-folder access. Uncommitted diagnostic/decoder/cache work still needs final review, full verification and packaging after joins work. Latest Drive installer remains tested/scanned release133749 SHA30876CBDE43245D996882BA53B3FEB08A8FE8F4681D91957E89DD113A002DA82 and DOES NOT yet contain later helper hotfixes. Do not claim installed/installer alignment. Last pushed branch codex/online-private-access commit5ee08e7; backup optimization commit28e744c completed earlier. Final release, Drive source/installer sync and GitHub sync remain outstanding. Preserve backups, add-on compatibility patches, both auto-update choices and mandatory Survival cleanup.

---
# Both worlds updated/running; Friends joins await broadcaster sign-in — 9 December 2026

User approved UAC retry. work/fastrestore-servers.ps1 completed successfully: both original worlds updated to Bedrock 1.26.70.3 / protocol 2259; config reloaded, runtime versions verified, preserved pack activation files, server.properties, automatic preferences and source protections hash-checked. Both currently State running, Ready true; Creative PID10004, Survival PID11184 as of 14:10 London. Survival saved achievement flags enabled. Gateway Report.SnapshotMatches=true with no blockers. Temporary protection mismatch while BDS processes were stopped cleared after they returned; no firewall rules were changed. Do not disable the CodexSandboxOffline-scoped rule: existing process-token scope check correctly excludes it while the backends run.

Remaining join blocker: both broadcaster accounts QuinnMCSurvival and QuinnMCCreative are Healthy=false / Needs sign-in. Online status for BOTH is authentication required. Helpers remain healthy. Asked user to expand Broadcasters in Accounts and reauthenticate both; waiting for confirmation, then check advertising and a console join. Do not blindly mark health true or expose stored passwords/tokens. No successful external join has been verified yet. Earlier message saying installation was still running was superseded by these live checks.

Working code commit 28e744c contains backup-scope/resume correction. Server updater retains shared packs, review caches and historical rollback copies in place, backs up library metadata, and keeps all active add-on bytes in full server snapshots. An interrupted snapshot is reused only after live files, complete file inventory, configuration, release version and official archive SHA match. Verified server snapshots were moved (not discarded) from interrupted 20261209-132544-456415742 to final C:\MinecraftServers\MultiServer\backups\server-updates\20261209-135832-4144063721; old folder contains continuation pointer files and incomplete historical copies. New sealed full server backup complete. Official archive SHA f6ab4f35d22a74bfe2cb578fe071d58a99ff37bda49baff455319dfd6a9cc82c. All original historical add-on backups retained. Runtime helper hotfix SHA34F4CAB97E83E964B0082BA4FA360CB3C1DE7D29CDEBDE45191900D77A2902EB. Other runtime binaries remain tested protocol2259 release132229. Journal opened=true/running both recorded conservatively before new-version world startup. Marker removed; panel reopened. Fast restore success in work/fastrestore-result.json.

Priority is external joins now, per user. Installer finishing work deferred until service is confirmed. Latest Drive installer currently tested/scanned release133749 (SHA30876CBDE43245D996882BA53B3FEB08A8FE8F4681D91957E89DD113A002DA82), but it DOES NOT yet include the subsequent backup-scope helper hotfix. Need final full checks, new aligned release/installer scan and publication, installed metadata/source alignment, current version record and final GitHub/G source/handover sync after joins. Scope fix focused serverupdate/service/helper tests pass and live resume/update succeeded; earlier protocol release full root/Online and installer checks passed. Do not claim latest installer matches current helper until final packaging is done. Olive's repeated Switch2 downloads remain deferred by user.

---
# Servers stopped; tested fast-resume fix awaits Windows approval — 9 December 2026

User prioritizes getting both worlds online ASAP; defer installer finishing work until service is restored. The read-only backup stage was duplicating 752,316 shared-library files (mostly old add-on rollback generations). Both complete server/world snapshots (44,463 files) were copied and verified before this bottleneck. Confirmed both servers stopped, update phase backup and no completed-backup seal, then stopped only the helper. No Minecraft software or world files were replaced. Original historical backups and incomplete copy are retained; network-maintenance remains. Initial update wrapper exited with connection timeout as expected after this controlled interruption.

Fix in working checkout: server updater backs up library metadata, retaining shared packs, review caches and historical backup directories in place; active add-on bytes already exist in the full server snapshots. An interrupted read-only snapshot may be reused only after entire stopped live trees, config, target version and archive SHA match; verified server snapshots move to the new protected backup with continuation pointer files in the old folder. Rejected/missing/changed snapshots are retained and fresh copies used. Focused serverupdate, service and helper checks pass; tests cover history retention, active state, changed/missing/extra snapshots, config/archive/version changes and candidate persistence across helper restarts. Future installer startup/readiness/recovery tests also pass.

Built helper: work/NetherNetMultiServer-fastrestore.exe. One-time work/fastrestore-servers.ps1 is ready to install it, continue the update, record world opening before startup, reload protocol 2259 config, start both original running worlds, check runtime 1.26.70.3/Ready and preserved settings, then reopen the panel. Windows CANCELLED its administrator launch around 13:55; it has NOT run. Asked user permission to show UAC again; wait for their reply before relaunching. No helper or servers should be running currently. Final installer/source/GitHub alignment remains to do AFTER getting online. Do not claim joins are fixed until both Ready and a console join is checked.

---
# Minecraft 1.26.70 update deployment in progress — 9 December 2026

Validated code commit 7bcd5d7 is pushed to codex/online-private-access. Full root project tests, isolated Online tests, achievement flag forwarding, protocol 2259 transfer wire/translation tests and coordinated update success/players/future/failure harness pass. Restricted initial Windows tests failed from unavailable desktop/credential/task services; unrestricted full checks passed. A stale UI preview under outputs was inadvertently being tested; build now isolates generated outputs with their own go.mod. Pack cache investigation is deferred at the user's request.

Tested release release-20261209-132229 supports Minecraft 1.26.70 / protocol 2259 in both components. Main library is upstream v1.64.0 with eligibility flag forwarding retained; isolated Online source preserves old authenticated transport/service APIs and imports complete protocol/NBT from lunar 1c1e38def6f0. See third_party/gophertunnel-online/NETHERNET-PATCHES.md. Installer now offers Update existing NetherNet and compatible Minecraft servers, verifies compatibility/payloads, backs up application and worlds, updates stopped servers through the existing official updater, reloads the helper before opening listeners, preserves prior running/stopped states and leaves network-maintenance on failure. See docs/UPDATING-NETHERNET.md.

Single-EXE extraction/integrity/native wizard/corrupt-payload tests and Defender scan pass. Drive latest installer SHA256 465D275ABFCC424BE87BAD1DFAFA40D7006E96DCCA37FF70D1ECD571855775B4. Verified release/source archives and matching installer metadata/source are on Drive. Windows-approved deployment began around 13:25 London. New application is installed; BOTH WORLDS ARE CURRENTLY STOPPED while the standard updater backs up and verifies roughly 44,000 server files before applying official Bedrock 1.26.70.3. Update journal currently phase backup, no recovery/error; backup C:\MinecraftServers\MultiServer\backups\server-updates\20261209-132544-456415742. Official archive SHA256 f6ab4f35d22a74bfe2cb578fe071d58a99ff37bda49baff455319dfd6a9cc82c. DO NOT start old servers with the new helper or remove the maintenance marker while this is active. Launcher work/deploy-protocol-2259.ps1 runs tested wrapper; work/protocol-update-result.json and protocol-deploy-verified.txt will record completion. Post-update readiness, versions, online advertising, saved eligibility, preserved pack selections/properties/preferences and console joins still need checking. Runtime and G CURRENT-VERSION completion record must be finalized after success.

---
# Protocol update and Switch 2 cache investigation in progress — 9 December 2026

Installed release remains 20261209-123817 (implementation 434019d, prior handover/source 912dcff). No application, world, pack, server executable or installer changes deployed during this investigation. Current Bedrock 1.26.60.6 is correctly blocked from updating to 1.26.70.3 because compiled protocol is 2225. Verified upstream gophertunnel v1.64.0 supports protocol 2259 / 1.26.70. The separate Online broadcaster uses an older fork with Relay APIs absent from the latest fork; do not blindly replace it or merely change protocol constants. Initial three-way upstream-delta experiment is isolated under ignored work/online-gopher-2259-stage, with unresolved merge conflicts recorded in work/online-gopher-2259-conflicts.json. It is NOT buildable, tested, installed or release-ready. Preserve authenticated admission and backend achievement flag forwarding. Still required: coherent protocol upgrade for both modules, tests, coordinated server/application deployment with backups and a repeatable NetherNet update path requested by the user.

Olive, Switch 2: user confirms the entire pack set downloads on EVERY rejoin, even without closing Minecraft. A cache-cleared-on-app-close explanation therefore does not establish the cause. Read-only audit (work/pack-cache-audit.go) invoked the same resource.ReadPath compiler twice for every currently active downloadable resource pack on both installed worlds. All 15 packs per world have stable UUID, version, compressed size and SHA256; each world totals 86,177,189 compressed bytes. UUIDs/versions and download bytes are not changing between these repeated reads. No pack modifications made. Existing gateway advertises manifest UUID/version; it does not generate new identities per join. Client explicitly requests which packs it needs. Client cache retention/storage/handshake cause remains unconfirmed; requested Olive check Minecraft Settings > Storage > Cached Data after leaving and free console storage, without deleting data. Do not promise a fix or advise reinstalling/clearing cache based on present evidence. Retain all tested Vibrant Visuals repairs and source protections.

---
# UI scaling repair installed and user-confirmed — 9 December 2026

User reports all panel views still look too zoomed in. Read-only live inspection at 150% display scaling found fixed header/Activity overhead and overflowing long status labels, rather than missing process DPI awareness. Implemented compact main header, adaptive Activity height, native-size tabs/icons, bounded server-row heights and viewport-width wrapped labels throughout the theme. Retains native font/DPI awareness; does not alter Windows display settings. Tiny restored windows grow to a useful size within the monitor. See UI-SCALING-2026-12-09.md.

Focused native checks pass. First full run caught tab/page overlap; removed forced native tab height/manual page positioning and the navigation regression passed. Final full project and isolated Online checks passed in work/ui-density-release-final.log; tested package release-20261209-123817. Helper/control/Online executable hashes match the existing installation, so deployment can update panel and aligned release metadata without restarting servers. Single-EXE extraction, payload integrity, native wizard and corrupt-payload tests passed; Defender found no threats with protection enabled. Latest Drive installer checksum B3862A6CCCF4C7F4C0671D6CE9886C175B82E1BB4706998ED4D396E37C444A71. First Windows administrator prompt was cancelled; user explicitly approved showing it again, and work/deploy-ui-density.ps1 completed the backed-up panel-only update. All four installed executable hashes match release-20261209-123817. Live Creative/Survival PIDs and start timestamps match before deployment, both Ready with no pending changes. Installed Servers view visually verified: compact header/Activity, native tabs, bounded rows, full readable achievement label/status. User confirms it looks much better. Both live servers remain Ready and their worlds/add-ons/settings are untouched. Installed/tested release is now 20261209-123817, implementation commit 434019d. User standing requirements: test and scan single-EXE, checksum-verify G latest installer, update installed panel and GitHub/G handover/source. Prefer panel-only deployment after verifying helper/control/Online binaries identical, so no server restart is needed.

---
# Both original worlds restored and updated; PS5 confirms VV success — 29 November 2026

User confirmed both PBR repairs work with the full stack, explicitly requested restoring original Creative and applying all tested add-on changes to Survival. Original Creative world moved back from private preservation, byte checks passed before applying packs, original full enabled selection retained with deliberate validated ProPortals 1.0.2 and MachineCraft 4.0.1 version overrides. Diagnostic world retained as DiagnosticWorld-Final-193725 in backup folder 181818. Survival clean-stop backup verified entry-by-entry; applied the same complete tested selection/versions, including original-graphics Modern Furniture 1.0.3 and Better Backpacks 1.10.3 wrappers. Survival world data/server.properties unchanged before restart except activation JSON; gamemode=survival, allow-cheats=false, force-gamemode=true; live saved achievement flags enabled. Both worlds Ready with no pending changes, selections/versions identical, 540 repaired deployed files checked against validated library copies. Optional auto server/add-on updates remain on; four repair entries protected locally_modified, existing custom protections retained. Stale firewall evidence found at final check; refreshed existing read-only audit task with administrator approval, SnapshotMatches=true and no blockers, both broadcasters advertising. USER FINAL PS5 CONFIRMATION: both original worlds are correct and Vibrant Visuals works in both. Survival rollback ZIP SHA256 df660d05418626f3d3662ca32023ae7df19890d6039314fc5669f8c03fb5fe31 published under Drive Backup Snapshots/2026-11-29-survival-vv-repairs. Current Creative original-world archive under Backup Snapshots/2026-11-29-prizma-isolated-test/OriginalCreativeWorld-before-repairs.zip. Validated repair bundles and deployment evidence under Add-on Compatibility Patches/2026-11-29/Validated-Repairs. Scoped world backups do not replace full-installation snapshot pointer. No application binary changes; tested/scanned current installer 181749 unchanged. Restoration is complete: original backup subfolder OriginalCreativeWorld no longer exists because it is the live world again; never mistake retained diagnostic world for the original. Cosmetic follow-up: MachineCraft local manifest caption has translation-key suffix; any readable-name cleanup should preserve tested pack bytes or use a deliberate new-version trial.

Original Creative world is RESTORED at C:\MinecraftServers\Creative\worlds\Private Creative Server; diagnostic world retained as DiagnosticWorld-Final-193725 under backups/prizma-clean-world-20261129-181818. Original baseline JSON remains unchanged, and the explicit repair restoration plan is retained. User authorized applying tested add-on versions to Survival too; completed and PS5 confirmed both original worlds intact with VV working. No application changes: installed/scanned installer remains release-20261129-181749, code ad5315b. Do not rerun temporary-world swap scripts against these restored live worlds.

---

# ProPortals PBR repair passes; MachineCraft repair full-stack test — 29 November 2026

PS5 confirms ProPortals local 1.0.2 PBR capability repair restores VV alongside all previously passing add-ons. Applied the independently prepared/scanned MachineCraft local 4.0.1 counterpart on diagnostic Creative only. Two manifests changed: resource pbr capability, addon metadata and matched local version/name/dependencies. All 248 non-manifest MachineCraft files, script API dependencies, UUIDs and engine minimum 1.26.60 unchanged. Deployed files match validated library bytes, full original enabled UUID selection now matches the saved baseline, with ProPortals 1.0.2 and MachineCraft 4.0.1; RG Shader remains off. Both worlds Ready with no pending changes. Survival retains original ProPortals 1.0.0 and MachineCraft 4.0.0; enabled/version state unchanged. Final PS5 both-repairs result pending. Once confirmed, work/restore-creative-validated-repairs.ps1 is prepared to restore exact original-world bytes and original selection with only those two validated version overrides, retaining diagnostic world and checking hashes/Survival state. Original baseline JSON remains unchanged. A current original-world backup is checksum verified on Drive Backup Snapshots/2026-11-29-prizma-isolated-test/OriginalCreativeWorld-before-repairs.zip. Restoration script has NOT run.

Original Creative world remains preserved at backups/prizma-clean-world-20261129-181818/OriginalCreativeWorld; original restoration baseline work/prizma-clean-world-state.json. Earlier ProPortals metadata-only trial failed; original archives retained. Any tested replacement requires a deliberate restoration version plan; original baseline JSON remains unchanged. No application changes: installed/scanned installer remains release-20261129-181749, code ad5315b. Survival excluded from diagnostic changes.

---

# ProPortals PBR capability repair trial — 29 November 2026

User explicitly requested repairing both blockers on the separate diagnostic world. ProPortals local 1.0.2 adds resource capabilities pbr, retaining addon-context metadata and bumped/matched manifest versions; min engine 1.26.30, module UUIDs, script API dependencies and all 18 non-manifest files unchanged. Archive reread/hash checks and Defender passed. Patch SHA256 71544a048857d365898426c70b0682fc96d6998d17595a07723fd837411b7c7c. Creative-only preview/stage/apply completed, PBR declaration/version verified; all passing add-ons remain active, MachineCraft off. Survival retains ProPortals 1.0.0 with unchanged enabled/version state. Both worlds Ready; PS5 result pending. Originals, patch, build recipe, hashes and scan saved in Drive Add-on Compatibility Patches/2026-11-29/ProPortals-PBR-Trial. Independently prepared but NOT APPLIED MachineCraft local 4.0.1 counterpart with pbr + addon metadata and 248 unchanged non-manifest files, scan clear, SHA256 a056c1d939226b07c9f4042d09bfda8d127cfff351d66f06bafad37984973004; artifacts in MachineCraft-PBR-Trial. Original world restoration must deliberately select tested versions or original-assets rollback, never silently change saved baseline pins.

Original Creative world remains preserved at backups/prizma-clean-world-20261129-181818/OriginalCreativeWorld; original restoration baseline work/prizma-clean-world-state.json. Earlier ProPortals metadata-only trial failed; original archives retained. Any tested replacement requires a deliberate restoration version plan; original baseline JSON remains unchanged. No application changes: installed/scanned installer remains release-20261129-181749, code ad5315b. Survival excluded from diagnostic changes.

---

# Combined stack confirmed; ProPortals and MachineCraft block VV — 29 November 2026

PS5 confirms Vibrant Visuals works with Prizma and all 14 other passing original add-ons together (26 component packs). Only ProPortals and MachineCraft BP/RP are disabled; RG Shader remains off as originally selected. This completes the requested blocker identification: original ProPortals 1.0.0 and its metadata-only local 1.0.1 trial disable VV; MachineCraft 4.0.0 also disables VV in isolated addition. Other original add-ons passed and now the full remaining stack passed together. The active Creative connection still serves the separate diagnostic world, not the original. Original world preserved at backups/prizma-clean-world-20261129-181818/OriginalCreativeWorld; original baseline JSON unchanged. Await user choice: restore original Creative with the two blockers disabled, or continue repair trials on the separate world first. Do not promote failed portal patch. Survival unchanged; no application changes.

Original Creative world remains preserved at backups/prizma-clean-world-20261129-181818/OriginalCreativeWorld; original restoration baseline work/prizma-clean-world-state.json. ProPortals failed local metadata trial stays disabled and needs original-assets rollback/version choice before restoration. No application changes: installed/scanned installer remains release-20261129-181749, code ad5315b. Survival excluded from diagnostic changes.

---

# Final four pass VV; combined passing-stack test — 29 November 2026

PS5 confirms VV available with Myths and Magic, BioScape, Vein Miner and Leaves Decay together on the Prizma/furniture baseline. Every original active add-on has now been covered by controlled subset tests. Fourteen non-Prizma add-ons passed their observed combinations; ProPortals and MachineCraft made VV unavailable when added independently. Current separate diagnostic world combines Prizma and all 14 passing add-ons (26 component packs), with only ProPortals BP/RP and MachineCraft BP/RP excluded from the original enabled selection; RG Shader remains off as originally selected. Exact desired selection and Survival state verified; both worlds Ready, no pending changes. Combined PS5 check pending before any claim that the full remaining stack works. Original Creative world still preserved and must be restored after testing; portal metadata-only trial remains failed and disabled.

Original Creative world remains preserved at backups/prizma-clean-world-20261129-181818/OriginalCreativeWorld; original restoration baseline work/prizma-clean-world-state.json. ProPortals failed local metadata trial stays disabled and needs original-assets rollback/version choice before restoration. No application changes: installed/scanned installer remains release-20261129-181749, code ad5315b. Survival excluded from diagnostic changes.

---

# Storage cameras airplanes backpacks pass; final unverified group — 29 November 2026

PS5 confirms VV available with Simple Storage, Security Cameras, Airplanes and original-graphics Better Backpacks local 1.10.3 together on the Prizma/furniture baseline. Current separate-world diagnostic removes that group and adds Myths and Magic BP/RP, BioScape BP/RP, Vein Miner BP and Leaves Decay BP. Exact desired selection and Survival state verified; both worlds Ready with no pending changes. ProPortals and MachineCraft remain excluded. These four are the last unverified original add-ons; group PS5 result pending. If it passes, verify all passing add-ons together before restoring the original Creative world.

Original Creative world remains preserved at backups/prizma-clean-world-20261129-181818/OriginalCreativeWorld; original restoration baseline work/prizma-clean-world-state.json. ProPortals failed local metadata trial stays disabled and needs original-assets rollback/version choice before restoration. No application changes: installed/scanned installer remains release-20261129-181749, code ad5315b. Survival excluded from diagnostic changes.

---

# Grave passes VV; four-addon group test — 29 November 2026

PS5 confirms VV available with Grave BP/RP added alone to the known-working Prizma/furniture baseline. Current separate-world diagnostic removes Grave and adds Simple Storage, Security Cameras, Airplanes and Better Backpacks (original graphics local 1.10.3), with both BP/RP for each. Exact desired selection and Survival state verified; both worlds Ready with no pending changes. ProPortals and MachineCraft remain excluded. Group PS5 result pending; split the group if unavailable. Eight original add-ons remain unverified including these four; remaining others are Myths and Magic, BioScape, Vein Miner and Leaves Decay.

Original Creative world remains preserved at backups/prizma-clean-world-20261129-181818/OriginalCreativeWorld; original restoration baseline work/prizma-clean-world-state.json. ProPortals failed local metadata trial stays disabled and needs original-assets rollback/version choice before restoration. No application changes: installed/scanned installer remains release-20261129-181749, code ad5315b. Survival excluded from diagnostic changes.

---

# Grappling Hook passes VV; Grave isolated test — 29 November 2026

PS5 confirms VV available with Grappling Hook BP/RP added alone to the known-working Prizma/furniture baseline. Current diagnostic test swaps Grappling Hook for Grave BP/RP. Exact desired selection and Survival state verified; both worlds Ready with no pending changes. ProPortals and MachineCraft remain excluded; Grave PS5 result pending. Nine original add-ons remain unverified including this Grave test. No pack bytes or application code changed.

Original Creative world remains preserved at backups/prizma-clean-world-20261129-181818/OriginalCreativeWorld; original restoration baseline work/prizma-clean-world-state.json. ProPortals failed local metadata trial stays disabled and needs original-assets rollback/version choice before restoration. No application changes: installed/scanned installer remains release-20261129-181749, code ad5315b. Survival excluded from diagnostic changes.

---

# Dynamic Light passes VV; Grappling Hook isolated test — 29 November 2026

PS5 confirms VV available with Dynamic Light/Offhand Torch added alone to the known-working Prizma/furniture baseline. Current diagnostic test swaps Dynamic Light for Grappling Hook BP/RP. Exact desired selection and Survival state verified; both worlds Ready with no pending changes. ProPortals and MachineCraft remain excluded; Grappling Hook PS5 result pending. Progress: four other add-ons passed (Modern Furniture original graphics, Pet Furniture, Elevator, Dynamic Light); ProPortals and MachineCraft make VV unavailable. Ten original add-ons remain unverified including current Grappling Hook: Grave, Simple Storage, Security Cameras, Airplanes, Vein Miner, BioScape, Leaves Decay, Better Backpacks, Myths and Magic, Grappling Hook. Future grouped tests can reduce required joins.

Original Creative world remains preserved at backups/prizma-clean-world-20261129-181818/OriginalCreativeWorld; original restoration baseline work/prizma-clean-world-state.json. ProPortals failed local metadata trial stays disabled and needs original-assets rollback/version choice before restoration. No application changes: installed/scanned installer remains release-20261129-181749, code ad5315b. Survival excluded from diagnostic changes.

---

# MachineCraft disables VV; Dynamic Light isolated test — 29 November 2026

PS5 reports VV unavailable with MachineCraft BP/RP added alone to the known-working Prizma/furniture baseline. MachineCraft is therefore another demonstrated incompatible addition in this combination, alongside ProPortals. No repair attempted, per user priority to identify blockers first. Current diagnostic test removes MachineCraft and adds only Dynamic Light/Offhand Torch BP/RP. Exact desired selection and Survival state verified; both worlds Ready with no pending changes. ProPortals and all other utility candidates off. Dynamic Light PS5 result pending. Elevator, Modern Furniture original graphics and Pet Furniture have passed their observed combinations.

Original Creative world remains preserved at backups/prizma-clean-world-20261129-181818/OriginalCreativeWorld; original restoration baseline work/prizma-clean-world-state.json. ProPortals failed local metadata trial stays disabled and needs original-assets rollback/version choice before restoration. No application changes: installed/scanned installer remains release-20261129-181749, code ad5315b. Survival excluded from diagnostic changes.

---

# Elevator passes VV; MachineCraft isolated test — 29 November 2026

PS5 confirms Vibrant Visuals works with Prizma + Modern Furniture original graphics + Pet Furniture + OpenBlocks Elevator. Next diagnostic test removes Elevator and adds only MachineCraft BP/RP (b809eaf2-2901-40d6-b542-b1571ca54724 / 6c248021-22e4-4033-ac28-a6804216a88a). Exact desired selection and Survival state verified; both worlds Ready with no pending changes. ProPortals and all other utility candidates off. MachineCraft PS5 result pending.

Original Creative world remains preserved at backups/prizma-clean-world-20261129-181818/OriginalCreativeWorld; original restoration baseline work/prizma-clean-world-state.json. ProPortals failed local metadata trial stays disabled and needs original-assets rollback/version choice before restoration. No application changes: installed/scanned installer remains release-20261129-181749, code ad5315b. Survival excluded from diagnostic changes.

---

# ProPortals metadata trial failed; individual add-on tests resumed — 29 November 2026

PS5 reports VV unavailable with ProPortals local 1.0.1 addon-context metadata patch. The patch is not a validated fix. User explicitly asked to set portal repair aside and identify other blocking add-ons first. Both original and patched ProPortals remain excluded from diagnostic tests; retain originals/failed trial for later analysis. Do not promote the failed trial to the original world or Survival.

Current test resets to the PS5-confirmed Prizma + Modern Furniture original graphics + Pet Furniture baseline and adds ONLY OpenBlocks Elevator BP/RP (1fca0c6b-5cce-408a-a5dd-96aa51bc2b4d / e2029f7c-0cf1-4564-be7d-c6f6e1947a16). All other utilities off. Creative empty before clean stop/stage/apply/restart. work/set-prizma-diagnostic-test.ps1 validates that original world is preserved, requested UUIDs known, exact desired enabled selection and Survival state unchanged. work/prizma-current-single-test.json records current result. PS5 Elevator result pending; no other individual utility cleared/proven yet.

Original Creative world remains preserved at backups/prizma-clean-world-20261129-181818/OriginalCreativeWorld and baseline file work/prizma-clean-world-state.json unchanged. Restoration preflight still requires handling ProPortals library 1.0.1 vs original 1.0.0 before restoring: use original-assets rollback if the failed patch is not selected, never silently promote it. No app changes; installed and scanned installer release 181749 remains current.

---
# ProPortals confirmed involved; metadata-only patch trial — 29 November 2026

User confirmed VV returned after removing ProPortals from the same separate diagnostic world. Sequence: Prizma + furniture worked; adding only ProPortals disabled VV; removing ProPortals restored VV. This confirms ProPortals is involved in this combination, not that all untested/removed add-ons are compatible or that it is the sole blocker.

Prepared ProPortals local 1.0.1 BP/RP metadata-only trial: metadata.product_type=addon in both manifests, local names/header/module versions and matching paired dependency version. No PBR flags, minimum engine or script API versions changed. All 18 non-manifest files independently verified byte-identical to original 1.0.0 (scripts, textures, models, block definitions). Both archives reread/hashed; Defender folder scan found no threats. Patched archive SHA256 6b29bd82cd01f85cac2c61f34cb315d2f0b0f170bb76b04f263870d05ee9ada7; exact original bundle SHA256 6134cc27ceaf3ec7343c1c6750b78741f17cfb5acbf02f7adde55986c667cd1c.

Applying only on Creative's separate diagnostic world using normal update controls. Since the updater requires an enabled target, first enabled original ProPortals and applied while stopped, then obtained a fresh Creative-only 1.0.1 preview, staged/applied it, with one restart after both applications. Source records for both ProPortals UUIDs marked locally_modified to prevent automatic replacement of the trial; source links/notes preserved. Survival remains pinned to original 1.0.0, enabled, with enabled/version state checked unchanged. PS5 patched result pending; no success claim yet.

Artifacts/build recipe/verification/scan are checksum-verified on G:\My Drive\Minecraft Server Setup\Add-on Compatibility Patches\2026-11-29\ProPortals-Addon-Context. Runtime work/apply-proportals-context.ps1 and work/proportals-context-result.json record deployment. Original Creative world remains preserved in backups/prizma-clean-world-20261129-181818/OriginalCreativeWorld, original selection/version baseline work/prizma-clean-world-state.json unchanged. IMPORTANT: latest ProPortals library version now differs from original baseline; restore script has a preflight that refuses automatic restoration until choosing the validated patched version or an original-assets rollback with a fresh version. Do not silently overwrite original version pins or live shared state.json. Original 1.0.0 library bytes and archives retained. No panel application changes; installed/scanned installer release 181749 remains current.

Reference: https://learn.microsoft.com/minecraft/creator/reference/content/addonsreference/examples/addonmanifest documents product_type=addon as pack context metadata that should not change in-game functionality; the actual VV effect still requires this PS5 test.

---
# ProPortals-only addition fails; reversal confirmation — 29 November 2026

PS5 reported VV unavailable with only ProPortals added to the previously successful Prizma + furniture baseline. Removed just ProPortals BP/RP on the same separate diagnostic world for reversal confirmation; all other utility candidates remain off. Creative empty before change; clean restart at 18:48:38.155843Z. Survival retains ProPortals and its activation files are unchanged. PS5 confirmation pending; treat ProPortals as strongly implicated, not conclusively the only blocker.

Read-only manifest inspection: ProPortals BP/RP both version 1.0.0, minimum engine 1.26.30; RP has no PBR capability and neither manifest has metadata.product_type=addon. Folder contains models/texts/textures, no custom shader pipeline. A metadata-only addon-context patch is a candidate if reversal succeeds, preserving all textures/scripts/UUIDs/API dependencies and matching companion versions. Missing declaration alone is not proof: furniture packs already passed without it. No such patch is applied yet.

Original Creative world remains preserved in backups/prizma-clean-world-20261129-181818/OriginalCreativeWorld; work/prizma-clean-world-state.json is the restoration baseline. Installed release/installer unchanged at 181749; continue user-authorized diagnostic tests and restore original after testing.

---
# Three-utility group still blocks VV; ProPortals comparison — 29 November 2026

User confirmed VV still unavailable with Prizma + furniture + ProPortals + Elevator + MachineCraft (Dynamic Light, Grappling Hook and Grave already off). Next test removes Elevator BP/RP and MachineCraft BP/RP, leaving only ProPortals BP/RP added to the PS5-confirmed working Prizma + furniture baseline. Creative empty; scoped staging and clean restart; Survival selection/version state verified unchanged. PS5 ProPortals result pending. No individual blocker is yet proven; other excluded packs can still have independent issues.

Current work/prizma-proportals-result.json records this comparison. Original world remains preserved at backups/prizma-clean-world-20261129-181818/OriginalCreativeWorld, with original restoration baseline in work/prizma-clean-world-state.json. Continue tests only on separate diagnostic world; restore original afterwards. No code/pack-byte changes; installed release-20261129-181749 and current scanned installer unchanged.

---
# Dynamic Light removal insufficient; smaller utility-group test — 29 November 2026

PS5 confirmed VV still unavailable after disabling only Dynamic Light/Offhand Torch. This does not rule Dynamic Light out as an additional blocker; it shows removing it alone was insufficient. Current next comparison removes Grappling Hook BP/RP and Grave BP/RP, leaving Dynamic Light off. Active separate diagnostic world retains Prizma, Modern Furniture original-graphics BP/RP, Pet Furniture RP, ProPortals BP/RP, OpenBlocks Elevator BP/RP and MachineCraft BP/RP. Creative was empty; normal scoped staging/backups/clean restart. PS5 result pending.

Original Creative world remains preserved under backups/prizma-clean-world-20261129-181818/OriginalCreativeWorld; work/prizma-clean-world-state.json remains its restoration baseline. Survival unchanged. No application or pack file changes; installed release-20261129-181749 and the scanned current installer remain current. Continue dividing the remaining candidates; do not label an individual add-on cleared or proven by this result alone.

---
# Utility group blocks VV; Dynamic Light isolation — 29 November 2026

User confirmed Vibrant Visuals became unavailable after adding six utility add-ons to the successful Prizma + furniture baseline. This establishes the larger group fails, not which member(s) are responsible. User suspects Dynamic Light and explicitly asked to continue testing.

Current next test disables only Dynamic Light + Offhand Torch resource/behavior pair (fa2c32a5-7d57-4a2c-8f18-14abf087a6f0 / 4d9a3cb8-4ef2-4629-bfc7-f79b021687c2) on the SAME separate diagnostic world. Other five utility add-ons, both furniture packs and Prizma stay enabled. Creative empty before change; clean stop/stage/apply/restart with pending changes restricted to that pair. Survival unchanged and still has Dynamic Light enabled. PS5 result pending; do not label Dynamic Light proven until the comparison is observed.

Original Creative world remains preserved at backups/prizma-clean-world-20261129-181818/OriginalCreativeWorld. work/prizma-clean-world-state.json is the original selection/version baseline for restoration; keep it untouched by these per-group states. No pack file modifications or application changes; installed/tested release remains release-20261129-181749, code ad5315b. Continue systematic isolation and restore original world after testing.

---
# Furniture group passed; utility-group VV test — 29 November 2026

PS5 user confirmed the separate world with Prizma + Modern Furniture (original graphics 1.0.3 BP/RP) + Pet Furniture RP works. These furniture packs are not demonstrated blockers in that combination, despite missing PBR/addon declarations. Do not automatically patch every missing declaration as a fix.

Continuing the user-authorized grouped isolation on the SAME separate diagnostic world: adding ProPortals, OpenBlocks Elevator, MachineCraft, Grappling Hook, Dynamic Light/Offhand Torch and Grave (paired BP/RP each). Creative was empty with no pending changes; uses clean stop/stage/apply/restart, with pending operations restricted to these UUIDs and Survival enabled/version state checked unchanged. Original Creative world remains untouched at C:\MinecraftServers\MultiServer\backups\prizma-clean-world-20261129-181818\OriginalCreativeWorld. Latest ORIGINAL baseline remains work/prizma-clean-world-state.json; do not overwrite it with a diagnostic selection. Utility-group outcome pending; split this group if it disables VV. If it passes, continue remaining groups. Prizma-only and furniture-group successes are actual PS5 observations.

Achievement clipping fix is already installed and verified in release-20261129-181749, code ad5315b; no application changes in this diagnostic step, latest installer remains current. Original world must be restored using the preserved baseline after testing; do not promote temporary diagnostic selections to Survival.

---
# Achievement clipping release — 29 November 2026

User screenshot confirmed the checkbox caption itself was clipped beside the saved-state details. The Servers page now gives the read-only checkbox a 340-DIP minimum width and stretch, with Change at the right; saved-state text has its own full-width row below. Native regression verifies caption width and full-row status height at an 850x600 window. No achievement/cleanup behavior changed.

Corrected release release-20261129-181749 passed full project and isolated Online tests, including native UI/layout/tray checks. First restricted-desktop run failed native navigation/tray checks; focused checks and two full native-desktop runs passed, with the final run including the screenshot-driven caption fix. Single-EXE extraction, native wizard, payload integrity and corrupt-payload tests passed. Defender found no threats with protection enabled. Checksum-verified latest Drive NetherNetSetup.exe SHA256 cfefee0f58a96225f44d64022ccdbe244c29f30a6f14af4db3fd375329b39483; predecessor retained by standard publication workflow.

Only the panel executable differs from the existing runtime; helper/control/Online binaries match exactly. Panel-only deployment script work/deploy-achievement-label.ps1 verifies all release payload hashes and unchanged runtime executables before replacing panel/release metadata with backups; it does not stop helper or servers. Windows administrator deployment completed. work/achievement-label-deploy-result.txt confirms panel-only installation without helper/server restart; all four installed executable hashes match release-20261129-181749, the new panel process is running, and both worlds are Ready with no pending changes. Old tested installer release-181315 was superseded before publication because screenshot required an additional caption fix; final release is 181749.

---
# Prizma-only success; furniture-group diagnostic test — 29 November 2026

PS5 confirmed VV works in the separate world with only Prizma. The user then left; original Creative world bytes were verified against the saved file checksums and restored with all prior enabled selections/version pins. Restoration encountered obsolete disabled UUIDs in legacy state; skipped only absent disabled records, preserving every enabled pack. User subsequently approved continued grouped tests on separate diagnostic worlds.

Current active Creative world is another separate diagnostic world with Prizma + Modern Furniture RP/BP (original-graphics local 1.0.3) + Pet Furniture RP 1.0.1 only. It is Ready. Original Creative world is preserved at C:\MinecraftServers\MultiServer\backups\prizma-clean-world-20261129-181818\OriginalCreativeWorld. work/prizma-clean-world-state.json now points to THIS latest baseline; prior test folder 180821 no longer contains OriginalCreativeWorld because it was moved back during verified restoration. work/restore-prizma-clean-world.ps1 was corrected to skip obsolete disabled UUIDs. Restore the current original world after testing; never delete either world. PS5 furniture-group result pending. Survival remains excluded from these tests.

Prizma-only success narrows the restriction to the original server setup/pack combination; no individual blocking add-on is yet proven. The two furniture entries lack the newer addon metadata declaration, making them useful candidates, not conclusive blockers. No pack bytes or compatibility declarations are changed during this grouped test.

---
# Active separate Prizma-only diagnostic world and panel message fix — 29 November 2026

The user approved a separate temporary world with only Prizma to isolate VV availability. Creative was empty. Cleanly stopped Creative, saved library selection/version pins, and moved its exact configured world directory C:\MinecraftServers\Creative\worlds\Private Creative Server to C:\MinecraftServers\MultiServer\backups\prizma-clean-world-20261129-180821\OriginalCreativeWorld. A new world at the configured location now runs with only Prizma UUID 742f24fb-d133-44de-bcab-723a12e23e00 version 1.0.14; no behavior packs. Both activation files independently checked. Original world remains intact and must be restored after the user tests on PS5. Do not mistake the current fresh test world for the user's original Creative world.

Recovery state and scripts: work/prizma-clean-world-state.json stores original per-UUID enabled map and versions. work/restore-prizma-clean-world.ps1 requires zero Creative players, cleanly stops it, retains the diagnostic world in the same private backup folder, moves OriginalCreativeWorld back to its exact original location, restores the prior pack selections via pack.stage/packs.apply, validates selected versions, and restarts. Never overwrite/delete either world or restore full shared state.json while helper is running. Original world ZIP also published and checksum verified at G:\My Drive\Minecraft Server Setup\Backup Snapshots\2026-11-29-prizma-isolated-test\OriginalCreativeWorld.zip, SHA256 860c6c7bad640eff636eff028e32f56c109a990d7bd7a4565820361c08ce7d68. Survival is excluded from test changes; its independent empty-world cleanup can still run normally.

User separately reported clipped Survival achievement status in the panel. Moved its read-only status text to a separate full-width row below checkbox/Change controls; no achievement behavior changes. Native regression check covers 850x600 window dimensions and minimum text height; focused checks passed. The screenshot additionally confirmed the checkbox caption itself was clipped. It now has a 340-DIP minimum width and stretches in its row, with saved-state text below. Full corrected release validation is in progress in work/achievement-layout-release-final2.log. Do not claim installed/published until deployment is verified. Existing release-20261129-091745 remains installed until then. PS5 Prizma-only result pending; plain local PS5 world already confirmed VV works. User corrected grey-sky cause to client sky display being switched off.

---
# Sky-setting correction, Prizma resumed and Survival cleanup test — 29 November 2026

The user identified the grey sky as sky display being switched off in Minecraft settings. Do not attribute that symptom to the compatibility patches or Prizma. Previous isolation results did not establish pack causation. The user asked to resume Prizma/VV work. Creative was empty; restored Prizma on and RG Shader off through checked two-operation staging, backup and clean restart at 18:02:18.9567211Z. Survival activation files and process were unchanged by this operation. Furniture/backpack original graphics recovery remains in place. Selection backup: C:\MinecraftServers\MultiServer\backups\prizma-resume-20261129-180128. VV remains unresolved; requested a plain local PS5 world baseline with no add-ons/global packs before further stack changes. No further compatibility edits authorized/applied in this step.

Separately, user asked to inspect the Survival achievement test. Read-only inspection found automatic cleanup completed at 2026-11-29T17:59:54.8859803Z, reporting Survival mode, cheats off and achievement flags restored. Survival restarted at 17:59:49.4652043Z. At 18:00:56Z server.achievements.get enabled=true (saved_at 18:00:26.432388Z). Properties independently show gamemode=survival, allow-cheats=false, force-gamemode=true. This confirms saved eligibility/settings, not actual Xbox award delivery. It does not establish exactly when the player changed each in-game flag. Do not force another cleanup while players are connected.

The cleanup created a 32-entry readable world archive at C:\MinecraftServers\MultiServer\server-settings\backups\achievements\survival\20261129-175948.753517200\world.zip. Verified exported bytes at G:\My Drive\Minecraft Server Setup\Backup Snapshots\2026-11-29-survival-cleanup-user-test\Survival-before-cleanup.zip, SHA256 f55a65d8b2e18fbf25bbfd30122ba4498006a813a53a00a9dca4544a1ab844e4. This is a scoped world backup, not a full installation snapshot; full snapshot pointer retained. Automatic update choices and mandatory empty-world cleanup remain intact. No app code/installer change; release-20261129-091745 remains current. Branch codex/online-private-access; Drive version record carries exact documentation commit.

---
# Creative RG Shader test — 29 November 2026

The user confirmed the grey sky and unavailable VV persist with Prizma off, then requested RG Shader be turned back on. Enabled only existing RG Shader Skin Safe UUID 8adcc0c5-8c05-4c3b-b717-58ac09900b36 on Creative through checked single-pack staging, transactional backup and clean restart at 17:57:13.4156049Z. Prizma remains off on Creative; original furniture/backpack graphics remain in place. RG custom-source protection remains intact; no upstream files imported. Survival's activation files and existing process are unchanged, RG off and Prizma on. Current selection backup: C:\MinecraftServers\MultiServer\backups\rg-shader-test-20261129-175643. Both worlds are Ready with no pending changes; PS5 sky/VV test result pending. No fix is established.

This supersedes the previous Creative test selection. World progress is preserved. App/installer remains release-20261129-091745 unchanged. Branch codex/online-private-access; exact documentation revision in Drive CURRENT-VERSION.json.

---
# Grey sky persists; Creative Prizma isolation — 29 November 2026

The user confirmed the grey sky persisted after original furniture/backpack graphics were restored. No fix is established. Prizma remains a candidate because it overrides vanilla Overworld sky/fog/atmosphere, not a proven cause. The user explicitly approved testing Creative without Prizma and confirmed leaving for maintenance.

Creative-only pack.stage disabled UUID 742f24fb-d133-44de-bcab-723a12e23e00, after checking the pending list contained only that disabling operation. Applied using normal transactional backups and clean restart at 2026-11-29T17:52:57.6745496Z. Survival retained Prizma enabled, byte-identical world activation files and its existing process/start time. Other Creative add-ons remain selected, including restored original graphics in local furniture/backpack 1.0.3/1.10.3. No world progress was rolled back. Current selection backup: C:\MinecraftServers\MultiServer\backups\prizma-isolation-20261129-175208. Prizma's original library content remains available for re-enabling.

Current state is a temporary isolation test with PS5 sky/VV confirmation pending. Do not claim the grey sky or VV lockout fixed. See VIBRANT-VISUALS-CREATIVE-PATCHES-2026-11-29.md. Installed app/installer remains release-20261129-091745; no application code changed. Branch codex/online-private-access; Drive CURRENT-VERSION.json records this handover commit.

---
# Failed PS5 VV trial and original-graphics recovery — 29 November 2026

The user tested Creative and reported Vibrant Visuals still disabled plus a solid grey sky. The earlier static-validation trial did not establish client compatibility and is unsuccessful. Do not promote its 1.0.2/1.10.2 patches to Survival. The exact grey-sky cause remains unproven; no other pack was disabled/reordered.

After the user left Creative, restored all original non-manifest assets from the preserved pre-trial bundles through Creative-only previews/stage/apply. Modern Furniture now uses local 1.0.3 and Better Backpacks local 1.10.3 only to force a refreshed client download: original capabilities/minimum engines, textures and texture-set JSON are restored; only names, versions and paired manifest dependencies differ from baseline. Independently compared all 2,325 Modern Furniture / 141 Better Backpacks non-manifest entries with the original bundles, byte-identical. All deployed files match their recovery library versions; trial PBR flags are absent. All four local source protections remain. World progress was not restored from an older save.

Creative restarted 2026-11-29T17:47:51.5810435Z and both worlds are Ready with no pending changes. Survival retained PID 11344/start 14:58:07.3361464Z and affected pack bytes remain unchanged. A new scoped pre-recovery backup was verified and published to G:\My Drive\Minecraft Server Setup\Add-on Compatibility Patches\2026-11-29\Original-Graphics-Restore\Creative-before-graphics-restore.zip, SHA256 ede6da2efcf681a373f5751901663dabc057a595e13be893000a215736cf7b9a. Runtime backup folder vv-rollback-20261129-174530. This recovery includes current world progress. Original recovery bundles and build/deployment evidence are in the same Drive folder. Earlier trial artifacts remain for diagnosis, not recommended deployment.

PS5 sky recovery is awaiting user confirmation after fully closing/reopening Minecraft and downloading refreshed Creative packs. VV lockout remains unresolved. See VIBRANT-VISUALS-CREATIVE-PATCHES-2026-11-29.md for trial/recovery history. No panel application source changed: release-20261129-091745 installer remains current. Working branch codex/online-private-access; CURRENT-VERSION.json records the exact documentation commit.

---
# Creative-only Vibrant Visuals patches — 29 November 2026

The user explicitly approved the two validated compatibility patches on Creative only, followed by a PS5 check. Applied via fresh Creative-only addon previews/staging and packs.apply while Creative was cleanly stopped. Modern Furniture BP/RP are now local 1.0.2; Better Backpacks BP/RP local 1.10.2. PBR declarations/minimum engine and documented texture-set channel issues are corrected; existing custom assets/scripts remain intact. All four patched entries are locally_modified, preserving source references and existing notes. RG Shader remains disabled and protected. See VIBRANT-VISUALS-CREATIVE-PATCHES-2026-11-29.md for details and source references.

Creative restarted at 2026-11-29T09:54:09.3151494Z and reached Ready with no pending changes; startup loaded both patched behavior packs. Every deployed file in the four Creative pack directories matches its validated library copy. Survival remained running with its original PID/start time, original versions 1.0.1/1.10.1, byte-identical affected pack directories and unchanged enabled/selected-version state. Both broadcasters advertise. Online diagnostics SnapshotMatches=true, no blockers. PS5 graphics availability/rendering remains awaiting user confirmation; do not claim the lockout resolved or apply to Survival without further authorization.

Before mutation, a clean-stop Creative rollback ZIP was independently verified entry-by-entry. Includes Creative world, affected original deployed packs, server.properties and before-change library/source metadata. Runtime: C:\MinecraftServers\MultiServer\backups\vv-creative-20261129-095038\Creative-before-VV.zip. SHA256 e0628ebdd0bfe631676a8df731d2606b370d051e38c224e854e49c649b6188f7. Verified byte copy, exact original pack bundles, final patched bundles, Defender scan transcripts and deployment/build evidence are saved under G:\My Drive\Minecraft Server Setup\Add-on Compatibility Patches\2026-11-29. The panel also created its normal transactional pack backups. This is a scoped Creative rollback, not a replacement full-installation snapshot. Restore pack state through the helper/offline process rather than overwriting live state.json.

New standalone source generator scripts/vvpatch never modifies input packs. Focused tests passed, covering source preservation, matching versions/dependencies, deterministic archives, texture channels and lossless height-map conversion. Both bundles passed Defender scans and panel compatibility previews. No panel application source changed: installed release-20261129-091745 and the tested/scanned Drive installer remain current. Optional automatic updates remain on; mandatory Survival empty-world cleanup remains active. No third-party add-on assets, worlds or private live data are committed.

Git branch: codex/online-private-access. The commit containing this section and scripts/vvpatch is the compatibility-trial source revision; the Drive CURRENT-VERSION.json records the exact published commit. The application CodeCommit remains bb442e0.

---
# Mandatory Survival clean-up — 29 November 2026

The user explicitly changed the requirement from an optional setting to built-in default behavior with no off switch. The helper now runs Survival clean-up independently of both optional server/add-on update settings and whether the panel is open. After five continuously empty Ready minutes (checked every 15 seconds), it closes Survival join admission, cleanly stops and saves Survival, uses the existing verified full-world backup/metadata reset, sets Survival/cheats-off/forced Survival on next login, and restarts to Ready. Creative is untouched even with Creative players connected.

Account acquisition/release now records per-world activity. Recent activity and existing leases are checked atomically with join admission closure, so even a brief join between worker polls or immediately before stopping resets the five-minute requirement. New Survival leases are refused only for the clean-up/restart window with a reconnect-shortly message. Admission reopens after readiness or bounded failure recovery. Pending Survival settings/packs and snapshot/update/recovery work postpone clean-up. A manually stopped server is not automatically started by the timer. Attempted clean-up occurs once per empty period, resetting on new player activity, preventing restart loops on persistent problems. A first empty period after helper startup is also checked after the grace period.

The final check/reset is deliberately performed after the clean stop/save, since an in-memory Creative change may not be visible in level.dat beforehand. Interrupted stops and backup/reset errors use independent bounded clean restart recovery without force-killing processes. Success/failure history is persisted in automatic-updates.json and displayed with the Updates status; no optional clean-up preference exists. The live achievement checkbox remains a read-only two-second saved-state monitor. Manual toggles remain available for Creative work while players are present.

Focused tests pass for five-minute grace, continued activity/new empty periods, independent behavior with both optional updaters off, Creative players unaffected, pending changes/update blocks, late joins, backup failure recovery, interrupted stops, no repeated idle restart, persisted clean-up history, per-server admission gating and concurrent join/maintenance exclusion. Full project and isolated Online suites passed, including Windows UI tests. Tested release release-20261129-091745, code commit bb442e0, includes the manual reset, saved-state indicator and mandatory clean-up. Single-EXE extraction, payload integrity, native wizard and corrupt-payload tests passed; Defender found no threats with protection enabled. Installer SHA256 8fcdfd860314571862de5ced4cbef6ebf2fc615677861a433355d51b105bbca9 is published on Drive. The native setup companion was rebuilt identically to the existing current Drive tool. Drive Move-Item replacement again failed with an existing-file error; the verified predecessor backup was retained and Copy-Item replacement independently checksum verified. This mandatory behavior supersedes any earlier optional-setting proposal in the chat. No resource-pack modifications are authorized by this change.

Live status: the earlier queued Windows approval completed and release-20261129-085820 (manual toggle plus saved-state tracking) is installed; server.achievements.get now responds. The saved Survival flags were disabled before the first automatic cycle. Both worlds were running Ready with zero players. The mandatory clean-up release is now installed and all four installed executable hashes match release-20261129-091745. work/achievement-latest-package.txt now points at outputs/release-20261129-091745; work/deploy-achievements.ps1 delegates to the latest package via work/deploy-achievement-monitor.ps1. work/survival-cleanup-deployment-result.txt reports completion. The first real automatic cycle ran without manual triggering and completed at 2026-11-29T09:29:39.9110587Z after the five-minute empty grace. Survival restarted at 09:29:34.4527501Z; Creative retained its 09:24:16.0093731Z start time. The resulting server.achievements.get enabled flag is true; server.properties has gamemode=survival, allow-cheats=false, force-gamemode=true. Both worlds are running Ready with zero players. Online protection SnapshotMatches=true with no blockers. Resource/behavior activation files for both worlds remain byte-identical to the before-deployment checksums. This verifies the default clean-up and saved flags, not a newly unlocked client Xbox award. Existing optional automatic-server/add-on preferences are preserved (both remain on). The first full-world rollback archive contains 32 payload files and passed independent entry-size/SHA256 verification. Runtime source: C:\MinecraftServers\MultiServer\server-settings\backups\achievements\survival\20261129-092933.991626100\world.zip. Its verified byte-only export is G:\My Drive\Minecraft Server Setup\Backup Snapshots\2026-11-29-survival-automatic-cleanup\Survival-before-achievement-cleanup.zip, SHA256 d19e4eff168cef9e6f0ba83735f5e99bfea84b163d36593686c7e7d7ded370ac. This is a Survival world/properties backup, not a full-installation snapshot; the existing full-snapshot pointer is unchanged.

---
# Survival achievement tracking — 29 November 2026

The user requested a live checkbox that reflects changes made in-game and allows restoration afterwards. The Servers page now includes a read-only three-state Survival achievement flag indicator and a Change button that opens Survival's existing achievement controls independently of the selected row. It polls server.achievements.get in the normal two-second panel refresh. Successful observations show enabled/disabled, check time and world-save time. Read failures, disconnection and missing timestamps show Unknown rather than a stale checked or false disabled state. Detected enabled/disabled transitions are written once to Activity. Checkbox refreshes have no write handler.

The source is the current saved level.dat flags plus server.properties, not a hard-coded preference or a claim that an Xbox award unlocked. In-memory game changes become detectable after Bedrock saves them. The world-file identity, size and modification time are checked around the read; concurrent saves produce a retry/Unknown state. Restoring remains a deliberate backed-up action while Survival is stopped, not an automatic reversal of another player's changes.

Tests cover an external saved creative-history change, read-only status, observation timestamps, checked/unchecked/unknown UI states, error handling, no duplicate Activity messages, and the indicator remaining read-only. Focused tests and the full project/isolated Online suites passed. The initial full run caught existing Settings controls being hidden after bottom scrolling with the new row; moving the indicator above the server list resolved it, and the final full Windows checks passed. Tested release: release-20261129-085820, code commit e365ffd. Single-EXE extraction, integrity, native wizard and corrupt-payload checks passed; Defender found no threats with protection enabled. Latest installer SHA256 c04326d21920e0562564bce6a58bfca489f6e6fac5c2616804c77c368951b7a9 is published on Drive. Google Drive rejected Move-Item replacement of the existing EXE, so the already verified predecessor backup was retained and a Copy-Item replacement was independently checksum verified. No application source was changed for this publication workaround. Live installation is waiting for Windows administrator approval; both worlds remain Ready on the previous installed release. work/deploy-achievements.ps1 delegates to the latest combined package through work/achievement-latest-package.txt and work/deploy-achievement-monitor.ps1; queued older approval prompts therefore use the current package. A deployment mutex prevents simultaneous copies. Check work/achievement-monitor-deployment-result.txt, all four installed hashes, server.achievements.get timestamps, readiness and online protection after approval. No live reset has been applied. This combined release supersedes the earlier achievement-toggle package that was waiting for Windows approval. The Vibrant Visuals audit and the user's refusal to change pack selections remain in force.

---
# Achievement toggle and Vibrant Visuals audit — 29 November 2026

The user explicitly requested a toggle to restore achievements after temporary Creative work in the same Survival world and reported that the manual reset worked previously. This authorizes narrow world-metadata editing for this feature; older content-pack design prohibitions on level.dat edits do not apply to this explicitly requested operation.

Added Servers → select server → Achievements. The checkbox reports the world/settings flag state. Applying is permitted only when that server is Stopped and has no tracked players or account leases. On clears hasBeenLoadedInCreative, commandsEnabled and optional cheatsEnabled, sets GameType/default gamemode to Survival, allow-cheats=false and force-gamemode=true so returning players rejoin in Survival. Off marks the creative history and enables cheats, keeps the default Survival, and removes forced mode so an operator can put only the intended player into Creative. No player or world database is rewritten. The new dialog scrolls its content and keeps Apply/Cancel outside that scroll area.

Each actual change first creates and verifies a full-world ZIP plus original metadata in the protected installation's server-settings/backups/achievements directory. This is a runtime rollback backup on C:, not an exported snapshot. Only allowlisted NBT value bytes change; unrelated level.dat bytes are preserved exactly. A journal protects the two-file metadata/property change; ordinary errors roll back, and interrupted writes restore original metadata in the supervisor's stopped-server pre-start hook. External changes or backup checksum mismatches block recovery instead of overwriting them. No live achievement toggle has been applied automatically, and an actual Xbox achievement unlock remains a user acceptance check.

Validation: achievement On/Off and full archive verification; untouched database and unrelated NBT bytes; invalid/truncated input; cancelled operations; interrupted-change recovery and external-change rejection; API refusal for Running/Starting/Stopping/Failed/ExternallyRunning states, missing selection and unknown server. Full project and isolated Online suites passed. Read-only copies of both actual world metadata files parsed and reset in memory successfully. Tested release is release-20261129-082557 (code commit 7ba2fa3). Installer extraction, payload integrity, native wizard and corrupt-payload checks passed. Defender found no threats with protection enabled. Installer SHA256 de5aeb21949f90aea1ea96a88e9f5a6f8c1f71252969e4d6a636f758f38c7952 is published as the latest Drive installer, with its predecessor archived. The native companion installer was rebuilt identically to the current Drive tool. Live deployment is waiting for Windows administrator approval; the running panel still has the preceding layout-release checksum. The ready deployment script is work/deploy-achievements.ps1 with outputs/release-20261129-082557. Check work/achievements-deployment-result.txt, all four installed hashes, both worlds Ready, online protection, and read-only server.achievements.get after approval. No live achievement reset should be applied merely to verify installation.

The separate report docs/VIBRANT-VISUALS-AUDIT-2026-11-29.md covers all 31 installed entries (16 resource, 15 behavior), both enabled resource stacks, 30 matching manifests and 5,874 matching enabled graphics files. Prizma, Myths & Magic RP and BioScape RP declare PBR. Modern Furniture RP and Better Backpacks RP contain PBR texture sets without a PBR capability/minimum-engine update: review candidates, not proven blockers. RG Shader is disabled on both worlds. No enabled legacy shader replacement or explicit VV-disable flag was identified. Myths & Magic/Prizma local-light files have disjoint keys. The user tests on PS5; the compatible-Marketplace-content warning remains after the main-menu graphics-switching suggestion. The user declined resource-pack isolation tests. No packs, protected custom files, source settings, or world selections were changed. Exact PS5 lockout remains unresolved; do not invent a binary compatibility classification from missing PBR metadata alone.

---
# Window layout follow-up — 25 November 2026

The user reported clipped views after the Prizma import release. Inspection of the installed Content Packs page showed its pack table reduced to one visible row, with lower actions outside the viewport. Content Packs now reserves 160 logical pixels for its table and lets it grow with the page; Player History similarly reserves 120 logical pixels. Existing page scrollbars retain access to actions on short displays; the Activity pane remains readable and unchanged. No account, world, pack-selection, source or automatic-update settings are changed by this layout fix.

A Windows regression test exercises an 850 by 600 logical-pixel window, checks the pack list retains its minimum height, scrolls the page using ordinary page-down messages and verifies both bottom Survival action buttons fit their ancestor client areas. Full project and isolated Online tests passed. Single-EXE extraction, integrity, wizard and corrupt-payload checks passed; Defender found no threats with protection enabled. Tested release: release-20261125-134527, code commit 8bc6a9c, installer SHA256 2f7dd59b9dbb678bfb4b52e73be0c3d365eb08d7156a36fe29f33a7c162341a7. The latest Drive installer is published. Retried deployment on 29 November 2026: Windows accepted elevation, all four installed executable hashes match release-20261125-134527, and both Creative and Survival returned to running Ready with zero players. Both automatic-update preferences remain enabled. Online protection refreshed successfully: SnapshotMatches=true with no blockers. A clarification asking whether a particular tab or pop-up is affected is pending; no claim is made that every possible dialog has been reproduced.

---
# Current work — 25 November 2026

The startup failure was traced to DHCP changing the Ethernet primary address from 192.168.1.104 to .105. The user chose to reserve .104 on the router; a subsequent live check found .104 Preferred and both worlds running Ready with zero players. No application network configuration was changed. Router reservation persistence itself has not been independently verified.

Prizma `_Prizma_Visuals_22.mcpack` failed import because its manifest uses dotted strings for header version (1.0.14) and minimum engine version (1.26.0). The importer now accepts exact three-component nonnegative dotted strings and numeric triplets for both fields. Malformed, negative, fractional, overlong, labelled and overflowing versions remain rejected. Pack bytes/UUIDs are preserved. Tests cover accepted and rejected values and unchanged extracted manifest bytes. Module dependency handling is unchanged.

Required release testing also exposed pre-existing account-action clipping at compact window sizes. Account action rows now use four logical pixels of vertical spacing instead of six; the existing small-work-area test passes. Pack-page action spacing is unchanged.

Validated and installed release-20261125-133120 (code commit 3bb9a52, branch codex/online-private-access). Full project and isolated Online tests passed; single-EXE extraction, checksum, wizard and corrupt-payload tests passed; Defender found no threats with protection enabled. Installer SHA256: fceeba98910b0af03f39aad842acb88c9132f31e8cd28287d17b7ec6f74ce87f. Companion native installer rebuilt identically (1025dae83e83c578adc3be4754360646ef328b0ff9e549bd82c986fc48c43c0e), so its existing copies remain current.

All four installed executables match this tested release. Creative and Survival are running Ready with zero players; online protection SnapshotMatches=true with no blockers; both automatic-update preferences remain enabled. The source settings file is byte-identical across deployment/import. Prizma Visuals 2.2 imported into the library as resource UUID 742f24fb-d133-44de-bcab-723a12e23e00, metadata version 1.0.14, minimum engine 1.26.0. Both archive and extracted manifest were verified unchanged. It is disabled on both worlds, with no staged changes from this work. CurseForge lookup found no checksum-verified match, so this new pack remains manual/unmanaged. Existing custom protections were preserved. Latest full snapshot remains historical and predates this newly imported library entry; no new full world snapshot was made for this panel/import fix. Drive installer, release/source archives, original pack and handover are being synchronized; no external console join was repeated in this session.

---
# Current verified status — 30 October 2026

Both Creative and Survival were successfully joined by the user from a Switch on a separate internet connection. Both servers are currently Ready; both public HTTP discovery ports return the correct world and protocol 2225. Backend protection evidence matches with no blockers. All four installed executables match tested release release-20261030-064914. The Drive single-EXE installer matches SHA256 98cf413fde1cc9bb13b9e2860eff215adbcd5b1ee5165581c38363f4e37d8747. Codex remains installed. Earlier pending-test statements below are historical and superseded.

Durable deliverables belong in G:\My Drive\Minecraft Server Setup; source and documentation are synchronized to GitHub branch codex/online-private-access. Only the panel shortcut remains on the Desktop. Required installed/runtime/build files remain on C:. Credentials, keys, worlds and private configuration must not enter GitHub. No known blocker remains for the reported visibility/joining issue; unauthorized-access and broader LAN regression tests were not repeated in this final check.

---
# NetherNet handover — 29 October 2026, Online repair

## Subsequent public metadata and Switch visibility repair

The two public ports were independently reachable but both returned the default Minecraft Server / Gophertunnel / Survival metadata. Gateway status now reports the correct world, game mode and configured capacity. The worker bootstrap also carries game mode/capacity, with canonical broadcaster world types.

Read-only Xbox diagnostics confirmed mutual social relationships, online Minecraft presence, one open joinable session per broadcaster, and matching protocol 2225 / version 1.26.60. The old sessions used connection type 3. Workers now explicitly select the supported Player Messaging / JSON-RPC path (type 7), instead of the pinned broadcaster's older WebSocket default. No friendship, invite, privacy, account-role or firewall changes were made for this update.

Both local and public pings now identify Creative on UDP 19140 and Survival on UDP 19141. Xbox session metadata now has the correct world types, capacity 10 and connection type 7. Both entries remain Advertising; both BDS servers remain Ready; protection still has no blockers.

The user confirmed that BOTH worlds now appear in Friends on a first-generation Switch running version 26.60 after fully closing and reopening Minecraft. Joining each world is the next physical acceptance test. Do not infer outside-network joining from local console visibility.

This update passed the full project and isolated worker suites, real authenticated gateway-ping tests, independent review, installer/wizard/corrupt-payload checks and Defender scan. All installed binaries match the tested release, and the verified latest installer has been published to Drive with its previous copy backed up. The prior guard-repair backup remains available at backups\migration-panel-20261029-215150-772; the newest binary rollback folder is listed below.

## Verified live status

Creative and Survival are running and Ready. Both Online entries report Advertising with Broadcasting=true. The effective protection report has SnapshotMatches=true and no blockers. Both gateway UDP listeners are bound. Codex remains installed; removing Codex is not required for this configuration.

External player joining remains unverified. RemoteVerified must remain false until an approved player actually joins from a separate internet connection. Advertisement success is not proof of router forwarding, outside reachability or player admission.

## Root causes and repair

The previous handover's Codex-only diagnosis was incomplete:

- Empty optional CIM array entries were mistaken for excluded firewall interfaces and narrowed rule conditions.
- Windows singleton address formatting differed from the generated range format.
- The additional-block check ignored LocalUser scope. The observed rule was scoped to a different user from the actual running backends.
- Old IPv6 privacy addresses remained in protection rules even though both backend targets use IPv4.

The repaired guard normalizes harmless empty optional entries and singleton ranges, while rejecting real interface exclusions, missing/narrowed rules, stale evidence and address drift. It proves an additional simple LocalUser SID disjoint using actual running backend tokens (user and all groups); unknown SDDL, unreadable/restricted tokens and missing processes stay blocking. It never relies on a rule name or product-specific exception.

Host-source exceptions now use the families of each program's configured backend targets, plus explicit loopback in both families. IPv4-only backends block other IPv6 sources, so IPv6 privacy-address rotation no longer changes their rules. Shared-program mixed-family targets retain both families. Full inventory freshness checks remain.

Only the two existing NetherNet-owned backend block-rule address filters were refreshed, and the installed read-only audit collector was updated. No Codex rules or firewall profiles were changed. Worlds, account stores and server identities were preserved by the existing application updater.

## Installation, source and rollback

- Live installation: C:\MinecraftServers; application: C:\MinecraftServers\MultiServer.
- Repository: C:\Users\kquin\Documents\Codex\2026-10-27\do-have-context-saved-in-our\repository\minecraft-bedrock-panel.
- Branch: codex/online-private-access. Base commit: 7fb07db; repair source changes are saved locally and not committed or pushed.
- Tested release package: repository outputs\release-20261029-221001 and matching ZIP.
- Previous binaries: C:\MinecraftServers\MultiServer\backups\migration-panel-20261029-221306-906.
- Previous NetherNet rule address filters and audit collector: C:\MinecraftServers\MultiServer\backups\onlineguard-repair-20261029-215218-571.
- Verified latest installer: G:\My Drive\Minecraft Server Setup\NetherNetSetup.exe. The previous Drive installer was backed up by the release workflow.
- Installer SHA-256: c26aa926eb98f5fe7c91d39dd86caf1e97e39a2ef486b3cbb28fa829ef718951.

Do not roll back worlds to roll back application binaries. Stop Online before any protection rollback. Keep the backend protection and online-mode=true; do not forward backend ports or disable Windows Firewall.

## Verification performed

- Regression failures reproduced before fixes; focused guard, token, service and runtime tests passed.
- Full project suite passed through scripts/build.ps1; isolated Online component tests passed.
- Independent review found no important issue.
- A stale GUI spacing test was corrected to measure the full action bar rather than a button that is no longer in its final row; the original spacing threshold was retained. No UI behavior was changed.
- Single-EXE extraction, payload checks, native setup wizard and corrupt-payload rejection passed.
- Microsoft Defender found no threats; real-time protection remained enabled.
- Published Drive installer hash matched the scanned build.
- All four installed executables matched the tested release manifest.
- After restart and approved rule refresh, both BDS servers were Ready and both Online entries were Advertising with no protection blockers.

## Next test (visibility now confirmed; joining pending)

Use an approved Xbox account on a genuinely separate internet connection, such as mobile data, and try each Friends entry. Record which world appears and whether joining succeeds. Also verify an unauthorized account is refused and existing LAN console access still works. Do not treat advertisement alone as an external-access pass.

Keep credentials, live account data, worlds and identity material out of Git and release artifacts. For subsequent application updates, follow AGENTS.md: build/test/Defender-scan the single EXE and publish a checksum-verified latest installer to the private Drive setup folder, retaining the prior copy.

## Current open issue: external joining

The user confirmed both Friends worlds are visible on a first-generation Switch running 26.60, but neither joins. The Switch is on a different internet connection from the server PC. It reaches "Connecting to external server" then reports "an error occurred" for both. This suggests transfer is attempted; the failing boundary is not yet proven.

Both BDS servers remain Ready, both broadcasters Advertising, and protection has no blockers. The independent status API now sees both public ports online with the correct distinct world names/modes. DNS has one IPv4 record and no IPv6 record. No new backend session-history event was recorded during the original failed attempts.

The unchanged installed helper was cleanly restarted once with private stdout/stderr capture to diagnose a fresh Survival retry. Log paths are recorded in the current chat workspace work\active-join-logs.json. No additional networking, firewall or authentication changes have been made. RemoteVerified remains false. Do not describe external joining as working.

## Gateway transport update — 29 October 2026

Replaced the RakNet-only public gameplay gateway with authenticated NetherNet HTTP/WebRTC transport. The existing Friends advertisements remain JSONRPC/type 7. Lightweight UDP pings remain available for status tools. Server identity keys persist in the configured identity directory. Signed client identity, per-world ACL checks and backend host-only protection remain enforced.

Installed tested release outputs/release-20261029-224816. Rollback binaries: C:\MinecraftServers\MultiServer\backups\migration-panel-20261029-225406-059. Two new helper-scoped inbound TCP rules for 19140/19141 were installed; existing UDP and backend blocks were retained. Inventory: C:\MinecraftServers\MultiServer\backups\onlinegateway-tcp-20261029-230017-365.

Verified both public HTTP /v1/join endpoints through quinnminecraft.ddns.net return the correct distinct world names and protocol 2225. Both worlds Advertising; protection SnapshotMatches true with no blockers. Actual external Switch join remains pending. Helper was restarted independently after deployment shell cleanup; work/active-join-logs.json references the earlier helper and is no longer the current stdout capture.

Full build/tests including actual network listener tests passed, review completed, single-EXE package tests and Defender scan passed. Installer retained locally in current chat outputs/nethernet-gateway-20261029/NetherNetSetup.exe. SHA256 f2fb9c601ec4376b72864939f141908671d765f7db46cc3ad25dc437dd32d3f7. Drive publication was rejected by automatic approval review because this specific external synced destination requires explicit user authorization. Do not retry until authorized.

## External Survival join confirmed

The user confirmed from the first-generation Switch on a different internet connection: the trust prompt appeared, add-ons downloaded, and Survival loaded successfully. This verifies the actual authenticated NetherNet transfer and gameplay path for Survival. Creative external joining still needs its own user test; do not claim it passed yet. Codex remains installed.

The user explicitly authorized Drive publication. The tested installer was successfully published to G:\My Drive\Minecraft Server Setup\NetherNetSetup.exe with checksum verification and the previous installer backed up. The earlier publication approval blocker is resolved.

## Resolution confirmed — both worlds

The user also confirmed Creative loads the correct world from the external Switch Friends entry. Both Survival and Creative external joining are now user-verified, including Survival's trust prompt and add-on download. This resolves the reported Friends visibility and external joining issues while retaining Codex. Historical pending-test statements above are superseded by these confirmed results. The tested installer is published to the approved Drive destination and the previous installer retained as a backup.

## Ongoing workflow requested by user

Maintain the current handover at G:\My Drive\Minecraft Server Setup\CODEX-HANDOVER.md alongside the latest tested installer. Update both repository documentation and Drive handover after developments. Keep GitHub current by committing validated changes and pushing the working branch, codex/online-private-access. Keep installers off the Desktop; preserve the application shortcut. AGENTS.md records these standing requirements.



## Account list update — 29 October 2026

Accounts now has separate Helpers and Broadcasters sections. Helpers are expanded and Broadcasters collapsed whenever the panel opens. Both sections can be toggled; refresh preserves their open/closed state. The shared edit/reauthenticate/remove/role/Online access actions use the selected row's stable account ID in either section. Only helpers can be assigned to LAN players. Non-helper accounts, including explicitly unassigned accounts, are in the second section with their role visible.

The top status now reports non-helper accounts and helpers separately, followed by active players. Regression checks cover role partition/counts, default expansion, selection across sections, and collapsed selection clearing. The complete build and native UI suite passed. Installer extraction, integrity, native wizard and corrupt-payload checks passed, and Defender found no threats with protection still enabled.

Release: release-20261029-232439. Drive installer SHA256: 9f3e2f45f97755b49fb85e18905c7ff11e56b20eea02ca34b833957e559b4034. Updated the installed panel only; the unchanged helper, broadcaster worker and control binaries already match this release, so neither world needed a restart. Previous panel and installer are retained in Drive Archive. User visual acceptance of this UI update remains pending; both external world joins were confirmed before this UI-only update.

## Top count label rename

The user requested the top status counts be named "Broadcasters" and "Players". The former non-helper/account count is now labelled Broadcasters, and the helper-account count is labelled Players. Active connected players remain separately reported as active players. Account sections retain Helpers and Broadcasters with their existing defaults. This is a display-label change only.

Label update release: release-20261029-232928. Full build/native tests, installer package checks and Defender scan passed. Installed panel updated without restarting worlds. Installer SHA256: 75798a8885256098d1098726166f85d724e88797194ecd59b04f29eeeeb8b762.

## Add-on source search, names and grouped results — 30 October 2026

See ADDON-SOURCE-AUDIT-2026-10-30.md for researched public source links and verified matches. All 28 library pack entries now have references: 23 matching API manifest UUIDs, two Better Backpacks entries Unknown against the current API release, three Custom / protected entries. RG Shader Skin Safe modifications are user-confirmed; Modern Furniture BP/RP modifications are suspected per the user. Their current bytes and the 20 original .mcaddon/.mcpack files are privately backed up in Drive Add-on Originals. Do not replace or unprotect custom files without explicit user instruction.

Installed release release-20261030-001316. Existing library and new archive display names/descriptions resolve English language keys without changing manifests, UUIDs or versions. Verified live packs.list shows Airplanes 1.2 and Grappling Hook instead of pack.name. Add-on results sort Up to date, Unknown, Out of date, Custom / protected; counted group buttons independently show/hide each group and preserve collapse state through refresh. All groups start expanded. Update all verified includes hidden eligible results. Settings include a persistent protection checkbox. Backend rejects API checks/downloads/cached provider staging for protected packs; local archive reviews remain available for deliberate manual work. Live RG API check was refused as expected.

Full build/native UI tests, localization/archive/reload tests, protected-source and API/cached-download/staging checks passed. Installer package/wizard/corruption tests passed, Defender found no threats. Installer SHA256 7e5e3faa5f3e8aeff6c11b6e6072830f75deae59c354be2d992e9570040b824e. Installer is published in Drive with previous copies retained. Helper update used a clean save/restart while worlds were empty; both worlds returned Ready and Advertising. No add-on update was staged by this source search. User visual acceptance of the new result controls remains pending.

## User completed managed add-on updates — 30 October 2026

The user finished sorting/updating all managed add-ons and asked to refresh installers and saved files. Live inventory now has 28 entries: 25 managed library versions match verified source versions and three custom/protected entries (RG Shader Skin Safe and Modern Furniture BP/RP). The previous Better Backpacks mismatch is superseded: the library and Survival use the upstream 1.10.1 UUIDs. Creative's two new Backpack entries remain staged, not active. This save operation preserves that pending state. No unmanaged/custom pack was replaced or unprotected.

ADDON-VERSIONS-2026-10-30.md records the current library, deployed and pending versions. A new full private snapshot with the complete add-on library was requested in the designated Drive Backup Snapshots folder. Application code is unchanged and the four installed executables still match the previously tested working release; installer/release packages are refreshed with the latest source documentation. Live private account/config/world data belongs in the private snapshot, never GitHub or the general-purpose installer.

The full snapshot completed and validated: Backup Snapshots\2026-10-30-003031-updated-addons\Minecraft-20261030-003221-96247e7724b24d72.zip. Normal snapshot recovery applied the user's already-staged Creative Better Backpacks selections. Both worlds now have 1.10.1 active with no pending pack operations; earlier pending-state notes are historical. The user then requested optional automatic updates for servers and managed add-ons, with independent persistent switches. These settings are intended on for this installation and off by default in new installations. See AUTOMATIC-UPDATES-2026-10-30.md for policy and tests. Custom/unmanaged packs remain protected.

## Optional automatic updates installed and enabled

Release release-20261030-004835 is installed and both worlds returned Ready. Two independent switches at the top of Updates control automatic server and managed add-on updates; both are enabled for this user and persist in MultiServer/automatic-updates.json. The helper owns the worker, so it operates with the panel closed. Fresh installations default off. Checks are due every 15 minutes after both worlds have been empty and Ready for five minutes. Manual pending changes, active maintenance/recovery and players defer automatic work. A blocked server protocol update does not prevent independent add-on checks. Turn-off remains available during maintenance; installation already applying finishes its recovery path.

Official server updates retain the existing compatible-version, anti-downgrade, verified backup and recovery path. Managed add-ons require a newer matching UUID and the normal archive/engine/dependency checks. Both the selected pack and companions are checked for custom protection. The supervisor checks player count under its lifecycle lock before any automatic stop. Interrupted or partially completed stopping recovers attempted worlds using an independent recovery budget. Normal startup applies staged packs with existing verified pack/activation rollback backups. Custom/manual packs are never automatically replaced.

Verified unit/integration tests cover independent persistence, corrupted settings, five-minute idle/15-minute due policy, off during maintenance, players/protocol deferral, independent addon checks during protocol deferral, successful enabled-pack deployment with backups/restart, protected companions and interrupted/partial-stop recovery. Native UI switch tests and the full build passed. Single-EXE extraction, wizard, integrity and corruption checks passed. Both main installer and native setup/recovery tool passed Defender scans. Main installer SHA256 fe868800bddb86e0ebfb26f98f24b292d5bb2af8aab37f30f96d595a7c33ee0c. Native setup tool SHA256 1025dae83e83c578adc3be4754360646ef328b0ff9e549bd82c986fc48c43c0e. Live preferences read back servers=true/addons=true; protection SnapshotMatches=true with no blockers. The timed production worker has not yet run a scheduled cycle at this checkpoint; successful update execution was verified by integration tests.

The managed add-on state is 25 verified source versions and three protected custom entries. Both Creative and Survival have the user's Better Backpacks 1.10.1 packs active; no manual changes remain queued. No custom files were replaced. All active installer/recovery tools and saved release/source records are being refreshed in Drive; dated archives are retained as history.

Final full snapshot completed and validated: G:\My Drive\Minecraft Server Setup\Backup Snapshots\2026-10-30-005306-auto-updates-enabled\Minecraft-20261030-005410-fee8e9ebcb172f6c.zip. SHA256 77ed5267cdcb5f149ac5927c04376ae6272a8d368222fd2fbef69293d1add226. Its archive was inspected to confirm both automatic update preferences are enabled and provider API credentials are excluded. Both worlds are running and Ready after capture. Source implementation commit: 6b13a56. Main installer, native setup/recovery tool, release/source archives, add-on version records and this handover are synchronized to the approved Drive location; historical copies are retained.

## Automatic source identification on import — 30 October 2026

Release release-20261030-064914 adds automatic CurseForge source identification after successful imports. See IMPORT-SOURCE-DISCOVERY-2026-10-30.md. It uses retained download file IDs, exact fingerprint matches or a bounded popularity-sorted name search, and always requires official archive byte-length/checksum equality plus a valid Bedrock project. New imported packs retain an archive SHA256 and extraction uses immutable inspected bytes; source assignment requires the same imported UUID/version/hash. Existing mappings and custom protections are preserved. Missing keys or failed lookup never undo a successful import. Completion reports source-link results, and Updates reloads source settings.

Full build/native tests, provider negative/ambiguous/modified-file tests, source preservation and immutable extraction tests passed. Real read-only API verification identified Dynamic Light project 1369480 / file 8601053 through both download provenance and checksum-verified name search. The fingerprint index itself returned no match for that known file and is treated as optional. Installer extraction/wizard/integrity/corrupt-payload tests and Defender scans passed. Drive installer SHA256 98cf413fde1cc9bb13b9e2860eff215adbcd5b1ee5165581c38363f4e37d8747; native setup/recovery tool SHA256 1025dae83e83c578adc3be4754360646ef328b0ff9e549bd82c986fc48c43c0e.

LIVE DEPLOYMENT PENDING: Windows cancelled the administrator launch (operation cancelled by user). Do not claim the live helper/panel has this feature until installed binary hashes match release-20261030-064914. Both worlds remain on the previous working application release-20261030-004835. The new tested installer is already published to Drive and the setup/recovery tool was refreshed. A user question is pending about showing the administrator prompt again. Existing source mappings, protected packs and automatic-update settings have not been changed by source lookup testing.

### Import deployment completed

The user explicitly approved showing the Windows administrator prompt again. Release release-20261030-064914 is now installed; both worlds are running and Ready. The previous pending-deployment note is historical and resolved. Live addons.identify.import correctly found Dynamic Light project 1369480/file 8601053 and preserved both existing entries. The source settings file was byte-identical before and after that live test. Three custom protections remain present; both automatic update preferences remain true. Host-only protection SnapshotMatches=true with no blockers. No live add-on was imported, replaced or staged by these verification calls.

Main installer remains checksum-verified in Drive at SHA256 98cf413fde1cc9bb13b9e2860eff215adbcd5b1ee5165581c38363f4e37d8747. The native recovery tool still matches SHA256 1025dae83e83c578adc3be4754360646ef328b0ff9e549bd82c986fc48c43c0e. Current source/release documentation is published to Drive and GitHub. The last validated full world/configuration snapshot remains the 2026-10-30-005306-auto-updates-enabled capture; this import feature update changed application binaries and documentation while preserving the live game configuration.












Utility-group staging verified 29 November: all 12 utility BP/RP entries enabled, including Grappling Hook BP explicitly because it lacks a UUID dependency link. Both worlds Ready, no pending changes; Survival selected-version/enabled state unchanged. Pre-step state saved under backups/prizma-utilities-20261129-182907. PS5 group check requested.





















