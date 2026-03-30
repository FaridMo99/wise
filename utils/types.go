package utils

import (
	"crypto/sha1"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

type Filenames []string

type CommitChanges struct {
	filenames    Filenames
	totalChanges int
}

type CommitRecord struct {
	Hash      string
	Parent    string
	Comment   string
	Timestamp string
	Filenames Filenames
}

// Creates hashes for filename, creates the files with its content and metadata and moves Head to point to new commit
func (c *CommitChanges) Save(comment string) error {
	//read branch
	branch, err := readWiseDirFile(HeadFile)
	if err != nil {
		return err
	}

	//get commit hash
	branchHeadFilePath := filepath.Join(BranchPath, branch)
	header, err := os.ReadFile(branchHeadFilePath)
	if err != nil {
		return err
	}

	// create the filename hash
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
		return err
	}

	err = os.WriteFile(branchHeadFilePath, []byte(hash), 0644)
	if err != nil {
		return err
	}

	return nil
}

const (
	WiseDir string    = ".wise"
	ObjectsDir  string = "objects"
	HeadFile  string = "HEAD"
	MainFile string  = "main"
	WiseIgnore string = ".wiseignore"
)

var (
	HeaderPath  = filepath.Join(WiseDir, HeadFile)
	ObjectsPath = filepath.Join(WiseDir, ObjectsDir)
	BranchPath  = filepath.Join(WiseDir, "refs", "heads")
	MainPath    = filepath.Join(BranchPath, MainFile)
)

var commitCache sync.Map
