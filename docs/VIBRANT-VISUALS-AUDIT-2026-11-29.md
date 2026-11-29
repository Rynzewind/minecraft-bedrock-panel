# Vibrant Visuals add-on audit — 29 November 2026

All 31 installed pack entries were scanned: 16 resource packs and 15 behavior packs. Both active resource-pack stacks contain the same 15 enabled resource packs. RG Shader is installed but disabled on both worlds. All 30 enabled resource-pack manifests match the scanned library manifests. A further 5,874 enabled graphics-file comparisons (biome/fog/PBR/lighting-related assets) matched their library copies with zero mismatches. This report describes local-file evidence, not a certified in-game compatibility list.

The player tested on PS5: Vibrant Visuals remains greyed out with a compatible-Marketplace-content message, including after checking main-menu graphics switching. The user declined changing Creative resource packs for isolation tests. No pack selections or pack bytes were changed.

## Findings

- **Explicit PBR/Vibrant Visuals declarations:** Prizma Visuals 2.2, Alylica's Myths & Magic resources 1.0.9, and BioScape resources 2.3.0. All have the `pbr` capability and a minimum engine version above Microsoft's documented minimum. This confirms intended PBR support, not that a combined stack is conflict-free.
- **Incomplete PBR declarations, requiring review:** Modern Furniture WE 14.1 RP has two texture sets (including `textures/blocks/luz_led_1.texture_set.json`) but no PBR capability and minimum engine 1.13.0. Better Backpacks 1.10.1 RP has 15 texture sets, including emissive/height maps, but no PBR capability and minimum engine 1.21.0. These may explain absent surface effects; neither is proven to disable the graphics mode. Simply adding `pbr` would not establish that its assets are compatible. Modern Furniture remains protected as locally modified.
- **RG Shader Skin Safe:** no PBR declaration, minimum engine 1.16.0, old `biomes_client.json`, custom fogs, and 125 non-language asset paths shared with Prizma. It is an incompatible-style visual stack candidate if re-enabled, but is disabled on both servers and cannot currently be blamed for the PS5 warning. Its protected local changes were not touched.
- **Myths & Magic and Prizma:** both supply `local_lighting/local_lighting.json`, but their 32 and 119 local-light identifiers have zero overlap. A common filename alone is not proof of conflict; no disabling flag was found. Myths & Magic and BioScape also add their own custom biome visuals, which need not inherit Prizma's vanilla-biome appearance.
- **Other packs:** no explicit Vibrant Visuals disabling instruction or legacy shader/material replacement was found. Absence of `pbr` on an ordinary add-on is not proof of incompatibility. Behavior packs do not supply the client shader pipeline themselves, although biome/content changes and their companion resource packs can affect appearance.

**Confirmed blockers: none identified by static inspection.** The exact PS5 lockout remains unresolved without a controlled client/pack isolation test. Global resource packs or client settings on the PS5 were not inspected. The warning alone does not identify any specific pack.

## Every installed pack

“Declared PBR” means the manifest opts into PBR assets; “review” means incomplete graphics metadata; “no direct blocker found” is not an in-game guarantee. Versions are manifest versions and may differ from titles.

| Pack | Type | Manifest version | Creative | Survival | Finding |
|---|---|---|---|---|---|
| ProPortals | behavior | 1.0.0 | On | On | Behavior only; check companion resources |
| ProPortals Resources | resource | 1.0.0 | On | On | No direct blocker found |
| RG Shader v3.9.1 (Skin Safe) | resource | 3.9.1 | Off | Off | Legacy visual overlap; disabled |
| [1.0.9 B] Alylica's Myths & Magic | behavior | 1.0.9 | On | On | Behavior only; check companion resources |
| [1.0.9 R] Alylica's Myths & Magic | resource | 1.0.9 | On | On | Declared PBR / VV support |
| Pet Furniture WE 3.3.3 RP | resource | 1.0.1 | On | On | No direct blocker found |
| OpenBlocks Elevator BP v2.2.0 | behavior | 2.2.0 | On | On | Behavior only; check companion resources |
| OpenBlocks Elevator RP v2.2.0 | resource | 2.2.0 | On | On | No direct blocker found |
| Simple Storage BP | behavior | 1.0.0 | On | On | Behavior only; check companion resources |
| Simple Storage RP | resource | 1.0.0 | On | On | No direct blocker found |
| [BP] Security Cameras v5.1 | behavior | 5.1.0 | On | On | Behavior only; check companion resources |
| [RP] Security Cameras v5.1 | resource | 5.1.0 | On | On | No direct blocker found |
| Airplanes 1.3 | behavior | 1.3.0 | On | On | Behavior only; check companion resources |
| Airplanes 1.3 | resource | 1.3.0 | On | On | No direct blocker found |
| MachineCraft | behavior | 4.0.0 | On | On | Behavior only; check companion resources |
| MachineCraft | resource | 4.0.0 | On | On | No direct blocker found |
| Alp's Vein Miner 1.6.2 Azalea Fix | behavior | 1.6.2 | On | On | Behavior only; check companion resources |
| Grappling Hook | behavior | 1.0.3 | On | On | Behavior only; check companion resources |
| Grappling Hook | resource | 1.0.1 | On | On | No direct blocker found |
| BioScape - Behavior Pack V.2.3.0 | behavior | 2.3.0 | On | On | Behavior only; check companion resources |
| BioScape - Resource Pack V.2.3.0 | resource | 2.3.0 | On | On | Declared PBR / VV support |
| Modern Furniture WE 14.1 RP | resource | 1.0.1 | On | On | Review: PBR texture sets, missing declaration |
| Modern Furniture WE 14.1 BP | behavior | 1.0.1 | On | On | Behavior only; check companion resources |
| Leaves Decay | behavior | 1.0.1 | On | On | Behavior only; check companion resources |
| Dynamic Light + Offhand Torch BP | behavior | 1.4.0 | On | On | Behavior only; check companion resources |
| Dynamic Light + Offhand Torch RP | resource | 1.4.0 | On | On | No direct blocker found |
| Better Backpacks v1.10.1 [RP] | resource | 1.10.1 | On | On | Review: PBR texture sets, missing declaration |
| Better Backpacks v1.10.1 [BP] | behavior | 1.10.1 | On | On | Behavior only; check companion resources |
| Grave Add-On V2.0.8 | resource | 1.0.0 | On | On | No direct blocker found |
| Grave Add-On V2.0.8 | behavior | 1.0.0 | On | On | Behavior only; check companion resources |
| ❀ Prizma Visuals 2.2 ❀ | resource | 1.0.14 | On | On | Declared PBR / VV support |
## Sources and limits

- [Microsoft: Vibrant Visuals resource packs](https://learn.microsoft.com/en-us/minecraft/creator/documents/vibrantvisuals/vvresourcepacks?view=minecraft-bedrock-stable): PBR capability, engine minimum and texture-set requirements. This is an opt-in for rendering assets, not a universal “allows/blocks” field.
- [Mojang MCPE-236438](https://bugs.mojang.com/browse/MCPE-236438): the supported-device/Marketplace-content message has been reported misleadingly when in-game graphics switching is disabled. That suggestion did not resolve this user's PS5 case.
- [Minecraft add-on troubleshooting](https://help.minecraft.net/hc/en-us/articles/40076939139085): overlapping content can depend on resource-pack priority. Shared atlases and resource JSON files alone do not prove an incompatibility.

No behavior packs, custom packs, source protections, world selections or client settings were edited for this audit. Any further isolation test requires the user's agreement; the user declined it in this session.