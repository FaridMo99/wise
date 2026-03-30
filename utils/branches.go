package utils

import "path/filepath"

// BranchHandler manages the creation, deletion, and navigation of repository branches.
type BranchHandler struct {
	BranchesDirPath    string
	MainBranchName     string
	MainBranchFilePath string
}

// ShowAllBranches lists all locally available branches.
func (bc *BranchHandler) ShowAllBranches() error {
	return showBranches()
}

// CreateBranch initializes a new branch reference pointing to the current HEAD.
func (bc *BranchHandler) CreateBranch(branchName string) error {

	branchFilePath := filepath.Join(bc.BranchesDirPath, branchName)

	return createBranch(branchName, branchFilePath)
}

// SwitchBranch updates the HEAD reference to point to a different branch.
func (bc *BranchHandler) SwitchBranch(branchName string) error {

	branchFilePath := filepath.Join(bc.BranchesDirPath, branchName)

	return switchBranch(branchName, branchFilePath)
}

// DeleteBranch removes a branch reference from the repository.
func (bc *BranchHandler) DeleteBranch(branchName string) error {

	branchFilePath := filepath.Join(bc.BranchesDirPath, branchName)

	return deleteBranch(branchName, branchFilePath)
}
