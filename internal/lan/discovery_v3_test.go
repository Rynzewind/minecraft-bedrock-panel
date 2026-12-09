package lan

import (
	"crypto/aes"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/binary"
	discovery "github.com/df-mc/go-nethernet/discovery"
	"testing"
)

func encodeType3Test(plain []byte) []byte {
	key := sha256.Sum256(binary.LittleEndian.AppendUint64(nil, 0xdeadbeef))
	mac := hmac.New(sha256.New, key[:])
	mac.Write(plain)
	out := mac.Sum(nil)
	block, _ := aes.NewCipher(key[:])
	padding := aes.BlockSize - len(plain)%aes.BlockSize
	for i := 0; i < padding; i++ {
		plain = append(plain, byte(padding))
	}
	cipher := make([]byte, len(plain))
	for i := 0; i < len(plain); i += aes.BlockSize {
		block.Encrypt(cipher[i:i+aes.BlockSize], plain[i:i+aes.BlockSize])
	}
	return append(out, cipher...)
}
func TestDiscoveryType3SingleSignal(t *testing.T) {
	signal := "CONNECTREQUEST 42 v=0\r\n"
	plain := make([]byte, 76+len(signal))
	binary.LittleEndian.PutUint16(plain, uint16(len(plain)))
	binary.LittleEndian.PutUint16(plain[2:], 3)
	binary.LittleEndian.PutUint64(plain[4:], 123)
	binary.LittleEndian.PutUint64(plain[20:], 456)
	binary.LittleEndian.PutUint32(plain[36:], 9)
	binary.LittleEndian.PutUint32(plain[56:], 1)
	binary.LittleEndian.PutUint32(plain[72:], uint32(len(signal)))
	copy(plain[76:], signal)
	wire := encodeType3Test(append([]byte(nil), plain...))
	p, sender, err := decodeDiscoveryPacket(wire)
	if err != nil {
		t.Fatal(err)
	}
	message, ok := p.(*acknowledgedMessage)
	if !ok || sender != 123 || message.RecipientID != 456 || message.Data != signal {
		t.Fatal("type-3 signal changed")
	}
	for _, change := range []string{"mac", "length", "signal", "envelope"} {
		t.Run(change, func(t *testing.T) {
			b := append([]byte(nil), plain...)
			switch change {
			case "length":
				binary.LittleEndian.PutUint32(b[72:], 0xffffffff)
			case "signal":
				copy(b[76:], "INVALID")
			case "envelope":
				binary.LittleEndian.PutUint16(b, 1)
			}
			encoded := encodeType3Test(b)
			if change == "mac" {
				encoded[0] ^= 1
			}
			if _, _, err := decodeDiscoveryPacket(encoded); err == nil {
				t.Fatal("invalid type-3 envelope accepted")
			}
		})
	}
	old := discovery.Marshal(&discovery.MessagePacket{RecipientID: 456, Data: signal}, 123)
	if _, _, err := decodeDiscoveryPacket(old); err != nil {
		t.Fatal("legacy signaling rejected", err)
	}
}
