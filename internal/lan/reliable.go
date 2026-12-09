package lan

import (
	"context"
	"crypto/aes"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"net"
	"sync"
	"time"
)

type reliableRoute struct{ peer, server uint64 }
type reliableKey struct {
	route reliableRoute
	token [16]byte
}
type reliableState struct {
	mu       sync.Mutex
	nonce    [8]byte
	sequence uint64
	peers    map[reliableRoute]time.Time
	pending  map[reliableKey]chan struct{}
}

func newReliableState() *reliableState {
	r := &reliableState{peers: map[reliableRoute]time.Time{}, pending: map[reliableKey]chan struct{}{}}
	_, _ = rand.Read(r.nonce[:])
	return r
}
func (r *reliableState) register(peer, server uint64) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	key := reliableRoute{peer, server}
	if _, exists := r.peers[key]; !exists && len(r.peers) >= 1024 {
		busy := map[reliableRoute]bool{}
		for pending := range r.pending {
			busy[pending.route] = true
		}
		var victim reliableRoute
		var oldest time.Time
		found := false
		for route, seen := range r.peers {
			if !busy[route] && (!found || seen.Before(oldest)) {
				victim = route
				oldest = seen
				found = true
			}
		}
		if !found {
			return errors.New("reliable discovery active peer limit")
		}
		delete(r.peers, victim)
	}
	r.peers[key] = time.Now()
	return nil
}
func (r *reliableState) known(peer, server uint64) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	route := reliableRoute{peer, server}
	if _, ok := r.peers[route]; ok {
		r.peers[route] = time.Now()
		return true
	}
	return false
}
func (r *reliableState) ack(peer uint64, a *discoveryAck) {
	r.mu.Lock()
	defer r.mu.Unlock()
	key := reliableKey{reliableRoute{peer, a.recipient}, a.token}
	if ch := r.pending[key]; ch != nil {
		delete(r.pending, key)
		close(ch)
	}
}
func encodeDiscoveryPlain(plain []byte) []byte {
	key := sha256.Sum256(binary.LittleEndian.AppendUint64(nil, 0xdeadbeef))
	mac := hmac.New(sha256.New, key[:])
	mac.Write(plain)
	out := mac.Sum(nil)
	pad := aes.BlockSize - len(plain)%aes.BlockSize
	for range pad {
		plain = append(plain, byte(pad))
	}
	block, _ := aes.NewCipher(key[:])
	cipher := make([]byte, len(plain))
	for i := 0; i < len(plain); i += 16 {
		block.Encrypt(cipher[i:i+16], plain[i:i+16])
	}
	return append(out, cipher...)
}

// A reliable discovery envelope contains one ordinary message, whose declared
// string length retains vanilla's 1140-byte cap while the complete SDP follows.
func reliableMessage(peer, server uint64, token [16]byte, data string) ([]byte, error) {
	if len(data) == 0 || len(data) > 65000 {
		return nil, errors.New("invalid reliable signal size")
	}
	plain := make([]byte, 76+len(data))
	binary.LittleEndian.PutUint16(plain, uint16(len(plain)))
	binary.LittleEndian.PutUint16(plain[2:], 3)
	binary.LittleEndian.PutUint64(plain[12:], 1)
	binary.LittleEndian.PutUint64(plain[4:], server)
	binary.LittleEndian.PutUint64(plain[20:], peer)
	copy(plain[28:44], token[:])
	binary.LittleEndian.PutUint16(plain[44:], uint16(32+min(len(data), 1140)))
	binary.LittleEndian.PutUint16(plain[46:], 2)
	binary.LittleEndian.PutUint64(plain[48:], server)
	binary.LittleEndian.PutUint64(plain[56:], 1)
	binary.LittleEndian.PutUint64(plain[64:], peer)
	binary.LittleEndian.PutUint32(plain[72:], uint32(min(len(data), 1140)))
	copy(plain[76:], data)
	return encodeDiscoveryPlain(plain), nil
}
func (r *reliableState) send(ctx, service context.Context, c net.PacketConn, addr net.Addr, peer, server uint64, data string) error {
	r.mu.Lock()
	if len(r.pending) >= 128 {
		r.mu.Unlock()
		return errors.New("reliable discovery pending limit")
	}
	r.sequence++
	var token [16]byte
	copy(token[:8], r.nonce[:])
	binary.LittleEndian.PutUint64(token[8:], r.sequence)
	key := reliableKey{reliableRoute{peer, server}, token}
	done := make(chan struct{})
	r.pending[key] = done
	r.mu.Unlock()
	defer func() { r.mu.Lock(); delete(r.pending, key); r.mu.Unlock() }()
	wire, err := reliableMessage(peer, server, token, data)
	if err != nil {
		return err
	}
	timeout := time.NewTimer(3 * time.Second)
	defer timeout.Stop()
	retry := time.NewTicker(200 * time.Millisecond)
	defer retry.Stop()
	for {
		if _, err = c.WriteTo(wire, addr); err != nil {
			return err
		}
		select {
		case <-done:
			return nil
		case <-ctx.Done():
			return context.Cause(ctx)
		case <-service.Done():
			return net.ErrClosed
		case <-timeout.C:
			return errors.New("reliable discovery acknowledgement timeout")
		case <-retry.C:
		}
	}
}

func reliableAck(peer, server uint64, token [16]byte) []byte {
	plain := make([]byte, 44)
	binary.LittleEndian.PutUint16(plain, 44)
	binary.LittleEndian.PutUint16(plain[2:], 4)
	binary.LittleEndian.PutUint64(plain[4:], server)
	binary.LittleEndian.PutUint64(plain[12:], 1)
	binary.LittleEndian.PutUint64(plain[20:], peer)
	copy(plain[28:], token[:])
	return encodeDiscoveryPlain(plain)
}
