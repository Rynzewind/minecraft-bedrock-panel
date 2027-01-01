// nethernet-pack-reconcile provides a read-only inventory audit independently
// of the running helper. Mutation is restricted to the explicitly selected Test
// diagnostic and a private store; production deployments use the manager API.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"nethernet-multi-server/internal/config"
	"nethernet-multi-server/internal/contentpacks"
	"os"
	"path/filepath"
	"strings"
	"time"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
func run() error {
	cfgPath := flag.String("config", "", "managed config.json")
	store := flag.String("store", "", "inventory store root (read-only unless explicit Test diagnostic)")
	statusPath := flag.String("status", "", "fresh servers.list JSON for qualified startup evidence")
	output := flag.String("out", "", "report destination, otherwise stdout")
	bundle := flag.String("bundle", "", "diagnostic fixture archive")
	target := flag.String("apply-server", "", "only test is permitted by this diagnostic tool")
	disable := flag.String("disable", "", "diagnostic fixture UUIDs to disable")
	flag.Parse()
	if *cfgPath == "" {
		return fmt.Errorf("config is required")
	}
	cfg, err := config.Load(*cfgPath)
	if err != nil {
		return err
	}
	actualStore := filepath.Join(filepath.Dir(*cfgPath), "content-staging")
	if *store == "" {
		*store = actualStore
	}
	if *target != "" {
		a, _ := filepath.Abs(actualStore)
		b, _ := filepath.Abs(*store)
		if *target != "test" || strings.EqualFold(a, b) {
			return fmt.Errorf("diagnostic writes require Test and a separate private store")
		}
	}
	m, err := contentpacks.NewManager(*store, cfg.Servers)
	if err != nil {
		return err
	}
	statuses := map[string]contentpacks.RuntimeState{}
	if *statusPath != "" {
		b, e := os.ReadFile(*statusPath)
		if e != nil {
			return e
		}
		var rows []struct {
			ID, State string
			Started   time.Time
		}
		if e = json.Unmarshal(b, &rows); e != nil {
			return e
		}
		for _, s := range rows {
			statuses[s.ID] = contentpacks.RuntimeState{Running: s.State == "running" || s.State == "externally running", Started: s.Started}
		}
		m.SetRuntimeReader(func(id string) contentpacks.RuntimeState { return statuses[id] })
	}
	if *target != "" {
		status, ok := statuses[*target]
		if !ok || status.Running {
			return fmt.Errorf("fresh stopped Test status is required")
		}
		if *bundle != "" {
			packs, e := m.ImportArchive(*bundle)
			if e != nil {
				return e
			}
			var ids []string
			for _, p := range packs {
				ids = append(ids, p.UUID)
			}
			if e = m.StageMany(*target, ids, true); e != nil {
				return e
			}
		}
		if *disable != "" {
			if e := m.StageMany(*target, strings.Split(*disable, ","), false); e != nil {
				return e
			}
		}
		if err = m.Apply(*target); err != nil {
			return err
		}
	} else if *bundle != "" || *disable != "" {
		return fmt.Errorf("fixture options need explicit apply-server=test")
	}
	b, err := json.MarshalIndent(m.Reconcile(), "", "  ")
	if err != nil {
		return err
	}
	if *output == "" {
		_, err = os.Stdout.Write(b)
		return err
	}
	return os.WriteFile(*output, b, 0600)
}
