# Updating NetherNet and Minecraft together

When Minecraft needs a different protocol, the server updater deliberately waits for matching NetherNet support. A newer Minecraft server cannot be made compatible by changing a displayed version number.

1. Use the latest tested `NetherNetSetup.exe` in `G:\My Drive\Minecraft Server Setup`. Keep the installed helper running, let everyone leave, and close the administration panel.
2. Run the installer and select **Update existing NetherNet and compatible Minecraft servers**.
3. Confirm the existing server folder, choose **Install NetherNet update**, and approve the Windows administrator prompt.
4. The installer verifies its payload and connection capabilities before stopping servers. If a new protocol is needed, it first checks that this NetherNet release supports the currently available official Minecraft release. It installs backed-up application files with servers stopped, downloads the matching official server through the existing verified updater, backs up the servers/worlds, reloads the new configuration, then restores the previous running/stopped states.
5. Open the panel and check both servers. A console join is the final end-to-end check.

The update retains worlds, pack selections, settings, accounts, managed/custom source protections and the automatic-update preferences. It does not reconfigure the network. Application backups are under `MultiServer\backups\migration-panel-*`; server/world backups are under `MultiServer\backups\server-updates`. A `network-maintenance` marker pauses automatic startup during the operation. On failure it stays in place so an incompatible combination cannot be automatically started. Review the result, `server-update.json` and backups before resuming; do not remove the marker blindly or downgrade a world already opened by newer Minecraft. The existing Minecraft recovery path requires its matching older NetherNet application.

New NetherNet protocol support still needs to be prepared, tested and published as an application release. The installer is the repeatable way to apply those releases; it does not bypass the compatibility gate for unknown future Minecraft versions. Within a supported protocol, the existing server auto-update preference continues to work normally.

Developer provenance for the current release: upstream gophertunnel v1.64.0 for the main helper, with world eligibility flags preserved; the isolated Online module uses the documented source combination in `third_party/gophertunnel-online/NETHERNET-PATCHES.md`. Both compile protocol 2259 / Minecraft 1.26.70. Authentication and parent authorization are retained. Validate both modules, the coordinated-update harness, Windows installer payload/smoke/corruption tests and Defender scan before publishing.
