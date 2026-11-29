package serversettings

import (
	"encoding/binary"
	"errors"
	"fmt"
)

// Walk the little-endian Bedrock NBT without re-encoding it. Only the value
// bytes of explicitly selected root tags may change; all other bytes survive.
type achievementNBT struct {
	b      []byte
	i      int
	fields map[string]int
	count  int
}

func (n *achievementNBT) take(size int) ([]byte, error) {
	if size < 0 || size > len(n.b)-n.i {
		return nil, errors.New("truncated level.dat")
	}
	b := n.b[n.i : n.i+size]
	n.i += size
	return b, nil
}
func (n *achievementNBT) name() (string, error) {
	b, e := n.take(2)
	if e != nil {
		return "", e
	}
	b, e = n.take(int(binary.LittleEndian.Uint16(b)))
	return string(b), e
}
func (n *achievementNBT) payload(tag byte, depth int) error {
	n.count++
	if depth > 64 || n.count > 1000000 {
		return errors.New("level.dat nesting or tag limit exceeded")
	}
	switch tag {
	case 1, 2, 3, 4, 5, 6:
		size := map[byte]int{1: 1, 2: 2, 3: 4, 4: 8, 5: 4, 6: 8}[tag]
		_, e := n.take(size)
		return e
	case 7, 11, 12:
		b, e := n.take(4)
		if e != nil {
			return e
		}
		count := int64(int32(binary.LittleEndian.Uint32(b)))
		unit := int64(1)
		if tag == 11 {
			unit = 4
		}
		if tag == 12 {
			unit = 8
		}
		if count < 0 || count*unit > int64(len(n.b)-n.i) {
			return errors.New("invalid NBT array length")
		}
		_, e = n.take(int(count * unit))
		return e
	case 8:
		_, e := n.name()
		return e
	case 9:
		b, e := n.take(5)
		if e != nil {
			return e
		}
		count := int64(int32(binary.LittleEndian.Uint32(b[1:])))
		if count < 0 || count > 1000000 || b[0] > 12 || b[0] == 0 && count != 0 {
			return errors.New("invalid NBT list")
		}
		for j := int64(0); j < count; j++ {
			if e = n.payload(b[0], depth+1); e != nil {
				return e
			}
		}
		return nil
	case 10:
		seen := map[string]bool{}
		for {
			b, e := n.take(1)
			if e != nil {
				return e
			}
			if b[0] == 0 {
				return nil
			}
			name, e := n.name()
			if e != nil {
				return e
			}
			if depth == 0 {
				if seen[name] {
					return errors.New("duplicate root NBT tag")
				}
				seen[name] = true
				if name == "hasBeenLoadedInCreative" || name == "commandsEnabled" || name == "cheatsEnabled" || name == "GameType" {
					expected := byte(1)
					if name == "GameType" {
						expected = 3
					}
					if b[0] != expected {
						return fmt.Errorf("unexpected type for %s", name)
					}
					n.fields[name] = n.i
				}
			}
			if e = n.payload(b[0], depth+1); e != nil {
				return e
			}
		}
	default:
		return errors.New("unsupported NBT tag")
	}
}
func readAchievementNBT(data []byte) (*achievementNBT, error) {
	if len(data) < 12 || len(data) > 16<<20 {
		return nil, errors.New("invalid level.dat size")
	}
	if binary.LittleEndian.Uint32(data[:4]) != 10 {
		return nil, errors.New("unsupported level.dat format version")
	}
	if int(binary.LittleEndian.Uint32(data[4:8])) != len(data)-8 {
		return nil, errors.New("level.dat length mismatch")
	}
	n := &achievementNBT{b: append([]byte(nil), data...), i: 8, fields: map[string]int{}}
	b, e := n.take(1)
	if e != nil || b[0] != 10 {
		return nil, errors.New("level.dat root must be a compound")
	}
	if _, e = n.name(); e != nil {
		return nil, e
	}
	if e = n.payload(10, 0); e != nil {
		return nil, e
	}
	if n.i != len(data) {
		return nil, errors.New("trailing level.dat bytes")
	}
	for _, key := range []string{"hasBeenLoadedInCreative", "commandsEnabled", "GameType"} {
		if _, ok := n.fields[key]; !ok {
			return nil, fmt.Errorf("missing level.dat flag %s", key)
		}
	}
	return n, nil
}
func (n *achievementNBT) enabled() bool {
	for _, key := range []string{"hasBeenLoadedInCreative", "commandsEnabled", "cheatsEnabled"} {
		if at, ok := n.fields[key]; ok && n.b[at] != 0 {
			return false
		}
	}
	return binary.LittleEndian.Uint32(n.b[n.fields["GameType"]:]) == 0
}
func (n *achievementNBT) set(enabled bool) []byte {
	value := byte(1)
	if enabled {
		value = 0
	}
	for _, key := range []string{"hasBeenLoadedInCreative", "commandsEnabled", "cheatsEnabled"} {
		if at, ok := n.fields[key]; ok {
			n.b[at] = value
		}
	}
	// The default stays Survival in both modes. With cheats on, an operator
	// can grant Creative only to the intended player.
	binary.LittleEndian.PutUint32(n.b[n.fields["GameType"]:], 0)
	return n.b
}
