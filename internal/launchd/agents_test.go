package launchd

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func writeFile(t *testing.T, path string) {
	t.Helper()
	if err := os.WriteFile(path, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestWriteAgent(t *testing.T) {
	dir := t.TempDir()
	p := Plist{Label: "com.errand.backup"}

	if err := WriteAgent(dir, p); err != nil {
		t.Fatalf("WriteAgent returned error: %v", err)
	}

	path := filepath.Join(dir, "com.errand.backup.plist")
	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("plist not written: %v", err)
	}
	want, _ := Encode(p)
	if string(got) != string(want) {
		t.Errorf("file content differs from Encode output:\ngot:\n%s\nwant:\n%s", got, want)
	}

	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if perm := info.Mode().Perm(); perm != 0o644 {
		t.Errorf("permissions = %o, want 644 (launchd rejects group/world-writable plists)", perm)
	}
}

func TestWriteAgentOverwrites(t *testing.T) {
	dir := t.TempDir()

	if err := WriteAgent(dir, Plist{Label: "com.errand.backup", StartInterval: 60}); err != nil {
		t.Fatal(err)
	}
	newer := Plist{Label: "com.errand.backup", StartInterval: 300}
	if err := WriteAgent(dir, newer); err != nil {
		t.Fatal(err)
	}

	got, _ := os.ReadFile(filepath.Join(dir, "com.errand.backup.plist"))
	want, _ := Encode(newer)
	if string(got) != string(want) {
		t.Errorf("file still has the old content:\n%s", got)
	}
}

func TestWriteAgentCreatesDir(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "LaunchAgents")

	if err := WriteAgent(dir, Plist{Label: "com.errand.backup"}); err != nil {
		t.Fatalf("WriteAgent returned error: %v", err)
	}
	if _, err := os.Stat(filepath.Join(dir, "com.errand.backup.plist")); err != nil {
		t.Errorf("plist not written: %v", err)
	}
}

func TestRemoveAgent(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "com.errand.backup.plist")
	writeFile(t, path)

	if err := RemoveAgent(dir, "com.errand.backup"); err != nil {
		t.Fatalf("RemoveAgent returned error: %v", err)
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Errorf("plist still exists after RemoveAgent (Stat error: %v)", err)
	}
}

func TestRemoveAgentMissingIsNoError(t *testing.T) {
	if err := RemoveAgent(t.TempDir(), "com.errand.gone"); err != nil {
		t.Errorf("RemoveAgent on a missing file returned error: %v", err)
	}
}

func TestListAgents(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "com.errand.backup.plist"))
	writeFile(t, filepath.Join(dir, "com.errand.pull-repos.plist"))
	writeFile(t, filepath.Join(dir, "com.apple.something.plist"))
	writeFile(t, filepath.Join(dir, "com.errand.notes.txt"))
	if err := os.Mkdir(filepath.Join(dir, "com.errand.dir.plist"), 0o755); err != nil {
		t.Fatal(err)
	}

	got, err := ListAgents(dir)
	if err != nil {
		t.Fatalf("ListAgents returned error: %v", err)
	}
	want := []string{"com.errand.backup", "com.errand.pull-repos"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("ListAgents = %q, want %q", got, want)
	}
}

func TestListAgentsMissingDir(t *testing.T) {
	got, err := ListAgents(filepath.Join(t.TempDir(), "does-not-exist"))
	if err != nil {
		t.Errorf("ListAgents on a missing dir returned error: %v", err)
	}
	if len(got) != 0 {
		t.Errorf("ListAgents = %q, want none", got)
	}
}
