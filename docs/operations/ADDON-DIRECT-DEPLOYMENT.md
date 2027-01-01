# Direct addon deployment with live reconciliation

Direct development/manual deployments remain supported. The manager inventory is derived from live manifests and world selections, not from its archive library. Folder names do not identify a pack: use header UUID, type and each component's own version.

1. Read each selected world's current status. Wait for no players and no conflicting pending operation. Use `server.set_enabled` with `enabled:false` to reserve empty admission; wait for fully stopped state. Remember the original availability choice.
2. For direct file publication, exclusively create `.nethernet-addon-deploy.lock` in that server's working directory. Record ownership. If it exists, wait and investigate; never remove another thread's lock. The manager acquires this lock internally for `packs.apply`, so do not hold your external lock while calling that operation.
3. Read both active-world activation JSON documents and discover manifests by UUID. Back up and hash-verify only the intended pack directories/configurations. Keep unrelated rows, unknown fields, differing component versions, dependencies and existing relative order. Never rebuild the stack from cached manager state.
4. Bump relevant manifest versions for content changes, especially resource assets that clients cache by UUID/version. Preserve local customisations. Check that inputs did not change during backup/preparation, then atomically replace intended files only. Abort on conflicts. A rollback must preserve another writer's newer edit.
5. Verify resulting manifests, dependencies and activation versions. Release only your own lock. Call `packs.rescan`; inspect returned items/issues. `packs.list` and the panel share these reconciled rows; normal automatic detection is bounded to five seconds. Start/reopen the world only once pending changes/conflicts are resolved.
6. Read the new relevant startup log. BP Pack Stack entries prove loaded UUID/version; a resource configuration alone proves enabled/installed, not necessarily a logged RP load. Keep PS5/Vibrant Visuals verification separate from native startup evidence.

Do not edit `content-staging/state.json` manually. Import an approved archive when enabling an addon on a world where its files are absent; discovery must not silently promote an unapproved build from Test. Preserve external files on disable. The per-player Dark Mode theme is separate from world gameplay activations and remains controlled by player preferences.

Diagnostics: `NetherNetPackReconcile.exe -config <config.json> -status <fresh-servers.list.json> -out <report.json>` produces a read-only audit. Its optional mutation mode is restricted to Test and a separate private store; ordinary production changes use the manager API.

Uncooperative filesystem writers can still race a multi-file transaction after its last check. Use the shared lock plus atomic publication to prevent that final race; the optimistic fingerprints are an additional safeguard, not permission to bypass coordination.
