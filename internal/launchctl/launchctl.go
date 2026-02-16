package launchctl

import (
	"fmt"
	"os/exec"
	"os/user"
	"strings"
)

func getUID() (string, error) {
	u, err := user.Current()
	if err != nil {
		return "", fmt.Errorf("failed to get current user: %w", err)
	}
	return u.Uid, nil
}

func domain() (string, error) {
	uid, err := getUID()
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("gui/%s", uid), nil
}

func Bootstrap(plistPath string) error {
	dom, err := domain()
	if err != nil {
		return err
	}

	cmd := exec.Command("launchctl", "bootstrap", dom, plistPath)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("launchctl bootstrap failed: %s: %w", strings.TrimSpace(string(output)), err)
	}
	return nil
}

func Bootout(label string) error {
	dom, err := domain()
	if err != nil {
		return err
	}

	target := fmt.Sprintf("%s/%s", dom, label)
	cmd := exec.Command("launchctl", "bootout", target)
	output, err := cmd.CombinedOutput()
	if err != nil {
		// Not an error if the service isn't loaded
		outStr := strings.TrimSpace(string(output))
		if strings.Contains(outStr, "Could not find service") ||
			strings.Contains(outStr, "No such process") {
			return nil
		}
		return fmt.Errorf("launchctl bootout failed: %s: %w", outStr, err)
	}
	return nil
}

type ServiceStatus struct {
	PID       string
	LastExit  string
	IsLoaded  bool
	IsRunning bool
}

func Print(label string) (*ServiceStatus, error) {
	dom, err := domain()
	if err != nil {
		return nil, err
	}

	target := fmt.Sprintf("%s/%s", dom, label)
	cmd := exec.Command("launchctl", "print", target)
	output, err := cmd.CombinedOutput()
	outStr := string(output)

	if err != nil {
		if strings.Contains(outStr, "Could not find service") {
			return &ServiceStatus{IsLoaded: false}, nil
		}
		return nil, fmt.Errorf("launchctl print failed: %s: %w", strings.TrimSpace(outStr), err)
	}

	status := &ServiceStatus{IsLoaded: true}

	for _, line := range strings.Split(outStr, "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "pid = ") {
			status.PID = strings.TrimPrefix(line, "pid = ")
			status.IsRunning = status.PID != "" && status.PID != "0"
		}
		if strings.HasPrefix(line, "last exit code = ") {
			status.LastExit = strings.TrimPrefix(line, "last exit code = ")
		}
	}

	return status, nil
}

func IsLoaded(label string) bool {
	status, err := Print(label)
	if err != nil {
		return false
	}
	return status.IsLoaded
}
