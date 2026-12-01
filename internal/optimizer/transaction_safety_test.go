package optimizer

import (
	"os"
	"path/filepath"
	"testing"

	asar "github.com/depthbomb/go-asar"
)

func TestGeneratedHintIsNotPublishedWhenOptimizationFails(t *testing.T) {
	root := t.TempDir()
	source := filepath.Join(root, "source")
	mustWrite(t, filepath.Join(source, "package.json"), []byte(`{"main":"index.js"}`))
	mustWrite(t, filepath.Join(source, "index.js"), []byte("console.log('ok')"))
	archive := filepath.Join(root, "app.asar")
	if _, err := asar.Create(source, archive, asar.CreateOptions{}); err != nil {
		t.Fatal(err)
	}
	badMetadata := filepath.Join(root, "bad-meta.json")
	mustWrite(t, badMetadata, []byte("not JSON"))
	hint := filepath.Join(root, "startup.hint")
	output := filepath.Join(root, "optimized.asar")
	_, err := Optimize(archive, Options{Profile: ProfileSafe, Output: output, GenerateHint: hint, BundlerMetadata: []string{badMetadata}})
	if err == nil {
		t.Fatal("optimization unexpectedly succeeded")
	}
	if _, statErr := os.Stat(hint); !os.IsNotExist(statErr) {
		t.Fatalf("generated hint was published after failure: %v", statErr)
	}
	if _, statErr := os.Stat(output); !os.IsNotExist(statErr) {
		t.Fatalf("output was published after failure: %v", statErr)
	}
}

func TestForcedGeneratedHintPreservesExistingFileWhenOptimizationFails(t *testing.T) {
	root := t.TempDir()
	source := filepath.Join(root, "source")
	mustWrite(t, filepath.Join(source, "package.json"), []byte(`{"main":"index.js"}`))
	mustWrite(t, filepath.Join(source, "index.js"), []byte("console.log('ok')"))
	archive := filepath.Join(root, "app.asar")
	if _, err := asar.Create(source, archive, asar.CreateOptions{}); err != nil {
		t.Fatal(err)
	}
	badMetadata := filepath.Join(root, "bad-meta.json")
	mustWrite(t, badMetadata, []byte("not JSON"))
	hint := filepath.Join(root, "startup.hint")
	mustWrite(t, hint, []byte("existing hint"))
	_, err := Optimize(archive, Options{Profile: ProfileSafe, Output: filepath.Join(root, "optimized.asar"), GenerateHint: hint, ForceHint: true, BundlerMetadata: []string{badMetadata}})
	if err == nil {
		t.Fatal("optimization unexpectedly succeeded")
	}
	data, readErr := os.ReadFile(hint)
	if readErr != nil || string(data) != "existing hint" {
		t.Fatalf("existing hint = %q, %v", data, readErr)
	}
}

func TestHintOutputCannotReplaceSourceArchive(t *testing.T) {
	root := t.TempDir()
	source := filepath.Join(root, "source")
	mustWrite(t, filepath.Join(source, "index.js"), []byte("module.exports = 1"))
	archive := filepath.Join(root, "app.asar")
	if _, err := asar.Create(source, archive, asar.CreateOptions{}); err != nil {
		t.Fatal(err)
	}
	output := filepath.Join(root, "optimized.asar")
	if _, err := GenerateHint(archive, HintOptions{Output: archive, Force: true}); err == nil {
		t.Fatal("accepted archive as a static hint destination")
	}
	if _, err := Optimize(archive, Options{GenerateHint: archive, ForceHint: true, Output: output}); err == nil {
		t.Fatal("accepted archive as a generated hint destination")
	}
	log := filepath.Join(root, "reads.log")
	mustWrite(t, log, []byte("index.js\n"))
	if _, err := GenerateHint(archive, HintOptions{Output: archive, Force: true, AccessLogs: []string{log}}); err == nil {
		t.Fatal("accepted archive as a runtime hint destination")
	}
	a, err := asar.Open(archive)
	if err != nil {
		t.Fatal(err)
	}
	defer a.Close()
	if err := a.VerifyAll(); err != nil {
		t.Fatal(err)
	}
}
