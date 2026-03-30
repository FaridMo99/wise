package utils

import (
	"fmt"
	"reflect"
)

// LogsHandler provides methods for viewing and comparing commit history.
type LogsHandler struct {
	Separator string
}

// ShowMostRecentCommit prints the metadata of the HEAD commit to standard output.
func (lc *LogsHandler) ShowMostRecentCommit() error {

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

		fmt.Println(lc.Separator)
		fmt.Println("Current Commit:")
		fmt.Printf("Hash:    %s\n", currentHash)
		fmt.Printf("Date:    %s\n", content.Timestamp)
		fmt.Printf("Message: %s\n", content.Comment)
		fmt.Println(lc.Separator)

	return nil
}

// ShowAllCommits traverses the commit graph backwards and prints every record found.
func (lc *LogsHandler) ShowAllCommits() error {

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
            fmt.Println(lc.Separator)
            fmt.Printf("Commit:  %s\n", record.Hash)
            fmt.Printf("Date:    %s\n", record.Timestamp)
            fmt.Printf("Message: %s\n", record.Comment)
        }

        close(errChan)
        if err, ok := <-errChan; ok {
            return err
        }

        fmt.Println(lc.Separator)


	return nil
}

// ShowDiffWorkDirMostRecentCommit compares the current file system against the last commit.
func (lc *LogsHandler) ShowDiffWorkDirMostRecentCommit() error {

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