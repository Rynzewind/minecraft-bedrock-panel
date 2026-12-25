package minecraft

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/sha256"
	"errors"
	"github.com/sandertv/gophertunnel/minecraft/protocol/packet"
	"github.com/sandertv/gophertunnel/minecraft/resource"
	"io"
	"log/slog"
	"math/rand"
	"net"
	"testing"
	"time"
)

type packSink struct{}

func (packSink) Read([]byte) (int, error)         { return 0, io.EOF }
func (packSink) Write(p []byte) (int, error)      { return len(p), nil }
func (packSink) Close() error                     { return nil }
func (packSink) LocalAddr() net.Addr              { return &net.UDPAddr{} }
func (packSink) RemoteAddr() net.Addr             { return &net.UDPAddr{} }
func (packSink) SetDeadline(time.Time) error      { return nil }
func (packSink) SetReadDeadline(time.Time) error  { return nil }
func (packSink) SetWriteDeadline(time.Time) error { return nil }
func TestPacedResourceTransferIntegrityAndCancellation(t *testing.T) {
	t.Setenv("APPDATA", t.TempDir())
	var archive bytes.Buffer
	zw := zip.NewWriter(&archive)
	manifest := `{"format_version":2,"header":{"name":"Delivery test","description":"test","uuid":"462342aa-57a9-4d69-b843-b83eb03db81a","version":[1,0,0],"min_engine_version":[1,21,0]},"modules":[{"type":"resources","uuid":"a89e6598-3cc0-48fd-81ab-0e1af7c4eb75","version":[1,0,0]}]}`
	w, _ := zw.Create("manifest.json")
	w.Write([]byte(manifest))
	w, _ = zw.CreateHeader(&zip.FileHeader{Name: "asset.bin", Method: zip.Store})
	data := make([]byte, 1024*1024)
	rand.New(rand.NewSource(123)).Read(data)
	w.Write(data)
	zw.Close()
	pack, err := resource.Read(bytes.NewReader(archive.Bytes()))
	if err != nil {
		t.Fatal(err)
	}
	for _, profile := range []ResourcePackDeliveryConfig{{ChunkSize: 128 * 1024, ChunkSendDelay: 200 * time.Millisecond}, {ChunkSize: 128 * 1024, ChunkSendDelay: 100 * time.Millisecond}, {ChunkSize: 256 * 1024, ChunkSendDelay: 100 * time.Millisecond}, {ChunkSize: 512 * 1024, ChunkSendDelay: 100 * time.Millisecond}, {ChunkSize: 128 * 1024, ChunkSendDelay: -time.Millisecond}} {
		profile = profile.normalized()
		delay := profile.ChunkSendDelay
		conn := newConn(packSink{}, nil, slog.New(slog.NewTextHandler(io.Discard, nil)), DefaultProtocol, 0, true)
		conn.resourcePackDelivery = profile
		conn.packQueue = &resourcePackQueue{packs: []*resource.Pack{pack}, chunkSize: profile.ChunkSize}
		id := pack.UUID().String() + "_" + pack.Version()
		if err := conn.packQueue.Request([]string{id}); err != nil {
			t.Fatal(err)
		}
		info, ok := conn.packQueue.NextPack()
		if !ok {
			t.Fatal("missing pack")
		}
		var received bytes.Buffer
		chunks := 0
		conn.packetFunc = func(h packet.Header, payload []byte, _, _ net.Addr) {
			if h.PacketID != packet.IDResourcePackChunkData {
				return
			}
			var chunk packet.ResourcePackChunkData
			chunk.Marshal(DefaultProtocol.NewReader(bytes.NewBuffer(payload), 0, true))
			if chunk.ChunkIndex != uint32(chunks) || chunk.DataOffset != uint64(received.Len()) {
				t.Fatal("chunk sequence corrupted")
			}
			received.Write(chunk.Data)
			chunks++
		}
		start := time.Now()
		for i := uint32(0); i < info.ChunkCount; i++ {
			if err := conn.handleResourcePackChunkRequest(&packet.ResourcePackChunkRequest{UUID: id, ChunkIndex: int32(i)}); err != nil {
				t.Fatal(err)
			}
		}
		if sha256.Sum256(received.Bytes()) != pack.Checksum() {
			t.Fatal("pack checksum changed")
		}
		t.Logf("chunk_size=%d delay=%v chunks=%d bytes=%d elapsed=%v", profile.ChunkSize, delay, chunks, received.Len(), time.Since(start))
		conn.cancelFunc(context.Canceled)
		if delay > 0 {
			if err := waitResourcePackChunkSendDelay(conn.ctx, delay); !errors.Is(err, context.Canceled) {
				t.Fatal("cancelled download did not stop", err)
			}
		} else if err := conn.WritePacket(&packet.ResourcePackChunkData{}); err == nil {
			t.Fatal("unpaced delivery bypassed cancellation")
		}
	}
}
