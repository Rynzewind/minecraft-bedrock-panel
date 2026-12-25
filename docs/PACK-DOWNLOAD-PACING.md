# Resource pack download pacing

The gateway normally sends 128 KiB chunks with a 200 ms pause after each response. A world can opt into a shorter, bounded pause using `resource_pack_chunk_delay_ms` in its server entry in config.json. Zero or an omitted field preserves 200 ms. Accepted overrides are 100 through 1000 ms; there is no unpaced option.

Both LAN and Friends listeners use the same per-world setting. Pack bytes, UUIDs, versions, required-pack policy, request ordering, checksum validation and authentication are unchanged. Existing installations and other worlds retain conservative delivery unless explicitly changed. Listener settings load when the helper starts; changes require a safe empty-server restart.

Initial trial: Test only, 100 ms. Keep Survival and Creative on the omitted/default value until an actual Switch download succeeds. The 82.4 MiB Survival pack set has a theoretical pacing floor of roughly 132 seconds at 200 ms and 66 seconds at 100 ms, excluding network transfer, request latency and client processing. This is not a guaranteed wall-clock improvement. A shorter pause may overload a slow client; revert to omitted/200 if testing shows failures. Never remove add-ons or change their identities to obtain a speed result.

Validation: config bounds and legacy fallback, unchanged 128 KiB size, proxy package tests, and an isolated real chunk-handler transfer of a synthetic 1 MiB archive with checksum/order verification and cancellation. The handler test measured about 1.81 seconds at 200 ms and 0.91 seconds at 100 ms. It is a loopback/sink test, not a Nintendo console result. Switch validation remains required.
