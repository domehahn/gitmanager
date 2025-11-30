# Gitmgr

A unified, powerful Go CLI tool for git workflow management and repository operations. Commit, push, create PRs, and delete repositories with a single command.

## Features

- 🚀 Fast compiled Go binary (vs. bash script)
- 📦 Cross-platform (Windows, macOS, Linux)
- 🔀 Automatic branch detection and creation
- 💬 Single-command commit, push, and PR creation
- 🔄 Automatic merging with default branch
- 🔗 Optional GitHub PR creation with `gh` CLI
- ✏️ Support for draft PRs
- 🗑️ Repository deletion with local cleanup
- 📋 Detailed progress output
- 🎯 Unified single-command interface

## Installation

### Prerequisites

- **git** (required)
- **Go 1.21+** (for building from source)
- **gh CLI** (optional, for PR and delete operations) - [Install gh](https://cli.github.com)

### From Source

```bash
git clone https://github.com/your-username/gitmgr.git
cd gitmgr
make install
```

Or manually:

```bash
git clone https://github.com/your-username/gitmgr.git
cd gitmgr
go build -o gitmgr ./cmd
sudo mv gitmgr /usr/local/bin/gitmgr
sudo chmod +x /usr/local/bin/gitmgr
```

## Usage

### Commit & Push Workflow

**Quick commit on current branch:**
```bash
gitmgr "fix typo"
```

**Create feature branch and commit:**
```bash
gitmgr "add new feature" my-feature-branch
```

**Create PR automatically:**
```bash
gitmgr "ready for review" my-feature-branch -pr
```

**Create draft PR:**
```bash
gitmgr "WIP feature" my-feature-branch -pr -draft
```

### Delete Repository

**Delete current repository (prompts for confirmation):**
```bash
gitmgr delete -current
```

**Delete and remove local directory:**
```bash
gitmgr delete -current -local -confirm
```

**Delete specific repository:**
```bash
gitmgr delete -owner my-org -repo my-repo -confirm
```

## Command Reference

### Main Syntax

```
gitmgr <command> [options]
```

### Sync Command (Commit & Push)

**Shorthand (recommended):**
```bash
gitmgr "commit message" [branch-name] [flags]
```

**Explicit:**
```bash
gitmgr sync "commit message" [branch-name] [flags]
```

**Flags:**
- `-pr` — Create pull request after pushing
- `-draft` — Create PR as draft (requires `-pr`)

**What it does:**
1. Detects default branch (main/master)
2. Fetches latest changes
3. Switches to default branch and pulls
4. Creates/switches to feature branch (if provided)
5. Stages all changes
6. Commits with your message
7. Merges default branch into feature branch
8. Pushes to origin
9. Creates PR (if `-pr` flag used)

### Delete Command

**Syntax:**
```bash
gitmgr delete [options]
```

**Options:**
- `-current` — Delete current repository
- `-owner string` — Repository owner/org
- `-repo string` — Repository name
- `-confirm` — Skip confirmation prompt
- `-local` — Delete local directory too (only with `-current`)

**Examples:**
```bash
gitmgr delete -current                          # Delete with confirmation
gitmgr delete -current -confirm                 # Delete without confirmation
gitmgr delete -current -local -confirm          # Delete + remove local dir
gitmgr delete -owner my-org -repo my-repo      # Delete specific repo
gitmgr delete -owner my-org -repo my-repo -confirm
```

## Examples

### Development Workflow

```bash
# Start working on a feature
gitmgr "init login flow" auth-feature

# Make changes, then update
gitmgr "add login form" auth-feature

# Ready for review?
gitmgr "review ready" auth-feature -pr

# WIP? Create draft PR
gitmgr "WIP: styling" auth-feature -pr -draft
```

### Repository Management

```bash
# Test/throwaway repo? Delete it
gitmgr delete -current -local -confirm

# Delete from another location
gitmgr delete -owner my-org -repo test-repo -confirm
```

## Project Structure

```
gitmgr/
├── cmd/
│   └── main.go              # CLI entry point
├── internal/
│   ├── git/
│   │   └── git.go           # Git operations
│   ├── pr/
│   │   └── pr.go            # GitHub PR operations
│   └── repo/
│       └── repo.go          # Repository management
├── go.mod                   # Go module definition
├── Makefile                 # Build & development tasks
├── .gitignore               # Git ignore rules
├── .github/workflows/
│   └── test.yml             # CI/CD pipeline
└── README.md
```

### Internal Modules

#### `internal/git/git.go`
Git operations for commits, pushes, branching:
- `IsAvailable()` — Check if git is installed
- `DetectDefaultBranch()` — Find main/master branch
- `CurrentBranch()` — Get current branch name
- `Fetch()`, `Checkout()`, `Pull()`, `Add()`, `Commit()`, `Merge()`, `Push()`

#### `internal/pr/pr.go`
GitHub PR integration:
- `IsAvailable()` — Check if gh CLI is installed
- `Create()` — Create pull request with options
- `CreateFromCommit()` — Create PR from commit message

#### `internal/repo/repo.go`
Repository management:
- `Delete()` — Delete repository by owner/name
- `DeleteFromCurrent()` — Delete current repository
- `GetInfo()` — Get repository information

## Development

### Build

```bash
make build
```

### Install

```bash
make install
```

### Test

```bash
make test
```

### Format Code

```bash
make fmt
```

### Run Linter

```bash
make lint
```

### Show Examples

```bash
make run
```

## Troubleshooting

### "git not found in PATH"

Ensure git is installed:
```bash
which git
```

### "gh CLI not found" (when using -pr or delete)

Install gh CLI:

**macOS:**
```bash
brew install gh
```

**Linux:**
```bash
curl -fsSLo ~/gh.deb https://github.com/cli/cli/releases/download/v2.x.x/gh_2.x.x_linux_amd64.deb
sudo dpkg -i ~/gh.deb
```

Then authenticate:
```bash
gh auth login
```

### Merge conflicts

If merge conflicts occur, resolve manually:
```bash
# View conflicts
git status

# After resolving
git add .
git commit -m "resolve merge conflicts"
git push
```

### Push authentication failed

Ensure you have:
- Valid SSH keys: `ssh -T git@github.com`
- Or GitHub token configured: `gh auth login`

## Command Name

**Why "Gitmgr"?**
- **Git** - Version control operations
- **mgr** - Manager (concise abbreviation for management)

Short, memorable, and clearly indicates it manages git workflows and repositories.

## License

MIT License - see LICENSE file for details

## Contributing

Contributions welcome! Feel free to submit Pull Requests.

## Related Tools

- **git-flow** — Complex branching model
- **hub** — GitHub-specific git commands
- **gh** — Official GitHub CLI

Gitmgr is simpler and focuses on streamlined single-command workflows for both git operations and repository management.
