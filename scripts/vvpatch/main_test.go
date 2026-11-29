package main

import (
	"archive/zip"
	"bytes"
	"encoding/binary"
	"encoding/json"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"testing"
)

func heightTGA() []byte {
	b := make([]byte, 18)
	b[2] = 2
	binary.LittleEndian.PutUint16(b[12:], 2)
	binary.LittleEndian.PutUint16(b[14:], 2)
	b[16] = 24
	return append(b, 1, 1, 1, 2, 2, 2, 3, 3, 3, 4, 4, 4)
}
func TestHeightConversionPreservesOrientationAndRejectsColoredData(t *testing.T) {
	g, e := grayscaleTGA(heightTGA())
	if e != nil {
		t.Fatal(e)
	}
	if !bytes.Equal(g.Pix, []byte{3, 4, 1, 2}) {
		t.Fatal(g.Pix)
	}
	b := heightTGA()
	b[18] = 10
	if _, e = grayscaleTGA(b); e == nil {
		t.Fatal("colored map accepted")
	}
	b = heightTGA()
	b[2] = 10
	b = append(b[:18], 0x83, 9, 9, 9)
	g, e = grayscaleTGA(b)
	if e != nil || !bytes.Equal(g.Pix, []byte{9, 9, 9, 9}) {
		t.Fatal(g, e)
	}
	if _, e = grayscaleTGA(b[:19]); e == nil {
		t.Fatal("truncated TGA accepted")
	}
}
func patchFixture(t *testing.T) (string, string) {
	t.Helper()
	root := t.TempDir()
	rp, bp := filepath.Join(root, "rp"), filepath.Join(root, "bp")
	os.MkdirAll(filepath.Join(rp, "textures"), 0700)
	os.MkdirAll(filepath.Join(bp, "scripts"), 0700)
	resource := `{"format_version":2,"header":{"name":"Resource","uuid":"11111111-1111-1111-1111-111111111111","version":[1,0,1],"min_engine_version":[1,13,0]},"modules":[{"type":"resources","uuid":"33333333-3333-3333-3333-333333333333","version":[1,0,1]}],"dependencies":[{"uuid":"22222222-2222-2222-2222-222222222222","version":[1,0,1]}]}`
	behavior := `{"format_version":2,"header":{"name":"Behavior","uuid":"22222222-2222-2222-2222-222222222222","version":[1,0,1],"min_engine_version":[1,20,0]},"modules":[{"type":"script","version":[1,0,1],"entry":"scripts/main.js"}],"dependencies":[{"uuid":"11111111-1111-1111-1111-111111111111","version":[1,0,1]},{"module_name":"@minecraft/server","version":"2.1.0"}]}`
	os.WriteFile(filepath.Join(rp, "manifest.json"), []byte(resource), 0600)
	os.WriteFile(filepath.Join(bp, "manifest.json"), []byte(behavior), 0600)
	os.WriteFile(filepath.Join(bp, "scripts", "main.js"), []byte("// keep custom behavior exactly"), 0600)
	img := image.NewPaletted(image.Rect(0, 0, 2, 2), color.Palette{color.RGBA{10, 20, 30, 255}, color.RGBA{100, 110, 120, 255}})
	var p bytes.Buffer
	png.Encode(&p, img)
	os.WriteFile(filepath.Join(rp, "textures", "color.png"), p.Bytes(), 0600)
	os.WriteFile(filepath.Join(rp, "textures", "mer.png"), p.Bytes(), 0600)
	os.WriteFile(filepath.Join(rp, "textures", "height.tga"), heightTGA(), 0600)
	set := append([]byte{0xef, 0xbb, 0xbf}, []byte(`{"format_version":"1.21.30","minecraft:texture_set":{"color":"color","metalness_emissive_roughness_subsurface":"mer","heightmap":"height"}}`)...)
	for _, name := range []string{"a", "b"} {
		os.WriteFile(filepath.Join(rp, "textures", name+".texture_set.json"), set, 0600)
	}
	return rp, bp
}
func TestBundleChangesOnlyDeclaredMetadataAndTextureFixes(t *testing.T) {
	rp, bp := patchFixture(t)
	beforeR, _ := loadPack(rp)
	beforeB, _ := loadPack(bp)
	out := filepath.Join(t.TempDir(), "local.mcaddon")
	r, e := build(rp, bp, out)
	if e != nil {
		t.Fatal(e)
	}
	if r.Version != [3]int{1, 0, 2} || r.CorrectedMER != 2 || r.ConvertedHeightmaps != 1 {
		t.Fatal(r)
	}
	afterR, _ := loadPack(rp)
	afterB, _ := loadPack(bp)
	for name, b := range beforeR {
		if !bytes.Equal(b, afterR[name]) {
			t.Fatal("resource source modified", name)
		}
	}
	for name, b := range beforeB {
		if !bytes.Equal(b, afterB[name]) {
			t.Fatal("behavior source modified", name)
		}
	}
	z, e := zip.OpenReader(out)
	if e != nil {
		t.Fatal(e)
	}
	defer z.Close()
	files := map[string][]byte{}
	for _, f := range z.File {
		s, _ := f.Open()
		var b bytes.Buffer
		b.ReadFrom(s)
		s.Close()
		files[f.Name] = b.Bytes()
	}
	if !bytes.Equal(files["behavior/scripts/main.js"], beforeB["scripts/main.js"]) {
		t.Fatal("custom script changed")
	}
	if !bytes.Equal(files["resource/textures/height.tga"], beforeR["textures/height.tga"]) {
		t.Fatal("original height texture changed")
	}
	channels, _, e := pngInfo(files["resource/textures/height_vv_gray.png"])
	if e != nil || channels != 1 {
		t.Fatal("height output not single channel", e)
	}
	var set map[string]any
	json.Unmarshal(files["resource/textures/a.texture_set.json"], &set)
	layers := set["minecraft:texture_set"].(map[string]any)
	if layers["metalness_emissive_roughness"] != "mer" || layers["metalness_emissive_roughness_subsurface"] != nil || layers["heightmap"] != "height_vv_gray" {
		t.Fatal(layers)
	}
	manifest, e := decodeManifest(map[string][]byte{"manifest.json": files["resource/manifest.json"]})
	if e != nil {
		t.Fatal(e)
	}
	if manifest["header"].(map[string]any)["uuid"] != r.ResourceUUID {
		t.Fatal("UUID changed")
	}
	second, e := build(rp, bp, filepath.Join(t.TempDir(), "second.mcaddon"))
	if e != nil || r.SHA256 != second.SHA256 {
		t.Fatal("bundle is not reproducible", e)
	}
	if _, e = build(rp, bp, out); e == nil {
		t.Fatal("existing output overwritten")
	}
}
