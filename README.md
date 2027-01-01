# Ordin

A POSIX rule-based file organizer written in Go with upfront atomic manifests, staged copies, SHA-256 collision tie-breaking, and best-effort undo.

## Install

```sh
git clone https://github.com/mundano17/ordin
cd ordin
go build -o ordin .
```

## Usage

Define rules in `rules.yaml` (destination folders must already exist):

```yaml
pdfs:
  name: "." # regex matched against filename
  extension: "pdf" # anchored to a literal dot (won't match .notpdf)
  enable: true
  dataSize:
    enable: false
    min: 0
    max: 0
    equal: 0
    unit: "MB" # KB, MB, or GB
  action:
    move: "/home/you/Documents/pdfs"
    copy: ""
    delete: false
```

```sh
./ordin check rules.yaml
./ordin run --dry-run rules.yaml ~/Downloads
./ordin run rules.yaml ~/Downloads          # -w / --workers (default 4)
./ordin undo
```

> **Note:** `undo` is best-effort and safest immediately after a run. Modified files are skipped, conflicting names are restored with `_001` suffixes, and copies are preserved if `.ordin-trash-*` was emptied. Once completed, a session log is renamed to `log.ndjson.undo`.

> **Note:** `run` returns a non-zero error (`no actions to perform`) on a no-op re-run.

## How it works

### 1. Plan & Manifest

- Deserializes and validates `rules.yaml`, then walks the working directory (skipping disabled rules, directories, symlinks, `.ordin-temp-*`, and `.ordin-trash-*`).
- Groups matched rules per source file and builds deterministic operations (`move` when there is a single destination and deletion is requested; otherwise `copy` to each destination plus `delete` if requested).
- Resolves destination paths up front with absolute paths: if a destination file already exists with matching size and `mtime`, it compares **SHA-256** hashes. All three matching skips the entry (idempotent); otherwise it picks `<name>_001<ext>`, `_002`, etc.
- Writes all entries to `UserConfigDir/ordin/<session-id>/log.ndjson` (via `os.UserConfigDir()`).

### 2. Execute (3 passes)

- **Pass 1 (concurrent, bounded worker pool):** moves single-destination files with `os.Rename` (falling back to copying to the destination and then removing the source file), and copies into `<destDir>/.ordin-temp-<session-id>/`.
- **Pass 2:** renames staged temp files into `<destDir>`, calls `dir.Sync()`, and removes the empty `.ordin-temp-<session-id>` directory.
- **Pass 3:** moves files marked `delete` into `<srcDir>/.ordin-trash-<session-id>/` and calls `dir.Sync()` on touched directories.

Because copies are staged in temp folders and sources are only trashed in Pass 3, a crash during Pass 1 or 2 leaves destination folders free of partial files re-running picks up where the previous run stopped (avoid modifying the source/destination dirs before retrying).

All copies in the passes above are first copied into a temp file either in a temporary directory or in the destination directory. For fallback copy in a `os.Rename` operation, a fsync + rename is done before remove to ensure durability.

### 3. Undo

- Reads the latest `log.ndjson` and restores moves and deletes and only then removes unmodified copies.
- If a file was edited after the run, it is left untouched and reported to stderr. If a new file now occupies the original source path, the original is restored as `<name>_001<ext>`. If a trashed file cannot be restored (e.g., `.ordin-trash-*` was emptied), its copies are kept.
- Removes empty `.ordin-trash-<session-id>` directories and renames `log.ndjson` to `log.ndjson.undo`.

## Limitations

- POSIX-only (Linux/macOS); symlinks are skipped.
- No per-file `fdatasync` on regular staged copies (atomic renames protect against process crashes, not full power-cut strict mode).
- A crash or power cut during `undo` is not strictly atomic (no separate undo journal).
- `.ordin-trash-*` directories are not automatically garbage-collected.
