package launchd

import (
	"fmt"
	"os/exec"
)

func Load(domain string, path string) error {
	data, err := run("launchctl", "bootstrap", domain, path)

	if err != nil {
		return fmt.Errorf("write error here")
	}

	return nil
}

func Unload(domain string, label string) error {
	data, err := run("launchctl", "bootout", buildTarget(domain, label))

	// job wasn't loaded case

	if err != nil {
		return fmt.Errorf("write error here")
	}

	return nil
}

func RunNow(domain string, label string) error {
	data, err := run("launchctl", "kickstart", buildTarget(domain, label))

	// job isn't loaded

	if err != nil {
		return fmt.Errorf("write error here")
	}

	return nil
}

func Status(domain string, path string) {
	// TODO: Implement later.
}

func run(path ...string) ([]byte, error) {
	cmd := exec.Command("launchctl", path...)
	return cmd.CombinedOutput()
}

func buildTarget(domain string, path string) string {
	return domain + "/" + path
}
