# Resource pack download pacing

The gateway normally sends 128 KiB chunks with a 200 ms pause after each response. A world can opt into a shorter, bounded pause using `resource_pack_chunk_delay_ms` in its server entry in config.json. Zero or an omitted field preserves 200 ms. Accepted overrides are100 through1000ms; explicit -1 removes only the artificial delay, retaining client requests and network backpressure.

Both LAN and Friends listeners use the same per-world setting. Pack bytes, UUIDs, versions, required-pack policy, request ordering, checksum validation and authentication are unchanged. Existing installations and other worlds retain conservative delivery unless explicitly changed. Listener settings load when the helper starts; changes require a safe empty-server restart.

Initial trial: Test only, 100 ms. Keep Survival and Creative on the omitted/default value until an actual Switch download succeeds. The 82.4 MiB Survival pack set has a theoretical pacing floor of roughly 132 seconds at 200 ms and 66 seconds at 100 ms, excluding network transfer, request latency and client processing. This is not a guaranteed wall-clock improvement. A shorter pause may overload a slow client; revert to omitted/200 if testing shows failures. Never remove add-ons or change their identities to obtain a speed result.

Validation: config bounds and legacy fallback, unchanged 128 KiB size, proxy package tests, and an isolated real chunk-handler transfer of a synthetic 1 MiB archive with checksum/order verification and cancellation. The handler test measured about 1.81 seconds at 200 ms and 0.91 seconds at 100 ms. It is a loopback/sink test, not a Nintendo console result. Switch validation remains required.

## Larger-chunk trial

The first real Switch trial succeeded, but gateway stage timestamps measured 67 seconds from requesting the full pack set to AllPacksDownloaded. This matches the 128 KiB/100 ms pacing floor closely, so the next trial increases the amount per request while preserving the 100 ms pause.

`resource_pack_chunk_size_kib` accepts omitted/zero (128 KiB), 128, 256 or 512. Invalid direct use falls back to128KiB and normal config validation rejects unsupported sizes. The chunk upper bound is512KiB; it does not enable unlimited buffering. Both listener paths use it. Test-only proposed profile:512KiB/100ms; all original worlds keep128KiB/200ms until actual console verification. The approximate pacing floor for82.4MiB becomes17 seconds plus round-trip/network/client work; not a promised total. Synthetic chunk-handler tests at128/256/512KiB preserve complete archive checksum, offsets, sequence and cancellation, including final short chunks. Actual Switch validation remains required; revert Test to128KiB/100ms if larger chunks cause failures.
## User-requested maximum-speed trial

The user explicitly requested trying maximum download speed. Use Test only with resource_pack_chunk_delay_ms=-1 and resource_pack_chunk_size_kib=128, retaining the original packet size to isolate pacing. The library normalizes the negative delay to no wait; client-driven chunk requests, ordered transport and backpressure remain active. There is no guaranteed Mbps rate and no change to authentication, required-pack policy, cache identities or payload bytes. Synthetic full-handler tests cover checksum/order/cancellation at zero pacing. Switch validation is pending; do not promote to original worlds without successful trial. The larger-chunk capability remains optional and is not combined with this initial uncapped trial.

User also directly observed Cached Data present after download and gone after closing Minecraft, supporting session-limited client storage. This throughput change does not fix cache persistence.