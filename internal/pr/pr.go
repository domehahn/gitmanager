package pr

import (
	"fmt"
	"os"
	"os/exec"
	"strings"
)

// CreateOptions holds options for PR creation
type CreateOptions struct {
	Branch      string
	Title       string
	Description string
	Draft       bool
}

// IsAvailable checks if gh CLI is installed
func IsAvailable() bool {
	_, err := exec.LookPath("gh")
	return err == nil
}

// Create creates a pull request using gh CLI
func Create(opts CreateOptions) error {
	if !IsAvailable() {
		return fmt.Errorf("gh CLI not found in PATH; install it from https://cli.github.com")
	}

	args := []string{"pr", "create", "--head", opts.Branch}

	if opts.Title != "" {
		args = append(args, "--title", opts.Title)
	}

	if opts.Description != "" {
		args = append(args, "--body", opts.Description)
	}

	if opts.Draft {
		args = append(args, "--draft")
	}

	cmd := exec.Command("gh", args...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.Stdin = os.Stdin

	if err := cmd.Run(); err != nil {
		return fmt.Errorf("failed to create PR: %w", err)
	}

	return nil
}

// GetDefaultBranch returns the default branch of the remote repository
func GetDefaultBranch() (string, error) {
	cmd := exec.Command("gh", "repo", "view", "--json", "defaultBranchRef", "-q", ".defaultBranchRef.name")
	output, err := cmd.CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("failed to get default branch: %w", err)
	}
	return strings.TrimSpace(string(output)), nil
}

// CreateFromCommit creates a PR using the commit message as title
func CreateFromCommit(branch, commitMsg string) error {
	opts := CreateOptions{
		Branch: branch,
		Title:  commitMsg,
	}
	return Create(opts)
}
