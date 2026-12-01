package optimizer

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	asar "github.com/depthbomb/go-asar"
)

func BenchmarkAnalyzePackages(b *testing.B) {
	source := b.TempDir()
	for i := range 200 {
		name := fmt.Sprintf("pkg-%03d", i)
		dir := filepath.Join(source, "node_modules", name)
		if err := os.MkdirAll(dir, 0o755); err != nil {
			b.Fatal(err)
		}
		manifest := fmt.Sprintf(`{"name":%q,"version":"1.0.0"}`, name)
		if err := os.WriteFile(filepath.Join(dir, "package.json"), []byte(manifest), 0o644); err != nil {
			b.Fatal(err)
		}
		body := bytes.Repeat([]byte("// "+name+"\n"), 512)
		if err := os.WriteFile(filepath.Join(dir, "index.js"), body, 0o644); err != nil {
			b.Fatal(err)
		}
	}
	archive := filepath.Join(b.TempDir(), "app.asar")
	if _, err := asar.Create(source, archive, asar.CreateOptions{}); err != nil {
		b.Fatal(err)
	}

	opts := Options{MinifyJSON: true, PrunePackage: true, Verify: true}
	b.ReportAllocs()
	for b.Loop() {
		if _, err := Analyze(archive, opts); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkMinifyJSON(b *testing.B) {
	row := []byte(`  {"index": 12345678901234567890, "enabled": true, "items": [0, 1, 2]}`)
	input := append([]byte("[\n"), bytes.Repeat(append(row, ',', '\n'), 255)...)
	input = append(input, row...)
	input = append(input, '\n', ']')
	p := policy{opts: Options{MinifyJSON: true}}

	b.ReportAllocs()
	for b.Loop() {
		if _, _, err := p.transformJSON("settings.json", input); err != nil {
			b.Fatal(err)
		}
	}
}
