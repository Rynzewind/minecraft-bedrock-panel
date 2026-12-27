package backend

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	"github.com/df-mc/go-nethernet/endpoint"
	"github.com/google/uuid"
	"github.com/sandertv/gophertunnel/minecraft"
	"github.com/sandertv/gophertunnel/minecraft/protocol/login"
	"github.com/sandertv/gophertunnel/minecraft/resource"
	"golang.org/x/oauth2"
)

type Dialer interface {
	Dial(context.Context, string, *minecraft.Conn, oauth2.TokenSource) (*minecraft.Conn, error)
}

type DialOptions struct {
	ReuseFrontendPacks bool
}

// DialWithOptions preserves the default path for every world that has not opted in.
func DialWithOptions(ctx context.Context, d Dialer, target string, inbound *minecraft.Conn, tokens oauth2.TokenSource, options DialOptions) (*minecraft.Conn, error) {
	if options.ReuseFrontendPacks {
		if configured, ok := d.(interface {
			DialWithOptions(context.Context, string, *minecraft.Conn, oauth2.TokenSource, DialOptions) (*minecraft.Conn, error)
		}); ok {
			return configured.DialWithOptions(ctx, target, inbound, tokens, options)
		}
	}
	return d.Dial(ctx, target, inbound, tokens)
}

// The console has already completed the frontend pack negotiation. Only those
// exact UUID/version pairs can be reused; additional backend content downloads normally.
func frontendPackDownloads(packs []*resource.Pack) func(uuid.UUID, string, int, int) bool {
	type identity struct {
		id      uuid.UUID
		version string
	}
	known := make(map[identity]bool, len(packs))
	for _, pack := range packs {
		if pack != nil {
			known[identity{pack.UUID(), pack.Version()}] = true
		}
	}
	return func(id uuid.UUID, version string, _, _ int) bool {
		return !known[identity{id, version}]
	}
}

type NetherNetDialer struct {
	Log *slog.Logger
}

func (d NetherNetDialer) minecraftDialer(clientData login.ClientData, tokenSource oauth2.TokenSource) minecraft.Dialer {
	return minecraft.Dialer{ClientData: clientData, TokenSource: tokenSource, ErrorLog: d.Log}
}

func (d NetherNetDialer) Dial(ctx context.Context, backendURL string, inbound *minecraft.Conn, tokenSource oauth2.TokenSource) (*minecraft.Conn, error) {
	return d.DialWithOptions(ctx, backendURL, inbound, tokenSource, DialOptions{})
}

func (d NetherNetDialer) DialWithOptions(ctx context.Context, backendURL string, inbound *minecraft.Conn, tokenSource oauth2.TokenSource, options DialOptions) (*minecraft.Conn, error) {
	if inbound == nil {
		return nil, errors.New("backend dial: nil inbound Minecraft connection")
	}
	client := endpoint.NewClient()
	settings := d.minecraftDialer(inbound.ClientData(), tokenSource)
	if options.ReuseFrontendPacks {
		policy := frontendPackDownloads(inbound.ResourcePacks())
		settings.DownloadResourcePack = func(id uuid.UUID, version string, current, total int) bool {
			download := policy(id, version, current, total)
			if d.Log != nil {
				if download {
					d.Log.Info("backend resource pack download required")
				} else {
					d.Log.Info("backend resource pack reused from frontend")
				}
			}
			return download
		}
	}
	conn, err := settings.DialContextNetwork(ctx, minecraft.NetherNet{Signaling: client, Log: d.Log}, backendURL)
	if err != nil {
		return nil, fmt.Errorf("dial backend %s: %w", backendURL, err)
	}
	return conn, nil
}

var _ Dialer = NetherNetDialer{}
