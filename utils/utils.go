package utils

import (
	"crypto/sha1"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
	"sync"
)

type CommitChanges struct {
	filenames []string
	totalChanges int
}


// add custom errors rn not eough info
// check if some spots better to give pointers
// print a lot more in the console, be as descriptive as possible, not just on failure
// currently in commit not handled if a file is a dir, if its a dir it should commit its child files and if there are dirs then their childs etc.

// change these to a struct later

const (
    WiseDir    = ".wise"
    ObjectsDir = "objects"
    HeadFile   = "HEAD"
)

var (
    HeaderPath  = filepath.Join(WiseDir, HeadFile)
    ObjectsPath = filepath.Join(WiseDir, ObjectsDir)
)

// Checks if current dir has .wise dir and depending on argument exits with status code 1 or returns nil
func HasWiseDir(shouldHaveDir bool) error {
	files, err := os.ReadDir(".")

	if err != nil {
		return err
	}

	dirExists := false

	for _, file := range files {
		if file.Name() == ".wise" && file.IsDir() {
			dirExists = true
			break
		}
	}

	if dirExists && !shouldHaveDir {
		fmt.Println("Repository already exists")
		os.Exit(1)
	}

	if !dirExists && shouldHaveDir {
		fmt.Println("No Repository found")
		os.Exit(1)
	}

	return nil
}

func GetHeader() (string, error) {
	header, err := os.ReadFile(HeaderPath)
    if err != nil {
        return "", err
    }

	return string(header), nil
}

// Creates .wise directory and header file that points to current commit (no commits yet so nil initially)
func InitCmd() error {
    if err := HasWiseDir(false); err != nil {
        return err
    }

    if err := os.Mkdir(WiseDir, 0755); err != nil {
        return err
    }

    if err := os.Mkdir(filepath.Join(ObjectsPath), 0755); err != nil {
        return err
    }

    f, err := os.Create(HeaderPath)
    if err != nil {
        return err
    }
    defer f.Close()

    _, err = f.WriteString("null")
    return err 
}

// Returns a hashed input as output
func CreateHash(inputs ...[]byte) string {
    hasher := sha1.New()
    for _, b := range inputs {
        hasher.Write(b)
    }
    return hex.EncodeToString(hasher.Sum(nil))
}

// Concurrently creates file copies and returns a struct with metadata about the changes
func createBlobs(files []os.DirEntry) CommitChanges {
	commitChanges := CommitChanges{
		filenames: nil,
		totalChanges: 0,
	}

	wg := new(sync.WaitGroup)
	mutex := new(sync.Mutex)


	for _, file := range files {
        if file.Name() == WiseDir || file.IsDir() {
            continue 
        }
		wg.Add(1)
		// dont forget error handling here
        go createBlob(file, &commitChanges, wg, mutex)
    }


	wg.Wait()
	sort.Strings(commitChanges.filenames)

	fmt.Printf("\nCommited %d Files\n", commitChanges.totalChanges)
	return  commitChanges
}

// creates hash from content, type, size and filename as filename
// compares if it already exists in .wise dir == (no changes)
func createBlob(file os.DirEntry, commitChanges *CommitChanges, wg *sync.WaitGroup, mutex *sync.Mutex) error {
	defer wg.Done()
	// create hash
	content, _ := os.ReadFile(file.Name())
	info, _ := file.Info()
	blobHash := CreateHash(content, []byte(file.Name()), []byte(fmt.Sprint(info.Size())))

	// check if already exists
    blobPath := filepath.Join(ObjectsPath, blobHash)
    _, err := os.Stat(blobPath)

    if os.IsNotExist(err) {
        err = os.WriteFile(blobPath, content, 0644)
        if err != nil {
            return err
        }
		mutex.Lock()
        commitChanges.totalChanges++ 
		mutex.Unlock()
    }

	mutex.Lock()
    commitChanges.filenames = append(commitChanges.filenames, blobHash)
	mutex.Unlock()

	fmt.Printf("Commited %s\n", file.Name())
    
	return nil

}

// creates hashes for filename, creates the files with its content and metadata and moves Head to point to new commit
func createCommitFile(commitChanges *CommitChanges, comment string) error {
    // read parent commit
    header, err := GetHeader()
    if err != nil {
        return err
    }

    // create the filename hash
    hasher := sha1.New()
    for _, name := range commitChanges.filenames {
        hasher.Write([]byte(name))
    }

    hasher.Write([]byte(comment))
    hasher.Write([]byte(time.Now().String()))
    
    hash := hex.EncodeToString(hasher.Sum(nil))

    hashedFilePath := filepath.Join(ObjectsPath, hash)
    
    os.MkdirAll(ObjectsPath, 0755)

    fileContent := fmt.Sprintf("parentCommit: %s\ncommitComment: %s\ncreated: %s\nfiles:\n%s\n",
        string(header),
        comment,
        time.Now().Format(time.RFC3339),
        strings.Join(commitChanges.filenames, "\n"),
    )

    err = os.WriteFile(hashedFilePath, []byte(fileContent), 0644)
    if err != nil {
        return err
    }

    err = os.WriteFile(HeaderPath, []byte(hash), 0644)
    if err != nil {
        return err
    }

    return nil
}


func CommitCmd(comment string) error {
	fmt.Println("Checking for changes...")
	//Check existence of .wise dir
	err := HasWiseDir(true)

	if err != nil {
		return err
	}

	//check if there are other files or dirs
	files, err := os.ReadDir(".")

	if err != nil {
		return err
	}


	if len(files) == 1 && files[0].Name() == WiseDir {
		fmt.Println("No Files or Directories to commit")
		os.Exit(1)
	}

	//create hashes of files and store, some are folders so gotta be looping
	// maybe use pointer here, check what exactly
	commitChanges := createBlobs(files)

	if commitChanges.totalChanges == 0 {
		fmt.Println("No Changes Detected")
		os.Exit(1)
	}

	// if totalchanges > 0, create commit file, move header pointer
	er := createCommitFile(&commitChanges, comment)

	if er != nil {
		return er
	}

	return nil
}

// Logs different commits depending on the flags
func LogCmd(flag string) error {
	err := HasWiseDir(true)
	if err != nil {
		return err
	}

	header, err := GetHeader()

	if err != nil {
		return err
	}

	switch flag {
	case "":
		if header == "null" {
		fmt.Println("You have no Commits yet")
		}
		fmt.Printf("\nCommit: %s\n", header)

		case 
	}

	return nil
}

func DiffCmd() error {
	err := HasWiseDir(true)

	if err != nil {
		return err
	}
}

func BranchCmd() error {
	err := HasWiseDir(true)

	if err != nil {
		return err
	}
}