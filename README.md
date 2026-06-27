# Docker Space Manager

Interactive terminal UI for reviewing and cleaning Docker resources. Unlike a blanket `docker system prune`, **dsm** walks you through images, containers, volumes, and networks one step at a time. Nothing is deleted until you confirm on the summary screen.

## Requirements

- Go 1.24+
- A running Docker daemon with access to the Docker socket (typically `/var/run/docker.sock`)

## Usage

From the project directory:

```bash
go run .
```

Build and run a binary:

```bash
go build -o dsm .
./dsm
```

By default, configuration is read from `./config.yaml` in the **current working directory**. On first run, if that file is missing, it is created from `config.example.yaml` (or built-in defaults when the example file is not present).

To use a different config path:

```bash
./dsm /path/to/config.yaml
```

## Workflow

1. **Images** — review local images not already on the whitelist
2. **Containers** — review all non-whitelisted containers
3. **Volumes** — review all non-whitelisted volumes (with Compose context when available)
4. **Networks** — review non-system, non-whitelisted networks (`bridge`, `host`, and `none` are excluded)
5. **Summary** — review counts and confirm before any changes
6. **Execute** — deletions run in dependency-safe order; whitelist updates are saved to config

Each resource starts with action **Delete**. Use the keys below to change individual items or move to the next step.

### Actions

| Prefix | Action | Effect |
|--------|--------|--------|
| `[D]` | Delete | Remove the resource when you confirm |
| `[K]` | Keep | Skip this run; not added to the whitelist |
| `[W]` | Keep + Whitelist | Skip this run and persist to `config.yaml` |

Running containers show a warning in the description. They are stopped automatically during execution if marked Delete.

## Keybindings

### Resource list (images, containers, volumes, networks)

| Key | Action |
|-----|--------|
| `↑` / `↓` | Move selection |
| `/` | Filter list |
| `d` | Set selected item to **Delete** |
| `k` | Set selected item to **Keep** |
| `w` | Set selected item to **Keep + Whitelist** |
| `Tab` | Cycle action: Delete → Keep → Whitelist → Delete |
| `a` | Set all **visible** (filtered) items to Delete |
| `n` | Next step |
| `q` | Quit without executing changes |
| `h` / `l`, `PgUp` / `PgDn`, `f` / `b` / `u` | Page through the list |
| `g` / `G` | Jump to start / end of list |

### Summary

| Key | Action |
|-----|--------|
| `y` | Confirm and execute deletions |
| `n` | Go back to the networks step |
| `q` | Quit without executing changes |

### Done screen

| Key | Action |
|-----|--------|
| `q` | Quit |

## Configuration

Example `config.yaml`:

```yaml
# Set to true to review and delete untagged <none>:<none> images.
include_dangling_images: false

whitelist:
  images:
    - "891377035081.dkr.ecr.us-east-1.amazonaws.com/doorway"  # prefix match on repository
    - "chromadb:latest"                                         # exact repository:tag
  containers: []
  volumes: []
  networks: []
```

### Whitelist matching

- **Images:** exact match on `repository:tag`, **or** prefix match on `repository` when the entry has no tag. Dangling images can be whitelisted by image ID.
- **Containers, volumes, networks:** exact name match (case-sensitive).

Whitelisted resources are not shown in the review UI — they are implicitly kept.

### Execution order

After confirmation, deletions run in this order:

1. Containers (stop if running, then remove)
2. Networks
3. Volumes
4. Images

Failures are logged and processing continues. **Keep + Whitelist** entries are appended to `config.yaml` after execution completes.
