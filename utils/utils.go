package utils

import (
	"bufio"
	"crypto/sha1"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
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
// Add this to your global var block at the top of the file
func getCommitData(hash string) (*CommitRecord, error) {
    if hash == "null" || hash == "" {
        return &CommitRecord{Hash: "null"}, nil
    }

    if val, ok := commitCache.Load(hash); ok {
        return val.(*CommitRecord), nil
    }

    content, err := os.ReadFile(filepath.Join(ObjectsPath, hash))
    if err != nil {
        return &CommitRecord{}, err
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

    commitCache.Store(hash, &record)

    return &record, nil
}

// Checks if current dir has .wise dir and depending on argument exits with status code 1 or returns nil
func hasWiseDir(shouldHaveDir bool) error {
    _, err := os.Stat(WiseDir)
    dirExists := !os.IsNotExist(err)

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
// Reads file inside wise dir, takes filename to read as argument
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
func createBlobs(files []string) CommitChanges {
	commitChanges := CommitChanges{
		filenames:    nil,
		totalChanges: 0,
	}

	wg := new(sync.WaitGroup)
	mutex := new(sync.Mutex)
	sem := make(chan struct{}, 100)

	for _, file := range files {
        if file == WiseDir {
            continue
        }
        wg.Add(1)
        go func(f string) {
            sem <- struct{}{}
            defer func() { <-sem }() 
            err := createBlob(f, &commitChanges, wg, mutex)

			if err != nil {
				//error handle here
			}
        }(file)
    }
    wg.Wait()
	sort.Strings(commitChanges.filenames)

	fmt.Printf("\nCommited %d Files\n", commitChanges.totalChanges)
	return commitChanges
}

// Creates hash from content, type, size and filename as filename
// Compares if it already exists in .wise dir == (no changes)
func createBlob(path string, commitChanges *CommitChanges, wg *sync.WaitGroup, mutex *sync.Mutex) error {
    defer wg.Done()
    
    content, err := os.ReadFile(path)
    if err != nil { return err }

    info, err := os.Stat(path)
    if err != nil { return err }

    blobHash := createHash(content, []byte(path), []byte(fmt.Sprint(info.Size())))

    blobPath := filepath.Join(ObjectsPath, blobHash)
    _, err = os.Stat(blobPath)

    if os.IsNotExist(err) {
        err = os.WriteFile(blobPath, content, 0644)
        if err != nil { return err }
        
        mutex.Lock()
        commitChanges.totalChanges++
        mutex.Unlock()
    }

    mutex.Lock()
    commitChanges.filenames = append(commitChanges.filenames, fmt.Sprintf("%s:%s", path, blobHash))
    mutex.Unlock()

    fmt.Printf("Commited %s\n", path)
    return nil
}

// Compares files, returns slice of changed files.
// If no files changed, an empty slice is returned.
func compareHashedFilenames(commitFilenames Filenames, workingDirFilenames Filenames) Filenames {
    commitMap := make(map[string]struct{}, len(commitFilenames))
    for _, hash := range commitFilenames {
        commitMap[hash] = struct{}{}
    }

    workingMap := make(map[string]struct{}, len(workingDirFilenames))
    for _, hash := range workingDirFilenames {
        workingMap[hash] = struct{}{}
    }

    var changed Filenames

    for _, hash := range workingDirFilenames {
        if _, exists := commitMap[hash]; !exists {
            changed = append(changed, hash)
        }
    }

    for _, hash := range commitFilenames {
        if _, exists := workingMap[hash]; !exists {
            changed = append(changed, hash)
        }
    }

    return changed
}

// Print branches in proper format
// Takes the branch name and current branch as arguments
func printBranch(name, current string) {
    prefix := "  "
    if name == current {
        prefix = "* "
    }
    fmt.Printf("%s%s\n", prefix, name)
}

// Restores a commit on the current working dir, takes the target commits name as argument
func restoreCommit(commitHash string) error {
    record, err := getCommitData(commitHash)
    if err != nil { return err }

    fmt.Printf("Restoring project to state at commit: %s\n", commitHash)

    // 1. Clear current directory (except .wise)
    currentEntries, _ := os.ReadDir(".")
    for _, entry := range currentEntries {
        if entry.Name() == WiseDir { continue }
        os.RemoveAll(entry.Name())
    }

    // 2. Restore Files
    wg := new(sync.WaitGroup)
    semaphore := make(chan struct{}, 100)

    for _, entry := range record.Filenames {
        wg.Add(1)
        go func(data string) {
            semaphore <- struct{}{}
            defer func() { <-semaphore; wg.Done() }()

            // Split path:hash
            parts := strings.Split(data, ":")
            if len(parts) < 2 { return }
            filePath := parts[0]
            blobHash := parts[1]

            // Create subdirectories if they don't exist
            os.MkdirAll(filepath.Dir(filePath), 0755)

            src := filepath.Join(ObjectsPath, blobHash)
            content, err := os.ReadFile(src)
            if err != nil { return }
            
            os.WriteFile(filePath, content, 0644) 
        }(entry)
    }
    wg.Wait()
    return nil
}

// Switches Branches, takes the target branch name and the filepath to the branch as arguments
func switchBranch(branchName, branchFilePath string) error {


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

		paths,err := getAllFilePaths()
		if err != nil {
			return err
		}
        currentChanges := createBlobs(paths)

		//compare
		changedFiles := compareHashedFilenames(currentCommitRecord.Filenames, currentChanges.filenames)

		// if changes ask to discard current changes or commit and switch
		if len(changedFiles) > 0 {
			fmt.Printf("There are %d uncommited changes, do you want to discard or commit these before switching Branches? c for commit, d for discard", len(changedFiles))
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
		
		commitHash, err := os.ReadFile(branchFilePath)
		if err != nil {
			return  err
		}

		branchCommitRecord, err := getCommitData(string(commitHash))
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
		return nil
}

// Creates a Branch, takes the target branch name and the filepath to the branch as arguments
func createBranch(branchName, branchFilePath string) error {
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

		return nil
}
// Deletes a Branch, takes the target branch name and the filepath to the branch as arguments
func deleteBranch(branchName, branchFilePath string) error {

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

		otherBranches, _ := os.ReadDir(BranchPath)

		usedCommits := make(map[string]bool)
		mu := new(sync.Mutex)
		wg := new(sync.WaitGroup)

		// fan out pattern
		for _, branch := range otherBranches {
			if branch.Name() == branchName {
				continue
			}

			wg.Add(1)
			go func(name string) {
				defer wg.Done()
				h, err := os.ReadFile(filepath.Join(BranchPath, name))
				if err != nil { return }
				
				history := getHistory(string(h))

				mu.Lock()
				for k := range history {
					usedCommits[k] = true
				}
				mu.Unlock()
			}(branch.Name())
		}
		wg.Wait()

		wgg := new(sync.WaitGroup)
		sem := make(chan struct{}, 100)
		// Delete commits unique to this branch, maybe concurrency here
		for commitHash := range getHistory(string(branchRecentCommitHash)) {
            if !usedCommits[commitHash] {
                wgg.Add(1)
                go func(h string) {
                    sem <- struct{}{}
                    defer func() { <-sem; wgg.Done() }()
                    os.Remove(filepath.Join(ObjectsPath, h))
                }(commitHash)
            }
        }

		wgg.Wait()

		er := os.Remove(branchFilePath)
		if er != nil {
			return fmt.Errorf("failed to delete branch: %v", er)
		}
		fmt.Printf("Deleted branch %s\n", branchName)

		return nil
}
// Shows all branches
func showBranches() error {
    files, err := os.ReadDir(BranchPath)
    if err != nil {
        return err
    }

    currentBranch, _ := readWiseDirFile(HeadFile)
    
    fmt.Println("Branches:")

    if len(files) < 100 {
        for _, f := range files {
            printBranch(f.Name(), currentBranch)
        }
    } else {
        var wg sync.WaitGroup
        for _, f := range files {
            wg.Add(1)
            go func(name string) {
                defer wg.Done()
                printBranch(name, currentBranch)
            }(f.Name())
        }
        wg.Wait()
    }
    return nil
}

// Recursively finds all files in the current directory
// skipping the ignored dirs and files
func getAllFilePaths() ([]string, error) {
    var paths []string

    ignoredList := filesAndDirsToIgnore()
    ignoredMap := make(map[string]struct{})
    for _, name := range ignoredList {
        ignoredMap[name] = struct{}{}
    }

    err := filepath.WalkDir(".", func(path string, d os.DirEntry, err error) error {
        if err != nil {
            return err
        }

        if _, exists := ignoredMap[d.Name()]; exists {
            if d.IsDir() {
                return filepath.SkipDir 
            }
            return nil 
        }

        if !d.IsDir() {
            paths = append(paths, path)
        }
        
        return nil
    })

    if len(paths) == 0 {
        return nil, fmt.Errorf("no files found to commit")
    }

    return paths, err
}

// Reads the .wiseignore file and returns the files listed or empty slice if no file found or no entries
func readWiseIgnore() []string {
    var filesNotToSave []string

    file, err := os.Open(WiseIgnore)
    if err != nil {
        return filesNotToSave
    }
    defer file.Close()

    scanner := bufio.NewScanner(file)
    for scanner.Scan() {
        line := strings.TrimSpace(scanner.Text())
        
        if line == "" || strings.HasPrefix(line, "#") {
            continue
        }
        
        filesNotToSave = append(filesNotToSave, line)
    }

    return filesNotToSave
}

// Returns all the file and dir names of files that should not be committed, empty slice if none
func filesAndDirsToIgnore() []string {
	ignoredFiles := []string{WiseDir}
	ignoredFiles = append(ignoredFiles, readWiseIgnore()...)

	return ignoredFiles
}