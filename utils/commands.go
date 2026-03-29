package utils

import (
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
)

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

// Creates a commit file with metadata about the commit and saves the working directory inside the .wise/objects dir
func CommitCmd(comment string) error {
	fmt.Println("Checking for changes...")
	//Check existence of .wise dir
	err := hasWiseDir(true)
	if err != nil {
		return err
	}

	//check if there are other files or dirs
	paths,err := getAllFilePaths()
	if err != nil {
		return err
	}

	//create hashes of files and store, some are folders so gotta be looping
	commitChanges := createBlobs(paths)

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
        
        commitChan := make(chan *CommitRecord, 5)
        errChan := make(chan error, 1)

        go func(start string) {
            defer close(commitChan)
            curr := start
            for curr != "null" && curr != "" {
                content, err := getCommitData(curr)
                if err != nil {
                    errChan <- fmt.Errorf("error reading commit %s: %v", curr, err)
                    return
                }
                
                commitChan <- content
                curr = content.Parent
            }
        }(currentHash)

        for record := range commitChan {
            fmt.Println(separator)
            fmt.Printf("Commit:  %s\n", record.Hash)
            fmt.Printf("Date:    %s\n", record.Timestamp)
            fmt.Printf("Message: %s\n", record.Comment)
        }

        // Check if the producer exited because of an error
        select {
        case err := <-errChan:
            return err
        default:
            fmt.Println(separator)
        }

	case "-c":
		if currentHash == "null" {
			fmt.Println("No previous commit to compare against.")
			return nil
		}

		paths,err := getAllFilePaths()
		if err != nil {
			return err
		}
		currentChanges := createBlobs(paths)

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

// Allows for creating, switching and deleting branches, takes the flags and branchName as argument
func BranchCmd(flag string, branchName string) error {
	err := hasWiseDir(true)

	if err != nil {
		return err
	}

	branchFilePath := filepath.Join(BranchPath, branchName)

	switch flag {
	case "":
		return showBranches()
	case "-c":
		return createBranch(branchName, branchFilePath)
	case "-s":
		return switchBranch(branchName, branchFilePath)
	case "-d":
		return deleteBranch(branchName, branchFilePath)
	default:
		fmt.Println("Unknown flag. Use '-h' for help.")
	}

	return nil
}

// Restores a commit on the current working dir, takes the target commits name as argument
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
