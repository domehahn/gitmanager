package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/your-username/gitfast/internal/git"
	"github.com/your-username/gitfast/internal/pr"
	"github.com/your-username/gitfast/internal/repo"
)

func main() {
	if len(os.Args) < 2 {
		printUsage()
		os.Exit(1)
	}

	command := os.Args[1]

	// Handle subcommands
	switch command {
	case "sync":
		syncCmd(os.Args[2:])
	case "delete", "rm":
		deleteCmd(os.Args[2:])
	case "help", "-h", "--help":
		printUsage()
	default:
		// Legacy support: treat first arg as commit message if it doesn't start with -
		if len(command) > 0 && command[0] != '-' && command != "delete" && command != "rm" {
			syncCmd(os.Args[1:])
		} else {
			fmt.Fprintf(os.Stderr, "❌ Unknown command: %s\n\n", command)
			printUsage()
			os.Exit(1)
		}
	}
}

func printUsage() {
	fmt.Fprintf(os.Stderr, `Gitmgr — Git & Repository Management CLI

Usage: gitmgr <command> [options]

Commands:
  sync              Commit, push, and optionally create PR (default if no command)
  delete            Delete a GitHub repository
  help              Show this help message

Sync Examples (commit & push workflow):
  gitmgr sync "commit message"
  gitmgr sync "fix bug" my-feature-branch
  gitmgr sync "feature" my-branch -pr
  gitmgr sync "WIP" my-branch -pr -draft
  gitmgr "commit message"           # shorthand (no 'sync' needed)

Delete Examples (repository deletion):
  gitmgr delete -current
  gitmgr delete -current -confirm
  gitmgr delete -current -local -confirm
  gitmgr delete -owner my-org -repo my-repo

For more help:
  gitmgr sync -h
  gitmgr delete -h

Requirements:
  - git must be installed and in PATH
  - For PR & delete: gh CLI must be installed (https://cli.github.com)

`)
}

func syncCmd(args []string) {
	fs := flag.NewFlagSet("sync", flag.ExitOnError)
	prFlag := fs.Bool("pr", false, "Create a pull request after pushing")
	draftFlag := fs.Bool("draft", false, "Create PR as draft (only with -pr)")

	fs.Usage = func() {
		fmt.Fprintf(os.Stderr, `Commit, push, and optionally create a pull request

Usage: gitmgr sync "commit message" [branch-name] [options]
       gitmgr "commit message" [branch-name] [options]

Arguments:
  commit message    Commit message (required)
  branch-name       Feature branch name (optional, uses default if not provided)

Flags:
  -pr               Create a pull request after pushing (requires gh CLI)
  -draft            Create PR as draft (only with -pr)

Examples:
  gitmgr sync "fix typo"
  gitmgr "add feature" my-feature
  gitmgr "ready for review" my-feature -pr
  gitmgr "WIP" my-feature -pr -draft

`)
	}

	fs.Parse(args)
	args = fs.Args()

	if len(args) < 1 {
		fmt.Fprintf(os.Stderr, "❌ Commit message required\n\n")
		fs.Usage()
		os.Exit(1)
	}

	commitMsg := args[0]
	var branchName string

	// Parse branch name from remaining args
	if len(args) > 1 {
		branchName = args[1]
	}

	// Validate git is available
	if err := git.IsAvailable(); err != nil {
		fmt.Fprintf(os.Stderr, "✗ %v\n", err)
		os.Exit(1)
	}

	// Detect default branch
	defaultBranch, err := git.DetectDefaultBranch()
	if err != nil {
		fmt.Fprintf(os.Stderr, "✗ %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("🔍 Default branch detected: %s\n", defaultBranch)

	// Fetch and update default branch
	fmt.Println("🔄 Fetching...")
	if err := git.Fetch(); err != nil {
		fmt.Printf("⚠️  Fetch warning: %v\n", err)
	}

	fmt.Printf("🔄 Checking out %s...\n", defaultBranch)
	if err := git.Checkout(defaultBranch); err != nil {
		fmt.Printf("✗ Failed to checkout %s; continuing on current branch.\n", defaultBranch)
	} else {
		if err := git.Pull(defaultBranch); err != nil {
			fmt.Println("⚠️  Pull may have failed or nothing to pull.")
		}
	}

	// Create or switch to provided branch
	if branchName != "" {
		fmt.Printf("🌿 Creating/switching to branch: %s\n", branchName)
		if err := git.CheckoutBranchCreate(branchName); err != nil {
			fmt.Println("ℹ️  Branch creation failed; trying to checkout existing branch...")
			if err := git.Checkout(branchName); err != nil {
				fmt.Printf("✗ Could not switch to branch %s. Aborting.\n", branchName)
				os.Exit(1)
			}
		}
	} else {
		current, _ := git.CurrentBranch()
		fmt.Printf("ℹ️  No branch name given; operating on current branch: %s\n", current)
	}

	// Stage all changes
	fmt.Println("➕ Staging all changes...")
	if err := git.Add(); err != nil {
		fmt.Printf("⚠️  git add warning: %v\n", err)
	}

	// Commit
	fmt.Printf("💬 Committing: %s\n", commitMsg)
	if err := git.Commit(commitMsg); err != nil {
		fmt.Println("ℹ️  No changes to commit or commit failed; continuing...")
	}

	// Determine active branch
	activeBranch, _ := git.CurrentBranch()
	fmt.Printf("📌 Active branch: %s\n", activeBranch)

	// Merge default branch into active branch if different
	if activeBranch != defaultBranch {
		fmt.Printf("🔀 Merging %s → %s\n", defaultBranch, activeBranch)
		if err := git.Merge(defaultBranch); err != nil {
			fmt.Println("⚠️  Merge returned non-zero status; resolve conflicts manually if any.")
		}
	}

	// Push with upstream
	fmt.Printf("📤 Pushing branch %s to origin...\n", activeBranch)
	if err := git.Push(activeBranch); err != nil {
		fmt.Fprintf(os.Stderr, "✗ Push failed; check remote, authentication or branch permissions.\n")
		os.Exit(1)
	}

	// Create PR if requested
	if *prFlag {
		fmt.Println("🔗 Creating pull request...")

		if !pr.IsAvailable() {
			fmt.Fprintf(os.Stderr, "✗ gh CLI not found; install from https://cli.github.com\n")
			os.Exit(1)
		}

		opts := pr.CreateOptions{
			Branch:      activeBranch,
			Title:       commitMsg,
			Description: fmt.Sprintf("Auto-created by gitmgr from branch `%s`", activeBranch),
			Draft:       *draftFlag,
		}

		if err := pr.Create(opts); err != nil {
			fmt.Fprintf(os.Stderr, "✗ %v\n", err)
			os.Exit(1)
		}

		fmt.Printf("✅ Pull request created successfully!\n")
	}

	fmt.Println("✅ Done!")
}

func deleteCmd(args []string) {
	fs := flag.NewFlagSet("delete", flag.ExitOnError)
	current := fs.Bool("current", false, "Delete current repository")
	owner := fs.String("owner", "", "Repository owner/org (use with -repo)")
	repoName := fs.String("repo", "", "Repository name (use with -owner)")
	confirm := fs.Bool("confirm", false, "Skip confirmation prompt")
	deleteLocal := fs.Bool("local", false, "Also delete local directory (only with -current)")

	fs.Usage = func() {
		fmt.Fprintf(os.Stderr, `Delete a GitHub repository

Usage: gitmgr delete [options]

Options:
  -current          Delete the repository of the current git directory
  -owner string     Repository owner/org (required if not using -current)
  -repo string      Repository name (required if not using -current)
  -confirm          Skip confirmation prompt (dangerous!)
  -local            Also delete local directory (only with -current)

Examples:
  gitmgr delete -current
  gitmgr delete -current -confirm
  gitmgr delete -current -local -confirm
  gitmgr delete -owner my-org -repo my-repo
  gitmgr delete -owner my-org -repo my-repo -confirm

Requirements:
  - gh CLI must be installed (https://cli.github.com)
  - gh must be authenticated (run: gh auth login)

`)
	}

	fs.Parse(args)

	if *current {
		// Delete current repository
		if err := repo.DeleteFromCurrent(*confirm, *deleteLocal); err != nil {
			fmt.Fprintf(os.Stderr, "❌ %v\n", err)
			os.Exit(1)
		}
		fmt.Println("✅ Done!")
	} else if *owner != "" && *repoName != "" {
		// Delete specified repository
		opts := repo.DeleteOptions{
			Owner:   *owner,
			Name:    *repoName,
			Confirm: *confirm,
		}
		if err := repo.Delete(opts); err != nil {
			fmt.Fprintf(os.Stderr, "❌ %v\n", err)
			os.Exit(1)
		}
		fmt.Println("✅ Done!")
	} else {
		fmt.Fprintf(os.Stderr, "❌ Either use -current or provide -owner and -repo\n\n")
		fs.Usage()
		os.Exit(1)
	}
}
