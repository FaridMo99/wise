package utils

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
)

func setupTestEnv(t *testing.T) (string, func()) {
	tmpDir, err := os.MkdirTemp("", "wise_test_*")
	if err != nil {
		t.Fatal(err)
	}

	oldHeaderPath := HeaderPath
	oldObjectsPath := ObjectsPath
	oldBranchPath := BranchPath
	oldMainPath := MainPath

	HeaderPath = filepath.Join(tmpDir, WiseDir, HeadFile)
	ObjectsPath = filepath.Join(tmpDir, WiseDir, ObjectsDir)
	BranchPath = filepath.Join(tmpDir, WiseDir, "refs", "heads")
	MainPath = filepath.Join(BranchPath, MainFile)

	os.MkdirAll(ObjectsPath, 0755)
	os.MkdirAll(BranchPath, 0755)

	oldWd, _ := os.Getwd()
	os.Chdir(tmpDir)

	return tmpDir, func() {
		os.Chdir(oldWd)
		os.RemoveAll(tmpDir)
		HeaderPath = oldHeaderPath
		ObjectsPath = oldObjectsPath
		BranchPath = oldBranchPath
		MainPath = oldMainPath
	}
}


func TestHasWiseDir(t *testing.T) {
	_, cleanup := setupTestEnv(t)
	defer cleanup()

	ws, err := NewWiseService()

	if err !=nil {
		t.Errorf("Init error: %v", err)
	}

	if err := hasWiseDir(ws.Filename,true); err != nil {
		t.Errorf("expected dir to exist, got: %v", err)
	}

	os.RemoveAll(".wise")
	if err := hasWiseDir(ws.Filename,true); err != ErrNoRepo {
		t.Errorf("expected ErrNoRepo, got: %v", err)
	}
}

func TestReadWiseDirFile(t *testing.T) {
	_, cleanup := setupTestEnv(t)
	defer cleanup()

	os.WriteFile(HeaderPath, []byte("main"), 0644)
	res, err := readWiseDirFile(HeadFile)
	if err != nil || res != "main" {
		t.Errorf("failed to read metadata file: %v", err)
	}
}


func TestCreateHash(t *testing.T) {
	h1 := createHash([]byte("data"))
	h2 := createHash([]byte("data"))
	if h1 != h2 {
		t.Error("hashing is not deterministic")
	}
}

func TestCreateBlob(t *testing.T) {
	_, cleanup := setupTestEnv(t)
	defer cleanup()

	os.WriteFile("hello.txt", []byte("world"), 0644)
	changes := &CommitChanges{}
	var wg sync.WaitGroup
	var mu sync.Mutex

	wg.Add(1)
	err := createBlob("hello.txt", changes, &wg, &mu)
	if err != nil {
		t.Fatalf("createBlob failed: %v", err)
	}

	if len(changes.filenames) != 1 || !strings.Contains(changes.filenames[0], "hello.txt") {
		t.Errorf("blob not recorded correctly: %v", changes.filenames)
	}
}

func TestCreateBlobs(t *testing.T) {
	_, cleanup := setupTestEnv(t)
	defer cleanup()

	os.WriteFile("1.txt", []byte("1"), 0644)
	os.WriteFile("2.txt", []byte("2"), 0644)

	res, err := createBlobs([]string{"1.txt", "2.txt"})
	if err != nil || len(res.filenames) != 2 {
		t.Errorf("failed to batch create blobs: %v", err)
	}
}


func TestGetCommitData(t *testing.T) {
	_, cleanup := setupTestEnv(t)
	defer cleanup()

	hash := "test-commit"
	content := "parentCommit: null\ncommitComment: init\ncreated: now\nfiles:\nfile.txt:hash"
	os.WriteFile(filepath.Join(ObjectsPath, hash), []byte(content), 0644)

	data, err := getCommitData(hash)
	if err != nil || data.Comment != "init" || data.Filenames[0] != "file.txt:hash" {
		t.Errorf("failed to parse commit data: %+v", data)
	}
}

func TestGetHistory(t *testing.T) {
	_, cleanup := setupTestEnv(t)
	defer cleanup()

	os.WriteFile(filepath.Join(ObjectsPath, "c1"), []byte("parentCommit: null"), 0644)
	os.WriteFile(filepath.Join(ObjectsPath, "c2"), []byte("parentCommit: c1"), 0644)

	hist := getHistory("c2")
	if !hist["c1"] || !hist["c2"] || len(hist) != 2 {
		t.Errorf("history recursion failed: %v", hist)
	}
}

func TestSave(t *testing.T) {
	_, cleanup := setupTestEnv(t)
	defer cleanup()

	os.WriteFile(HeaderPath, []byte("main"), 0644)
	os.WriteFile(MainPath, []byte("null"), 0644)

	changes := &CommitChanges{
		filenames:    Filenames{"test.txt:hashabc"},
		totalChanges: 1,
	}

	newHash, err := changes.Save("first commit")
	if err != nil {
		t.Fatalf("Save failed: %v", err)
	}

	if _, err := os.Stat(filepath.Join(ObjectsPath, newHash)); os.IsNotExist(err) {
		t.Error("Commit object not found after Save")
	}

	branchHash, _ := os.ReadFile(MainPath)
	if string(branchHash) != newHash {
		t.Error("Branch head not updated to new commit hash")
	}
}

func TestCreateBranch(t *testing.T) {
	_, cleanup := setupTestEnv(t)
	defer cleanup()

	os.WriteFile(HeaderPath, []byte("main"), 0644)
	os.WriteFile(MainPath, []byte("oldhash"), 0644)

	err := createBranch("feature", filepath.Join(BranchPath, "feature"))
	if err != nil {
		t.Fatalf("createBranch failed: %v", err)
	}

	data, _ := os.ReadFile(filepath.Join(BranchPath, "feature"))
	if string(data) != "oldhash" {
		t.Error("New branch should inherit the current commit hash")
	}
}

func TestDeleteBranch(t *testing.T) {
	_, cleanup := setupTestEnv(t)
	defer cleanup()

	os.WriteFile(HeaderPath, []byte("main"), 0644)
	os.WriteFile(MainPath, []byte("hash1"), 0644)
	os.WriteFile(filepath.Join(BranchPath, "dev"), []byte("hash2"), 0644)

	err := deleteBranch("dev", filepath.Join(BranchPath, "dev"))
	if err != nil {
		t.Errorf("deleteBranch failed: %v", err)
	}

	if _, err := os.Stat(filepath.Join(BranchPath, "dev")); !os.IsNotExist(err) {
		t.Error("branch file was not deleted")
	}
}

func TestRestoreCommit(t *testing.T) {
	_, cleanup := setupTestEnv(t)
	defer cleanup()

	os.WriteFile(filepath.Join(ObjectsPath, "b1"), []byte("hello world"), 0644)
	os.WriteFile(filepath.Join(ObjectsPath, "c1"), []byte("files:\nfolder/a.txt:b1"), 0644)

	err := restoreCommit("c1")
	if err != nil {
		t.Fatalf("restore failed: %v", err)
	}

	content, _ := os.ReadFile("folder/a.txt")
	if string(content) != "hello world" {
		t.Error("file restoration failed")
	}
}

func TestCompareHashedFilenames(t *testing.T) {
	f1 := Filenames{"a:1", "b:2"}
	f2 := Filenames{"a:1", "b:3"}
	diff := compareHashedFilenames(f1, f2)
	if len(diff) != 2 {
		t.Errorf("expected 2 differences (the two versions of b), got %d", len(diff))
	}
}


func TestReadWiseIgnore(t *testing.T) {
	_, cleanup := setupTestEnv(t)
	defer cleanup()

	os.WriteFile(".wiseignore", []byte("*.log\n# comment\nnode_modules"), 0644)
	ignored := readWiseIgnore()
	if len(ignored) != 2 || ignored[0] != "*.log" {
		t.Errorf("ignore parsing failed: %v", ignored)
	}
}

func TestGetAllFilePaths(t *testing.T) {
	_, cleanup := setupTestEnv(t)
	defer cleanup()

	os.WriteFile("root.txt", []byte("1"), 0644)
	os.Mkdir("sub", 0755)
	os.WriteFile("sub/child.txt", []byte("2"), 0644)

	paths, err := getAllFilePaths()
	if err != nil || len(paths) != 2 {
		t.Errorf("recursive path finding failed: %v (found %d)", err, len(paths))
	}
}

func TestInput(t *testing.T) {
	r, w, _ := os.Pipe()
	oldStdin := os.Stdin
	defer func() { os.Stdin = oldStdin }()
	os.Stdin = r

	go func() {
		fmt.Fprintln(w, "test input")
		w.Close()
	}()

	res, _ := input("prompt")
	if res != "test input" {
		t.Errorf("input mocking failed: got %q", res)
	}
}