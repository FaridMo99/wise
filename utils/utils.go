package utils

import (
	"bufio"
	"crypto/sha1"
	"encoding/hex"
	"fmt"
	"go/scanner"
	"os"
	"path/filepath"
	"reflect"
	"sort"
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

// creates hashes for filename, creates the files with its content and metadata and moves Head to point to new commit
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
)

var (
	HeaderPath  = filepath.Join(WiseDir, HeadFile)
	ObjectsPath = filepath.Join(WiseDir, ObjectsDir)
	BranchPath  = filepath.Join(WiseDir, "refs", "heads")
	MainPath    = filepath.Join(BranchPath, MainFile)
)

// Get the current commit hash
func getCurrentCommit() (string, error) {
	branchName, err := readWiseDirFile(HeadFile)

	if err != nil {
		return "", err
	}
	return readWiseDirFile(filepath.Join(BranchPath, branchName))
}

// Get CLI input
func input(prompt string) string {
    reader := bufio.NewReader(os.Stdin)
    fmt.Print(prompt)
    text, _ := reader.ReadString('\n')
    return strings.TrimSpace(text)
}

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
		if line == "" {
			continue
		}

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

// Get the files in current directory
func getCurrentFiles() ([]os.DirEntry, error) {
	files, err := os.ReadDir(".")

	if err != nil {
		return nil,err
	}

	if len(files) == 1 && files[0].Name() == WiseDir {
		fmt.Println("No Files or Directories to commit")
		os.Exit(1)
		return nil,err
	}

	return files,nil
}

// Get the full commit history, can only look upwards not downwards since commits only have pointer to parent
func getHistory(startHash string) map[string]bool {
    history := make(map[string]bool)
    current := startHash
    for current != "null" && current != "" {
        history[current] = true
        record, err := getCommitData(current)
        if err != nil { break }
        current = record.Parent
    }
    return history
}

func readWiseDirFile(filename string) (string, error) {
	header, err := os.ReadFile(filepath.Join(WiseDir, filename))
	if err != nil {
		return "", err
	}

	return string(header), nil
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
		filenames:    nil,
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
	return commitChanges
}

// Creates hash from content, type, size and filename as filename
// Compares if it already exists in .wise dir == (no changes)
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

// Compares files, returns slice of changes files, if no files changed empty slice gets returned
func compareHashedFilenames(dirOne *Filenames, dirTwo *Filenames) Filenames {
	//use goroutine

	return make([]string, 0, 1)
}


func restoreCommit(commitHash string) error {

    record, err := getCommitData(commitHash)
    if err != nil {
        return fmt.Errorf("Commit %s not found", commitHash)
    }

    // Restore the commit
    fmt.Printf("Restoring project to state at commit: %s\n", commitHash)

    // Clear current directory
    currentEntries, _ := os.ReadDir(".")
    for _, entry := range currentEntries {
        if entry.Name() == WiseDir { continue }
        os.RemoveAll(entry.Name())
    }

    // Restore from Objects
    for _, blobHash := range record.Filenames {
        src := filepath.Join(ObjectsPath, blobHash)
        content, _ := os.ReadFile(src)
        
        // LIMITATION: As noted before, we need a Name:Hash map 
        // to restore the original filenames! also do things concurrently 
        os.WriteFile(blobHash, content, 0644) 
    }

	return nil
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

	if err := os.MkdirAll(BranchPath, 0755); err != nil {
		return err
	}

	f, err := os.Create(HeaderPath)
	if err != nil {
		return err
	}
	defer f.Close()

	_, err = f.WriteString(MainFile)
	if err != nil {
		return err
	}

	file, err := os.Create(MainPath)
	if err != nil {
		return err
	}
	defer file.Close()

	_, err = file.WriteString("null")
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
	files,err := getCurrentFiles()
	if err != nil {
		return err
	}

	//create hashes of files and store, some are folders so gotta be looping
	// maybe use pointer here, check what exactly
	commitChanges := createBlobs(files)

	if commitChanges.totalChanges == 0 {
		fmt.Println("No Changes Detected")
		os.Exit(1)
	}

	// if totalchanges > 0, create commit file, move header pointer
	er := commitChanges.Save(comment)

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

	currentHash, err := getCurrentCommit()
	if err != nil {
		return err
	}

	separator := strings.Repeat("*", 30)

	switch flag {
	case "":
		if currentHash == "null" || currentHash == "" {
			fmt.Println("You have no commits yet.")
			return nil
		}

		content, err := getCommitData(currentHash)
		if err != nil {
			return err
		}

		fmt.Println(separator)
		fmt.Println("Current Commit:")
		fmt.Printf("Hash:    %s\n", currentHash)
		fmt.Printf("Date:    %s\n", content.Timestamp)
		fmt.Printf("Message: %s\n", content.Comment)
		fmt.Println(separator)

	case "-a":
		if currentHash == "null" || currentHash == "" {
			fmt.Println("No history to show.")
			return nil
		}

		fmt.Println("Full Commit History:")
		currentHash := currentHash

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
		if currentHash == "null" {
			fmt.Println("No previous commit to compare against.")
			return nil
		}

		files, _ := os.ReadDir(".")
		currentChanges := createBlobs(files)

		lastCommit, err := getCommitData(currentHash)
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

func BranchCmd(flag string, branchName string) error {
	err := hasWiseDir(true)

	if err != nil {
		return err
	}

	branchFilePath := filepath.Join(BranchPath, branchName)

	switch flag {
	case "":
		//show branches, concurrent read of head files
		files, err := os.ReadDir(BranchPath)
		if err != nil {
			return err
		}

		currentBranch, _ := readWiseDirFile(HeadFile)

		fmt.Println("Branches:")
		for _, f := range files {
			prefix := "  "
			if f.Name() == currentBranch {
				prefix = "* "
			}
			fmt.Printf("%s%s\n", prefix, f.Name())
		}

	case "-c":
		// Create branche, initially point to current commit
		if branchName == "" {
			return fmt.Errorf("branch name required")
		}

		if len(strings.Split(branchName, " ")) > 1 {
			return fmt.Errorf("only one branchname")
		}

		// Check if it already exists
		if _, err := os.Stat(branchFilePath); err == nil {
			return fmt.Errorf("branch %s already exists", branchName)
		}

		// Get current commit hash to point the new branch to
		currentHash, err := getCurrentCommit()
		if err != nil {
			return err
		}

		// Write commit hash onto branch file
		err = os.WriteFile(branchFilePath, []byte(currentHash), 0644)
		if err != nil {
			return err
		}
		fmt.Printf("Created branch %s at %s\n", branchName, currentHash)

	case "-s":
		// switch branch
		if branchName == "" {
			return fmt.Errorf("branch name required")
		}

		// Check if target branch exists
		if _, err := os.Stat(branchFilePath); os.IsNotExist(err) {
			return fmt.Errorf("branch %s does not exist", branchName)
		}

		// Get current working dir filenames hashed
		commit,err := getCurrentCommit()
		if err != nil {
			return err
		}

		currentCommitRecord, err := getCommitData(commit)
		if err != nil {
			return err
		}

		files, _ := os.ReadDir(".")
        currentChanges := createBlobs(files)

		//compare
		changedFiles := compareHashedFilenames(&currentCommitRecord.Filenames, &currentChanges.filenames)

		// if changes ask to discard current changes or commit and switch
		if len(changedFiles) > 0 {
			fmt.Println("There are %d uncommited changes, do you want to discard or commit these before switching Branches? c for commit, d for discard")
			choice := input("")

			switch strings.ToLower(choice) {
				case "c":
					msg := input("Commit Message: ")
					if msg == "" {
						return fmt.Errorf("invalid message")
					}
					if err := currentChanges.Save(msg); err != nil {
						return err
					}
					fmt.Println("Changes committed.")
				
				case "d":
					fmt.Println("Discarding local changes...")
					// Logic-wise, we just proceed to the restore step below, 
					// which overwrites the current files.

				default:
					fmt.Println("Unknown choice. Aborting switch.")
					os.Exit(1)
				}
        	}
		

		branchCommitRecord, err := getCommitData(branchName)
		if err != nil {
			return err
		}

		er := restoreCommit(branchCommitRecord.Hash)
		if er != nil {
			return er
		}


		// update HEAD to point to the new branch name
		err = os.WriteFile(HeaderPath, []byte(branchName), 0644)
		if err != nil {
			return err
		}

		fmt.Printf("Switched to branch '%s'\n", branchName)

	case "-d":
		//delete branch, should also delete commits that dont exist in other commits from other branch
		if branchName == "main" {
			return fmt.Errorf("cannot delete the main branch")
		}

		currentBranch, _ := readWiseDirFile(HeadFile)
		if branchName == currentBranch {
			return fmt.Errorf("cannot delete the branch you are currently on")
		}

		
		branchRecentCommitHash, err := os.ReadFile(branchFilePath)
		if err != nil {
			return fmt.Errorf("could not read branch file: %v", err)
		}

		//maybe concurrency here
		otherBranches, _ := os.ReadDir(BranchPath)
		usedCommits := make(map[string]bool)
		for _, branch := range otherBranches {
			if branch.Name() == branchName {
				continue
			}
			// maybe concurrency here
			h, _ := os.ReadFile(filepath.Join(BranchPath, branch.Name()))
			for k := range getHistory(string(h)) {
				usedCommits[k] = true
			}
		}

		// Delete commits unique to this branch, maybe concurrency here
		for commitHash := range getHistory(string(branchRecentCommitHash)) {
			if !usedCommits[commitHash] {
				os.Remove(filepath.Join(ObjectsPath, commitHash))
				fmt.Printf("Cleaned up orphaned commit: %s\n", commitHash)
			}
		}
		

		er := os.Remove(branchFilePath)
		if er != nil {
			return fmt.Errorf("failed to delete branch: %v", er)
		}
		fmt.Printf("Deleted branch %s\n", branchName)

	default:
		fmt.Println("Unknown flag. Use '-h' for help.")
	}

	return nil
}

func RestoreCmd(targetHash string) error {
    err := hasWiseDir(true)
    if err != nil {
        return err
    }

    // If targetHash is empty, default to the current commit of the branch
    if targetHash == "" {
        targetHash, err = getCurrentCommit()
        if err != nil || targetHash == "null" {
			fmt.Println("Nothing to restore: no target hash provided and no current commits exist")
			os.Exit(1)
        }
    }

	er := restoreCommit(targetHash)
	if err != nil {
		return er
	}

    return nil
}