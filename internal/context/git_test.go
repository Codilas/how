package context

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

// setupTestGitRepo creates a temporary git repository with an initial commit
func setupTestGitRepo(t *testing.T) string {
	tempDir := t.TempDir()

	// Initialize git repository
	cmd := exec.Command("git", "init")
	cmd.Dir = tempDir
	if err := cmd.Run(); err != nil {
		t.Fatalf("failed to initialize git repo: %v", err)
	}

	// Configure git user
	configEmail := exec.Command("git", "config", "user.email", "test@example.com")
	configEmail.Dir = tempDir
	if err := configEmail.Run(); err != nil {
		t.Fatalf("failed to configure git email: %v", err)
	}

	configName := exec.Command("git", "config", "user.name", "Test User")
	configName.Dir = tempDir
	if err := configName.Run(); err != nil {
		t.Fatalf("failed to configure git user name: %v", err)
	}

	// Create an initial commit
	readmeFile := filepath.Join(tempDir, "README.md")
	if err := os.WriteFile(readmeFile, []byte("# Test Repo\n"), 0644); err != nil {
		t.Fatalf("failed to create README file: %v", err)
	}

	addCmd := exec.Command("git", "add", "README.md")
	addCmd.Dir = tempDir
	if err := addCmd.Run(); err != nil {
		t.Fatalf("failed to add file to git: %v", err)
	}

	commitCmd := exec.Command("git", "commit", "-m", "Initial commit")
	commitCmd.Dir = tempDir
	if err := commitCmd.Run(); err != nil {
		t.Fatalf("failed to create initial commit: %v", err)
	}

	return tempDir
}

func TestIsGitRepository(t *testing.T) {
	// Save original directory and restore after test
	origDir, err := os.Getwd()
	if err != nil {
		t.Fatalf("failed to get current directory: %v", err)
	}
	defer os.Chdir(origDir)

	tests := []struct {
		name      string
		setupFunc func(t *testing.T) string
		want      bool
	}{
		{
			name:      "valid git repository",
			setupFunc: setupTestGitRepo,
			want:      true,
		},
		{
			name: "non-git directory",
			setupFunc: func(t *testing.T) string {
				return t.TempDir()
			},
			want: false,
		},
		{
			name: "directory with .git file instead of directory",
			setupFunc: func(t *testing.T) string {
				tempDir := t.TempDir()
				gitFile := filepath.Join(tempDir, ".git")
				if err := os.WriteFile(gitFile, []byte("gitdir: /some/path\n"), 0644); err != nil {
					t.Fatalf("failed to create .git file: %v", err)
				}
				return tempDir
			},
			want: false,
		},
		{
			name: "invalid path",
			setupFunc: func(t *testing.T) string {
				return "/nonexistent/directory/path/that/should/not/exist"
			},
			want: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			testDir := tt.setupFunc(t)

			if err := os.Chdir(testDir); err != nil {
				t.Fatalf("failed to change directory to %s: %v", testDir, err)
			}

			got := isGitRepository()
			if got != tt.want {
				t.Errorf("isGitRepository() = %v, want %v", got, tt.want)
			}
		})
	}
}
