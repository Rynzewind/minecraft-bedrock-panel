package backend

import (
	"context"
	"encoding/json"
	"github.com/google/uuid"
	"github.com/sandertv/gophertunnel/minecraft"
	"github.com/sandertv/gophertunnel/minecraft/resource"
	"golang.org/x/oauth2"
	"os"
	"path/filepath"
	"testing"
)

func TestFrontendPackReuseOnlyCoversIdenticalKnownIdentities(t *testing.T) {
	root := t.TempDir()
	id := uuid.MustParse("4b8f1c3e-9d52-4a70-b7e0-6c1f8a3d5b92")
	data, _ := json.Marshal(map[string]any{"format_version": 2, "header": map[string]any{"name": "fixture", "description": "test", "uuid": id.String(), "version": []int{1, 0, 2}, "min_engine_version": []int{1, 26, 0}}, "modules": []any{map[string]any{"type": "resources", "uuid": "1a7c9e5f-3b24-4d80-90f2-7e5c1b8a4d60", "version": []int{1, 0, 2}}}})
	if err := os.WriteFile(filepath.Join(root, "manifest.json"), data, 0600); err != nil {
		t.Fatal(err)
	}
	pack, err := resource.ReadPath(root)
	if err != nil {
		t.Fatal(err)
	}
	policy := frontendPackDownloads([]*resource.Pack{pack})
	if policy(id, "1.0.2", 0, 1) {
		t.Fatal("known frontend pack downloaded again")
	}
	if !policy(id, "1.0.3", 0, 1) || !policy(uuid.New(), "1.0.2", 0, 1) {
		t.Fatal("unknown backend content was omitted")
	}
	if !frontendPackDownloads(nil)(id, "1.0.2", 0, 1) {
		t.Fatal("empty frontend must keep normal downloads")
	}
}

type optionProbe struct {
	legacy, options int
	received        DialOptions
	source          oauth2.TokenSource
}

func (p *optionProbe) Dial(_ context.Context, _ string, _ *minecraft.Conn, s oauth2.TokenSource) (*minecraft.Conn, error) {
	p.legacy++
	p.source = s
	return nil, nil
}
func (p *optionProbe) DialWithOptions(_ context.Context, _ string, _ *minecraft.Conn, s oauth2.TokenSource, o DialOptions) (*minecraft.Conn, error) {
	p.options++
	p.received = o
	p.source = s
	return nil, nil
}
func TestBackendReuseIsOptInAndRetainsAuthentication(t *testing.T) {
	source := oauth2.StaticTokenSource(&oauth2.Token{AccessToken: "fixture"})
	p := &optionProbe{}
	_, _ = DialWithOptions(context.Background(), p, "backend", nil, source, DialOptions{})
	if p.legacy != 1 || p.options != 0 || p.source != source {
		t.Fatal("default login changed")
	}
	_, _ = DialWithOptions(context.Background(), p, "backend", nil, source, DialOptions{ReuseFrontendPacks: true})
	if p.legacy != 1 || p.options != 1 || !p.received.ReuseFrontendPacks || p.source != source {
		t.Fatal("opt-in routing/authentication changed")
	}
}
