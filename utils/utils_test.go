package utils

import (
	"testing"
)

func TestHasWiseDir(t *testing.T) {
	// Tests if the tool correctly detects an existing or missing .wise folder
}

func TestGetCurrentCommit(t *testing.T) {
	// Tests reading the active branch and its current hash from disk
}

func TestGetCommitData(t *testing.T) {
	// Tests parsing the commit object file into a CommitRecord struct
}

func TestGetHistory(t *testing.T) {
	// Tests the recursive retrieval of parent commits
}

func TestReadWiseDirFile(t *testing.T) {
	// Tests reading internal metadata files like HEAD
}

// --- File System & Scanning Tests ---

func TestGetCurrentFiles(t *testing.T) {
	// Tests listing files in the working directory while ignoring .wise
}

func TestGetAllFilePaths(t *testing.T) {
	// Tests the recursive walk of the directory tree
}

func TestReadWiseIgnore(t *testing.T) {
	// Tests parsing the .wiseignore file into a string slice
}

func TestFilesAndDirsToIgnore(t *testing.T) {
	// Tests the combined list of hardcoded and user-defined ignores
}

func TestCreateHash(t *testing.T) {
	// njefnjnppfnne
}

func TestCreateBlobs(t *testing.T) {
	// Tests the fan-out/concurrency logic for multiple files
}

func TestCreateBlob(t *testing.T) {
	// Tests the creation of a single content-addressed object
}

func TestCompareHashedFilenames(t *testing.T) {
	// Tests the diff logic between two sets of file:hash strings
}

func TestCreateBranch(t *testing.T) {
	// Tests writing a new branch reference to refs/heads
}

func TestSwitchBranch(t *testing.T) {
	// Tests the safety checks and state change when moving branches
}

func TestDeleteBranch(t *testing.T) {
	// Tests branch removal and orphaned object cleanup
}

func TestShowBranches(t *testing.T) {
	// Tests the hybrid threshold rendering of branch lists
}

func TestRestoreCommit(t *testing.T) {
	// Tests the reconstruction of the working directory from blobs
}

func TestInput(t *testing.T) {
	// Note: This is tricky to test as it requires mocking os.Stdin
}