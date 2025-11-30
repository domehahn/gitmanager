package repo

import (
	"fmt"
	"os"
	"os/exec"
	"strings"
)

// DeleteOptions holds options for repository deletion
type DeleteOptions struct {
	Owner    string // GitHub owner/org
	Name     string // Repository name
	Confirm  bool   // Skip confirmation prompt
	Local    bool   // Also delete local directory
}

// IsAvailable checks if gh CLI is installed
func IsAvailable() bool {
	_, err := exec.LookPath("gh")
	return err == nil
}

// Delete deletes a repository on GitHub
func Delete(opts DeleteOptions) error {
	if !IsAvailable() {
		return fmt.Errorf("gh CLI not found in PATH; install it from https://cli.github.com")
	}

	if opts.Owner == "" || opts.Name == "" {
		return fmt.Errorf("owner and repository name are required")
	}

	repoPath := fmt.Sprintf("%s/%s", opts.Owner, opts.Name)

	// Build gh command
	args := []string{"repo", "delete", repoPath}

	if opts.Confirm {
		args = append(args, "--confirm")
	}

	fmt.Printf("🗑️  Deleting repository: %s\n", repoPath)

	cmd := exec.Command("gh", args...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.Stdin = os.Stdin

	if err := cmd.Run(); err != nil {
		return fmt.Errorf("failed to delete repository: %w", err)
	}

	fmt.Printf("✅ Repository deleted: %s\n", repoPath)
	return nil
}

// DeleteFromCurrent deletes the repository associated with the current git directory
func DeleteFromCurrent(confirm, deleteLocal bool) error {
	if !IsAvailable() {
		return fmt.Errorf("gh CLI not found in PATH; install it from https://cli.github.com")
	}

	// Get current repository info from gh
	cmd := exec.Command("gh", "repo", "view", "--json", "nameWithOwner", "-q", ".nameWithOwner")
	output, err := cmd.CombinedOutput()
	if err != nil {
		return fmt.Errorf("could not determine current repository (are you in a git repo?): %w", err)
	}

	repoPath := strings.TrimSpace(string(output))
	if repoPath == "" {
		return fmt.Errorf("could not determine current repository")
	}

	parts := strings.Split(repoPath, "/")
	if len(parts) != 2 {
		return fmt.Errorf("invalid repository path: %s", repoPath)
	}

	fmt.Printf("🗑️  Deleting repository: %s\n", repoPath)

	// Delete on GitHub
	deleteArgs := []string{"repo", "delete", repoPath}
	if confirm {
		deleteArgs = append(deleteArgs, "--confirm")
	}

	cmd = exec.Command("gh", deleteArgs...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.Stdin = os.Stdin

	if err := cmd.Run(); err != nil {
		return fmt.Errorf("failed to delete repository: %w", err)
	}

	fmt.Printf("✅ Repository deleted: %s\n", repoPath)

	// Optionally delete local directory
	if deleteLocal {
		// Get current working directory
		cwd, err := os.Getwd()
		if err != nil {
			fmt.Printf("⚠️  Could not determine current directory: %v\n", err)
			return nil
		}

		fmt.Printf("🗑️  Deleting local directory: %s\n", cwd)

		// Delete directory
		if err := os.RemoveAll(cwd); err != nil {
			fmt.Printf("⚠️  Could not delete local directory: %v\n", err)
			return nil
		}

		fmt.Printf("✅ Local directory deleted: %s\n", cwd)
	}

	return nil
}

// GetInfo retrieves information about a repository
func GetInfo(owner, name string) error {
	if !IsAvailable() {
		return fmt.Errorf("gh CLI not found in PATH; install it from https://cli.github.com")
	}

	repoPath := fmt.Sprintf("%s/%s", owner, name)

	cmd := exec.Command("gh", "repo", "view", repoPath, "--json", "name,description,url,visibility")
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	return cmd.Run()
}
