# conway

Conway's Game of Life: Go HTTP service rendering a 128x128 grid as PNG, with an Alpine.js web UI.

## Run
- `go build -o /tmp/conway . && /tmp/conway` - serves on :8081 (binary `conway` is gitignored)
- `go test ./...` - unit tests (grid/ops/metagrid)

## HTTP API (main.go)
- `GET /grid.png?advance={true|false}&r={0|90|180|270}` - PNG frame; `advance=true` ticks one generation
- `POST /randomize` (form `density`, default 0.3), `POST /clear`, `POST /add` (form `x`,`y`,`pattern`=glider|rpentomino|gosper) - all redirect 303
- Empty-board PNG ~341B; dense random ~3.5-5KB (peak near density 0.5) - sizing the device read buffer

## Web UI (index.html)
- Alpine.js + DaisyUI/Tailwind via CDN; board canvas polls `/grid.png` every 600ms
- Use native `<form method=POST action=...>` for board actions. The `@submit.prevent`+`fetch` pattern does not refresh the canvas (caused the "Randomize does nothing" bug; Add still uses it)

## Client
- MicroPython client is sibling `../conway-py/` (net.py + config.py + secrets.py on a Pimoroni Interstate 75 W), polls `/grid.png`. Not a git repo; can't run on-device here - verify server-side via curl + `python3 -m py_compile`

## Gotchas
- Local `main` may hold unpushed commits; a fresh git worktree branches from `origin` and can lack them - `git reset --hard main` inside the worktree to inherit
