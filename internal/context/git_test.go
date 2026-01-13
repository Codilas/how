package context

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestGetGitRepository(t *testing.T) {
	tests := []struct {
		name         string
		setupFunc    func(t *testing.T, tempDir string)
		expectedRepo string
		expectError  bool
	}{
		{
			name: "standard repository name",
			setupFunc: func(t *testing.T, tempDir string) {
				repoDir := filepath.Join(tempDir, "test-repo")
				if err := os.Mkdir(repoDir, 0755); err != nil {
					t.Fatalf("failed to create repo directory: %v", err)
				}
				if err := initGitRepo(repoDir); err != nil {
					t.Fatalf("failed to init git repo: %v", err)
				}
				if err := os.Chdir(repoDir); err != nil {
					t.Fatalf("failed to change directory: %v", err)
				}
			},
			expectedRepo: "test-repo",
			expectError:  false,
		},
		{
			name: "repository with hyphens and underscores",
			setupFunc: func(t *testing.T, tempDir string) {
				repoDir := filepath.Join(tempDir, "my_project-name")
				if err := os.Mkdir(repoDir, 0755); err != nil {
					t.Fatalf("failed to create repo directory: %v", err)
				}
				if err := initGitRepo(repoDir); err != nil {
					t.Fatalf("failed to init git repo: %v", err)
				}
				if err := os.Chdir(repoDir); err != nil {
					t.Fatalf("failed to change directory: %v", err)
				}
			},
			expectedRepo: "my_project-name",
			expectError:  false,
		},
		{
			name: "deeply nested path with 3+ levels",
			setupFunc: func(t *testing.T, tempDir string) {
				repoDir := filepath.Join(tempDir, "level1", "level2", "level3", "repo-name")
				if err := os.MkdirAll(repoDir, 0755); err != nil {
					t.Fatalf("failed to create nested repo directory: %v", err)
				}
				if err := initGitRepo(repoDir); err != nil {
					t.Fatalf("failed to init git repo: %v", err)
				}
				if err := os.Chdir(repoDir); err != nil {
					t.Fatalf("failed to change directory: %v", err)
				}
			},
			expectedRepo: "repo-name",
			expectError:  false,
		},
		{
			name: "non-git directory error case",
			setupFunc: func(t *testing.T, tempDir string) {
				nonGitDir := filepath.Join(tempDir, "non-git-dir")
				if err := os.Mkdir(nonGitDir, 0755); err != nil {
					t.Fatalf("failed to create non-git directory: %v", err)
				}
				if err := os.Chdir(nonGitDir); err != nil {
					t.Fatalf("failed to change directory: %v", err)
				}
			},
			expectedRepo: "",
			expectError:  true,
		},
		{
			name: "single character repository name",
			setupFunc: func(t *testing.T, tempDir string) {
				repoDir := filepath.Join(tempDir, "a")
				if err := os.Mkdir(repoDir, 0755); err != nil {
					t.Fatalf("failed to create repo directory: %v", err)
				}
				if err := initGitRepo(repoDir); err != nil {
					t.Fatalf("failed to init git repo: %v", err)
				}
				if err := os.Chdir(repoDir); err != nil {
					t.Fatalf("failed to change directory: %v", err)
				}
			},
			expectedRepo: "a",
			expectError:  false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Store original working directory
			originalDir, err := os.Getwd()
			if err != nil {
				t.Fatalf("failed to get working directory: %v", err)
			}
			defer func() {
				if err := os.Chdir(originalDir); err != nil {
					t.Logf("failed to restore working directory: %v", err)
				}
			}()

			// Create isolated temporary directory
			tempDir := t.TempDir()

			// Run setup function
			tt.setupFunc(t, tempDir)

			// Call getGitRepository
			repo, err := getGitRepository()

			// Assert error expectations
			if tt.expectError {
				if err == nil {
					t.Errorf("expected error but got none")
				}
				return
			}

			if !tt.expectError && err != nil {
				t.Errorf("unexpected error: %v", err)
			}

			// Assert repository name matches expected
			if repo != tt.expectedRepo {
				t.Errorf("expected repository name %q, got %q", tt.expectedRepo, repo)
			}
		})
	}
}

// initGitRepo initializes a git repository in the given directory
func initGitRepo(dir string) error {
	cmd := exec.Command("git", "init")
	cmd.Dir = dir
	return cmd.Run()
}
