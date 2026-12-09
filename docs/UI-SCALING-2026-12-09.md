# UI scaling and viewport repair — 9 December 2026

The panel was already DPI-aware, but fixed decoration and minimum-size measurements made its views feel zoomed in. At the current 150% display scaling, the old header/Activity area consumed most of a short window; long wrapped labels advertised a single-line minimum width and forced whole-page horizontal scrolling. Server rows also grew to fill unused list height. Custom tab-height changes could race the toolkit's cached page geometry and overlap navigation.

Changes:
- Long TextLabel content wraps to the available width throughout the themed panel/dialogs; explicit minimum widths are retained.
- Main header is 52 logical pixels; native font size and Windows DPI awareness are preserved.
- Activity uses 72–112 logical pixels according to available height, retaining its scrollable log.
- Buttons use 30 logical pixels; tabs retain native font/DPI-driven height and compact icons instead of forced 40-pixel tab heights and manual page bounds.
- Server rows are capped at 40 logical pixels, with a 30-pixel minimum and unchanged selection/click behavior.
- Restored tiny windows are enlarged to a useful initial viewport within the monitor work area; user-sized windows at 800x480 or larger remain respected.

Validation includes native long-status wrapping/no page horizontal scroll, useful viewport height, achievement-caption/status bounds, compact native server rows/click targets, account action reachability and Activity density calculations at 96/120/144/192/288 DPI. Focused checks passed at the current 150% scaling. Full project and isolated Online suites passed, including the final native UI run. The first full run caught tab/page overlap; the native-height correction passed focused and full checks. Tested package: release-20261209-123817. Single-file extraction, payload integrity, native setup wizard and corrupt-payload checks passed. Defender scan found no threats with protection enabled. Installer B3862A6CCCF4C7F4C0671D6CE9886C175B82E1BB4706998ED4D396E37C444A71 is checksum-verified on G:. Panel-only update installed after the user approved retrying a cancelled Windows administrator prompt. All four runtime hashes match the release; both server PIDs/start times are unchanged and both remain Ready. Live visual check confirms the Servers view now fits with readable status, compact header/log and bounded rows. User confirms the panel looks much better.

No world, add-on, achievement policy, automatic-update preference or online-access setting changes are included. Only the panel executable should differ; compare all other runtime hashes before using a panel-only deployment. Preserve the current ProPortals 1.0.2 / MachineCraft 4.0.1 repairs and source protections.


