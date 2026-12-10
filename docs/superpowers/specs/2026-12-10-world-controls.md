# Configured worlds and persistent disable

All world choices come from the configured server list. This covers content-pack assignments and columns, add-on sources/update staging, account/player access choices, connection settings and log filters. Test stays LAN-only unless the user explicitly configures Friends access. Survival's achievement tracking and mandatory cleanup remain Survival-specific.

Each world has a persistent Enabled control on Servers. Disabling an occupied world is refused until players leave. Disabling stops only that world, hides its LAN advertisement, rejects new admission, and excludes it from Start All, restart recovery, automatic updates and automatic backups. It retains the world folder, add-ons, selections, identity and configuration, and creates no backup. Re-enabling starts the same world and restores its normal participation. Disabled worlds remain visible for manual add-on management and other deliberate maintenance.

The user's choice is to omit disabled worlds from automatic backups. Automatic archives must explicitly record their omissions and remain self-consistent/restorable: excluded world data must not be silently recreated or referenced as included data. Manual full backups continue to include disabled worlds when explicitly requested.

Availability defaults enabled for existing installations and persists across panel/helper/PC restarts. No account secrets or live configuration enter GitHub. Existing protection and per-player authentication remain active. Disabling Test must not break Creative/Survival startup, Friends advertising or snapshot capture. The finished release will be tested, reviewed, installed while empty, Defender-scanned, published to the existing Drive folder, and recorded in the handover/GitHub.
