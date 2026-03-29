# Wise

## Wise is a Git Clone written in Go with the Cobra library

### Commands

**init**
Initializes a new `.wise` repository.

* Creates the `objects` directory for storage.
* Creates a `HEAD` file to track the current commit.

**commit "[message]"**
Captures a snapshot of the current directory.

* **Concurrency:** Uses Goroutines, `sync.Mutex` and `sync.WaitGroup` to hash files in parallel.
* **Deduplication:** Only writes files to the `objects` folder if the content has changed.
* **Commit File:** Stores a list of all file hashes, a timestamp, and a parent pointer.

**log [flag]**
Displays commit history and repository status.

* `(no flag)` : Shows the most recent commit hash, date, and message.
* `-a` : **All History.** Iterates through the parent pointers to show every commit made.
* `-c` : **Check.** Compares the current working directory hashes against the latest commit to detect uncommitted changes.
* `-h` : **Help.** Shows command usage.

---

### Project Structure

```text
.wise/
├── HEAD                        # Pointer to the active branch
└── objects/                    # Database of blobs and commit records
└── refs/heads/[branch name]    # branch files with active commit
