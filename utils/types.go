package utils

import (
	"crypto/sha1"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

// Filenames is a slice of strings representing "path:hash" mappings for a commit.
type Filenames []string

// CommitChanges represents the summary of a hashing operation,
// including the file list and a count of how many files were actually modified.
type CommitChanges struct {
	filenames    Filenames
	totalChanges int
}

// CommitRecord represents the parsed content of a commit object stored on disk.
type CommitRecord struct {
	Hash      string
	Parent    string
	Comment   string
	Timestamp string
	Filenames Filenames
}

// Save generates a new commit object, stores it in the objects directory, and updates the current branch head.
// Returns the commit hash
func (c *CommitChanges) Save(comment string) (string, error) {
	branch, err := readWiseDirFile(HeadFile)
	if err != nil {
		return "", err
	}

	branchHeadFilePath := filepath.Join(BranchPath, branch)
	header, err := os.ReadFile(branchHeadFilePath)
	if err != nil {
		return "", err
	}

	hasher := sha1.New()
	for _, name := range c.filenames {
		hasher.Write([]byte(name))
	}

	hasher.Write([]byte(comment))
	hasher.Write([]byte(time.Now().String()))

	hash := hex.EncodeToString(hasher.Sum(nil))

	hashedFilePath := filepath.Join(ObjectsPath, hash)

	os.MkdirAll(ObjectsPath, 0755)

	fileContent := fmt.Sprintf("parentCommit: %s\ncommitComment: %s\ncreated: %s\nfiles:\n%s\n",
		header,
		comment,
		time.Now().Format(time.RFC3339),
		strings.Join(c.filenames, "\n"),
	)

	err = os.WriteFile(hashedFilePath, []byte(fileContent), 0644)
	if err != nil {
		return "", fmt.Errorf("failed to write commit object %s: %w", hash, err)
	}

	err = os.WriteFile(branchHeadFilePath, []byte(hash), 0644)
	if err != nil {
		return "", fmt.Errorf("failed to update branch head %q: %w", branch, err)
	}

	return hash, nil
}

const (
	// WiseDir is the root directory for all repository metadata.
	WiseDir string = ".wise"
	// ObjectsDir is the subdirectory where file blobs and commit objects are stored.
	ObjectsDir string = "objects"
	// HeadFile is the name of the file that tracks the current active branch.
	HeadFile string = "HEAD"
	// MainFile is the name of the default primary branch.
	MainFile string = "main"
	// WiseIgnore is the filename used to specify patterns for files to be excluded.
	WiseIgnore string = ".wiseignore"
)

var (
	// HeaderPath is the absolute path to the HEAD file.
	HeaderPath = filepath.Join(WiseDir, HeadFile)
	// ObjectsPath is the absolute path to the objects storage directory.
	ObjectsPath = filepath.Join(WiseDir, ObjectsDir)
	// BranchPath is the base directory for all branch reference files.
	BranchPathInsideWise = filepath.Join("refs", "heads")
	// BranchPath is the base directory for all branch reference files.
	BranchPath = filepath.Join(WiseDir, BranchPathInsideWise)
	// MainPath is the path to the main branch reference file.
	MainPath = filepath.Join(BranchPath, MainFile)
	// Seperator is for the CLI seperating outputs
	Separator string = strings.Repeat("*", 30)
)

// Sentinel Errors
var (
	ErrNoRepo          = errors.New("no repository found (run 'wise init' first)")
	ErrRepoExists      = errors.New("repository already exists")
	ErrNoChanges       = errors.New("no changes detected")
	ErrEmptyBranch     = errors.New("branch name required")
	ErrNothingToCommit = errors.New("no files or directories to commit")
)

// CommitCache stores previously parsed CommitRecords to avoid redundant disk I/O.
var commitCache sync.Map
