package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"os"
	"os/signal"
	"path/filepath"
	"strconv"
	"strings"
	"sync/atomic"
	"syscall"
	"time"

	"github.com/sandertv/gophertunnel/minecraft/protocol"
	"nethernet-multi-server/internal/accounts"
	"nethernet-multi-server/internal/accountstore"
	"nethernet-multi-server/internal/addonupdates"
	"nethernet-multi-server/internal/adminapi"
	"nethernet-multi-server/internal/adminpipe"
	"nethernet-multi-server/internal/backend"
	"nethernet-multi-server/internal/config"
	"nethernet-multi-server/internal/contentpacks"
	identitystore "nethernet-multi-server/internal/identity"
	"nethernet-multi-server/internal/lan"
	"nethernet-multi-server/internal/migration"
	"nethernet-multi-server/internal/online"
	"nethernet-multi-server/internal/playerpermissions"
	"nethernet-multi-server/internal/playerthemes"
	proxyservice "nethernet-multi-server/internal/proxy"
	"nethernet-multi-server/internal/serversettings"
	"nethernet-multi-server/internal/serverupdate"
	adminservice "nethernet-multi-server/internal/service"
	"nethernet-multi-server/internal/sessionhistory"
	"nethernet-multi-server/internal/supervisor"
)

var listenPacket = listenIPv4Broadcast
var listenAdmin = adminpipe.ListenCurrentUser
var startListeners = proxyservice.StartListeners

func run(ctx context.Context, args []string, stdout, stderr io.Writer) int {
	ctx, cancelRun := context.WithCancel(ctx)
	defer cancelRun()
	if len(args) > 1 {
		fmt.Fprintln(stderr, "Usage: NetherNetMultiServer.exe [config.json]")
		return 2
	}
	configPath := "config.json"
	if len(args) == 1 {
		configPath = args[0]
	}
	cfg, err := config.Load(configPath)
	if err != nil {
		fmt.Fprintf(stderr, "Error: load configuration %q: %v\n", configPath, err)
		return 1
	}
	protector := accountstore.DPAPIProtector{Entropy: []byte("NetherNetMultiServer/account-store/v1")}
	accountStore := accountstore.New(config.AccountStorePath(configPath), protector)
	if err := accounts.MigrateLegacyToken(ctx, filepath.Dir(configPath), accountStore, accounts.LiveAuthenticator{}); err != nil {
		fmt.Fprintf(stderr, "Error: migrate existing Microsoft authentication: %v\n", err)
		return 1
	}
	accountManager, err := accounts.NewManager(accountStore)
	if err != nil {
		fmt.Fprintf(stderr, "Error: open encrypted account store: %v\n", err)
		return 1
	}
	serverIDs := make([]string, 0, len(cfg.Servers))
	for _, server := range cfg.Servers {
		serverIDs = append(serverIDs, server.EffectiveID())
	}
	themeStore, err := playerthemes.Open(filepath.Join(filepath.Dir(configPath), "player-themes", "settings.json"), serverIDs)
	if err != nil {
		fmt.Fprintf(stderr, "Error: open player theme settings: %v\n", err)
		return 1
	}
	for _, server := range cfg.Servers {
		if server.Process == nil {
			continue
		}
		if err = themeStore.Migrate(server.EffectiveID(), filepath.Join(server.Process.WorkingDirectory, "dark-mode-xuids.txt")); err != nil {
			fmt.Fprintf(stderr, "Error: migrate player themes: %v\n", err)
			return 1
		}
		// The tested prototype stored its supplied theme beside Test. Keep a shared
		// runtime copy so every world can offer it without a global world activation.
		if _, e := os.Stat(themeStore.PackPath()); errors.Is(e, os.ErrNotExist) {
			source := filepath.Join(server.Process.WorkingDirectory, "DarkModeTheme.mcpack")
			if b, e := os.ReadFile(source); e == nil {
				if e = os.MkdirAll(filepath.Dir(themeStore.PackPath()), 0700); e == nil {
					e = os.WriteFile(themeStore.PackPath(), b, 0600)
				}
				if e != nil {
					fmt.Fprintf(stderr, "Error: migrate theme pack: %v\n", e)
					return 1
				}
			}
		}
		// Existing mappings were recorded from authenticated sessions. Resolve the
		// migrated opt-ins' display names without accepting names from admin input.
		for _, p := range themeStore.List(server.EffectiveID()) {
			if p.Gamertag == "" {
				for _, known := range accountManager.Snapshot().Players {
					if known.ConsoleXUID == p.XUID && known.ConsoleGamertag != "" {
						if e := themeStore.Observe(server.EffectiveID(), p.XUID, known.ConsoleGamertag); e != nil {
							fmt.Fprintf(stderr, "Error: migrate player name: %v\n", e)
							return 1
						}
					}
				}
			}
		}
	}
	ctx = proxyservice.WithPlayerThemes(ctx, themeStore)
	packManager, err := contentpacks.NewManager(filepath.Join(filepath.Dir(configPath), "content-staging"), cfg.Servers)
	if err != nil {
		fmt.Fprintf(stderr, "Error: open content pack store: %v\n", err)
		return 1
	}
	settingsManager, err := serversettings.NewManager(filepath.Join(filepath.Dir(configPath), "server-settings"), cfg.Servers)
	if err != nil {
		fmt.Fprintf(stderr, "Error: open server settings store: %v\n", err)
		return 1
	}
	permissionsManager, err := playerpermissions.NewManager(filepath.Join(filepath.Dir(configPath), "player-permissions"), cfg.Servers)
	if err != nil {
		fmt.Fprintf(stderr, "Error: open player permissions store: %v\n", err)
		return 1
	}
	historyStore, err := sessionhistory.Open(filepath.Join(filepath.Dir(configPath), "session-logs", "sessions.jsonl"))
	if err != nil {
		fmt.Fprintf(stderr, "Error: open player session history: %v\n", err)
		return 1
	}
	var onlineRuntime atomic.Pointer[onlineRuntimeHost]
	serverManager := supervisor.New(cfg.Servers, supervisor.WindowsFactory{}, supervisor.Options{BeforeStop: func(id string) {
		if host := onlineRuntime.Load(); host != nil {
			host.backendStopping(id)
		}
	}, ApplyPending: func(_ context.Context, id string) error {
		if err := settingsManager.RecoverAchievements(id); err != nil {
			return err
		}
		if err := packManager.Apply(id); err != nil {
			return err
		}
		if settingsManager.Pending(id) {
			return settingsManager.ClearPending(id)
		}
		return nil
	}})
	packManager.SetRuntimeReader(func(id string) contentpacks.RuntimeState {
		status := serverManager.Status(id)
		return contentpacks.RuntimeState{Running: status.State == supervisor.Running, Started: status.Started}
	})
	go packManager.RunReconciliation(ctx)
	accountManager.SetServerDisabledChecker(func(key string) bool {
		for _, server := range cfg.Servers {
			if server.EffectiveID() == key {
				return serverManager.Status(server.EffectiveID()).Disabled
			}
		}
		return true
	})
	serverManager.DetectExternal(cfg.Servers)
	go func() {
		ticker := time.NewTicker(2 * time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				serverManager.DetectExternal(cfg.Servers)
			}
		}
	}()
	controller := adminservice.NewManagedController(accountStore, accountManager, accounts.LiveAuthenticator{}, serverManager, packManager)
	controller.SetServerConfigPath(configPath)
	controller.SetPlayerThemes(themeStore, func() error { _, err := proxyservice.LoadDarkModePack(themeStore); return err })
	controller.SetServerSettings(settingsManager)
	controller.SetPlayerPermissions(permissionsManager)
	controller.SetSessionHistory(historyStore)
	onlineManager, onlineError := online.New(filepath.Join(filepath.Dir(configPath), "online", "settings.json"), cfg.Servers)
	controller.SetOnline(onlineManager, onlineError)
	if onlineError != nil {
		fmt.Fprintln(stderr, "Online configuration unavailable; existing LAN operation remains independent.")
	}
	installationRoot, _ := filepath.Abs(filepath.Join(filepath.Dir(configPath), ".."))
	controller.SetAddonSources(addonupdates.New(filepath.Join(installationRoot, "MultiServer", "addon-update-sources.json")))
	controller.SetAddonUpdates(addonupdates.NewCredentials(filepath.Join(installationRoot, "MultiServer", "provider-credentials", "curseforge.json"), accountstore.DPAPIProtector{Entropy: []byte("NetherNet.CurseForge.v1")}), configPath, filepath.Join(installationRoot, "MultiServer", "addon-downloads"))
	controller.SetUpdates(serverupdate.New(installationRoot, configPath, serverManager))
	if e := controller.SetAutomaticUpdates(filepath.Join(installationRoot, "MultiServer", "automatic-updates.json")); e != nil {
		fmt.Fprintln(stderr, "Automatic updates disabled: saved settings could not be loaded.")
	}
	controller.SetMigration(migration.NewManager(installationRoot, serverManager, func() ([]byte, error) {
		s := accountManager.Snapshot()
		return migration.ExportAccounts(accountstore.Snapshot{Version: accountstore.CurrentVersion, Accounts: s.Accounts, Players: s.Players})
	}))
	controller.SetShutdown(func() {
		go func() {
			time.Sleep(250 * time.Millisecond)
			cancelRun()
		}()
	})
	adminListener, err := listenAdmin(adminpipe.DefaultName)
	if err != nil {
		fmt.Fprintf(stderr, "Error: start local administration channel: %v\n", err)
		return 1
	}
	defer adminListener.Close()
	go serveAdmin(ctx, adminListener, controller, slog.New(slog.NewTextHandler(stderr, nil)))
	if _, err := os.Stat(filepath.Join(installationRoot, "migration-activation-required")); err == nil {
		fmt.Fprintln(stdout, "Migration restored: administration is available; LAN advertising is disabled until setup activation.")
		<-ctx.Done()
		return 0
	}

	if _, e := os.Stat(filepath.Join(installationRoot, "installation-retired")); e == nil {
		fmt.Fprintln(stdout, "Installation retired. Advertising is disabled.")
		<-ctx.Done()
		return 0
	}
	if !waitForManagedNetwork(ctx, cfg, stdout, serverManager.Status) {
		return 0
	}
	go controller.RunAutomaticUpdates(ctx)
	go controller.RunAutomaticAchievementRestore(ctx)
	advertisements := make([]lan.Advertisement, 0, len(cfg.Servers))
	for i, server := range cfg.Servers {
		networkID, err := server.ParsedNetworkID()
		if err != nil {
			fmt.Fprintf(stderr, "Error: prepare servers[%d] Network ID: %v\n", i, err)
			return 1
		}
		server.Version = protocol.CurrentVersion
		server.Protocol = protocol.CurrentProtocol
		data, err := server.DiscoveryData()
		if err != nil {
			fmt.Fprintf(stderr, "Error: prepare servers[%d] advertisement: %v\n", i, err)
			return 1
		}
		advertisements = append(advertisements, lan.Advertisement{
			Name: server.Name, Backend: server.Backend, NetworkID: networkID, ServerData: *data,
		})
	}

	conn, err := listenPacket("udp4", cfg.InterfaceIP, cfg.Listen)
	if err != nil {
		fmt.Fprintf(stderr, "Error: listen on UDP %s: %v\n", cfg.Listen, err)
		if strings.Contains(strings.ToLower(err.Error()), "address already in use") {
			fmt.Fprintln(stderr, "UDP 7551 is already in use. Set enable-lan-visibility=false on the configured BDS instances and check whether another process owns the port.")
		}
		return 1
	}

	logger := proxyservice.ConnectionDiagnosticsLogger(slog.New(slog.NewTextHandler(stdout, &slog.HandlerOptions{Level: slog.LevelInfo})), filepath.Join(filepath.Dir(configPath), "online", "diagnostics", "connections.log"))
	service := lan.New(conn, advertisements, logger)
	worldIDs := map[uint64]string{}
	for _, server := range cfg.Servers {
		id, _ := strconv.ParseUint(server.NetworkID, 10, 64)
		worldIDs[id] = server.EffectiveID()
	}
	service.SetAvailability(func(id uint64) bool { key, ok := worldIDs[id]; return ok && !serverManager.Status(key).Disabled })
	targets, err := startListeners(ctx, service, cfg.Servers, identitystore.Store{Directory: config.IdentityDirectory(configPath)}, logger)
	if err != nil {
		_ = conn.Close()
		fmt.Fprintf(stderr, "Error: start NetherNet listeners: %v\n", err)
		return 1
	}
	defer proxyservice.CloseTargets(targets)
	if len(cfg.Servers) > 0 && cfg.Servers[0].Process != nil {
		go func() {
			ticker := time.NewTicker(5 * time.Second)
			defer ticker.Stop()
			for {
				select {
				case <-ctx.Done():
					return
				case <-ticker.C:
					if stopAdvertisingOnDrift(runtimeWorldConfig(cfg, serverManager.Status), func() { _ = conn.Close(); proxyservice.CloseTargets(targets) }) {
						logger.Error("Network bindings changed; advertising stopped. Administration remains available. Use Repair Network Configuration, then restart the helper.")
						return
					}
				}
			}
		}()
	}
	proxyservice.ServeTargets(ctx, targets, backend.NetherNetDialer{Log: logger}, accountManager, historyStore, logger)
	if onlineManager != nil && onlineError == nil {
		executable, executableError := os.Executable()
		if executableError == nil {
			host := startOnlineRuntime(ctx, cfg, accountManager, onlineManager, serverManager, historyStore, logger, filepath.Join(filepath.Dir(executable), "NetherNetOnline.exe"), config.IdentityDirectory(configPath))
			onlineRuntime.Store(host)
			controller.SetOnlineRuntime(host.status, host.changed, host.diagnostics, host.coordinator.ResetAuthentication)
			defer host.close()
		}
	}

	fmt.Fprintln(stdout, "NetherNet Multi-Server")
	fmt.Fprintln(stdout, "Stage 2 connection proxy")
	fmt.Fprintf(stdout, "Account pool: %d account(s)\n", len(accountManager.Snapshot().Accounts))
	fmt.Fprintln(stdout, "Admin: local Windows control panel ready")
	fmt.Fprintln(stdout)
	fmt.Fprintf(stdout, "Listening: UDP %s\n", conn.LocalAddr())
	fmt.Fprintf(stdout, "Interface: %s\n", cfg.InterfaceIP)
	fmt.Fprintln(stdout, "Socket: udp4 / IPv4 (SO_BROADCAST enabled, IP_RECEIVE_BROADCAST enabled)")
	fmt.Fprintln(stdout)
	fmt.Fprintln(stdout, "Servers:")
	for i, advertisement := range advertisements {
		fmt.Fprintf(stdout, "\n[%d] %s\n    %s\n    Network ID: %d\n", i+1, advertisement.Name, advertisement.Backend, advertisement.NetworkID)
	}
	fmt.Fprintln(stdout)
	fmt.Fprintln(stdout, "Waiting for LAN clients...")
	if err := service.Serve(ctx); err != nil {
		fmt.Fprintf(stderr, "Error: discovery service stopped: %v\n", err)
		return 1
	}
	return 0
}

func serveAdmin(ctx context.Context, listener net.Listener, controller adminapi.Controller, logger *slog.Logger) {
	go func() { <-ctx.Done(); _ = listener.Close() }()
	for {
		conn, err := listener.Accept()
		if err != nil {
			if ctx.Err() == nil {
				logger.Error("admin pipe accept failed", "error", err)
			}
			return
		}
		go func() {
			defer conn.Close()
			if err := adminapi.ServeConnection(ctx, conn, controller); err != nil && !errors.Is(err, io.EOF) && ctx.Err() == nil {
				logger.Warn("admin client disconnected", "error", err)
			}
		}()
	}
}

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	os.Exit(run(ctx, os.Args[1:], os.Stdout, os.Stderr))
}
