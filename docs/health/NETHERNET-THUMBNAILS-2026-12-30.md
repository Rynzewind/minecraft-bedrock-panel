# NetherNet world thumbnail investigation — 30 December 2026

Outcome: no supported thumbnail transport found in the current LAN or Friends implementation. No live thumbnail trial was deployed. Test became empty (Ready/PID22224) after the user's notification; no restart or world/addon/advertisement changes were necessary or performed. Survival/Creative untouched. Do not describe this as a successful thumbnail test or categorical proof against every future Bedrock protocol.

LAN: internal/config/config.go Server.DiscoveryData constructs netherdiscovery.ServerData, then internal/lan/service.go serializes it as response ApplicationData. Pinned go-nethernet v1.0.27-0.20261104184408-4c06b550759d discovery/server_data.go defines version7 fixed-order binary fields: server name, protocol/version, level name, player counts, game type, editor/hardcore/auth flags, nonce and connection type. No image bytes, thumbnail URL, local icon path or thumbnail identifier. Its decoder rejects unread trailing bytes. Merely adding arbitrary fields to our own config cannot make vanilla clients consume them.

Friends: components/online-broadcaster/runtime.go supplies broadcaster.Status to the pinned go-mcxboxbroadcast dependency. That dependency's status.go resolves the authenticated owner ID, populates room.Status.OwnerID and announces world/session connection metadata. third_party/gophertunnel-online/minecraft/room/status.go and mpsd.go serialize those fields; no thumbnail field. Thus the existing production Friends route already advertises an owner identity. Changing operator permissions or inventing a different owner is not a thumbnail feature. Test remains LAN-only; no new account/broadcaster was created or borrowed.

Native world_icon.jpeg is a local saved-world thumbnail. No code path in the inspected discovery/config/broadcaster routes reads or uploads it. No such file was found in the immediate managed world roots checked. A native icon could be useful for a local import/management panel but does not establish console LAN/Friends display. No pointless icon file was installed and no guessed binary fields were transmitted. Marketplace/featured-server/gallery image APIs are separate services, not evidence that ordinary joinable-world cards accept arbitrary image URLs.

Public references checked:
- https://pkg.go.dev/github.com/df-mc/go-nethernet/discovery (current schema corroborates pinned source; not assumed identical versions)
- https://github.com/df-mc/nethernet-spec/blob/main/README.md (historical LAN discovery description; explicitly based on older game, not sole evidence for current client)
- https://minecraft.wiki/w/Play (joinable games/missing images use generic thumbnails; local screenshot selection is distinct)
- https://github.com/Mojang/bedrock-samples/blob/main/resource_pack/ui/play_screen.json (client-side image bindings, not a documented ordinary server thumbnail upload mechanism)

No supported current implementation to safely trial on Test was identified. Revisit only with a documented client-recognized metadata/image delivery path or new vanilla capability. A panel-only thumbnail feature is technically separate and not requested/implemented here. App/installer unchanged; docs/research only.
