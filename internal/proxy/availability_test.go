package proxy

import (
	"github.com/sandertv/gophertunnel/minecraft/protocol/login"
	"nethernet-multi-server/internal/lan"
	"testing"
)

func TestDisabledWorldAdmissionRejectedBeforePackFetch(t *testing.T) {
	service := lan.New(nil, nil, nil)
	enabled := false
	service.SetAvailability(func(uint64) bool { return enabled })
	allow := lanWorldAdmission(service, 123)
	if _, ok := allow(nil, login.IdentityData{}, login.ClientData{}); ok {
		t.Fatal("disabled world admitted client")
	}
	enabled = true
	if _, ok := allow(nil, login.IdentityData{}, login.ClientData{}); !ok {
		t.Fatal("re-enabled world remained blocked")
	}
}

func TestWorldAdmissionKeyUsesStableID(t *testing.T) {
	a := Target{ServerID: "a", Name: "Shared"}
	b := Target{ServerID: "b", Name: "Shared"}
	if a.admissionKey() == b.admissionKey() {
		t.Fatal("world lease gates share display name")
	}
	if (Target{Name: "Legacy"}).admissionKey() != "Legacy" {
		t.Fatal("legacy name key lost")
	}
}
