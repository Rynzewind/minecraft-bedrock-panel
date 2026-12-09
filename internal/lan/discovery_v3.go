package lan

import (
	"crypto/aes"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"io"

	"github.com/df-mc/go-nethernet"
	discovery "github.com/df-mc/go-nethernet/discovery"
)

// Minecraft 26.70 reliable discovery wraps a complete legacy message in a
// type-3 envelope and acknowledges its sender nonce/sequence using type 4.
// Discovery integrity is not player authentication; Minecraft login remains required.
func decodeDiscoveryPacket(data []byte) (discovery.Packet, uint64, error) {
	packet, sender, err := discovery.Unmarshal(data)
	if err == nil {
		return packet, sender, nil
	}
	if len(data) < 48 || len(data) > 65535 || (len(data)-32)%aes.BlockSize != 0 {
		return nil, 0, err
	}
	key := sha256.Sum256(binary.LittleEndian.AppendUint64(nil, 0xdeadbeef))
	block, _ := aes.NewCipher(key[:])
	plain := make([]byte, len(data)-32)
	for i := 0; i < len(plain); i += aes.BlockSize {
		block.Decrypt(plain[i:i+aes.BlockSize], data[32+i:32+i+aes.BlockSize])
	}
	padding := int(plain[len(plain)-1])
	if padding < 1 || padding > aes.BlockSize || padding > len(plain) {
		return nil, 0, err
	}
	for _, b := range plain[len(plain)-padding:] {
		if int(b) != padding {
			return nil, 0, err
		}
	}
	plain = plain[:len(plain)-padding]
	mac := hmac.New(sha256.New, key[:])
	mac.Write(plain)
	if !hmac.Equal(data[:32], mac.Sum(nil)) || len(plain) < 20 {
		return nil, 0, err
	}
	if int(binary.LittleEndian.Uint16(plain[:2])) != len(plain) {
		return nil, 0, errors.New("invalid type-3 envelope length")
	}
	kind := binary.LittleEndian.Uint16(plain[2:4])
	if kind == 4 && len(plain) == 44 {
		ack := &discoveryAck{recipient: binary.LittleEndian.Uint64(plain[20:28])}
		copy(ack.token[:], plain[28:44])
		return ack, binary.LittleEndian.Uint64(plain[4:12]), nil
	}
	if kind != 3 || len(plain) < 76 {
		return nil, 0, errors.New("unsupported discovery envelope")
	}
	if binary.LittleEndian.Uint32(plain[56:60]) != 1 || binary.LittleEndian.Uint32(plain[60:64]) != 0 {
		return nil, 0, errors.New("unsupported inner discovery header")
	}
	size := binary.LittleEndian.Uint32(plain[72:76])
	if size == 0 || size > 65535 || uint64(size) != uint64(min(len(plain)-76, 1140)) {
		return nil, 0, errors.New("invalid type-3 signal length")
	}
	signal := new(nethernet.Signal)
	if signal.UnmarshalText(plain[76:]) != nil {
		return nil, 0, errors.New("invalid type-3 signal")
	}
	message := &acknowledgedMessage{MessagePacket: &discovery.MessagePacket{RecipientID: binary.LittleEndian.Uint64(plain[20:28]), Data: string(plain[76:])}}
	copy(message.token[:], plain[28:44])
	return message, binary.LittleEndian.Uint64(plain[4:12]), nil
}

type acknowledgedMessage struct {
	*discovery.MessagePacket
	token [16]byte
}
type discoveryAck struct {
	recipient uint64
	token     [16]byte
}

func (*discoveryAck) ID() uint16 { return 4 }
func (a *discoveryAck) Write(w io.Writer) {
	_ = binary.Write(w, binary.LittleEndian, a.recipient)
	_, _ = w.Write(a.token[:])
}
func (a *discoveryAck) Read(r io.Reader) error {
	if err := binary.Read(r, binary.LittleEndian, &a.recipient); err != nil {
		return err
	}
	_, err := io.ReadFull(r, a.token[:])
	return err
}
