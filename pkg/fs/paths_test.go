package fs

import (
	"os"
	"path/filepath"
	"testing"
)

func TestFindRepoRoot(t *testing.T) {
	t.Run("valid repo with .git and .wreckit", func(t *testing.T) {
		dir := t.TempDir()

		// Create .git and .wreckit directories
		os.Mkdir(filepath.Join(dir, ".git"), 0755)
		os.Mkdir(filepath.Join(dir, ".wreckit"), 0755)

		// Create a subdirectory to search from
		subdir := filepath.Join(dir, "subdir", "nested")
		os.MkdirAll(subdir, 0755)

		root, err := FindRepoRoot(subdir)
		if err != nil {
			t.Fatalf("FindRepoRoot failed: %v", err)
		}
		if root != dir {
			t.Errorf("Expected '%s', got '%s'", dir, root)
		}
	})

	t.Run("no .git directory", func(t *testing.T) {
		dir := t.TempDir()

		// Only create .wreckit
		os.Mkdir(filepath.Join(dir, ".wreckit"), 0755)

		_, err := FindRepoRoot(dir)
		if err != ErrInvalidRepo {
			t.Errorf("Expected ErrInvalidRepo, got %v", err)
		}
	})

	t.Run("no .wreckit directory", func(t *testing.T) {
		dir := t.TempDir()

		// Only create .git
		os.Mkdir(filepath.Join(dir, ".git"), 0755)

		_, err := FindRepoRoot(dir)
		if err != ErrRepoNotFound {
			t.Errorf("Expected ErrRepoNotFound, got %v", err)
		}
	})

	t.Run("neither directory exists", func(t *testing.T) {
		dir := t.TempDir()

		_, err := FindRepoRoot(dir)
		if err != ErrRepoNotFound {
			t.Errorf("Expected ErrRepoNotFound, got %v", err)
		}
	})

	t.Run("search from root", func(t *testing.T) {
		dir := t.TempDir()

		// Create .git and .wreckit
		os.Mkdir(filepath.Join(dir, ".git"), 0755)
		os.Mkdir(filepath.Join(dir, ".wreckit"), 0755)

		root, err := FindRepoRoot(dir)
		if err != nil {
			t.Fatalf("FindRepoRoot failed: %v", err)
		}
		if root != dir {
			t.Errorf("Expected '%s', got '%s'", dir, root)
		}
	})
}

func TestGetWreckitDir(t *testing.T) {
	root := "/test/root"
	expected := "/test/root/.wreckit"
	result := GetWreckitDir(root)
	if result != expected {
		t.Errorf("Expected '%s', got '%s'", expected, result)
	}
}

func TestGetConfigPath(t *testing.T) {
	root := "/test/root"
	expected := "/test/root/.wreckit/config.json"
	result := GetConfigPath(root)
	if result != expected {
		t.Errorf("Expected '%s', got '%s'", expected, result)
	}
}

func TestGetIndexPath(t *testing.T) {
	root := "/test/root"
	expected := "/test/root/.wreckit/index.json"
	result := GetIndexPath(root)
	if result != expected {
		t.Errorf("Expected '%s', got '%s'", expected, result)
	}
}

func TestGetItemsDir(t *testing.T) {
	root := "/test/root"
	expected := "/test/root/.wreckit/items"
	result := GetItemsDir(root)
	if result != expected {
		t.Errorf("Expected '%s', got '%s'", expected, result)
	}
}

func TestGetItemDir(t *testing.T) {
	root := "/test/root"
	id := "001-test"
	expected := "/test/root/.wreckit/items/001-test"
	result := GetItemDir(root, id)
	if result != expected {
		t.Errorf("Expected '%s', got '%s'", expected, result)
	}
}

func TestGetItemJsonPath(t *testing.T) {
	root := "/test/root"
	id := "001-test"
	expected := "/test/root/.wreckit/items/001-test/item.json"
	result := GetItemJsonPath(root, id)
	if result != expected {
		t.Errorf("Expected '%s', got '%s'", expected, result)
	}
}

func TestGetPrdPath(t *testing.T) {
	root := "/test/root"
	id := "001-test"
	expected := "/test/root/.wreckit/items/001-test/prd.json"
	result := GetPrdPath(root, id)
	if result != expected {
		t.Errorf("Expected '%s', got '%s'", expected, result)
	}
}

func TestGetResearchPath(t *testing.T) {
	root := "/test/root"
	id := "001-test"
	expected := "/test/root/.wreckit/items/001-test/research.md"
	result := GetResearchPath(root, id)
	if result != expected {
		t.Errorf("Expected '%s', got '%s'", expected, result)
	}
}

func TestGetPlanPath(t *testing.T) {
	root := "/test/root"
	id := "001-test"
	expected := "/test/root/.wreckit/items/001-test/plan.md"
	result := GetPlanPath(root, id)
	if result != expected {
		t.Errorf("Expected '%s', got '%s'", expected, result)
	}
}

func TestGetProgressLogPath(t *testing.T) {
	root := "/test/root"
	id := "001-test"
	expected := "/test/root/.wreckit/items/001-test/progress.log"
	result := GetProgressLogPath(root, id)
	if result != expected {
		t.Errorf("Expected '%s', got '%s'", expected, result)
	}
}

func TestGetPromptsDir(t *testing.T) {
	root := "/test/root"
	expected := "/test/root/.wreckit/prompts"
	result := GetPromptsDir(root)
	if result != expected {
		t.Errorf("Expected '%s', got '%s'", expected, result)
	}
}

func TestFileExists(t *testing.T) {
	t.Run("existing file", func(t *testing.T) {
		dir := t.TempDir()
		path := filepath.Join(dir, "test.txt")
		os.WriteFile(path, []byte("content"), 0644)

		if !FileExists(path) {
			t.Error("Expected file to exist")
		}
	})

	t.Run("non-existent file", func(t *testing.T) {
		if FileExists("/nonexistent/file.txt") {
			t.Error("Expected file to not exist")
		}
	})

	t.Run("directory", func(t *testing.T) {
		dir := t.TempDir()
		// FileExists should return false for directories
		if FileExists(dir) {
			t.Error("Expected FileExists to return false for directory")
		}
	})
}

func TestDirExists(t *testing.T) {
	t.Run("existing directory", func(t *testing.T) {
		dir := t.TempDir()
		if !DirExists(dir) {
			t.Error("Expected directory to exist")
		}
	})

	t.Run("non-existent directory", func(t *testing.T) {
		if DirExists("/nonexistent/dir") {
			t.Error("Expected directory to not exist")
		}
	})

	t.Run("file", func(t *testing.T) {
		dir := t.TempDir()
		path := filepath.Join(dir, "test.txt")
		os.WriteFile(path, []byte("content"), 0644)

		// DirExists should return false for files
		if DirExists(path) {
			t.Error("Expected DirExists to return false for file")
		}
	})
}
