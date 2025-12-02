package main

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

// Mock YAML content that your function expects to read
const mockYAMLContent = `
"1290871209873": value1
"1098712304877": value2
`

func TestReadAudioFromYaml(t *testing.T) {
	// 1. Create a temporary directory structure to mock the project layout.
	// We need a parent directory and a 'current' directory inside it,
	// so the function can find '../sound.conf.yaml'.

	// Create the temporary root directory
	tempRootDir, err := os.MkdirTemp("", "test_yaml_root")
	if err != nil {
		t.Fatalf("Failed to create temp root directory: %v", err)
	}
	// Ensure the temporary directory is cleaned up when the test finishes
	defer func() {
		_ = os.RemoveAll(tempRootDir)
	}()

	// Create the mock 'current working directory' (cwd) inside the root
	tempCwd := filepath.Join(tempRootDir, "current_dir")
	if err := os.Mkdir(tempCwd, 0o755); err != nil {
		t.Fatalf("Failed to create mock CWD: %v", err)
	}

	// 2. Create the mock sound.conf.yaml file in the parent directory (tempRootDir).
	confFilePath := filepath.Join(tempRootDir, "sound.conf.yaml")
	if err := os.WriteFile(confFilePath, []byte(mockYAMLContent), 0o644); err != nil {
		t.Fatalf("Failed to write mock YAML file: %v", err)
	}

	// 3. Change the current working directory (CWD) to the mock CWD.
	// This is necessary because your function uses os.Getwd() and filepath.Join(wd, "../...").
	originalWd, err := os.Getwd()
	if err != nil {
		t.Fatalf("Failed to get original CWD: %v", err)
	}

	// Change to the mock CWD
	if err := os.Chdir(tempCwd); err != nil {
		t.Fatalf("Failed to change CWD to mock dir: %v", err)
	}

	// Defer changing the CWD back to the original directory
	defer func() {
		if err := os.Chdir(originalWd); err != nil {
			t.Errorf("Failed to restore original CWD: %v", err)
		}
	}()

	// 4. Execute the function under test.
	result, err := ReadAudioFromYaml()
	if err != nil {
		t.Errorf("err %v:", err)
	}

	expected := map[string]string{
		"1290871209873": "value1",
		"1098712304877": "value2",
	}

	// 6. Assert the result matches the expectation.
	if !reflect.DeepEqual(result, expected) {
		t.Errorf("ReadAudioFromYaml() got = %v, want %v", result, expected)
	}
}
