package secrets

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func fixedKey(b byte) keyFunc {
	return func() ([]byte, error) { return bytes.Repeat([]byte{b}, 64), nil }
}

func TestSealedRoundTrip(t *testing.T) {
	roundTrip(t, &fileSafe{path: filepath.Join(t.TempDir(), "keys.sealed"), key: fixedKey(7)})
}

func TestSealedFileHoldsNoPlainText(t *testing.T) {
	path := filepath.Join(t.TempDir(), "keys.sealed")
	safe := &fileSafe{path: path, key: fixedKey(7)}
	if err := safe.Set("anthropic", "sk-ant-very-secret-value"); err != nil {
		t.Fatalf("Set: %v", err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read sealed file: %v", err)
	}
	for _, plain := range []string{"sk-ant-very-secret-value", "anthropic"} {
		if bytes.Contains(data, []byte(plain)) {
			t.Fatalf("sealed file holds %q in plain text", plain)
		}
	}
	if runtimeCanCheckModes() {
		info, _ := os.Stat(path)
		if info.Mode().Perm() != 0o600 {
			t.Fatalf("sealed file mode: got %v, want 0600", info.Mode().Perm())
		}
	}
}

func TestSealedFileFailsWithAnotherKey(t *testing.T) {
	path := filepath.Join(t.TempDir(), "keys.sealed")
	if err := (&fileSafe{path: path, key: fixedKey(7)}).Set("anthropic", "sk-ant"); err != nil {
		t.Fatalf("Set: %v", err)
	}
	_, err := (&fileSafe{path: path, key: fixedKey(8)}).Get("anthropic")
	if err == nil || errors.Is(err, ErrNotFound) {
		t.Fatalf("Get with another key: got %v, want an open error", err)
	}
}

func TestSealedNonceIsFreshPerWrite(t *testing.T) {
	path := filepath.Join(t.TempDir(), "keys.sealed")
	safe := &fileSafe{path: path, key: fixedKey(7)}
	_ = safe.Set("a", "same")
	first, _ := os.ReadFile(path)
	_ = safe.Set("a", "same")
	second, _ := os.ReadFile(path)
	if bytes.Equal(first, second) {
		t.Fatal("two writes of the same value sealed the same bytes")
	}
}

func TestNoSafeWritesNothing(t *testing.T) {
	dir := t.TempDir()
	safe := &fileSafe{path: filepath.Join(dir, "keys.sealed"), key: func() ([]byte, error) { return nil, ErrNoSafe }}
	if err := safe.Set("anthropic", "sk-ant"); !errors.Is(err, ErrNoSafe) {
		t.Fatalf("Set: got %v, want ErrNoSafe", err)
	}
	// Nothing was sealed, so there is nothing to find.
	if _, err := safe.Get("anthropic"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("Get: got %v, want ErrNotFound", err)
	}
	entries, _ := os.ReadDir(dir)
	if len(entries) != 0 {
		t.Fatalf("no safe still wrote %d files", len(entries))
	}
	if err := (noSafe{}).Set("anthropic", "sk-ant"); !errors.Is(err, ErrNoSafe) {
		t.Fatalf("noSafe Set: got %v, want ErrNoSafe", err)
	}
}

// With nothing sealed yet, reading asks the system for no secret: on
// Flatpak that is a question to the portal at every launch.
func TestReadingAnEmptySafeAsksForNoSecret(t *testing.T) {
	asked := 0
	safe := &fileSafe{path: filepath.Join(t.TempDir(), "keys.sealed"), key: func() ([]byte, error) {
		asked++
		return bytes.Repeat([]byte{7}, 64), nil
	}}
	if _, err := safe.Get("anthropic"); !errors.Is(err, ErrNotFound) {
		t.Fatalf("Get: %v, want ErrNotFound", err)
	}
	if asked != 0 {
		t.Fatalf("the secret was asked for %d times", asked)
	}
}

// When the system's secret changed, the safe says its keys no longer open,
// rather than a passing failure.
func TestASafeThatNoLongerOpensSaysSo(t *testing.T) {
	path := filepath.Join(t.TempDir(), "keys.sealed")
	if err := (&fileSafe{path: path, key: fixedKey(7)}).Set("anthropic", "sk-ant"); err != nil {
		t.Fatal(err)
	}
	other := &fileSafe{path: path, key: fixedKey(8)}
	if _, err := other.Get("anthropic"); !errors.Is(err, ErrUnopenable) {
		t.Fatalf("Get: %v, want ErrUnopenable", err)
	}
	if err := other.Set("y", "2"); !errors.Is(err, ErrUnopenable) {
		t.Fatalf("Set: %v, want ErrUnopenable", err)
	}
	if err := os.WriteFile(path, []byte("not a sealed file"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := other.Get("anthropic"); !errors.Is(err, ErrUnopenable) {
		t.Fatalf("Get of a damaged file: %v, want ErrUnopenable", err)
	}
}

// Reset keeps the old file aside, never deleted (the secret may come back),
// and the safe starts empty.
func TestResetKeepsTheOldSafeAside(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "keys.sealed")
	if err := (&fileSafe{path: path, key: fixedKey(7)}).Set("anthropic", "sk-ant"); err != nil {
		t.Fatal(err)
	}
	old, _ := os.ReadFile(path)
	safe := &fileSafe{path: path, key: fixedKey(8)}
	if err := safe.Reset(); err != nil {
		t.Fatalf("Reset: %v", err)
	}
	if err := safe.Set("y", "2"); err != nil {
		t.Fatalf("Set after Reset: %v", err)
	}
	if got, err := safe.Get("y"); err != nil || got != "2" {
		t.Fatalf("Get = %q, %v", got, err)
	}
	kept, _ := filepath.Glob(path + ".unopenable-*")
	if len(kept) != 1 {
		t.Fatalf("kept aside: %v, want one copy", kept)
	}
	if raw, _ := os.ReadFile(kept[0]); !bytes.Equal(raw, old) {
		t.Fatal("the copy kept aside is not the old file")
	}
	// Nothing to reset is not a failure.
	if err := (&fileSafe{path: filepath.Join(dir, "none.sealed"), key: fixedKey(7)}).Reset(); err != nil {
		t.Fatalf("Reset with no file: %v", err)
	}
}
