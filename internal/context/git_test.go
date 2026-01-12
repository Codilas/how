package context

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/Codilas/how/pkg/providers"
)

// TestIsGitRepository tests the isGitRepository function
func TestIsGitRepository(t *testing.T) {
	tests := []struct {
		name     string
		setup    func(tmpDir string) error
		expected bool
	}{
		{
			name: "git repository detected",
			setup: func(tmpDir string) error {
				// Initialize a git repository
				cmd := exec.Command("git", "init")
				cmd.Dir = tmpDir
				return cmd.Run()
			},
			expected: true,
		},
		{
			name: "non-git directory",
			setup: func(tmpDir string) error {
				// Do nothing - it's just a regular directory
				return nil
			},
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tmpDir := t.TempDir()
			if err := tt.setup(tmpDir); err != nil {
				t.Fatalf("setup failed: %v", err)
			}

			// Change to the temporary directory
			oldCwd, err := os.Getwd()
			if err != nil {
				t.Fatalf("getwd failed: %v", err)
			}
			defer os.Chdir(oldCwd)

			if err := os.Chdir(tmpDir); err != nil {
				t.Fatalf("chdir failed: %v", err)
			}

			result := isGitRepository()
			if result != tt.expected {
				t.Errorf("isGitRepository() = %v, expected %v", result, tt.expected)
			}
		})
	}
}

// TestGetGitRepository tests the getGitRepository function
func TestGetGitRepository(t *testing.T) {
	tests := []struct {
		name          string
		setup         func(tmpDir string) error
		expectedError bool
		expectedName  string
	}{
		{
			name: "valid git repository",
			setup: func(tmpDir string) error {
				cmd := exec.Command("git", "init")
				cmd.Dir = tmpDir
				return cmd.Run()
			},
			expectedError: false,
			expectedName:  filepath.Base(t.TempDir()), // Would be the temp dir name
		},
		{
			name: "non-git directory returns error",
			setup: func(tmpDir string) error {
				return nil
			},
			expectedError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tmpDir := t.TempDir()
			if err := tt.setup(tmpDir); err != nil {
				t.Fatalf("setup failed: %v", err)
			}

			oldCwd, err := os.Getwd()
			if err != nil {
				t.Fatalf("getwd failed: %v", err)
			}
			defer os.Chdir(oldCwd)

			if err := os.Chdir(tmpDir); err != nil {
				t.Fatalf("chdir failed: %v", err)
			}

			result, err := getGitRepository()
			if (err != nil) != tt.expectedError {
				t.Errorf("getGitRepository() error = %v, expectedError %v", err, tt.expectedError)
			}

			if !tt.expectedError && err == nil {
				// Verify we got a non-empty repository name
				if result == "" {
					t.Errorf("getGitRepository() returned empty string")
				}
				// Verify it's the directory name
				if result != filepath.Base(tmpDir) {
					t.Errorf("getGitRepository() = %q, expected %q", result, filepath.Base(tmpDir))
				}
			}
		})
	}
}

// TestGetGitBranch tests the getGitBranch function
func TestGetGitBranch(t *testing.T) {
	tests := []struct {
		name          string
		setup         func(tmpDir string) error
		expectedError bool
		expectedValue string
	}{
		{
			name: "get current branch",
			setup: func(tmpDir string) error {
				// Initialize git repo and create an initial commit
				cmd := exec.Command("git", "init")
				cmd.Dir = tmpDir
				if err := cmd.Run(); err != nil {
					return err
				}

				// Configure git user (required for commits)
				cmd = exec.Command("git", "config", "user.email", "test@example.com")
				cmd.Dir = tmpDir
				if err := cmd.Run(); err != nil {
					return err
				}

				cmd = exec.Command("git", "config", "user.name", "Test User")
				cmd.Dir = tmpDir
				if err := cmd.Run(); err != nil {
					return err
				}

				// Create a file and commit
				testFile := filepath.Join(tmpDir, "test.txt")
				if err := os.WriteFile(testFile, []byte("test"), 0644); err != nil {
					return err
				}

				cmd = exec.Command("git", "add", "test.txt")
				cmd.Dir = tmpDir
				if err := cmd.Run(); err != nil {
					return err
				}

				cmd = exec.Command("git", "commit", "-m", "initial commit")
				cmd.Dir = tmpDir
				return cmd.Run()
			},
			expectedError: false,
			expectedValue: "master", // or "main" depending on git config
		},
		{
			name: "non-git directory returns error",
			setup: func(tmpDir string) error {
				return nil
			},
			expectedError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tmpDir := t.TempDir()
			if err := tt.setup(tmpDir); err != nil {
				t.Fatalf("setup failed: %v", err)
			}

			oldCwd, err := os.Getwd()
			if err != nil {
				t.Fatalf("getwd failed: %v", err)
			}
			defer os.Chdir(oldCwd)

			if err := os.Chdir(tmpDir); err != nil {
				t.Fatalf("chdir failed: %v", err)
			}

			result, err := getGitBranch()
			if (err != nil) != tt.expectedError {
				t.Errorf("getGitBranch() error = %v, expectedError %v", err, tt.expectedError)
			}

			if !tt.expectedError && err == nil {
				// Branch name should be either master or main (depending on git config)
				if result != "master" && result != "main" {
					t.Errorf("getGitBranch() = %q, expected master or main", result)
				}
			}
		})
	}
}

// TestGetGitCommit tests the getGitCommit function
func TestGetGitCommit(t *testing.T) {
	tests := []struct {
		name          string
		setup         func(tmpDir string) error
		expectedError bool
		verifyFunc    func(t *testing.T, commit string)
	}{
		{
			name: "truncates long hash to 7 characters",
			setup: func(tmpDir string) error {
				if err := initGitRepoWithCommit(tmpDir); err != nil {
					return err
				}
				return nil
			},
			expectedError: false,
			verifyFunc: func(t *testing.T, commit string) {
				if len(commit) != 7 {
					t.Errorf("getGitCommit() returned %d chars, expected 7", len(commit))
				}
				// Verify it's a valid hex string
				for _, ch := range commit {
					if !((ch >= '0' && ch <= '9') || (ch >= 'a' && ch <= 'f')) {
						t.Errorf("getGitCommit() returned non-hex character: %c", ch)
					}
				}
			},
		},
		{
			name: "non-git directory returns error",
			setup: func(tmpDir string) error {
				return nil
			},
			expectedError: true,
			verifyFunc:   func(t *testing.T, commit string) {},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tmpDir := t.TempDir()
			if err := tt.setup(tmpDir); err != nil {
				t.Fatalf("setup failed: %v", err)
			}

			oldCwd, err := os.Getwd()
			if err != nil {
				t.Fatalf("getwd failed: %v", err)
			}
			defer os.Chdir(oldCwd)

			if err := os.Chdir(tmpDir); err != nil {
				t.Fatalf("chdir failed: %v", err)
			}

			result, err := getGitCommit()
			if (err != nil) != tt.expectedError {
				t.Errorf("getGitCommit() error = %v, expectedError %v", err, tt.expectedError)
			}

			if !tt.expectedError && err == nil {
				tt.verifyFunc(t, result)
			}
		})
	}
}

// TestGetGitStatus tests the getGitStatus function
func TestGetGitStatus(t *testing.T) {
	tests := []struct {
		name          string
		setup         func(tmpDir string) error
		expectedError bool
		expectedValue string
	}{
		{
			name: "clean repository",
			setup: func(tmpDir string) error {
				return initGitRepoWithCommit(tmpDir)
			},
			expectedError: false,
			expectedValue: "clean",
		},
		{
			name: "one modified file",
			setup: func(tmpDir string) error {
				if err := initGitRepoWithCommit(tmpDir); err != nil {
					return err
				}
				// Modify the test file
				testFile := filepath.Join(tmpDir, "test.txt")
				return os.WriteFile(testFile, []byte("modified content"), 0644)
			},
			expectedError: false,
			expectedValue: "1 modified",
		},
		{
			name: "one added file",
			setup: func(tmpDir string) error {
				if err := initGitRepoWithCommit(tmpDir); err != nil {
					return err
				}
				// Create a new file
				newFile := filepath.Join(tmpDir, "new.txt")
				if err := os.WriteFile(newFile, []byte("new file"), 0644); err != nil {
					return err
				}
				// Stage it
				cmd := exec.Command("git", "add", "new.txt")
				cmd.Dir = tmpDir
				return cmd.Run()
			},
			expectedError: false,
			expectedValue: "1 added",
		},
		{
			name: "one deleted file",
			setup: func(tmpDir string) error {
				if err := initGitRepoWithCommit(tmpDir); err != nil {
					return err
				}
				// Delete the test file and stage deletion
				testFile := filepath.Join(tmpDir, "test.txt")
				if err := os.Remove(testFile); err != nil {
					return err
				}
				cmd := exec.Command("git", "add", "test.txt")
				cmd.Dir = tmpDir
				return cmd.Run()
			},
			expectedError: false,
			expectedValue: "1 deleted",
		},
		{
			name: "multiple changes combined",
			setup: func(tmpDir string) error {
				if err := initGitRepoWithCommit(tmpDir); err != nil {
					return err
				}
				// Modify existing file
				testFile := filepath.Join(tmpDir, "test.txt")
				if err := os.WriteFile(testFile, []byte("modified"), 0644); err != nil {
					return err
				}
				// Add a new file and stage it
				newFile := filepath.Join(tmpDir, "new.txt")
				if err := os.WriteFile(newFile, []byte("new"), 0644); err != nil {
					return err
				}
				cmd := exec.Command("git", "add", "new.txt")
				cmd.Dir = tmpDir
				if err := cmd.Run(); err != nil {
					return err
				}
				// Create another new file and stage it
				anotherFile := filepath.Join(tmpDir, "another.txt")
				if err := os.WriteFile(anotherFile, []byte("another"), 0644); err != nil {
					return err
				}
				cmd = exec.Command("git", "add", "another.txt")
				cmd.Dir = tmpDir
				return cmd.Run()
			},
			expectedError: false,
			expectedValue: "1 modified, 2 added",
		},
		{
			name: "non-git directory returns error",
			setup: func(tmpDir string) error {
				return nil
			},
			expectedError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tmpDir := t.TempDir()
			if err := tt.setup(tmpDir); err != nil {
				t.Fatalf("setup failed: %v", err)
			}

			oldCwd, err := os.Getwd()
			if err != nil {
				t.Fatalf("getwd failed: %v", err)
			}
			defer os.Chdir(oldCwd)

			if err := os.Chdir(tmpDir); err != nil {
				t.Fatalf("chdir failed: %v", err)
			}

			result, err := getGitStatus()
			if (err != nil) != tt.expectedError {
				t.Errorf("getGitStatus() error = %v, expectedError %v", err, tt.expectedError)
			}

			if !tt.expectedError && err == nil {
				if result != tt.expectedValue {
					t.Errorf("getGitStatus() = %q, expected %q", result, tt.expectedValue)
				}
			}
		})
	}
}

// TestGetGitStatusParsing tests the parsing logic of getGitStatus with mock data
func TestGetGitStatusParsing(t *testing.T) {
	tests := []struct {
		name       string
		porcelain  string
		expectedEq bool
		expected   string
	}{
		{
			name:      "empty output means clean",
			porcelain: "",
			expected:  "clean",
		},
		{
			name:      "single modified file",
			porcelain: "M  file.txt",
			expected:  "1 modified",
		},
		{
			name:      "single added file",
			porcelain: "A  file.txt",
			expected:  "1 added",
		},
		{
			name:      "single deleted file",
			porcelain: "D  file.txt",
			expected:  "1 deleted",
		},
		{
			name:      "multiple files same status",
			porcelain: "M  file1.txt\nM  file2.txt\nM  file3.txt",
			expected:  "3 modified",
		},
		{
			name:      "mixed statuses",
			porcelain: "M  file.txt\nA  new.txt\nD  deleted.txt",
			expected:  "1 modified, 1 added, 1 deleted",
		},
		{
			name:      "line shorter than 2 chars is skipped",
			porcelain: "X\nM  file.txt",
			expected:  "1 modified",
		},
		{
			name:      "untracked files ignored",
			porcelain: "?? untracked.txt\nM  tracked.txt",
			expected:  "1 modified",
		},
		{
			name:      "multiple of each type",
			porcelain: "M  file1.txt\nM  file2.txt\nA  new1.txt\nA  new2.txt\nA  new3.txt\nD  deleted1.txt\nD  deleted2.txt\nD  deleted3.txt\nD  deleted4.txt",
			expected:  "2 modified, 3 added, 4 deleted",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Simulate parsing without actually running git
			result := parseGitStatus(tt.porcelain)
			if result != tt.expected {
				t.Errorf("parseGitStatus(%q) = %q, expected %q", tt.porcelain, result, tt.expected)
			}
		})
	}
}

// parseGitStatus is a helper function that simulates the parsing logic from getGitStatus
func parseGitStatus(porcelain string) string {
	status := strings.TrimSpace(porcelain)
	if status == "" {
		return "clean"
	}

	// Count changes
	lines := strings.Split(status, "\n")
	modified := 0
	added := 0
	deleted := 0

	for _, line := range lines {
		if len(line) >= 2 {
			switch line[0] {
			case 'M':
				modified++
			case 'A':
				added++
			case 'D':
				deleted++
			}
		}
	}

	var parts []string
	if modified > 0 {
		parts = append(parts, formatCount(modified, "modified"))
	}
	if added > 0 {
		parts = append(parts, formatCount(added, "added"))
	}
	if deleted > 0 {
		parts = append(parts, formatCount(deleted, "deleted"))
	}

	return strings.Join(parts, ", ")
}

func formatCount(count int, status string) string {
	return fmt.Sprintf("%d %s", count, status)
}

// TestGetRecentCommits tests the getRecentCommits function
func TestGetRecentCommits(t *testing.T) {
	tests := []struct {
		name          string
		count         int
		setup         func(tmpDir string) error
		expectedError bool
		verifyFunc    func(t *testing.T, commits []string)
	}{
		{
			name:  "get recent commits",
			count: 5,
			setup: func(tmpDir string) error {
				if err := initGitRepoWithCommit(tmpDir); err != nil {
					return err
				}
				// Create additional commits
				for i := 2; i <= 5; i++ {
					testFile := filepath.Join(tmpDir, "test.txt")
					content := []byte("content " + string(rune('0'+i)))
					if err := os.WriteFile(testFile, content, 0644); err != nil {
						return err
					}
					cmd := exec.Command("git", "add", "test.txt")
					cmd.Dir = tmpDir
					if err := cmd.Run(); err != nil {
						return err
					}
					cmd = exec.Command("git", "commit", "-m", "commit "+string(rune('0'+i)))
					cmd.Dir = tmpDir
					if err := cmd.Run(); err != nil {
						return err
					}
				}
				return nil
			},
			expectedError: false,
			verifyFunc: func(t *testing.T, commits []string) {
				if len(commits) == 0 {
					t.Errorf("getRecentCommits() returned empty list")
				}
				if len(commits) > 5 {
					t.Errorf("getRecentCommits() returned %d commits, expected <= 5", len(commits))
				}
				// Each commit should have hash and message
				for _, commit := range commits {
					parts := strings.SplitN(commit, " ", 2)
					if len(parts) < 2 {
						t.Errorf("commit line doesn't have hash and message: %q", commit)
					}
				}
			},
		},
		{
			name:  "non-git directory returns error",
			count: 5,
			setup: func(tmpDir string) error {
				return nil
			},
			expectedError: true,
			verifyFunc:   func(t *testing.T, commits []string) {},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tmpDir := t.TempDir()
			if err := tt.setup(tmpDir); err != nil {
				t.Fatalf("setup failed: %v", err)
			}

			oldCwd, err := os.Getwd()
			if err != nil {
				t.Fatalf("getwd failed: %v", err)
			}
			defer os.Chdir(oldCwd)

			if err := os.Chdir(tmpDir); err != nil {
				t.Fatalf("chdir failed: %v", err)
			}

			result, err := getRecentCommits(tt.count)
			if (err != nil) != tt.expectedError {
				t.Errorf("getRecentCommits() error = %v, expectedError %v", err, tt.expectedError)
			}

			if !tt.expectedError && err == nil {
				tt.verifyFunc(t, result)
			}
		})
	}
}

// TestGetGitRemote tests the getGitRemote function
func TestGetGitRemote(t *testing.T) {
	tests := []struct {
		name          string
		setup         func(tmpDir string) error
		expectedError bool
		expectedValue string
	}{
		{
			name: "get remote URL",
			setup: func(tmpDir string) error {
				if err := initGitRepoWithCommit(tmpDir); err != nil {
					return err
				}
				// Add a remote
				cmd := exec.Command("git", "remote", "add", "origin", "https://github.com/example/repo.git")
				cmd.Dir = tmpDir
				return cmd.Run()
			},
			expectedError: false,
			expectedValue: "https://github.com/example/repo.git",
		},
		{
			name: "missing remote returns error or current dir path",
			setup: func(tmpDir string) error {
				// Initialize git but don't add remote
				cmd := exec.Command("git", "init")
				cmd.Dir = tmpDir
				return cmd.Run()
			},
			expectedError: true, // git remote get-url origin will fail if no remote exists
		},
		{
			name: "non-git directory returns error",
			setup: func(tmpDir string) error {
				return nil
			},
			expectedError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tmpDir := t.TempDir()
			if err := tt.setup(tmpDir); err != nil {
				t.Fatalf("setup failed: %v", err)
			}

			oldCwd, err := os.Getwd()
			if err != nil {
				t.Fatalf("getwd failed: %v", err)
			}
			defer os.Chdir(oldCwd)

			if err := os.Chdir(tmpDir); err != nil {
				t.Fatalf("chdir failed: %v", err)
			}

			result, err := getGitRemote()
			if (err != nil) != tt.expectedError {
				t.Errorf("getGitRemote() error = %v, expectedError %v", err, tt.expectedError)
			}

			if !tt.expectedError && err == nil {
				if result != tt.expectedValue {
					t.Errorf("getGitRemote() = %q, expected %q", result, tt.expectedValue)
				}
			}
		})
	}
}

// TestGetGitContext tests the getGitContext orchestrator function
func TestGetGitContext(t *testing.T) {
	tests := []struct {
		name          string
		setup         func(tmpDir string) error
		expectedError bool
		expectedNil   bool
		verifyFunc    func(t *testing.T, ctx *providers.GitContext)
	}{
		{
			name: "non-git directory returns nil context",
			setup: func(tmpDir string) error {
				return nil
			},
			expectedError: false,
			expectedNil:   true,
			verifyFunc:    func(t *testing.T, ctx *providers.GitContext) {},
		},
		{
			name: "git repository returns aggregated context",
			setup: func(tmpDir string) error {
				if err := initGitRepoWithCommit(tmpDir); err != nil {
					return err
				}
				// Add remote
				cmd := exec.Command("git", "remote", "add", "origin", "https://github.com/test/repo.git")
				cmd.Dir = tmpDir
				return cmd.Run()
			},
			expectedError: false,
			expectedNil:   false,
			verifyFunc: func(t *testing.T, ctx *providers.GitContext) {
				if ctx == nil {
					t.Errorf("getGitContext() returned nil context for git repo")
					return
				}
				// Verify fields are populated
				if ctx.Repository == "" {
					t.Errorf("Repository field is empty")
				}
				if ctx.Branch == "" {
					t.Errorf("Branch field is empty")
				}
				if ctx.CommitHash == "" {
					t.Errorf("CommitHash field is empty")
				}
				if ctx.Status == "" {
					t.Errorf("Status field is empty")
				}
				// RecentCommits should have at least one commit
				if len(ctx.RecentCommits) == 0 {
					t.Errorf("RecentCommits is empty")
				}
				if ctx.RemoteURL == "" {
					t.Errorf("RemoteURL field is empty")
				}
			},
		},
		{
			name: "git repository with modifications",
			setup: func(tmpDir string) error {
				if err := initGitRepoWithCommit(tmpDir); err != nil {
					return err
				}
				// Modify a file
				testFile := filepath.Join(tmpDir, "test.txt")
				return os.WriteFile(testFile, []byte("modified"), 0644)
			},
			expectedError: false,
			expectedNil:   false,
			verifyFunc: func(t *testing.T, ctx *providers.GitContext) {
				if ctx == nil {
					t.Errorf("getGitContext() returned nil context for git repo")
					return
				}
				// Should show modified status, not clean
				if ctx.Status != "1 modified" {
					t.Errorf("Status = %q, expected '1 modified'", ctx.Status)
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tmpDir := t.TempDir()
			if err := tt.setup(tmpDir); err != nil {
				t.Fatalf("setup failed: %v", err)
			}

			oldCwd, err := os.Getwd()
			if err != nil {
				t.Fatalf("getwd failed: %v", err)
			}
			defer os.Chdir(oldCwd)

			if err := os.Chdir(tmpDir); err != nil {
				t.Fatalf("chdir failed: %v", err)
			}

			result, err := getGitContext()
			if (err != nil) != tt.expectedError {
				t.Errorf("getGitContext() error = %v, expectedError %v", err, tt.expectedError)
			}

			if tt.expectedNil {
				if result != nil {
					t.Errorf("getGitContext() returned non-nil context, expected nil")
				}
			} else {
				if result == nil {
					t.Errorf("getGitContext() returned nil context, expected non-nil")
				} else {
					tt.verifyFunc(t, result)
				}
			}
		})
	}
}

// Helper function to initialize a git repository with one commit
func initGitRepoWithCommit(tmpDir string) error {
	// Initialize git repo
	cmd := exec.Command("git", "init")
	cmd.Dir = tmpDir
	if err := cmd.Run(); err != nil {
		return err
	}

	// Configure git user
	cmd = exec.Command("git", "config", "user.email", "test@example.com")
	cmd.Dir = tmpDir
	if err := cmd.Run(); err != nil {
		return err
	}

	cmd = exec.Command("git", "config", "user.name", "Test User")
	cmd.Dir = tmpDir
	if err := cmd.Run(); err != nil {
		return err
	}

	// Create a file and commit
	testFile := filepath.Join(tmpDir, "test.txt")
	if err := os.WriteFile(testFile, []byte("test content"), 0644); err != nil {
		return err
	}

	cmd = exec.Command("git", "add", "test.txt")
	cmd.Dir = tmpDir
	if err := cmd.Run(); err != nil {
		return err
	}

	cmd = exec.Command("git", "commit", "-m", "initial commit")
	cmd.Dir = tmpDir
	return cmd.Run()
}
