package aws

import (
	"fmt"
	"os"
	"syscall"
)

func SpawnShellWithProfile(p *Profile, sessionCreds *SessionCredentials) error {
	shell := os.Getenv("SHELL")
	if shell == "" {
		shell = "/bin/bash"
	}

	env := os.Environ()

	// Filter out existing AWS credentials to avoid confusion/leaking
	var newEnv []string
	for _, e := range env {
		// Keep everything except AWS_ related vars that might conflict
		// Actually, we should probably keep them but override them.
		newEnv = append(newEnv, e)
	}

	// Set AWS Profile
	newEnv = append(newEnv, fmt.Sprintf("AWS_PROFILE=%s", p.Name))

	// If we have session credentials (MFA), set them explicitly
	// This overrides the profile settings for tools that respect env vars over profile
	if sessionCreds != nil {
		newEnv = append(newEnv, fmt.Sprintf("AWS_ACCESS_KEY_ID=%s", sessionCreds.AccessKeyID))
		newEnv = append(newEnv, fmt.Sprintf("AWS_SECRET_ACCESS_KEY=%s", sessionCreds.SecretAccessKey))
		newEnv = append(newEnv, fmt.Sprintf("AWS_SESSION_TOKEN=%s", sessionCreds.SessionToken))
		// also set AWS_SECURITY_TOKEN for legacy support if needed, but SESSION_TOKEN is standard
	}

	// Prepare command
	// We exec into the shell proper, replacing the current process
	// This is "cleaner" than a subprocess, similar to how `su` works.

	argv := []string{shell}

	// Ensure we are in the right directory (should be inherited, but good to be explicit if needed)
	// wd, _ := os.Getwd()

	if err := syscall.Exec(shell, argv, newEnv); err != nil {
		return fmt.Errorf("failed to exec shell: %w", err)
	}

	// unique to exec: if successful, this code is never reached.
	return nil
}
