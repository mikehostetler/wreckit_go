package fs

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestReadJSON(t *testing.T) {
	t.Run("valid JSON", func(t *testing.T) {
		dir := t.TempDir()
		path := filepath.Join(dir, "test.json")
		data := map[string]string{"key": "value"}
		jsonBytes, _ := json.Marshal(data)
		os.WriteFile(path, jsonBytes, 0644)

		var result map[string]string
		err := ReadJSON(path, &result)
		if err != nil {
			t.Fatalf("ReadJSON failed: %v", err)
		}
		if result["key"] != "value" {
			t.Errorf("Expected 'value', got '%s'", result["key"])
		}
	})

	t.Run("file not found", func(t *testing.T) {
		var result map[string]string
		err := ReadJSON("/nonexistent/file.json", &result)
		if err == nil {
			t.Error("Expected error for nonexistent file")
		}
	})

	t.Run("invalid JSON", func(t *testing.T) {
		dir := t.TempDir()
		path := filepath.Join(dir, "invalid.json")
		os.WriteFile(path, []byte("not json"), 0644)

		var result map[string]string
		err := ReadJSON(path, &result)
		if err == nil {
			t.Error("Expected error for invalid JSON")
		}
	})

	t.Run("nested structure", func(t *testing.T) {
		dir := t.TempDir()
		path := filepath.Join(dir, "nested.json")
		data := map[string]interface{}{
			"string": "value",
			"number": 123,
			"nested": map[string]string{"key": "value"},
		}
		jsonBytes, _ := json.Marshal(data)
		os.WriteFile(path, jsonBytes, 0644)

		var result map[string]interface{}
		err := ReadJSON(path, &result)
		if err != nil {
			t.Fatalf("ReadJSON failed: %v", err)
		}
		if result["string"] != "value" {
			t.Errorf("Expected 'value', got '%v'", result["string"])
		}
	})
}

func TestWriteJSON(t *testing.T) {
	t.Run("successful write", func(t *testing.T) {
		dir := t.TempDir()
		path := filepath.Join(dir, "test.json")
		data := map[string]string{"key": "value"}

		err := WriteJSON(path, data)
		if err != nil {
			t.Fatalf("WriteJSON failed: %v", err)
		}

		// Verify file exists
		if _, err := os.Stat(path); os.IsNotExist(err) {
			t.Error("File was not created")
		}

		// Verify content
		content, _ := os.ReadFile(path)
		var result map[string]string
		json.Unmarshal(content, &result)
		if result["key"] != "value" {
			t.Errorf("Expected 'value', got '%s'", result["key"])
		}
	})

	t.Run("creates directory", func(t *testing.T) {
		dir := t.TempDir()
		path := filepath.Join(dir, "subdir", "test.json")
		data := map[string]string{"key": "value"}

		err := WriteJSON(path, data)
		if err != nil {
			t.Fatalf("WriteJSON failed: %v", err)
		}

		// Verify directory was created
		if _, err := os.Stat(filepath.Dir(path)); os.IsNotExist(err) {
			t.Error("Directory was not created")
		}
	})

	t.Run("atomic write - no .tmp file left", func(t *testing.T) {
		dir := t.TempDir()
		path := filepath.Join(dir, "test.json")
		data := map[string]string{"key": "value"}

		err := WriteJSON(path, data)
		if err != nil {
			t.Fatalf("WriteJSON failed: %v", err)
		}

		// Verify no .tmp file left behind
		tmpPath := path + ".tmp"
		if _, err := os.Stat(tmpPath); !os.IsNotExist(err) {
			t.Error("Temporary file was not cleaned up")
		}
	})

	t.Run("atomic write - formatted output", func(t *testing.T) {
		dir := t.TempDir()
		path := filepath.Join(dir, "test.json")
		data := map[string]string{"key": "value"}

		err := WriteJSON(path, data)
		if err != nil {
			t.Fatalf("WriteJSON failed: %v", err)
		}

		// Verify formatted with indentation
		content, _ := os.ReadFile(path)
		if string(content) == `{"key":"value"}` {
			t.Error("Expected formatted JSON with indentation")
		}
	})

	t.Run("overwrites existing file", func(t *testing.T) {
		dir := t.TempDir()
		path := filepath.Join(dir, "test.json")
		data1 := map[string]string{"key": "value1"}
		data2 := map[string]string{"key": "value2"}

		WriteJSON(path, data1)
		WriteJSON(path, data2)

		content, _ := os.ReadFile(path)
		var result map[string]string
		json.Unmarshal(content, &result)
		if result["key"] != "value2" {
			t.Errorf("Expected 'value2', got '%s'", result["key"])
		}
	})
}

func TestReadFile(t *testing.T) {
	t.Run("existing file", func(t *testing.T) {
		dir := t.TempDir()
		path := filepath.Join(dir, "test.txt")
		os.WriteFile(path, []byte("test content"), 0644)

		content, err := ReadFile(path)
		if err != nil {
			t.Fatalf("ReadFile failed: %v", err)
		}
		if content != "test content" {
			t.Errorf("Expected 'test content', got '%s'", content)
		}
	})

	t.Run("file not found", func(t *testing.T) {
		_, err := ReadFile("/nonexistent/file.txt")
		if err == nil {
			t.Error("Expected error for nonexistent file")
		}
	})

	t.Run("empty file", func(t *testing.T) {
		dir := t.TempDir()
		path := filepath.Join(dir, "empty.txt")
		os.WriteFile(path, []byte(""), 0644)

		content, err := ReadFile(path)
		if err != nil {
			t.Fatalf("ReadFile failed: %v", err)
		}
		if content != "" {
			t.Errorf("Expected empty string, got '%s'", content)
		}
	})

	t.Run("multi-line file", func(t *testing.T) {
		dir := t.TempDir()
		path := filepath.Join(dir, "multiline.txt")
		content := "line 1\nline 2\nline 3"
		os.WriteFile(path, []byte(content), 0644)

		result, err := ReadFile(path)
		if err != nil {
			t.Fatalf("ReadFile failed: %v", err)
		}
		if result != content {
			t.Errorf("Expected '%s', got '%s'", content, result)
		}
	})
}

func TestWriteFile(t *testing.T) {
	t.Run("successful write", func(t *testing.T) {
		dir := t.TempDir()
		path := filepath.Join(dir, "test.txt")

		err := WriteFile(path, "test content")
		if err != nil {
			t.Fatalf("WriteFile failed: %v", err)
		}

		content, _ := os.ReadFile(path)
		if string(content) != "test content" {
			t.Errorf("Expected 'test content', got '%s'", string(content))
		}
	})

	t.Run("creates directory", func(t *testing.T) {
		dir := t.TempDir()
		path := filepath.Join(dir, "subdir", "test.txt")

		err := WriteFile(path, "test content")
		if err != nil {
			t.Fatalf("WriteFile failed: %v", err)
		}

		if _, err := os.Stat(filepath.Dir(path)); os.IsNotExist(err) {
			t.Error("Directory was not created")
		}
	})

	t.Run("overwrites existing file", func(t *testing.T) {
		dir := t.TempDir()
		path := filepath.Join(dir, "test.txt")

		WriteFile(path, "content 1")
		WriteFile(path, "content 2")

		content, _ := os.ReadFile(path)
		if string(content) != "content 2" {
			t.Errorf("Expected 'content 2', got '%s'", string(content))
		}
	})

	t.Run("empty content", func(t *testing.T) {
		dir := t.TempDir()
		path := filepath.Join(dir, "empty.txt")

		err := WriteFile(path, "")
		if err != nil {
			t.Fatalf("WriteFile failed: %v", err)
		}

		content, _ := os.ReadFile(path)
		if len(content) != 0 {
			t.Errorf("Expected empty file, got '%s'", string(content))
		}
	})
}

func TestAppendFile(t *testing.T) {
	t.Run("append to existing file", func(t *testing.T) {
		dir := t.TempDir()
		path := filepath.Join(dir, "test.txt")
		os.WriteFile(path, []byte("line 1\n"), 0644)

		err := AppendFile(path, "line 2\n")
		if err != nil {
			t.Fatalf("AppendFile failed: %v", err)
		}

		content, _ := os.ReadFile(path)
		expected := "line 1\nline 2\n"
		if string(content) != expected {
			t.Errorf("Expected '%s', got '%s'", expected, string(content))
		}
	})

	t.Run("append to new file", func(t *testing.T) {
		dir := t.TempDir()
		path := filepath.Join(dir, "test.txt")

		err := AppendFile(path, "first line\n")
		if err != nil {
			t.Fatalf("AppendFile failed: %v", err)
		}

		content, _ := os.ReadFile(path)
		if string(content) != "first line\n" {
			t.Errorf("Expected 'first line\\n', got '%s'", string(content))
		}
	})

	t.Run("creates directory", func(t *testing.T) {
		dir := t.TempDir()
		path := filepath.Join(dir, "subdir", "test.txt")

		err := AppendFile(path, "content\n")
		if err != nil {
			t.Fatalf("AppendFile failed: %v", err)
		}

		if _, err := os.Stat(filepath.Dir(path)); os.IsNotExist(err) {
			t.Error("Directory was not created")
		}
	})

	t.Run("multiple appends", func(t *testing.T) {
		dir := t.TempDir()
		path := filepath.Join(dir, "test.txt")

		AppendFile(path, "line 1\n")
		AppendFile(path, "line 2\n")
		AppendFile(path, "line 3\n")

		content, _ := os.ReadFile(path)
		expected := "line 1\nline 2\nline 3\n"
		if string(content) != expected {
			t.Errorf("Expected '%s', got '%s'", expected, string(content))
		}
	})

	t.Run("append empty string", func(t *testing.T) {
		dir := t.TempDir()
		path := filepath.Join(dir, "test.txt")
		os.WriteFile(path, []byte("existing"), 0644)

		err := AppendFile(path, "")
		if err != nil {
			t.Fatalf("AppendFile failed: %v", err)
		}

		content, _ := os.ReadFile(path)
		if string(content) != "existing" {
			t.Errorf("Expected 'existing', got '%s'", string(content))
		}
	})
}
