// vvpatch creates local compatibility bundles; it never changes installed packs.
package main

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"image"
	"image/png"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

type change struct{ File, Reason string }
type report struct {
	Bundle                                                         string
	Version                                                        [3]int
	ResourceUUID, BehaviorUUID                                     string
	Changes                                                        []change
	OriginalHashes                                                 map[string]string
	UnchangedFiles, TextureSets, ConvertedHeightmaps, CorrectedMER int
	SHA256                                                         string
}

func hash(b []byte) string { h := sha256.Sum256(b); return hex.EncodeToString(h[:]) }
func loadPack(root string) (map[string][]byte, error) {
	files := map[string][]byte{}
	var total int64
	for p := root; ; p = filepath.Dir(p) {
		i, e := os.Lstat(p)
		if e != nil {
			return nil, e
		}
		if i.Mode()&(os.ModeSymlink|os.ModeIrregular) != 0 {
			return nil, errors.New("linked pack roots are unsupported")
		}
		if p == filepath.Dir(p) {
			break
		}
	}
	err := filepath.WalkDir(root, func(path string, d os.DirEntry, e error) error {
		if e != nil {
			return e
		}
		if d.Type()&(os.ModeSymlink|os.ModeIrregular) != 0 {
			return errors.New("linked or special pack files are unsupported")
		}
		if d.IsDir() {
			return nil
		}
		i, e := d.Info()
		if e != nil {
			return e
		}
		if !i.Mode().IsRegular() {
			return errors.New("non-regular pack file")
		}
		total += i.Size()
		if total > 1<<30 || len(files) >= 20000 {
			return errors.New("pack exceeds patch limits")
		}
		rel, e := filepath.Rel(root, path)
		if e != nil {
			return e
		}
		b, e := os.ReadFile(path)
		if e != nil {
			return e
		}
		files[filepath.ToSlash(rel)] = b
		return nil
	})
	return files, err
}
func decodeManifest(files map[string][]byte) (map[string]any, error) {
	var m map[string]any
	e := json.Unmarshal(bytes.TrimPrefix(files["manifest.json"], []byte{0xef, 0xbb, 0xbf}), &m)
	return m, e
}
func triplet(v any) ([3]int, error) {
	a, ok := v.([]any)
	if !ok || len(a) != 3 {
		return [3]int{}, errors.New("expected numeric version triplet")
	}
	var out [3]int
	for i, n := range a {
		f, ok := n.(float64)
		if !ok || f < 0 || f > 1<<30 || f != float64(int(f)) {
			return out, errors.New("invalid version component")
		}
		out[i] = int(f)
	}
	return out, nil
}
func versionAny(v [3]int) []any { return []any{v[0], v[1], v[2]} }
func encode(v any) ([]byte, error) {
	b, e := json.MarshalIndent(v, "", "  ")
	return append(b, '\n'), e
}

// Only accept grayscale data replicated into RGB; never guess which channel
// contains height or synthesize missing texture detail.
func grayscaleTGA(b []byte) (*image.Gray, error) {
	if len(b) < 18 || b[1] != 0 || (b[2] != 2 && b[2] != 10) || (b[16] != 24 && b[16] != 32) {
		return nil, errors.New("unsupported height-map TGA encoding")
	}
	w, h := int(binary.LittleEndian.Uint16(b[12:14])), int(binary.LittleEndian.Uint16(b[14:16]))
	if w < 1 || h < 1 || w*h > 16<<20 {
		return nil, errors.New("invalid height-map dimensions")
	}
	depth := int(b[16] / 8)
	pos := 18 + int(b[0])
	out := image.NewGray(image.Rect(0, 0, w, h))
	index := 0
	put := func(pixel []byte) error {
		if index >= w*h {
			return errors.New("TGA run exceeds image")
		}
		if pixel[0] != pixel[1] || pixel[1] != pixel[2] {
			return errors.New("height map contains unequal RGB channels; manual review required")
		}
		x, y := index%w, index/w
		if b[17]&0x20 == 0 {
			y = h - 1 - y
		}
		if b[17]&0x10 != 0 {
			x = w - 1 - x
		}
		out.Pix[y*out.Stride+x] = pixel[0]
		index++
		return nil
	}
	for index < w*h {
		count, repeat := 1, false
		if b[2] == 10 {
			if pos >= len(b) {
				return nil, io.ErrUnexpectedEOF
			}
			count = int(b[pos]&127) + 1
			repeat = b[pos]&128 != 0
			pos++
		}
		if count > w*h-index {
			return nil, errors.New("invalid TGA run length")
		}
		if repeat {
			if pos+depth > len(b) {
				return nil, io.ErrUnexpectedEOF
			}
			pixel := b[pos : pos+depth]
			pos += depth
			for j := 0; j < count; j++ {
				if e := put(pixel); e != nil {
					return nil, e
				}
			}
		} else {
			for j := 0; j < count; j++ {
				if pos+depth > len(b) {
					return nil, io.ErrUnexpectedEOF
				}
				if e := put(b[pos : pos+depth]); e != nil {
					return nil, e
				}
				pos += depth
			}
		}
	}
	return out, nil
}
func pngInfo(b []byte) (channels int, explicitAlpha bool, err error) {
	if len(b) < 33 || !bytes.Equal(b[:8], []byte{137, 80, 78, 71, 13, 10, 26, 10}) {
		return 0, false, errors.New("invalid PNG")
	}
	switch b[25] {
	case 0:
		channels = 1
	case 2:
		channels = 3
	case 3:
		channels = 3
	case 4:
		channels = 2
		explicitAlpha = true
	case 6:
		channels = 4
		explicitAlpha = true
	default:
		return 0, false, errors.New("unknown PNG color type")
	}
	for p := 8; p+12 <= len(b); {
		size := int64(binary.BigEndian.Uint32(b[p : p+4]))
		if size > int64(len(b)-p-12) {
			return 0, false, errors.New("truncated PNG chunk")
		}
		if string(b[p+4:p+8]) == "tRNS" {
			explicitAlpha = true
			if b[25] == 3 {
				channels = 4
			}
		}
		p += 12 + int(size)
	}
	if _, e := png.Decode(bytes.NewReader(b)); e != nil {
		return 0, false, e
	}
	return
}
func texturePath(files map[string][]byte, setPath, ref string) (string, error) {
	if strings.ContainsAny(ref, "\\:\x00") || strings.HasPrefix(ref, "/") || strings.Contains(ref, "..") {
		return "", errors.New("unsafe texture reference")
	}
	base := filepath.ToSlash(filepath.Join(filepath.Dir(setPath), ref))
	for _, ext := range []string{".tga", ".png", ".jpg", ".jpeg"} {
		if _, ok := files[base+ext]; ok {
			return base + ext, nil
		}
	}
	return "", fmt.Errorf("missing texture %s in %s", ref, setPath)
}
func patchTextures(files map[string][]byte, r *report) error {
	var names []string
	for name := range files {
		if strings.HasSuffix(name, ".texture_set.json") {
			names = append(names, name)
		}
	}
	sort.Strings(names)
	for _, name := range names {
		var doc map[string]any
		if e := json.Unmarshal(bytes.TrimPrefix(files[name], []byte{0xef, 0xbb, 0xbf}), &doc); e != nil {
			return e
		}
		layers, ok := doc["minecraft:texture_set"].(map[string]any)
		if !ok {
			return errors.New("texture set lacks layer object")
		}
		if _, ok = layers["color"]; !ok {
			return errors.New("texture set lacks color")
		}
		if layers["normal"] != nil && layers["heightmap"] != nil {
			return errors.New("normal and heightmap cannot both be set")
		}
		if layers["metalness_emissive_roughness"] != nil && layers["metalness_emissive_roughness_subsurface"] != nil {
			return errors.New("MER and MERS cannot both be set")
		}
		r.TextureSets++
		changed := false
		if ref, ok := layers["metalness_emissive_roughness_subsurface"].(string); ok {
			p, e := texturePath(files, name, ref)
			if e != nil {
				return e
			}
			if !strings.HasSuffix(p, ".png") {
				return errors.New("MERS conversion supports PNG only")
			}
			channels, alpha, e := pngInfo(files[p])
			if e != nil {
				return e
			}
			if channels == 3 && !alpha {
				layers["metalness_emissive_roughness"] = ref
				delete(layers, "metalness_emissive_roughness_subsurface")
				r.CorrectedMER++
				changed = true
				r.Changes = append(r.Changes, change{name, "Use MER for the existing RGB-only map; no subsurface/alpha channel exists"})
			} else if channels != 4 {
				return errors.New("MERS map must supply four channels")
			}
		}
		if ref, ok := layers["heightmap"].(string); ok {
			p, e := texturePath(files, name, ref)
			if e != nil {
				return e
			}
			if strings.HasSuffix(p, ".tga") {
				gray, e := grayscaleTGA(files[p])
				if e != nil {
					return fmt.Errorf("%s: %w", p, e)
				}
				var buf bytes.Buffer
				if e = png.Encode(&buf, gray); e != nil {
					return e
				}
				target := strings.TrimSuffix(p, ".tga") + "_vv_gray.png"
				if previous, exists := files[target]; exists {
					if !bytes.Equal(previous, buf.Bytes()) {
						return errors.New("generated height-map target conflicts with an existing file")
					}
				} else {
					files[target] = buf.Bytes()
					r.ConvertedHeightmaps++
					r.Changes = append(r.Changes, change{target, "Lossless grayscale conversion from identical RGB channels; original TGA retained"})
				}
				layers["heightmap"] = strings.TrimSuffix(filepath.Base(target), ".png")
				changed = true
			}
		}
		for field, value := range layers {
			ref, ok := value.(string)
			if !ok || strings.HasPrefix(ref, "#") {
				continue
			}
			p, e := texturePath(files, name, ref)
			if e != nil {
				return e
			}
			if !strings.HasSuffix(p, ".png") {
				return fmt.Errorf("unvalidated texture image: %s", p)
			}
			channels, _, e := pngInfo(files[p])
			if e != nil {
				return e
			}
			valid := channels == 3 || channels == 4
			if field == "heightmap" {
				valid = channels == 1
			}
			if field == "metalness_emissive_roughness_subsurface" {
				valid = channels == 4
			}
			if !valid {
				return fmt.Errorf("invalid %s channels in %s", field, name)
			}
		}
		if changed {
			b, e := encode(doc)
			if e != nil {
				return e
			}
			files[name] = b
		}
	}
	return nil
}
func manifests(rp, bp map[string][]byte, r *report) error {
	rm, e := decodeManifest(rp)
	if e != nil {
		return e
	}
	bm, e := decodeManifest(bp)
	if e != nil {
		return e
	}
	rh, ok := rm["header"].(map[string]any)
	if !ok {
		return errors.New("resource header missing")
	}
	bh, ok := bm["header"].(map[string]any)
	if !ok {
		return errors.New("behavior header missing")
	}
	rid, ok := rh["uuid"].(string)
	if !ok {
		return errors.New("resource UUID missing")
	}
	bid, ok := bh["uuid"].(string)
	if !ok || rid == bid {
		return errors.New("invalid companion UUIDs")
	}
	rv, e := triplet(rh["version"])
	if e != nil {
		return e
	}
	bv, e := triplet(bh["version"])
	if e != nil {
		return e
	}
	next := rv
	if bv[0] > rv[0] || bv[0] == rv[0] && (bv[1] > rv[1] || bv[1] == rv[1] && bv[2] > rv[2]) {
		next = bv
	}
	next[2]++
	r.Version = next
	r.ResourceUUID = rid
	r.BehaviorUUID = bid
	for _, pair := range []struct {
		m, files map[string]any
		data     map[string][]byte
		prefix   string
	}{{m: rm, data: rp, prefix: "resource/"}, {m: bm, data: bp, prefix: "behavior/"}} {
		m := pair.m
		h := m["header"].(map[string]any)
		h["version"] = versionAny(next)
		h["name"] = fmt.Sprint(h["name"]) + " [Local VV]"
		if modules, ok := m["modules"].([]any); ok {
			for _, v := range modules {
				module, ok := v.(map[string]any)
				if !ok {
					return errors.New("invalid module")
				}
				module["version"] = versionAny(next)
			}
		}
		if deps, ok := m["dependencies"].([]any); ok {
			for _, v := range deps {
				dep, ok := v.(map[string]any)
				if !ok {
					return errors.New("invalid dependency")
				}
				if dep["uuid"] == rid || dep["uuid"] == bid {
					dep["version"] = versionAny(next)
				}
			}
		}
		if pair.prefix == "resource/" {
			minimum, e := triplet(h["min_engine_version"])
			if e != nil {
				return e
			}
			if minimum[0] < 1 || minimum[0] == 1 && (minimum[1] < 21 || minimum[1] == 21 && minimum[2] < 120) {
				h["min_engine_version"] = versionAny([3]int{1, 21, 120})
			}
			caps, _ := m["capabilities"].([]any)
			found := false
			for _, c := range caps {
				if c == "pbr" {
					found = true
				}
			}
			if !found {
				caps = append(caps, "pbr")
			}
			m["capabilities"] = caps
		}
		b, e := encode(m)
		if e != nil {
			return e
		}
		pair.data["manifest.json"] = b
		r.Changes = append(r.Changes, change{pair.prefix + "manifest.json", "Local version/name, matching dependency/module versions; resource pack adds PBR and required engine minimum; UUIDs and script API dependencies preserved"})
	}
	return nil
}
func build(resource, behavior, out string) (report, error) {
	r := report{Bundle: out, OriginalHashes: map[string]string{}}
	rp, e := loadPack(resource)
	if e != nil {
		return r, e
	}
	bp, e := loadPack(behavior)
	if e != nil {
		return r, e
	}
	for prefix, files := range map[string]map[string][]byte{"resource/": rp, "behavior/": bp} {
		for name, b := range files {
			r.OriginalHashes[prefix+name] = hash(b)
		}
	}
	if e = patchTextures(rp, &r); e != nil {
		return r, e
	}
	if e = manifests(rp, bp, &r); e != nil {
		return r, e
	}
	files := map[string][]byte{}
	for prefix, pack := range map[string]map[string][]byte{"resource/": rp, "behavior/": bp} {
		for name, b := range pack {
			files[prefix+name] = b
		}
	}
	var names []string
	for name, b := range files {
		names = append(names, name)
		if old, ok := r.OriginalHashes[name]; ok && old == hash(b) {
			r.UnchangedFiles++
		}
	}
	sort.Strings(names)
	f, e := os.OpenFile(out, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if e != nil {
		return r, e
	}
	success := false
	defer func() {
		f.Close()
		if !success {
			os.Remove(out)
		}
	}()
	z := zip.NewWriter(f)
	for _, name := range names {
		h := &zip.FileHeader{Name: name, Method: zip.Deflate}
		h.SetMode(0600)
		w, e := z.CreateHeader(h)
		if e != nil {
			return r, e
		}
		if _, e = w.Write(files[name]); e != nil {
			return r, e
		}
	}
	if e = z.Close(); e != nil {
		return r, e
	}
	if e = f.Sync(); e != nil {
		return r, e
	}
	if e = f.Close(); e != nil {
		return r, e
	}
	// Independently read every archive member back and compare payload bytes.
	verify, e := zip.OpenReader(out)
	if e != nil {
		return r, e
	}
	for _, entry := range verify.File {
		stream, e := entry.Open()
		if e != nil {
			verify.Close()
			return r, e
		}
		b, e := io.ReadAll(stream)
		stream.Close()
		if e != nil || !bytes.Equal(b, files[entry.Name]) {
			verify.Close()
			return r, errors.New("archive read-back mismatch")
		}
	}
	verify.Close()
	data, e := os.ReadFile(out)
	if e != nil {
		return r, e
	}
	r.SHA256 = hash(data)
	success = true
	return r, nil
}
func main() {
	resource := flag.String("resource", "", "Existing resource-pack directory")
	behavior := flag.String("behavior", "", "Matching behavior-pack directory")
	out := flag.String("output", "", "New .mcaddon file (must not exist)")
	flag.Parse()
	if *resource == "" || *behavior == "" || *out == "" {
		fmt.Fprintln(os.Stderr, "Provide -resource, -behavior and -output")
		os.Exit(2)
	}
	r, e := build(*resource, *behavior, *out)
	if e != nil {
		fmt.Fprintln(os.Stderr, e)
		os.Exit(1)
	}
	b, _ := encode(r)
	fmt.Print(string(b))
}
