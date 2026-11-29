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

