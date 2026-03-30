# Wise

## Wise is a Git Clone written in Go with the Cobra library

### Commands

**init** Initializes a new `.wise` repository.

* Creates the `.wise` directory and `objects` storage.
* Creates a `HEAD` file to track the current active branch.
* Sets up the default `main` branch.

**commit "[message]"** Captures a snapshot of the current directory.

* **Concurrency:** Uses Goroutines, `sync.Mutex`, and `sync.WaitGroup` to hash files in parallel.
* **Deduplication:** Only writes files to the `objects` folder if content has changed.
* **Commit File:** Stores file hashes, a timestamp, and a parent pointer.

**log [flag]** Displays commit history and repository status.

* `(no flag)` : Shows the most recent commit hash, date, and message.
* `-a` : **All History.** Iterates through parent pointers to show every commit made.
* `-c` : **Check.** Compares working directory hashes against the latest commit to detect uncommitted changes.

**branch [flag] [name]** Manages repository branches.

* `(no flag)` : Lists all local branches.
* `-c` : **Create.** Creates a new branch pointing at the current commit.
* `-s` : **Switch.** Safely switches branches; prompts to commit or discard local changes.
* `-d` : **Delete.** Removes a branch and cleans up orphaned objects.

**restore [hash]** Reverts the working directory to the state of a specific commit hash.

---

### Features

**Fan-Out & Semaphores** To handle massive projects without hitting OS limits, Wise uses a **Fan-Out** pattern. It spawns workers for every file but restricts them using a **Semaphore** (buffered channel) limited to 100 concurrent operations. This prevents "too many open files" errors while maintaining maximum speed.

**Hybrid Thresholds** Wise uses **Hybrid Thresholds** for  CLI Outputs. When listing branches or logs, it only switches from a simple loop to concurrent workers if the data set exceeds a specific size. This makes sense because for small repos, the overhead of spawning Goroutines is slower than a direct print, but for large repos, concurrency wins.

**Producer-Consumer & Streaming** For history logging (`log -a`), Wise uses a **Producer-Consumer** model. A background Goroutine (Producer) walks the commit chain and streams records through a channel to the UI (Consumer). This allows the CLI to start printing history immediately without waiting to parse the entire chain.

**Caching with sync.Map** To avoid redundant disk I/O when traversing deep commit histories, Wise utilizes `sync.Map` for thread-safe caching of `CommitRecord` objects across Goroutines.

**.wiseignore** Supports a `.wiseignore` file. Any file or directory listed here is automatically skipped during the scanning and hashing process.

**GoDoc Compliant** The entire `utils` package is **GoDoc compliant**. Every exported function and type is documented with standard Go comments, ensuring the codebase is easy to maintain and navigate.

**Testing** All the `utils.go` functions are tested with the testing package from the standard library

---

### Project Structure

```text
.wise/
├── HEAD                        # Pointer to the active branch
├── objects/                    # Database of blobs and commit records
└── refs/
    └── heads/
        └── [branch name]       # Branch files containing the active commit hash
.wiseignore                     # User-defined files and directories to ignore
