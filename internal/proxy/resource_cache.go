package proxy

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"hash"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"sync"

	"github.com/google/uuid"
	"github.com/sandertv/gophertunnel/minecraft/resource"
	"nethernet-multi-server/internal/config"
)

type preparedResourcePacks struct {
	fingerprint [32]byte
	packs       []*resource.Pack
}

var resourcePreparation = struct {
	sync.Mutex
	worlds map[string]preparedResourcePacks
}{worlds: map[string]preparedResourcePacks{}}

// Pack compilation is deliberately outside the client login path after warm-up.
// Content hashes (not timestamps) invalidate modified assets and activation state.
func activeResourcePacks(server config.Server) ([]*resource.Pack, error) {
	fingerprint, err := resourceFingerprint(server)
	if err != nil {
		return nil, err
	}
	if server.Process == nil {
		return nil, nil
	}
	key := filepath.Clean(server.Process.WorkingDirectory) + "\x00" + filepath.Clean(server.Process.WorldDirectory)
	resourcePreparation.Lock()
	defer resourcePreparation.Unlock()
	if cached, ok := resourcePreparation.worlds[key]; ok && cached.fingerprint == fingerprint {
		return append([]*resource.Pack(nil), cached.packs...), nil
	}
	packs, err := loadActiveResourcePacks(server)
	if err != nil {
		return nil, err
	}
	if len(resourcePreparation.worlds) >= 8 {
		resourcePreparation.worlds = map[string]preparedResourcePacks{}
	}
	resourcePreparation.worlds[key] = preparedResourcePacks{fingerprint, packs}
	return append([]*resource.Pack(nil), packs...), nil
}

func fingerprintName(h hash.Hash, name string) {
	_ = binary.Write(h, binary.LittleEndian, uint32(len(name)))
	_, _ = io.WriteString(h, name)
}
func resourceFingerprint(server config.Server) ([32]byte, error) {
	var zero [32]byte
	if server.Process == nil {
		return zero, nil
	}
	data, err := os.ReadFile(filepath.Join(server.Process.WorldDirectory, "world_resource_packs.json"))
	if os.IsNotExist(err) {
		return zero, nil
	}
	if err != nil {
		return zero, err
	}
	h := sha256.New()
	h.Write(data)
	var activations []resourcePackActivation
	if err = json.Unmarshal(data, &activations); err != nil {
		return zero, err
	}
	for _, activation := range activations {
		if _, err = uuid.Parse(activation.PackID); err != nil {
			return zero, fmt.Errorf("invalid resource pack identity")
		}
		root := filepath.Join(server.Process.WorkingDirectory, "resource_packs", activation.PackID)
		err = filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if entry.Type()&os.ModeSymlink != 0 {
				return fmt.Errorf("linked resource pack path")
			}
			rel, err := filepath.Rel(root, path)
			if err != nil {
				return err
			}
			fingerprintName(h, rel)
			if entry.IsDir() {
				h.Write([]byte{0})
				return nil
			}
			h.Write([]byte{1})
			file, err := os.Open(path)
			if err != nil {
				return err
			}
			sum := sha256.New()
			_, err = io.Copy(sum, file)
			closeErr := file.Close()
			if err != nil {
				return err
			}
			if closeErr != nil {
				return closeErr
			}
			h.Write(sum.Sum(nil))
			return nil
		})
		if err != nil {
			return zero, err
		}
	}
	copy(zero[:], h.Sum(nil))
	return zero, nil
}
