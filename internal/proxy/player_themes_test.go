package proxy

import (
	"context"
	"fmt"
	"github.com/sandertv/gophertunnel/minecraft"
	"github.com/sandertv/gophertunnel/minecraft/protocol/login"
	"github.com/sandertv/gophertunnel/minecraft/resource"
	"log/slog"
	"nethernet-multi-server/internal/config"
	"nethernet-multi-server/internal/playerthemes"
	"os"
	"path/filepath"
	"sync"
	"testing"
)

func TestLANAndFriendsPackConfigurationKeepAuthenticationAndEnforcement(t *testing.T) {
	root := t.TempDir()
	world := filepath.Join(root, "world")
	os.MkdirAll(world, 0700)
	id := "57a9575a-5791-4b3c-afd7-2e97a0168bb2"
	required := themeFixture(t, filepath.Join(root, "resource_packs", id), id)
	os.WriteFile(filepath.Join(world, "world_resource_packs.json"), []byte(fmt.Sprintf(`[{"pack_id":%q,"version":[1,0,0]}]`, id)), 0600)
	os.WriteFile(filepath.Join(root, "server.properties"), []byte("texturepack-required=true\n"), 0600)
	s, _ := playerthemes.Open(filepath.Join(root, "preferences", "settings.json"), []string{"test"})
	themeFixture(t, s.PackPath(), darkModePackID.String())
	s.Observe("test", "101", "DarkPlayer")
	s.Set("test", "101", true)
	ctx := WithPlayerThemes(context.Background(), s)
	server := config.Server{ID: "test", Process: &config.Process{WorkingDirectory: root, WorldDirectory: world}}
	for route, cfg := range map[string]minecraft.ListenConfig{"LAN": {}, "Friends": remoteGatewayListenConfig(slog.Default(), func(string) bool { return true })} {
		configurePlayerPacks(ctx, &cfg, server, slog.Default())
		if cfg.AuthenticationDisabled || !cfg.TexturePacksRequired {
			t.Fatal(route, "weakened authentication or enforcement")
		}
		for _, p := range []struct {
			id    string
			count int
		}{{"101", 2}, {"102", 1}} {
			got := cfg.FetchResourcePacks(login.IdentityData{XUID: p.id, DisplayName: "Player" + p.id}, login.ClientData{}, nil)
			if len(got) != p.count || got[0].UUID() != required.UUID() {
				t.Fatal(route, "lost required gameplay or incorrect theme")
			}
		}
	}
}

func themeFixture(t *testing.T, dir, id string) *resource.Pack {
	t.Helper()
	os.MkdirAll(dir, 0700)
	manifest := fmt.Sprintf(`{"format_version":2,"header":{"name":"Test","description":"Test","uuid":%q,"version":[1,0,0],"min_engine_version":[1,21,0]},"modules":[{"type":"resources","uuid":"514d7a76-2e26-46b7-af2e-44d14cc6c92b","version":[1,0,0]}],"capabilities":["pbr"]}`, id)
	if err := os.WriteFile(filepath.Join(dir, "manifest.json"), []byte(manifest), 0600); err != nil {
		t.Fatal(err)
	}
	return resource.MustReadPath(dir)
}
func TestPerPlayerThemeConcurrentOffersReverseAndRestart(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "settings.json")
	store, err := playerthemes.Open(path, []string{"test", "survival"})
	if err != nil {
		t.Fatal(err)
	}
	themeFixture(t, store.PackPath(), darkModePackID.String())
	a := themeFixture(t, filepath.Join(root, "a"), "57a9575a-5791-4b3c-afd7-2e97a0168bb2")
	b := themeFixture(t, filepath.Join(root, "b"), "a7a9575a-5791-4b3c-afd7-2e97a0168bb2")
	// Spare capacity catches append-to-shared-backing-array mistakes.
	packs := make([]*resource.Pack, 2, 8)
	packs[0] = a
	packs[1] = b
	for _, id := range []string{"101", "102"} {
		store.Observe("test", id, "Player"+id)
	}
	store.Set("test", "101", true)
	for phase := 0; phase < 2; phase++ {
		ctx := WithPlayerThemes(context.Background(), store)
		var wg sync.WaitGroup
		for _, id := range []string{"101", "102"} {
			wg.Add(1)
			go func(id string) {
				defer wg.Done()
				for i := 0; i < 20; i++ {
					got := selectPlayerTheme(ctx, config.Server{ID: "test"}, login.IdentityData{XUID: id, DisplayName: "Player" + id}, packs, nil)
					dark := (id == "101") == (phase == 0)
					want := 2
					if dark {
						want = 3
					}
					if len(got) != want || got[0] != a || got[1] != b || (dark && got[2].UUID() != darkModePackID) {
						t.Errorf("wrong per-player pack list in phase %d", phase)
						return
					}
					got[0] = nil // must not mutate another player's or cache's slice.
				}
			}(id)
		}
		wg.Wait()
		if packs[0] != a || packs[1] != b {
			t.Fatal("shared world list mutated")
		}
		store.Set("test", "101", false)
		store.Set("test", "102", true)
		store, err = playerthemes.Open(path, []string{"test", "survival"})
		if err != nil {
			t.Fatal(err)
		}
	}
	ctx := WithPlayerThemes(context.Background(), store)
	for _, id := range []login.IdentityData{{XUID: "", DisplayName: "Anonymous"}, {XUID: "invalid", DisplayName: "Invalid"}, {XUID: "102", DisplayName: "Player102"}} {
		got := selectPlayerTheme(ctx, config.Server{ID: "survival"}, id, packs, nil)
		if len(got) != 2 {
			t.Fatal("identity/world isolation failed")
		}
	}
	// Light removes a globally activated theme but keeps all gameplay in order.
	dark := resource.MustReadPath(store.PackPath())
	got := selectPlayerTheme(ctx, config.Server{ID: "test"}, login.IdentityData{XUID: "101", DisplayName: "Renamed"}, []*resource.Pack{a, dark, b}, nil)
	if len(got) != 2 || got[0] != a || got[1] != b {
		t.Fatal("Light did not restore stock UI")
	}
}
