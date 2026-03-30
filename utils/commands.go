package utils

import (
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
)

// LogCmd displays commit history or compares the current state based on the provided flag.
type LogCommand struct {
	Separator string
}

func (lc *LogCommand) ShowMostRecentCommit() error {
			if err := hasWiseDir(true); err != nil {
			return err
		}

		currentHash, err := getCurrentCommit()
		if err != nil {
			return err
		}

		if currentHash == "null" || currentHash == "" {
			fmt.Println("You have no commits yet.")
			return nil
		}

		content, err := getCommitData(currentHash)
		if err != nil {
			return err
		}

		fmt.Println(lc.separator)
		fmt.Println("Current Commit:")
		fmt.Printf("Hash:    %s\n", currentHash)
		fmt.Printf("Date:    %s\n", content.Timestamp)
		fmt.Printf("Message: %s\n", content.Comment)
		fmt.Println(lc.separator)

	return nil
}

func (lc *LogCommand) ShowAllCommits() error {
				if err := hasWiseDir(true); err != nil {
			return err
		}

		currentHash, err := getCurrentCommit()
		if err != nil {
			return err
		}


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
                    errChan <- fmt.Errorf("error reading commit %q: %w", curr, err)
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

        close(errChan)
        if err, ok := <-errChan; ok {
            return err
        }

        fmt.Println(separator)


	return nil
}

func (lc *LogCommand) ShowDiffWorkDirMostRecentCommit() error {

				if err := hasWiseDir(true); err != nil {
			return err
		}

		currentHash, err := getCurrentCommit()
		if err != nil {
			return err
		}

			if currentHash == "null" {
			fmt.Println("No previous commit to compare against.")
			return nil
		}

		paths,err := getAllFilePaths()
		if err != nil {
			return err
		}
		currentChanges,err := createBlobs(paths)
		if err != nil {
    		return err
		}

		lastCommit, err := getCommitData(currentHash)
		if err != nil {
			return err
		}

		if reflect.DeepEqual(currentChanges.filenames, lastCommit.Filenames) {
			fmt.Println("Working directory clean. No changes since last commit.")
		} else {
			fmt.Println("Changes detected! Your working directory differs from HEAD.")
		}


		return nil
}

// InitCmd initializes the .wise repository by creating the necessary directory structure and default branch.
func InitCmd() error {
	if err := hasWiseDir(false); err != nil {
		return err
	}

	if err := os.Mkdir(WiseDir, 0755); err != nil {
		return fmt.Errorf("failed to create %s directory: %w", WiseDir, err)
	}

	if err := os.Mkdir(ObjectsPath, 0755); err != nil {
		return fmt.Errorf("failed to create objects directory: %w", err)
	}

	if err := os.MkdirAll(BranchPath, 0755); err != nil {
		return fmt.Errorf("failed to create branch storage: %w", err)
	}

	f, err := os.Create(HeaderPath)
	if err != nil {
		return fmt.Errorf("could not create HEAD file: %w", err)
	}
	defer f.Close()

	_, err = f.WriteString(MainFile)
	if err != nil {
		return fmt.Errorf("failed to write initial branch to HEAD: %w", err)
	}

	file, err := os.Create(MainPath)
	if err != nil {
		return fmt.Errorf("failed to create main branch file at %q: %w", MainPath, err)
	}
	defer file.Close()

	_, err = file.WriteString("null")
	if err != nil {
		return fmt.Errorf("failed to initialize main branch content: %w", err)
	}

	return nil
}

// CommitCmd hashes the current working directory and records a new commit with the provided message.
func CommitCmd(comment string) (string,error) {
	err := hasWiseDir(true)
	if err != nil {
		return "",err
	}

	paths,err := getAllFilePaths()
	if err != nil {
		return "", fmt.Errorf("failed to scan directory: %w", err)
	}

	commitChanges, err := createBlobs(paths)
	if err != nil {
    	return "",err
	}

	if commitChanges.totalChanges == 0 {
		return "", ErrNoChanges
	}

	commitHash,er := commitChanges.Save(comment)

	if er != nil {
		return "",er
	}

	return commitHash,nil
}

// RestoreCmd reverts the working directory to the state of a specific commit hash.
func RestoreCmd(targetHash string) error {
    err := hasWiseDir(true)
    if err != nil {
        return err
    }

    if targetHash == "" {
        targetHash, err = getCurrentCommit()
        if err != nil || targetHash == "null" {
			return fmt.Errorf("Nothing to restore: no target hash provided and no current commits exist")
        }
    }

	er := restoreCommit(targetHash)
	if er != nil {
		return er
	}

    return nil
}

// BranchCmd manages repository branches, including creation, deletion, and switching.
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