package launchd

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

const (
	agentPerm    os.FileMode = 0o644 // launchd rejects plists writable by group or others
	agentDirPerm os.FileMode = 0o755

	agentExt = ".plist"
)

func agentPath(dir string, label string) string {
	return filepath.Join(dir, label+agentExt)
}

func WriteAgent(dir string, p Plist) error {
	data, err := Encode(p)
	if err != nil {
		return err
	}

	if err := os.MkdirAll(dir, agentDirPerm); err != nil {
		return fmt.Errorf("write agent %q: %w", p.Label, err)
	}

	if err := os.WriteFile(agentPath(dir, p.Label), data, agentPerm); err != nil {
		return fmt.Errorf("write agent %q: %w", p.Label, err)
	}
	return nil
}

func RemoveAgent(dir string, label string) error {
	err := os.Remove(agentPath(dir, label))
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("remove agent %q: %w", label, err)
	}
	return nil
}

func ListAgents(dir string) ([]string, error) {
	entries, err := os.ReadDir(dir)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, fmt.Errorf("list agents: %w", err)
	}

	var labels []string
	for _, entry := range entries {
		name := entry.Name()
		if entry.IsDir() || !strings.HasPrefix(name, prefix) || !strings.HasSuffix(name, agentExt) {
			continue
		}
		labels = append(labels, strings.TrimSuffix(name, agentExt))
	}
	return labels, nil
}
