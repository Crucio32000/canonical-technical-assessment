package shred

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

// ---------------------------------------------------------------------------
//
// Helper functions for our tests.
// Of course we need to create a temporary directory to mess around with
//
// ---------------------------------------------------------------------------

func writeFile(t *testing.T, path string, content []byte, perm os.FileMode) error {
	t.Helper() // marks this as a helper so line numbers point to the caller

	if err := os.WriteFile(path, content, perm); err != nil {
		t.Fatalf("setup: could not write file %s: %v", path, err)
	}
	return nil
}

func writeTempFile(t *testing.T, content []byte, perm os.FileMode) string {
	t.Helper() // marks this as a helper so line numbers point to the caller
	dir := t.TempDir()
	f, err := os.CreateTemp(dir, "shredtest-*")
	if err != nil {
		t.Fatalf("setup: could not create temp file: %v", err)
	}
	if len(content) > 0 {
		if _, err := f.Write(content); err != nil {
			t.Fatalf("setup: could not write temp file: %v", err)
		}
	}

	// Apply permissions to ensure we can test permission errors in some test cases
	if err := f.Chmod(perm); err != nil {
		t.Fatalf("setup: could not set permissions on temp file: %v", err)
	}

	name := f.Name()
	f.Close()
	return name
}

func createTempDir(t *testing.T, name string, perm os.FileMode) (string, error) {
	t.Helper()
	dir := t.TempDir()
	path := filepath.Join(dir, name)

	if err := os.Mkdir(path, perm); err != nil {
		t.Fatalf("setup: could not create temp directory: %v", err)
	}
	return path, nil
}

func setPathPermission(t *testing.T, path string, perm os.FileMode) {
	t.Helper()
	if err := os.Chmod(path, perm); err != nil {
		t.Fatalf("setup: could not set permissions on path %s: %v", path, err)
	}
}

// ---------------------------------------------------------------------------
//
//	TC-01:
//
// Happy Path: We have a totally valid file, and we have permission to write it
//
// ---------------------------------------------------------------------------
func TestShred_HappyPath(t *testing.T) {
	content := []byte("This is a test file with some content to shred.")
	path := writeTempFile(t, content, 0644)

	// Call the Shred function
	if shredResult, err := Shred(path); err != nil {
		t.Fatalf("Shred failed: %v", err)
	} else if shredResult.Size != uint32(len(content)) {
		t.Fatalf("Expected written size %d, got %d", len(content), shredResult.Size)
	}

	// Check that the file has been deleted
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatalf("Expected file to be deleted, but it still exists")
	}
}

// ---------------------------------------------------------------------------
//
//	TC-02
//
// We have a non-file path (e.g. directory, symlink, etc.).
// Shred should handle this and return an error.
//
// ---------------------------------------------------------------------------
func TestShred_NonFilePaths(t *testing.T) {
	dir := t.TempDir()

	// Create a symlink to a directory to test symlink resolution
	symlinkPath := filepath.Join(dir, "dir_symlink")
	os.Symlink(dir, symlinkPath)

	tests := []struct {
		name      string
		path      string
		exp_error error
	}{
		{
			name:      "Directory",
			path:      dir,
			exp_error: ErrNotRegularFile,
		},
		{
			name:      "Non-existent file",
			path:      filepath.Join(dir, "does_not_exist.txt"),
			exp_error: ErrFileDoesNotExist,
		},
		{
			name:      "Symlink to directory",
			path:      symlinkPath,
			exp_error: ErrNotRegularFile,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {

			// Expected error to be always != nil
			_, err := Shred(tt.path)
			if err == nil {
				t.Errorf("Expected error for %s, but got nil", tt.name)
			}

			// Check that expected error is returned
			if !errors.Is(err, tt.exp_error) {
				t.Errorf("Received unexpected error for %s: %v", tt.name, err)
			}
		})
	}
}

// ---------------------------------------------------------------------------
//
//	TC-03
//
// Provided path is a valid file, but we don't have permission to write it.
// Shred should return an error.
//
// ---------------------------------------------------------------------------
func TestShred_NoWritePermission(t *testing.T) {
	path := writeTempFile(t, []byte("secret data"), 0444)

	_, err := Shred(path)
	if err == nil {
		t.Fatalf("Expected error due to lack of write permissions, but got nil")
	}

	// Check that error is the one we expect
	if !errors.Is(err, ErrPermissionDenied) {
		t.Fatalf("Expected ErrPermissionDenied, got: %v", err)
	}

	// Check that file is still there!
	if _, err := os.Stat(path); os.IsNotExist(err) {
		t.Fatalf("Expected file to still exist, but it does not")
	}
}

// ---------------------------------------------------------------------------
//
//	TC-04
//
// Provided path is a valid file, we can even write to it, but the file is size 0 (empty file).
// Shred should just delete the file without trying to write random data.
// Writing this only for "coverage"
//
// ---------------------------------------------------------------------------
func TestShred_EmptyFile(t *testing.T) {
	// Create an empty file
	path := writeTempFile(t, []byte{}, 0644)

	shredResult, err := Shred(path)
	if err != nil {
		t.Fatalf("Expected success for empty file, got error: %v", err)
	}

	// In case of an empty file, the Shred must return that it has only removed the file, without writing any random data.
	if shredResult.ErrorCode != ShredRemovedOnly {
		t.Fatalf("Expected error code ShredRemovedOnly for empty file, got %d", shredResult.ErrorCode)
	}

	// Size shall be 0 in case of empty file
	if shredResult.Size != 0 {
		t.Fatalf("Expected returned size to be 0, got %d", shredResult.Size)
	}

	// Verify the file was actually deleted
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatalf("Expected empty file to be deleted, but it still exists")
	}
}

// This is for coverage only. I need to cover the "Can't delete" branch
// Therefore i create an empty file, so the stat does not fail, but can't be removed
func TestShred_CantDeleteFile(t *testing.T) {

	// Create directory first
	dir, err := createTempDir(t, "cant_delete_dir", 01777)

	// Create an empty file inside the directory
	cFile := filepath.Join(dir, "file.txt")
	err = writeFile(t, cFile, []byte{}, 0644)

	// Set directory permission to avoid deleting the file inside it
	setPathPermission(t, dir, 0500)
	defer setPathPermission(t, dir, 0700) // Ensure we can clean up the directory after the test

	result, err := Shred(cFile)
	if err == nil {
		t.Fatalf("Expected error when trying to shred a read-only file, but got nil. Result is %v", result)
	}

	// Verify the file still exists since it couldn't be deleted
	if _, err := os.Stat(cFile); os.IsNotExist(err) {
		t.Fatalf("Expected file to still exist since it couldn't be deleted, but it does not exist")
	}
}

// ---------------------------------------------------------------------------
//
//	TC-05
//
// Provided path is a valid file with length greater than 0.
// We do inject errors on the functions that are not expected to fail (e.g. rand.Read or file.WriteAt).
// Therefore, we need to inject functions that fails by design to test the error handling of our Shred function.
//
// This approach is typically found as "Monkey Patching" or "Function Variable Swapping"
//
// ---------------------------------------------------------------------------
func TestShred_RandomicReadFails(t *testing.T) {

	content := []byte("rand.Read will fail. You did not expect that did you ? :)")
	path := writeTempFile(t, content, 0644)

	// Replace function and defer restore
	originalRandRead := randRead
	randRead = func(buffer []byte) (int, error) {
		return 0, errors.New("simulated rand.Read failure")
	}
	defer func() { randRead = originalRandRead }()

	// Call the Shred function
	shredResult, err := Shred(path)
	if err == nil {
		t.Fatalf("Expected error due to rand.Read failure, but got nil. Result is %v", shredResult)
	}

	// Check that error is the one we expect
	if !errors.Is(err, ErrWriteFailed) {
		t.Fatalf("Expected ErrWriteFailed due to rand.Read failure, got: %v", err)
	}

	// Check that file is still there!
	if _, err := os.Stat(path); os.IsNotExist(err) {
		t.Fatalf("Expected file to still exist after rand.Read failure, but it does not")
	}
}

func TestShred_WriteAtFails(t *testing.T) {

	content := []byte("writeAt will fail. You did not expect that did you ? :)")
	path := writeTempFile(t, content, 0644)

	// Replace function and defer restore
	originalWriteAt := osWriteAt
	osWriteAt = func(file *os.File, data []byte, offset int64) (int, error) {
		return 0, errors.New("simulated writeAt failure")
	}
	defer func() { osWriteAt = originalWriteAt }()

	// Call the Shred function
	shredResult, err := Shred(path)
	if err == nil {
		t.Fatalf("Expected error due to writeAt failure, but got nil. Result is %v", shredResult)
	}

	// Check that error is the one we expect
	if !errors.Is(err, ErrWriteFailed) {
		t.Fatalf("Expected ErrWriteFailed due to writeAt failure, got: %v", err)
	}

	// Check that file is still there!
	if _, err := os.Stat(path); os.IsNotExist(err) {
		t.Fatalf("Expected file to still exist after writeAt failure, but it does not")
	}
}
