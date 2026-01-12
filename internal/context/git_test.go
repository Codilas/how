package context

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

// initGitRepo is a helper function to initialize a git repository in a directory
func initGitRepo(t *testing.T, dir string) {
	t.Helper()
	cmd := exec.Command("git", "init")
	cmd.Dir = dir
	if err := cmd.Run(); err != nil {
		t.Fatalf("failed to initialize git repository: %v", err)
	}
}

// TestGetGitRepository tests the getGitRepository function with various scenarios
func TestGetGitRepository(t *testing.T) {
	tests := []struct {
		name        string
		setupFunc   func(t *testing.T, dir string) string // returns repo directory path
		expectedRepo string
		expectError bool
	}{
		{
			name: "standard repository name extraction",
			setupFunc: func(t *testing.T, dir string) string {
				repoDir := filepath.Join(dir, "test-repo")
				if err := os.Mkdir(repoDir, 0755); err != nil {
					t.Fatalf("failed to create test directory: %v", err)
				}
				initGitRepo(t, repoDir)
				return repoDir
			},
			expectedRepo: "test-repo",
			expectError:  false,
		},
		{
			name: "repository name with hyphens",
			setupFunc: func(t *testing.T, dir string) string {
				repoDir := filepath.Join(dir, "my-project-name")
				if err := os.Mkdir(repoDir, 0755); err != nil {
					t.Fatalf("failed to create test directory: %v", err)
				}
				initGitRepo(t, repoDir)
				return repoDir
			},
			expectedRepo: "my-project-name",
			expectError:  false,
		},
		{
			name: "repository name with underscores",
			setupFunc: func(t *testing.T, dir string) string {
				repoDir := filepath.Join(dir, "my_project_name")
				if err := os.Mkdir(repoDir, 0755); err != nil {
					t.Fatalf("failed to create test directory: %v", err)
				}
				initGitRepo(t, repoDir)
				return repoDir
			},
			expectedRepo: "my_project_name",
			expectError:  false,
		},
		{
			name: "repository name with mixed special characters",
			setupFunc: func(t *testing.T, dir string) string {
				repoDir := filepath.Join(dir, "my_project-name")
				if err := os.Mkdir(repoDir, 0755); err != nil {
					t.Fatalf("failed to create test directory: %v", err)
				}
				initGitRepo(t, repoDir)
				return repoDir
			},
			expectedRepo: "my_project-name",
			expectError:  false,
		},
		{
			name: "nested path at 3+ levels deep",
			setupFunc: func(t *testing.T, dir string) string {
				nestedPath := filepath.Join(dir, "level1", "level2", "repo-name")
				if err := os.MkdirAll(nestedPath, 0755); err != nil {
					t.Fatalf("failed to create nested directory: %v", err)
				}
				initGitRepo(t, nestedPath)
				return nestedPath
			},
			expectedRepo: "repo-name",
			expectError:  false,
		},
		{
			name: "non-git directory error case",
			setupFunc: func(t *testing.T, dir string) string {
				repoDir := filepath.Join(dir, "non-git-dir")
				if err := os.Mkdir(repoDir, 0755); err != nil {
					t.Fatalf("failed to create test directory: %v", err)
				}
				return repoDir
			},
			expectedRepo: "",
			expectError:  true,
		},
		{
			name: "empty path edge case",
			setupFunc: func(t *testing.T, dir string) string {
				// Return a non-existent path
				return ""
			},
			expectedRepo: "",
			expectError:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Setup: create temp directory and save original working directory
			tempDir := t.TempDir()
			originalDir, err := os.Getwd()
			if err != nil {
				t.Fatalf("failed to get current working directory: %v", err)
			}
			defer func() {
				if err := os.Chdir(originalDir); err != nil {
					t.Errorf("failed to restore original directory: %v", err)
				}
			}()

			// Run setup function
			repoDir := tt.setupFunc(t, tempDir)

			// Change to the test repository directory
			if repoDir != "" {
				if err := os.Chdir(repoDir); err != nil {
					t.Fatalf("failed to change to test directory: %v", err)
				}
			} else {
				// For edge case with empty path, change to a non-git directory
				if err := os.Chdir(tempDir); err != nil {
					t.Fatalf("failed to change to temp directory: %v", err)
				}
			}

			// Execute the function
			repo, err := getGitRepository()

			// Verify results
			if tt.expectError {
				if err == nil {
					t.Errorf("expected error but got none")
				}
			} else {
				if err != nil {
					t.Errorf("unexpected error: %v", err)
				}
				if repo != tt.expectedRepo {
					t.Errorf("expected repository name %q, got %q", tt.expectedRepo, repo)
				}
			}
		})
	}
}
