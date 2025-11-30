package git

import (
	"fmt"
	"os/exec"
	"strings"
)

// CommandError wraps git command errors
type CommandError struct {
	Cmd    string
	Stderr string
	Err    error
}

func (e CommandError) Error() string {
	if e.Stderr != "" {
		return fmt.Sprintf("git %s failed: %s", e.Cmd, e.Stderr)
	}
	return fmt.Sprintf("git %s failed: %v", e.Cmd, e.Err)
}

// IsAvailable checks if git is in PATH
func IsAvailable() error {
	if _, err := exec.LookPath("git"); err != nil {
		return fmt.Errorf("git not found in PATH: %w", err)
	}
	return nil
}

// DetectDefaultBranch returns main, master, or current branch
func DetectDefaultBranch() (string, error) {
	if exists, _ := branchExists("main"); exists {
		return "main", nil
	}
	if exists, _ := branchExists("master"); exists {
		return "master", nil
	}
	current, err := CurrentBranch()
	if err != nil || current == "" {
		return "", fmt.Errorf("could not detect default branch")
	}
	return current, nil
}

// BranchExists checks if a branch exists
func branchExists(branch string) (bool, error) {
	cmd := exec.Command("git", "show-ref", "--verify", "--quiet", "refs/heads/"+branch)
	return cmd.Run() == nil, nil
}

// CurrentBranch returns the current branch name
func CurrentBranch() (string, error) {
	cmd := exec.Command("git", "rev-parse", "--abbrev-ref", "HEAD")
	output, err := cmd.CombinedOutput()
	if err != nil {
		return "", CommandError{Cmd: "rev-parse", Stderr: string(output), Err: err}
	}
	return strings.TrimSpace(string(output)), nil
}

// Fetch fetches from remote with tags
func Fetch() error {
	cmd := exec.Command("git", "fetch", "--no-recurse-submodules", "--tags")
	if err := cmd.Run(); err != nil {
		output, _ := cmd.CombinedOutput()
		return CommandError{Cmd: "fetch", Stderr: string(output), Err: err}
	}
	return nil
}

// Checkout switches to a branch
func Checkout(branch string) error {
	cmd := exec.Command("git", "checkout", branch)
	if err := cmd.Run(); err != nil {
		return CommandError{Cmd: "checkout " + branch, Err: err}
	}
	return nil
}

// CheckoutBranchCreate creates and switches to a branch
func CheckoutBranchCreate(branch string) error {
	cmd := exec.Command("git", "checkout", "-b", branch)
	if err := cmd.Run(); err != nil {
		return CommandError{Cmd: "checkout -b " + branch, Err: err}
	}
	return nil
}

// Pull pulls from origin for a branch
func Pull(branch string) error {
	cmd := exec.Command("git", "pull", "origin", branch)
	if err := cmd.Run(); err != nil {
		return CommandError{Cmd: "pull origin " + branch, Err: err}
	}
	return nil
}

// Add stages all changes
func Add() error {
	cmd := exec.Command("git", "add", ".")
	if err := cmd.Run(); err != nil {
		output, _ := cmd.CombinedOutput()
		return CommandError{Cmd: "add", Stderr: string(output), Err: err}
	}
	return nil
}

// Commit commits with a message
func Commit(msg string) error {
	cmd := exec.Command("git", "commit", "-m", msg)
	if err := cmd.Run(); err != nil {
		return CommandError{Cmd: "commit", Err: err}
	}
	return nil
}

// Merge merges a branch into the current branch
func Merge(branch string) error {
	cmd := exec.Command("git", "merge", branch, "--no-edit")
	if err := cmd.Run(); err != nil {
		return CommandError{Cmd: "merge " + branch, Err: err}
	}
	return nil
}

// Push pushes a branch with upstream
func Push(branch string) error {
	cmd := exec.Command("git", "push", "--set-upstream", "origin", branch)
	if err := cmd.Run(); err != nil {
		output, _ := cmd.CombinedOutput()
		return CommandError{Cmd: "push", Stderr: string(output), Err: err}
	}
	return nil
}
