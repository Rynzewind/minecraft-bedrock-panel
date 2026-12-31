package proxy

import (
	"context"
	"fmt"
	"github.com/google/uuid"
	"github.com/sandertv/gophertunnel/minecraft"
	"github.com/sandertv/gophertunnel/minecraft/protocol/login"
	"github.com/sandertv/gophertunnel/minecraft/resource"
	"log/slog"
	"nethernet-multi-server/internal/config"
	"nethernet-multi-server/internal/playerthemes"
	"sync"
)

var darkModePackID = uuid.MustParse("c273e4b7-3dd8-4926-9fc3-8ef42b4a193f")

type playerThemesKey struct{}
type playerThemePolicy struct {
	store *playerthemes.Store
	once  sync.Once
	pack  *resource.Pack
	err   error
}

// WithPlayerThemes supplies the same policy to LAN listeners and Friends
// gateways, including gateways recreated after reauthentication. It changes no
// live connections: the authenticated login callback snapshots the next offer.
func WithPlayerThemes(ctx context.Context, store *playerthemes.Store) context.Context {
	return context.WithValue(ctx, playerThemesKey{}, &playerThemePolicy{store: store})
}
func LoadDarkModePack(store *playerthemes.Store) (*resource.Pack, error) {
	p, err := resource.ReadPath(store.PackPath())
	if err != nil {
		return nil, err
	}
	if p.UUID() != darkModePackID {
		return nil, fmt.Errorf("Dark Mode pack UUID does not match")
	}
	return p, nil
}

// Called only by authentication-enabled Minecraft listeners, after Xbox login
// verification. Never call this with identity fields from an admin request.
func selectPlayerTheme(ctx context.Context, server config.Server, id login.IdentityData, packs []*resource.Pack, log *slog.Logger) []*resource.Pack {
	policy, _ := ctx.Value(playerThemesKey{}).(*playerThemePolicy)
	if policy == nil || policy.store == nil {
		return packs
	}
	if log == nil {
		log = slog.Default()
	}
	if id.XUID != "" && id.DisplayName != "" {
		if err := policy.store.Observe(server.EffectiveID(), id.XUID, id.DisplayName); err != nil {
			log.Error("save authenticated player theme identity", "server", server.EffectiveID(), "error", err)
		}
	}
	// Never mutate the world cache or another connection's backing array. Strip
	// only the theme, retaining every gameplay pack in its existing relative order.
	out := make([]*resource.Pack, 0, len(packs)+1)
	for _, p := range packs {
		if p.UUID() != darkModePackID {
			out = append(out, p)
		}
	}
	if !policy.store.Dark(server.EffectiveID(), id.XUID) {
		return out
	}
	policy.once.Do(func() { policy.pack, policy.err = LoadDarkModePack(policy.store) })
	if policy.err != nil {
		log.Error("Dark Mode unavailable; required gameplay packs preserved", "error", policy.err)
		return out
	}
	return append(out, policy.pack)
}

// Both LAN and Friends call this constructor. Authentication and their existing
// admission gates remain enabled; pack enforcement is read without modification.
func configurePlayerPacks(ctx context.Context, cfg *minecraft.ListenConfig, server config.Server, log *slog.Logger) {
	cfg.TexturePacksRequired = texturePacksRequired(server)
	cfg.ResourcePackDelivery = resourcePackDelivery(server)
	cfg.FetchResourcePacks = func(id login.IdentityData, _ login.ClientData, current []*resource.Pack) []*resource.Pack {
		packs, err := activeResourcePacks(server)
		if err != nil {
			log.Error("load required resource packs", "server", server.EffectiveID(), "error", err)
			packs = current
		}
		packs = selectPlayerTheme(ctx, server, id, packs, log)
		log.Info("resource packs prepared for console", "server", server.EffectiveID(), "count", len(packs))
		return packs
	}
}
