package lan

import (
	nethernet "github.com/df-mc/go-nethernet"
	d "github.com/df-mc/go-nethernet/discovery"
	"sync/atomic"
	"testing"
)

func TestDisabledWorldHiddenAndRefusedWhileOthersRemain(t *testing.T) {
	conn := &capturePacketConn{writes: make(chan capturedWrite, 10)}
	s := New(conn, testAdvertisements(), nil)
	var disabled atomic.Bool
	disabled.Store(true)
	s.SetAvailability(func(id uint64) bool { return id != survivalID || !disabled.Load() })
	survival := &captureNotifier{ch: make(chan *nethernet.Signal, 1)}
	s.Signaling(survivalID).Notify(survival)
	request := d.Marshal(&d.RequestPacket{}, 123)
	if err := s.handleDatagram(request, stubAddr("peer")); err != nil {
		t.Fatal(err)
	}
	select {
	case got := <-conn.writes:
		_, id, err := d.Unmarshal(got.data)
		if err != nil || id != creativeID {
			t.Fatal("wrong enabled world advertisement")
		}
	default:
		t.Fatal("enabled world disappeared")
	}
	select {
	case <-conn.writes:
		t.Fatal("disabled world was advertised")
	default:
	}
	message := d.Marshal(&d.MessagePacket{RecipientID: survivalID, Data: "CONNECTREQUEST 42 sample-offer"}, 123)
	if err := s.handleDatagram(message, stubAddr("peer")); err == nil {
		t.Fatal("disabled world accepted signaling")
	}
	select {
	case <-survival.ch:
		t.Fatal("disabled offer reached listener")
	default:
	}
	disabled.Store(false)
	if err := s.handleDatagram(request, stubAddr("peer")); err != nil {
		t.Fatal(err)
	}
	if len(conn.writes) != 2 {
		t.Fatal("re-enabled world did not return")
	}
}
