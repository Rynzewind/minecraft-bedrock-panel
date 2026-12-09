package packet

import (
 "bytes"
 "encoding/hex"
 "testing"
 "github.com/sandertv/gophertunnel/minecraft/protocol"
)

// The Friends broadcaster must send both 26.70 optional fields, even when unset.
func TestNetherNetTransfer2259Wire(t *testing.T) {
 if protocol.CurrentProtocol != 2259 { t.Fatal("review transfer format for the new protocol") }
 var b bytes.Buffer
 p:=Transfer{Address:"8.8.8.8",Port:19140}
 p.Marshal(protocol.NewWriter(&b,0))
 if got:=hex.EncodeToString(b.Bytes()); got!="07382e382e382e38c44a000000" {t.Fatalf("transfer wire = %s",got)}
}
