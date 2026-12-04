# gotree-view

A simple command-line tool that prints a directory as a tree.

## Install

```sh
go install github.com/jirayutNajan/gotree-view@latest
```

Or build from source:

```sh
git clone https://github.com/jirayutNajan/gotree-view.git
cd gotree-view
go build -o gotree-view
```

## Usage

```sh
gotree-view [directory] [flags]
```

Without a directory it shows the current directory.

### Flags

| Flag | Default | Description |
| --- | --- | --- |
| `--depth`, `--d` | `10` | How many levels deep to print |
| `--a` | `false` | Show hidden files and folders |

### Examples

```sh
gotree-view                     # tree of the current directory
gotree-view test                # tree of ./test
gotree-view --depth 2 /some/dir
gotree-view --a                 # include hidden files
```

Example output of `gotree-view --depth 2 test`:

```
kla1/
├─kla2/
└─orange
test1/
└─bug/
test2/
├─333/
├─sddd
└─www
xxx
```
