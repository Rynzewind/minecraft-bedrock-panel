package lan

import (
	"bytes"
	"encoding/binary"
	"testing"
)

func TestDiscoveryType3AcknowledgesRegisteredRecipient(t *testing.T) {
	signal := "CONNECTREQUEST 42 v=0\r\n"
	plain := make([]byte, 76+len(signal))
	binary.LittleEndian.PutUint16(plain, uint16(len(plain)))
	binary.LittleEndian.PutUint16(plain[2:], 3)
	binary.LittleEndian.PutUint64(plain[4:], 123)
	binary.LittleEndian.PutUint64(plain[20:], creativeID)
	for i := 28; i < 36; i++ {
		plain[i] = byte(i)
	}
	binary.LittleEndian.PutUint32(plain[36:], 5)
	binary.LittleEndian.PutUint32(plain[56:], 1)
	binary.LittleEndian.PutUint32(plain[72:], uint32(len(signal)))
	copy(plain[76:], signal)
	conn := &capturePacketConn{writes: make(chan capturedWrite, 2)}
	s := New(conn, testAdvertisements(), nil)
	s.Signaling(creativeID)
	if err := s.handleDatagram(encodeType3Test(append([]byte(nil), plain...)), stubAddr("192.168.1.125:7551")); err != nil {
		t.Fatal(err)
	}
	select {
	case got := <-conn.writes:
		expected := append([]byte(nil), plain[:44]...)
		binary.LittleEndian.PutUint16(expected, 44)
		binary.LittleEndian.PutUint16(expected[2:], 4)
		binary.LittleEndian.PutUint64(expected[12:], 1)
		binary.LittleEndian.PutUint64(expected[4:], creativeID)
		binary.LittleEndian.PutUint64(expected[20:], 123)
		if !bytes.Equal(got.data, encodeType3Test(expected)) {
			t.Fatal("acknowledgement differs from native type-4 layout")
		}
	default:
		t.Fatal("new LAN request was not acknowledged")
	}
	plain[0] ^= 1
	if err := s.handleDatagram(encodeType3Test(plain), stubAddr("192.168.1.125:7551")); err == nil {
		t.Fatal("invalid frame accepted")
	}
	select {
	case <-conn.writes:
		t.Fatal("invalid frame acknowledged")
	default:
	}
}
