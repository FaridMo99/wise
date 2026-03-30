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

func getCurrentCommit() (string, error) {
    branchName, err := readWiseDirFile(HeadFile)
    if err != nil {
		return "", fmt.Errorf("failed to read HEAD at %q to get active branch: %w", HeaderPath, err)
    }

    commitHash, err := readWiseDirFile(filepath.Join(BranchPath, branchName))
    if err != nil {
		return "", fmt.Errorf("failed to read commit hash for branch %q at %s: %w", branchName, BranchPath, err)
    }

    return commitHash, nil
}

func input(prompt string) (string, error) {
    reader := bufio.NewReader(os.Stdin)
    fmt.Print(prompt)
    text, err := reader.ReadString('\n')
	if err != nil {

        return "", fmt.Errorf("failed to read input: %w", err)
    }
    return strings.TrimSpace(text), nil
}

func getCommitData(hash string) (*CommitRecord, error) {
    if hash == "null" || hash == "" {
        return &CommitRecord{Hash: "null"}, nil
    }

    if val, ok := commitCache.Load(hash); ok {
        return val.(*CommitRecord), nil
    }

	content, err := os.ReadFile(filepath.Join(ObjectsPath, hash))
	if err != nil {
		return nil, fmt.Errorf("commit object %q not found in %s: %w", hash, ObjectsPath, err)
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

func hasWiseDir(dirname string, shouldHaveDir bool) error {
    _, err := os.Stat(dirname)

    if err != nil {
        if os.IsNotExist(err) {
            if shouldHaveDir {
                return ErrNoRepo
            }
            return nil
        }
        return fmt.Errorf("failed to read metadata: %w", err)
    }

    if !shouldHaveDir {
        return ErrRepoExists
    }
    
    return nil
}

func getCurrentFiles() ([]os.DirEntry, error) {
    entries, err := os.ReadDir(".")
    if err != nil {
        return nil, fmt.Errorf("failed to list current directory: %w", err)
    }

    var commitQty int
    for _, entry := range entries {
        if entry.Name() == WiseDir {
            continue
        }
        commitQty++
    }

    if commitQty == 0 {
        return nil, ErrNothingToCommit
    }

    return entries, nil
}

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
		return "", fmt.Errorf("failed to read wise metadata [%s]: %w", filename, err)
	}

	return string(header), nil
}

func createHash(inputs ...[]byte) string {
	hasher := sha1.New()
	for _, b := range inputs {
		hasher.Write(b)
	}
	return hex.EncodeToString(hasher.Sum(nil))
}

func createBlobs(files []string) (CommitChanges, error) { 
    commitChanges := CommitChanges{
        filenames:    nil,
        totalChanges: 0,
    }

    wg := new(sync.WaitGroup)
    mutex := new(sync.Mutex)
    sem := make(chan struct{}, 100)
    
    errChan := make(chan error, len(files))

    for _, file := range files {
        if file == WiseDir {
            continue
        }
        wg.Add(1)
        go func(f string) {
            sem <- struct{}{}
            defer func() { <-sem }() 
            
            if err := createBlob(f, &commitChanges, wg, mutex); err != nil {
                errChan <- err
            }
        }(file)
    }
    
    wg.Wait()
    close(errChan)

    if len(errChan) > 0 {
        return commitChanges, <-errChan
    }

    sort.Strings(commitChanges.filenames)
    return commitChanges, nil
}

func createBlob(path string, commitChanges *CommitChanges, wg *sync.WaitGroup, mutex *sync.Mutex) error {
    defer wg.Done()
    
    content, err := os.ReadFile(path)
    if err != nil { 
        return fmt.Errorf("failed to read file %q: %w", path, err) 
    }

    info, err := os.Stat(path)
    if err != nil { 
        return fmt.Errorf("failed to stat file %q: %w", path, err) 
    }

    blobHash := createHash(content, []byte(path), []byte(fmt.Sprint(info.Size())))
    blobPath := filepath.Join(ObjectsPath, blobHash)
    
    _, err = os.Stat(blobPath)
    if os.IsNotExist(err) {
        err = os.WriteFile(blobPath, content, 0644)
        if err != nil { 
            return fmt.Errorf("failed to save blob for %q: %w", path, err) 
        }
        
        mutex.Lock()
        commitChanges.totalChanges++
        mutex.Unlock()
    }

    mutex.Lock()
    commitChanges.filenames = append(commitChanges.filenames, fmt.Sprintf("%s:%s", path, blobHash))
    mutex.Unlock()

    fmt.Printf("Committed %s\n", path)
    return nil
}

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

func printBranch(name, current string) {
    prefix := "  "
    if name == current {
        prefix = "* "
    }
    fmt.Printf("%s%s\n", prefix, name)
}

func restoreCommit(commitHash string) error {
    record, err := getCommitData(commitHash)
    if err != nil { return err }

    currentEntries, err := os.ReadDir(".")
	if err != nil {
    return fmt.Errorf("could not find .wise repo: %w", err)
	}

    for _, entry := range currentEntries {
		if entry.Name() == WiseDir { continue }
    if err := os.RemoveAll(entry.Name()); err != nil {
        return fmt.Errorf("failed to clear working directory at %q: %w", entry.Name(), err)
    }
    }

    wg := new(sync.WaitGroup)
    semaphore := make(chan struct{}, 100)
	errChan := make(chan error, len(record.Filenames))

    for _, entry := range record.Filenames {
        wg.Add(1)
        go func(data string) {
            semaphore <- struct{}{}
            defer func() { <-semaphore; wg.Done() }()

            parts := strings.Split(data, ":")
            if len(parts) < 2 { return }
            filePath := parts[0]
            blobHash := parts[1]

			if err := os.MkdirAll(filepath.Dir(filePath), 0755); err != nil {
				errChan <- fmt.Errorf("failed to create directory for %q: %w", filePath, err)
				return
			}

            src := filepath.Join(ObjectsPath, blobHash)
			content, err := os.ReadFile(src)
			if err != nil {
				errChan <- fmt.Errorf("restore failed: could not read object %s: %w", blobHash, err)
				return
			}
			if err := os.WriteFile(filePath, content, 0644); err != nil {
				errChan <- fmt.Errorf("restore failed: could not write to %s: %w", filePath, err)
				return
			}
        }(entry)
    }

	wg.Wait()
    close(errChan) 

    if len(errChan) > 0 {
        return <-errChan 
    }
    return nil
}

func switchBranch(branchName, branchFilePath string) error {

		if branchName == "" {
			return ErrEmptyBranch
		}

		if _, err := os.Stat(branchFilePath); os.IsNotExist(err) {
			return fmt.Errorf("branch %q does not exist", branchName)
		}

		commit,err := getCurrentCommit()
		if err != nil {
			return fmt.Errorf("could not determine current commit: %w", err)
		}

		currentCommitRecord, err := getCommitData(commit)
		if err != nil {
			return err
		}

		paths,err := getAllFilePaths()
		if err != nil {
			return err
		}
		
        currentChanges, err := createBlobs(paths)
		if err != nil {
    		return err
		}

		changedFiles := compareHashedFilenames(currentCommitRecord.Filenames, currentChanges.filenames)

		if len(changedFiles) > 0 {
			fmt.Printf("There are %d uncommited changes, do you want to discard or commit these before switching Branches? c for commit, d for discard", len(changedFiles))
			choice, err:= input("")
			if err != nil {
				return err
			}

			switch strings.ToLower(choice) {
				case "c":
					msg, err := input("Commit Message: ")
								if err != nil {
				return err
			}
					if msg == "" {
						return fmt.Errorf("invalid message")
					}
					if _,err := currentChanges.Save(msg); err != nil {
						return err
					}
					fmt.Println("Changes committed.")
				
				case "d":
					fmt.Println("Discarding local changes...")
					// Logic-wise, we just proceed to the restore step below, 
					// which overwrites the current files.

				default:
					return fmt.Errorf("Unknown choice. Aborting switch.")
				}
        	}
		
		commitHash, err := os.ReadFile(branchFilePath)
		if err != nil {
			return fmt.Errorf("failed to read destination branch file %q: %w", branchFilePath, err)
		}

		branchCommitRecord, err := getCommitData(string(commitHash))
		if err != nil {
			return err
		}

		if err := restoreCommit(branchCommitRecord.Hash); err != nil {
			return fmt.Errorf("aborting switch: restore failed: %w", err)
		}

		// update HEAD to point to the new branch name
		err = os.WriteFile(HeaderPath, []byte(branchName), 0644)
		if err != nil {
			return err
		}

		return nil
}

func createBranch(branchName, branchFilePath string) error {
		if branchName == "" {
			return fmt.Errorf("branch name required")
		}

		if len(strings.Split(branchName, " ")) > 1 {
			return fmt.Errorf("only one branchname")
		}

		if _, err := os.Stat(branchFilePath); err == nil {
			return fmt.Errorf("branch %s already exists", branchName)
		}

		currentHash, err := getCurrentCommit()
		if err != nil {
			return err
		}

		err = os.WriteFile(branchFilePath, []byte(currentHash), 0644)
		if err != nil {
			return err
		}

		return nil
}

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
		errChan := make(chan error, len(otherBranches))

		for _, branch := range otherBranches {
			if branch.Name() == branchName {
				continue
			}

			wg.Add(1)
			go func(name string) {
				defer wg.Done()
				h, err := os.ReadFile(filepath.Join(BranchPath, name))
				if err != nil { 
            errChan <- fmt.Errorf("safety check failed: could not read branch %q: %w", name, err)
            return 
        }
				
				history := getHistory(string(h))

				mu.Lock()
				for k := range history {
					usedCommits[k] = true
				}
				mu.Unlock()
			}(branch.Name())
		}

		wg.Wait()

		close(errChan)
   		if len(errChan) > 0 {
        	return <-errChan 
    	}

		wgg := new(sync.WaitGroup)
		sem := make(chan struct{}, 100)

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
			return fmt.Errorf("failed to delete branch file %q: %w", branchName, er)
		}

		return nil
}

func showBranches() error {
    files, err := os.ReadDir(BranchPath)
    if err != nil {
		return fmt.Errorf("could not list branches in %s: %w", BranchPath, err)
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

func getAllFilePaths() ([]string, error) {
    var paths []string

    ignoredList := filesAndDirsToIgnore()
    ignoredMap := make(map[string]struct{})
    for _, name := range ignoredList {
        ignoredMap[name] = struct{}{}
    }

    err := filepath.WalkDir(".", func(path string, d os.DirEntry, err error) error {
        if err != nil {
			return fmt.Errorf("error accessing path %q: %w", path, err)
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

func filesAndDirsToIgnore() []string {
	ignoredFiles := []string{WiseDir}
	ignoredFiles = append(ignoredFiles, readWiseIgnore()...)

	return ignoredFiles
}