package proxy

import (
	"context"
	"errors"
	"github.com/sandertv/gophertunnel/minecraft"
	"golang.org/x/oauth2"
	"nethernet-multi-server/internal/backend"
	"nethernet-multi-server/internal/config"
	"testing"
)

type remoteReuseProbe struct {
	legacy, configured int
	options            backend.DialOptions
	tokens             oauth2.TokenSource
}

var errReuseProbe = errors.New("backend fixture result")

func (p *remoteReuseProbe) Dial(_ context.Context, _ string, _ *minecraft.Conn, s oauth2.TokenSource) (*minecraft.Conn, error) {
	p.legacy++
	p.tokens = s
	return nil, errReuseProbe
}
func (p *remoteReuseProbe) DialWithOptions(_ context.Context, _ string, _ *minecraft.Conn, s oauth2.TokenSource, o backend.DialOptions) (*minecraft.Conn, error) {
	p.configured++
	p.tokens = s
	p.options = o
	return nil, errReuseProbe
}
func TestRemoteGatewayReuseRetainsAdmissionAndAuth(t *testing.T) {
	base := &remoteReuseProbe{}
	allowed := false
	wrapped := remoteGatewayDialer{base: base, allowed: func() bool { return allowed }}
	options := backend.DialOptions{ReuseFrontendPacks: true}
	tokens := oauth2.StaticTokenSource(&oauth2.Token{AccessToken: "fixture"})
	if _, err := wrapped.DialWithOptions(context.Background(), "target", nil, tokens, options); err == nil || base.configured != 0 {
		t.Fatal("denied connection reached optimized backend")
	}
	allowed = true
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := wrapped.DialWithOptions(ctx, "target", nil, tokens, options); err == nil || base.configured != 0 {
		t.Fatal("cancelled session reached backend")
	}
	if _, err := wrapped.DialWithOptions(context.Background(), "target", nil, tokens, options); !errors.Is(err, errReuseProbe) || base.configured != 1 || !base.options.ReuseFrontendPacks || base.tokens != tokens {
		t.Fatal("reuse option or auth source was lost", err)
	}
	if _, err := wrapped.Dial(context.Background(), "target", nil, tokens); !errors.Is(err, errReuseProbe) || base.legacy != 1 || base.configured != 1 {
		t.Fatal("default route changed", err)
	}
}
func TestRemoteGatewayTargetForwardsWorldPolicy(t *testing.T) {
	for _, enabled := range []bool{false, true} {
		target := remoteGatewayTarget(config.Server{ID: "survival", Name: "Survival", Backend: "192.0.2.1:19136", ReuseFrontendResourcePacks: enabled}, nil)
		if target.ServerID != "survival" || target.BackendURL != "http://192.0.2.1:19136" || target.ReuseFrontendResourcePacks != enabled {
			t.Fatal("remote route lost world policy", target)
		}
	}
}
