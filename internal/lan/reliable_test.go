package lan

import (
	"bytes"
	"context"
	"encoding/binary"
	n "github.com/df-mc/go-nethernet"
	d "github.com/df-mc/go-nethernet/discovery"
	"strings"
	"testing"
	"time"
)

func TestReliablePeerReceivesAcknowledgedReply(t *testing.T) {
	signal := "CONNECTREQUEST 42 v=0\r\n"
	plain := make([]byte, 76+len(signal))
	binary.LittleEndian.PutUint16(plain, uint16(len(plain)))
	binary.LittleEndian.PutUint16(plain[2:], 3)
	binary.LittleEndian.PutUint64(plain[4:], 123)
	binary.LittleEndian.PutUint64(plain[20:], creativeID)
	binary.LittleEndian.PutUint32(plain[56:], 1)
	binary.LittleEndian.PutUint32(plain[72:], uint32(len(signal)))
	copy(plain[76:], signal)
	conn := &capturePacketConn{writes: make(chan capturedWrite, 16)}
	s := New(conn, testAdvertisements(), nil)
	endpoint := s.Signaling(creativeID)
	if err := s.handleDatagram(encodeType3Test(plain), stubAddr("192.168.1.125:7551")); err != nil {
		t.Fatal(err)
	}
	<-conn.writes
	done := make(chan error, 1)
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	go func() {
		done <- endpoint.Signal(ctx, &n.Signal{Type: n.SignalTypeAnswer, ConnectionID: 42, Data: "v=0\r\n", NetworkID: "123"})
	}()
	wire := <-conn.writes
	pk, _, err := decodeDiscoveryPacket(wire.data)
	if err != nil {
		t.Fatal(err)
	}
	reply, ok := pk.(*acknowledgedMessage)
	if !ok {
		t.Fatal("new peer received a legacy unacknowledged reply")
	}
	ack := d.Marshal(&discoveryAck{recipient: creativeID, token: reply.token}, 123)
	if err := s.handleDatagram(ack, stubAddr("192.168.1.125:7551")); err != nil {
		t.Fatal(err)
	}
	if err := <-done; err != nil {
		t.Fatal(err)
	}
}
func TestReliableLongSignalRetainsFullData(t *testing.T) {
	data := "CONNECTRESPONSE 42 " + strings.Repeat("a", 2000)
	wire, err := reliableMessage(123, creativeID, [16]byte{1}, data)
	if err != nil {
		t.Fatal(err)
	}
	pk, sender, err := decodeDiscoveryPacket(wire)
	if err != nil {
		t.Fatal(err)
	}
	m, ok := pk.(*acknowledgedMessage)
	if !ok || sender != creativeID || m.RecipientID != 123 || m.Data != data {
		t.Fatal("long signal was truncated")
	}
}
func TestReliableReplyRetriesAndRejectsWrongPeerAck(t *testing.T) {
	r := newReliableState()
	conn := &capturePacketConn{writes: make(chan capturedWrite, 10)}
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	done := make(chan error, 1)
	go func() {
		done <- r.send(ctx, context.Background(), conn, stubAddr("peer"), 123, creativeID, "CONNECTRESPONSE 42 v=0\r\n")
	}()
	first := <-conn.writes
	pk, _, err := decodeDiscoveryPacket(first.data)
	if err != nil {
		t.Fatal(err)
	}
	m := pk.(*acknowledgedMessage)
	r.ack(999, &discoveryAck{recipient: creativeID, token: m.token})
	select {
	case <-done:
		t.Fatal("wrong peer acknowledged reply")
	case retry := <-conn.writes:
		if !bytes.Equal(first.data, retry.data) {
			t.Fatal("retry changed message identity")
		}
	case <-time.After(700 * time.Millisecond):
		t.Fatal("reply did not retry")
	}
	r.ack(123, &discoveryAck{recipient: creativeID, token: m.token})
	if err := <-done; err != nil {
		t.Fatal(err)
	}
}
func TestReliablePeerLimitEvictsInactiveRoutes(t *testing.T) {
	r := newReliableState()
	for i := uint64(1); i <= 1024; i++ {
		if err := r.register(i, creativeID); err != nil {
			t.Fatal(err)
		}
	}
	protected := reliableRoute{1, creativeID}
	r.pending[reliableKey{route: protected}] = make(chan struct{})
	if err := r.register(1025, creativeID); err != nil {
		t.Fatalf("inactive routes exhausted lifetime peer list: %v", err)
	}
	if !r.known(1, creativeID) {
		t.Fatal("route with pending send evicted")
	}
	if !r.known(1025, creativeID) || len(r.peers) > 1024 {
		t.Fatal("new peer unavailable or peer limit exceeded")
	}
}
