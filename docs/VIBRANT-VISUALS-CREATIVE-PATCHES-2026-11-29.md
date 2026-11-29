# Creative Vibrant Visuals compatibility trial — 29 November 2026

Scope: Modern Furniture and Better Backpacks only, applied to Creative after explicit user approval. Survival retains its original versions. PS5 confirmation remains required; these changes do not prove the cause of the graphics-menu lockout.

Modern Furniture BP/RP: local version 1.0.2, matching dependencies, resource-pack PBR capability and minimum engine 1.21.120. All 2,325 non-manifest source files retain their original bytes.

Better Backpacks BP/RP: local version 1.10.2 with matching dependencies and PBR capability/minimum engine. Fifteen texture-set declarations now describe the existing three-channel MER maps correctly. Three shared grayscale TGA height maps are converted losslessly to single-channel PNG and referenced by those declarations. Original TGA files, scripts, color maps and material-map bytes are retained. 126 original files remain unchanged.

Both patches preserve pack and module UUIDs. All four entries are protected from automatic upstream replacement. Existing Modern Furniture and RG Shader custom protections are retained. Original bundles and a verified Creative rollback archive are retained outside Git.

The source-only generator is scripts/vvpatch. Its tests cover malformed/colored TGA rejection, orientation/RLE decoding, shared-map reuse, unchanged source files, version/dependency matching and reproducible ZIP output. Focused tests passed. Both final bundles passed Defender scans and panel previews. No panel application code changed: the current tested installer remains release-20261129-091745.

Patch checksums (SHA256):
- Modern Furniture: 061279999d61e6c898991259548aa91f1464bd81f572aac14841ce2da71d18f3
- Better Backpacks: efe8ff421b71fb90859b2092ffd84367d4ed495390eb2ff070f3342a80ca51db

References:
- https://learn.microsoft.com/en-us/minecraft/creator/documents/vibrantvisuals/vvresourcepacks?view=minecraft-bedrock-stable
- https://learn.microsoft.com/en-us/minecraft/creator/reference/content/texturesetsreference/texturesetsconcepts/texturesetsintroduction?view=minecraft-bedrock-stable

PS5 next step: leave and rejoin Creative, accept refreshed resource-pack downloads, then check whether Vibrant Visuals can be selected and furniture/backpack textures render correctly. Do not deploy to Survival until the trial is assessed.

Deployment verified: Creative Ready after restart at 09:54:09Z; patched files match library. Survival pack selections, version pins and affected file bytes unchanged; Survival did not restart. Online protection matches with no blockers. PS5 test pending.


## PS5 result and recovery

The user tested the Creative-only trial and reported Vibrant Visuals still greyed out and a solid grey sky. The trial is unsuccessful and must not be promoted to Survival. Server readiness, source validation and byte checks did not validate client rendering.

Recovery uses the exact original Modern Furniture and Better Backpacks bundles saved before the trial. All 2,325 Modern Furniture and 141 Better Backpacks non-manifest files are independently verified byte-identical to those originals; no new grayscale PNGs or edited texture sets remain in the recovery bundles. Original PBR/minimum-engine declarations are restored. Only manifest names, header/module versions and matching paired dependency versions differ, using 1.0.3 / 1.10.3 to force a fresh client download. UUIDs and script API dependencies are preserved. This restores graphics content, not an earlier world save; current building progress is retained. Both source records remain protected as locally modified.

Recovery follows the normal Creative-only preview/stage/apply route while empty and cleanly stopped. Survival is excluded. A fresh scoped rollback backup is made before recovery. The user has left Creative for maintenance. No other pack is disabled or reordered. Existing Prizma/biome/fog assets are not changed by this recovery; the exact cause of the grey sky is unproven. The server console does not expose the PS5's client renderer errors.

Recovery bundle SHA256:
- Modern Furniture: 7727db9e64cfe058fd9753dc9477f5aa835b53ad8b1e9d1590501ad5280398ac
- Better Backpacks: 0227db12c3278591b3bbd2e2f0932508bf4cf2fc196827fe594d9fdfcc604bad

Artifacts are saved under the existing Drive compatibility folder, Original-Graphics-Restore. Earlier trial artifacts remain for diagnosis and are not recommended for use. Next client check: fully close/reopen Minecraft on PS5, rejoin Creative, download refreshed packs, and report whether the sky returns to normal. Vibrant Visuals remains unresolved until verified on the client.

Recovery deployment verified: Creative restarted 17:47:51Z and both worlds Ready with no pending changes. Deployed files match recovery bundles. Survival affected pack bytes and process unchanged. Client sky check pending.


## Persistent grey sky: Prizma isolation test

After the original-graphics recovery, the user confirmed the sky was still grey. The cause therefore remains unresolved; restoring the furniture/backpack assets did not fix it. Read-only inspection confirmed active Prizma 1.0.14 overrides standard Overworld sky colors, fog and atmosphere. That is a testable candidate, not proof of causation.

The user explicitly approved disabling only Prizma on Creative and left the world for maintenance. The test saves the current selection, cleanly stops Creative, stages only Prizma off, validates no linked changes, applies through the normal transactional backup path, then restarts. World data is not restored or edited. Survival keeps Prizma enabled and its activation files are checked unchanged. Other Creative add-ons remain enabled with the recovered furniture/backpack assets.

This is a temporary diagnostic state. Next: rejoin Creative on PS5 and check whether the sky is normal, and separately whether Vibrant Visuals is available. Do not interpret server readiness as graphics validation. Preserve the user's ability to restore the prior Prizma selection after the test.

## RG Shader follow-up test

The user confirmed Creative still has a grey sky and unavailable Vibrant Visuals with Prizma disabled, then explicitly requested RG Shader be turned back on. Creative was empty and had no pending changes. Enable only the existing locally modified RG Shader Skin Safe (8adcc0c5-8c05-4c3b-b717-58ac09900b36) on Creative using the clean stop/stage/apply/restart path, with current selection saved first and pending-operation scope checked. Keep Prizma off, Survival unchanged, and all custom-source protections intact. This is a user-requested rendering test, not proof of VV compatibility or a confirmed fix. PS5 result pending.

## User correction and resumed Prizma test
The user found sky rendering was switched off in Minecraft settings. The grey sky must not be treated as evidence against Prizma or the patches. Creative has returned to Prizma on / RG Shader off at the user's request; original furniture/backpack graphics remain. Restart 18:02:18Z. VV remains unresolved; plain local PS5-world baseline requested before further changes.


## Isolated test result
PS5 confirms VV works with Prizma alone. Original Creative world was verified/restored after that test. User approved continued grouped testing. A separate diagnostic world now has Prizma plus Modern Furniture (original graphics) and Pet Furniture only. Original world retained privately; group result pending. No individual blocker established yet.


## Furniture group result
PS5 confirms VV works with Prizma plus original-graphics Modern Furniture and Pet Furniture. Their missing declarations did not block this combination. Next test adds six utility add-ons: ProPortals, OpenBlocks Elevator, MachineCraft, Grappling Hook, Dynamic Light/Offhand Torch and Grave. Same separate diagnostic world; original world remains preserved. Utility-group result pending.


## Utility group result
PS5 confirms VV unavailable after the six utilities are added. The next comparison removes only Dynamic Light/Offhand Torch BP+RP from the failing combination; other packs stay selected. This tests the user's suspicion; result pending. No individual blocker proven yet.


## Dynamic Light comparison result
PS5 reports VV still unavailable with Dynamic Light off. Its removal alone is insufficient; multiple blockers remain possible. Next comparison additionally removes Grappling Hook and Grave, keeping Prizma + both furniture packs + ProPortals + Elevator + MachineCraft on the separate world. Result pending; original world and Survival preserved.


## Three-utility result
PS5 reports VV still unavailable with ProPortals + Elevator + MachineCraft on the known-working Prizma/furniture baseline. Next test removes Elevator and MachineCraft, leaving ProPortals only. Other utilities stay off. Result pending.


## ProPortals comparison
PS5 reports VV unavailable when ProPortals alone is added to the successful Prizma/furniture baseline. Removed its BP/RP for reversal confirmation; result pending. Strongly implicated, not yet proven sole blocker. Metadata-only addon-context patch is a candidate; no patch applied.


## ProPortals reversal confirmed and patch candidate
PS5 confirms VV returns with ProPortals removed. Local 1.0.1 metadata-only BP/RP trial adds product_type=addon, preserves all 18 non-manifest files, engine minimum, UUIDs and script API versions; matched versions updated. Defender clear, preview/update path restricted to diagnostic Creative; Survival stays original 1.0.0. Patch SHA256 6b29bd82cd01f85cac2c61f34cb315d2f0b0f170bb76b04f263870d05ee9ada7. Patched PS5 result pending. Other possible blockers still need testing.


## Metadata trial outcome and next priority
PS5 reports VV still unavailable with ProPortals 1.0.1 metadata patch. Not a validated fix. User requests identifying other blockers before further portal repair. Next separate-world test is known-working Prizma/furniture baseline + OpenBlocks Elevator BP/RP only; ProPortals and all other utilities off. Result pending.


## Elevator passes VV; MachineCraft isolated test
PS5 confirms Vibrant Visuals works with Prizma + Modern Furniture original graphics + Pet Furniture + OpenBlocks Elevator. Next diagnostic test removes Elevator and adds only MachineCraft BP/RP (b809eaf2-2901-40d6-b542-b1571ca54724 / 6c248021-22e4-4033-ac28-a6804216a88a). Exact desired selection and Survival state verified; both worlds Ready with no pending changes. ProPortals and all other utility candidates off. MachineCraft PS5 result pending.


## MachineCraft disables VV; Dynamic Light isolated test
PS5 reports VV unavailable with MachineCraft BP/RP added alone to the known-working Prizma/furniture baseline. MachineCraft is therefore another demonstrated incompatible addition in this combination, alongside ProPortals. No repair attempted, per user priority to identify blockers first. Current diagnostic test removes MachineCraft and adds only Dynamic Light/Offhand Torch BP/RP. Exact desired selection and Survival state verified; both worlds Ready with no pending changes. ProPortals and all other utility candidates off. Dynamic Light PS5 result pending. Elevator, Modern Furniture original graphics and Pet Furniture have passed their observed combinations.


## Dynamic Light passes VV; Grappling Hook isolated test
PS5 confirms VV available with Dynamic Light/Offhand Torch added alone to the known-working Prizma/furniture baseline. Current diagnostic test swaps Dynamic Light for Grappling Hook BP/RP. Exact desired selection and Survival state verified; both worlds Ready with no pending changes. ProPortals and MachineCraft remain excluded; Grappling Hook PS5 result pending. Progress: four other add-ons passed (Modern Furniture original graphics, Pet Furniture, Elevator, Dynamic Light); ProPortals and MachineCraft make VV unavailable. Ten original add-ons remain unverified including current Grappling Hook: Grave, Simple Storage, Security Cameras, Airplanes, Vein Miner, BioScape, Leaves Decay, Better Backpacks, Myths and Magic, Grappling Hook. Future grouped tests can reduce required joins.


## Grappling Hook passes VV; Grave isolated test
PS5 confirms VV available with Grappling Hook BP/RP added alone to the known-working Prizma/furniture baseline. Current diagnostic test swaps Grappling Hook for Grave BP/RP. Exact desired selection and Survival state verified; both worlds Ready with no pending changes. ProPortals and MachineCraft remain excluded; Grave PS5 result pending. Nine original add-ons remain unverified including this Grave test. No pack bytes or application code changed.


## Grave passes VV; four-addon group test
PS5 confirms VV available with Grave BP/RP added alone to the known-working Prizma/furniture baseline. Current separate-world diagnostic removes Grave and adds Simple Storage, Security Cameras, Airplanes and Better Backpacks (original graphics local 1.10.3), with both BP/RP for each. Exact desired selection and Survival state verified; both worlds Ready with no pending changes. ProPortals and MachineCraft remain excluded. Group PS5 result pending; split the group if unavailable. Eight original add-ons remain unverified including these four; remaining others are Myths and Magic, BioScape, Vein Miner and Leaves Decay.


## Storage cameras airplanes backpacks pass; final unverified group
PS5 confirms VV available with Simple Storage, Security Cameras, Airplanes and original-graphics Better Backpacks local 1.10.3 together on the Prizma/furniture baseline. Current separate-world diagnostic removes that group and adds Myths and Magic BP/RP, BioScape BP/RP, Vein Miner BP and Leaves Decay BP. Exact desired selection and Survival state verified; both worlds Ready with no pending changes. ProPortals and MachineCraft remain excluded. These four are the last unverified original add-ons; group PS5 result pending. If it passes, verify all passing add-ons together before restoring the original Creative world.


## Final four pass VV; combined passing-stack test
PS5 confirms VV available with Myths and Magic, BioScape, Vein Miner and Leaves Decay together on the Prizma/furniture baseline. Every original active add-on has now been covered by controlled subset tests. Fourteen non-Prizma add-ons passed their observed combinations; ProPortals and MachineCraft made VV unavailable when added independently. Current separate diagnostic world combines Prizma and all 14 passing add-ons (26 component packs), with only ProPortals BP/RP and MachineCraft BP/RP excluded from the original enabled selection; RG Shader remains off as originally selected. Exact desired selection and Survival state verified; both worlds Ready, no pending changes. Combined PS5 check pending before any claim that the full remaining stack works. Original Creative world still preserved and must be restored after testing; portal metadata-only trial remains failed and disabled.


## Combined stack confirmed; ProPortals and MachineCraft block VV
PS5 confirms Vibrant Visuals works with Prizma and all 14 other passing original add-ons together (26 component packs). Only ProPortals and MachineCraft BP/RP are disabled; RG Shader remains off as originally selected. This completes the requested blocker identification: original ProPortals 1.0.0 and its metadata-only local 1.0.1 trial disable VV; MachineCraft 4.0.0 also disables VV in isolated addition. Other original add-ons passed and now the full remaining stack passed together. The active Creative connection still serves the separate diagnostic world, not the original. Original world preserved at backups/prizma-clean-world-20261129-181818/OriginalCreativeWorld; original baseline JSON unchanged. Await user choice: restore original Creative with the two blockers disabled, or continue repair trials on the separate world first. Do not promote failed portal patch. Survival unchanged; no application changes.


## ProPortals PBR capability repair trial
User explicitly requested repairing both blockers on the separate diagnostic world. ProPortals local 1.0.2 adds resource capabilities pbr, retaining addon-context metadata and bumped/matched manifest versions; min engine 1.26.30, module UUIDs, script API dependencies and all 18 non-manifest files unchanged. Archive reread/hash checks and Defender passed. Patch SHA256 71544a048857d365898426c70b0682fc96d6998d17595a07723fd837411b7c7c. Creative-only preview/stage/apply completed, PBR declaration/version verified; all passing add-ons remain active, MachineCraft off. Survival retains ProPortals 1.0.0 with unchanged enabled/version state. Both worlds Ready; PS5 result pending. Originals, patch, build recipe, hashes and scan saved in Drive Add-on Compatibility Patches/2026-11-29/ProPortals-PBR-Trial. Independently prepared but NOT APPLIED MachineCraft local 4.0.1 counterpart with pbr + addon metadata and 248 unchanged non-manifest files, scan clear, SHA256 a056c1d939226b07c9f4042d09bfda8d127cfff351d66f06bafad37984973004; artifacts in MachineCraft-PBR-Trial. Original world restoration must deliberately select tested versions or original-assets rollback, never silently change saved baseline pins.


## ProPortals PBR repair passes; MachineCraft repair full-stack test
PS5 confirms ProPortals local 1.0.2 PBR capability repair restores VV alongside all previously passing add-ons. Applied the independently prepared/scanned MachineCraft local 4.0.1 counterpart on diagnostic Creative only. Two manifests changed: resource pbr capability, addon metadata and matched local version/name/dependencies. All 248 non-manifest MachineCraft files, script API dependencies, UUIDs and engine minimum 1.26.60 unchanged. Deployed files match validated library bytes, full original enabled UUID selection now matches the saved baseline, with ProPortals 1.0.2 and MachineCraft 4.0.1; RG Shader remains off. Both worlds Ready with no pending changes. Survival retains original ProPortals 1.0.0 and MachineCraft 4.0.0; enabled/version state unchanged. Final PS5 both-repairs result pending. Once confirmed, work/restore-creative-validated-repairs.ps1 is prepared to restore exact original-world bytes and original selection with only those two validated version overrides, retaining diagnostic world and checking hashes/Survival state. Original baseline JSON remains unchanged. A current original-world backup is checksum verified on Drive Backup Snapshots/2026-11-29-prizma-isolated-test/OriginalCreativeWorld-before-repairs.zip. Restoration script has NOT run.


## Both original worlds restored and updated; PS5 confirms VV success
User confirmed both PBR repairs work with the full stack, explicitly requested restoring original Creative and applying all tested add-on changes to Survival. Original Creative world moved back from private preservation, byte checks passed before applying packs, original full enabled selection retained with deliberate validated ProPortals 1.0.2 and MachineCraft 4.0.1 version overrides. Diagnostic world retained as DiagnosticWorld-Final-193725 in backup folder 181818. Survival clean-stop backup verified entry-by-entry; applied the same complete tested selection/versions, including original-graphics Modern Furniture 1.0.3 and Better Backpacks 1.10.3 wrappers. Survival world data/server.properties unchanged before restart except activation JSON; gamemode=survival, allow-cheats=false, force-gamemode=true; live saved achievement flags enabled. Both worlds Ready with no pending changes, selections/versions identical, 540 repaired deployed files checked against validated library copies. Optional auto server/add-on updates remain on; four repair entries protected locally_modified, existing custom protections retained. Stale firewall evidence found at final check; refreshed existing read-only audit task with administrator approval, SnapshotMatches=true and no blockers, both broadcasters advertising. USER FINAL PS5 CONFIRMATION: both original worlds are correct and Vibrant Visuals works in both. Survival rollback ZIP SHA256 df660d05418626f3d3662ca32023ae7df19890d6039314fc5669f8c03fb5fe31 published under Drive Backup Snapshots/2026-11-29-survival-vv-repairs. Current Creative original-world archive under Backup Snapshots/2026-11-29-prizma-isolated-test/OriginalCreativeWorld-before-repairs.zip. Validated repair bundles and deployment evidence under Add-on Compatibility Patches/2026-11-29/Validated-Repairs. Scoped world backups do not replace full-installation snapshot pointer. No application binary changes; tested/scanned current installer 181749 unchanged. Restoration is complete: original backup subfolder OriginalCreativeWorld no longer exists because it is the live world again; never mistake retained diagnostic world for the original. Cosmetic follow-up: MachineCraft local manifest caption has translation-key suffix; any readable-name cleanup should preserve tested pack bytes or use a deliberate new-version trial.

