package shred

import (
	"crypto/rand"
	"errors"
	"os"
)

//
//									Shred tool in Go
// Implement a Shred(path) function that will overwrite the given file (e.g. “randomfile”) 3 times with
// random data and delete the file afterwards. Note that the file may contain any type of data.
// You are expected to give information about the possible test cases for your Shred function, including
// the ones that you don’t implement - implementing the full test coverage is a bonus.
// In a few lines briefly discuss the possible use cases for such a helper function as well as advantages and
// drawbacks of addressing them with this approach.
//
//

// ------------------------ EXERCISE STARTS HERE ------------------------
// The shred function should do the following steps:
// - Check if user provided path exists
// - Check if path is a file (not a directory, not a symlink not a device node etc... A regular file!)
// - Check if file size is greater than zero (shredding an empty file doesn't make sense). If it is zero, just go on and delete it.
// - Open the file for writing
// - For loop 3 times, reading random data and writing them up to the file for its whole size.
// - Delete the file afterwards as per the comment in the file
//

// Define errors. They shall be used for test observability and to provide more information about the error to the caller.
var ErrNotRegularFile = errors.New("path is not a regular file")
var ErrFileDoesNotExist = errors.New("file does not exist")
var ErrPermissionDenied = errors.New("permission denied")
var ErrWriteFailed = errors.New("failed to write random data")
var ErrDeleteFailed = errors.New("failed to delete file")

// Return values
// Idiomatic way tells to use iota, but i like to explicitly assign the value myself.
const (
	ShredSuccess     = 0 // Shred has overwritten the file content 3 times and then deleted it successfully
	ShredRemovedOnly = 1 // Shred has only removed the file, without writing any random data. This is the case for empty files.
	ShredError       = 2 // Shred encountered an error during the process. Check returned error for more details.
)

// The result of our Shred function.
// Using a structure to improve "Test Observability". I guess MISRA guidelines messed up my brain beyond repair.
type ShredResult struct {
	ErrorCode uint8
	Size      uint32
}

// PRIVATE FUNCTIONS and VARIABLES
var osWriteAt = func(file *os.File, data []byte, offset int64) (int, error) {
	return file.WriteAt(data, offset)
}

var randRead = func(buffer []byte) (int, error) {
	return rand.Read(buffer)
}

// Return the size of the file if it exists and is a regular file, otherwise return an error
func checkPathIsFile(path string) (uint32, error) {
	info, err := os.Stat(path)

	if err != nil {
		return 0, ErrFileDoesNotExist
	}

	if info.Mode().IsRegular() {
		return uint32(info.Size()), nil
	}
	return 0, ErrNotRegularFile
}

// Populate the provided buffer with random data. The buffer is expected to be pre-allocated with the desired size.
func populateBufferWithRandomData(buffer []byte) error {
	_, err := randRead(buffer)
	return err
}

// Write random data to the file in chunks until we have written the desired size. The file is expected to be already opened for writing.
func writeRandomData(file *os.File, size uint32) error {
	// Create pure randomic data.
	// File can be very big, so lets stick with a fixed buffer size and write in chunks until we have "shredded" the whole file.
	const bufferSize = uint32(4096)
	randomData := make([]byte, bufferSize)

	// Write in chunks until we have written the whole file size.
	for written := uint32(0); written < size; {
		// Evaluate current chunk size
		currentChunkSize := bufferSize

		// Check if we are at the end of the file and adjust the chunk size accordingly
		if size-written < uint32(bufferSize) {
			currentChunkSize = size - written
		}

		// Read random data into the buffer
		err := populateBufferWithRandomData(randomData[:currentChunkSize])
		if err != nil {
			return ErrWriteFailed
		}

		if _, err := osWriteAt(file, randomData[:currentChunkSize], int64(written)); err != nil {
			return ErrWriteFailed
		}
		written += currentChunkSize
	}

	// Sync everytime to ensure data is actually written to disk.
	file.Sync()
	return nil
}

// PUBLIC FUNCTIONS
func Shred(path string) (ShredResult, error) {
	// Check if file exists first, otherwise return error
	fileSize, err := checkPathIsFile(path)
	if err != nil {
		return ShredResult{ErrorCode: ShredError}, err
	}

	// If file size is zero, we can just delete it and return
	mustWrite := fileSize > 0

	if mustWrite {
		// Open the file for writing
		file, err := os.OpenFile(path, os.O_WRONLY, 0)
		if err != nil {
			return ShredResult{ErrorCode: ShredError}, ErrPermissionDenied
		}
		defer file.Close()

		// For loop 3 times, writing random data up to the file size
		// Typically, it is recommended to do the following sequences (rule of 3):
		// - Write all 0x00 bytes
		// - Write all 0xFF bytes
		// - Write random bytes
		// ... however, exercise is explicitly asking for random data. So i don't complain and just do it.
		// "You are not paid to think" (Futurama quote)
		for range 3 {
			writeErr := writeRandomData(file, fileSize)
			if writeErr != nil {
				return ShredResult{ErrorCode: ShredError}, writeErr
			}
		}
	}

	// Delete the file afterwards
	if err := os.Remove(path); err != nil {
		return ShredResult{ErrorCode: ShredError}, ErrDeleteFailed
	}

	// Finally, Return the result, providing information about the steps.
	if !mustWrite {
		return ShredResult{ErrorCode: ShredRemovedOnly, Size: fileSize}, nil
	}

	return ShredResult{ErrorCode: ShredSuccess, Size: fileSize}, nil
}
