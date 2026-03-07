# Riven Diffs Explorer

Riven diffs explorer processes the original game assets into card images and
side-by-side visual diffs, then serves a lightweight viewer so you can browse and
compare changes across stacks in a browser.

Context: [https://glthr.com/riven-diffs](https://glthr.com/riven-diffs)

## Prerequisites

- Riven DVD ISO **or** a directory containing the Riven CD ISOs (e.g. `Riven1.iso` … `Riven5.iso`)
- [Go](https://go.dev/doc/install)
- GNU Make (to run Makefile targets like `make diffs` and `make navigator`)

## Quick Start

### Step 1: build the processed cards

```bash
make diffs
```

### Step 2: run the navigator

```bash
make navigator
```

Open the image navigator in your browser.
