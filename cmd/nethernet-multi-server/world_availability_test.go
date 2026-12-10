package main

import (
	"nethernet-multi-server/internal/config"
	"nethernet-multi-server/internal/onlineruntime"
	"nethernet-multi-server/internal/supervisor"
	"testing"
)

func TestRuntimeWorldConfigCopiesDisabledState(t *testing.T) {
	cfg := config.Config{Servers: []config.Server{{ID: "survival"}, {ID: "test"}}}
	current := runtimeWorldConfig(cfg, func(id string) supervisor.Status { return supervisor.Status{Disabled: id == "test"} })
	if !current.Servers[1].Disabled || current.Servers[0].Disabled || cfg.Servers[1].Disabled {
		t.Fatal("runtime state must be current and isolated", current)
	}
}
func TestNetworkIgnoresDisabledBackend(t *testing.T) {
	cfg := config.Config{InterfaceIP: "127.0.0.1", Servers: []config.Server{{ID: "test", Disabled: true, Backend: "203.0.113.250:19138", Process: &config.Process{WorkingDirectory: t.TempDir()}}}}
	if err := configuredNetworkAvailable(cfg); err != nil {
		t.Fatal(err)
	}
}

func TestDisabledBackendDoesNotEnterProtectionPlan(t *testing.T) {
	cfg := config.Config{Servers: []config.Server{
		{ID: "survival", Backend: "127.0.0.1:19136", Process: &config.Process{Executable: "C:\\Survival\\bedrock_server.exe"}},
		{ID: "test", Disabled: true, Backend: "203.0.113.250:19138", Process: &config.Process{Executable: "C:\\Test\\bedrock_server.exe"}},
	}}
	plan, err := onlineProtectionPlan(cfg, []string{"127.0.0.1"})
	if err != nil {
		t.Fatal(err)
	}
	if len(plan.Backends) != 1 || plan.Backends[0].ServerID != "survival" {
		t.Fatal("disabled backend affects active protection", plan)
	}
}
func TestBackendStopKeepsOtherWorldLifecycle(t *testing.T) {
	h := &onlineRuntimeHost{lifecycles: map[string]uint64{"test": 2, "survival": 0}, coordinator: onlineruntime.New(onlineruntime.Factories{}, onlineruntime.Options{})}
	h.backendStopping("test")
	if h.worldLifecycle("survival") != 0 || h.worldLifecycle("test") != 3 {
		t.Fatal("world lifecycles shared")
	}
}
