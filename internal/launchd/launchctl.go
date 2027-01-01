package launchd

import (
	"errors"
	"fmt"
	"os/exec"
	"strings"
)

var ErrNotLoaded = errors.New("not loaded")

const (
	exitNoSuchProcess   = 3
	exitServiceNotFound = 113
)

func Load(domain string, path string) error {
	if err := launchctl("bootstrap", domain, path); err != nil {
		return fmt.Errorf("load %q: %w", path, err)
	}
	return nil
}

func Unload(domain string, label string) error {
	err := launchctl("bootout", serviceTarget(domain, label))
	if hasExitCode(err, exitNoSuchProcess) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("unload %q: %w", label, err)
	}
	return nil
}

func RunNow(domain string, label string) error {
	err := launchctl("kickstart", serviceTarget(domain, label))
	if hasExitCode(err, exitServiceNotFound) {
		return fmt.Errorf("run %q: %w", label, ErrNotLoaded)
	}
	if err != nil {
		return fmt.Errorf("run %q: %w", label, err)
	}
	return nil
}

func Status(domain string, label string) {
	// TODO: Implement later.
}

func launchctl(args ...string) error {
	out, err := exec.Command("launchctl", args...).CombinedOutput()
	if err == nil {
		return nil
	}
	if msg := strings.TrimSpace(string(out)); msg != "" {
		return fmt.Errorf("%s: %w", msg, err)
	}
	return err
}

func hasExitCode(err error, code int) bool {
	exitErr, ok := errors.AsType[*exec.ExitError](err)
	return ok && exitErr.ExitCode() == code
}

func serviceTarget(domain string, label string) string {
	return domain + "/" + label
}
