package utils

import (
	"fmt"
	"os"
)

// WiseService coordinates the core version control operations.
// It acts as the primary entry point for managing repository state.
type WiseService struct {
	Filename     string
	HeadFilename string

	ObjectsPath    string
	HeaderFilePath string
	MainPath       string

	LogsHandler   *LogsHandler
	BranchHandler *BranchHandler
}

// NewWiseService initializes and returns a new WiseService with its sub-handlers.
func NewWiseService() (*WiseService, error) {
	if err := hasWiseDir(WiseDir, true); err != nil {
		return nil, err
	}

	return &WiseService{
		Filename:       WiseDir,
		HeadFilename:   HeadFile,
		ObjectsPath:    ObjectsPath,
		MainPath:       MainPath,
		HeaderFilePath: HeaderPath,
		LogsHandler:    &LogsHandler{Separator: Separator},
		BranchHandler: &BranchHandler{
			BranchesDirPath:    BranchPath,
			MainBranchName:     MainFile,
			MainBranchFilePath: MainPath,
		},
	}, nil
}

// NewWiseService initializes and returns a new WiseService with its sub-handlers., specialized for Init function since no guard check
func NewUncheckedWiseService() (*WiseService, error) {

	return &WiseService{
		Filename:       WiseDir,
		HeadFilename:   HeadFile,
		ObjectsPath:    ObjectsPath,
		MainPath:       MainPath,
		HeaderFilePath: HeaderPath,
		LogsHandler:    &LogsHandler{Separator: Separator},
		BranchHandler: &BranchHandler{
			BranchesDirPath:    BranchPath,
			MainBranchName:     MainFile,
			MainBranchFilePath: MainPath,
		},
	}, nil
}

// Init initializes the .wise repository by creating the necessary directory structure and default branch.
func (ws *WiseService) Init() error {

	if err := hasWiseDir(ws.Filename, false); err != nil {
		return fmt.Errorf("repository already initialized: %w", err)
	}

	if err := os.Mkdir(ws.Filename, 0755); err != nil {
		return fmt.Errorf("failed to create %s directory: %w", ws.Filename, err)
	}

	if err := os.Mkdir(ws.ObjectsPath, 0755); err != nil {
		return fmt.Errorf("failed to create objects directory: %w", err)
	}

	if err := os.MkdirAll(ws.BranchHandler.BranchesDirPath, 0755); err != nil {
		return fmt.Errorf("failed to create branch storage: %w", err)
	}

	f, err := os.Create(ws.HeaderFilePath)
	if err != nil {
		return fmt.Errorf("could not create HEAD file: %w", err)
	}
	defer f.Close()

	_, err = f.WriteString(ws.BranchHandler.MainBranchName)
	if err != nil {
		return fmt.Errorf("failed to write initial branch to HEAD: %w", err)
	}

	file, err := os.Create(ws.BranchHandler.MainBranchFilePath)
	if err != nil {
		return fmt.Errorf("failed to create main branch file at %q: %w", ws.BranchHandler.MainBranchFilePath, err)
	}
	defer file.Close()

	_, err = file.WriteString("null")
	if err != nil {
		return fmt.Errorf("failed to initialize main branch content: %w", err)
	}

	return nil
}

// Commit hashes the current working directory and records a new commit with the provided message.
func (ws *WiseService) Commit(comment string) (string, error) {

	paths, err := getAllFilePaths()
	if err != nil {
		return "", fmt.Errorf("failed to scan directory: %w", err)
	}

	commitChanges, err := createBlobs(paths)
	if err != nil {
		return "", err
	}

	if commitChanges.totalChanges == 0 {
		return "", ErrNoChanges
	}

	commitHash, er := commitChanges.Save(comment)

	if er != nil {
		return "", er
	}

	return commitHash, nil
}

// Restore reverts the working directory to the state of a specific commit hash.
func (ws *WiseService) Restore(targetHash string) error {

	if targetHash == "" {
		targetHash, err := getCurrentCommit()
		if err != nil || targetHash == "null" {
			return fmt.Errorf("Nothing to restore: no target hash provided and no current commits exist")
		}
	}

	err := restoreCommit(targetHash)
	if err != nil {
		return err
	}

	return nil
}
