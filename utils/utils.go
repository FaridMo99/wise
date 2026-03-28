package utils

import (
	"crypto/sha1"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"sync"
	"time"
)

type CommitChanges struct {
	filenames []string
	totalChanges int
}

type CommitRecord struct {
    Hash      string
    Parent    string
    Comment   string
    Timestamp string
    Filenames []string
}


// currently in commit not handled if a file is a dir, if its a dir it should commit its child files and if there are dirs then their childs etc.


const (
    WiseDir    = ".wise"
    ObjectsDir = "objects"
    HeadFile   = "HEAD"
)

var (
    HeaderPath  = filepath.Join(WiseDir, HeadFile)
    ObjectsPath = filepath.Join(WiseDir, ObjectsDir)
)

// Get the content of a commited file
func getCommitData(hash string) (CommitRecord, error) {
    content, err := os.ReadFile(filepath.Join(ObjectsPath, hash))
    if err != nil {
        return CommitRecord{}, err
    }

    lines := strings.Split(string(content), "\n")
    record := CommitRecord{Hash: hash}
    isFileSection := false

    for _, line := range lines {
        if line == "" { continue }

        if line == "files:" {
            isFileSection = true
            continue
        }

        if isFileSection {
            record.Filenames = append(record.Filenames, line)
            continue
        }

        if strings.HasPrefix(line, "parentCommit: ") {
            record.Parent = strings.TrimPrefix(line, "parentCommit: ")
        } else if strings.HasPrefix(line, "commitComment: ") {
            record.Comment = strings.TrimPrefix(line, "commitComment: ")
        } else if strings.HasPrefix(line, "created: ") {
            record.Timestamp = strings.TrimPrefix(line, "created: ")
        }
    }

    return record, nil
}
// Checks if current dir has .wise dir and depending on argument exits with status code 1 or returns nil
func hasWiseDir(shouldHaveDir bool) error {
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

func readWiseDirFile(filename string) (string, error) {
	header, err := os.ReadFile(filepath.Join(WiseDir, filename))
    if err != nil {
        return "", err
    }

	return string(header), nil
}

// Creates .wise directory and header file that points to current commit (no commits yet so nil initially)
func InitCmd() error {
    if err := hasWiseDir(false); err != nil {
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
func createHash(inputs ...[]byte) string {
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
	blobHash := createHash(content, []byte(file.Name()), []byte(fmt.Sprint(info.Size())))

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
    header, err := readWiseDirFile(HeadFile)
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
	err := hasWiseDir(true)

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
    if err := hasWiseDir(true); err != nil {
        return err
    }

    header, err := readWiseDirFile(HeadFile)
    if err != nil {
        return err
    }

    separator := strings.Repeat("*", 30) 

    switch flag {
    case "":
        if header == "null" || header == "" {
            fmt.Println("You have no commits yet.")
            return nil
        }
        
        content, err := getCommitData(header) 
        if err != nil {
            return err
        }

        fmt.Println(separator)
        fmt.Println("Current Commit:")
        fmt.Printf("Hash:    %s\n", header)
        fmt.Printf("Date:    %s\n", content.Timestamp)
        fmt.Printf("Message: %s\n", content.Comment)
        fmt.Println(separator)

    case "-a":
        if header == "null" || header == "" {
            fmt.Println("No history to show.")
            return nil
        }

        fmt.Println("Full Commit History:")
        currentHash := header

        for currentHash != "null" && currentHash != "" {
            content, err := getCommitData(currentHash)
            if err != nil {
                fmt.Printf("Error reading commit %s: %v\n", currentHash, err)
                break
            }

            fmt.Println(separator)
            fmt.Printf("Commit:  %s\n", currentHash)
            fmt.Printf("Date:    %s\n", content.Timestamp)
            fmt.Printf("Message: %s\n", content.Comment)
            
            currentHash = content.Parent
        }
        fmt.Println(separator)

	case "-c":
        if header == "null" {
            fmt.Println("No previous commit to compare against.")
            return nil
        }

        files, _ := os.ReadDir(".")
        currentChanges := createBlobs(files) 

        lastCommit, err := getCommitData(header)
        if err != nil {
            return err
        }

        if reflect.DeepEqual(currentChanges.filenames, lastCommit.Filenames) {
            fmt.Println("Working directory clean. No changes since last commit.")
        } else {
            fmt.Println("Changes detected! Your working directory differs from HEAD.")
        }

    case "-h", "--help":
        fmt.Println("Usage: wise log [flag]")
        fmt.Println("Flags:")
        fmt.Println("  (none)    Show the most recent commit")
        fmt.Println("  -a        Show all commits (History Walk)")
        fmt.Println("  -c        Compare current directory to last commit")
        fmt.Println("  -h        Show this help message")

    default:
        fmt.Println("Unknown flag. Use '-h' for help.")
    }

    return nil
}

// show changes between two commits (basically open files, highlight lines with changes)
func DiffCmd(commitOneFilename string, commitTwoFilename string) error {
	err := hasWiseDir(true)

	if err != nil {
		return err
	}

	return nil

	//Check if commits exist
	commitOneRecord, err := getCommitData(commitOneFilename)

	if err != nil {
		//make this a custom error commitnotfound
		fmt.Printf("\nCommit %s not found\n", commitOneFilename)
		return err
	}

	commitTwoRecord, err := getCommitData(commitTwoFilename)

	if err != nil {
		//make this a custom error commitnotfound
		fmt.Printf("\nCommit %s not found\n", commitTwoFilename)
		return err
	}

	//at this point have both commit files,
	//check hashes from one file through concurrency with other file, ones that dont match or exist are different,
	//get the different ones content



	return nil
}


// allow branch creation
// switch between branches
// switching only possible if commited changes, else ask if you want to commit or otherwise lose changes
// merge branches, ask which is source of truth and overwrites old branch at point of splitting
func BranchCmd() error {
	err := hasWiseDir(true)

	if err != nil {
		return err
	}


	return nil
}