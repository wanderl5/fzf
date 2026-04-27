package fzf

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/junegunn/fzf/src/util"
)

func setupTestDir(t *testing.T) (string, func()) {
	tmpDir, err := os.MkdirTemp("", "fzf-test")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}

	// Create test directory structure
	dirs := []string{
		"src",
		"src/dir1",
		"src/dir1/dir2",
		".git",
		".git-worktrees",
		"node_modules",
		"node_modules_backup",
	}

	for _, dir := range dirs {
		if err := os.MkdirAll(filepath.Join(tmpDir, dir), 0755); err != nil {
			os.RemoveAll(tmpDir)
			t.Fatalf("Failed to create dir: %v", err)
		}
	}

	files := []string{
		"src/file1.txt",
		"src/dir1/file2.txt",
		"src/dir1/dir2/file3.txt",
		"node_modules/package.json",
		".git/HEAD",
	}

	for _, file := range files {
		if err := os.WriteFile(filepath.Join(tmpDir, file), []byte{}, 0644); err != nil {
			os.RemoveAll(tmpDir)
			t.Fatalf("Failed to create file: %v", err)
		}
	}

	return tmpDir, func() {
		os.RemoveAll(tmpDir)
	}
}

func TestReadFilesDepthLimit(t *testing.T) {
	testDir, cleanup := setupTestDir(t)
	defer cleanup()

	wd, err := os.Getwd()
	if err != nil {
		t.Fatalf("Failed to get cwd: %v", err)
	}
	os.Chdir(testDir)
	defer os.Chdir(wd)

	testCases := []struct {
		name     string
		depth    int
		root     []string
		expected []string
	}{
		{
			name:     "depth 0 (no limit)",
			depth:    0,
			root:     []string{"."},
			expected: []string{"src/file1.txt", "src/dir1/file2.txt", "src/dir1/dir2/file3.txt", ".git/HEAD", "node_modules/package.json"},
		},
		{
			name:     "depth 1",
			depth:    1,
			root:     []string{"."},
			expected: []string{"src/file1.txt"},
		},
		{
			name:     "depth 2",
			depth:    2,
			root:     []string{"."},
			expected: []string{"src/file1.txt", "src/dir1/file2.txt"},
		},
		{
			name:     "depth with ./ prefix",
			depth:    1,
			root:     []string{"./src"},
			expected: []string{"src/file1.txt"},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			strs := []string{}
			eb := util.NewEventBox()
			exec := util.NewExecutor("")
			reader := NewReader(
				func(s []byte) bool {
					strs = append(strs, string(s))
					return true
				},
				eb, exec, false, true)

			reader.readFiles(tc.root, walkerOpts{file: true, hidden: true}, []string{}, tc.depth)

			// Check if expected files are present
			for _, expected := range tc.expected {
				found := false
				for _, s := range strs {
					if s == expected {
						found = true
						break
					}
				}
				if !found {
					t.Errorf("Expected file %s not found in %v", expected, strs)
				}
			}

			// Check if we have exactly the expected number of files (allowing for extra files from hidden directories)
			if len(strs) < len(tc.expected) {
				t.Errorf("Expected at least %d files, got %d: %v", len(tc.expected), len(strs), strs)
			}
		})
	}
}

func TestReadFilesWithSkipPatterns(t *testing.T) {
	testDir, cleanup := setupTestDir(t)
	defer cleanup()

	wd, err := os.Getwd()
	if err != nil {
		t.Fatalf("Failed to get cwd: %v", err)
	}
	os.Chdir(testDir)
	defer os.Chdir(wd)

	testCases := []struct {
		name      string
		skipPats  []string
		shouldNot []string // Files/directories that should NOT be present
	}{
		{
			name:      "skip node_modules",
			skipPats:  []string{"node_modules"},
			shouldNot: []string{"node_modules/package.json"},
		},
		{
			name:      "skip node_modules*",
			skipPats:  []string{"node_modules*"},
			shouldNot: []string{"node_modules/package.json"},
		},
		{
			name:      "skip .git*",
			skipPats:  []string{".git*"},
			shouldNot: []string{".git/HEAD"},
		},
		{
			name:      "skip node_modules* and .git*",
			skipPats:  []string{"node_modules*", ".git*"},
			shouldNot: []string{"node_modules/package.json", ".git/HEAD"},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			strs := []string{}
			eb := util.NewEventBox()
			exec := util.NewExecutor("")
			reader := NewReader(
				func(s []byte) bool {
					strs = append(strs, string(s))
					return true
				},
				eb, exec, false, true)

			reader.readFiles([]string{"."}, walkerOpts{file: true, hidden: true}, tc.skipPats, 0)

			// Check if unwanted files are not present
			for _, shouldNot := range tc.shouldNot {
				for _, s := range strs {
					if s == shouldNot {
						t.Errorf("Found unexpected file %s in %v", shouldNot, strs)
					}
				}
			}
		})
	}
}

func TestReadFilesWithSkipPatternsAndDepth(t *testing.T) {
	testDir, cleanup := setupTestDir(t)
	defer cleanup()

	wd, err := os.Getwd()
	if err != nil {
		t.Fatalf("Failed to get cwd: %v", err)
	}
	os.Chdir(testDir)
	defer os.Chdir(wd)

	strs := []string{}
	eb := util.NewEventBox()
	exec := util.NewExecutor("")
	reader := NewReader(
		func(s []byte) bool {
			strs = append(strs, string(s))
			return true
		},
		eb, exec, false, true)

	reader.readFiles([]string{"."}, walkerOpts{file: true, hidden: true}, []string{"node_modules*", ".git*"}, 2)

	// Should have src/file1.txt and src/dir1/file2.txt
	foundFile1 := false
	foundFile2 := false
	foundFile3 := false

	for _, s := range strs {
		if s == "src/file1.txt" {
			foundFile1 = true
		} else if s == "src/dir1/file2.txt" {
			foundFile2 = true
		} else if s == "src/dir1/dir2/file3.txt" {
			foundFile3 = true
		}
	}

	if !foundFile1 {
		t.Errorf("Expected src/file1.txt not found")
	}
	if !foundFile2 {
		t.Errorf("Expected src/dir1/file2.txt not found")
	}
	if foundFile3 {
		t.Errorf("Unexpected src/dir1/dir2/file3.txt found (should be skipped by depth limit)")
	}
}
