package fzf

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/junegunn/fzf/src/util"
)

func setupTestDir(t *testing.T) (string, func()) {
	tmpDir, err := os.MkdirTemp("", "fzf-test")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}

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
		"node_modules_backup/package.json",
		".git/HEAD",
		".git-worktrees/config",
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

func fileExists(strs []string, file string) bool {
	for _, s := range strs {
		if s == file {
			return true
		}
	}
	return false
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

	// When root=".", depth means:
	// - depth=0: no limit (all files)
	// - depth=1: files with depth 1 (src/file1.txt)
	// - depth=2: files with depth 1 and 2 (src/file1.txt, src/dir1/file2.txt)
	// - depth=3: all files
	//
	// When root="./src", files are relative to src:
	// - depth=0: no files (directories only have depth >= 1)
	// - depth=1: depth 0 and 1 files (src/file1.txt, src/dir1/file2.txt)
	// - depth=2: depth 0, 1, and 2 files (adds src/dir1/dir2/file3.txt)
	// - depth=3: all files

	testCases := []struct {
		name       string
		depth      int
		root       []string
		expected   []string
		excluded   []string
	}{
		{
			name:     "depth 0 (no limit)",
			depth:    0,
			root:     []string{"."},
			expected: []string{"src/file1.txt", "src/dir1/file2.txt", "src/dir1/dir2/file3.txt"},
			excluded: []string{},
		},
		{
			name:     "depth 1",
			depth:    1,
			root:     []string{"."},
			expected: []string{"src/file1.txt"},
			excluded: []string{"src/dir1/file2.txt", "src/dir1/dir2/file3.txt"},
		},
		{
			name:     "depth 2",
			depth:    2,
			root:     []string{"."},
			expected: []string{"src/file1.txt", "src/dir1/file2.txt"},
			excluded: []string{"src/dir1/dir2/file3.txt"},
		},
		{
			name:     "depth 3",
			depth:    3,
			root:     []string{"."},
			expected: []string{"src/file1.txt", "src/dir1/file2.txt", "src/dir1/dir2/file3.txt"},
			excluded: []string{},
		},
		{
			name:     "depth with ./ prefix",
			depth:    1,
			root:     []string{"./src"},
			expected: []string{"src/file1.txt", "src/dir1/file2.txt"},
			excluded: []string{"src/dir1/dir2/file3.txt"},
		},
		{
			name:     "depth with ./ prefix src",
			depth:    2,
			root:     []string{"./src"},
			expected: []string{"src/file1.txt", "src/dir1/file2.txt", "src/dir1/dir2/file3.txt"},
			excluded: []string{},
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

			// Check if expected files ARE present
			for _, expected := range tc.expected {
				if !fileExists(strs, expected) {
					t.Errorf("Expected file %s not found in %v", expected, strs)
				}
			}

			// Check if excluded files are NOT present (strict check)
			for _, excluded := range tc.excluded {
				if fileExists(strs, excluded) {
					t.Errorf("Excluded file %s should NOT be found in %v", excluded, strs)
				}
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
		name          string
		skipPats      []string
		shouldExist   []string // Normal files that SHOULD be found
		shouldNotExist []string // Files in skipped directories that should NOT be found
	}{
		{
			name:          "skip exact node_modules",
			skipPats:      []string{"node_modules"},
			shouldExist:   []string{"src/file1.txt", "src/dir1/file2.txt", "node_modules_backup/package.json"},
			shouldNotExist: []string{"node_modules/package.json"},
		},
		{
			name:          "skip node_modules* (wildcard *)",
			skipPats:      []string{"node_modules*"},
			shouldExist:   []string{"src/file1.txt", "src/dir1/file2.txt"},
			shouldNotExist: []string{"node_modules/package.json", "node_modules_backup/package.json"},
		},
		{
			name:          "skip .git* (wildcard *)",
			skipPats:      []string{".git*"},
			shouldExist:   []string{"src/file1.txt", "src/dir1/file2.txt"},
			shouldNotExist: []string{".git/HEAD", ".git-worktrees/config"},
		},
		{
			name:          "skip node_modules* and .git*",
			skipPats:      []string{"node_modules*", ".git*"},
			shouldExist:   []string{"src/file1.txt", "src/dir1/file2.txt"},
			shouldNotExist: []string{"node_modules/package.json", "node_modules_backup/package.json", ".git/HEAD", ".git-worktrees/config"},
		},
		{
			name:          "skip node_modul?s (wildcard ?)",
			skipPats:      []string{"node_modul?s"},
			shouldExist:   []string{"src/file1.txt", "node_modules_backup/package.json"},
			shouldNotExist: []string{"node_modules/package.json"},
		},
		{
			name:          "skip .gi? (wildcard ?)",
			skipPats:      []string{".gi?"},
			shouldExist:   []string{"src/file1.txt", ".git-worktrees/config"},
			shouldNotExist: []string{".git/HEAD"},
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

			// Check if normal files ARE present
			for _, shouldExist := range tc.shouldExist {
				if !fileExists(strs, shouldExist) {
					t.Errorf("Expected file %s not found in %v", shouldExist, strs)
				}
			}

			// Check if skipped files are NOT present
			for _, shouldNotExist := range tc.shouldNotExist {
				if fileExists(strs, shouldNotExist) {
					t.Errorf("File %s in skipped directory should NOT be found in %v", shouldNotExist, strs)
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

	// Should have exactly these files (depth 1 and 2, and skip node_modules* and .git*)
	// depth=2 means files with depth 1 and 2
	expected := []string{"src/file1.txt", "src/dir1/file2.txt"}
	excluded := []string{
		"src/dir1/dir2/file3.txt", // excluded by depth (depth 3 > 2)
		"node_modules/package.json", // excluded by skip pattern
		"node_modules_backup/package.json", // excluded by skip pattern
		".git/HEAD", // excluded by skip pattern
		".git-worktrees/config", // excluded by skip pattern
	}

	for _, e := range expected {
		if !fileExists(strs, e) {
			t.Errorf("Expected file %s not found in %v", e, strs)
		}
	}

	for _, e := range excluded {
		if fileExists(strs, e) {
			t.Errorf("Excluded file %s should NOT be found in %v", e, strs)
		}
	}

	// Strict count check
	if len(strs) != len(expected) {
		t.Errorf("Expected exactly %d files (%v), got %d files (%v)", len(expected), expected, len(strs), strs)
	}
}

func TestReadFilesDepthLimitStrict(t *testing.T) {
	testDir, cleanup := setupTestDir(t)
	defer cleanup()

	wd, err := os.Getwd()
	if err != nil {
		t.Fatalf("Failed to get cwd: %v", err)
	}
	os.Chdir(testDir)
	defer os.Chdir(wd)

	// When hidden=true, the setupTestDir creates files in these directories:
	// - src/file1.txt (depth 1)
	// - src/dir1/file2.txt (depth 2)
	// - src/dir1/dir2/file3.txt (depth 3)
	// - .git/HEAD (depth 1 in .git directory)
	// - .git-worktrees/config (depth 1 in .git-worktrees directory)
	// - node_modules/package.json (depth 1 in node_modules directory)
	// - node_modules_backup/package.json (depth 1 in node_modules_backup directory)

	// Test depth=1 - should have all files with depth 1
	// When root=".", depth=1 means files with exactly 1 path separator
	t.Run("depth 1 strict", func(t *testing.T) {
		strs := []string{}
		eb := util.NewEventBox()
		exec := util.NewExecutor("")
		reader := NewReader(
			func(s []byte) bool {
				strs = append(strs, string(s))
				return true
			},
			eb, exec, false, true)

		reader.readFiles([]string{"."}, walkerOpts{file: true, hidden: true}, []string{}, 1)

		// Should have all depth 1 files: src/file1.txt, .git/HEAD, .git-worktrees/config,
		// node_modules/package.json, node_modules_backup/package.json
		// Should NOT have src/dir1/file2.txt (depth 2) or src/dir1/dir2/file3.txt (depth 3)
		depth1Files := []string{"src/file1.txt", ".git/HEAD", ".git-worktrees/config", "node_modules/package.json", "node_modules_backup/package.json"}

		for _, f := range depth1Files {
			if !fileExists(strs, f) {
				t.Errorf("Expected depth 1 file %s not found in %v", f, strs)
			}
		}

		if fileExists(strs, "src/dir1/file2.txt") {
			t.Errorf("src/dir1/file2.txt (depth 2) should NOT be found in depth=1 result: %v", strs)
		}
		if fileExists(strs, "src/dir1/dir2/file3.txt") {
			t.Errorf("src/dir1/dir2/file3.txt (depth 3) should NOT be found in depth=1 result: %v", strs)
		}
	})

	// Test depth=2 - should have all files with depth 1 and 2
	t.Run("depth 2 strict", func(t *testing.T) {
		strs := []string{}
		eb := util.NewEventBox()
		exec := util.NewExecutor("")
		reader := NewReader(
			func(s []byte) bool {
				strs = append(strs, string(s))
				return true
			},
			eb, exec, false, true)

		reader.readFiles([]string{"."}, walkerOpts{file: true, hidden: true}, []string{}, 2)

		// Should have all depth 1 and 2 files
		depth1Files := []string{"src/file1.txt", ".git/HEAD", ".git-worktrees/config", "node_modules/package.json", "node_modules_backup/package.json"}
		depth2Files := []string{"src/dir1/file2.txt"}

		for _, f := range depth1Files {
			if !fileExists(strs, f) {
				t.Errorf("Expected depth 1 file %s not found in %v", f, strs)
			}
		}
		for _, f := range depth2Files {
			if !fileExists(strs, f) {
				t.Errorf("Expected depth 2 file %s not found in %v", f, strs)
			}
		}

		if fileExists(strs, "src/dir1/dir2/file3.txt") {
			t.Errorf("src/dir1/dir2/file3.txt (depth 3) should NOT be found in depth=2 result: %v", strs)
		}
	})
}

func TestReadFilesWithQuestionMarkWildcard(t *testing.T) {
	testDir, cleanup := setupTestDir(t)
	defer cleanup()

	wd, err := os.Getwd()
	if err != nil {
		t.Fatalf("Failed to get cwd: %v", err)
	}
	os.Chdir(testDir)
	defer os.Chdir(wd)

	testCases := []struct {
		name          string
		skipPats      []string
		shouldExist   []string
		shouldNotExist []string
	}{
		{
			name:          "skip .gi? matches .git",
			skipPats:      []string{".gi?"},
			shouldExist:   []string{"src/file1.txt", ".git-worktrees/config"},
			shouldNotExist: []string{".git/HEAD"},
		},
		{
			name:          "skip node_modul?s matches node_modules",
			skipPats:      []string{"node_modul?s"},
			shouldExist:   []string{"src/file1.txt", "node_modules_backup/package.json"},
			shouldNotExist: []string{"node_modules/package.json"},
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

			for _, shouldExist := range tc.shouldExist {
				if !fileExists(strs, shouldExist) {
					t.Errorf("Expected file %s not found in %v", shouldExist, strs)
				}
			}

			for _, shouldNotExist := range tc.shouldNotExist {
				if fileExists(strs, shouldNotExist) {
					t.Errorf("File %s should NOT be found in %v", shouldNotExist, strs)
				}
			}
		})
	}
}

func TestReadFilesPathMatching(t *testing.T) {
	// Test that filepath.Match works correctly for basenames
	t.Run("path pattern matching", func(t *testing.T) {
		testCases := []struct {
			pattern string
			path    string
			matches bool
		}{
			// * matches any sequence
			{"node_modules*", "node_modules", true},
			{"node_modules*", "node_modules_backup", true},
			// Note: filepath.Match matches the whole pattern, not substrings
			// So "node_modules*" matches "node_modules" and "node_modules_backup"
			// but NOT "node_modules_backup/package.json" (whole string must match)
			{"node_modules*", "node_modules_backup/package.json", false},
			{".git*", ".git", true},
			{".git*", ".git-worktrees", true},
			{".git*", ".git-worktrees/config", false},
			// Without *, exact match required
			{"node_modules", "node_modules", true},
			{"node_modules", "node_modules_backup", false},
			{".git", ".git", true},
			{".git", ".git-worktrees", false},
			// ? matches single character
			{"node_modul?s", "node_modules", true},
			{"node_modul?s", "node_modula", false},
			{".gi?", ".git", true},
			{".gi?", ".gi", false},
		}

		for _, tc := range testCases {
			matched, err := filepath.Match(tc.pattern, tc.path)
			if err != nil {
				t.Errorf("filepath.Match(%s, %s) error: %v", tc.pattern, tc.path, err)
				continue
			}
			if matched != tc.matches {
				t.Errorf("filepath.Match(%s, %s) = %v, expected %v", tc.pattern, tc.path, matched, tc.matches)
			}
		}
	})
}

func TestReadFilesHiddenAndSkipCombined(t *testing.T) {
	testDir, cleanup := setupTestDir(t)
	defer cleanup()

	wd, err := os.Getwd()
	if err != nil {
		t.Fatalf("Failed to get cwd: %v", err)
	}
	os.Chdir(testDir)
	defer os.Chdir(wd)

	// Test with hidden=true and skip patterns
	t.Run("hidden true with skip patterns", func(t *testing.T) {
		strs := []string{}
		eb := util.NewEventBox()
		exec := util.NewExecutor("")
		reader := NewReader(
			func(s []byte) bool {
				strs = append(strs, string(s))
				return true
			},
			eb, exec, false, true)

		reader.readFiles([]string{"."}, walkerOpts{file: true, hidden: true}, []string{".git*"}, 0)

		// Should NOT have any .git* files
		for _, s := range strs {
			if strings.Contains(s, ".git") {
				t.Errorf("Found .git file %s in result %v", s, strs)
			}
		}
	})

	// Test with hidden=false and skip patterns
	t.Run("hidden false with skip patterns", func(t *testing.T) {
		strs := []string{}
		eb := util.NewEventBox()
		exec := util.NewExecutor("")
		reader := NewReader(
			func(s []byte) bool {
				strs = append(strs, string(s))
				return true
			},
			eb, exec, false, true)

		reader.readFiles([]string{"."}, walkerOpts{file: true, hidden: false}, []string{".git*"}, 0)

		// Should NOT have any .git* files (skip pattern takes precedence)
		for _, s := range strs {
			if strings.Contains(s, ".git") {
				t.Errorf("Found .git file %s in result %v", s, strs)
			}
		}
	})
}